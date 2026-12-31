//go:build !arm64 && !amd64

package p39

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p38"
	"unsafe"
)

func Fn464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fM, nQ, b, nR, fN, nS, fO, nT, nU, A, de, nV, fP, nW, fQ, nX int32
	var nY, e, nZ, fR, n0, fS, n1, n2, f, af, n3, n4, G, n5, n6, n7 int32
	var n8, fT, fU, fV, aH, fW, n9, fX, oa, fY, ob, oc, F, od, oe, of int32
	var og, fZ, f0, f1, aI, f2, oh, f3, oi, f4, oj, ok, aJ, ol, om, aq int32
	var Q, f5, f6, ce, df, d, on, oo, op, oq, f7, f8, f9, or, ga, os int32
	var gb, ot, ou, aK, er, ov, aL, gc, ow, ox, dg, gd, ge, gf, gg, gh int32
	var gi, gj, gk, c, oy, oz, oA, oB, gl, gm, gn, cf, oC, gp, oD, gq int32
	var oE, oF, R, bc, oG, oH, oI, oJ, gr, gs, dh, gt, gu, gv, oK, di int32
	var oL, gw, oM, oN, n, es, gx, gy, oO, oP, oQ, oR, gz, gA, gB, oS int32
	var et, gC, gD, gE, dj, gF, oT, gG, gH, cg, oU, oV, gI, gJ, gK, gL int32
	var oW, oX, bd, gM, gN, dk, gO, oY, oZ, eu, gP, dl, gQ, ag, o0, gR int32
	var o1, o2, ah, gS, o3, o4, o5, o6, gT, gU, o7, dm, gV, gW, gX, ev int32
	var o8, gY, o9, gZ, pa, pb, be, g0, g1, pc, g2, ew, g3, g4, ex, g5 int32
	var g6, g7, g8, pd, ai, pe, g9, pf, pg, ph, pi, X, ha, hb, hc, hd int32
	var pj, he, pk, hf, pl, pm, bf, hg, hh, hi, pn, hj, po, ey, pp, ch int32
	var hk, hl, pq, pr, ps, hm, pt, hn, pu, ho, pv, pw, ez, aj, dn, bg int32
	var hp, hq, do, hr, px, py, eA, hs, ht, aM, pz, pA, bh, hu, hv, dp int32
	var hw, pB, pC, eB, hx, eC, hy, Y, ar, as, hz, hA, hB, hC, hD, ci int32
	var cj, ck, cl, dq, aN, hE, pD, cm, pE, pF, pG, pH, pI, Z, hF, hG int32
	var pJ, pK, eD, pL, pM, pN, hH, cn, hI, hJ, hK, hL, hM, at, pO, pP int32
	var eE, S, dr, hN, hO, pQ, pR, pS, pT, eF, hP, hQ, aa, hR, hS, hT int32
	var hU, pU, eG, pV, co, hV, hW, hX, pW, pX, pY, hY, hZ, h0, h1, ds int32
	var h2, pZ, h3, h4, aO, p0, p1, h5, h6, h7, h8, aP, h9, p2, cp, p3 int32
	var p4, p5, p6, p7, T, cq, ia, ib, ic, id, ie, ig, p8, p9, ih, ii int32
	var ij, aQ, ik, il, qa, eH, dt, im, B, qb, du, in, io, ip, cr, cs int32
	var ct, cu, cv, dv, I, eI, qc, iq, ir, qd, qe, qf, qg, qh, qi, qj int32
	var qk, ql, qm, qn, dw, qo, eJ, dx, is, H, qp, dy, it, iu, iv, iw int32
	var ix, cw, J, eK, qq, iy, iz, qr, qs, qt, qu, qv, qw, qx, qy, qz int32
	var qA, qB, dz, iA, iB, iC, iD, qC, eL, dA, iE, L, qD, dB, iF, iG int32
	var bi, K, eM, qE, iH, iI, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO int32
	var qP, dC, qQ, dD, eN, iJ, U, qR, dE, iK, iL, N, eO, qS, iM, qT int32
	var qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, dF, eP, eQ, eR, eS, eT int32
	var iN, iO, eU, iP, iQ, q4, iR, cx, q5, q6, q7, q8, iS, dG, dH, dI int32
	var iT, iU, iV, iW, iX, iY, iZ, i0, i1, eV, i2, i3, cy, au, ak, eW int32
	var q9, i4, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, dJ, aR, i5 int32
	var eX, i6, i7, i8, i9, ja, jb, jc, eY, jd, je, dK, jf, dL, jg, rl int32
	var rm, eZ, jh, ji, jj, dM, dN, dO, dP, dQ, dR, dS, av, aw, ax, ay int32
	var az, g, h, i, j, k, rn, jk, ro, jl, rp, rq, aS, jm, jn, e0 int32
	var rr, rs, jo, rt, jp, ru, rv, ab, jq, jr, e1, rw, js, rx, ry, rz int32
	var rA, rB, rC, rD, rE, rF, rG, rH, rI, cz, aA, e2, jt, ju, jv, jw int32
	var rJ, rK, rL, jx, jy, jz, dT, jA, jB, bj, e3, rM, jC, rN, rO, rP int32
	var rQ, rR, rS, rT, rU, rV, rW, rX, cA, rY, rZ, bk, jD, jE, dU, jF int32
	var r0, r1, e4, jG, jH, e5, jI, r2, r3, bl, e6, jJ, jK, jL, jM, jN int32
	var jO, dV, jP, dW, jQ, r4, r5, e7, jR, jS, jT, jU, l, aB, r6, r7 int32
	var jV, r8, jW, r9, jX, sa, sb, dX, jY, aC, e8, jZ, j0, e9, sc, j1 int32
	var sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, cB, j2, fa, j3, so int32
	var sp, bm, fb, j4, j5, j6, j7, j8, j9, ka, sq, sr, al, fc, kb, kc int32
	var kd, ke, dY, kf, ss, st, kg, kh, su, sv, sw, sx, ki, kj, kk, dZ int32
	var kl, sy, d0, km, sz, sA, d1, kn, sB, fd, ko, fe, sC, sD, kp, sE int32
	var kq, sF, sG, am, kr, ks, kt, sH, ff, sI, cC, ku, kv, sJ, sK, sL int32
	var kw, bn, sM, sN, sO, kx, an, d2, ky, kz, kA, kB, kC, kD, fg, kE int32
	var d3, kF, sP, sQ, kG, kH, sR, kI, sS, kJ, sT, sU, bo, kK, kL, sV int32
	var sW, kM, sX, kN, sY, sZ, aT, kO, kP, kQ, D, kR, s0, fh, s1, cD int32
	var kS, kT, s2, s3, s4, kU, O, s5, s6, s7, kV, kW, s8, kX, kY, s9 int32
	var ta, tb, kZ, tc, k0, k1, td, te, tf, tg, E, k2, k3, k4, k5, fi int32
	var k6, bp, k7, k8, k9, la, lb, lc, ld, le, th, fj, ao, lf, cE, C int32
	var ti, lg, tj, lh, tk, tl, aU, li, lj, lk, aD, ll, lm, tm, fk, tn int32
	var cF, ln, lo, to, tp, tq, lp, aV, lq, cG, lr, ls, tr, ts, P, lt int32
	var lu, lv, lw, fl, lx, ly, lz, tt, tu, lA, tv, tw, tx, ty, lB, d4 int32
	var lC, tz, tA, lD, lE, tB, lF, tC, lG, tD, tE, V, tF, tG, tH, tI int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, tJ, lP, tK, lQ, tL, tM, aW, tN int32
	var tO, lR, lS, lT, tP, tQ, tR, ap, fm, lU, lV, lW, lX, d5, lY, tS int32
	var tT, lZ, l3, W, l4, l5, tU, tV, ac, l6, l7, tW, tX, ad, l8, fn int32
	var l9, ma, mb, mc, tY, tZ, md, t0, t1, t2, t3, t4, me, t5, mf, t6 int32
	var t7, aX, mg, t8, t9, aY, mh, ua, ub, d6, d7, mi, mj, mk, ml, mm int32
	var mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, fo, bq, br, bs, bt int32
	var fp, fq, fr, fs, d8, d9, ea, eb, ft, fu, fv, fw, fx, my, mz, mA int32
	var mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, ec, aE, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, m1, m2, m3, m4, m5, m6, m7, bF, m8 int32
	var m9, na, nb, nc, nd, ne, nf, ng, aF, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, en, eo, ep, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, nh, ni, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, nj, nk, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, nl, nm, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, aG, nn, ae int32
	var o, p, q, r, s, t, u, v, w, x, y, z, eq, no, np, nq int32
	var fK, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, nr, ns, nt, nu int32
	var nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK int32
	var nL, nM, nN, nO int32
	var nP, fL int64
	_, _, _, _, _ = oU, pP, p0, ty, t3
	fM = 0
	nQ = m.G0
	b = nQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fM
	nR = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[0])))
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if fO == fM {
		goto ci
	}
	nT = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, l0, fN)
	a = m.M
	A = nT
cj:
	de = 0
	if A != 0 {
		goto ck
	}
	nn = 484
cl:
	ae = 0
	o = de
	p = nn
	q = ae
	r = ae
	s = ae
	t = ae
	u = ae
	v = ae
	w = ae
	x = ae
	y = ae
	z = ae
a:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if eq == 0 {
		goto A
	}
	no = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < no {
		goto A
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = np
	if np != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
A:
	nq = m.G1
	Fn277(m, nq+68777, p, nq+2009)
	a = m.M
	fK = 0
	b3 = o
	b4 = q
	b5 = r
	b6 = s
	b7 = t
	b8 = u
	b9 = v
	ca = w
	cb = x
	cc = y
	cd = z
ah:
	if A == 0 {
		goto B
	}
	nr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nr {
		goto B
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ns
	if ns != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	if b4 == 0 {
		goto C
	}
	nt = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < nt {
		goto C
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = nu
	if nu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
C:
	if b5 == 0 {
		goto D
	}
	nv = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < nv {
		goto D
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = nw
	if nw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
D:
	if cd == 0 {
		goto E
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < nx {
		goto E
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ny
	if ny != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
E:
	if cc == 0 {
		goto F
	}
	nz = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < nz {
		goto F
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = nA
	if nA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
F:
	if cb == 0 {
		goto G
	}
	nB = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < nB {
		goto G
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = nC
	if nC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
G:
	if b3 == 0 {
		goto H
	}
	nD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < nD {
		goto H
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = nE
	if nE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
H:
	if b6 == 0 {
		goto I
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < nF {
		goto I
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = nG
	if nG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
I:
	if b7 == 0 {
		goto J
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < nH {
		goto J
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = nI
	if nI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
J:
	if b8 == 0 {
		goto K
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < nJ {
		goto K
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = nK
	if nK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
K:
	if b9 == 0 {
		goto L
	}
	nL = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < nL {
		goto L
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = nM
	if nM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
L:
	if ca == 0 {
		goto M
	}
	nN = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nN {
		goto M
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = nO
	if nO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
M:
	m.G0 = b + 80
	return fK
ci:
	nU = m.Env.PyObject_GetAttr(m, l0, fN)
	a = m.M
	A = nU
	goto cj
ck:
	nV = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[1])))
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(nW)+72))
	if fQ == 0 {
		goto cm
	}
	nX = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, l0, fP)
	a = m.M
	e = nX
cn:
	if e != 0 {
		goto co
	}
	nn = 485
	goto cl
cm:
	nY = m.Env.PyObject_GetAttr(m, l0, fP)
	a = m.M
	e = nY
	goto cn
co:
	nZ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[2])))
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if fS == 0 {
		goto cp
	}
	n1 = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, l0, fR)
	a = m.M
	f = n1
cq:
	if f != 0 {
		goto cr
	}
	af = 0
	o = de
	p = 486
	q = e
	r = af
	s = af
	t = af
	u = af
	v = af
	w = af
	x = af
	y = af
	z = af
	goto a
cp:
	n2 = m.Env.PyObject_GetAttr(m, l0, fR)
	a = m.M
	f = n2
	goto cq
cr:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[3])))
	G = Fn465(m, A, n4)
	a = m.M
	if G != 0 {
		goto cs
	}
	fJ = 488
ai:
	aG = 0
	o = de
	p = fJ
	q = e
	r = f
	s = aG
	t = aG
	u = aG
	v = aG
	w = aG
	x = aG
	y = aG
	z = aG
	goto a
cs:
	n5 = m.G26
	if G == n5 {
		goto aj
	}
	n6 = m.G14
	if G == n6 {
		goto aj
	}
	n7 = m.G5
	if G != n7 {
		goto ct
	}
aj:
	n8 = m.G26
	fV = base.B2i32(G == n8)
cu:
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	if fV == 0 {
		goto cv
	}
	if 1073741823 < aH {
		goto ak
	}
	fW = aH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fW
	if fW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ak:
	n9 = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[5])))
	oa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if fY == 0 {
		goto cw
	}
	ob = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, l1, fX)
	a = m.M
	F = ob
cx:
	if F != 0 {
		goto cy
	}
	fJ = 489
	goto ai
N:
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	o = fy
	p = fz
	q = e
	r = f
	s = fA
	t = fB
	u = fC
	v = fD
	w = fE
	x = fF
	y = fG
	z = fH
	goto a
h:
	o = c5
	p = c6
	q = e
	r = f
	s = c7
	t = c8
	u = c9
	v = da
	w = db
	x = dc
	y = dd
	z = c4
	goto a
p:
	nl = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < nl {
		c4 = bS
		c5 = bT
		c6 = bU
		c7 = bV
		c8 = bW
		c9 = bX
		da = bY
		db = bZ
		dc = b0
		dd = b1
		goto h
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = nm
	if nm == 0 {
		fy = bT
		fz = bU
		fA = bV
		fB = bW
		fC = bX
		fD = bY
		fE = bZ
		fF = b0
		fG = b1
		fH = bS
		fI = b2
		goto N
	}
	c4 = bS
	c5 = bT
	c6 = bU
	c7 = bV
	c8 = bW
	c9 = bX
	da = bY
	db = bZ
	dc = b0
	dd = b1
	goto h
q:
	if c3 == 0 {
		c4 = cT
		c5 = cU
		c6 = cV
		c7 = cW
		c8 = cX
		c9 = cY
		da = cZ
		db = c0
		dc = c1
		dd = c2
		goto h
	}
	bS = cT
	bT = cU
	bU = cV
	bV = cW
	bW = cX
	bX = cY
	bY = cZ
	bZ = c0
	b0 = c1
	b1 = c2
	b2 = c3
	goto p
O:
	nj = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < nj {
		cT = cH
		cU = cJ
		cV = cK
		cW = cL
		cX = cM
		cY = cN
		cZ = cO
		c0 = cP
		c1 = cQ
		c2 = cR
		c3 = cS
		goto q
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = nk
	if nk != 0 {
		cT = cH
		cU = cJ
		cV = cK
		cW = cL
		cX = cM
		cY = cN
		cZ = cO
		c0 = cP
		c1 = cQ
		c2 = cR
		c3 = cS
		goto q
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	cT = cH
	cU = cJ
	cV = cK
	cW = cL
	cX = cM
	cY = cN
	cZ = cO
	c0 = cP
	c1 = cQ
	c2 = cR
	c3 = cS
	goto q
i:
	if bH == 0 {
		cT = bG
		cU = bI
		cV = bJ
		cW = bK
		cX = bL
		cY = bM
		cZ = bN
		c0 = bO
		c1 = bP
		c2 = bQ
		c3 = bR
		goto q
	}
	cH = bG
	cI = bH
	cJ = bI
	cK = bJ
	cL = bK
	cM = bL
	cN = bM
	cO = bN
	cP = bO
	cQ = bP
	cR = bQ
	cS = bR
	goto O
j:
	nh = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nh {
		bG = aZ
		bH = a0
		bI = a1
		bJ = a2
		bK = a3
		bL = a4
		bM = a5
		bN = a6
		bO = a7
		bP = a8
		bQ = a9
		bR = bb
		goto i
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ni
	if ni != 0 {
		bG = aZ
		bH = a0
		bI = a1
		bJ = a2
		bK = a3
		bL = a4
		bM = a5
		bN = a6
		bO = a7
		bP = a8
		bQ = a9
		bR = bb
		goto i
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	bG = aZ
	bH = a0
	bI = a1
	bJ = a2
	bK = a3
	bL = a4
	bM = a5
	bN = a6
	bO = a7
	bP = a8
	bQ = a9
	bR = bb
	goto i
P:
	if eo == 0 {
		bG = ed
		bH = ee
		bI = ef
		bJ = eg
		bK = eh
		bL = ei
		bM = ej
		bN = ek
		bO = el
		bP = em
		bQ = en
		bR = ep
		goto i
	}
	aZ = ed
	a0 = ee
	a1 = ef
	a2 = eg
	a3 = eh
	a4 = ei
	a5 = ej
	a6 = ek
	a7 = el
	a8 = em
	a9 = en
	ba = eo
	bb = ep
	goto j
al:
	aF = 0
	ed = nc
	ee = nd
	ef = aF
	eg = ne
	eh = aF
	ei = aF
	ej = aF
	ek = aF
	el = aF
	em = aF
	en = aF
	eo = nf
	ep = ng
	goto P
am:
	nb = 0
	nc = m8
	nd = nb
	ne = m9
	nf = na
	ng = nb
	goto al
ct:
	fT = 0
	fU = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if fT <= fU {
		fV = fU
		goto cu
	}
	m8 = fT
	m9 = 488
	na = G
	goto am
b:
	on = m.G26
	if d == on {
		goto an
	}
	oo = m.G14
	if d == oo {
		goto an
	}
	op = m.G5
	if d != op {
		goto cz
	}
an:
	oq = m.G26
	f9 = base.B2i32(d == oq)
cA:
	if f9 == 0 {
		goto r
	}
	or = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[7])))
	os = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if gb == 0 {
		goto cB
	}
	ot = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, l0, ga)
	a = m.M
	aK = ot
cC:
	if aK != 0 {
		goto cD
	}
	m3 = de
	m4 = 492
cE:
	m5 = m3
	m6 = m4
	m7 = 0
cF:
	bF = 0
	o = m5
	p = m6
	q = e
	r = f
	s = m7
	t = bF
	u = bF
	v = bF
	w = bF
	x = bF
	y = bF
	z = d
	goto a
Q:
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	d = df
	goto b
cy:
	od = m.G26
	if F == od {
		goto ao
	}
	oe = m.G14
	if F == oe {
		goto ao
	}
	of = m.G5
	if F != of {
		goto cG
	}
ao:
	og = m.G26
	f1 = base.B2i32(F == og)
cH:
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	if f1 == 0 {
		goto cI
	}
	if 1073741823 < aI {
		goto ap
	}
	f2 = aI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f2
	if f2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ap:
	oh = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[8])))
	oi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(oi)+72))
	if f4 == 0 {
		goto cJ
	}
	oj = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, l1, f3)
	a = m.M
	aJ = oj
cK:
	if aJ != 0 {
		goto cL
	}
	fJ = 490
	goto ai
cv:
	if 1073741823 < aH {
		d = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aH + 1
	if aH == 1073741823 {
		d = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aH
	if aH == 0 {
		df = G
		goto Q
	}
	d = G
	goto b
cw:
	oc = m.Env.PyObject_GetAttr(m, l1, fX)
	a = m.M
	F = oc
	goto cx
cG:
	fZ = 0
	f0 = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if fZ <= f0 {
		f1 = f0
		goto cH
	}
	m8 = fZ
	m9 = 489
	na = F
	goto am
cL:
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[3])))
	aq = Fn465(m, aJ, om)
	a = m.M
	if aq != 0 {
		goto cM
	}
	Q = 0
	aZ = Q
	a0 = Q
	a1 = Q
	a2 = 490
	a3 = Q
	a4 = Q
	a5 = Q
	a6 = Q
	a7 = Q
	a8 = Q
	a9 = Q
	ba = aJ
	bb = Q
	goto j
cI:
	if 1073741823 < aI {
		d = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aI + 1
	if aI == 1073741823 {
		d = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aI
	if aI == 0 {
		df = F
		goto Q
	}
	d = F
	goto b
cJ:
	ok = m.Env.PyObject_GetAttr(m, l1, f3)
	a = m.M
	aJ = ok
	goto cK
cM:
	f5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f5 {
		goto aq
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f6
	if f6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aq:
	ce = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ce {
		d = aq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ce + 1
	if ce == 1073741823 {
		d = aq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ce
	if ce != 0 {
		d = aq
		goto b
	}
	df = aq
	goto Q
cz:
	f7 = 0
	f8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if f7 <= f8 {
		f9 = f8
		goto cA
	}
	m5 = 0
	m6 = 491
	m7 = f7
	goto cF
r:
	gk = 0
	c = m.Env.PyList_New(m, gk)
	a = m.M
	if c != 0 {
		goto cN
	}
	m3 = gk
	m4 = 494
	goto cE
cB:
	ou = m.Env.PyObject_GetAttr(m, l0, ga)
	a = m.M
	aK = ou
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	ov = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[9])))
	if aL == er {
		gh = aK
		goto cO
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gc {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gc + 1
cP:
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[10])))
	dg = m.Env.PyObject_Vectorcall(m, ox, b+52, int32(-2147483648), aL)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gd {
		goto ar
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ge
	if ge != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ar:
	gf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gf {
		goto as
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gg
	if gg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
as:
	if dg != 0 {
		goto cQ
	}
	gh = 0
cO:
	nc = d
	nd = 0
	ne = 492
	nf = gh
	ng = er
	goto al
cQ:
	gi = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gi {
		goto r
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = gj
	if gj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	goto r
cN:
	oy = m.G26
	if A == oy {
		goto at
	}
	oz = m.G14
	if A == oz {
		goto at
	}
	oA = m.G5
	if A != oA {
		goto cR
	}
at:
	oB = m.G26
	gn = base.B2i32(A == oB)
cS:
	if gn != 0 {
		goto cT
	}
	cf = 0
	g = cf
	h = cf
	i = cf
	j = cf
	k = cf
cU:
	rn = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[11])))
	ro = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(ro)+72))
	if jl == 0 {
		goto cV
	}
	rp = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, l1, jk)
	a = m.M
	aS = rp
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	if aS != 0 {
		goto cX
	}
	mA = g
	mB = 517
	mC = h
	mD = i
	mE = j
	mF = k
cY:
	mG = 0
	o = mA
	p = mB
	q = e
	r = f
	s = mC
	t = mD
	u = mG
	v = mG
	w = mE
	x = mF
	y = c
	z = d
	goto a
f:
	m1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < m1 {
		goto au
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = m2
	if m2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
au:
	ed = d
	ee = bu
	ef = bv
	eg = bw
	eh = bx
	ei = by
	ej = bz
	ek = bA
	el = bB
	em = bC
	en = c
	eo = bD
	ep = bE
	goto P
av:
	ec = 0
	aE = mT
	bu = mU
	bv = ec
	bw = mV
	bx = ec
	by = ec
	bz = ec
	bA = mW
	bB = mX
	bC = mY
	bD = mZ
	bE = m0
	goto f
aw:
	mT = mM
	mU = mN
	mV = mO
	mW = 0
	mX = mP
	mY = mQ
	mZ = mR
	m0 = mS
	goto av
ax:
	mM = mH
	mN = mI
	mO = mJ
	mP = n
	mQ = 0
	mR = mK
	mS = mL
	goto aw
ay:
	mz = 0
	mA = au
	mB = 505
	mC = mz
	mD = mz
	mE = n
	mF = ak
	goto cY
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	g = av
	h = aw
	i = ax
	j = ay
	k = az
	goto cU
s:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	av = dO
	aw = dP
	ax = dQ
	ay = dR
	az = dS
	goto c
cZ:
	jd = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jd {
		goto az
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = je
	if je != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
az:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jf <= dL {
		goto aA
	}
	if dL <= jf>>1 {
		goto aA
	}
	jg = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jg {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jg + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dL + 1
	rl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(rl+dL<<2))) = dK
c1:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jh = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if jh <= 1073741823 {
		goto c2
	}
	ji = 0
	av = au
	aw = ji
	ax = ji
	ay = n
	az = ak
	goto c
aB:
	eY = 0
	aE = i6
	bu = i7
	bv = i8
	bw = i9
	bx = eY
	by = eY
	bz = eY
	bA = eE
	bB = n
	bC = ja
	bD = jb
	bE = jc
	goto f
t:
	eW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	q9 = m.G33
	if eW != q9 {
		goto c3
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < i4 {
		aR = A
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = i4 + 1
	aR = A
aC:
	i5 = m.Env.PyObject_Format(m, ak, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i5
	if i5 != 0 {
		goto cZ
	}
	eX = 0
	i6 = aR
	i7 = eX
	i8 = au
	i9 = 505
	ja = ak
	jb = eX
	jc = eX
	goto aB
aD:
	cy = 0
	aZ = d
	a0 = U
	a1 = B
	a2 = 504
	a3 = cy
	a4 = cy
	a5 = cy
	a6 = cy
	a7 = n
	a8 = cy
	a9 = c
	ba = L
	bb = H
	goto j
aE:
	iN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iN {
		goto aF
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iO
	if iO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aF:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eU
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iQ
	q4 = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	iR = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	cx = 7
	q5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	q6 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	q7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	q8 = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(eU)+16))
	dG = 25
	dH = 31
	dI = 2
	iT = *(*int32)(unsafe.Add(a, uint32(U)+16))
	iU = *(*int32)(unsafe.Add(a, uint32(L)+16))
	iV = Fn462(m, b+48, cx, q5+q6+q7+q8+3, iS<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(iS)>>(uint(dI)%32))&cx|(iT<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(iT)>>(uint(dI)%32))&cx|(iU<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(iU)>>(uint(dI)%32))&cx|(iR<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(iR)>>(uint(dI)%32))&cx))))
	a = m.M
	if iV == 0 {
		goto aD
	}
	iW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iW {
		goto aG
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iX
	if iX != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aG:
	iY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iY {
		goto aH
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iZ
	if iZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	i0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i0 {
		goto aI
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i1
	if i1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i2 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < i2 {
		goto aJ
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = i3
	if i3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	au = B
	ak = iV
	goto t
R:
	i6 = eP
	i7 = eQ
	i8 = B
	i9 = eR
	ja = 0
	jb = eS
	jc = eT
	goto aB
u:
	qD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(qD) < 2 {
		goto c4
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)+20))
	iF = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < iF {
		K = dB
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = iF + 1
	K = dB
aK:
	eM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	qE = m.G33
	if eM != qE {
		goto c5
	}
	iH = *(*int32)(unsafe.Add(a, uint32(K)))
	if iH <= 1073741823 {
		goto c6
	}
	U = K
S:
	qR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(qR) < 4 {
		goto c7
	}
	dE = *(*int32)(unsafe.Add(a, uint32(B)+28))
	iK = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < iK {
		N = dE
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = iK + 1
	N = dE
aL:
	eO = *(*int32)(unsafe.Add(a, uint32(N)+4))
	qS = m.G33
	if eO != qS {
		goto c8
	}
	iM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iM {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = iM + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto aE
aM:
	if 1073741823 < eL {
		L = dA
		goto u
	}
	iE = eL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iE
	if iE != 0 {
		L = dA
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	L = dA
	goto u
da:
	qC = *(*int32)(unsafe.Add(a, uint32(J)))
	eL = qC
	dA = dz
	goto aM
aN:
	iD = 0
	eP = iA
	eQ = iD
	eR = iB
	eS = iD
	eT = iC
	goto R
T:
	eK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qq = m.G33
	if eK != qq {
		goto db
	}
	iy = *(*int32)(unsafe.Add(a, uint32(J)))
	if iy <= 1073741823 {
		goto dc
	}
	L = J
	goto u
aO:
	cw = 0
	bS = d
	bT = iv
	bU = iw
	bV = cw
	bW = cw
	bX = cw
	bY = cw
	bZ = n
	b0 = cw
	b1 = c
	b2 = ix
	goto p
U:
	eI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	qc = m.G33
	if eI != qc {
		goto dd
	}
	iq = *(*int32)(unsafe.Add(a, uint32(I)))
	if iq <= 1073741823 {
		goto de
	}
	H = I
V:
	qp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(qp) < 3 {
		goto df
	}
	dy = *(*int32)(unsafe.Add(a, uint32(B)+24))
	it = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < it {
		J = dy
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = it + 1
	J = dy
	goto T
k:
	dv = 0
	o = ct
	p = cu
	q = e
	r = f
	s = cv
	t = dv
	u = dv
	v = dv
	w = n
	x = dv
	y = c
	z = d
	goto a
l:
	ct = cr
	cu = cs
	cv = 0
	goto k
dg:
	pO = m.G5
	pP = Fn299(m, Z, pO, b+48)
	a = m.M
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(Z)+60)) = uint8(eE)
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if S != 0 {
		goto dh
	}
	dr = 0
	mT = Z
	mU = dr
	mV = 500
	mW = eE
	mX = n
	mY = dr
	mZ = dr
	m0 = dr
	goto av
W:
	hI = 500
	hJ = m.G1
	Fn277(m, hJ+36277, hI, hJ+2009)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hK {
		cr = bc
		cs = hI
		goto l
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hL
	hM = 500
	at = 0
	if hL == at {
		fy = at
		fz = hM
		fA = at
		fB = at
		fC = at
		fD = at
		fE = n
		fF = at
		fG = c
		fH = d
		fI = cn
		goto N
	}
	cr = at
	cs = hM
	goto l
aP:
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = n
	hE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hE {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hE + 1
di:
	pD = m.G2
	cm = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[14])))
	pF = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[15])))
	pG = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[16])))
	pH = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[17])))
	pI = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[18])))
	Z = Fn467(m, pE, pD+27, pF, aN, pG, pH, pI)
	a = m.M
	if Z == 0 {
		cn = aN
		goto W
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hF {
		goto aQ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hG
	if hG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aQ:
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+60)))
	pK = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+60)) = uint8(pK)
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eD
	if pJ == eD {
		goto dg
	}
	pL = m.G1
	pM = m.G34
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	m.Env.PyErr_SetString(m, pN, pL+58330)
	a = m.M
	hH = 0
	mH = Z
	mI = hH
	mJ = 500
	mK = hH
	mL = eD
	goto ax
m:
	dq = 0
	o = ci
	p = cj
	q = e
	r = f
	s = ck
	t = cl
	u = dq
	v = dq
	w = dq
	x = dq
	y = c
	z = d
	goto a
v:
	ci = hg
	cj = 512
	ck = X
	cl = 0
	goto m
aR:
	hD = 0
	av = hA
	aw = hB
	ax = hC
	ay = hD
	az = hD
	goto c
d:
	hz = 0
	ci = ar
	cj = as
	ck = hz
	cl = hz
	goto m
cR:
	gl = 0
	gm = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if gl <= gm {
		gn = gm
		goto cS
	}
	ar = gl
	as = 496
	goto d
cT:
	oC = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[4])))
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(oD)+72))
	if gq == 0 {
		goto dj
	}
	oE = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, l0, gp)
	a = m.M
	R = oE
dk:
	bc = 0
	if R != 0 {
		goto dl
	}
	ar = bc
	as = 497
	goto d
dj:
	oF = m.Env.PyObject_GetAttr(m, l0, gp)
	a = m.M
	R = oF
	goto dk
dl:
	oG = m.G26
	if R == oG {
		goto aS
	}
	oH = m.G14
	if R == oH {
		goto aS
	}
	oI = m.G5
	if R != oI {
		goto dm
	}
aS:
	oJ = m.G26
	gt = base.B2i32(R == oJ)
dn:
	gu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gu {
		goto aT
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gv
	if gv != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	oK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(oK)+72))
	if gt == 0 {
		goto do
	}
	oL = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[19])))
	if di == 0 {
		goto dp
	}
	oM = m.T0[di].(func(*base.Module, int32, int32) int32)(m, l1, gw)
	a = m.M
	n = oM
dq:
	if n != 0 {
		goto dr
	}
	ar = bc
	as = 499
	goto d
dm:
	gr = 0
	gs = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if gr <= gs {
		gt = gs
		goto dn
	}
	dh = 0
	mM = R
	mN = dh
	mO = 497
	mP = dh
	mQ = dh
	mR = dh
	mS = gr
	goto aw
do:
	o0 = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[5])))
	if di == 0 {
		goto ds
	}
	o1 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, l1, gR)
	a = m.M
	ah = o1
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	gS = 509
	if ah == 0 {
		ar = bc
		as = gS
		goto d
	}
	o3 = m.G26
	if ah == o3 {
		goto aU
	}
	o4 = m.G14
	if ah == o4 {
		goto aU
	}
	o5 = m.G5
	if ah != o5 {
		goto du
	}
aU:
	o6 = m.G26
	dm = ah
	gV = base.B2i32(ah != o6)
dv:
	gW = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gW {
		goto aV
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = gX
	if gX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
aV:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ev
	if gV != 0 {
		goto dw
	}
	o8 = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[20])))
	o9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(o9)+72))
	if gZ == 0 {
		goto dx
	}
	pa = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, l1, gY)
	a = m.M
	be = pa
dy:
	if be != 0 {
		goto dz
	}
	ar = 0
	as = 510
	goto d
dp:
	oN = m.Env.PyObject_GetAttr(m, l1, gw)
	a = m.M
	n = oN
	goto dq
dr:
	es = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < es {
		gy = es
		goto dA
	}
	gx = es + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = gx
	gy = gx
dA:
	oO = m.G26
	if n == oO {
		goto aW
	}
	oP = m.G14
	if n == oP {
		goto aW
	}
	oQ = m.G5
	if n != oQ {
		goto dB
	}
aW:
	oR = m.G26
	et = gy
	gC = base.B2i32(n != oR)
dC:
	if 1073741823 < et {
		goto aX
	}
	gD = et + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gD
	if gD != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	if gC != 0 {
		goto dD
	}
	gE = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[21])))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[22])))
	if gF < 1 {
		goto aY
	}
	oT = *(*int32)(unsafe.Add(a, uint32(dj)+16))
	if oT != 16 {
		goto aY
	}
	gG = m.G1
	gH = gF + -1
	*(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[22]))) = gH
	cg = *(*int32)(unsafe.Add(a, uint32(gG+907940+gH<<2)+2944))
	nP = 0
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = nP
	*(*int64)(unsafe.Add(a, uint32(cg))) = nP
	oU = m.Env.PyObject_Init(m, cg, dj)
	a = m.M
	m.Env.PyObject_GC_Track(m, cg)
	a = m.M
	aN = cg
	goto aP
dB:
	gz = 0
	gA = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if !(gz <= gA) {
		gB = 0
		mH = n
		mI = gB
		mJ = 499
		mK = gB
		mL = gz
		goto ax
	}
	oS = *(*int32)(unsafe.Add(a, uint32(n)))
	et = oS
	gC = base.B2i32(gA == 0)
	goto dC
dD:
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[6])))
	bd = m.Env.PyNumber_Multiply(m, oX, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bd
	gM = 507
	if bd == 0 {
		cr = bc
		cs = gM
		goto l
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gN <= dk {
		goto aZ
	}
	if dk <= gN>>1 {
		goto aZ
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gO {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gO + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dk + 1
	oY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(oY+dk<<2))) = bd
dF:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gP = *(*int32)(unsafe.Add(a, uint32(eu)))
	if gP <= 1073741823 {
		goto dG
	}
	dl = 0
	av = dl
	aw = dl
	ax = dl
	ay = n
	az = dl
	goto c
aY:
	oV = *(*int32)(unsafe.Add(a, uint32(dj)+152))
	gI = m.T0[oV].(func(*base.Module, int32, int32) int32)(m, dj, 0)
	a = m.M
	if gI != 0 {
		aN = gI
		goto aP
	}
	gJ = m.G5
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < gK {
		cn = gJ
		goto W
	}
	gL = m.G5
	*(*int32)(unsafe.Add(a, uint32(gL))) = gK + 1
	cn = gL
	goto W
aZ:
	oZ = m.Env.PyList_Append(m, c, bd)
	a = m.M
	if oZ == -1 {
		cr = bc
		cs = gM
		goto l
	}
	goto dF
dG:
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = gQ
	ag = 0
	if gQ == ag {
		dN = eu
		dO = ag
		dP = ag
		dQ = ag
		dR = n
		dS = ag
		goto s
	}
	av = ag
	aw = ag
	ax = ag
	ay = n
	az = ag
	goto c
ds:
	o2 = m.Env.PyObject_GetAttr(m, l1, gR)
	a = m.M
	ah = o2
	goto dt
du:
	gT = 0
	gU = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if gU < gT {
		ar = gT
		as = gS
		goto d
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dm = o7
	gV = base.B2i32(gU == 0)
	goto dv
dw:
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[6])))
	bh = m.Env.PyNumber_Multiply(m, pA, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	hu = 515
	if bh == 0 {
		ar = ev
		as = hu
		goto d
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hv <= dp {
		goto a0
	}
	if dp <= hv>>1 {
		goto a0
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hw {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hw + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dp + 1
	pB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(pB+dp<<2))) = bh
dI:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hx = *(*int32)(unsafe.Add(a, uint32(eB)))
	if hx <= 1073741823 {
		goto dJ
	}
	eC = 0
	hA = eC
	hB = eC
	hC = eC
	goto aR
dx:
	pb = m.Env.PyObject_GetAttr(m, l1, gY)
	a = m.M
	be = pb
	goto dy
dz:
	g0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g0 {
		goto a1
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = g1
	if g1 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a1:
	pc = m.G5
	if be == pc {
		goto dK
	}
	g2 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[23])))
	g3 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741824 <= g3 {
		ai = ew
		goto a2
	}
	g6 = ew
	g7 = g3
	g8 = g2 + 908572
dL:
	*(*int32)(unsafe.Add(a, uint32(g6))) = g7 + 1
	pd = *(*int32)(unsafe.Add(a, uint32(g8)))
	ai = pd
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	pe = m.G5
	if ai == pe {
		goto dM
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(g9)+84))
	pg = m.G33
	if g9 == pg {
		goto a3
	}
	if pf&268435456 == 0 {
		goto a3
	}
dM:
	ph = m.Env.PyNumber_Remainder(m, ai, A)
	a = m.M
	X = ph
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	if X != 0 {
		goto dO
	}
	ha = 0
	ci = ha
	cj = 511
	ck = ai
	cl = ha
	goto m
dK:
	g4 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[24])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < g5 {
		ai = ex
		goto a2
	}
	g6 = ex
	g7 = g5
	g8 = g4 + 908576
	goto dL
a3:
	pi = m.Env.PyUnicode_Format(m, ai, A)
	a = m.M
	X = pi
	goto dN
dO:
	hb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hb {
		goto a4
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hc
	if hc != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a4:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hd
	pj = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[20])))
	pk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(pk)+72))
	if hf == hd {
		goto dP
	}
	pl = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, l1, he)
	a = m.M
	bf = pl
dQ:
	hg = 0
	if bf == hg {
		goto v
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hh {
		goto a5
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hi
	if hi != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a5:
	pn = m.G5
	if bf != pn {
		goto dR
	}
	hj = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[25])))
	ey = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[26])))
	pp = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, po, ey, pp)
	a = m.M
	if ch == 0 {
		goto dS
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hk {
		aj = ch
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = hk + 1
	aj = ch
X:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dn
	bg = m.Env.PyNumber_Remainder(m, X, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	hp = 513
	if bg == dn {
		ci = dn
		cj = hp
		ck = X
		cl = aj
		goto m
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	do = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hq <= do {
		goto a6
	}
	if do <= hq>>1 {
		goto a6
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hr {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hr + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = do + 1
	px = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(px+do<<2))) = bg
dU:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hs = *(*int32)(unsafe.Add(a, uint32(eA)))
	if hs <= 1073741823 {
		goto dV
	}
	hA = 0
	hB = X
	hC = aj
	goto aR
dP:
	pm = m.Env.PyObject_GetAttr(m, l1, he)
	a = m.M
	bf = pm
	goto dQ
dR:
	pt = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[20])))
	pu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(pu)+72))
	if ho == 0 {
		goto dW
	}
	pv = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, l1, hn)
	a = m.M
	ez = pv
dX:
	if ez == 0 {
		goto v
	}
	aj = ez
	goto X
dS:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto dY
	}
	pq = m.G20
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_GivenExceptionMatches(m, hl, pr)
	a = m.M
	if ps == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dY:
	hm = Fn278(m, ey)
	a = m.M
	if hm == 0 {
		goto v
	}
	aj = hm
	goto X
dW:
	pw = m.Env.PyObject_GetAttr(m, l1, hn)
	a = m.M
	ez = pw
	goto dX
a6:
	py = m.Env.PyList_Append(m, c, bg)
	a = m.M
	if py == -1 {
		ci = dn
		cj = hp
		ck = X
		cl = aj
		goto m
	}
	goto dU
dV:
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = ht
	aM = 0
	if ht == aM {
		dN = eA
		dO = aM
		dP = X
		dQ = aj
		dR = aM
		dS = aM
		goto s
	}
	av = aM
	aw = X
	ax = aj
	ay = aM
	az = aM
	goto c
a0:
	pC = m.Env.PyList_Append(m, c, bh)
	a = m.M
	if pC == -1 {
		ar = ev
		as = hu
		goto d
	}
	goto dI
dJ:
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = hy
	Y = 0
	if hy != 0 {
		av = Y
		aw = Y
		ax = Y
		ay = Y
		az = Y
		goto c
	}
	dN = eB
	dO = Y
	dP = Y
	dQ = Y
	dR = Y
	dS = Y
	goto s
dh:
	hN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hN {
		goto a7
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hO
	if hO != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a7:
	pQ = m.G26
	if S == pQ {
		goto a8
	}
	pR = m.G14
	if S == pR {
		goto a8
	}
	pS = m.G5
	if S != pS {
		goto dZ
	}
a8:
	pT = m.G26
	hR = base.B2i32(S == pT)
d0:
	hS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hS {
		goto a9
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hT
	if hT != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a9:
	if hR == 0 {
		goto d1
	}
	hU = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[25])))
	eG = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[26])))
	pV = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, pU, eG, pV)
	a = m.M
	if co == 0 {
		goto d2
	}
	hV = 0
	hW = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hW {
		au = hV
		ak = co
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = hW + 1
	au = hV
	ak = co
	goto t
dZ:
	eF = 0
	hP = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if eF <= hP {
		hR = hP
		goto d0
	}
	hQ = 500
	aa = 0
	if S != 0 {
		bS = d
		bT = aa
		bU = hQ
		bV = aa
		bW = aa
		bX = aa
		bY = aa
		bZ = n
		b0 = eF
		b1 = c
		b2 = S
		goto p
	}
	c4 = d
	c5 = aa
	c6 = hQ
	c7 = aa
	c8 = aa
	c9 = aa
	da = aa
	db = n
	dc = eF
	dd = c
	goto h
d1:
	h1 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[27])))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[28])))
	if h2 < 1 {
		goto ba
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(ds)+16))
	if pZ != 28 {
		goto ba
	}
	h3 = m.G1
	h4 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[28]))) = h4
	aO = *(*int32)(unsafe.Add(a, uint32(h3+907940+h4<<2)+2980))
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = 0
	fL = 0
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = fL
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = fL
	*(*int64)(unsafe.Add(a, uint32(aO))) = fL
	p0 = m.Env.PyObject_Init(m, aO, ds)
	a = m.M
	m.Env.PyObject_GC_Track(m, aO)
	a = m.M
	aP = aO
d3:
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = n
	h9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h9 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = h9 + 1
d4:
	p2 = m.G2
	cp = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[14])))
	p4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[29])))
	p5 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[16])))
	p6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[17])))
	p7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[18])))
	T = Fn467(m, p3, p2+28, p4, aP, p5, p6, p7)
	a = m.M
	if T != 0 {
		goto d5
	}
	cq = aP
bb:
	ia = 503
	ib = m.G1
	Fn277(m, ib+36277, ia, ib+2009)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(cq)))
	if ic <= 1073741823 {
		goto d6
	}
	id = 0
	ct = id
	cu = ia
	cv = id
	goto k
d2:
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX == 0 {
		goto bc
	}
	pW = m.G20
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_GivenExceptionMatches(m, hX, pX)
	a = m.M
	if pY != 0 {
		goto d7
	}
	hY = 0
	ct = hY
	cu = 501
	cv = hY
	goto k
bc:
	hZ = 0
	h0 = Fn278(m, eG)
	a = m.M
	if h0 != 0 {
		au = hZ
		ak = h0
		goto t
	}
	ct = hZ
	cu = 501
	cv = 0
	goto k
d7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
w:
	qb = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if qb == 0 {
		goto d8
	}
	du = *(*int32)(unsafe.Add(a, uint32(B)+16))
	in = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < in {
		I = du
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = in + 1
	I = du
	goto U
bd:
	if 1073741823 < eH {
		B = dt
		goto w
	}
	im = eH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = im
	if im != 0 {
		B = dt
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	B = dt
	goto w
d9:
	il = m.Env.PySequence_Tuple(m, T)
	a = m.M
	if il != 0 {
		goto ea
	}
	iv = 0
	iw = 503
	ix = T
	goto aO
eb:
	ik = ih + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = ik
	eH = ik
	dt = T
	goto bd
d6:
	ii = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ii
	ij = 503
	aQ = 0
	if ii != 0 {
		cr = aQ
		cs = ij
		goto l
	}
	fy = aQ
	fz = ij
	fA = aQ
	fB = aQ
	fC = aQ
	fD = aQ
	fE = n
	fF = aQ
	fG = c
	fH = d
	fI = cq
	goto N
d5:
	ie = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ie {
		goto be
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ig
	if ig != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
be:
	p8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	p9 = m.G13
	if p8 != p9 {
		goto d9
	}
	ih = *(*int32)(unsafe.Add(a, uint32(T)))
	if ih <= 1073741823 {
		goto eb
	}
	B = T
	goto w
ba:
	p1 = *(*int32)(unsafe.Add(a, uint32(ds)+152))
	h5 = m.T0[p1].(func(*base.Module, int32, int32) int32)(m, ds, 0)
	a = m.M
	if h5 != 0 {
		aP = h5
		goto d3
	}
	h6 = m.G5
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < h7 {
		cq = h6
		goto bb
	}
	h8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h8))) = h7 + 1
	cq = h8
	goto bb
ea:
	qa = *(*int32)(unsafe.Add(a, uint32(T)))
	eH = qa
	dt = il
	goto bd
d8:
	io = 0
	ip = Fn437(m, B, io)
	a = m.M
	if ip != 0 {
		I = ip
		goto U
	}
	ct = B
	cu = 504
	cv = io
	goto k
bf:
	if 1073741823 < eJ {
		H = dx
		goto V
	}
	is = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = is
	if is != 0 {
		H = dx
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	H = dx
	goto V
dd:
	qd = m.G27
	if eI != qd {
		goto ec
	}
	qe = m.G27
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+44))
	qg = m.T0[qf].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	dw = qg
bg:
	if dw != 0 {
		goto ed
	}
	iA = I
	iB = 504
	iC = 0
	goto aN
de:
	ir = iq + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ir
	eJ = ir
	dx = I
	goto bf
ec:
	qh = m.G25
	if eI == qh {
		qi = m.G25
		qj = *(*int32)(unsafe.Add(a, uint32(qi)+44))
		qk = m.T0[qj].(func(*base.Module, int32) int32)(m, I)
		a = m.M
		dw = qk
		goto bg
	}
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[30])))
	qn = m.Env.PyObject_Format(m, I, qm)
	a = m.M
	dw = qn
	goto bg
ed:
	qo = *(*int32)(unsafe.Add(a, uint32(I)))
	eJ = qo
	dx = dw
	goto bf
df:
	iu = Fn437(m, B, 2)
	a = m.M
	if iu != 0 {
		J = iu
		goto T
	}
	iv = B
	iw = 504
	ix = H
	goto aO
db:
	qr = m.G27
	if eK != qr {
		goto ee
	}
	qs = m.G27
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+44))
	qu = m.T0[qt].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	dz = qu
bh:
	if dz != 0 {
		goto da
	}
	iA = J
	iB = 504
	iC = H
	goto aN
dc:
	iz = iy + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = iz
	eL = iz
	dA = J
	goto aM
ee:
	qv = m.G25
	if eK == qv {
		qw = m.G25
		qx = *(*int32)(unsafe.Add(a, uint32(qw)+44))
		qy = m.T0[qx].(func(*base.Module, int32) int32)(m, J)
		a = m.M
		dz = qy
		goto bh
	}
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[30])))
	qB = m.Env.PyObject_Format(m, J, qA)
	a = m.M
	dz = qB
	goto bh
c4:
	iG = Fn437(m, B, 1)
	a = m.M
	if iG != 0 {
		K = iG
		goto aK
	}
	bi = 0
	aZ = d
	a0 = bi
	a1 = B
	a2 = 504
	a3 = bi
	a4 = bi
	a5 = bi
	a6 = bi
	a7 = n
	a8 = bi
	a9 = c
	ba = L
	bb = H
	goto j
bi:
	if 1073741823 < eN {
		U = dD
		goto S
	}
	iJ = eN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iJ
	if iJ != 0 {
		U = dD
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	U = dD
	goto S
c5:
	qF = m.G27
	if eM != qF {
		goto ef
	}
	qG = m.G27
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+44))
	qI = m.T0[qH].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	dC = qI
bj:
	if dC != 0 {
		goto eg
	}
	eP = K
	eQ = 0
	eR = 504
	eS = L
	eT = H
	goto R
c6:
	iI = iH + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = iI
	dD = K
	eN = iI
	goto bi
ef:
	qJ = m.G25
	if eM == qJ {
		qK = m.G25
		qL = *(*int32)(unsafe.Add(a, uint32(qK)+44))
		qM = m.T0[qL].(func(*base.Module, int32) int32)(m, K)
		a = m.M
		dC = qM
		goto bj
	}
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[30])))
	qP = m.Env.PyObject_Format(m, K, qO)
	a = m.M
	dC = qP
	goto bj
eg:
	qQ = *(*int32)(unsafe.Add(a, uint32(K)))
	dD = dC
	eN = qQ
	goto bi
c7:
	iL = Fn437(m, B, 3)
	a = m.M
	if iL == 0 {
		goto aD
	}
	N = iL
	goto aL
c8:
	qT = m.G27
	if eO != qT {
		goto eh
	}
	qU = m.G27
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+44))
	qW = m.T0[qV].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	dF = qW
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dF
	if dF != 0 {
		goto aE
	}
	eP = N
	eQ = U
	eR = 504
	eS = L
	eT = H
	goto R
eh:
	qX = m.G25
	if eO == qX {
		qY = m.G25
		qZ = *(*int32)(unsafe.Add(a, uint32(qY)+44))
		q0 = m.T0[qZ].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		dF = q0
		goto bk
	}
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[30])))
	q3 = m.Env.PyObject_Format(m, N, q2)
	a = m.M
	dF = q3
	goto bk
c3:
	ra = m.G27
	if eW != ra {
		goto ei
	}
	rb = m.G27
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+44))
	rd = m.T0[rc].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	dJ = rd
bl:
	if dJ == 0 {
		goto ay
	}
	aR = dJ
	goto aC
ei:
	re = m.G25
	if eW == re {
		rf = m.G25
		rg = *(*int32)(unsafe.Add(a, uint32(rf)+44))
		rh = m.T0[rg].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		dJ = rh
		goto bl
	}
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[30])))
	rk = m.Env.PyObject_Format(m, A, rj)
	a = m.M
	dJ = rk
	goto bl
aA:
	rm = m.Env.PyList_Append(m, c, dK)
	a = m.M
	if rm == -1 {
		goto ay
	}
	goto c1
c2:
	jj = jh + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = jj
	dM = 0
	if jj != 0 {
		av = au
		aw = dM
		ax = dM
		ay = n
		az = ak
		goto c
	}
	dN = eZ
	dO = au
	dP = dM
	dQ = dM
	dR = n
	dS = ak
	goto s
cV:
	rq = m.Env.PyObject_GetAttr(m, l1, jk)
	a = m.M
	aS = rq
	goto cW
cX:
	jm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jm {
		goto bm
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jn
	if jn != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bm:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e0
	rr = m.G5
	if aS == rr {
		goto ej
	}
	rs = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[11])))
	rt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(rt)+72))
	if jp == 0 {
		goto ek
	}
	ru = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, l1, jo)
	a = m.M
	ab = ru
el:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	jq = 518
	jr = 0
	if ab != 0 {
		goto em
	}
	o = g
	p = jq
	q = e
	r = f
	s = h
	t = i
	u = jr
	v = 0
	w = j
	x = k
	y = c
	z = d
	goto a
Y:
	o = g
	p = 519
	q = e
	r = f
	s = h
	t = i
	u = bj
	v = 0
	w = j
	x = k
	y = c
	z = d
	goto a
Z:
	my = 0
	aE = ft
	bu = fu
	bv = g
	bw = fv
	bx = h
	by = i
	bz = fw
	bA = my
	bB = j
	bC = k
	bD = my
	bE = fx
	goto f
x:
	ft = d8
	fu = 0
	fv = d9
	fw = ea
	fx = eb
	goto Z
n:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[3])))
	jV = Fn469(m, e, r7)
	a = m.M
	if aB <= jV {
		goto en
	}
	o = g
	p = 523
	q = e
	r = f
	s = h
	t = i
	u = l
	v = aB
	w = j
	x = k
	y = c
	z = d
	goto a
bn:
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
	l = jU
	goto n
bo:
	r2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[31])))
	bl = m.Env.PyUnicode_Concat(m, r3, jI)
	a = m.M
	if bl == 0 {
		goto Y
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jJ = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < jJ {
		goto bp
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = jK
	if jK != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
bp:
	jL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jL
	jM = m.Env.PyObject_Format(m, bj, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jM
	if jM != 0 {
		goto eo
	}
	d8 = bl
	d9 = 519
	ea = bj
	eb = jL
	goto x
ej:
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[6])))
	bk = m.Env.PyNumber_Multiply(m, rZ, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	jD = 521
	if bk != 0 {
		goto ep
	}
	o = g
	p = jD
	q = e
	r = f
	s = h
	t = i
	u = e0
	v = 0
	w = j
	x = k
	y = c
	z = d
	goto a
ek:
	rv = m.Env.PyObject_GetAttr(m, l1, jo)
	a = m.M
	ab = rv
	goto el
em:
	e1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	rw = m.G33
	if e1 != rw {
		goto eq
	}
	js = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < js {
		aA = ab
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = js + 1
	rx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cz = rx
aa:
	if cz != 0 {
		aA = cz
		goto bq
	}
	o = g
	p = jq
	q = e
	r = f
	s = h
	t = i
	u = jr
	v = 0
	w = j
	x = k
	y = c
	z = d
	goto a
bq:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jt = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < jt {
		goto br
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = ju
	if ju != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
br:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jv
	jw = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = rJ
	rK = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	rL = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	jx = 2
	jy = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	jz = Fn462(m, b+36, 3, rL+jx, jy<<25>>31+int32(uint32(jy)>>(uint(jx)%32))&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jz
	if jz != 0 {
		goto er
	}
	dT = 0
	aE = aA
	bu = dT
	bv = g
	bw = 518
	bx = h
	by = i
	bz = dT
	bA = dT
	bB = j
	bC = k
	bD = dT
	bE = jv
	goto f
eq:
	ry = m.G27
	if e1 == ry {
		rz = m.G27
		rA = *(*int32)(unsafe.Add(a, uint32(rz)+44))
		rB = m.T0[rA].(func(*base.Module, int32) int32)(m, ab)
		a = m.M
		cz = rB
		goto aa
	}
	rC = m.G25
	if e1 == rC {
		rD = m.G25
		rE = *(*int32)(unsafe.Add(a, uint32(rD)+44))
		rF = m.T0[rE].(func(*base.Module, int32) int32)(m, ab)
		a = m.M
		cz = rF
		goto aa
	}
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[30])))
	rI = m.Env.PyObject_Format(m, ab, rH)
	a = m.M
	cz = rI
	goto aa
er:
	jA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jA {
		goto bs
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jB
	if jB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bs:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rM = m.G33
	if e3 != rM {
		goto es
	}
	jC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jC {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = jC + 1
et:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	jI = f
	goto bo
es:
	rN = m.G27
	if e3 != rN {
		goto eu
	}
	rO = m.G27
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+44))
	rQ = m.T0[rP].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cA = rQ
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	if cA != 0 {
		jI = cA
		goto bo
	}
	goto Y
eu:
	rR = m.G25
	if e3 == rR {
		rS = m.G25
		rT = *(*int32)(unsafe.Add(a, uint32(rS)+44))
		rU = m.T0[rT].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		cA = rU
		goto bt
	}
	rV = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[30])))
	rX = m.Env.PyObject_Format(m, f, rW)
	a = m.M
	cA = rX
	goto bt
ep:
	jE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jE <= dU {
		goto bu
	}
	if dU <= jE>>1 {
		goto bu
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jF {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = jF + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dU + 1
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(r0+dU<<2))) = bk
ew:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jG = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < jG {
		l = 0
		goto n
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = jH
	e5 = 0
	if jH == e5 {
		jT = e4
		jU = e5
		goto bn
	}
	l = e5
	goto n
bu:
	r1 = m.Env.PyList_Append(m, c, bk)
	a = m.M
	if r1 != -1 {
		goto ew
	}
	o = g
	p = jD
	q = e
	r = f
	s = h
	t = i
	u = e0
	v = 0
	w = j
	x = k
	y = c
	z = d
	goto a
eo:
	jN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jN {
		goto bv
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jO
	if jO != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bv:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jP <= dW {
		goto bw
	}
	if dW <= jP>>1 {
		goto bw
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < jQ {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = jQ + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dW + 1
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(r4+dW<<2))) = dV
ey:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jR = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < jR {
		l = bj
		goto n
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = jS
	if jS != 0 {
		l = bj
		goto n
	}
	jT = e7
	jU = bj
	goto bn
bw:
	r5 = m.Env.PyList_Append(m, c, dV)
	a = m.M
	if r5 == -1 {
		goto Y
	}
	goto ey
en:
	if jV == 0 {
		goto y
	}
	r8 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[8])))
	r9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(r9)+72))
	if jX == 0 {
		goto ez
	}
	sa = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, l1, jW)
	a = m.M
	dX = sa
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dX
	jY = 524
	if dX == 0 {
		o = g
		p = jY
		q = e
		r = f
		s = h
		t = i
		u = l
		v = aB
		w = j
		x = k
		y = c
		z = d
		goto a
	}
	aC = m.Env.PyObject_Repr(m, dX)
	a = m.M
	if aC == 0 {
		o = g
		p = jY
		q = e
		r = f
		s = h
		t = i
		u = l
		v = aB
		w = j
		x = k
		y = c
		z = d
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jZ = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < jZ {
		goto bx
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = j0
	if j0 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sc = m.G33
	if e9 != sc {
		goto eB
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j1 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j1 + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	j2 = e
eD:
	fa = 0
	j3 = 524
	so = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[31])))
	bm = m.Env.PyUnicode_Concat(m, sp, j2)
	a = m.M
	if bm == fa {
		d8 = aC
		d9 = j3
		ea = l
		eb = fa
		goto x
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j4 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < j4 {
		goto by
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = j5
	if j5 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
by:
	j6 = m.Env.PyObject_Format(m, aC, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j6
	if j6 == 0 {
		ft = aC
		fu = bm
		fv = j3
		fw = l
		fx = fa
		goto Z
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < j7 {
		goto bz
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = j8
	if j8 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bz:
	j9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < j9 {
		goto bA
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ka
	if ka != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bA:
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[33])))
	al = Fn470(m, b+76, sr)
	a = m.M
	if al != 0 {
		goto eE
	}
	o = g
	p = 524
	q = e
	r = f
	s = h
	t = i
	u = l
	v = 0
	w = j
	x = k
	y = c
	z = d
	goto a
ab:
	cH = d
	cI = fq
	cJ = g
	cK = fr
	cL = h
	cM = i
	cN = l
	cO = 0
	cP = j
	cQ = k
	cR = c
	cS = fs
	goto O
y:
	su = m.G26
	if l2 == su {
		goto bB
	}
	sv = m.G14
	if l2 == sv {
		goto bB
	}
	sw = m.G5
	if l2 != sw {
		goto eF
	}
bB:
	sx = m.G26
	kj = base.B2i32(l2 == sx)
eG:
	kk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kl = base.B2i32(dZ < kk) & base.B2i32(kk>>1 < dZ)
	if kj == 0 {
		goto eH
	}
	sy = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[34])))
	if kl == 0 {
		goto eI
	}
	km = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741824 <= km {
		fe = d0
		goto bC
	}
	fd = d0
	ko = km
eJ:
	*(*int32)(unsafe.Add(a, uint32(fd))) = ko + 1
	fe = fd
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dZ + 1
	sC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sC+dZ<<2))) = fe
bD:
	sD = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[35])))
	sE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(sE)+72))
	if kq == 0 {
		goto eK
	}
	sF = m.T0[kq].(func(*base.Module, int32, int32) int32)(m, l1, kp)
	a = m.M
	am = sF
eL:
	kr = 531
	if am == 0 {
		o = g
		p = kr
		q = e
		r = f
		s = h
		t = i
		u = l
		v = aB
		w = j
		x = k
		y = c
		z = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	ks = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ks {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ks + 1
eM:
	kt = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[25])))
	ff = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[36])))
	sI = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, sH, ff, sI)
	a = m.M
	if cC == 0 {
		goto eN
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ku {
		bn = cC
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ku + 1
	bn = cC
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	sM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = sM
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[37])))
	kx = 0
	an = m.Env.PyObject_VectorcallMethod(m, sO, b+24, int32(-2147483646), kx)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d2 == kx {
		goto ac
	}
	ky = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < ky {
		goto ac
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = kz
	if kz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	kA = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kA {
		goto bF
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = kB
	if kB != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bF:
	kC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kC {
		goto bG
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kD
	if kD != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bG:
	fg = 0
	if an == fg {
		o = g
		p = kr
		q = e
		r = f
		s = h
		t = i
		u = l
		v = fg
		w = j
		x = k
		y = c
		z = d
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kE <= d3 {
		goto bH
	}
	if d3 <= kE>>1 {
		goto bH
	}
	kF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kF {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = kF + 1
eO:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d3 + 1
	sP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sP+d3<<2))) = an
eP:
	kG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kG {
		goto bI
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kH
	if kH != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bI:
	sR = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[38])))
	sS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(sS)+72))
	if kJ == 0 {
		goto eQ
	}
	sT = m.T0[kJ].(func(*base.Module, int32, int32) int32)(m, l1, kI)
	a = m.M
	bo = sT
eR:
	if bo != 0 {
		goto eS
	}
	o = g
	p = 533
	q = e
	r = f
	s = h
	t = i
	u = l
	v = fg
	w = j
	x = k
	y = c
	z = d
	goto a
ez:
	sb = m.Env.PyObject_GetAttr(m, l1, jW)
	a = m.M
	dX = sb
	goto eA
eB:
	sd = m.G27
	if e9 != sd {
		goto eT
	}
	se = m.G27
	sf = *(*int32)(unsafe.Add(a, uint32(se)+44))
	sg = m.T0[sf].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cB = sg
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	if cB != 0 {
		j2 = cB
		goto eD
	}
	d8 = aC
	d9 = 524
	ea = l
	eb = 0
	goto x
eT:
	sh = m.G25
	if e9 == sh {
		si = m.G25
		sj = *(*int32)(unsafe.Add(a, uint32(si)+44))
		sk = m.T0[sj].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		cB = sk
		goto bJ
	}
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[30])))
	sn = m.Env.PyObject_Format(m, e, sm)
	a = m.M
	cB = sn
	goto bJ
eE:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kb = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < kb {
		goto bK
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = kc
	if kc != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
bK:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ke <= dY {
		goto bL
	}
	if dY <= ke>>1 {
		goto bL
	}
	kf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kf {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = kf + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dY + 1
	ss = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ss+dY<<2))) = al
eV:
	kg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kg {
		goto y
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kh
	if kh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto y
bL:
	st = m.Env.PyList_Append(m, c, al)
	a = m.M
	if st != -1 {
		goto eV
	}
	fq = al
	fr = 524
	fs = kd
	goto ab
eF:
	ki = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if 0 <= ki {
		kj = ki
		goto eG
	}
	o = g
	p = 526
	q = e
	r = f
	s = h
	t = i
	u = l
	v = 0
	w = j
	x = k
	y = c
	z = d
	goto a
eH:
	sA = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[39])))
	if kl == 0 {
		goto eW
	}
	kn = *(*int32)(unsafe.Add(a, uint32(d1)))
	if kn < 1073741824 {
		fd = d1
		ko = kn
		goto eJ
	}
	fe = d1
	goto bC
eI:
	sz = m.Env.PyList_Append(m, c, d0)
	a = m.M
	if sz != -1 {
		goto bD
	}
	o = g
	p = 527
	q = e
	r = f
	s = h
	t = i
	u = l
	v = aB
	w = j
	x = k
	y = c
	z = d
	goto a
eW:
	sB = m.Env.PyList_Append(m, c, d1)
	a = m.M
	if sB != -1 {
		goto bD
	}
	o = g
	p = 529
	q = e
	r = f
	s = h
	t = i
	u = l
	v = aB
	w = j
	x = k
	y = c
	z = d
	goto a
eK:
	sG = m.Env.PyObject_GetAttr(m, l1, kp)
	a = m.M
	am = sG
	goto eL
bM:
	d8 = am
	d9 = 531
	ea = l
	eb = 0
	goto x
eN:
	kv = m.Env.PyErr_Occurred(m)
	a = m.M
	if kv == 0 {
		goto eX
	}
	sJ = m.G20
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	sL = m.Env.PyErr_GivenExceptionMatches(m, kv, sK)
	a = m.M
	if sL == 0 {
		goto bM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eX:
	kw = Fn278(m, ff)
	a = m.M
	if kw == 0 {
		goto bM
	}
	bn = kw
	goto bE
bH:
	sQ = m.Env.PyList_Append(m, c, an)
	a = m.M
	if sQ != -1 {
		goto eP
	}
	fq = an
	fr = 531
	fs = 0
	goto ab
eQ:
	sU = m.Env.PyObject_GetAttr(m, l1, kI)
	a = m.M
	bo = sU
	goto eR
eS:
	kK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kK {
		goto bN
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kL
	if kL != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bN:
	sV = m.G5
	if bo == sV {
		W = 0
		goto o
	}
	sW = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[35])))
	sX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(sX)+72))
	if kN == 0 {
		goto eY
	}
	sY = m.T0[kN].(func(*base.Module, int32, int32) int32)(m, l1, kM)
	a = m.M
	aT = sY
eZ:
	if aT == 0 {
		goto bO
	}
	kO = m.Env.PyObject_Size(m, aT)
	a = m.M
	if kO == -1 {
		fp = aT
		goto ad
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kP {
		goto bP
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kQ
	if kQ != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bP:
	D = m.Env.PyLong_FromSsize_t(m, kO)
	a = m.M
	if D == 0 {
		goto bO
	}
	kR = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[25])))
	fh = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[36])))
	s1 = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, s0, fh, s1)
	a = m.M
	if cD == 0 {
		goto e0
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kS {
		O = cD
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = kS + 1
	O = cD
bQ:
	s5 = m.G5
	if D == s5 {
		goto e1
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	s7 = m.G27
	if s6 != s7 {
		goto ae
	}
	kV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 15 < uint32(kV) {
		goto e2
	}
	kW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if 15 < uint32(kW) {
		goto bR
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	kX = s8 * (1 - kW&3)
	if kX != 0 {
		goto e3
	}
	kY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kY {
		E = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = kY + 1
	E = D
e:
	if E != 0 {
		goto e4
	}
	ft = O
	fu = D
	fv = 537
	fw = l
	fx = 0
	goto Z
bO:
	o = g
	p = 537
	q = e
	r = f
	s = h
	t = i
	u = l
	v = 0
	w = j
	x = k
	y = c
	z = d
	goto a
ad:
	fq = fp
	fr = 537
	fs = 0
	goto ab
g:
	aZ = d
	a0 = bq
	a1 = g
	a2 = br
	a3 = h
	a4 = i
	a5 = l
	a6 = bs
	a7 = j
	a8 = k
	a9 = c
	ba = bt
	bb = 0
	goto j
bS:
	fo = 0
	aE = aD
	bu = fo
	bv = g
	bw = 538
	bx = h
	by = i
	bz = l
	bA = C
	bB = j
	bC = k
	bD = fo
	bE = fo
	goto f
o:
	l4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l4
	l5 = 542
	tU = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[6])))
	ac = m.Env.PyUnicode_Join(m, tV, c)
	a = m.M
	if ac == l4 {
		o = g
		p = l5
		q = e
		r = f
		s = h
		t = i
		u = l
		v = W
		w = j
		x = k
		y = c
		z = d
		goto a
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < l6 {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = l6 + 1
e5:
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l7
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = m.Env.PyObject_VectorcallMethod(m, tX, b+24, int32(-2147483647), l7)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < l8 {
		goto af
	}
	fn = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fn
	if fn != 0 {
		ma = fn
		goto e6
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < l9 {
		goto af
	}
	ma = l9
e6:
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mb
	if mb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	if ad == 0 {
		o = g
		p = l5
		q = e
		r = f
		s = h
		t = i
		u = l
		v = W
		w = j
		x = k
		y = c
		z = d
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	tY = m.G33
	if mc == tY {
		goto bT
	}
	tZ = m.G5
	if ad == tZ {
		goto bT
	}
	md = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(mc)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = md + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t0
	t1 = m.G16
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	t3 = m.Env.PyErr_Format(m, t2, md+28825, b)
	a = m.M
e7:
	mg = 542
	if ad != 0 {
		bS = d
		bT = g
		bU = mg
		bV = h
		bW = i
		bX = l
		bY = W
		bZ = j
		b0 = k
		b1 = c
		b2 = ad
		goto p
	}
	c4 = d
	c5 = g
	c6 = mg
	c7 = h
	c8 = i
	c9 = l
	da = W
	db = j
	dc = k
	dd = c
	goto h
eY:
	sZ = m.Env.PyObject_GetAttr(m, l1, kM)
	a = m.M
	aT = sZ
	goto eZ
e0:
	kT = m.Env.PyErr_Occurred(m)
	a = m.M
	if kT == 0 {
		goto e8
	}
	s2 = m.G20
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = m.Env.PyErr_GivenExceptionMatches(m, kT, s3)
	a = m.M
	if s4 == 0 {
		fp = D
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e8:
	kU = Fn278(m, fh)
	a = m.M
	if kU == 0 {
		fp = D
		goto ad
	}
	O = kU
	goto bQ
e1:
	tf = m.G5
	tg = m.Env.PyNumber_Subtract(m, tf, O)
	a = m.M
	E = tg
	goto e
ae:
	te = Fn471(m, D, O, 0)
	a = m.M
	E = te
	goto e
bR:
	tc = m.G27
	k0 = *(*int32)(unsafe.Add(a, uint32(tc)+48))
	if k0 == 0 {
		goto ae
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	if k1 == 0 {
		goto ae
	}
	td = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, D, O)
	a = m.M
	E = td
	goto e
e2:
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if tb&1 == 0 {
		goto bR
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kZ {
		E = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = kZ + 1
	E = D
	goto e
e3:
	s9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ta = m.Env.PyLong_FromSsize_t(m, s9*(1-kV&3)-kX)
	a = m.M
	E = ta
	goto e
e4:
	k2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < k2 {
		goto bU
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = k3
	if k3 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bU:
	k4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < k4 {
		goto bV
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = k5
	if k5 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bV:
	fi = 537
	k6 = 0
	bp = m.Env.PyLong_FromLong(m, k6)
	a = m.M
	if bp == 0 {
		bq = 0
		br = fi
		bs = k6
		bt = E
		goto g
	}
	k7 = 0
	k8 = Fn469(m, E, bp)
	a = m.M
	if k8 < k7 {
		bq = bp
		br = fi
		bs = k7
		bt = E
		goto g
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < k9 {
		goto bW
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = la
	if la != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bW:
	if k8 == 0 {
		goto e9
	}
	lb = *(*int32)(unsafe.Add(a, uint32(E)))
	if lb <= 1073741823 {
		goto fa
	}
	C = E
z:
	ti = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[38])))
	tj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(tj)+72))
	if lh == 0 {
		goto fb
	}
	tk = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, l1, lg)
	a = m.M
	aU = tk
fc:
	if aU != 0 {
		goto fd
	}
	o = g
	p = 538
	q = e
	r = f
	s = h
	t = i
	u = l
	v = C
	w = j
	x = k
	y = c
	z = d
	goto a
bX:
	if 1073741823 < fj {
		goto bY
	}
	lf = fj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lf
	if lf != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bY:
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		C = ao
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cE + 1
	if cE == 1073741823 {
		C = ao
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cE
	if cE != 0 {
		C = ao
		goto z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	C = ao
	goto z
e9:
	ld = 0
	le = m.Env.PyLong_FromLong(m, ld)
	a = m.M
	if le != 0 {
		goto fe
	}
	bq = ld
	br = fi
	bs = 0
	bt = E
	goto g
fa:
	lc = lb + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = lc
	fj = lc
	ao = E
	goto bX
fe:
	th = *(*int32)(unsafe.Add(a, uint32(E)))
	fj = th
	ao = le
	goto bX
fb:
	tl = m.Env.PyObject_GetAttr(m, l1, lg)
	a = m.M
	aU = tl
	goto fc
fd:
	li = m.Env.PyObject_Repr(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = li
	if li == 0 {
		cH = d
		cI = aU
		cJ = g
		cK = 538
		cL = h
		cM = i
		cN = l
		cO = C
		cP = j
		cQ = k
		cR = c
		cS = 0
		goto O
	}
	lj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lj {
		goto bZ
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lk
	if lk != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bZ:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ll = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ll {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ll + 1
ff:
	lm = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[25])))
	fk = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[41])))
	tn = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, tm, fk, tn)
	a = m.M
	if cF == 0 {
		goto fg
	}
	ln = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ln {
		aV = cF
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ln + 1
	aV = cF
b0:
	lq = 0
	cG = Fn472(m, aV, C, lq)
	a = m.M
	if cG != 0 {
		goto fh
	}
	aE = aD
	bu = aV
	bv = g
	bw = 538
	bx = h
	by = i
	bz = l
	bA = C
	bB = j
	bC = k
	bD = 0
	bE = lq
	goto f
fg:
	lo = m.Env.PyErr_Occurred(m)
	a = m.M
	if lo == 0 {
		goto fi
	}
	to = m.G20
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	tq = m.Env.PyErr_GivenExceptionMatches(m, lo, tp)
	a = m.M
	if tq == 0 {
		goto bS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fi:
	lp = Fn278(m, fk)
	a = m.M
	if lp == 0 {
		goto bS
	}
	aV = lp
	goto b0
fh:
	lr = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lr {
		goto b1
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ls
	if ls != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cG
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	P = m.Env.PyObject_VectorcallMethod(m, ts, b+24, int32(-2147483646), int32(0))
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lt {
		goto b2
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lu
	if lu != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b2:
	lv = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < lv {
		goto b3
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = lw
	if lw != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
b3:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lx = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lx {
		goto b4
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = ly
	if ly != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if P == 0 {
		o = g
		p = 538
		q = e
		r = f
		s = h
		t = i
		u = l
		v = C
		w = j
		x = k
		y = c
		z = d
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	tt = m.G33
	if lz == tt {
		goto b5
	}
	tu = m.G5
	if P == tu {
		goto b5
	}
	lA = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(lz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lA + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tv
	tw = m.G16
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	ty = m.Env.PyErr_Format(m, tx, lA+28825, b+16)
	a = m.M
	lJ = 538
	lK = P
	lL = 0
fj:
	ed = d
	ee = 0
	ef = g
	eg = lJ
	eh = h
	ei = i
	ej = l
	ek = C
	el = j
	em = k
	en = c
	eo = lK
	ep = lL
	goto P
b6:
	lN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lN {
		goto b7
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lO
	if lO != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b7:
	if lM == 0 {
		W = C
		goto o
	}
	tJ = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[43])))
	tK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(tK)+72))
	if lQ == 0 {
		goto fk
	}
	tL = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, l1, lP)
	a = m.M
	aW = tL
fl:
	if aW != 0 {
		goto fm
	}
	o = g
	p = 541
	q = e
	r = f
	s = h
	t = i
	u = l
	v = C
	w = j
	x = k
	y = c
	z = d
	goto a
b5:
	lB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lB <= d4 {
		goto b8
	}
	if d4 <= lB>>1 {
		goto b8
	}
	lC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lC {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = lC + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d4 + 1
	tz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(tz+d4<<2))) = P
fo:
	lD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lD {
		goto b9
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lE
	if lE != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b9:
	tB = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[43])))
	tC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(tC)+72))
	if lG == 0 {
		goto fp
	}
	tD = m.T0[lG].(func(*base.Module, int32, int32) int32)(m, l1, lF)
	a = m.M
	V = tD
fq:
	if V != 0 {
		goto fr
	}
	o = g
	p = 540
	q = e
	r = f
	s = h
	t = i
	u = l
	v = C
	w = j
	x = k
	y = c
	z = d
	goto a
b8:
	tA = m.Env.PyList_Append(m, c, P)
	a = m.M
	if tA != -1 {
		goto fo
	}
	bq = 0
	br = 538
	bs = C
	bt = P
	goto g
fp:
	tE = m.Env.PyObject_GetAttr(m, l1, lF)
	a = m.M
	V = tE
	goto fq
fr:
	tF = m.G26
	if V == tF {
		goto ca
	}
	tG = m.G14
	if V == tG {
		goto ca
	}
	tH = m.G5
	if V != tH {
		goto fs
	}
ca:
	tI = m.G26
	lM = base.B2i32(V == tI)
	goto b6
fs:
	lH = 0
	lI = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if lH <= lI {
		lM = lI
		goto b6
	}
	lJ = 540
	lK = V
	lL = lH
	goto fj
fk:
	tM = m.Env.PyObject_GetAttr(m, l1, lP)
	a = m.M
	aW = tM
	goto fl
fm:
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[44])))
	lR = m.Env.PyNumber_Add(m, tO, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lR
	if lR == 0 {
		bq = 0
		br = 541
		bs = C
		bt = aW
		goto g
	}
	lS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lS {
		goto cb
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lT
	if lT != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cb:
	tP = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	tR = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[45])))
	ap = m.Env.PyNumber_Add(m, tQ, tR)
	a = m.M
	if ap == 0 {
		o = g
		p = 541
		q = e
		r = f
		s = h
		t = i
		u = l
		v = C
		w = j
		x = k
		y = c
		z = d
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lU = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lU {
		goto cc
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = lV
	if lV != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
cc:
	lW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lX <= d5 {
		goto cd
	}
	if d5 <= lX>>1 {
		goto cd
	}
	lY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lY {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = lY + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d5 + 1
	tS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(tS+d5<<2))) = ap
fu:
	lZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lZ {
		W = C
		goto o
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = l3
	if l3 != 0 {
		W = C
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	W = C
	goto o
cd:
	tT = m.Env.PyList_Append(m, c, ap)
	a = m.M
	if tT != -1 {
		goto fu
	}
	bq = lW
	br = 541
	bs = C
	bt = ap
	goto g
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t8
	t9 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[9])))
	if aY == 0 {
		mr = aX
		ms = ad
		goto fw
	}
	mh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mh {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = mh + 1
fx:
	ua = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[10])))
	d6 = m.Env.PyObject_Vectorcall(m, ub, b+28, int32(-2147483647), aY)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d7 == 0 {
		goto ag
	}
	mi = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < mi {
		goto ag
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = mj
	if mj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	mk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mk {
		goto ce
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ml
	if ml != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ce:
	mm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < mm {
		goto cf
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = mn
	if mn != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cf:
	mo = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mo {
		goto cg
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mp
	if mp != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cg:
	if d6 != 0 {
		goto fy
	}
	mq = 0
	mr = mq
	ms = mq
fw:
	bG = d
	bH = mr
	bI = g
	bJ = 542
	bK = h
	bL = i
	bM = l
	bN = W
	bO = j
	bP = k
	bQ = c
	bR = ms
	goto i
bT:
	t4 = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[7])))
	t5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mf = *(*int32)(unsafe.Add(a, uint32(t5)+72))
	if mf == 0 {
		goto fz
	}
	t6 = m.T0[mf].(func(*base.Module, int32, int32) int32)(m, l0, me)
	a = m.M
	aX = t6
fA:
	if aX != 0 {
		goto fv
	}
	goto e7
fz:
	t7 = m.Env.PyObject_GetAttr(m, l0, me)
	a = m.M
	aX = t7
	goto fA
fy:
	mt = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < mt {
		goto ch
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = mu
	if mu != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
ch:
	mv = m.G5
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < mw {
		fK = mv
		b3 = g
		b4 = e
		b5 = f
		b6 = h
		b7 = i
		b8 = l
		b9 = W
		ca = j
		cb = k
		cc = c
		cd = d
		goto ah
	}
	mx = m.G5
	*(*int32)(unsafe.Add(a, uint32(mx))) = mw + 1
	fK = mx
	b3 = g
	b4 = e
	b5 = f
	b6 = h
	b7 = i
	b8 = l
	b9 = W
	ca = j
	cb = k
	cc = c
	cd = d
	goto ah
}
func Fn1170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n9, b, f1, oa, ob, oc, od, oe, f2, f3, ej, f4, of, og, oh, oi int32
	var f5, oj, ek, ok, cT, f6, f7, ol, om, on, f8, T, aW, cU, cV, f9 int32
	var el, oo, ga, cW, op, bT, gb, gc, gd, ge, gf, em, ad, gg, gh, oq int32
	var or, en, eo, gi, gj, gk, gl, cX, bU, gm, gn, ae, gp, gq, ep, gr int32
	var gs, eq, gt, gu, er, os, ot, gv, gw, gx, ou, es, dQ, gy, aj, gz int32
	var gA, aO, et, gB, eu, ov, gC, gD, cY, ow, bV, gE, gF, gG, gH, gI int32
	var ox, gJ, gK, gL, cZ, gM, gN, ev, oy, oz, oA, oB, oC, oD, oE, oF int32
	var oG, oH, dR, gO, X, gP, dS, gQ, gR, oI, ew, oJ, c0, gS, gT, oK int32
	var oL, oM, gU, bW, oN, oO, bX, gV, gW, gX, gY, gZ, g0, g1, ex, ey int32
	var g2, g3, aP, dT, g4, ez, oP, g5, eA, c1, g6, c2, g7, g8, oQ, R int32
	var g9, ha, hb, hc, aX, hd, eB, he, eC, oR, c3, hf, c4, hg, hh, oS int32
	var aY, hi, hj, hk, hl, oT, oU, oV, oW, hm, hn, eD, bY, eE, ho, oX int32
	var eF, oY, c5, hp, hq, oZ, o0, o1, hr, eG, o2, o3, o4, o5, o6, o7 int32
	var o8, o9, pa, pb, hs, c6, ht, hu, eH, eI, Y, hv, hw, hx, hy, hz int32
	var aZ, ak, eJ, hA, hB, hC, pc, pd, pe, pf, pg, hD, ph, pi, aQ, hE int32
	var hF, hG, hH, bZ, dU, hI, hJ, hK, Z, pj, pk, hL, pl, dV, eK, hM int32
	var hN, hO, hP, hQ, c7, hR, eL, eM, eN, pm, pn, hS, hT, po, pp, pq int32
	var pr, eO, hU, ps, pt, aR, hV, hW, eP, hX, pu, eQ, pv, c8, hY, hZ int32
	var pw, px, py, h0, aG, pz, pA, eR, eS, h1, h2, h3, h4, c9, b0, h5 int32
	var h6, pB, h7, h8, h9, ia, eT, aH, pC, pD, ib, dW, ic, pE, id, pF int32
	var pG, pH, eU, dX, ie, ig, ih, ii, b1, b2, ij, ik, eV, pI, il, im int32
	var in, io, aS, aT, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, eW, da, b3, iC, iD, iE, iF, eX, pJ, af, iG, iH, iI, dY, iJ int32
	var iK, iL, iM, eY, eZ, e0, e1, Q, c, d, pK, e2, iN, pL, pM, aU int32
	var a0, iO, pN, e3, pO, db, iP, iQ, pP, pQ, pR, e4, dc, iR, iS, iT int32
	var iU, iV, iW, iX, iY, iZ, dd, i0, i1, i2, i3, e5, i4, i5, i6, pS int32
	var pT, pU, pV, pW, pX, pY, e6, i7, i8, U, f, pZ, b4, i9, ja, jb int32
	var jc, jd, ag, p0, de, p1, p2, e7, p3, p4, p5, p6, je, aI, p7, p8 int32
	var p9, qa, qb, e8, jf, jg, jh, ji, jj, jk, qc, e9, jl, qd, qe, g int32
	var fa, jm, jn, dZ, qf, qg, qh, qi, jo, qj, jp, b5, jq, qk, ql, jr int32
	var b6, al, fb, js, jt, ju, qm, qn, qo, qp, qq, qr, qs, qt, jv, jw int32
	var qu, a1, b7, ah, i, qv, jx, jy, qw, df, fc, jz, fd, jA, jB, jC int32
	var jD, dg, jE, fe, ff, fg, qx, qy, fh, jF, qz, qA, qB, qC, fi, jG int32
	var qD, qE, dh, jH, d0, di, jI, jJ, jK, fj, b8, qF, qG, aV, qH, jL int32
	var qI, jM, qJ, qK, aJ, a2, jN, jO, qL, qM, fk, fl, jP, jQ, jR, jS int32
	var fm, dj, jT, jU, qN, qO, jV, jW, jX, qP, b9, jY, fn, jZ, j0, e int32
	var dk, dl, G, D, I, dm, dn, qQ, qR, qS, j1, h, j, am, V, j2 int32
	var j3, j4, aa, fo, j5, j6, j7, ca, k, j8, j9, ka, kb, kc, l, kd int32
	var ke, aK, qT, qU, kf, kg, kh, qV, fp, qW, do, ki, kj, qX, qY, qZ int32
	var kk, aL, q0, q1, d1, fq, kl, km, kn, ko, dp, kp, kq, kr, S, d2 int32
	var ks, kt, ku, kv, fr, kw, kx, q2, q3, q4, q5, ky, kz, fs, q6, kA int32
	var kB, dq, q7, an, kC, kD, kE, kF, kG, q8, ft, q9, dr, kH, kI, ra int32
	var rb, rc, kJ, fu, a3, rd, kK, re, kL, rf, rg, aM, kM, kN, rh, ri int32
	var fv, fw, kO, kP, kQ, kR, cb, a4, kS, kT, rj, ds, kU, a5, kV, kW int32
	var fx, kX, kY, kZ, k0, k1, fy, fz, k2, k3, k4, k5, k6, k7, k8, cc int32
	var d3, k9, la, lb, lc, cd, ld, rk, rl, le, lf, E, H, F, lg, lh int32
	var li, rm, rn, ro, rp, rq, rr, rs, ai, lj, lk, ll, rt, fA, ru, dt int32
	var lm, ln, rv, rw, rx, lo, fB, ce, cf, lp, lq, lr, ls, ry, lt, lu int32
	var du, cg, lv, lw, fC, rz, dv, lx, dw, ly, lz, rA, W, lA, lB, lC int32
	var lD, rB, rC, rD, rE, lE, lF, rF, rG, rH, dx, lG, d4, lH, rI, rJ int32
	var rK, rL, lI, d5, lJ, lK, ch, lL, lM, lN, d6, lO, lP, rM, rN, rO int32
	var rP, rQ, lQ, lR, lS, a6, rR, lT, rS, lU, rT, rU, aN, lV, lW, rV int32
	var rW, fD, fE, lX, lY, lZ, l7, a7, ci, l8, l9, rX, dy, ma, cj, mb int32
	var mc, fF, md, me, mf, mg, mh, fG, fH, fI, mi, mj, mk, ml, ck, d7 int32
	var mm, mn, mo, mp, rY, rZ, mq, r0, r1, r2, r3, r4, cl, mr, ms, mt int32
	var r5, mu, mv, r6, r7, r8, r9, mw, mx, my, mz, mA, mB, mC, mD, mE int32
	var mF, mG, mH, mI, mJ, mK, fJ, mL, mM, sa, fK, mN, sb, sc, ab, sd int32
	var se, mO, d8, mP, sf, sg, sh, si, mQ, d9, mR, mS, mT, mU, cm, mV int32
	var mW, mX, ea, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, fL, dz, dA int32
	var dB, m8, m9, na, J, K, L, N, O, P, fM, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, dC, fN int32
	var fO, nl, nm, nn, no, np, nq, nr, ns, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, fY, fZ, nt, eb, ec, ed, ee, ef, eg, eh, ao, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, nu, nv int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, nw, nx, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, f0, by, bz, bA, bB, ac, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ny, nz, p, q, r, o int32
	var s, t, u, v, w, n, x, y, z, A, B, C, ei, nA, nB, nC int32
	var nD, nE, dD, dE, dF, nF, nG, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV int32
	var nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6 int32
	var sj, sk, n7, n8 int64
	var sl float64
	_, _, _, _, _, _, _, _, _ = oC, oH, o6, pb, pg, pW, rq, rQ, r4
	n9 = m.G0
	b = n9 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f1 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f1 + 1
co:
	oa = m.G5
	if l3 == oa {
		goto cp
	}
	ob = m.G26
	if l4 == ob {
		goto al
	}
	oc = m.G14
	if l4 == oc {
		goto al
	}
	od = m.G5
	if l4 != od {
		goto cq
	}
al:
	oe = m.G26
	f4 = base.B2i32(l4 == oe)
cr:
	if f4 != 0 {
		goto cs
	}
cp:
	of = m.G26
	if l6 == of {
		goto am
	}
	og = m.G14
	if l6 == og {
		goto am
	}
	oh = m.G5
	if l6 != oh {
		goto ct
	}
am:
	oi = m.G26
	gO = base.B2i32(l6 == oi)
cu:
	if gO == 0 {
		goto cv
	}
	X = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	gP = 3085
	if X != 0 {
		goto cw
	}
	dS = 0
	J = l0
	K = dS
	L = gP
	N = dS
	O = dS
	P = dS
b:
	fM = 0
	a8 = J
	a9 = fM
	ba = fM
	bb = K
	bc = L
	bd = N
	be = O
	bf = P
	bg = fM
h:
	nb = a8
	nc = a9
	nd = ba
	ne = bb
	nf = bc
	ng = bd
	nh = be
	ni = bf
	nj = bg
	nk = 0
cx:
	dC = 0
	p = nb
	q = nc
	r = nd
	o = b
	s = ne
	t = nf
	u = ng
	v = nh
	w = ni
	n = dC
	x = dC
	y = nj
	z = nk
	A = dC
	B = dC
	C = dC
a:
	ei = *(*int32)(unsafe.Add(a, uint32(o)+156))
	if ei == 0 {
		goto z
	}
	nA = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < nA {
		goto z
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = nB
	if nB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
z:
	if n == 0 {
		goto A
	}
	nC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < nC {
		goto A
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nD
	if nD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	nE = m.G1
	Fn780(m, nE+5469, t, nE+2244)
	a = m.M
	dD = p
	dE = q
	dF = r
	nF = 0
	nG = o
	dG = s
	dH = u
	dI = v
	dJ = w
	dK = x
	dL = y
	dM = z
	dN = A
	dO = B
	dP = C
cy:
	if dG == 0 {
		goto B
	}
	nH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < nH {
		goto B
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = nI
	if nI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
B:
	if dH == 0 {
		goto C
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nJ {
		goto C
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = nK
	if nK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
C:
	if dI == 0 {
		goto D
	}
	nL = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < nL {
		goto D
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = nM
	if nM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
D:
	if dJ == 0 {
		goto E
	}
	nN = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nN {
		goto E
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = nO
	if nO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
E:
	if dF == 0 {
		goto F
	}
	nP = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < nP {
		goto F
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = nQ
	if nQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
F:
	if dL == 0 {
		goto G
	}
	nR = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nR {
		goto G
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nS
	if nS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
G:
	if dE == 0 {
		goto H
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < nT {
		goto H
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nU
	if nU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
H:
	if dK == 0 {
		goto I
	}
	nV = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < nV {
		goto I
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nW
	if nW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
I:
	if dM == 0 {
		goto J
	}
	nX = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < nX {
		goto J
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = nY
	if nY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
J:
	if dN == 0 {
		goto K
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nZ {
		goto K
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = n0
	if n0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
K:
	if dO == 0 {
		goto L
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < n1 {
		goto L
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = n2
	if n2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
L:
	if dP == 0 {
		goto M
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < n3 {
		goto M
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = n4
	if n4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
M:
	if dD == 0 {
		goto N
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < n5 {
		goto N
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = n6
	if n6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
N:
	m.G0 = nG + 160
	return nF
i:
	ny = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ny {
		p = bC
		q = bD
		r = bE
		o = bG
		s = bH
		t = bI
		u = bJ
		v = bK
		w = bL
		n = bM
		x = bN
		y = bO
		z = bP
		A = bQ
		B = bR
		C = bS
		goto a
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nz
	if nz != 0 {
		p = bC
		q = bD
		r = bE
		o = bG
		s = bH
		t = bI
		u = bJ
		v = bK
		w = bL
		n = bM
		x = bN
		y = bO
		z = bP
		A = bQ
		B = bR
		C = bS
		goto a
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	p = bC
	q = bD
	r = bE
	o = bG
	s = bH
	t = bI
	u = bJ
	v = bK
	w = bL
	n = bM
	x = bN
	y = bO
	z = bP
	A = bQ
	B = bR
	C = bS
	goto a
e:
	ac = 0
	bC = by
	bD = ac
	bE = ac
	bF = bz
	bG = b
	bH = bA
	bI = bB
	bJ = ac
	bK = ac
	bL = ac
	bM = ac
	bN = ac
	bO = ac
	bP = ac
	bQ = ac
	bR = ac
	bS = ac
	goto i
j:
	f0 = 0
	if cG == f0 {
		p = cD
		q = cE
		r = cF
		o = cH
		s = cI
		t = cJ
		u = cK
		v = cL
		w = cM
		n = f0
		x = cN
		y = cO
		z = cP
		A = cQ
		B = cR
		C = cS
		goto a
	}
	bC = cD
	bD = cE
	bE = cF
	bF = cG
	bG = cH
	bH = cI
	bI = cJ
	bJ = cK
	bK = cL
	bL = cM
	bM = f0
	bN = cN
	bO = cO
	bP = cP
	bQ = cQ
	bR = cR
	bS = cS
	goto i
c:
	nw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nw {
		cD = ap
		cE = aq
		cF = ar
		cG = as
		cH = at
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
		goto j
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = nx
	if nx != 0 {
		cD = ap
		cE = aq
		cF = ar
		cG = as
		cH = at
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
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	cD = ap
	cE = aq
	cF = ar
	cG = as
	cH = at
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
	goto j
k:
	if cr == 0 {
		cD = cn
		cE = co
		cF = cp
		cG = cq
		cH = b
		cI = cs
		cJ = ct
		cK = cu
		cL = cv
		cM = cw
		cN = cx
		cO = cy
		cP = cz
		cQ = cA
		cR = cB
		cS = cC
		goto j
	}
	ap = cn
	aq = co
	ar = cp
	as = cq
	at = b
	au = cr
	av = cs
	aw = ct
	ax = cu
	ay = cv
	az = cw
	aA = cx
	aB = cy
	aC = cz
	aD = cA
	aE = cB
	aF = cC
	goto c
l:
	nu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nu {
		cn = bh
		co = bi
		cp = bj
		cq = bk
		cr = bl
		cs = bm
		ct = bn
		cu = bo
		cv = bp
		cw = bq
		cx = bs
		cy = bt
		cz = bu
		cA = bv
		cB = bw
		cC = bx
		goto k
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nv
	if nv != 0 {
		cn = bh
		co = bi
		cp = bj
		cq = bk
		cr = bl
		cs = bm
		ct = bn
		cu = bo
		cv = bp
		cw = bq
		cx = bs
		cy = bt
		cz = bu
		cA = bv
		cB = bw
		cC = bx
		goto k
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	cn = bh
	co = bi
	cp = bj
	cq = bk
	cr = bl
	cs = bm
	ct = bn
	cu = bo
	cv = bp
	cw = bq
	cx = bs
	cy = bt
	cz = bu
	cA = bv
	cB = bw
	cC = bx
	goto k
n:
	ao = 0
	bh = eb
	bi = ao
	bj = ao
	bk = ao
	bl = ao
	bm = ec
	bn = ed
	bo = ee
	bp = ef
	bq = eg
	br = eh
	bs = ao
	bt = ao
	bu = ao
	bv = ao
	bw = ao
	bx = ao
	goto l
O:
	nt = 0
	eb = fV
	ec = fW
	ed = fX
	ee = fY
	ef = nt
	eg = nt
	eh = fZ
	goto n
P:
	fV = fR
	fW = fS
	fX = fT
	fY = 0
	fZ = fU
	goto O
Q:
	fR = l0
	fS = 0
	fT = fP
	fU = fQ
	goto P
an:
	by = l0
	bz = X
	bA = 0
	bB = 3085
	goto e
ao:
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ns
	eb = nm
	ec = nn
	ed = no
	ee = np
	ef = nq
	eg = ns
	eh = nr
	goto n
R:
	nl = 0
	nm = l0
	nn = fN
	no = fO
	np = nl
	nq = nl
	nr = aP
	goto ao
o:
	na = 0
	J = l0
	K = R
	L = hd
	N = eB
	O = na
	P = na
	goto b
d:
	pK = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[46])))
	iN = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < iN {
		aU = e2
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = iN + 1
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[46])))
	aU = pM
cz:
	a0 = Fn948(m, Q, -1, 1)
	a = m.M
	if a0 != 0 {
		goto cA
	}
	i0 = 3100
	i1 = 0
cB:
	J = Q
	K = c
	L = i0
	N = d
	O = aU
	P = i1
	goto b
S:
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
	Q = eY
	c = eZ
	d = e0
	goto d
ap:
	dR = 0
	J = l0
	K = dR
	L = 3078
	N = dR
	O = dR
	P = dR
	goto b
aq:
	by = aj
	bz = aO
	bA = gC
	bB = 3079
	goto e
ar:
	oD = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oD
	oE = m.G1
	oF = m.G16
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, oE+71830, b+128)
	a = m.M
	by = aj
	bz = aO
	bA = 0
	bB = 3079
	goto e
as:
	oy = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = oy
	oz = m.G1
	oA = m.G16
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = m.Env.PyErr_Format(m, oB, oz+71830, b+112)
	a = m.M
	by = l0
	bz = T
	bA = cV
	bB = cU
	goto e
ct:
	gM = 0
	gN = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if gM <= gN {
		gO = gN
		goto cu
	}
	ev = 0
	J = l0
	K = gM
	L = 3080
	N = ev
	O = ev
	P = ev
	goto b
cs:
	f5 = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[47])))
	ek = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[48])))
	ok = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, oj, ek, ok)
	a = m.M
	if cT == 0 {
		goto cC
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < f6 {
		T = cT
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = f6 + 1
	T = cT
at:
	aW = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	cU = 3078
	cV = 0
	if aW == cV {
		by = l0
		bz = T
		bA = cV
		bB = cU
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	el = *(*int32)(unsafe.Add(a, uint32(f9)+56))
	if el == 0 {
		goto as
	}
	oo = *(*int32)(unsafe.Add(a, uint32(el)+4))
	if oo == 0 {
		goto as
	}
	ga = m.G5
	cW = m.Env.PySlice_New(m, l3, ga, ga)
	a = m.M
	if cW == 0 {
		by = l0
		bz = T
		bA = cV
		bB = cU
		goto e
	}
	op = *(*int32)(unsafe.Add(a, uint32(el)+4))
	bT = m.T0[op].(func(*base.Module, int32, int32) int32)(m, aW, cW)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gb {
		goto au
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = gc
	if gc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
au:
	if bT == 0 {
		by = l0
		bz = T
		bA = cV
		bB = cU
		goto e
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gd {
		goto av
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ge
	if ge != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
av:
	gf = 0
	em = Fn1000(m, bT, l0, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = em
	if em != 0 {
		goto cD
	}
	ad = 0
	bC = l0
	bD = ad
	bE = ad
	bF = T
	bG = b
	bH = gf
	bI = cU
	bJ = ad
	bK = ad
	bL = ad
	bM = bT
	bN = ad
	bO = ad
	bP = ad
	bQ = ad
	bR = ad
	bS = ad
	goto i
cq:
	f2 = 0
	f3 = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if f2 <= f3 {
		f4 = f3
		goto cr
	}
	ej = 0
	J = l0
	K = f2
	L = 3076
	N = ej
	O = ej
	P = ej
	goto b
cC:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto cE
	}
	ol = m.G20
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_GivenExceptionMatches(m, f7, om)
	a = m.M
	if on == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	f8 = Fn783(m, ek)
	a = m.M
	if f8 == 0 {
		goto ap
	}
	T = f8
	goto at
cD:
	gg = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gg {
		goto aw
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gh
	if gh != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aw:
	oq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	or = m.G32
	if oq == or {
		goto cF
	}
	cX = T
	bU = 0
	gm = b + 148
	gn = -2147483647
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	ae = Fn772(m, cX, gm, gn)
	a = m.M
	if bU == 0 {
		goto T
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gp {
		goto T
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gq
	if gq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
T:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gr = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < gr {
		goto ax
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = gs
	if gs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
ax:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eq
	gt = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gt {
		goto ay
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = gu
	if gu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ay:
	if ae != 0 {
		goto cH
	}
	er = 0
	J = l0
	K = eq
	L = 3078
	N = er
	O = er
	P = er
	goto b
cF:
	en = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < gi {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = gi + 1
cI:
	gj = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < gj {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = gj + 1
cJ:
	gk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gk {
		goto az
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gl
	if gl != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
az:
	cX = en
	bU = eo
	gm = b + 144
	gn = 2
	goto cG
cH:
	os = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ot = m.G33
	if os != ot {
		goto cK
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if gv <= 1073741823 {
		goto cL
	}
	aj = ae
U:
	gz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gz {
		goto aA
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gA
	if gA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aA:
	aO = Fn948(m, l1, -1, 1)
	a = m.M
	if aO != 0 {
		goto cM
	}
	et = 0
	J = aj
	K = eq
	L = 3079
	N = et
	O = et
	P = et
	goto b
aB:
	if 1073741823 < es {
		aj = dQ
		goto U
	}
	gy = es + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy
	if gy != 0 {
		aj = dQ
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aj = dQ
	goto U
cK:
	gx = m.Env.PyObject_Str(m, ae)
	a = m.M
	if gx != 0 {
		goto cN
	}
	fP = 3077
	fQ = ae
	goto Q
cL:
	gw = gv + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gw
	es = gw
	dQ = ae
	goto aB
cN:
	ou = *(*int32)(unsafe.Add(a, uint32(ae)))
	es = ou
	dQ = gx
	goto aB
cM:
	gB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(gB)+56))
	if eu == 0 {
		goto ar
	}
	ov = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if ov == 0 {
		goto ar
	}
	gC = 0
	gD = m.G5
	cY = m.Env.PySlice_New(m, gD, l3, gD)
	a = m.M
	if cY == gC {
		goto aq
	}
	ow = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	bV = m.T0[ow].(func(*base.Module, int32, int32) int32)(m, aO, cY)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gE {
		goto aC
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = gF
	if gF != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aC:
	if bV == 0 {
		goto aq
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gG {
		goto aD
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gH
	if gH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aD:
	gI = 0
	ox = Fn1016(m, l1, -1, bV, 1)
	a = m.M
	if !(gI <= ox) {
		fR = aj
		fS = gI
		fT = 3079
		fU = bV
		goto P
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if !(gJ <= 1073741823) {
		gK = 0
		Q = aj
		c = gK
		d = gK
		goto d
	}
	gL = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gL
	cZ = 0
	if gL == cZ {
		eY = aj
		eZ = cZ
		e0 = cZ
		e1 = bV
		goto S
	}
	Q = aj
	c = cZ
	d = cZ
	goto d
aE:
	if iq == 0 {
		goto cO
	}
	ir = m.G1
	is = ir + 913708
	it = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[49])))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	if iu < 1073741824 {
		iz = is
		iA = it
		iB = iu
		goto aF
	}
	eW = is
aG:
	da = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = da
	b3 = m.Env.PyNumber_Add(m, aY, da)
	a = m.M
	if b3 != 0 {
		goto cP
	}
	fR = l0
	fS = R
	fT = 3088
	fU = aY
	goto P
cQ:
	hv = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hv {
		goto aH
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hw
	if hw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aH:
	hx = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hx {
		goto aI
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = hy
	if hy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aI:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hz
	if hu == 1 {
		goto cR
	}
	Q = l0
	c = 0
	d = hz
	goto d
V:
	Y = 0
	ap = l0
	aq = Y
	ar = Y
	as = Y
	at = b
	au = bY
	av = Y
	aw = eH
	ax = Y
	ay = Y
	az = Y
	aA = eI
	aB = Y
	aC = Y
	aD = Y
	aE = Y
	aF = Y
	goto c
aJ:
	ht = 0
	hu = m.Env.PySequence_Contains(m, c6, bY)
	a = m.M
	if ht <= hu {
		goto cQ
	}
	eH = 3090
	eI = ht
	goto V
aK:
	o7 = *(*int32)(unsafe.Add(a, uint32(he)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o7
	o8 = m.G1
	o9 = m.G16
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_Format(m, pa, o8+71830, b+96)
	a = m.M
	hs = 0
	J = l0
	K = R
	L = hd
	N = eB
	O = hs
	P = hs
	goto b
aL:
	o2 = *(*int32)(unsafe.Add(a, uint32(g4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o2
	o3 = m.G1
	o4 = m.G16
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = m.Env.PyErr_Format(m, o5, o3+71830, b+80)
	a = m.M
	fN = 0
	fO = 3086
	goto R
cv:
	eD = 0
	bY = Fn948(m, l0, eD, eD)
	a = m.M
	if bY != 0 {
		goto cS
	}
	eE = 0
	J = l0
	K = eD
	L = 3090
	N = eE
	O = eE
	P = eE
	goto b
cw:
	gQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gQ {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gQ + 1
cT:
	gR = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[47])))
	ew = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[50])))
	oJ = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, oI, ew, oJ)
	a = m.M
	if c0 == 0 {
		goto cU
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gS {
		bW = c0
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gS + 1
	bW = c0
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	bX = m.Env.PyObject_VectorcallMethod(m, oO, b+144, int32(-2147483646), int32(0))
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gV {
		goto aN
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gW
	if gW != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	gX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gX {
		goto aO
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gY
	if gY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aO:
	gZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gZ {
		goto aP
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g0
	if g0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aP:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g1
	if bX != 0 {
		goto cV
	}
	ex = 0
	J = l0
	K = g1
	L = gP
	N = ex
	O = ex
	P = ex
	goto b
cU:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto cW
	}
	oK = m.G20
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_GivenExceptionMatches(m, gT, oL)
	a = m.M
	if oM == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	gU = Fn783(m, ew)
	a = m.M
	if gU == 0 {
		goto an
	}
	bW = gU
	goto aM
cV:
	ey = m.Env.PyObject_Size(m, bX)
	a = m.M
	if ey == -1 {
		fP = 3085
		fQ = bX
		goto Q
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g2 {
		goto aQ
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = g3
	if g3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aQ:
	aP = Fn948(m, l1, -1, 1)
	a = m.M
	if aP == 0 {
		dT = 0
		J = l0
		K = dT
		L = 3086
		N = dT
		O = dT
		P = dT
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(g4)+56))
	if ez == 0 {
		goto aL
	}
	oP = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	if oP == 0 {
		goto aL
	}
	g5 = 3086
	eA = 0
	c1 = m.Env.PyLong_FromSsize_t(m, ey)
	a = m.M
	if c1 == eA {
		fN = eA
		fO = g5
		goto R
	}
	g6 = m.G5
	c2 = m.Env.PySlice_New(m, c1, g6, g6)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < g7 {
		goto aR
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = g8
	if g8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aR:
	if c2 == 0 {
		fN = eA
		fO = g5
		goto R
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	R = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, aP, c2)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < g9 {
		goto aS
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = ha
	if ha != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	if R == 0 {
		fP = 3086
		fQ = aP
		goto Q
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hb {
		goto aT
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hc
	if hc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aT:
	aX = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	hd = 3087
	eB = 0
	if aX == eB {
		goto o
	}
	he = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(he)+56))
	if eC == 0 {
		goto aK
	}
	oR = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	if oR == 0 {
		goto aK
	}
	c3 = m.Env.PyLong_FromSsize_t(m, ey)
	a = m.M
	if c3 == 0 {
		goto o
	}
	hf = m.G5
	c4 = m.Env.PySlice_New(m, hf, c3, hf)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hg {
		goto aU
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = hh
	if hh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aU:
	if c4 == 0 {
		goto o
	}
	oS = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	aY = m.T0[oS].(func(*base.Module, int32, int32) int32)(m, aX, c4)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hi {
		goto aV
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = hj
	if hj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aV:
	if aY == 0 {
		goto o
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hk {
		goto aW
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hl
	if hl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	oT = m.G26
	if R == oT {
		goto aX
	}
	oU = m.G14
	if R == oU {
		goto aX
	}
	oV = m.G5
	if R != oV {
		goto cX
	}
aX:
	oW = m.G26
	iq = base.B2i32(R == oW)
	goto aE
cX:
	hm = 0
	hn = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if hm <= hn {
		iq = hn
		goto aE
	}
	fV = l0
	fW = R
	fX = 3088
	fY = hm
	fZ = aY
	goto O
cS:
	ho = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[47])))
	eF = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[52])))
	oY = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	c5 = m.Env.X_PyDict_GetItem_KnownHash(m, oX, eF, oY)
	a = m.M
	if c5 == 0 {
		goto cY
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hp {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hp + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c5
	c6 = c5
	goto aJ
cY:
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto aY
	}
	oZ = m.G20
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.Env.PyErr_GivenExceptionMatches(m, hq, o0)
	a = m.M
	if o1 != 0 {
		goto c0
	}
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hr
	eH = 3090
	eI = hr
	goto V
aY:
	eG = Fn783(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eG
	if eG != 0 {
		c6 = eG
		goto aJ
	}
	eH = 3090
	eI = 0
	goto V
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cR:
	aZ = 0
	ak = Fn948(m, l0, aZ, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	if ak == 0 {
		eJ = 0
		J = l0
		K = aZ
		L = 3093
		N = eJ
		O = eJ
		P = eJ
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+56))
	if hB == 0 {
		goto c1
	}
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	if hC != 0 {
		goto c2
	}
c1:
	pc = *(*int32)(unsafe.Add(a, uint32(hA)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = pc
	pd = m.G1
	pe = m.G16
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = m.Env.PyErr_Format(m, pf, pd+71830, b)
	a = m.M
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hD
	hE = hD
c3:
	hF = 0
	J = l0
	K = hE
	L = 3094
	N = ak
	O = hF
	P = hF
	goto b
c4:
	hG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hG {
		goto aZ
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hH
	if hH != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aZ:
	bZ = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bZ
	dU = 3095
	if bZ == 0 {
		aS = aZ
		aT = dU
		goto f
	}
	hI = m.Env.PyObject_Size(m, bZ)
	a = m.M
	if hI == -1 {
		aS = aZ
		aT = dU
		goto f
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hJ {
		goto a0
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hK
	if hK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
a0:
	Z = m.Env.PyLong_FromSsize_t(m, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Z
	if Z == 0 {
		aS = aZ
		aT = dU
		goto f
	}
	pj = m.G5
	if Z != pj {
		goto c5
	}
	pk = m.G5
	if l2 != pk {
		goto a1
	}
	aR = 1
g:
	hV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hV {
		goto a2
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hW
	if hW != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a2:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	if aR == eP {
		goto p
	}
	hX = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[47])))
	eQ = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[53])))
	pv = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	c8 = m.Env.X_PyDict_GetItem_KnownHash(m, pu, eQ, pv)
	a = m.M
	if c8 == 0 {
		goto c6
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hY {
		aG = c8
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = hY + 1
	aG = c8
a3:
	pz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	pA = m.G32
	if pz == pA {
		goto c7
	}
	c9 = aG
	b0 = 0
	h5 = b + 148
	h6 = -2147483647
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b0
	pB = Fn772(m, c9, h5, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pB
	if b0 == 0 {
		goto W
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h7 {
		goto W
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h8
	if h8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
W:
	h9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < h9 {
		goto a4
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ia
	if ia != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
a4:
	eT = 3096
	aH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aH != 0 {
		goto c9
	}
	aS = 0
	aT = eT
f:
	ip = 0
	J = aQ
	K = aS
	L = aT
	N = ak
	O = ip
	P = ip
	goto b
c2:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[54])))
	aQ = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, l0, pi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ
	if aQ != 0 {
		goto c4
	}
	hE = aZ
	goto c3
da:
	ps = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	pt = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aR = base.B2i32(ps-pt == 0)
	goto g
a5:
	hU = 0
	if eO < hU {
		aS = hU
		aT = dU
		goto f
	}
	aR = eO
	goto g
a1:
	pq = m.Env.PyObject_RichCompare(m, Z, l2, int32(2))
	a = m.M
	pr = Fn963(m, pq)
	a = m.M
	eO = pr
	goto a5
c5:
	if Z == l2 {
		aR = 1
		goto g
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pl = m.G27
	if hL != pl {
		goto db
	}
	dV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dV != eK {
		goto dc
	}
	c7 = int32(uint32(dV) >> 3)
dd:
	if c7 == 0 {
		aR = 1
		goto g
	}
	if c7 == 1 {
		goto da
	}
	hR = c7<<2 + 8
	eL = c7
	eM = Z + hR
	eN = l2 + hR
de:
	pm = *(*int32)(unsafe.Add(a, uint32(eM)))
	pn = *(*int32)(unsafe.Add(a, uint32(eN)))
	hS = pm - pn
	if uint32(eL) < 2 {
		goto df
	}
	hT = -4
	if hS == 0 {
		eL = eL + -1
		eM = eM + hT
		eN = eN + hT
		goto de
	}
df:
	aR = base.B2i32(hS == 0)
	goto g
db:
	po = m.G25
	if hL != po {
		goto a1
	}
	pp = Fn1074(m, Z, l2)
	a = m.M
	eO = pp
	goto a5
dc:
	hM = 3
	hN = dV & hM
	if hN != eK&hM {
		aR = 0
		goto g
	}
	hO = 0
	hP = 3
	hQ = int32(uint32(dV) >> (uint(hP) % 32))
	if base.B2i32(hQ-int32(uint32(eK)>>(uint(hP)%32)) != hO)&base.B2i32(hN != 1) != 0 {
		aR = hO
		goto g
	}
	c7 = hQ
	goto dd
a6:
	aS = 0
	aT = 3096
	goto f
p:
	b1 = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b1
	if b1 == 0 {
		goto a7
	}
	b2 = Fn1000(m, b1, ak, 1)
	a = m.M
	if b2 == 0 {
		goto a7
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ij {
		goto a8
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ik
	if ik != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
a8:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eV
	pI = Fn1016(m, l1, -1, b2, 1)
	a = m.M
	if eV <= pI {
		goto dg
	}
	fV = aQ
	fW = eV
	fX = 3097
	fY = ak
	fZ = b2
	goto O
c6:
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ == 0 {
		goto dh
	}
	pw = m.G20
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = m.Env.PyErr_GivenExceptionMatches(m, hZ, px)
	a = m.M
	if py == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	h0 = Fn783(m, eQ)
	a = m.M
	if h0 == 0 {
		goto a6
	}
	aG = h0
	goto a3
c7:
	eR = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < h1 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = h1 + 1
di:
	h2 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < h2 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = h2 + 1
dj:
	h3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < h3 {
		goto a9
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = h4
	if h4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a9:
	c9 = eR
	b0 = eS
	h5 = b + 144
	h6 = 2
	goto c8
c9:
	pC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pD = m.G11
	if pC != pD {
		goto dk
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ib <= dW {
		goto ba
	}
	if dW <= ib>>1 {
		goto ba
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ic {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ic + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dW + 1
	pE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(pE+dW<<2))) = aH
q:
	ih = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ih {
		goto p
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ii
	if ii != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto p
dk:
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	eU = 0
	dX = m.Env.PyObject_VectorcallMethod(m, pH, b+144, int32(-2147483646), eU)
	a = m.M
	if dX == eU {
		aS = eU
		aT = eT
		goto f
	}
	ie = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < ie {
		goto q
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = ig
	if ig != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	goto q
ba:
	id = 0
	pF = m.Env.PyList_Append(m, l1, aH)
	a = m.M
	if pF < id {
		aS = id
		aT = eT
		goto f
	}
	goto q
a7:
	io = 0
	J = aQ
	K = io
	L = 3097
	N = ak
	O = eP
	P = io
	goto b
dg:
	il = *(*int32)(unsafe.Add(a, uint32(b2)))
	if !(il <= 1073741823) {
		Q = aQ
		c = 0
		d = ak
		goto d
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = im
	in = 0
	if im != 0 {
		Q = aQ
		c = in
		d = ak
		goto d
	}
	eY = aQ
	eZ = in
	e0 = ak
	e1 = b2
	goto S
aF:
	*(*int32)(unsafe.Add(a, uint32(iA))) = iB + 1
	eW = iz
	goto aG
cO:
	iv = m.G1
	iw = iv + 913692
	ix = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[46])))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < iy {
		eW = iw
		goto aG
	}
	iz = iw
	iA = ix
	iB = iy
	goto aF
cP:
	iC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iC {
		goto bb
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iD
	if iD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bb:
	iE = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < iE {
		goto bc
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = iF
	if iF != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bc:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	pJ = Fn1016(m, l1, -1, b3, 1)
	a = m.M
	if !(eX <= pJ) {
		af = 0
		ap = l0
		aq = af
		ar = af
		as = af
		at = b
		au = b3
		av = R
		aw = 3087
		ax = af
		ay = af
		az = af
		aA = eX
		aB = af
		aC = af
		aD = af
		aE = af
		aF = af
		goto c
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iG {
		goto bd
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iH
	if iH != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bd:
	iI = 0
	dY = Fn1000(m, R, l0, iI)
	a = m.M
	if dY == 0 {
		iJ = 0
		J = l0
		K = R
		L = 3089
		N = iI
		O = iJ
		P = iJ
		goto b
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(iK <= 1073741823) {
		Q = dY
		c = R
		d = 0
		goto d
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iL
	iM = 0
	if iL != 0 {
		Q = dY
		c = R
		d = iM
		goto d
	}
	eY = dY
	eZ = R
	e0 = iM
	e1 = l0
	goto S
be:
	pZ = m.G5
	if l3 != pZ {
		goto dm
	}
	b4 = Fn948(m, l1, -1, 1)
	a = m.M
	if b4 == 0 {
		goto bf
	}
	i9 = m.Env.PyObject_Size(m, b4)
	a = m.M
	if i9 != -1 {
		goto dn
	}
	eb = U
	ec = c
	ed = 3104
	ee = d
	ef = f
	eg = 0
	eh = b4
	goto n
do:
	i2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < i2 {
		goto bg
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = i3
	if i3 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bg:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e5
	i4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+56))
	if i5 == e5 {
		goto dp
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+4))
	if i6 != 0 {
		goto dq
	}
dp:
	pS = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pS
	pT = m.G1
	pU = m.G16
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = m.Env.PyErr_Format(m, pV, pT+71830, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	J = Q
	K = c
	L = 3103
	N = d
	O = dd
	P = e5
	goto b
cA:
	iO = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[47])))
	e3 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[52])))
	pO = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	db = m.Env.X_PyDict_GetItem_KnownHash(m, pN, e3, pO)
	a = m.M
	if db == 0 {
		goto dr
	}
	iP = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < iP {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = iP + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = db
	dc = db
dt:
	iR = 0
	iS = m.Env.PySequence_Contains(m, dc, a0)
	a = m.M
	if iR <= iS {
		goto du
	}
	iT = 3100
	iU = iR
dv:
	eb = Q
	ec = c
	ed = iT
	ee = d
	ef = aU
	eg = iU
	eh = a0
	goto n
du:
	iV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iV {
		goto bh
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iW
	if iW != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bh:
	iX = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iX {
		goto bi
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = iY
	if iY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bi:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iZ
	if iS == 1 {
		goto dw
	}
	U = Q
	f = aU
	goto be
dr:
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto bj
	}
	pP = m.G20
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = m.Env.PyErr_GivenExceptionMatches(m, iQ, pQ)
	a = m.M
	if pR != 0 {
		goto dx
	}
	nm = Q
	nn = c
	no = 3100
	np = d
	nq = aU
	nr = a0
	goto ao
bj:
	e4 = Fn783(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e4
	if e4 != 0 {
		dc = e4
		goto dt
	}
	iT = 3100
	iU = 0
	goto dv
dx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
dw:
	dd = Fn948(m, Q, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dd
	if dd != 0 {
		goto do
	}
	i0 = 3102
	i1 = iZ
	goto cB
dq:
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[56])))
	e6 = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, Q, pY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e6
	if e6 == 0 {
		J = Q
		K = c
		L = 3103
		N = d
		O = dd
		P = 0
		goto b
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < i7 {
		goto bk
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i8
	if i8 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	U = e6
	f = dd
	goto be
bf:
	J = U
	K = c
	L = 3104
	N = d
	O = f
	P = 0
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	p0 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[57])))
	p1 = m.G5
	if de != p1 {
		goto dy
	}
	p2 = m.G5
	if l5 != p2 {
		goto r
	}
X:
	qc = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[58])))
	jl = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < jl {
		g = e9
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = jl + 1
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[58])))
	g = qe
Y:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fa
	jm = 3110
	jn = m.Env.PyObject_Size(m, g)
	a = m.M
	if jn == -1 {
		goto bm
	}
	dZ = m.Env.PyLong_FromSsize_t(m, jn+7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dZ
	if dZ == 0 {
		goto bm
	}
	qf = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	qg = m.G27
	if qf != qg {
		goto dz
	}
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[59])))
	b6 = qi
	al = dZ
dA:
	fb = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if fb&1 == 0 {
		goto dB
	}
	js = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < js {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = js + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b6
	ah = b6
	i = al
dD:
	qv = m.G5
	if ah == qv {
		goto bn
	}
	jx = 1
	if ah == l2 {
		di = jx
		goto s
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qw = m.G27
	if jy != qw {
		goto dE
	}
	df = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if df != fc {
		goto dF
	}
	dg = int32(uint32(df) >> 3)
dG:
	if dg == 0 {
		di = jx
		goto s
	}
	if dg == 1 {
		goto dH
	}
	jE = dg<<2 + 8
	fe = dg
	ff = ah + jE
	fg = l2 + jE
dI:
	qx = *(*int32)(unsafe.Add(a, uint32(ff)))
	qy = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = qx - qy
	if uint32(fe) < 2 {
		dh = fh
		goto bo
	}
	jF = -4
	if fh == 0 {
		fe = fe + -1
		ff = ff + jF
		fg = fg + jF
		goto dI
	}
	dh = fh
bo:
	if dh != 0 {
		goto dJ
	}
	di = 1
s:
	jI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jI {
		goto bp
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jJ
	if jJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bp:
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jK
	if di != 0 {
		goto dK
	}
	fj = b + 148
	b8 = 0
	e = U
	dk = ag
	dl = b8
	G = b8
	D = b8
	I = b8
	dm = b8
	dn = b8
t:
	qQ = m.G5
	qR = m.G14
	qS = m.G26
	j1 = base.B2i32(e == qS)
	h = dk
	j = dl
	am = dm
	V = dn
bq:
	if j1|(base.B2i32(e == qR)|base.B2i32(e == qQ)) != 0 {
		j4 = j1
		goto br
	}
	j2 = 0
	j3 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if j2 <= j3 {
		j4 = j3
		goto br
	}
	dz = V
	dA = 3116
	dB = j2
u:
	p = e
	q = dz
	r = g
	o = b
	s = c
	t = dA
	u = d
	v = f
	w = h
	n = dB
	x = am
	y = i
	z = j
	A = I
	B = G
	C = D
	goto a
dm:
	jd = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < jd {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = jd + 1
dL:
	ag = l3
	goto bl
dn:
	ja = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ja {
		goto bs
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jb
	if jb != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bs:
	jc = m.Env.PyLong_FromSsize_t(m, i9)
	a = m.M
	if jc == 0 {
		goto bf
	}
	ag = jc
	goto bl
bt:
	if jj != 0 {
		goto X
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jk {
		g = l5
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = jk + 1
	g = l5
	goto Y
r:
	je = 3106
	aI = m.Env.PyObject_RichCompare(m, l5, de, int32(2))
	a = m.M
	if aI == 0 {
		J = U
		K = c
		L = je
		N = d
		O = f
		P = ag
		goto b
	}
	p7 = m.G26
	if aI == p7 {
		goto bu
	}
	p8 = m.G14
	if aI == p8 {
		goto bu
	}
	p9 = m.G5
	if aI != p9 {
		goto dM
	}
bu:
	qa = m.G26
	e8 = base.B2i32(aI == qa)
dN:
	jf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jf {
		goto bv
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jg
	if jg != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bv:
	jh = 0
	if jh <= e8 {
		jj = e8
		goto bt
	}
	ji = 0
	a8 = U
	a9 = ji
	ba = ji
	bb = c
	bc = je
	bd = d
	be = f
	bf = ag
	bg = jh
	goto h
dy:
	e7 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	p3 = m.G25
	if e7 == p3 {
		goto r
	}
	p4 = m.G27
	if e7 != p4 {
		goto dO
	}
	if l5 == de {
		goto X
	}
	goto r
dO:
	p5 = m.G33
	if e7 != p5 {
		goto r
	}
	if l5 == de {
		goto X
	}
	p6 = m.Env.PyUnicode_Equal(m, l5, de)
	a = m.M
	jj = base.B2i32(p6 != 0)
	goto bt
dM:
	qb = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	e8 = qb
	goto dN
bm:
	a8 = U
	a9 = fa
	ba = g
	bb = c
	bc = jm
	bd = d
	be = f
	bf = ag
	bg = 0
	goto h
bw:
	a8 = U
	a9 = m8
	ba = g
	bb = c
	bc = 3112
	bd = d
	be = f
	bf = ag
	bg = m9
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a1
	if a1 == 0 {
		m8 = fa
		m9 = b7
		goto bw
	}
	ah = a1
	i = b7
	goto dD
dP:
	jv = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if jt != 0 {
		goto dQ
	}
	jw = jv
dR:
	qu = m.Env.PyLong_FromLong(m, jw+1)
	a = m.M
	a1 = qu
	b7 = al
	goto m
dS:
	qr = m.G25
	if jq != qr {
		goto dT
	}
	sl = *(*float64)(unsafe.Add(a, uint32(b5)+8))
	qs = m.Env.PyFloat_FromDouble(m, base.F64_add(sl, float64(1)))
	a = m.M
	a1 = qs
	b7 = b5
	goto m
dz:
	jo = 0
	qj = Fn1066(m, b+156)
	a = m.M
	if !(jo <= qj) {
		jp = 0
		nb = U
		nc = jp
		nd = g
		ne = c
		nf = jm
		ng = d
		nh = f
		ni = ag
		nj = jp
		nk = jo
		goto cx
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jq = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	qk = m.G27
	ql = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[59])))
	if jq != qk {
		goto dS
	}
	b6 = jr
	al = b5
	goto dA
dB:
	jt = fb & 2
	ju = int32(uint32(fb) >> 3)
	if ju == 1 {
		goto dP
	}
	if ju != 2 {
		goto dU
	}
	sj = int64(*(*uint32)(unsafe.Add(a, uint32(al)+16)))
	sk = int64(*(*uint32)(unsafe.Add(a, uint32(al)+12)))
	n7 = sj<<30 | sk
	if jt != 0 {
		goto dV
	}
	n8 = n7
dW:
	qm = m.Env.PyLong_FromLongLong(m, n8+1)
	a = m.M
	a1 = qm
	b7 = al
	goto m
dU:
	qn = m.G27
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+48))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = m.T0[qp].(func(*base.Module, int32, int32) int32)(m, al, b6)
	a = m.M
	a1 = qq
	b7 = al
	goto m
dV:
	n8 = 0 - n7
	goto dW
dT:
	qt = m.Env.PyNumber_Add(m, b5, jr)
	a = m.M
	a1 = qt
	b7 = b5
	goto m
dQ:
	jw = 0 - jv
	goto dR
v:
	di = int32(uint32(d0^-1) >> 31)
	goto s
dH:
	qD = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	qE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dh = qD - qE
	goto bo
bx:
	jG = 0
	if fi < jG {
		m8 = jG
		m9 = i
		goto bw
	}
	di = fi
	goto s
bn:
	qB = m.Env.PyObject_RichCompare(m, ah, l2, int32(5))
	a = m.M
	qC = Fn963(m, qB)
	a = m.M
	fi = qC
	goto bx
dE:
	qz = m.G25
	if jy != qz {
		goto bn
	}
	qA = Fn1171(m, ah, l2)
	a = m.M
	fi = qA
	goto bx
dF:
	jz = 3
	fd = df & jz
	jA = fc & jz
	if !(uint32(fd) <= uint32(jA)) {
		d0 = -1
		goto v
	}
	if !(uint32(jA) <= uint32(fd)) {
		d0 = 1
		goto v
	}
	jB = 3
	jC = int32(uint32(df) >> (uint(jB) % 32))
	jD = (jC - int32(uint32(fc)>>(uint(jB)%32))) * (1 - fd)
	if jD != 0 {
		d0 = jD
		goto v
	}
	dg = jC
	goto dG
dJ:
	if df&2 != 0 {
		goto dX
	}
	jH = dh
dY:
	d0 = jH
	goto v
dX:
	jH = 0 - dh
	goto dY
dK:
	qF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[60])))
	aV = Fn769(m, qG)
	a = m.M
	if aV == 0 {
		a8 = U
		a9 = jK
		ba = g
		bb = c
		bc = 3113
		bd = d
		be = f
		bf = ag
		bg = i
		goto h
	}
	qH = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[61])))
	qI = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(qI)+72))
	if jM == 0 {
		goto dZ
	}
	qJ = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, aV, jL)
	a = m.M
	aJ = qJ
d0:
	if aJ != 0 {
		goto d1
	}
	a2 = 0
	ap = U
	aq = a2
	ar = g
	as = a2
	at = b
	au = aV
	av = c
	aw = 3113
	ax = d
	ay = f
	az = ag
	aA = a2
	aB = i
	aC = a2
	aD = a2
	aE = a2
	aF = a2
	goto c
dZ:
	qK = m.Env.PyObject_GetAttr(m, aV, jL)
	a = m.M
	aJ = qK
	goto d0
d1:
	jN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jN {
		goto by
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jO
	if jO != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
by:
	qL = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	qM = m.G32
	if qL == qM {
		goto d2
	}
	fm = 0
	dj = aJ
	jT = b + 148
	jU = -2147483647
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fm
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = qO
	jV = Fn772(m, dj, jT, jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jV
	Fn746(m, fm)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jW {
		b9 = jV
		goto d4
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = jX
	if jX != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
d5:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b9 = qP
d4:
	jY = 3113
	if b9 != 0 {
		goto d6
	}
	a8 = U
	a9 = 0
	ba = g
	bb = c
	bc = jY
	bd = d
	be = f
	bf = ag
	bg = i
	goto h
d2:
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < jP {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = jP + 1
d7:
	jQ = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < jQ {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = jQ + 1
d8:
	jR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jR {
		goto bz
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jS
	if jS != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bz:
	fm = fl
	dj = fk
	jT = b + 144
	jU = 2
	goto d3
d6:
	fn = 0
	Fn815(m, b9, fn, fn)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jZ {
		goto bA
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = j0
	if j0 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	a8 = U
	a9 = fn
	ba = g
	bb = c
	bc = jY
	bd = d
	be = f
	bf = ag
	bg = i
	goto h
w:
	dz = V
	dA = 3117
	dB = fo
	goto u
Z:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3120
	u = d
	v = f
	w = h
	n = fL
	x = l
	y = i
	z = j
	A = I
	B = G
	C = D
	goto a
bB:
	cD = e
	cE = k
	cF = g
	cG = ab
	cH = b
	cI = c
	cJ = 3121
	cK = d
	cL = f
	cM = h
	cN = l
	cO = i
	cP = S
	cQ = I
	cR = G
	cS = D
	goto j
d9:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = m6
	u = d
	v = f
	w = h
	n = m7
	x = l
	y = i
	z = S
	A = I
	B = G
	C = D
	goto a
bC:
	goto d9
bD:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = m1
	dk = m0
	dl = m2
	G = m3
	D = m4
	I = m5
	dm = l
	dn = k
	goto t
bE:
	m0 = ea
	m1 = e
	m2 = S
	m3 = G
	m4 = D
	m5 = I
	goto bD
br:
	aa = Fn948(m, l1, -1, 1)
	a = m.M
	if j4 == 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	fo = 0
	if aa == fo {
		goto w
	}
	j5 = m.Env.PyObject_Size(m, aa)
	a = m.M
	if j5 == -1 {
		goto w
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < j6 {
		goto bF
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = j7
	if j7 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bF:
	ca = m.Env.PyLong_FromSsize_t(m, j5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ca
	if ca == 0 {
		goto w
	}
	k = Fn1156(m, l2, ca)
	a = m.M
	if k == 0 {
		goto w
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < j8 {
		goto bG
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = j9
	if j9 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bG:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ka
	if V == ka {
		goto aa
	}
	kb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kb {
		goto aa
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kc
	if kc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aa:
	l = Fn1156(m, k, i)
	a = m.M
	if l != 0 {
		goto eb
	}
	dz = k
	dA = 3118
	dB = fo
	goto u
bH:
	if mL == 0 {
		goto ec
	}
	mM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mM {
		ab = S
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = mM + 1
	ab = S
ab:
	sd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	se = m.G11
	if sd != se {
		goto ed
	}
	mO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if mO <= d8 {
		goto bI
	}
	if d8 <= mO>>1 {
		goto bI
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mP {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = mP + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d8 + 1
	sf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(sf+d8<<2))) = ab
x:
	mT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mT {
		goto bJ
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mU
	if mU != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bJ:
	cm = Fn948(m, l1, -1, 1)
	a = m.M
	if cm != 0 {
		goto ef
	}
	m6 = 3122
	m7 = fr
	goto bC
ac:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3126
	u = d
	v = f
	w = h
	n = fJ
	x = l
	y = i
	z = j
	A = an
	B = G
	C = D
	goto a
bK:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3133
	u = d
	v = f
	w = h
	n = 0
	x = l
	y = i
	z = j
	A = ai
	B = cj
	C = E
	goto a
bL:
	p = mF
	q = k
	r = g
	o = b
	s = c
	t = mG
	u = d
	v = f
	w = h
	n = 0
	x = l
	y = i
	z = mH
	A = mK
	B = mI
	C = mJ
	goto a
ea:
	if aa != 0 {
		goto eg
	}
	dz = V
	dA = 3140
	dB = 0
	goto u
eb:
	if am == 0 {
		goto ad
	}
	kd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kd {
		goto ad
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ke
	if ke != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ad:
	aK = 0
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[63])))
	kf = Fn1172(m, l, qU)
	a = m.M
	if !(aK <= kf) {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = 3119
		u = d
		v = f
		w = h
		n = aK
		x = l
		y = i
		z = j
		A = I
		B = G
		C = D
		goto a
	}
	if kf == 0 {
		goto eh
	}
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kg
	kh = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[47])))
	fp = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[53])))
	qW = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, qV, fp, qW)
	a = m.M
	if do == kg {
		goto ei
	}
	ki = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ki {
		aL = do
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = ki + 1
	aL = do
bM:
	q0 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	q1 = m.G32
	if q0 == q1 {
		goto ej
	}
	dp = aL
	kp = 0
	kq = -2147483647
	kr = fj
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kp
	S = Fn772(m, dp, kr, kq)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d2 == 0 {
		goto ae
	}
	ks = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < ks {
		goto ae
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = kt
	if kt != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ku = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ku {
		goto bN
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = kv
	if kv != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bN:
	fr = 0
	if S == fr {
		fL = fr
		goto Z
	}
	if j == 0 {
		goto af
	}
	kw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kw {
		goto af
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kx
	if kx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	q2 = m.G26
	if S == q2 {
		goto bO
	}
	q3 = m.G14
	if S == q3 {
		goto bO
	}
	q4 = m.G5
	if S != q4 {
		goto el
	}
bO:
	q5 = m.G26
	mL = base.B2i32(S == q5)
	goto bH
eh:
	kz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(kz)+56))
	if fs == 0 {
		goto bP
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	if q6 == 0 {
		goto bP
	}
	kA = 3125
	kB = m.G5
	dq = m.Env.PySlice_New(m, kB, l, kB)
	a = m.M
	if dq != 0 {
		goto em
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = kA
	u = d
	v = f
	w = h
	n = aK
	x = l
	y = i
	z = j
	A = I
	B = G
	C = D
	goto a
ei:
	kj = m.Env.PyErr_Occurred(m)
	a = m.M
	if kj == 0 {
		goto en
	}
	qX = m.G20
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_GivenExceptionMatches(m, kj, qY)
	a = m.M
	if qZ == 0 {
		fL = aK
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	kk = Fn783(m, fp)
	a = m.M
	if kk == 0 {
		fL = aK
		goto Z
	}
	aL = kk
	goto bM
ej:
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d1
	fq = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < kl {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = kl + 1
eo:
	km = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < km {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = km + 1
ep:
	kn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kn {
		goto bQ
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ko
	if ko != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bQ:
	dp = fq
	kp = d1
	kq = 2
	kr = b + 144
	goto ek
el:
	ky = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if 0 <= ky {
		mL = ky
		goto bH
	}
	mF = e
	mG = 3121
	mH = S
	mI = G
	mJ = D
	mK = I
	goto bL
bP:
	r0 = *(*int32)(unsafe.Add(a, uint32(kz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r0
	r1 = m.G1
	r2 = m.G16
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_Format(m, r3, r1+71830, b+32)
	a = m.M
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3125
	u = d
	v = f
	w = h
	n = aK
	x = l
	y = i
	z = j
	A = I
	B = G
	C = D
	goto a
em:
	q7 = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	an = m.T0[q7].(func(*base.Module, int32, int32) int32)(m, e, dq)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < kC {
		goto bR
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kD
	if kD != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bR:
	if an == 0 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = kA
		u = d
		v = f
		w = h
		n = aK
		x = l
		y = i
		z = j
		A = I
		B = G
		C = D
		goto a
	}
	if I == 0 {
		goto ag
	}
	kE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kE {
		goto ag
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kF
	if kF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	kG = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[47])))
	ft = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[64])))
	q9 = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	dr = m.Env.X_PyDict_GetItem_KnownHash(m, q8, ft, q9)
	a = m.M
	if dr == 0 {
		goto eq
	}
	kH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < kH {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = kH + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dr
	a3 = dr
es:
	rd = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[65])))
	re = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(re)+72))
	if kL == 0 {
		goto et
	}
	rf = m.T0[kL].(func(*base.Module, int32, int32) int32)(m, a3, kK)
	a = m.M
	aM = rf
eu:
	if aM == 0 {
		fJ = aK
		goto ac
	}
	kM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kM {
		goto bS
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kN
	if kN != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bS:
	rh = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ri = m.G32
	if rh == ri {
		goto ev
	}
	cb = aM
	a4 = 0
	kS = -2147483647
	kT = fj
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a4
	rj = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ds
	if ds == 0 {
		fy = cb
		fz = a4
		goto ex
	}
	kU = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kU {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = kU + 1
ey:
	a5 = m.Env.PyObject_Vectorcall(m, cb, kT, kS, ds)
	a = m.M
	if a4 == 0 {
		goto ah
	}
	kV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kV {
		goto ah
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kW
	if kW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ah:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kX = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < kX {
		goto bT
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = kY
	if kY != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kZ {
		goto bU
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = k0
	if k0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bU:
	if a5 != 0 {
		goto ez
	}
	k1 = 0
	fy = k1
	fz = k1
ex:
	k2 = 0
	k3 = 3126
	if fz != 0 {
		bh = e
		bi = k
		bj = g
		bk = k2
		bl = fy
		bm = c
		bn = k3
		bo = d
		bp = f
		bq = h
		br = fz
		bs = l
		bt = i
		bu = j
		bv = an
		bw = G
		bx = D
		goto l
	}
	cn = e
	co = k
	cp = g
	cq = k2
	cr = fy
	cs = c
	ct = k3
	cu = d
	cv = f
	cw = h
	cx = l
	cy = i
	cz = j
	cA = an
	cB = G
	cC = D
	goto k
eq:
	kI = m.Env.PyErr_Occurred(m)
	a = m.M
	if kI == 0 {
		goto bV
	}
	ra = m.G20
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	rc = m.Env.PyErr_GivenExceptionMatches(m, kI, rb)
	a = m.M
	if rc != 0 {
		goto eA
	}
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kJ
	fJ = kJ
	goto ac
bV:
	fu = Fn783(m, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fu
	if fu == 0 {
		fJ = aK
		goto ac
	}
	a3 = fu
	goto es
eA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bV
et:
	rg = m.Env.PyObject_GetAttr(m, a3, kK)
	a = m.M
	aM = rg
	goto eu
ev:
	fv = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < kO {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = kO + 1
eB:
	kP = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < kP {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = kP + 1
eC:
	kQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kQ {
		goto bW
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kR
	if kR != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bW:
	cb = fv
	a4 = fw
	kS = 2
	kT = b + 144
	goto ew
ez:
	if G == 0 {
		goto ai
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < k4 {
		goto ai
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = k5
	if k5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	k6 = 3127
	k7 = 0
	k8 = m.Env.PyObject_Size(m, a5)
	a = m.M
	if k8 == -1 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = k6
		u = d
		v = f
		w = h
		n = k7
		x = l
		y = i
		z = j
		A = an
		B = a5
		C = D
		goto a
	}
	cc = m.Env.PyLong_FromSsize_t(m, k8)
	a = m.M
	if cc == 0 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = k6
		u = d
		v = f
		w = h
		n = k7
		x = l
		y = i
		z = j
		A = an
		B = a5
		C = D
		goto a
	}
	d3 = Fn1173(m, cc, k)
	a = m.M
	if d3 == 0 {
		bC = e
		bD = k
		bE = g
		bF = cc
		bG = b
		bH = c
		bI = 3127
		bJ = d
		bK = f
		bL = h
		bM = 0
		bN = l
		bO = i
		bP = j
		bQ = an
		bR = a5
		bS = D
		goto i
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < k9 {
		goto bX
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = la
	if la != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bX:
	if D == 0 {
		goto aj
	}
	lb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lb {
		goto aj
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lc
	if lc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	cd = 0
	ld = 3128
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[63])))
	le = Fn1142(m, d3, rl)
	a = m.M
	if !(cd <= le) {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = ld
		u = d
		v = f
		w = h
		n = cd
		x = l
		y = i
		z = j
		A = an
		B = a5
		C = d3
		goto a
	}
	lf = le
	E = d3
	H = an
	F = a5
eD:
	if lf == 0 {
		goto eE
	}
	lg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+56))
	if lh == 0 {
		goto eF
	}
	li = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	if li != 0 {
		goto eG
	}
eF:
	rm = *(*int32)(unsafe.Add(a, uint32(lg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rm
	rn = m.G1
	ro = m.G16
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	rq = m.Env.PyErr_Format(m, rp, rn+71830, b+64)
	a = m.M
eH:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3131
	u = d
	v = f
	w = h
	n = cd
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
eI:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = ld
	u = d
	v = f
	w = h
	n = 0
	x = l
	y = i
	z = j
	A = ai
	B = cj
	C = d7
	goto a
bY:
	rR = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[65])))
	rS = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(rS)+72))
	if lU == 0 {
		goto eJ
	}
	rT = m.T0[lU].(func(*base.Module, int32, int32) int32)(m, a6, lT)
	a = m.M
	aN = rT
eK:
	if aN != 0 {
		goto eL
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3132
	u = d
	v = f
	w = h
	n = cd
	x = l
	y = i
	z = j
	A = ai
	B = F
	C = E
	goto a
eE:
	ce = Fn948(m, l1, -1, 1)
	a = m.M
	if ce != 0 {
		goto eM
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3134
	u = d
	v = f
	w = h
	n = cd
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
eN:
	lj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lj {
		goto bZ
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = lk
	if lk != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bZ:
	ll = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[47])))
	fA = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[64])))
	ru = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, rt, fA, ru)
	a = m.M
	if dt == 0 {
		goto eO
	}
	lm = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < lm {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = lm + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	a6 = dt
	goto bY
eG:
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[56])))
	ai = m.T0[li].(func(*base.Module, int32, int32) int32)(m, H, rs)
	a = m.M
	if ai != 0 {
		goto eN
	}
	goto eH
eO:
	ln = m.Env.PyErr_Occurred(m)
	a = m.M
	if ln == 0 {
		goto b0
	}
	rv = m.G20
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = m.Env.PyErr_GivenExceptionMatches(m, ln, rw)
	a = m.M
	if rx != 0 {
		goto eQ
	}
	lo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lo
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3132
	u = d
	v = f
	w = h
	n = lo
	x = l
	y = i
	z = j
	A = ai
	B = F
	C = E
	goto a
b0:
	fB = Fn783(m, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fB
	if fB != 0 {
		a6 = fB
		goto bY
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3132
	u = d
	v = f
	w = h
	n = cd
	x = l
	y = i
	z = j
	A = ai
	B = F
	C = E
	goto a
eQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b0
eM:
	cf = Fn1000(m, ce, F, 1)
	a = m.M
	if cf == 0 {
		lp = 0
		bh = e
		bi = k
		bj = g
		bk = lp
		bl = lp
		bm = c
		bn = 3134
		bo = d
		bp = f
		bq = h
		br = ce
		bs = l
		bt = i
		bu = j
		bv = H
		bw = F
		bx = E
		goto l
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < lq {
		goto b1
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = lr
	if lr != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
b1:
	ls = 0
	ry = Fn1016(m, l1, -1, cf, 1)
	a = m.M
	if !(ls <= ry) {
		ap = e
		aq = k
		ar = g
		as = ls
		at = b
		au = cf
		av = c
		aw = 3134
		ax = d
		ay = f
		az = h
		aA = l
		aB = i
		aC = j
		aD = H
		aE = F
		aF = E
		goto c
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lt {
		goto b2
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = lu
	if lu != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
b2:
	du = 3135
	cg = 0
	lv = m.Env.PyObject_Size(m, H)
	a = m.M
	if lv == -1 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = du
		u = d
		v = f
		w = h
		n = cg
		x = l
		y = i
		z = j
		A = H
		B = F
		C = E
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(lw)+56))
	if fC == 0 {
		goto b3
	}
	rz = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	if rz == 0 {
		goto b3
	}
	dv = m.Env.PyLong_FromSsize_t(m, lv)
	a = m.M
	if dv != 0 {
		goto eR
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = du
	u = d
	v = f
	w = h
	n = cg
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
b4:
	mF = W
	mG = lS
	mH = j
	mI = F
	mJ = E
	mK = H
	goto bL
b5:
	lS = 3138
	goto b4
b6:
	p = W
	q = k
	r = g
	o = b
	s = c
	t = lQ
	u = d
	v = f
	w = h
	n = lR
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
b3:
	rM = *(*int32)(unsafe.Add(a, uint32(lw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rM
	rN = m.G1
	rO = m.G16
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_Format(m, rP, rN+71830, b+48)
	a = m.M
	p = e
	q = k
	r = g
	o = b
	s = c
	t = du
	u = d
	v = f
	w = h
	n = cg
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
eR:
	lx = m.G5
	dw = m.Env.PySlice_New(m, dv, lx, lx)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ly {
		goto b7
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lz
	if lz != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
b7:
	if dw == 0 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = du
		u = d
		v = f
		w = h
		n = cg
		x = l
		y = i
		z = j
		A = H
		B = F
		C = E
		goto a
	}
	rA = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	W = m.T0[rA].(func(*base.Module, int32, int32) int32)(m, e, dw)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lA {
		goto b8
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lB
	if lB != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
b8:
	if W == 0 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = du
		u = d
		v = f
		w = h
		n = cg
		x = l
		y = i
		z = j
		A = H
		B = F
		C = E
		goto a
	}
	lC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lC {
		goto b9
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lD
	if lD != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b9:
	rB = m.G26
	if W == rB {
		goto ca
	}
	rC = m.G14
	if W == rC {
		goto ca
	}
	rD = m.G5
	if W != rD {
		goto eS
	}
ca:
	rE = m.G26
	lF = base.B2i32(W == rE)
eT:
	if lF == 0 {
		e = W
		dk = h
		dl = j
		G = F
		D = E
		I = H
		dm = l
		dn = k
		goto t
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rG = m.G11
	rH = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[49])))
	if rF != rG {
		goto eU
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if lG <= d4 {
		goto cb
	}
	if d4 <= lG>>1 {
		goto cb
	}
	lH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lH {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = lH + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d4 + 1
	rI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(rI+d4<<2))) = dx
y:
	ch = Fn948(m, l1, -1, 1)
	a = m.M
	if ch != 0 {
		goto eW
	}
	lQ = 3139
	lR = cg
	goto b6
eU:
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	lI = 0
	d5 = m.Env.PyObject_VectorcallMethod(m, rL, b+144, int32(-2147483646), lI)
	a = m.M
	if d5 == lI {
		goto b5
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < lJ {
		goto y
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = lK
	if lK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	goto y
cb:
	rJ = m.Env.PyList_Append(m, l1, dx)
	a = m.M
	if 0 <= rJ {
		goto y
	}
	goto b5
eX:
	lS = 3137
	goto b4
eS:
	lE = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if lE < 0 {
		goto eX
	}
	lF = lE
	goto eT
eW:
	lL = m.Env.PyObject_Size(m, ch)
	a = m.M
	if lL == -1 {
		ap = W
		aq = k
		ar = g
		as = 0
		at = b
		au = ch
		av = c
		aw = 3139
		ax = d
		ay = f
		az = h
		aA = l
		aB = i
		aC = j
		aD = H
		aE = F
		aF = E
		goto c
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < lM {
		goto cc
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = lN
	if lN != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cc:
	d6 = m.Env.PyLong_FromSsize_t(m, lL)
	a = m.M
	if d6 == 0 {
		lQ = 3139
		lR = 0
		goto b6
	}
	lO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lO {
		e = W
		dk = d6
		dl = j
		G = F
		D = E
		I = H
		dm = l
		dn = k
		goto t
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lP
	if lP == 0 {
		m0 = d6
		m1 = W
		m2 = j
		m3 = F
		m4 = E
		m5 = H
		goto bD
	}
	e = W
	dk = d6
	dl = j
	G = F
	D = E
	I = H
	dm = l
	dn = k
	goto t
eJ:
	rU = m.Env.PyObject_GetAttr(m, a6, lT)
	a = m.M
	aN = rU
	goto eK
eL:
	lV = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lV {
		goto cd
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lW
	if lW != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cd:
	rV = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	rW = m.G32
	if rV == rW {
		goto eY
	}
	a7 = 0
	ci = aN
	l8 = -2147483647
	l9 = fj
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	rX = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dy
	if dy == 0 {
		fG = a7
		fH = ci
		goto e0
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ma {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = ma + 1
e1:
	cj = m.Env.PyObject_Vectorcall(m, ci, l9, l8, dy)
	a = m.M
	if a7 == 0 {
		goto ak
	}
	mb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < mb {
		goto ak
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = mc
	if mc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ak:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	md = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < md {
		goto ce
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = me
	if me != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	mf = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < mf {
		goto cf
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = mg
	if mg != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
cf:
	if cj != 0 {
		goto e2
	}
	mh = 0
	fG = mh
	fH = mh
e0:
	fI = 0
	mi = 3132
	if fH == fI {
		cn = e
		co = k
		cp = g
		cq = fG
		cr = fI
		cs = c
		ct = mi
		cu = d
		cv = f
		cw = h
		cx = l
		cy = i
		cz = j
		cA = ai
		cB = F
		cC = E
		goto k
	}
	bh = e
	bi = k
	bj = g
	bk = fG
	bl = fI
	bm = c
	bn = mi
	bo = d
	bp = f
	bq = h
	br = fH
	bs = l
	bt = i
	bu = j
	bv = ai
	bw = F
	bx = E
	goto l
eY:
	fD = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < lX {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = lX + 1
e3:
	lY = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < lY {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = lY + 1
e4:
	lZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lZ {
		goto cg
	}
	l7 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = l7
	if l7 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cg:
	a7 = fE
	ci = fD
	l8 = 2
	l9 = b + 144
	goto eZ
e2:
	mj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mj {
		goto ch
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mk
	if mk != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ch:
	ml = m.Env.PyObject_Size(m, cj)
	a = m.M
	if ml == -1 {
		goto bK
	}
	ck = m.Env.PyLong_FromSsize_t(m, ml)
	a = m.M
	if ck == 0 {
		goto bK
	}
	d7 = Fn1173(m, ck, k)
	a = m.M
	if d7 == 0 {
		ap = e
		aq = k
		ar = g
		as = 0
		at = b
		au = ck
		av = c
		aw = 3133
		ax = d
		ay = f
		az = h
		aA = l
		aB = i
		aC = j
		aD = ai
		aE = cj
		aF = E
		goto c
	}
	mm = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mm {
		goto ci
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = mn
	if mn != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ci:
	mo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mo {
		goto cj
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mp
	if mp != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cj:
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[63])))
	mq = Fn1142(m, d7, rZ)
	a = m.M
	if 0 <= mq {
		lf = mq
		E = d7
		H = ai
		F = cj
		goto eD
	}
	goto eI
eg:
	cl = Fn1000(m, aa, f, 1)
	a = m.M
	if cl == 0 {
		ap = e
		aq = V
		ar = g
		as = 0
		at = b
		au = aa
		av = c
		aw = 3140
		ax = d
		ay = f
		az = h
		aA = am
		aB = i
		aC = j
		aD = I
		aE = G
		aF = D
		goto c
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mr {
		goto ck
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ms
	if ms != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ck:
	mt = 0
	r5 = Fn1016(m, l1, -1, cl, 1)
	a = m.M
	if !(mt <= r5) {
		bh = e
		bi = V
		bj = g
		bk = 0
		bl = mt
		bm = c
		bn = 3140
		bo = d
		bp = f
		bq = h
		br = cl
		bs = am
		bt = i
		bu = j
		bv = I
		bw = G
		bx = D
		goto l
	}
	mu = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mu {
		goto cl
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = mv
	if mv != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
cl:
	r6 = m.G26
	if l4 == r6 {
		goto cm
	}
	r7 = m.G14
	if l4 == r7 {
		goto cm
	}
	r8 = m.G5
	if l4 != r8 {
		goto e5
	}
cm:
	r9 = m.G26
	my = base.B2i32(l4 == r9)
e6:
	if my == 0 {
		goto e7
	}
	mz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mz {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = mz + 1
e8:
	mE = h
e9:
	dD = e
	dE = V
	dF = g
	nF = mE
	nG = b
	dG = c
	dH = d
	dI = f
	dJ = h
	dK = am
	dL = i
	dM = j
	dN = I
	dO = G
	dP = D
	goto cy
e5:
	mw = 0
	mx = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if mw <= mx {
		my = mx
		goto e6
	}
	dz = V
	dA = 3141
	dB = mw
	goto u
e7:
	mA = m.G5
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < mB {
		mD = mA
		goto fa
	}
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(mC))) = mB + 1
	mD = mC
fa:
	mE = mD
	goto e9
ec:
	sa = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[49])))
	mN = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < mN {
		ab = fK
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = mN + 1
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[49])))
	ab = sc
	goto ab
ed:
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	mQ = 0
	d9 = m.Env.PyObject_VectorcallMethod(m, si, b+144, int32(-2147483646), mQ)
	a = m.M
	if d9 == mQ {
		goto bB
	}
	mR = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < mR {
		goto x
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = mS
	if mS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	goto x
bI:
	sg = m.Env.PyList_Append(m, l1, ab)
	a = m.M
	if 0 <= sg {
		goto x
	}
	goto bB
ef:
	mV = m.Env.PyObject_Size(m, cm)
	a = m.M
	if mV == -1 {
		bC = e
		bD = k
		bE = g
		bF = cm
		bG = b
		bH = c
		bI = 3122
		bJ = d
		bK = f
		bL = h
		bM = 0
		bN = l
		bO = i
		bP = S
		bQ = I
		bR = G
		bS = D
		goto i
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mW {
		goto cn
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mX
	if mX != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cn:
	ea = m.Env.PyLong_FromSsize_t(m, mV)
	a = m.M
	if ea == 0 {
		m6 = 3122
		m7 = 0
		goto bC
	}
	mY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mY {
		h = ea
		j = S
		am = l
		V = k
		goto bq
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mZ
	if mZ != 0 {
		h = ea
		j = S
		am = l
		V = k
		goto bq
	}
	goto bE
	goto bE
}
func Fn4317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, cm, b, cn, aa, ab, aw, co, cp, s, R, cq, cr, cs, S, ax int32
	var e, ay, ct, ac, cu, F, az, T, cv, cw, cx, aA, aB, aC, cy, cz int32
	var cA, aD, h, cB, aE, cC, aF, cD, cE, i, aG, aH, aI, cF, cG, ad int32
	var ae, aJ, aK, aL, aM, G, aN, v, aO, cH, af, aP, aQ, aR, aS, cI int32
	var aT, cJ, ag, cK, H, aU, aV, cL, cM, cN, cO, cP, aW, j, cQ, cR int32
	var ah, ai, aX, aY, aZ, a0, w, a1, I, a2, a3, k, a4, a5, a6, a7 int32
	var aj, cS, cT, a8, cU, a9, cV, ba, cW, ak, cX, J, bb, bc, cY, cZ int32
	var c0, bd, be, f, c1, bf, c2, bg, c3, c4, l, U, bh, c5, c6, al int32
	var am, bi, bj, bk, bl, K, x, bm, bn, V, bo, bp, bq, br, bs, bt int32
	var c, bu, c7, bv, c8, bw, c9, da, y, db, dc, an, bx, by, bz, bA int32
	var dd, bB, de, ao, df, L, bC, bD, dg, dh, di, dj, dk, bE, bF, bG int32
	var bH, g, dl, bI, dm, bJ, dn, do, z, dp, dq, dr, ap, aq, bK, bL int32
	var bM, bN, bO, N, A, bP, d, bQ, bR, bS, bT, bU, bV, ds, bW, dt int32
	var bX, du, bY, dv, dw, bZ, dx, b0, dy, dz, n, dA, b1, b2, b3, ar int32
	var W, b4, as, b5, X, b6, b7, b8, O, P, B, Y, b9, ca, cb, cc int32
	var cd, at, au, o, p, q, ce, C, D, E, cf, cg, t, u, ch, ci int32
	var r, Z, cj, ck, cl, Q int32
	var dB int64
	_, _ = cs, cx
	av = 0
	cm = m.G0
	b = cm - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	cn = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	if l3 == av {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 66329
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 107423
	cv = m.G16
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, T+106803, b)
	a = m.M
b:
	cl = m.G1
	Fn4167(m, cl+66286, 90, cl+843)
	a = m.M
	Q = 0
d:
	m.G0 = b + 64
	return Q
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z == 0 {
		Q = r
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		Q = r
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		Q = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	Q = r
	goto d
e:
	if t == 0 {
		r = u
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		r = u
		goto c
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		r = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	r = u
	goto c
f:
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cf {
		t = C
		u = E
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cg
	if cg != 0 {
		t = C
		u = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = C
	u = E
	goto e
a:
	ce = m.G1
	Fn4167(m, ce+66286, q, ce+843)
	a = m.M
	C = o
	D = p
	E = 0
	goto f
i:
	o = 0
	p = at
	q = au
	goto a
v:
	at = cd
	au = 93
	goto i
g:
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto w
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	cb = m.G1
	Fn4167(m, cb+66286, Y, cb+843)
	a = m.M
	cc = 0
	if P != 0 {
		C = O
		D = P
		E = cc
		goto f
	}
	t = O
	u = cc
	goto e
x:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	b8 = 98
	if n == 0 {
		o = d
		p = c
		q = b8
		goto a
	}
	O = d
	P = c
	B = n
	Y = b8
	goto g
j:
	C = X
	D = c
	E = X
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(as))) = b5 + 1
	X = as
	goto j
A:
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		X = W
		goto j
	}
	as = W
	b5 = b4
	goto z
k:
	dl = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[71])))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bJ == 0 {
		goto X
	}
	dn = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, e, bI)
	a = m.M
	z = dn
Y:
	dp = m.G5
	if z != 0 {
		goto Z
	}
	O = dp
	P = c
	B = g
	Y = 98
	goto g
aa:
	if 1073741823 < U {
		goto B
	}
	bF = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bG = m.G1
	Fn4167(m, bG+66286, 94, bG+843)
	a = m.M
	bH = 0
	C = bH
	D = k
	E = bH
	goto f
h:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
ab:
	c7 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[72])))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bw == 0 {
		goto ac
	}
	c9 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, e, bv)
	a = m.M
	y = c9
ad:
	if y != 0 {
		goto ae
	}
	O = 0
	P = c
	B = c
	Y = 96
	goto g
l:
	c1 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[73])))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bg == 0 {
		goto af
	}
	c3 = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, f, bf)
	a = m.M
	l = c3
ag:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto aa
	}
	if 1073741823 < U {
		goto C
	}
	bh = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c6 = m.G32
	if c5 == c6 {
		goto ah
	}
	K = l
	x = 0
	bm = b + 60
	bn = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	V = Fn4163(m, K, bm, bn)
	a = m.M
	if x == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if V != 0 {
		goto aj
	}
	at = k
	au = 94
	goto i
n:
	be = m.G1
	Fn4167(m, be+66286, 91, be+843)
	a = m.M
	r = 0
	goto c
o:
	cB = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[70])))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aF == 0 {
		goto ak
	}
	cD = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	i = cD
al:
	if i != 0 {
		goto am
	}
	aG = 0
	O = aG
	P = aG
	B = h
	Y = 91
	goto g
an:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto ao
	}
	cy = m.G20
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aC, cz)
	a = m.M
	if cA == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aD = Fn4170(m, ac)
	a = m.M
	if aD == 0 {
		goto n
	}
	h = aD
	goto o
ap:
	if s == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	ay = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[68])))
	ac = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[69])))
	cu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ac, cu)
	a = m.M
	if F == 0 {
		goto an
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		h = F
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = az + 1
	h = F
	goto o
t:
	if l2 != 1 {
		goto W
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	e = S
	goto p
u:
	co = m.G1
	cp = Fn4296(m, l3, l1+l2<<2, b+56, b+52, l2, aa, co+66329)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cp < 0 {
		goto ap
	}
	if l2 != 0 {
		e = s
		goto p
	}
	if s != 0 {
		e = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 66329
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 107423
	cq = m.G16
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, R+106803, b+32)
	a = m.M
	goto b
V:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	goto u
ak:
	cE = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	i = cE
	goto al
am:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto E
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cG = m.G32
	if cF == cG {
		goto as
	}
	G = i
	aN = b + 60
	v = 0
	aO = -2147483647
at:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	af = Fn4163(m, G, aN, aO)
	a = m.M
	if v == 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto F
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	if aS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if af == 0 {
		goto n
	}
	cI = m.G5
	if af != cI {
		c = af
		goto h
	}
	aT = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[68])))
	ag = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[74])))
	cK = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ag, cK)
	a = m.M
	if H == 0 {
		goto au
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		j = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aU + 1
	j = H
G:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cR = m.G32
	if cQ == cR {
		goto av
	}
	w = 0
	a1 = b + 60
	I = j
	a2 = -2147483648
aw:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	k = Fn4163(m, I, a1, a2)
	a = m.M
	if w == a3 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto r
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	aj = 0
	cS = m.G5
	if k != 0 {
		goto ax
	}
	o = aj
	p = cS
	q = 93
	goto a
as:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aJ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aJ + 1
ay:
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
az:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto I
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	G = ad
	aN = b + 56
	v = ae
	aO = 2
	goto at
au:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto aA
	}
	cL = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.G5
	cO = m.Env.PyErr_GivenExceptionMatches(m, aV, cM)
	a = m.M
	if cO == 0 {
		cd = cN
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	cP = m.G5
	aW = Fn4170(m, ag)
	a = m.M
	if aW == 0 {
		cd = cP
		goto v
	}
	j = aW
	goto G
av:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aX {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aX + 1
aB:
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aY {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY + 1
aC:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto J
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	w = ai
	a1 = b + 56
	I = ah
	a2 = 1
	goto aw
ax:
	cT = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < a8 {
		goto K
	}
	cU = m.G5
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = a9
	if a9 != 0 {
		goto K
	}
	cV = m.G5
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
K:
	ba = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[68])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[69])))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cW, ak, cX)
	a = m.M
	if J == 0 {
		goto aD
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		f = J
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
	f = J
	goto l
aD:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto L
	}
	cY = m.G20
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, bc, cZ)
	a = m.M
	if c0 != 0 {
		goto aE
	}
	o = aj
	p = k
	q = 94
	goto a
L:
	bd = Fn4170(m, ak)
	a = m.M
	if bd != 0 {
		f = bd
		goto l
	}
	o = aj
	p = k
	q = 94
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
af:
	c4 = m.Env.PyObject_GetAttr(m, f, bf)
	a = m.M
	l = c4
	goto ag
ah:
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bi {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bi + 1
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bj + 1
aG:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto M
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	K = al
	x = am
	bm = b + 56
	bn = 2
	goto ai
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bs {
		c = k
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bt
	if bt != 0 {
		c = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = k
	goto h
ac:
	da = m.Env.PyObject_GetAttr(m, e, bv)
	a = m.M
	y = da
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.Env.PyObject_VectorcallMethod(m, dc, b+56, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if an == 0 {
		at = c
		au = 96
		goto i
	}
	dd = m.G5
	if an != dd {
		W = an
		goto A
	}
	bB = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[68])))
	ao = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[75])))
	df = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, de, ao, df)
	a = m.M
	if L == 0 {
		goto aH
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		g = L
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bC + 1
	g = L
	goto k
aH:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto P
	}
	dg = m.G20
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.G5
	dj = m.Env.PyErr_GivenExceptionMatches(m, bD, dh)
	a = m.M
	if dj != 0 {
		goto aI
	}
	o = di
	p = c
	q = 98
	goto a
P:
	dk = m.G5
	bE = Fn4170(m, ao)
	a = m.M
	if bE != 0 {
		g = bE
		goto k
	}
	o = dk
	p = c
	q = 98
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
X:
	do = m.Env.PyObject_GetAttr(m, e, bI)
	a = m.M
	z = do
	goto Y
Z:
	dq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dr = m.G32
	if dq == dr {
		goto aJ
	}
	bO = b + 60
	N = g
	A = 0
	bP = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	d = Fn4163(m, N, bO, bP)
	a = m.M
	if A == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	ds = m.G5
	if d != 0 {
		goto aL
	}
	o = ds
	p = c
	q = 98
	goto a
aJ:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bK {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK + 1
aM:
	bL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bL {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bL + 1
aN:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	bO = b + 56
	N = ap
	A = aq
	bP = 2
	goto aK
aL:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bW + 1
aO:
	dt = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < bX {
		goto T
	}
	du = m.G5
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = bY
	if bY != 0 {
		goto T
	}
	dv = m.G5
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
T:
	dw = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[72])))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if b0 == 0 {
		goto aP
	}
	dy = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, e, bZ)
	a = m.M
	n = dy
aQ:
	if n == 0 {
		goto x
	}
	dA = m.Env.PyObject_SetItem(m, c, n, d)
	a = m.M
	if dA < 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		X = d
		goto j
	}
	ar = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		as = d
		b5 = ar
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	W = d
	goto A
aP:
	dz = m.Env.PyObject_GetAttr(m, e, bZ)
	a = m.M
	n = dz
	goto aQ
}
func Fn6929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, mo, b, c, mp, mq, fh, mr, ms, mt, fi, mu, dy, mv, bm, fj int32
	var fk, mw, mx, my, fl, dz, fm, dA, fn, dB, mz, dC, mA, dD, mB, fo int32
	var dE, mC, mD, mE, dF, dG, dH, dI, fp, bn, mF, mG, mH, bo, bp, bq int32
	var br, fq, fr, fs, ft, fu, fv, mI, bs, mJ, mK, dJ, mL, mM, mN, fw int32
	var dK, dL, dM, fx, dN, mO, mP, mQ, fy, fz, dO, dP, mR, dQ, dR, dS int32
	var fA, fB, fC, mS, fD, fE, am, mT, mU, ch, dT, fF, fG, fH, fI, a1 int32
	var fJ, fK, fL, mV, mW, mX, fM, dU, fN, fO, dV, fP, fQ, fR, fS, an int32
	var fT, fU, mY, dW, mZ, bt, fV, fW, m0, m1, m2, fX, a2, fY, m3, m4 int32
	var dX, fZ, f0, f1, f2, ao, f3, f4, m5, dY, m6, bu, f5, f6, m7, m8 int32
	var m9, f7, dZ, bv, f8, na, nb, d0, f9, ga, gb, gc, gd, d1, ge, nc int32
	var d2, nd, bw, gf, gg, ne, nf, ng, gh, L, nh, ni, ci, d3, gi, gj int32
	var gk, gl, gm, bx, gn, gp, d4, nj, cj, gq, gr, gs, gt, gu, by, nk int32
	var nl, a3, d5, nm, nn, N, no, np, ck, d6, gv, gw, gx, gy, bz, d7 int32
	var gz, gA, d8, bA, gB, gC, gD, gE, gF, gG, nq, cl, bB, gH, gI, gJ int32
	var nr, d9, aD, ns, gK, ea, gL, eb, gM, nt, gN, x, nu, nv, gO, nw int32
	var nx, gP, gQ, ny, ec, nz, bC, gR, gS, nA, nB, nC, gT, a4, gU, gV int32
	var O, nD, nE, a5, bD, gW, gX, ed, gY, gZ, aE, cm, cn, co, ee, nF int32
	var cp, g0, g1, g2, g3, ef, a6, nG, g4, g5, aF, nH, g6, g7, g8, ap int32
	var g9, nI, ha, hb, aG, hc, hd, he, cq, nJ, hf, aH, nK, cr, cs, hg int32
	var hh, hi, hj, a7, bE, hk, hl, eg, bF, hm, hn, ho, hp, hq, hr, hs int32
	var ht, nL, nM, nN, nO, nP, ct, hu, hv, cu, bG, P, Q, hw, hx, nQ int32
	var eh, aI, nR, hy, ei, hz, ej, hA, nS, aq, ar, as, ek, nT, nU, nV int32
	var nW, hB, hC, nX, el, nY, bH, hD, hE, nZ, n0, n1, hF, R, n2, n3 int32
	var cv, em, hG, hH, hI, hJ, hK, a8, hL, hM, n4, n5, n6, n7, n8, bI int32
	var n9, hN, oa, cw, hO, hP, en, hQ, hR, hS, hT, bJ, hU, hV, hW, hX int32
	var hY, ob, oc, od, cx, hZ, h0, oe, a9, S, T, U, V, W, of, h1 int32
	var og, h2, oh, oi, D, h3, oj, ok, ol, om, h4, h5, h6, h7, h8, cy int32
	var on, oo, X, cz, op, h9, eo, oq, ia, or, os, aJ, ot, ou, cA, ep int32
	var ib, ic, id, ie, bK, eq, ig, ih, ba, ii, ij, ik, il, im, in, cB int32
	var io, ip, er, iq, ov, bL, ow, ox, oy, cC, ir, is, oz, it, iu, iv int32
	var iw, oA, oB, ix, es, iy, iz, oC, oD, aK, aL, et, iA, iB, oE, oF int32
	var cD, eu, ev, ew, ex, ey, n, o, p, q, h, v, E, cE, iC, iD int32
	var iE, iF, iG, cF, iH, iI, cG, iJ, iK, iL, oG, oH, oI, bb, oJ, iM int32
	var oK, oL, oM, iN, oN, oO, oP, oQ, aM, iO, iP, iQ, iR, iS, iT, iU int32
	var oR, iV, oS, oT, oU, oV, oW, iW, oX, J, at, bM, au, av, bc, oY int32
	var oZ, o0, o1, o2, ez, iX, iY, o3, o4, o5, o6, eA, Y, bd, Z, aa int32
	var iZ, cH, i0, i1, i2, i3, cI, i4, i5, cJ, i6, i7, i8, cK, i9, ja int32
	var jb, cL, jc, jd, je, cM, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo int32
	var F, y, o7, jp, o8, jq, o9, pa, pb, jr, pc, pd, pe, pf, aN, js int32
	var jt, ju, jv, jw, jx, jy, pg, ph, pi, pj, cN, jz, jA, eB, eC, cO int32
	var jB, i, f, cP, jC, jD, cQ, jE, jF, cR, jG, jH, jI, eD, eE, eF int32
	var be, bf, pk, jJ, pl, pm, pn, jK, po, pp, pq, pr, aO, jL, jM, jN int32
	var jO, jP, jQ, jR, ps, jS, pt, pu, aw, ab, K, j, ax, aP, aQ, ay int32
	var aR, pv, pw, px, py, pz, eG, jT, jU, pA, eH, bN, bO, aS, bP, bQ int32
	var pB, pC, bR, jV, bS, bT, bU, bV, jW, jX, cS, jY, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, cT, pD, kd, cU, ke, kf int32
	var kg, kh, ki, kj, bW, bX, ac, bY, az, kk, kl, cV, km, kn, ko, cW int32
	var kp, kq, A, bg, k, ad, aT, pE, kr, pF, ks, pG, pH, pI, kt, pJ int32
	var pK, pL, pM, aA, ku, kv, kw, kx, ky, kz, eI, pN, cX, kA, kB, cY int32
	var cZ, eJ, c0, c1, eK, kC, c2, c3, bZ, c4, w, B, e, aU, kD, pO int32
	var eL, pP, b0, eM, kE, kF, pQ, pR, pS, eN, c5, pT, c6, b1, pU, kG int32
	var eO, c7, pV, kH, pW, kI, pX, pY, G, pZ, kJ, p0, kK, p1, p2, kL int32
	var eP, p3, p4, p5, p6, eQ, p7, p8, p9, qa, c8, kM, kN, kO, kP, kQ int32
	var qb, eR, qc, b2, eS, kR, kS, qd, qe, qf, eT, qg, b3, c9, qh, kT int32
	var kU, da, qi, kV, qj, kW, qk, ql, ae, qm, kX, qn, kY, qo, qp, kZ int32
	var qq, qr, qs, qt, k0, k1, eU, k2, db, k3, k4, k5, k6, qu, qv, qw int32
	var qx, k7, k8, qy, H, C, I, qz, eV, b4, d, aV, aB, dc, k9, la int32
	var lb, dd, lc, ld, le, de, lf, lg, lh, af, eW, qA, li, lj, lk, eX int32
	var ll, b5, lm, eY, ln, bh, eZ, bi, lo, qB, e0, qC, b6, e1, lp, lq int32
	var qD, qE, qF, df, qG, dg, b7, qH, lr, dh, qI, ls, qJ, lt, qK, qL int32
	var z, lu, qM, lv, qN, lw, qO, qP, lx, e2, ly, e3, di, lz, lA, lB int32
	var lC, qQ, qR, qS, qT, lD, lE, qU, lF, qV, e4, qW, b8, e5, lG, lH int32
	var qX, qY, qZ, dj, q0, b9, dk, q1, lI, e6, dl, q2, lJ, q3, lK, q4 int32
	var q5, ag, lL, q6, lM, q7, lN, q8, q9, e7, lO, lP, lQ, ra, e8, e9 int32
	var dm, lR, lS, lT, lU, rb, rc, rd, re, lV, lW, lX, rf, rg, rh, aW int32
	var aX, aY, ah, ai, ri, dn, rj, rk, lY, do, lZ, l3, l4, l5, l6, l7 int32
	var bj, dp, dq, rl, rm, dr, l8, l9, ma, mb, mc, md, ca, fa, fb, fc int32
	var fd, me, r, s, g, l, t, u, ds, mf, mg, mh, mi, cb, cc, cd int32
	var ce, cf, mj, mk, aC, aZ, aj, a0, dt, ml, mm, rn, mn, cg, du, ak int32
	var ro, bk, bl int32
	var fe, dv, dw, dx, ff, fg int64
	_ = rm
	al = 0
	mo = m.G0
	b = mo - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch mp {
	case 0:
		goto b8
	case 1:
		goto b9
	case 2:
		goto ca
	case 3:
		goto cb
	case 4:
		goto cc
	case 5:
		goto cd
	case 6:
		goto ce
	case 7:
		goto cf
	case 8:
		goto cg
	default:
		bk = b
		bl = al
	}
k:
	m.G0 = bk + 64
	return bl
e:
	ro = *(*int32)(unsafe.Add(a, uint32(ak)+60))
	bk = ak
	bl = ro
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(cg)+56)) = -1
	Fn6268(m, cg)
	a = m.M
	ak = du
	goto e
g:
	dt = *(*int32)(unsafe.Add(a, uint32(aj)+44))
	if dt == 0 {
		goto v
	}
	ml = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ml {
		goto v
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = mm
	if mm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
v:
	rn = *(*int32)(unsafe.Add(a, uint32(aZ)+88))
	if rn == 0 {
		cg = aC
		du = aj
		goto p
	}
	Fn6696(m, 1)
	a = m.M
	mn = m.G1
	Fn6255(m, mn+26875, a0, mn+2714)
	a = m.M
	cg = aC
	du = aj
	goto p
w:
	mj = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < mj {
		aC = cb
		aZ = cc
		aj = cd
		a0 = cf
		goto g
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = mk
	if mk != 0 {
		aC = cb
		aZ = cc
		aj = cd
		a0 = cf
		goto g
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	aC = cb
	aZ = cc
	aj = cd
	a0 = cf
	goto g
b:
	ds = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if ds == 0 {
		goto x
	}
	mf = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < mf {
		goto x
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = mg
	if mg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
x:
	if g == 0 {
		goto y
	}
	mh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mh {
		goto y
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = mi
	if mi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if t == 0 {
		aC = r
		aZ = s
		aj = l
		a0 = u
		goto g
	}
	cb = r
	cc = s
	cd = l
	ce = t
	cf = u
	goto w
z:
	me = 0
	r = fa
	s = fb
	g = me
	l = fc
	t = me
	u = fd
	goto b
aD:
	r = l0
	s = l1
	g = 0
	l = b
	t = an
	u = 2607
	goto b
aE:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dc
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dc
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dc
	if b4 == dc {
		goto A
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < k9 {
		goto A
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = la
	if la != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
A:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = lb
	dd = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if dd == lb {
		goto B
	}
	lc = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < lc {
		goto B
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = ld
	if ld != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
B:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = le
	de = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if de == le {
		goto C
	}
	lf = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < lf {
		goto C
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lg
	if lg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
C:
	lh = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	af = *(*int32)(unsafe.Add(a, uint32(lh)))
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(lh))) = eW
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = eW
	if af == eW {
		goto ch
	}
	qA = m.G5
	if af != qA {
		goto ci
	}
ch:
	li = 0
	if af == li {
		goto D
	}
	lj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lj {
		goto D
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lk
	if lk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
D:
	ln = 0
	bh = ln
	eZ = li
	bi = ln
cj:
	Fn6697(m, aB, d+48, d+36, d+40)
	a = m.M
	lo = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[76])))
	e0 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[77])))
	qC = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, qB, e0, qC)
	a = m.M
	if b6 == 0 {
		goto ck
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < e1 {
		dg = e1
		b7 = b6
		goto aF
	}
	lp = e1 + 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = lp
	dg = lp
	b7 = b6
aF:
	qH = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	if 1073741823 < dg {
		goto aG
	}
	lr = dg + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lr
	if lr != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	if qH != b7 {
		goto cl
	}
	qI = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[78])))
	qJ = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(qJ)+72))
	if lt == 0 {
		goto cm
	}
	qK = m.T0[lt].(func(*base.Module, int32, int32) int32)(m, dh, ls)
	a = m.M
	z = qK
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = z
	lu = 2626
	if z != 0 {
		goto co
	}
	ah = 0
	ai = lu
f:
	Fn6707(m, aB, bi, eZ, bh)
	a = m.M
	ri = *(*int32)(unsafe.Add(a, uint32(d)+48))
	Fn6160(m, ri)
	a = m.M
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dn
	rj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Fn6160(m, rj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dn
	rk = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Fn6160(m, rk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dn
	r = eV
	s = aB
	g = dn
	l = d
	t = ah
	u = ai
	goto b
c:
	qz = *(*int32)(unsafe.Add(a, uint32(C)+56))
	eV = H
	b4 = qz
	d = C
	aV = I
	goto aE
aH:
	kD = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[76])))
	eL = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[77])))
	pP = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, pO, eL, pP)
	a = m.M
	if b0 == 0 {
		goto cp
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eM {
		c6 = eM
		b1 = b0
		goto aI
	}
	kE = eM + 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = kE
	c6 = kE
	b1 = b0
aI:
	pU = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	if 1073741823 < c6 {
		goto aJ
	}
	kG = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = kG
	if kG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aJ:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = eO
	c7 = *(*int32)(unsafe.Add(a, uint32(aU)+44))
	if pU != b1 {
		goto cq
	}
	pV = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[78])))
	pW = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(pW)+72))
	if kI == 0 {
		goto cr
	}
	pX = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, c7, kH)
	a = m.M
	G = pX
cs:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = G
	if G != 0 {
		goto ct
	}
	r = w
	s = B
	g = eO
	l = e
	t = 0
	u = 2626
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(bZ)+36)) = 0
	w = c2
	B = c3
	e = bZ
	aU = c4
	goto aH
aK:
	if 1073741823 < eK {
		c2 = cY
		c3 = cZ
		bZ = c0
		c4 = c1
		goto q
	}
	kC = eK + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kC
	if kC != 0 {
		c2 = cY
		c3 = cZ
		bZ = c0
		c4 = c1
		goto q
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	c2 = cY
	c3 = cZ
	bZ = c0
	c4 = c1
	goto q
l:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if aT == 0 {
		w = A
		B = bg
		e = k
		aU = ad
		goto aH
	}
	pE = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[79])))
	pF = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(pF)+64))
	if ks != 0 {
		goto cu
	}
	pG = m.Env.PyObject_Call(m, aT, kr, int32(0))
	a = m.M
	aA = pG
aL:
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = aA
	ku = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ku {
		goto aM
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kv
	if kv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aM:
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = kw
	if aA == kw {
		H = A
		C = k
		I = ad
		goto c
	}
	kx = Fn6701(m, A, aA, k+60)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ky {
		goto aN
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kz
	if kz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aN:
	if kx == 1 {
		goto cv
	}
	if kx != 0 {
		H = A
		C = k
		I = ad
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(k)+60))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = eI
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = 0
	pN = *(*int32)(unsafe.Add(a, uint32(eI)))
	cY = A
	cZ = bg
	eJ = eI
	c0 = k
	c1 = ad
	eK = pN
	goto aK
m:
	if az == 0 {
		goto E
	}
	kk = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kk {
		goto E
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kl
	if kl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	cV = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	if cV == 0 {
		goto F
	}
	km = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < km {
		goto F
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kn
	if kn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
F:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = ko
	cW = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	if cW == ko {
		goto G
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kp {
		goto G
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kq
	if kq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = 0
	A = bW
	bg = bX
	k = ac
	ad = bY
	goto l
cw:
	if aP == 0 {
		goto H
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < j4 {
		goto H
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = j5
	if j5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
H:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = j6
	if aQ == j6 {
		goto I
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < j7 {
		goto I
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j8
	if j8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
I:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = j9
	if aR == j9 {
		goto J
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ka {
		goto J
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kb
	if kb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
J:
	kc = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	cT = *(*int32)(unsafe.Add(a, uint32(kc)))
	pD = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(kc))) = pD
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = kd
	cU = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if cT == kd {
		goto K
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ke {
		goto K
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = kf
	if kf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
K:
	if ay == 0 {
		goto L
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kg {
		goto L
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kh
	if kh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
L:
	if cU == 0 {
		A = aw
		bg = ab
		k = j
		ad = ax
		goto l
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ki {
		A = aw
		bg = ab
		k = j
		ad = ax
		goto l
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = kj
	if kj != 0 {
		A = aw
		bg = ab
		k = j
		ad = ax
		goto l
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	A = aw
	bg = ab
	k = j
	ad = ax
	goto l
aO:
	jX = *(*int32)(unsafe.Add(a, uint32(jV)+92))
	cS = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jW
	if cS == 0 {
		goto M
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jY {
		goto M
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = jZ
	if jZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
M:
	if bU == 0 {
		goto N
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < j0 {
		goto N
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = j1
	if j1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
N:
	if bV == 0 {
		H = bR
		C = bS
		I = bT
		goto c
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < j2 {
		H = bR
		C = bS
		I = bT
		goto c
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = j3
	if j3 != 0 {
		H = bR
		C = bS
		I = bT
		goto c
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	H = bR
	C = bS
	I = bT
	goto c
n:
	pB = *(*int32)(unsafe.Add(a, uint32(aS)+40))
	pC = *(*int32)(unsafe.Add(a, uint32(aS)+36))
	bR = bN
	jV = bO
	bS = aS
	bT = bP
	bU = bQ
	bV = pC
	jW = pB
	goto aO
O:
	pv = m.G26
	if K == pv {
		goto aP
	}
	pw = m.G14
	if K == pw {
		goto aP
	}
	px = m.G5
	if K != px {
		goto cx
	}
aP:
	py = m.G26
	eG = base.B2i32(K == py)
cy:
	jT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jT {
		goto aQ
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jU
	if jU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aQ:
	if eG < 0 {
		bN = aw
		bO = ab
		aS = j
		bP = ax
		bQ = ay
		goto n
	}
	if eG != 0 {
		goto cw
	}
	pA = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6286(m, pA, aP, aQ, aR)
	a = m.M
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = eH
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = eH
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = eH
	bN = aw
	bO = ab
	aS = j
	bP = ax
	bQ = ay
	goto n
a:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cP == 0 {
		goto P
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jC {
		goto P
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jD
	if jD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
P:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cQ == 0 {
		goto Q
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jE {
		goto Q
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = jF
	if jF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
Q:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cR == 0 {
		goto R
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jG {
		goto R
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = jH
	if jH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
R:
	jI = m.G1
	Fn6255(m, jI+26839, i, jI+2714)
	a = m.M
	Fn6697(m, l1, b+44, b+56, b+52)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eF
	be = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if be == 0 {
		bN = l0
		bO = l1
		aS = b
		bP = c
		bQ = f
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pk = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(pk)+64))
	if jJ != 0 {
		goto cz
	}
	pl = m.Env.PyObject_Call(m, bf, be, int32(0))
	a = m.M
	aO = pl
aR:
	jL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jL {
		goto aS
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jM
	if jM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	jN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jN {
		goto aT
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jO
	if jO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aT:
	if aO == 0 {
		bN = l0
		bO = l1
		aS = b
		bP = c
		bQ = f
		goto n
	}
	jP = Fn6701(m, l0, aO, b+60)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jQ {
		goto aU
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jR
	if jR != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aU:
	if jP == 1 {
		goto cA
	}
	if jP != 0 {
		bN = l0
		bO = l1
		aS = b
		bP = c
		bQ = f
		goto n
	}
	ps = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aw = l0
	ab = l1
	K = ps
	j = b
	ax = c
	aP = eD
	aQ = eE
	ay = f
	aR = eF
	goto O
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if 1073741823 < eC {
		bW = l0
		bX = l1
		ac = b
		bY = c
		az = cO
		goto m
	}
	jB = eC + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = jB
	if jB != 0 {
		bW = l0
		bX = l1
		ac = b
		bY = c
		az = cO
		goto m
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	bW = l0
	bX = l1
	ac = b
	bY = c
	az = cO
	goto m
h:
	if y == 0 {
		bW = l0
		bX = l1
		ac = b
		bY = c
		az = F
		goto m
	}
	o7 = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[79])))
	o8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(o8)+64))
	if jq != 0 {
		goto cB
	}
	o9 = m.Env.PyObject_Call(m, y, jp, int32(0))
	a = m.M
	aN = o9
aW:
	js = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < js {
		goto aX
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jt
	if jt != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aX:
	ju = 2612
	if aN == 0 {
		i = ju
		f = F
		goto a
	}
	jv = Fn6701(m, l0, aN, b+60)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jw {
		goto aY
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jx
	if jx != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aY:
	if jv == 1 {
		goto cC
	}
	if jv != 0 {
		i = ju
		f = F
		goto a
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	pg = *(*int32)(unsafe.Add(a, uint32(jy)))
	eB = jy
	eC = pg
	cO = F
	goto aV
aZ:
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
	F = jm
	y = jo
	goto h
cD:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cJ == 0 {
		goto S
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < i6 {
		goto S
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = i7
	if i7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
S:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i8
	cK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cK == i8 {
		goto T
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < i9 {
		goto T
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ja
	if ja != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
T:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jb
	cL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cL == jb {
		goto U
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jc {
		goto U
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jd
	if jd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
U:
	je = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cM = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(je))) = bM
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jf
	if cM == jf {
		goto V
	}
	jg = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jg {
		goto V
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jh
	if jh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
V:
	if at == 0 {
		goto W
	}
	ji = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ji {
		goto W
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jj
	if jj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
W:
	if av == 0 {
		F = au
		y = bc
		goto h
	}
	jk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jk {
		F = au
		y = bc
		goto h
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jl
	if jl != 0 {
		F = au
		y = bc
		goto h
	}
	jm = au
	jn = av
	jo = bc
	goto aZ
j:
	iZ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cH = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = bd
	if cH == 0 {
		goto X
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < i0 {
		goto X
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = i1
	if i1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
X:
	if Y == 0 {
		goto Y
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i2 {
		goto Y
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = i3
	if i3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Y:
	cI = 2612
	if aa == 0 {
		i = cI
		f = Z
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i4 {
		i = cI
		f = Z
		goto a
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i5
	if i5 != 0 {
		i = cI
		f = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	i = cI
	f = Z
	goto a
Z:
	oY = m.G26
	if J == oY {
		goto a0
	}
	oZ = m.G14
	if J == oZ {
		goto a0
	}
	o0 = m.G5
	if J != o0 {
		goto cE
	}
a0:
	o1 = m.G26
	ez = base.B2i32(J == o1)
cF:
	iX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iX {
		goto a1
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iY
	if iY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a1:
	if ez < 0 {
		Y = at
		bd = bM
		Z = au
		aa = av
		goto j
	}
	if ez != 0 {
		goto cD
	}
	o3 = m.Env.PyThreadState_Get(m)
	a = m.M
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn6286(m, o3, o4, o5, o6)
	a = m.M
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eA
	Y = at
	bd = bM
	Z = au
	aa = av
	goto j
d:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cE == 0 {
		goto aa
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < iC {
		goto aa
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = iD
	if iD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aa:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iE
	if v == iE {
		goto ab
	}
	iF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iF {
		goto ab
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iG
	if iG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cF == 0 {
		goto ac
	}
	iH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < iH {
		goto ac
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = iI
	if iI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
ac:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cG == 0 {
		goto ad
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < iJ {
		goto ad
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = iK
	if iK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ad:
	iL = m.G1
	Fn6255(m, iL+26839, E, iL+2714)
	a = m.M
	Fn6697(m, l1, b+52, b+56, b+44)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = oI
	bb = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if bb == 0 {
		Y = n
		bd = o
		Z = p
		aa = q
		goto j
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(oJ)+64))
	if iM != 0 {
		goto cG
	}
	oK = m.Env.PyObject_Call(m, h, bb, int32(0))
	a = m.M
	aM = oK
a2:
	iO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iO {
		goto a3
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iP
	if iP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a3:
	iQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iQ {
		goto a4
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iR
	if iR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a4:
	if aM == 0 {
		Y = n
		bd = o
		Z = p
		aa = q
		goto j
	}
	iS = Fn6701(m, l0, aM, b+60)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iT {
		goto a5
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iU
	if iU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a5:
	if iS == 1 {
		goto cH
	}
	if iS != 0 {
		Y = n
		bd = o
		Z = p
		aa = q
		goto j
	}
	oR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iV
	J = oR
	at = n
	bM = o
	au = p
	av = q
	bc = iV
	goto Z
ae:
	n = eu
	o = ev
	p = ew
	q = ex
	h = ey
	v = 0
	E = 2614
	goto d
a6:
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = bL
	m.Env.PyObject_GC_Track(m, cD)
	a = m.M
	bk = b
	bl = cD
	goto k
cI:
	oE = m.G4
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	m.Env.PyErr_SetObject(m, oF, g5)
	a = m.M
	i = ef
	f = x
	goto a
o:
	et = 2612
	iA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iA {
		i = et
		f = aK
		goto a
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iB
	if iB != 0 {
		i = et
		f = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	i = et
	f = aK
	goto a
cJ:
	oC = m.G4
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	m.Env.PyErr_SetObject(m, oD, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aK = x
	aL = ap
	goto o
af:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a9
	of = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[80])))
	og = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if h2 == 0 {
		goto cK
	}
	oh = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, a9, h1)
	a = m.M
	D = oh
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	h3 = 2621
	if D != 0 {
		goto cM
	}
	n = S
	o = T
	p = U
	q = V
	h = W
	v = 0
	E = h3
	goto d
ag:
	hw = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hw {
		goto a7
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hx
	if hx != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	nQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eh = nQ
cN:
	aI = *(*int32)(unsafe.Add(a, uint32(eh)))
	if aI == 0 {
		goto cO
	}
	nR = m.G5
	if aI != nR {
		goto cP
	}
cO:
	hy = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if hy != 0 {
		eh = hy
		goto cN
	}
	ei = 0
	aq = ei
	ar = ei
	as = ei
cQ:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cu
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ek
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	nV = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[81])))
	nW = m.Env.PyObject_SetItem(m, nU, nV, cu)
	a = m.M
	if ek <= nW {
		goto cR
	}
	n = aq
	o = ar
	p = P
	q = as
	h = Q
	v = ek
	E = 2613
	goto d
ah:
	nD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	nE = m.G32
	if nD == nE {
		goto cS
	}
	aE = O
	cm = 0
	cn = -2147483648
	co = gJ
ai:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	nF = Fn6235(m, aE, co, cn, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nF
	cp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cp == ee {
		goto aj
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < g0 {
		goto aj
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = g1
	if g1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g2 {
		goto a8
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g3
	if g3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a8:
	ef = 2612
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a6 == 0 {
		i = ef
		f = x
		goto a
	}
	nG = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[82])))
	aF = m.Env.X_PyType_Lookup(m, g4, g5)
	a = m.M
	if aF == 0 {
		goto cI
	}
	nH = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(nH)+136))
	if g6 != 0 {
		goto cT
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g7 {
		ap = aF
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = g7 + 1
	ap = aF
a9:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g9
	nI = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[83])))
	aG = m.Env.X_PyType_Lookup(m, ha, hb)
	a = m.M
	if aG == g9 {
		goto cJ
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+136))
	if hd != 0 {
		goto cU
	}
	he = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < he {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = he + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	hf = hc
	aH = aG
cW:
	nK = m.G32
	if hf == nK {
		goto cX
	}
	a7 = 0
	bE = aH
	hk = gJ
	hl = -2147483648
cY:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	bF = Fn6235(m, bE, hk, hl, eg)
	a = m.M
	if a7 == eg {
		goto ak
	}
	hm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hm {
		goto ak
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hn
	if hn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ho = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ho {
		goto ba
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hp
	if hp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ba:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hq
	if bF == hq {
		aK = x
		aL = ap
		goto o
	}
	hr = Fn6701(m, l0, bF, b+60)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hs {
		goto bb
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ht
	if ht != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bb:
	if hr == 1 {
		goto cZ
	}
	if hr != 0 {
		aK = x
		aL = ap
		goto o
	}
	nL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	nM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cu = nL
	bG = nM
	P = x
	Q = ap
	goto ag
r:
	gU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gU {
		goto bc
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gV
	if gV != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	H = l0
	C = b
	I = c
	goto c
al:
	gH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gH {
		goto bd
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gI
	if gI != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bd:
	gJ = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	nr = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	d9 = nr
c0:
	aD = *(*int32)(unsafe.Add(a, uint32(d9)))
	if aD == 0 {
		goto c1
	}
	ns = m.G5
	if aD != ns {
		goto c2
	}
c1:
	gK = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if gK != 0 {
		d9 = gK
		goto c0
	}
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ea
	gN = ea
	x = ea
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gN
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[84])))
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gO
	nw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	nx = m.Env.PyObject_SetItem(m, nw, nv, cl)
	a = m.M
	if gO <= nx {
		goto c4
	}
	i = 2611
	f = x
	goto a
c5:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	fT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fT {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fT + 1
c6:
	fU = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[76])))
	dW = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[77])))
	mZ = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, mY, dW, mZ)
	a = m.M
	if bt == 0 {
		goto c7
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fV {
		a2 = bt
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = fV + 1
	a2 = bt
be:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	fY = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	dX = m.Env.PyObject_VectorcallMethod(m, m4, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dX
	fZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fZ {
		goto bf
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f0
	if f0 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f1 {
		goto bg
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f2
	if f2 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bg:
	if dX != 0 {
		goto c8
	}
	fa = l0
	fb = l1
	fc = b
	fd = 2607
	goto z
bh:
	r = l0
	s = l1
	g = 0
	l = b
	t = fS
	u = 2606
	goto b
bi:
	mT = *(*int32)(unsafe.Add(a, uint32(am)+4))
	mU = m.G32
	if mT == mU {
		goto c9
	}
	a1 = 0
	fJ = am
	fK = b | 4
	fL = -2147483645
da:
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	mV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mX
	fM = 0
	dU = Fn6235(m, fJ, fK, fL, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dU
	if a1 == fM {
		goto am
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fN {
		goto am
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fO
	if fO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
am:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fP = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < fP {
		goto bj
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = fQ
	if fQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bj:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fR
	if dU != 0 {
		goto c5
	}
	fS = fR
	goto bh
cg:
	mS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mS
	if l2 == 0 {
		H = l0
		C = b
		I = c
		goto c
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fD < 1073741824 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	c2 = l0
	c3 = l1
	bZ = b
	c4 = c
	goto q
cf:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dP
	mR = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fg
	dR = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = fg
	fA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fA
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dP
	if l2 == dP {
		bR = l0
		jV = l1
		bS = b
		bT = c
		bU = dR
		bV = fA
		jW = fB
		goto aO
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fC {
		aw = l0
		ab = l1
		K = l2
		j = b
		ax = c
		aP = dS
		aQ = dO
		ay = dR
		aR = dQ
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fC + 1
	aw = l0
	ab = l1
	K = l2
	j = b
	ax = c
	aP = dS
	aQ = dO
	ay = dR
	aR = dQ
	goto O
ce:
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = ff
	dN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = ff
	mP = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mP
	if l2 != 0 {
		goto dc
	}
	i = 2612
	f = dN
	goto a
cd:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bs
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	mK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dx = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dx
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = dx
	mM = *(*int32)(unsafe.Add(a, uint32(c)+84))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mJ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mN
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mM
	fw = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bs
	dK = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bs
	dL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bs
	dM = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = dx
	if l2 == bs {
		Y = dK
		bd = dL
		Z = dJ
		aa = dM
		goto j
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fx {
		J = l2
		at = dK
		bM = dL
		au = dJ
		av = dM
		bc = fw
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fx + 1
	J = l2
	at = dK
	bM = dL
	au = dJ
	av = dM
	bc = fw
	goto Z
cc:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = dw
	mG = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = dw
	bo = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = dw
	bq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	br = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mH
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mG
	if l2 != 0 {
		goto dd
	}
	n = bo
	o = br
	p = bn
	q = bq
	h = bp
	v = 0
	E = 2623
	goto d
cb:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = dv
	mD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = dv
	dF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = dv
	dH = *(*int32)(unsafe.Add(a, uint32(c)+88))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mE
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mD
	if l2 == 0 {
		eu = dF
		ev = dI
		ew = dE
		ex = dH
		ey = dG
		goto ae
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fp {
		a9 = l2
		S = dF
		T = dI
		U = dE
		V = dH
		W = dG
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fp + 1
	a9 = l2
	S = dF
	T = dI
	U = dE
	V = dH
	W = dG
	goto af
ca:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fe = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = fe
	dC = *(*int32)(unsafe.Add(a, uint32(c)+68))
	mA = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = fe
	dD = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mB
	if l2 == 0 {
		aK = dC
		aL = dD
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fo {
		cu = l2
		bG = dB
		P = dC
		Q = dD
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fo + 1
	cu = l2
	bG = dB
	P = dC
	Q = dD
	goto ag
b9:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fm
	if l2 == 0 {
		a4 = fm
		goto r
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fn {
		cl = l2
		bB = dA
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fn + 1
	cl = l2
	bB = dA
	goto al
b8:
	mq = m.G5
	if l2 == mq {
		goto de
	}
	fh = 0
	if l2 == fh {
		goto df
	}
	mr = m.G1
	ms = m.G16
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	m.Env.PyErr_SetString(m, mt, mr+38893)
	a = m.M
df:
	r = l0
	s = l1
	g = 0
	l = b
	t = fh
	u = 2595
	goto b
de:
	fi = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[76])))
	dy = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[86])))
	mv = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, mu, dy, mv)
	a = m.M
	if bm == 0 {
		goto dg
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fj {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fj + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	am = bm
	goto bi
dg:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto bk
	}
	mw = m.G20
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_GivenExceptionMatches(m, fk, mx)
	a = m.M
	if my != 0 {
		goto di
	}
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fl
	fS = fl
	goto bh
bk:
	dz = Fn6258(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	if dz != 0 {
		am = dz
		goto bi
	}
	fa = l0
	fb = l1
	fc = b
	fd = 2606
	goto z
di:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bk
dd:
	if bo == 0 {
		goto an
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fq {
		goto an
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fr
	if fr != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
an:
	if br == 0 {
		goto ao
	}
	fs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fs {
		goto ao
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ft
	if ft != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ao:
	if bq == 0 {
		F = bn
		y = bp
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fu {
		F = bn
		y = bp
		goto h
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fv
	if fv == 0 {
		jm = bn
		jn = bq
		jo = bp
		goto aZ
	}
	F = bn
	y = bp
	goto h
dc:
	fy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(fy < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
		bW = l0
		bX = l1
		ac = b
		bY = c
		az = dN
		goto m
	}
	fz = fy + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = fz
	eB = l2
	eC = fz
	cO = dN
	goto aV
db:
	fE = fD + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = fE
	cY = l0
	cZ = l1
	eJ = l2
	c0 = b
	c1 = c
	eK = fE
	goto aK
c9:
	ch = *(*int32)(unsafe.Add(a, uint32(am)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(am)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < fF {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = fF + 1
dj:
	fG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fG {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fG + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	fH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fH {
		goto bl
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fI
	if fI != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bl:
	a1 = dT
	fJ = ch
	fK = b
	fL = 4
	goto da
c7:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto dl
	}
	m0 = m.G20
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = m.Env.PyErr_GivenExceptionMatches(m, fW, m1)
	a = m.M
	if m2 == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	fX = Fn6258(m, dW)
	a = m.M
	if fX == 0 {
		goto aD
	}
	a2 = fX
	goto be
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < f3 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = f3 + 1
dm:
	f4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[76])))
	dY = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[77])))
	m6 = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, m5, dY, m6)
	a = m.M
	if bu == 0 {
		goto dn
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f5 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = f5 + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bu
	bv = bu
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	f8 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	d0 = m.Env.PyObject_VectorcallMethod(m, nb, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d0
	f9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < f9 {
		goto bm
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ga
	if ga != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bm:
	gb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gb {
		goto bn
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gc
	if gc != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bn:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gd
	if d0 != 0 {
		goto dq
	}
	r = l0
	s = l1
	g = 0
	l = b
	t = gd
	u = 2608
	goto b
dn:
	f6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f6 == 0 {
		goto bo
	}
	m7 = m.G20
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_GivenExceptionMatches(m, f6, m8)
	a = m.M
	if m9 != 0 {
		goto dr
	}
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f7
	r = l0
	s = l1
	g = ao
	l = b
	t = f7
	u = 2608
	goto b
bo:
	dZ = Fn6258(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dZ
	if dZ != 0 {
		bv = dZ
		goto dp
	}
	r = l0
	s = l1
	g = ao
	l = b
	t = 0
	u = 2608
	goto b
dr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
dq:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d0
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d1
	ge = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[76])))
	d2 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[87])))
	nd = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, nc, d2, nd)
	a = m.M
	if bw == d1 {
		goto ds
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gf {
		L = bw
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gf + 1
	L = bw
bp:
	nh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ni = m.G32
	if nh == ni {
		goto dt
	}
	gm = 0
	bx = L
	gn = b + 4
	gp = -2147483648
du:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(b))) = gm
	nj = Fn6235(m, bx, gn, gp, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nj
	cj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cj == d4 {
		goto ap
	}
	gq = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gq {
		goto ap
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gr
	if gr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
ap:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gt {
		goto bq
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gu
	if gu != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bq:
	by = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if by == 0 {
		eV = l0
		b4 = gs
		d = b
		aV = c
		goto aE
	}
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[82])))
	a3 = Fn6705(m, by, nl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	if a3 == 0 {
		H = l0
		C = b
		I = c
		goto c
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[83])))
	N = Fn6705(m, by, nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	if N == d5 {
		a4 = a3
		goto r
	}
	no = *(*int32)(unsafe.Add(a, uint32(N)+4))
	np = m.G32
	if no == np {
		goto dv
	}
	bz = N
	d7 = d5
	gz = b + 4
	gA = -2147483648
dw:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(b))) = d7
	bA = Fn6235(m, bz, gz, gA, d8)
	a = m.M
	Fn6160(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	gB = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gB {
		goto br
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gC
	if gC != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
br:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gD
	if bA == gD {
		a4 = a3
		goto r
	}
	gE = Fn6701(m, l0, bA, b+60)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gF {
		goto bs
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gG
	if gG != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bs:
	if gE == 1 {
		goto dx
	}
	if gE != 0 {
		a4 = a3
		goto r
	}
	nq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	cl = nq
	bB = by
	goto al
ds:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto dy
	}
	ne = m.G20
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = m.Env.PyErr_GivenExceptionMatches(m, gg, nf)
	a = m.M
	if ng == 0 {
		H = l0
		C = b
		I = c
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dy:
	gh = Fn6258(m, d2)
	a = m.M
	if gh == 0 {
		H = l0
		C = b
		I = c
		goto c
	}
	L = gh
	goto bp
dt:
	ci = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ci
	d3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gi {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gi + 1
dz:
	gj = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < gj {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = gj + 1
dA:
	gk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gk {
		goto bt
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gl
	if gl != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bt:
	gm = ci
	bx = d3
	gn = b
	gp = 1
	goto du
dv:
	ck = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < gv {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = gv + 1
dB:
	gw = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gw {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gw + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ck
	gx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gx {
		goto bu
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gy
	if gy != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bu:
	bz = ck
	d7 = d6
	gz = b
	gA = 1
	goto dw
dx:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = by
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ak = b
	goto e
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	gL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gL {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = gL + 1
dD:
	eb = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < gM {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = gM + 1
dE:
	nt = m.Env.PyException_GetTraceback(m, aD)
	a = m.M
	gN = nt
	x = eb
	goto c3
c4:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gP
	gQ = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[76])))
	ec = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[87])))
	nz = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, ny, ec, nz)
	a = m.M
	if bC == gP {
		goto dF
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gR {
		O = bC
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gR + 1
	O = bC
	goto ah
dF:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto bv
	}
	nA = m.G20
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_GivenExceptionMatches(m, gS, nB)
	a = m.M
	if nC != 0 {
		goto dG
	}
	i = 2612
	f = x
	goto a
bv:
	gT = Fn6258(m, ec)
	a = m.M
	if gT != 0 {
		O = gT
		goto ah
	}
	i = 2612
	f = x
	goto a
dG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bv
cS:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	bD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gW {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gW + 1
dH:
	gX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gX {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = gX + 1
dI:
	ed = 1
	gY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gY {
		aE = bD
		cm = a5
		cn = ed
		co = b
		goto ai
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gZ
	if gZ != 0 {
		aE = bD
		cm = a5
		cn = ed
		co = b
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aE = bD
	cm = a5
	cn = ed
	co = b
	goto ai
cT:
	g8 = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, aF, a6, g4)
	a = m.M
	if g8 == 0 {
		i = ef
		f = x
		goto a
	}
	ap = g8
	goto a9
cU:
	cq = m.T0[hd].(func(*base.Module, int32, int32, int32) int32)(m, aG, a6, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cq
	if cq == 0 {
		aK = x
		aL = ap
		goto o
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	hf = nJ
	aH = cq
	goto cW
cX:
	cr = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hg {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hg + 1
dJ:
	hh = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hh {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = hh + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs
	hi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hi {
		goto bw
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hj
	if hj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bw:
	a7 = cr
	bE = cs
	hk = b
	hl = 1
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ap
	nN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = nN
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a6
	nO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = nO
	nP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = nP
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ct == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hu {
		goto aq
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hv
	if hv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ak = b
	goto e
cP:
	hz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hz {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hz + 1
dL:
	ej = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < hA {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = hA + 1
dM:
	nS = m.Env.PyException_GetTraceback(m, aI)
	a = m.M
	aq = ej
	ar = aI
	as = nS
	goto cQ
cR:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hB
	hC = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[76])))
	el = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[88])))
	nY = *(*int32)(unsafe.Add(a, uint32(el)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, nX, el, nY)
	a = m.M
	if bH == hB {
		goto dN
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hD {
		R = bH
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = hD + 1
	R = bH
bx:
	n2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	n3 = m.G32
	if n2 == n3 {
		goto dO
	}
	hK = 0
	a8 = R
	hL = b | 4
	hM = -2147483648
dP:
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n6
	*(*int32)(unsafe.Add(a, uint32(b))) = hK
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n4
	n8 = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n9
	if bI == 0 {
		hU = a8
		goto dQ
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hN {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = hN + 1
dR:
	oa = m.Env.PyObject_Vectorcall(m, a8, hL, hM, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oa
	cw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cw == 0 {
		goto ar
	}
	hO = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hO {
		goto ar
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hP
	if hP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hQ = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < hQ {
		goto by
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = hR
	if hR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hS {
		goto bz
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hT
	if hT != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bz:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bJ != 0 {
		goto dS
	}
	hU = 0
dQ:
	n = aq
	o = ar
	p = P
	q = as
	h = Q
	v = hU
	E = 2614
	goto d
dN:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto dT
	}
	nZ = m.G20
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = m.Env.PyErr_GivenExceptionMatches(m, hE, n0)
	a = m.M
	if n1 == 0 {
		eu = aq
		ev = ar
		ew = P
		ex = as
		ey = Q
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dT:
	hF = Fn6258(m, el)
	a = m.M
	if hF == 0 {
		eu = aq
		ev = ar
		ew = P
		ex = as
		ey = Q
		goto ae
	}
	R = hF
	goto bx
dO:
	cv = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cv
	em = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < hG {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = hG + 1
dU:
	hH = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < hH {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = hH + 1
dV:
	hI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hI {
		goto bA
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hJ
	if hJ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bA:
	hK = cv
	a8 = em
	hL = b
	hM = 1
	goto dP
dS:
	hV = Fn6701(m, l0, bJ, b+60)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hW {
		goto bB
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hX
	if hX != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bB:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hY
	if hV == 1 {
		goto dW
	}
	if hV != 0 {
		n = aq
		o = ar
		p = P
		q = as
		h = Q
		v = hY
		E = 2614
		goto d
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	a9 = oe
	S = aq
	T = ar
	U = P
	V = as
	W = Q
	goto af
dW:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Q
	ob = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ob
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = P
	oc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = od
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cx == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hZ {
		goto as
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = h0
	if h0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ak = b
	goto e
cK:
	oi = m.Env.PyObject_GetAttr(m, a9, h1)
	a = m.M
	D = oi
	goto cL
cM:
	oj = m.G26
	if D == oj {
		goto bC
	}
	ok = m.G14
	if D == ok {
		goto bC
	}
	ol = m.G5
	if D != ol {
		goto dX
	}
bC:
	om = m.G26
	h6 = base.B2i32(D == om)
dY:
	h7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h7 {
		goto bD
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h8
	if h8 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bD:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy
	if h6 == cy {
		goto dZ
	}
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[90])))
	X = Fn6228(m, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	cz = 2622
	if X == 0 {
		n = S
		o = T
		p = U
		q = V
		h = W
		v = cy
		E = cz
		goto d
	}
	op = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[80])))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	oq = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(oq)+72))
	if ia == 0 {
		goto d0
	}
	or = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, eo, h9)
	a = m.M
	aJ = or
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	if aJ == 0 {
		n = S
		o = T
		p = U
		q = V
		h = W
		v = cy
		E = cz
		goto d
	}
	ot = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ou = m.G32
	if ot == ou {
		goto d2
	}
	bK = X
	eq = 0
	ig = -2147483647
	ih = b + 4
d3:
	*(*int32)(unsafe.Add(a, uint32(b))) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	ba = Fn6235(m, bK, ih, ig, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	Fn6160(m, eq)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ii {
		goto bE
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ij
	if ij != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bE:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < il {
		goto bF
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = im
	if im != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bF:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = in
	if ba == in {
		n = S
		o = T
		p = U
		q = V
		h = W
		v = ik
		E = cz
		goto d
	}
	cB = 0
	Fn6291(m, ba, cB, cB, cB)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < io {
		goto bG
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ip
	if ip != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	n = S
	o = T
	p = U
	q = V
	h = W
	v = cB
	E = cz
	goto d
dX:
	h4 = 0
	h5 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if h5 < h4 {
		n = S
		o = T
		p = U
		q = V
		h = W
		v = h4
		E = h3
		goto d
	}
	h6 = h5
	goto dY
dZ:
	er = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iq = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < iq {
		bL = er
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = iq + 1
	ov = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bL = ov
d4:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = W
	ow = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ow
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	ox = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ox
	oy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = oy
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cC == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ir = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ir {
		goto at
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = is
	if is != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	oz = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[91])))
	if it == 0 {
		goto d5
	}
	iu = m.G1
	iv = it + -1
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[91]))) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(iu+961620+iv<<2)+uint32(_consts[92])))
	m.Env.X_Py_NewReference(m, iw)
	a = m.M
	cD = iw
	goto a6
d0:
	os = m.Env.PyObject_GetAttr(m, eo, h9)
	a = m.M
	aJ = os
	goto d1
d2:
	cA = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ib {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = ib + 1
d6:
	ic = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ic {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ic + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cA
	id = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < id {
		goto bH
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ie
	if ie != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bH:
	bK = cA
	eq = ep
	ig = 2
	ih = b
	goto d3
d5:
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[93])))
	ix = m.Env.X_PyObject_GC_New(m, oB)
	a = m.M
	if ix != 0 {
		cD = ix
		goto a6
	}
	es = 0
	iy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iy {
		bk = b
		bl = es
		goto k
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = iz
	if iz != 0 {
		bk = b
		bl = es
		goto k
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	bk = b
	bl = es
	goto k
cG:
	oL = m.G1
	oM = m.Env.Py_EnterRecursiveCall(m, oL+14034)
	a = m.M
	if oM != 0 {
		goto bI
	}
	iN = m.T0[iM].(func(*base.Module, int32, int32, int32) int32)(m, h, bb, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iN != 0 {
		aM = iN
		goto a2
	}
	oN = m.Env.PyErr_Occurred(m)
	a = m.M
	if oN != 0 {
		goto bI
	}
	oO = m.G1
	oP = m.G24
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	m.Env.PyErr_SetString(m, oQ, oO+53319)
	a = m.M
bI:
	aM = 0
	goto a2
cH:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = oT
	oU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = oU
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = p
	oV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = oW
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = iW
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = iW
	oX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = oX
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	ak = b
	goto e
cE:
	o2 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	ez = o2
	goto cF
cB:
	pa = m.G1
	pb = m.Env.Py_EnterRecursiveCall(m, pa+14034)
	a = m.M
	if pb != 0 {
		goto bJ
	}
	jr = m.T0[jq].(func(*base.Module, int32, int32, int32) int32)(m, y, jp, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jr != 0 {
		aN = jr
		goto aW
	}
	pc = m.Env.PyErr_Occurred(m)
	a = m.M
	if pc != 0 {
		goto bJ
	}
	pd = m.G1
	pe = m.G24
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	m.Env.PyErr_SetString(m, pf, pd+53319)
	a = m.M
bJ:
	aN = 0
	goto aW
cC:
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 0
	ph = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ph
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = F
	pi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = pj
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cN == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jz = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jz {
		goto au
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jA
	if jA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	ak = b
	goto e
cz:
	pm = m.G1
	pn = m.Env.Py_EnterRecursiveCall(m, pm+14034)
	a = m.M
	if pn != 0 {
		goto bK
	}
	jK = m.T0[jJ].(func(*base.Module, int32, int32, int32) int32)(m, bf, be, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jK != 0 {
		aO = jK
		goto aR
	}
	po = m.Env.PyErr_Occurred(m)
	a = m.M
	if po != 0 {
		goto bK
	}
	pp = m.G1
	pq = m.G24
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	m.Env.PyErr_SetString(m, pr, pp+53319)
	a = m.M
bK:
	aO = 0
	goto aR
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eD
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jS
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eF
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eE
	pt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = pt
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = jS
	pu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = pu
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	ak = b
	goto e
cx:
	pz = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	eG = pz
	goto cy
cu:
	pH = m.G1
	pI = m.Env.Py_EnterRecursiveCall(m, pH+14034)
	a = m.M
	if pI != 0 {
		goto bL
	}
	kt = m.T0[ks].(func(*base.Module, int32, int32, int32) int32)(m, aT, kr, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if kt != 0 {
		aA = kt
		goto aL
	}
	pJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if pJ != 0 {
		goto bL
	}
	pK = m.G1
	pL = m.G24
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	m.Env.PyErr_SetString(m, pM, pK+53319)
	a = m.M
bL:
	aA = 0
	goto aL
cv:
	*(*int64)(unsafe.Add(a, uint32(ad)+60)) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if cX == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	kA = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kA {
		goto av
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kB
	if kB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = 8
	ak = k
	goto e
cp:
	kF = m.Env.PyErr_Occurred(m)
	a = m.M
	if kF == 0 {
		goto bM
	}
	pQ = m.G20
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	pS = m.Env.PyErr_GivenExceptionMatches(m, kF, pR)
	a = m.M
	if pS != 0 {
		goto d8
	}
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = eN
	r = w
	s = B
	g = eN
	l = e
	t = eN
	u = 2625
	goto b
bM:
	c5 = Fn6258(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = c5
	if c5 != 0 {
		goto d9
	}
	fa = w
	fb = B
	fc = e
	fd = 2625
	goto z
d8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bM
d9:
	pT = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = pT
	b1 = c5
	goto aI
s:
	kQ = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[76])))
	eR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[77])))
	qc = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, qb, eR, qc)
	a = m.M
	if b2 == 0 {
		goto ea
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eS {
		b3 = b2
		c9 = eS
		goto bN
	}
	kR = eS + 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kR
	b3 = b2
	c9 = kR
bN:
	qh = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	if 1073741823 < c9 {
		goto bO
	}
	kT = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = kT
	if kT != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bO:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = kU
	da = *(*int32)(unsafe.Add(a, uint32(aU)+44))
	if qh != b3 {
		goto eb
	}
	qi = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[78])))
	qj = *(*int32)(unsafe.Add(a, uint32(da)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(qj)+72))
	if kW == 0 {
		goto ec
	}
	qk = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, da, kV)
	a = m.M
	ae = qk
ed:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ae
	if ae != 0 {
		goto ee
	}
	aC = w
	aZ = B
	aj = e
	a0 = 2630
	goto g
bP:
	kM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kM {
		goto bQ
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kN
	if kN != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	kO = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kO {
		goto s
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = kP
	if kP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	goto s
cq:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[84])))
	p9 = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	qa = m.Env.PyObject_SetItem(m, c7, p8, p9)
	a = m.M
	if 0 <= qa {
		goto s
	}
	r = w
	s = B
	g = eO
	l = e
	t = 0
	u = 2628
	goto b
cr:
	pY = m.Env.PyObject_GetAttr(m, c7, kH)
	a = m.M
	G = pY
	goto cs
ct:
	pZ = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[94])))
	p0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(p0)+64))
	if kK == 0 {
		goto ef
	}
	p1 = m.G1
	p2 = m.Env.Py_EnterRecursiveCall(m, p1+14034)
	a = m.M
	if p2 != 0 {
		goto aw
	}
	kL = 0
	eP = m.T0[kK].(func(*base.Module, int32, int32, int32) int32)(m, G, kJ, kL)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eP == kL {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = eP
	c8 = eP
	goto bP
ef:
	eQ = m.Env.PyObject_Call(m, G, kJ, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = eQ
	if eQ != 0 {
		c8 = eQ
		goto bP
	}
	cb = w
	cc = B
	cd = e
	ce = G
	cf = 2626
	goto w
aw:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	cb = w
	cc = B
	cd = e
	ce = G
	cf = 2626
	goto w
eg:
	p3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p3 != 0 {
		goto aw
	}
	p4 = m.G1
	p5 = m.G24
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	m.Env.PyErr_SetString(m, p6, p4+53319)
	a = m.M
	goto aw
ea:
	kS = m.Env.PyErr_Occurred(m)
	a = m.M
	if kS == 0 {
		goto bR
	}
	qd = m.G20
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = m.Env.PyErr_GivenExceptionMatches(m, kS, qe)
	a = m.M
	if qf != 0 {
		goto eh
	}
	aC = w
	aZ = B
	aj = e
	a0 = 2629
	goto g
bR:
	eT = Fn6258(m, eR)
	a = m.M
	if eT != 0 {
		goto ei
	}
	aC = w
	aZ = B
	aj = e
	a0 = 2629
	goto g
eh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bR
ei:
	qg = *(*int32)(unsafe.Add(a, uint32(eT)))
	b3 = eT
	c9 = qg
	goto bN
t:
	k7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < k8 {
		cg = w
		du = e
		goto p
	}
	qy = m.G5
	*(*int32)(unsafe.Add(a, uint32(qy))) = k8 + 1
	cg = w
	du = e
	goto p
eb:
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[81])))
	qw = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	qx = m.Env.PyObject_SetItem(m, da, qv, qw)
	a = m.M
	if 0 <= qx {
		goto t
	}
	r = w
	s = B
	g = 0
	l = e
	t = kU
	u = 2632
	goto b
ec:
	ql = m.Env.PyObject_GetAttr(m, da, kV)
	a = m.M
	ae = ql
	goto ed
ee:
	qm = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[95])))
	qn = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(qn)+64))
	if kY == 0 {
		goto ej
	}
	qo = m.G1
	qp = m.Env.Py_EnterRecursiveCall(m, qo+14034)
	a = m.M
	if qp != 0 {
		goto bS
	}
	kZ = m.T0[kY].(func(*base.Module, int32, int32, int32) int32)(m, ae, kX, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if kZ != 0 {
		db = kZ
		goto bT
	}
	qq = m.Env.PyErr_Occurred(m)
	a = m.M
	if qq != 0 {
		goto bS
	}
	qr = m.G1
	qs = m.G24
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	m.Env.PyErr_SetString(m, qt, qr+53319)
	a = m.M
bS:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = k0
	k2 = k0
ek:
	r = w
	s = B
	g = 0
	l = e
	t = k2
	u = 2630
	goto b
bT:
	k3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < k3 {
		goto bU
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = k4
	if k4 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bU:
	k5 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < k5 {
		goto t
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = k6
	if k6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	goto t
ej:
	k1 = 0
	eU = m.Env.PyObject_Call(m, ae, kX, k1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = eU
	if eU != 0 {
		db = eU
		goto bT
	}
	k2 = k1
	goto ek
ci:
	eX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < ll {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = ll + 1
el:
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if b5 != 0 {
		goto em
	}
	eY = 0
bV:
	bh = eY
	eZ = af
	bi = eX
	goto cj
em:
	lm = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < lm {
		eY = b5
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = lm + 1
	eY = b5
	goto bV
bW:
	lY = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	do = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = eZ
	if do == 0 {
		goto ax
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lZ {
		goto ax
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = l3
	if l3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ax:
	if bi == 0 {
		goto ay
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < l4 {
		goto ay
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = l5
	if l5 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ay:
	if bh == 0 {
		goto az
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < l6 {
		goto az
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = l7
	if l7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
az:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if dq == 0 {
		goto bX
	}
	rl = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	if rl == bj {
		goto bX
	}
	rm = m.Env.PyException_SetTraceback(m, dq, bj)
	a = m.M
bX:
	dr = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = dq
	if dr == 0 {
		goto aA
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < l8 {
		goto aA
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = l9
	if l9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aA:
	if dp == 0 {
		goto aB
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ma {
		goto aB
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = mb
	if mb != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
aB:
	if bj == 0 {
		goto aC
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mc {
		goto aC
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = md
	if md != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aC:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ca
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ca
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ca
	r = eV
	s = aB
	g = ca
	l = d
	t = ca
	u = 2610
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	ah = aX
	ai = aY
	goto f
ck:
	lq = m.Env.PyErr_Occurred(m)
	a = m.M
	if lq == 0 {
		goto bY
	}
	qD = m.G20
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = m.Env.PyErr_GivenExceptionMatches(m, lq, qE)
	a = m.M
	if qF != 0 {
		goto en
	}
	aW = d + 52
	aX = 0
	aY = 2625
	goto i
bY:
	df = Fn6258(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = df
	if df != 0 {
		goto eo
	}
	ah = 0
	ai = 2625
	goto f
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bY
eo:
	qG = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = qG
	b7 = df
	goto aF
bZ:
	rf = m.G1
	rg = m.G24
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	m.Env.PyErr_SetString(m, rh, rf+53319)
	a = m.M
	aW = lV
	aX = lW
	aY = lX
	goto i
u:
	lF = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[76])))
	e4 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[77])))
	qW = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, qV, e4, qW)
	a = m.M
	if b8 == 0 {
		goto ep
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e5 {
		b9 = b8
		dk = e5
		goto b0
	}
	lG = e5 + 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lG
	b9 = b8
	dk = lG
b0:
	q1 = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	if 1073741823 < dk {
		goto b1
	}
	lI = dk + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = lI
	if lI != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
b1:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = e6
	dl = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	if q1 != b9 {
		goto eq
	}
	q2 = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[78])))
	q3 = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(q3)+72))
	if lK == 0 {
		goto er
	}
	q4 = m.T0[lK].(func(*base.Module, int32, int32) int32)(m, dl, lJ)
	a = m.M
	ag = q4
es:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ag
	lL = 2630
	if ag == 0 {
		ah = e6
		ai = lL
		goto f
	}
	q6 = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[95])))
	q7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(q7)+64))
	if lN == 0 {
		goto et
	}
	q8 = m.G1
	q9 = m.Env.Py_EnterRecursiveCall(m, q8+14034)
	a = m.M
	if q9 == 0 {
		goto eu
	}
	aW = d + 52
	aX = 0
	aY = 2630
	goto i
ev:
	lD = d + 56
	lE = 2626
	qU = m.Env.PyErr_Occurred(m)
	a = m.M
	if qU != 0 {
		aW = lD
		aX = z
		aY = lE
		goto i
	}
	lV = lD
	lW = z
	lX = lE
	goto bZ
cl:
	qQ = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[84])))
	qS = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	qT = m.Env.PyObject_SetItem(m, dh, qR, qS)
	a = m.M
	if 0 <= qT {
		goto u
	}
	ah = 0
	ai = 2628
	goto f
cm:
	qL = m.Env.PyObject_GetAttr(m, dh, ls)
	a = m.M
	z = qL
	goto cn
co:
	qM = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[94])))
	qN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(qN)+64))
	if lw == 0 {
		goto ew
	}
	qO = m.G1
	qP = m.Env.Py_EnterRecursiveCall(m, qO+14034)
	a = m.M
	if qP == 0 {
		goto ex
	}
	aW = d + 56
	aX = z
	aY = 2626
	goto i
b2:
	lz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lz {
		goto b3
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lA
	if lA != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	lB = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lB {
		goto u
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lC
	if lC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	goto u
ew:
	ly = 0
	e3 = m.Env.PyObject_Call(m, z, lv, ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = e3
	if e3 == ly {
		ah = z
		ai = lu
		goto f
	}
	di = e3
	goto b2
ex:
	lx = 0
	e2 = m.T0[lw].(func(*base.Module, int32, int32, int32) int32)(m, z, lv, lx)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e2 == lx {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = e2
	di = e2
	goto b2
ep:
	lH = m.Env.PyErr_Occurred(m)
	a = m.M
	if lH == 0 {
		goto b4
	}
	qX = m.G20
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_GivenExceptionMatches(m, lH, qY)
	a = m.M
	if qZ != 0 {
		goto ey
	}
	aW = d + 56
	aX = 0
	aY = 2629
	goto i
b4:
	dj = Fn6258(m, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = dj
	if dj != 0 {
		goto ez
	}
	ah = 0
	ai = 2629
	goto f
ey:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b4
ez:
	q0 = *(*int32)(unsafe.Add(a, uint32(dj)))
	b9 = dj
	dk = q0
	goto b0
eq:
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[81])))
	rd = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	re = m.Env.PyObject_SetItem(m, dl, rc, rd)
	a = m.M
	if 0 <= re {
		goto bW
	}
	ah = e6
	ai = 2632
	goto f
er:
	q5 = m.Env.PyObject_GetAttr(m, dl, lJ)
	a = m.M
	ag = q5
	goto es
b5:
	lR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lR {
		goto b6
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lS
	if lS != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	lT = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < lT {
		goto b7
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = lU
	if lU != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	goto bW
et:
	e8 = 0
	e9 = m.Env.PyObject_Call(m, ag, lM, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e9
	if e9 == e8 {
		ah = e8
		ai = lL
		goto f
	}
	dm = e9
	goto b5
eu:
	e7 = 0
	lO = m.T0[lN].(func(*base.Module, int32, int32, int32) int32)(m, ag, lM, e7)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if lO != 0 {
		dm = lO
		goto b5
	}
	lP = d + 52
	lQ = 2630
	ra = m.Env.PyErr_Occurred(m)
	a = m.M
	if ra == 0 {
		lV = lP
		lW = e7
		lX = lQ
		goto bZ
	}
	aW = lP
	aX = e7
	aY = lQ
	goto i
}
func Fn9945(m *base.Module, l0 int32) int32 {
	a := m.M
	var kV, g, kW, bM, kX, kY, kZ, bN, bO, aE, aV, bP, bQ, bR, bS, bT int32
	var bU, aW, k0, k1, k2, k3, aX, aY, bV, k4, bW, aZ, k5, bX, k6, bY int32
	var bZ, b0, b1, b2, b3, b4, a0, o, ai, b5, b6, a1, k7, k8, T, aF int32
	var H, k9, la, b7, b8, lb, b9, ca, a2, aj, lc, ld, a3, aG, a4, a5 int32
	var aH, aI, a6, aJ, a7, a8, le, lf, cb, cc, aK, lg, aL, cd, ce, lh int32
	var cf, cg, li, aM, ch, lj, ci, lk, cj, ll, ck, cl, cm, a9, U, V int32
	var lm, ln, lo, cn, lp, co, lq, cp, lr, cq, ls, cr, lt, ba, bb, lu int32
	var lv, cs, ct, lw, cu, ak, cv, cw, cx, cy, lx, ly, cz, lz, lA, lB int32
	var lC, bc, lD, lE, lF, lG, bd, lH, lI, cA, lJ, lK, lL, lM, lN, lO int32
	var aN, lP, lQ, lR, lS, E, be, lT, lU, lV, bf, al, lW, cB, lX, lY int32
	var bg, lZ, l1, l2, bh, cC, am, l3, l4, aO, bi, l5, cD, cE, aP, bj int32
	var bk, bl, l6, l7, l8, l9, W, ma, mb, mc, cF, cG, cH, cI, cJ, cK int32
	var md, me, cL, X, bm, cM, mf, mg, mh, cN, cO, bn, mi, mj, mk, b int32
	var cP, an, ml, mm, mn, mo, F, mp, mq, bo, cQ, cR, mr, ms, mt, cS int32
	var cT, bp, bq, ao, mu, mv, mw, mx, Y, my, cU, mz, mA, I, cV, cW int32
	var mB, mC, mD, cX, mE, mF, cY, cZ, c0, c1, br, bs, ap, mG, mH, mI int32
	var mJ, Z, mK, c2, mL, mM, J, c3, c4, mN, mO, mP, c5, mQ, mR, c6 int32
	var c7, c8, c9, bt, bu, aq, mS, mT, mU, mV, aa, mW, da, mX, mY, K int32
	var db, dc, mZ, m0, m1, dd, m2, m3, de, df, dg, dh, bv, bw, ar, m4 int32
	var m5, m6, m7, ab, m8, di, m9, na, L, dj, dk, nb, nc, nd, dl, ne int32
	var nf, dm, dn, do, dp, bx, by, as, ng, nh, ni, nj, ac, nk, dq, nl int32
	var nm, N, dr, ds, nn, no, np, dt, nq, nr, du, dv, dw, dx, ns, nt int32
	var dy, dz, dA, nu, nv, dB, dC, nw, nx, dD, dE, dF, ny, nz, dG, dH int32
	var nA, nB, dI, dJ, dK, nC, nD, dL, dM, nE, nF, dN, dO, dP, nG, nH int32
	var dQ, dR, nI, nJ, dS, dT, dU, nK, nL, dV, dW, nM, nN, dX, dY, dZ int32
	var nO, nP, d0, d1, nQ, nR, d2, d3, d4, nS, nT, d5, d6, nU, nV, d7 int32
	var d8, d9, nW, nX, ea, eb, nY, nZ, ec, ed, ee, n0, n1, ef, eg, n2 int32
	var n3, eh, ei, ej, n4, n5, ek, el, n6, n7, em, en, eo, n8, n9, ep int32
	var eq, oa, ob, er, es, et, oc, od, eu, ev, oe, of, ew, ex, ey, og int32
	var oh, ez, eA, oi, oj, eB, eC, eD, ok, ol, eE, eF, om, on, eG, eH int32
	var eI, oo, op, eJ, eK, oq, or, eL, eM, eN, os, ot, eO, eP, ou, ov int32
	var eQ, eR, eS, ow, ox, eT, eU, oy, oz, eV, eW, eX, oA, oB, eY, eZ int32
	var oC, oD, e0, e1, e2, oE, oF, e3, e4, oG, oH, e5, e6, e7, oI, oJ int32
	var e8, e9, oK, oL, fa, fb, fc, oM, oN, fd, fe, oO, oP, ff, fg, fh int32
	var oQ, oR, fi, fj, oS, oT, fk, fl, fm, oU, oV, fn, fo, oW, oX, fp int32
	var fq, fr, oY, oZ, fs, ft, o0, o1, fu, fv, fw, o2, o3, fx, fy, o4 int32
	var o5, fz, fA, fB, o6, o7, fC, fD, o8, o9, fE, fF, fG, pa, pb, fH int32
	var fI, pc, pd, fJ, fK, fL, pe, pf, fM, fN, pg, ph, fO, fP, fQ, pi int32
	var pj, fR, fS, pk, pl, fT, fU, fV, pm, pn, fW, fX, po, pp, fY, fZ int32
	var f0, pq, pr, f1, f2, ps, pt, f3, f4, f5, pu, pv, f6, f7, pw, px int32
	var f8, f9, ga, py, pz, gb, gc, pA, pB, gd, ge, gf, pC, pD, gg, gh int32
	var pE, pF, gi, gj, gk, pG, pH, gl, gm, pI, pJ, gn, gp, gq, pK, pL int32
	var gr, bz, pM, pN, gs, pO, pP, gt, O, pQ, pR, pS, gu, pT, pU, gv int32
	var gw, gx, gy, pV, pW, gz, gA, gB, pX, pY, gC, bA, pZ, p0, gD, p1 int32
	var p2, gE, P, p3, p4, p5, gF, p6, p7, gG, gH, gI, gJ, p8, p9, gK int32
	var gL, gM, qa, qb, gN, gO, qc, qd, gP, gQ, gR, qe, qf, gS, bB, qg int32
	var qh, gT, qi, qj, gU, Q, qk, ql, qm, gV, qn, qo, gW, gX, gY, gZ int32
	var qp, qq, g0, g1, g2, qr, qs, g3, g4, qt, qu, g5, g6, g7, qv, qw int32
	var g8, g9, qx, qy, ha, hb, hc, qz, qA, hd, he, qB, qC, hf, hg, hh int32
	var qD, qE, hi, bC, qF, qG, hj, qH, qI, hk, R, qJ, qK, qL, hl, qM int32
	var qN, hm, hn, ho, hp, qO, qP, hq, hr, hs, qQ, qR, ht, hu, qS, qT int32
	var hv, hw, hx, qU, qV, hy, hz, qW, qX, hA, hB, hC, qY, qZ, hD, hE int32
	var q0, q1, hF, hG, hH, q2, q3, hI, hJ, q4, q5, hK, hL, hM, q6, q7 int32
	var hN, hO, q8, q9, hP, hQ, hR, ra, rb, hS, hT, rc, rd, hU, hV, hW int32
	var re, rf, hX, hY, rg, rh, hZ, h0, h1, ri, rj, h2, h3, rk, rl, h4 int32
	var h5, h6, rm, rn, h7, h8, ro, rp, h9, ia, ib, rq, rr, ic, id, rs int32
	var rt, ie, ig, ih, ru, rv, ii, ij, rw, rx, ik, il, im, ry, rz, in int32
	var io, rA, rB, ip, iq, ir, rC, rD, is, it, rE, rF, iu, iv, iw, rG int32
	var rH, ix, iy, rI, rJ, iz, iA, iB, rK, rL, iC, iD, rM, rN, iE, iF int32
	var iG, rO, rP, iH, iI, rQ, rR, iJ, iK, iL, rS, rT, iM, iN, rU, rV int32
	var iO, iP, iQ, rW, rX, iR, iS, rY, rZ, iT, iU, iV, r0, r1, iW, aQ int32
	var iX, r2, r3, y, r4, aR, r5, r6, ad, iY, r7, r8, at, au, iZ, i0 int32
	var i1, i2, i3, ae, i4, i5, i6, i7, r9, sa, sb, i8, i9, ja, jb, jc int32
	var jd, bD, sc, sd, se, f, je, av, sf, sg, sh, si, S, jf, sj, jg int32
	var sk, sl, sm, jh, ji, bE, jj, aw, sn, so, sp, sq, G, sr, ss, st int32
	var su, jk, sv, sw, jl, jm, jn, jo, sx, sy, jp, jq, jr, sz, sA, js int32
	var jt, sB, sC, ju, jv, jw, sD, sE, jx, jy, sF, sG, jz, jA, jB, sH int32
	var sI, jC, jD, sJ, sK, jE, jF, jG, sL, sM, jH, jI, sN, sO, jJ, jK int32
	var jL, sP, sQ, jM, jN, sR, sS, jO, jP, jQ, sT, sU, jR, jS, sV, sW int32
	var jT, jU, jV, sX, sY, jW, jX, sZ, s0, jY, jZ, j0, s1, s2, j1, j2 int32
	var s3, s4, j3, j4, j5, s5, s6, j6, ax, j7, s7, s8, z, s9, aS, ta int32
	var tb, af, tc, td, ay, az, j8, j9, ka, kb, kc, ag, kd, ke, kf, kg int32
	var te, tf, tg, kh, ki, kj, kk, kl, km, ah, kn, ko, th, ti, tj, kp int32
	var kq, kr, ks, kt, p, q, r, s, ku, kv, bF, A, B, C, c, d int32
	var e, j, k, l, n, kw, kx, aA, aB, aC, aD, ky, t, u, v, w int32
	var x, D, kz, kA, kB, kC, kD, kE, kF, kG, aT, kH, kI, kJ, bG, bH int32
	var kK, kL, tk, tl, tm, bI, bJ, kM, kN, kO, kP, h, i, tn, kQ, to int32
	var tp, bK, kR, aU, tq, kS, kT, tr, ts, tt, tu, tv, tw, kU, bL int32
	_, _, _, _, _, _, _, _, _, _, _, _ = k4, l9, mp, my, mK, mW, m8, nk, r4, sj, sr, s9
	kV = m.G0
	g = kV - 272
	m.G0 = g
	kW = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[96])))
	if bM == 0 {
		goto al
	}
	if bM != l0 {
		goto am
	}
	bL = 0
n:
	m.G0 = g + 272
	return bL
al:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bN + 1
an:
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[96]))) = l0
	aE = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[97]))) = aE
	aV = 0
	if aE != 0 {
		goto ao
	}
	h = aV
	i = 1
b:
	tn = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[96])))
	if kQ == 0 {
		goto ap
	}
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[97])))
	if h^1|base.B2i32(tp == 0) != 0 {
		aU = kQ
		goto aq
	}
	bK = m.G1
	Fn9959(m, bK+45384, i, bK+3230)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[96])))
	if kR == 0 {
		goto g
	}
	aU = kR
aq:
	tq = m.G1
	*(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[96]))) = 0
	kS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kS {
		goto g
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kT
	if kT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
g:
	tv = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[96])))
	if tw != 0 {
		goto ar
	}
	kU = -1
as:
	bL = kU
	goto n
am:
	kX = m.G1
	kY = m.G6
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	m.Env.PyErr_SetString(m, kZ, kX+104168)
	a = m.M
	bL = -1
	goto n
ao:
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bP + 1
at:
	bQ = m.G1
	bR = m.Env.PyImport_AddModuleRef(m, bQ+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[98]))) = bR
	if bR == 0 {
		h = aV
		i = 1
		goto b
	}
	bS = m.G1
	bT = m.Env.PyImport_AddModuleRef(m, bS+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[99]))) = bT
	if bT == 0 {
		h = aV
		i = 1
		goto b
	}
	bU = 0
	aW = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[96])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[98])))
	k2 = m.Env.PyObject_SetAttrString(m, k0, aW+88571, k1)
	a = m.M
	if !(bU <= k2) {
		h = bU
		i = 1
		goto b
	}
	k3 = m.G7
	aX = *(*int32)(unsafe.Add(a, uint32(k3)))
	if aX&-65536 == 51314688 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(g+48))) = int32(uint32(aX) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+52))) = int32(uint32(aX)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 64424509443
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aY + 45389
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aY + 58132
	bV = g + 64
	k4 = m.Env.PyOS_snprintf(m, bV, int32(200), aY+79590, g+32)
	a = m.M
	bW = 1
	aZ = 0
	k5 = m.Env.PyErr_WarnEx(m, aZ, bV, bW)
	a = m.M
	if k5 < aZ {
		h = aZ
		i = bW
		goto b
	}
au:
	bX = 0
	k6 = m.G1
	bY = m.Env.PyTuple_New(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[100]))) = bY
	if bY == 0 {
		h = bX
		i = 1
		goto b
	}
	bZ = 0
	b0 = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, b0+107423, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[101]))) = b1
	if b1 == 0 {
		h = bZ
		i = 1
		goto b
	}
	b2 = 0
	b3 = m.G1
	b4 = m.Env.PyUnicode_FromStringAndSize(m, b3+107423, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[102]))) = b4
	if b4 == 0 {
		h = b2
		i = 1
		goto b
	}
	a0 = 0
	o = m.Env.PyBytes_FromStringAndSize(m, a0, int32(6717))
	a = m.M
	if o == a0 {
		h = a0
		i = 1
		goto b
	}
	ai = o + 16
	b5 = 0
	b6 = b5
	a1 = b5
av:
	k7 = m.G1
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k7+558192+a1))))
	T = b6
	aF = k8 | 65280
	H = a1 + 1
aw:
	if aF&1 == 0 {
		goto ax
	}
	k9 = m.G1
	la = int32(*(*uint8)(unsafe.Add(a, uint32(k9+558192+H))))
	*(*uint8)(unsafe.Add(a, uint32(ai+T))) = uint8(la)
	b7 = 1
	aH = T + b7
	aI = H + b7
ay:
	if 6717 <= uint32(aH) {
		goto az
	}
	if aF&512 == 0 {
		b6 = aH
		a1 = aI
		goto av
	}
	T = aH
	aF = int32(uint32(aF) >> 1)
	H = aI
	goto aw
az:
	if aI != 4349 {
		goto aA
	}
	a6 = 0
	aJ = a6
	a7 = a6
	a8 = a6
aB:
	le = m.G1
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(le+557136+aJ))))
	cb = lf & 1023
	cc = 0
	aK = m.Env.PyUnicode_DecodeUTF8(m, ai+a8, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = aK
	if aK == cc {
		aL = aK
		goto o
	}
	if uint32(a7) < 128 {
		aL = aK
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, g+64)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(g)+64))
	aL = lg
o:
	if aL != 0 {
		goto aC
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	h = 0
	i = 1
	goto b
ax:
	b8 = H + 2
	lb = m.G1
	b9 = lb + 558192 + H
	ca = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	a2 = ca & 255
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b9+1))))
	if ca <= -1 {
		goto aD
	}
	a3 = b8
	aG = aj
	a4 = a2
q:
	a5 = aG + 3
	if a5 == 0 {
		goto aE
	}
	base.MemoryCopy(m, ai+T, ai+(T-(a4+aG))+-3, a5)
aE:
	aH = a5 + T
	aI = a3
	goto ay
aD:
	if !(base.I32_extend8_s(aj) < 0) {
		a3 = b8
		aG = aj & 31
		a4 = aj<<2&384 + a2
		goto q
	}
	lc = m.G1
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc+558192+H+2))))
	a3 = H + 3
	aG = ld
	a4 = aj<<7&16256 + a2
	goto q
r:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = kO
	i = kP
	goto b
aA:
	tk = m.G1
	tl = m.G6
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	m.Env.PyErr_SetString(m, tm, tk+78094)
	a = m.M
	bI = 1
	bJ = 0
	kM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kM {
		h = bJ
		i = bI
		goto b
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kN
	if kN != 0 {
		h = bJ
		i = bI
		goto b
	}
	kO = bJ
	kP = bI
	goto r
aF:
	li = m.G1
	aM = ai + cf
	ch = m.Env.PyBytes_FromStringAndSize(m, aM, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[103]))) = ch
	if ch == 0 {
		goto i
	}
	lj = m.G1
	ci = m.Env.PyBytes_FromStringAndSize(m, aM+34, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[104]))) = ci
	if ci == 0 {
		goto i
	}
	lk = m.G1
	cj = m.Env.PyBytes_FromStringAndSize(m, aM+51, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[105]))) = cj
	if cj == 0 {
		goto i
	}
	ll = m.G1
	ck = m.Env.PyBytes_FromStringAndSize(m, aM+64, int32(44))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[106]))) = ck
	if ck == 0 {
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	a9 = 404
aG:
	U = 1
	V = 0
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm+1011348+a9)))
	lo = m.Env.PyObject_Hash(m, ln)
	a = m.M
	if lo == -1 {
		h = V
		i = U
		goto b
	}
	cn = a9 + 4
	if cn != 1476 {
		a9 = cn
		goto aG
	}
	lp = m.G1
	co = m.Env.PyLong_FromLong(m, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[107]))) = co
	if co == 0 {
		h = V
		i = U
		goto b
	}
	lq = m.G1
	cp = m.Env.PyLong_FromLong(m, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[108]))) = cp
	if cp == 0 {
		h = V
		i = U
		goto b
	}
	lr = m.G1
	cq = m.Env.PyLong_FromLong(m, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[109]))) = cq
	if cq == 0 {
		h = V
		i = U
		goto b
	}
	ls = m.G1
	cr = m.Env.PyLong_FromLong(m, int32(103))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[110]))) = cr
	if cr == 0 {
		h = V
		i = U
		goto b
	}
	lt = m.G1
	ba = lt + 1012840
	bb = -126
aH:
	lu = m.G1
	lv = int32(*(*int16)(unsafe.Add(a, uint32(lu+562544+bb+126))))
	cs = m.Env.PyLong_FromLong(m, lv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba))) = cs
	if cs == 0 {
		h = V
		i = U
		goto b
	}
	ct = bb + 2
	if ct != 0 {
		ba = ba + 4
		bb = ct
		goto aH
	}
	lw = m.G8
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = lw
	cu = 1
	ak = m.Env.PyTuple_Pack(m, cu, g+16)
	a = m.M
	if ak == 0 {
		goto aI
	}
	cv = m.G1
	cw = Fn9946(m, 0, cv+867824, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[111]))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cx {
		cz = cw
		goto aJ
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cy
	if cy != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aK:
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[111])))
	cz = ly
aJ:
	if cz != 0 {
		goto t
	}
aI:
	lz = m.Env.PyErr_Occurred(m)
	a = m.M
	if lz == 0 {
		goto t
	}
	h = cu
	i = 1
	goto b
aC:
	lh = m.G1
	*(*int32)(unsafe.Add(a, uint32(lh+1011348+aJ+404))) = aL
	cf = a8 + cb
	cg = a7 + 1
	if cg != 264 {
		aJ = aJ + 4
		a7 = cg
		a8 = cf
		goto aB
	}
	goto aF
i:
	bG = 1
	bH = 0
	kK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kK {
		h = bH
		i = bG
		goto b
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kL
	if kL == 0 {
		kO = bH
		kP = bG
		goto r
	}
	h = bH
	i = bG
	goto b
t:
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA != 0 {
		goto f
	}
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[112])))
	if lC == 0 {
		goto aL
	}
	bc = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[96])))
	lE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[113])))
	lF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[114])))
	lG = m.Env.PyObject_SetAttr(m, lD, lE, lF)
	a = m.M
	if lG < 0 {
		goto f
	}
aL:
	bd = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bd == 0 {
		goto f
	}
	lH = m.G1
	lI = m.Env.PyDict_GetItemString(m, bd, lH+45389)
	a = m.M
	if lI != 0 {
		goto aM
	}
	cA = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[96])))
	lK = m.Env.PyDict_SetItemString(m, bd, cA+45389, lJ)
	a = m.M
	if lK < 0 {
		goto f
	}
aM:
	lL = Fn9947(m)
	a = m.M
	if lL < 0 {
		goto f
	}
	lM = Fn9948(m)
	a = m.M
	if lM < 0 {
		goto f
	}
	lN = Fn9949(m)
	a = m.M
	if lN < 0 {
		goto f
	}
	lO = Fn9950(m)
	a = m.M
	if lO < 0 {
		goto f
	}
	aN = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = lR
	lS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[118])))
	E = Fn9951(m, lS, g+64)
	a = m.M
	if E == 0 {
		goto f
	}
	be = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = lV
	bf = 0
aN:
	al = *(*int32)(unsafe.Add(a, uint32(g+64+bf)))
	lW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if cB == 0 {
		goto aO
	}
	lX = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, E, al)
	a = m.M
	bg = lX
aP:
	if bg != 0 {
		W = bg
		goto u
	}
	lZ = m.G4
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l2 = m.Env.PyErr_ExceptionMatches(m, l1)
	a = m.M
	if l2 == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	bh = 0
	cC = m.Env.PyModule_GetName(m, E)
	a = m.M
	if cC == bh {
		goto v
	}
	am = m.Env.PyUnicode_FromString(m, cC)
	a = m.M
	if am == 0 {
		goto v
	}
	l3 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[119])))
	aO = m.Env.PyUnicode_Concat(m, am, l4)
	a = m.M
	if aO == 0 {
		cD = am
		goto w
	}
	bi = m.Env.PyUnicode_Concat(m, aO, al)
	a = m.M
	if bi != 0 {
		goto aR
	}
	aP = bh
	bj = am
	bk = aO
	bl = 0
x:
	Fn9944(m, bl)
	a = m.M
	Fn9944(m, bk)
	a = m.M
	Fn9944(m, bj)
	a = m.M
	if aP != 0 {
		W = aP
		goto u
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	l6 = m.G1
	l7 = m.G3
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = m.Env.PyErr_Format(m, l8, l6+96951, g)
	a = m.M
	kx = 0
aS:
	aA = kx
	aB = 1
	aC = 0
	aD = E
j:
	ky = 0
	t = aA
	u = ky
	v = ky
	w = aB
	x = aC
	D = aD
h:
	kz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kz {
		goto y
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kA
	if kA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if t == 0 {
		goto k
	}
	kB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kB {
		goto k
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kC
	if kC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if v == 0 {
		goto l
	}
	kD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kD {
		goto l
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kE
	if kE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if u == 0 {
		goto m
	}
	kF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kF {
		goto m
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kG
	if kG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	aT = 1
	if x == 0 {
		h = aT
		i = w
		goto b
	}
	kH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kH {
		h = aT
		i = w
		goto b
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kI
	if kI != 0 {
		h = aT
		i = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = aT
	i = w
	goto b
f:
	kJ = 1
	h = kJ
	i = kJ
	goto b
aT:
	cI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cI {
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cJ
	if cJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	cK = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = md
	me = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = me
	cL = 1
	X = Fn9952(m, g+64, 2)
	a = m.M
	if X != 0 {
		goto aU
	}
	h = cL
	i = 3
	goto b
aO:
	lY = m.Env.PyObject_GetAttr(m, E, al)
	a = m.M
	bg = lY
	goto aP
u:
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[97])))
	mc = m.Env.PyDict_SetItem(m, mb, al, W)
	a = m.M
	if mc < 0 {
		kx = W
		goto aS
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto A
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	cH = bf + 4
	if cH != 12 {
		bf = cH
		goto aN
	}
	goto aT
w:
	cE = 0
	aP = bh
	bj = cD
	bk = cE
	bl = cE
	goto x
v:
	cD = 0
	goto w
aR:
	l5 = m.Env.PyImport_GetModule(m, bi)
	a = m.M
	aP = l5
	bj = am
	bk = aO
	bl = bi
	goto x
aU:
	bm = 0
	cM = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[97])))
	mg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[122])))
	mh = m.Env.PyDict_SetItem(m, mf, mg, X)
	a = m.M
	if bm <= mh {
		goto aV
	}
	c = 3
	d = bm
	e = X
a:
	j = 0
	k = c
	l = d
	n = e
c:
	kw = 0
	t = kw
	u = j
	v = kw
	w = k
	x = l
	D = n
	goto h
aV:
	cN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cN {
		goto B
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cO
	if cO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	bn = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[120])))
	mj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[123])))
	mk = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[124])))
	b = Fn9953(m, mi, mj, mk)
	a = m.M
	if b == 0 {
		h = cL
		i = 7
		goto b
	}
	cP = 26
	an = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[125])))
	mm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[123])))
	mn = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[97])))
	mo = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[126])))
	F = Fn9954(m, an+867696, 1, ml, mm, mn, mo)
	a = m.M
	if F == 0 {
		c = cP
		d = bm
		e = b
		goto a
	}
	mp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	mq = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = bo
	cQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cQ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cQ + 1
aW:
	cR = 0
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[128])))
	mt = Fn9955(m, b, ms, F)
	a = m.M
	if mt < cR {
		p = F
		q = cR
		r = cP
		s = b
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cS {
		goto C
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cT
	if cT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	bp = 0
	bq = 33
	ao = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[129])))
	mv = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[123])))
	mw = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[97])))
	mx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[130])))
	Y = Fn9954(m, ao+867712, bp, mu, mv, mw, mx)
	a = m.M
	if Y == bp {
		A = bp
		B = bq
		C = b
		goto e
	}
	my = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = Y
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = cU
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[131])))
	I = Fn9956(m, mA, g+68, -2147483647)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cV {
		goto D
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cW
	if cW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if I == 0 {
		A = cU
		B = bq
		C = b
		goto e
	}
	mB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mC = m.G9
	mD = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[132])))
	if mB != mC {
		goto aX
	}
	mE = m.Env.PyDict_SetItem(m, b, cX, I)
	a = m.M
	cY = mE
aY:
	cZ = 0
	if cY < cZ {
		p = I
		q = cZ
		r = bq
		s = b
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c0 {
		goto E
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c1
	if c1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	br = 0
	bs = 37
	ap = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[133])))
	mH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[123])))
	mI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[97])))
	mJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[134])))
	Z = Fn9954(m, ap+867728, br, mG, mH, mI, mJ)
	a = m.M
	if Z == br {
		A = br
		B = bs
		C = b
		goto e
	}
	mK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = Z
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = c2
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[131])))
	J = Fn9956(m, mM, g+68, -2147483647)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c3 {
		goto F
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c4
	if c4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	if J == 0 {
		A = c2
		B = bs
		C = b
		goto e
	}
	mN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mO = m.G9
	mP = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[135])))
	if mN != mO {
		goto aZ
	}
	mQ = m.Env.PyDict_SetItem(m, b, c5, J)
	a = m.M
	c6 = mQ
a0:
	c7 = 0
	if c6 < c7 {
		p = J
		q = c7
		r = bs
		s = b
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c8 {
		goto G
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c9
	if c9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	bt = 0
	bu = 41
	aq = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[136])))
	mT = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[123])))
	mU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[97])))
	mV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[137])))
	aa = Fn9954(m, aq+867744, bt, mS, mT, mU, mV)
	a = m.M
	if aa == bt {
		A = bt
		B = bu
		C = b
		goto e
	}
	mW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = aa
	da = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = da
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[131])))
	K = Fn9956(m, mY, g+68, -2147483647)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	if K == 0 {
		A = da
		B = bu
		C = b
		goto e
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m0 = m.G9
	m1 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[138])))
	if mZ != m0 {
		goto a1
	}
	m2 = m.Env.PyDict_SetItem(m, b, dd, K)
	a = m.M
	de = m2
a2:
	df = 0
	if de < df {
		p = K
		q = df
		r = bu
		s = b
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dg {
		goto I
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dh
	if dh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	bv = 0
	bw = 45
	ar = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[139])))
	m5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[123])))
	m6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[97])))
	m7 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[140])))
	ab = Fn9954(m, ar+867760, bv, m4, m5, m6, m7)
	a = m.M
	if ab == bv {
		A = bv
		B = bw
		C = b
		goto e
	}
	m8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = ab
	di = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = di
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[131])))
	L = Fn9956(m, na, g+68, -2147483647)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dj {
		goto J
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dk
	if dk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
J:
	if L == 0 {
		A = di
		B = bw
		C = b
		goto e
	}
	nb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nc = m.G9
	nd = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[141])))
	if nb != nc {
		goto a3
	}
	ne = m.Env.PyDict_SetItem(m, b, dl, L)
	a = m.M
	dm = ne
a4:
	dn = 0
	if dm < dn {
		p = L
		q = dn
		r = bw
		s = b
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < do {
		goto K
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dp
	if dp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	bx = 0
	by = 49
	as = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[142])))
	nh = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[123])))
	ni = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[97])))
	nj = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[143])))
	ac = Fn9954(m, as+867776, bx, ng, nh, ni, nj)
	a = m.M
	if ac == bx {
		A = bx
		B = by
		C = b
		goto e
	}
	nk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = ac
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = dq
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[131])))
	N = Fn9956(m, nm, g+68, -2147483647)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dr {
		goto L
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ds
	if ds != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
L:
	if N == 0 {
		A = dq
		B = by
		C = b
		goto e
	}
	nn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	no = m.G9
	np = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[144])))
	if nn != no {
		goto a5
	}
	nq = m.Env.PyDict_SetItem(m, b, dt, N)
	a = m.M
	du = nq
a6:
	dv = 0
	if du < dv {
		p = N
		q = dv
		r = by
		s = b
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dw {
		goto M
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dx
	if dx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	ns = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nt = m.G9
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[145])))
	dA = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[146])))
	if ns != nt {
		goto a7
	}
	nu = m.Env.PyDict_SetItem(m, b, dA, dz)
	a = m.M
	dB = nu
a8:
	dC = 0
	if dC <= dB {
		goto a9
	}
	c = 54
	d = dC
	e = b
	goto a
e:
	j = A
	k = B
	l = 0
	n = C
	goto c
N:
	bF = 0
	t = bF
	u = bF
	v = aQ
	w = kv
	x = bF
	D = b
	goto h
d:
	ku = 0
	t = p
	u = q
	v = ku
	w = r
	x = ku
	D = s
	goto h
aX:
	mF = m.Env.PyObject_SetItem(m, b, cX, I)
	a = m.M
	cY = mF
	goto aY
aZ:
	mR = m.Env.PyObject_SetItem(m, b, c5, J)
	a = m.M
	c6 = mR
	goto a0
a1:
	m3 = m.Env.PyObject_SetItem(m, b, dd, K)
	a = m.M
	de = m3
	goto a2
a3:
	nf = m.Env.PyObject_SetItem(m, b, dl, L)
	a = m.M
	dm = nf
	goto a4
a5:
	nr = m.Env.PyObject_SetItem(m, b, dt, N)
	a = m.M
	du = nr
	goto a6
a7:
	nv = m.Env.PyObject_SetItem(m, b, dA, dz)
	a = m.M
	dB = nv
	goto a8
a9:
	nw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nx = m.G9
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[147])))
	dF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[148])))
	if nw != nx {
		goto ba
	}
	ny = m.Env.PyDict_SetItem(m, b, dF, dE)
	a = m.M
	dG = ny
bb:
	dH = 0
	if dH <= dG {
		goto bc
	}
	c = 55
	d = dH
	e = b
	goto a
ba:
	nz = m.Env.PyObject_SetItem(m, b, dF, dE)
	a = m.M
	dG = nz
	goto bb
bc:
	nA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nB = m.G9
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[149])))
	dK = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[150])))
	if nA != nB {
		goto bd
	}
	nC = m.Env.PyDict_SetItem(m, b, dK, dJ)
	a = m.M
	dL = nC
be:
	dM = 0
	if dM <= dL {
		goto bf
	}
	c = 57
	d = dM
	e = b
	goto a
bd:
	nD = m.Env.PyObject_SetItem(m, b, dK, dJ)
	a = m.M
	dL = nD
	goto be
bf:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nF = m.G9
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[151])))
	dP = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[152])))
	if nE != nF {
		goto bg
	}
	nG = m.Env.PyDict_SetItem(m, b, dP, dO)
	a = m.M
	dQ = nG
bh:
	dR = 0
	if dR <= dQ {
		goto bi
	}
	c = 58
	d = dR
	e = b
	goto a
bg:
	nH = m.Env.PyObject_SetItem(m, b, dP, dO)
	a = m.M
	dQ = nH
	goto bh
bi:
	nI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nJ = m.G9
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[153])))
	dU = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[154])))
	if nI != nJ {
		goto bj
	}
	nK = m.Env.PyDict_SetItem(m, b, dU, dT)
	a = m.M
	dV = nK
bk:
	dW = 0
	if dW <= dV {
		goto bl
	}
	c = 62
	d = dW
	e = b
	goto a
bj:
	nL = m.Env.PyObject_SetItem(m, b, dU, dT)
	a = m.M
	dV = nL
	goto bk
bl:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nN = m.G9
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[155])))
	dZ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[156])))
	if nM != nN {
		goto bm
	}
	nO = m.Env.PyDict_SetItem(m, b, dZ, dY)
	a = m.M
	d0 = nO
bn:
	d1 = 0
	if d1 <= d0 {
		goto bo
	}
	c = 63
	d = d1
	e = b
	goto a
bm:
	nP = m.Env.PyObject_SetItem(m, b, dZ, dY)
	a = m.M
	d0 = nP
	goto bn
bo:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nR = m.G9
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[157])))
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[158])))
	if nQ != nR {
		goto bp
	}
	nS = m.Env.PyDict_SetItem(m, b, d4, d3)
	a = m.M
	d5 = nS
bq:
	d6 = 0
	if d6 <= d5 {
		goto br
	}
	c = 64
	d = d6
	e = b
	goto a
bp:
	nT = m.Env.PyObject_SetItem(m, b, d4, d3)
	a = m.M
	d5 = nT
	goto bq
br:
	nU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nV = m.G9
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[159])))
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[160])))
	if nU != nV {
		goto bs
	}
	nW = m.Env.PyDict_SetItem(m, b, d9, d8)
	a = m.M
	ea = nW
bt:
	eb = 0
	if eb <= ea {
		goto bu
	}
	c = 66
	d = eb
	e = b
	goto a
bs:
	nX = m.Env.PyObject_SetItem(m, b, d9, d8)
	a = m.M
	ea = nX
	goto bt
bu:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nZ = m.G9
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[161])))
	ee = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[162])))
	if nY != nZ {
		goto bv
	}
	n0 = m.Env.PyDict_SetItem(m, b, ee, ed)
	a = m.M
	ef = n0
bw:
	eg = 0
	if eg <= ef {
		goto bx
	}
	c = 68
	d = eg
	e = b
	goto a
bv:
	n1 = m.Env.PyObject_SetItem(m, b, ee, ed)
	a = m.M
	ef = n1
	goto bw
bx:
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n3 = m.G9
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[163])))
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[164])))
	if n2 != n3 {
		goto by
	}
	n4 = m.Env.PyDict_SetItem(m, b, ej, ei)
	a = m.M
	ek = n4
bz:
	el = 0
	if el <= ek {
		goto bA
	}
	c = 69
	d = el
	e = b
	goto a
by:
	n5 = m.Env.PyObject_SetItem(m, b, ej, ei)
	a = m.M
	ek = n5
	goto bz
bA:
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n7 = m.G9
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[165])))
	eo = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[166])))
	if n6 != n7 {
		goto bB
	}
	n8 = m.Env.PyDict_SetItem(m, b, eo, en)
	a = m.M
	ep = n8
bC:
	eq = 0
	if eq <= ep {
		goto bD
	}
	c = 70
	d = eq
	e = b
	goto a
bB:
	n9 = m.Env.PyObject_SetItem(m, b, eo, en)
	a = m.M
	ep = n9
	goto bC
bD:
	oa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ob = m.G9
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[167])))
	et = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[168])))
	if oa != ob {
		goto bE
	}
	oc = m.Env.PyDict_SetItem(m, b, et, es)
	a = m.M
	eu = oc
bF:
	ev = 0
	if ev <= eu {
		goto bG
	}
	c = 71
	d = ev
	e = b
	goto a
bE:
	od = m.Env.PyObject_SetItem(m, b, et, es)
	a = m.M
	eu = od
	goto bF
bG:
	oe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	of = m.G9
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[169])))
	ey = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[170])))
	if oe != of {
		goto bH
	}
	og = m.Env.PyDict_SetItem(m, b, ey, ex)
	a = m.M
	ez = og
bI:
	eA = 0
	if eA <= ez {
		goto bJ
	}
	c = 73
	d = eA
	e = b
	goto a
bH:
	oh = m.Env.PyObject_SetItem(m, b, ey, ex)
	a = m.M
	ez = oh
	goto bI
bJ:
	oi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oj = m.G9
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[171])))
	eD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[172])))
	if oi != oj {
		goto bK
	}
	ok = m.Env.PyDict_SetItem(m, b, eD, eC)
	a = m.M
	eE = ok
bL:
	eF = 0
	if eF <= eE {
		goto bM
	}
	c = 75
	d = eF
	e = b
	goto a
bK:
	ol = m.Env.PyObject_SetItem(m, b, eD, eC)
	a = m.M
	eE = ol
	goto bL
bM:
	om = *(*int32)(unsafe.Add(a, uint32(b)+4))
	on = m.G9
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[173])))
	eI = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[174])))
	if om != on {
		goto bN
	}
	oo = m.Env.PyDict_SetItem(m, b, eI, eH)
	a = m.M
	eJ = oo
bO:
	eK = 0
	if eK <= eJ {
		goto bP
	}
	c = 78
	d = eK
	e = b
	goto a
bN:
	op = m.Env.PyObject_SetItem(m, b, eI, eH)
	a = m.M
	eJ = op
	goto bO
bP:
	oq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	or = m.G9
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[175])))
	eN = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[176])))
	if oq != or {
		goto bQ
	}
	os = m.Env.PyDict_SetItem(m, b, eN, eM)
	a = m.M
	eO = os
bR:
	eP = 0
	if eP <= eO {
		goto bS
	}
	c = 80
	d = eP
	e = b
	goto a
bQ:
	ot = m.Env.PyObject_SetItem(m, b, eN, eM)
	a = m.M
	eO = ot
	goto bR
bS:
	ou = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ov = m.G9
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[177])))
	eS = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[178])))
	if ou != ov {
		goto bT
	}
	ow = m.Env.PyDict_SetItem(m, b, eS, eR)
	a = m.M
	eT = ow
bU:
	eU = 0
	if eU <= eT {
		goto bV
	}
	c = 82
	d = eU
	e = b
	goto a
bT:
	ox = m.Env.PyObject_SetItem(m, b, eS, eR)
	a = m.M
	eT = ox
	goto bU
bV:
	oy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oz = m.G9
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[179])))
	eX = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[180])))
	if oy != oz {
		goto bW
	}
	oA = m.Env.PyDict_SetItem(m, b, eX, eW)
	a = m.M
	eY = oA
bX:
	eZ = 0
	if eZ <= eY {
		goto bY
	}
	c = 83
	d = eZ
	e = b
	goto a
bW:
	oB = m.Env.PyObject_SetItem(m, b, eX, eW)
	a = m.M
	eY = oB
	goto bX
bY:
	oC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oD = m.G9
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[181])))
	e2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[182])))
	if oC != oD {
		goto bZ
	}
	oE = m.Env.PyDict_SetItem(m, b, e2, e1)
	a = m.M
	e3 = oE
b0:
	e4 = 0
	if e4 <= e3 {
		goto b1
	}
	c = 84
	d = e4
	e = b
	goto a
bZ:
	oF = m.Env.PyObject_SetItem(m, b, e2, e1)
	a = m.M
	e3 = oF
	goto b0
b1:
	oG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oH = m.G9
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[183])))
	e7 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[184])))
	if oG != oH {
		goto b2
	}
	oI = m.Env.PyDict_SetItem(m, b, e7, e6)
	a = m.M
	e8 = oI
b3:
	e9 = 0
	if e9 <= e8 {
		goto b4
	}
	c = 86
	d = e9
	e = b
	goto a
b2:
	oJ = m.Env.PyObject_SetItem(m, b, e7, e6)
	a = m.M
	e8 = oJ
	goto b3
b4:
	oK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oL = m.G9
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[185])))
	fc = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[186])))
	if oK != oL {
		goto b5
	}
	oM = m.Env.PyDict_SetItem(m, b, fc, fb)
	a = m.M
	fd = oM
b6:
	fe = 0
	if fe <= fd {
		goto b7
	}
	c = 88
	d = fe
	e = b
	goto a
b5:
	oN = m.Env.PyObject_SetItem(m, b, fc, fb)
	a = m.M
	fd = oN
	goto b6
b7:
	oO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oP = m.G9
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[187])))
	fh = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[188])))
	if oO != oP {
		goto b8
	}
	oQ = m.Env.PyDict_SetItem(m, b, fh, fg)
	a = m.M
	fi = oQ
b9:
	fj = 0
	if fj <= fi {
		goto ca
	}
	c = 90
	d = fj
	e = b
	goto a
b8:
	oR = m.Env.PyObject_SetItem(m, b, fh, fg)
	a = m.M
	fi = oR
	goto b9
ca:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oT = m.G9
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[189])))
	fm = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[190])))
	if oS != oT {
		goto cb
	}
	oU = m.Env.PyDict_SetItem(m, b, fm, fl)
	a = m.M
	fn = oU
cc:
	fo = 0
	if fo <= fn {
		goto cd
	}
	c = 94
	d = fo
	e = b
	goto a
cb:
	oV = m.Env.PyObject_SetItem(m, b, fm, fl)
	a = m.M
	fn = oV
	goto cc
cd:
	oW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oX = m.G9
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[191])))
	fr = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[192])))
	if oW != oX {
		goto ce
	}
	oY = m.Env.PyDict_SetItem(m, b, fr, fq)
	a = m.M
	fs = oY
cf:
	ft = 0
	if ft <= fs {
		goto cg
	}
	c = 96
	d = ft
	e = b
	goto a
ce:
	oZ = m.Env.PyObject_SetItem(m, b, fr, fq)
	a = m.M
	fs = oZ
	goto cf
cg:
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o1 = m.G9
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[193])))
	fw = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[194])))
	if o0 != o1 {
		goto ch
	}
	o2 = m.Env.PyDict_SetItem(m, b, fw, fv)
	a = m.M
	fx = o2
ci:
	fy = 0
	if fy <= fx {
		goto cj
	}
	c = 98
	d = fy
	e = b
	goto a
ch:
	o3 = m.Env.PyObject_SetItem(m, b, fw, fv)
	a = m.M
	fx = o3
	goto ci
cj:
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o5 = m.G9
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[195])))
	fB = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[196])))
	if o4 != o5 {
		goto ck
	}
	o6 = m.Env.PyDict_SetItem(m, b, fB, fA)
	a = m.M
	fC = o6
cl:
	fD = 0
	if fD <= fC {
		goto cm
	}
	c = 100
	d = fD
	e = b
	goto a
ck:
	o7 = m.Env.PyObject_SetItem(m, b, fB, fA)
	a = m.M
	fC = o7
	goto cl
cm:
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o9 = m.G9
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[197])))
	fG = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[198])))
	if o8 != o9 {
		goto cn
	}
	pa = m.Env.PyDict_SetItem(m, b, fG, fF)
	a = m.M
	fH = pa
co:
	fI = 0
	if fI <= fH {
		goto cp
	}
	c = 102
	d = fI
	e = b
	goto a
cn:
	pb = m.Env.PyObject_SetItem(m, b, fG, fF)
	a = m.M
	fH = pb
	goto co
cp:
	pc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pd = m.G9
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[199])))
	fL = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[200])))
	if pc != pd {
		goto cq
	}
	pe = m.Env.PyDict_SetItem(m, b, fL, fK)
	a = m.M
	fM = pe
cr:
	fN = 0
	if fN <= fM {
		goto cs
	}
	c = 104
	d = fN
	e = b
	goto a
cq:
	pf = m.Env.PyObject_SetItem(m, b, fL, fK)
	a = m.M
	fM = pf
	goto cr
cs:
	pg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ph = m.G9
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[201])))
	fQ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[202])))
	if pg != ph {
		goto ct
	}
	pi = m.Env.PyDict_SetItem(m, b, fQ, fP)
	a = m.M
	fR = pi
cu:
	fS = 0
	if fS <= fR {
		goto cv
	}
	c = 106
	d = fS
	e = b
	goto a
ct:
	pj = m.Env.PyObject_SetItem(m, b, fQ, fP)
	a = m.M
	fR = pj
	goto cu
cv:
	pk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pl = m.G9
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[203])))
	fV = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[204])))
	if pk != pl {
		goto cw
	}
	pm = m.Env.PyDict_SetItem(m, b, fV, fU)
	a = m.M
	fW = pm
cx:
	fX = 0
	if fX <= fW {
		goto cy
	}
	c = 108
	d = fX
	e = b
	goto a
cw:
	pn = m.Env.PyObject_SetItem(m, b, fV, fU)
	a = m.M
	fW = pn
	goto cx
cy:
	po = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pp = m.G9
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[205])))
	f0 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[206])))
	if po != pp {
		goto cz
	}
	pq = m.Env.PyDict_SetItem(m, b, f0, fZ)
	a = m.M
	f1 = pq
cA:
	f2 = 0
	if f2 <= f1 {
		goto cB
	}
	c = 111
	d = f2
	e = b
	goto a
cz:
	pr = m.Env.PyObject_SetItem(m, b, f0, fZ)
	a = m.M
	f1 = pr
	goto cA
cB:
	ps = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pt = m.G9
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[207])))
	f5 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[208])))
	if ps != pt {
		goto cC
	}
	pu = m.Env.PyDict_SetItem(m, b, f5, f4)
	a = m.M
	f6 = pu
cD:
	f7 = 0
	if f7 <= f6 {
		goto cE
	}
	c = 113
	d = f7
	e = b
	goto a
cC:
	pv = m.Env.PyObject_SetItem(m, b, f5, f4)
	a = m.M
	f6 = pv
	goto cD
cE:
	pw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	px = m.G9
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[209])))
	ga = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[210])))
	if pw != px {
		goto cF
	}
	py = m.Env.PyDict_SetItem(m, b, ga, f9)
	a = m.M
	gb = py
cG:
	gc = 0
	if gc <= gb {
		goto cH
	}
	c = 114
	d = gc
	e = b
	goto a
cF:
	pz = m.Env.PyObject_SetItem(m, b, ga, f9)
	a = m.M
	gb = pz
	goto cG
cH:
	pA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pB = m.G9
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[211])))
	gf = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[212])))
	if pA != pB {
		goto cI
	}
	pC = m.Env.PyDict_SetItem(m, b, gf, ge)
	a = m.M
	gg = pC
cJ:
	gh = 0
	if gh <= gg {
		goto cK
	}
	c = 116
	d = gh
	e = b
	goto a
cI:
	pD = m.Env.PyObject_SetItem(m, b, gf, ge)
	a = m.M
	gg = pD
	goto cJ
cK:
	pE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pF = m.G9
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[213])))
	gk = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[214])))
	if pE != pF {
		goto cL
	}
	pG = m.Env.PyDict_SetItem(m, b, gk, gj)
	a = m.M
	gl = pG
cM:
	gm = 0
	if gm <= gl {
		goto cN
	}
	c = 118
	d = gm
	e = b
	goto a
cL:
	pH = m.Env.PyObject_SetItem(m, b, gk, gj)
	a = m.M
	gl = pH
	goto cM
cN:
	pI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pJ = m.G9
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[215])))
	gq = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[216])))
	if pI != pJ {
		goto cO
	}
	pK = m.Env.PyDict_SetItem(m, b, gq, gp)
	a = m.M
	gr = pK
cP:
	bz = 0
	if bz <= gr {
		goto cQ
	}
	c = 120
	d = bz
	e = b
	goto a
cO:
	pL = m.Env.PyObject_SetItem(m, b, gq, gp)
	a = m.M
	gr = pL
	goto cP
cQ:
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[216])))
	gs = m.Env.PyObject_GetItem(m, b, pN)
	a = m.M
	if gs != 0 {
		O = gs
		goto O
	}
	pO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[216])))
	gt = Fn9957(m, pP)
	a = m.M
	if gt != 0 {
		O = gt
		goto O
	}
	c = 122
	d = bz
	e = b
	goto a
O:
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pR = m.G9
	pS = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[217])))
	if pQ != pR {
		goto cR
	}
	pT = m.Env.PyDict_SetItem(m, b, gu, O)
	a = m.M
	gv = pT
cS:
	gw = 0
	if gw <= gv {
		goto cT
	}
	aA = O
	aB = 122
	aC = gw
	aD = b
	goto j
cR:
	pU = m.Env.PyObject_SetItem(m, b, gu, O)
	a = m.M
	gv = pU
	goto cS
cT:
	gx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gx {
		goto P
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gy
	if gy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	pV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pW = m.G9
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[218])))
	gB = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[219])))
	if pV != pW {
		goto cU
	}
	pX = m.Env.PyDict_SetItem(m, b, gB, gA)
	a = m.M
	gC = pX
cV:
	bA = 0
	if bA <= gC {
		goto cW
	}
	c = 123
	d = bA
	e = b
	goto a
cU:
	pY = m.Env.PyObject_SetItem(m, b, gB, gA)
	a = m.M
	gC = pY
	goto cV
cW:
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[219])))
	gD = m.Env.PyObject_GetItem(m, b, p0)
	a = m.M
	if gD != 0 {
		P = gD
		goto Q
	}
	p1 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[219])))
	gE = Fn9957(m, p2)
	a = m.M
	if gE != 0 {
		P = gE
		goto Q
	}
	c = 125
	d = bA
	e = b
	goto a
Q:
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p4 = m.G9
	p5 = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[220])))
	if p3 != p4 {
		goto cX
	}
	p6 = m.Env.PyDict_SetItem(m, b, gF, P)
	a = m.M
	gG = p6
cY:
	gH = 0
	if gH <= gG {
		goto cZ
	}
	aA = P
	aB = 125
	aC = gH
	aD = b
	goto j
cX:
	p7 = m.Env.PyObject_SetItem(m, b, gF, P)
	a = m.M
	gG = p7
	goto cY
cZ:
	gI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gI {
		goto R
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gJ
	if gJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p9 = m.G9
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[221])))
	gM = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[222])))
	if p8 != p9 {
		goto c0
	}
	qa = m.Env.PyDict_SetItem(m, b, gM, gL)
	a = m.M
	gN = qa
c1:
	gO = 0
	if gO <= gN {
		goto c2
	}
	c = 126
	d = gO
	e = b
	goto a
c0:
	qb = m.Env.PyObject_SetItem(m, b, gM, gL)
	a = m.M
	gN = qb
	goto c1
c2:
	qc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qd = m.G9
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[223])))
	gR = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[224])))
	if qc != qd {
		goto c3
	}
	qe = m.Env.PyDict_SetItem(m, b, gR, gQ)
	a = m.M
	gS = qe
c4:
	bB = 0
	if bB <= gS {
		goto c5
	}
	c = 128
	d = bB
	e = b
	goto a
c3:
	qf = m.Env.PyObject_SetItem(m, b, gR, gQ)
	a = m.M
	gS = qf
	goto c4
c5:
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[224])))
	gT = m.Env.PyObject_GetItem(m, b, qh)
	a = m.M
	if gT != 0 {
		Q = gT
		goto S
	}
	qi = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[224])))
	gU = Fn9957(m, qj)
	a = m.M
	if gU != 0 {
		Q = gU
		goto S
	}
	c = 130
	d = bB
	e = b
	goto a
S:
	qk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ql = m.G9
	qm = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[225])))
	if qk != ql {
		goto c6
	}
	qn = m.Env.PyDict_SetItem(m, b, gV, Q)
	a = m.M
	gW = qn
c7:
	gX = 0
	if gX <= gW {
		goto c8
	}
	aA = Q
	aB = 130
	aC = gX
	aD = b
	goto j
c6:
	qo = m.Env.PyObject_SetItem(m, b, gV, Q)
	a = m.M
	gW = qo
	goto c7
c8:
	gY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gY {
		goto T
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gZ
	if gZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	qp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qq = m.G9
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[226])))
	g2 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[227])))
	if qp != qq {
		goto c9
	}
	qr = m.Env.PyDict_SetItem(m, b, g2, g1)
	a = m.M
	g3 = qr
da:
	g4 = 0
	if g4 <= g3 {
		goto db
	}
	c = 131
	d = g4
	e = b
	goto a
c9:
	qs = m.Env.PyObject_SetItem(m, b, g2, g1)
	a = m.M
	g3 = qs
	goto da
db:
	qt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qu = m.G9
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[228])))
	g7 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[229])))
	if qt != qu {
		goto dc
	}
	qv = m.Env.PyDict_SetItem(m, b, g7, g6)
	a = m.M
	g8 = qv
dd:
	g9 = 0
	if g9 <= g8 {
		goto de
	}
	c = 133
	d = g9
	e = b
	goto a
dc:
	qw = m.Env.PyObject_SetItem(m, b, g7, g6)
	a = m.M
	g8 = qw
	goto dd
de:
	qx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qy = m.G9
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[230])))
	hc = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[231])))
	if qx != qy {
		goto df
	}
	qz = m.Env.PyDict_SetItem(m, b, hc, hb)
	a = m.M
	hd = qz
dg:
	he = 0
	if he <= hd {
		goto dh
	}
	c = 135
	d = he
	e = b
	goto a
df:
	qA = m.Env.PyObject_SetItem(m, b, hc, hb)
	a = m.M
	hd = qA
	goto dg
dh:
	qB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qC = m.G9
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[232])))
	hh = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[233])))
	if qB != qC {
		goto di
	}
	qD = m.Env.PyDict_SetItem(m, b, hh, hg)
	a = m.M
	hi = qD
dj:
	bC = 0
	if bC <= hi {
		goto dk
	}
	c = 137
	d = bC
	e = b
	goto a
di:
	qE = m.Env.PyObject_SetItem(m, b, hh, hg)
	a = m.M
	hi = qE
	goto dj
dk:
	qF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[233])))
	hj = m.Env.PyObject_GetItem(m, b, qG)
	a = m.M
	if hj != 0 {
		R = hj
		goto U
	}
	qH = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[233])))
	hk = Fn9957(m, qI)
	a = m.M
	if hk != 0 {
		R = hk
		goto U
	}
	c = 139
	d = bC
	e = b
	goto a
U:
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qK = m.G9
	qL = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[234])))
	if qJ != qK {
		goto dl
	}
	qM = m.Env.PyDict_SetItem(m, b, hl, R)
	a = m.M
	hm = qM
dm:
	hn = 0
	if hn <= hm {
		goto dn
	}
	aA = R
	aB = 139
	aC = hn
	aD = b
	goto j
dl:
	qN = m.Env.PyObject_SetItem(m, b, hl, R)
	a = m.M
	hm = qN
	goto dm
dn:
	ho = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ho {
		goto V
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hp
	if hp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
V:
	qO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qP = m.G9
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[235])))
	hs = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[236])))
	if qO != qP {
		goto do
	}
	qQ = m.Env.PyDict_SetItem(m, b, hs, hr)
	a = m.M
	ht = qQ
dp:
	hu = 0
	if hu <= ht {
		goto dq
	}
	c = 140
	d = hu
	e = b
	goto a
do:
	qR = m.Env.PyObject_SetItem(m, b, hs, hr)
	a = m.M
	ht = qR
	goto dp
dq:
	qS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qT = m.G9
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[237])))
	hx = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[238])))
	if qS != qT {
		goto dr
	}
	qU = m.Env.PyDict_SetItem(m, b, hx, hw)
	a = m.M
	hy = qU
ds:
	hz = 0
	if hz <= hy {
		goto dt
	}
	c = 141
	d = hz
	e = b
	goto a
dr:
	qV = m.Env.PyObject_SetItem(m, b, hx, hw)
	a = m.M
	hy = qV
	goto ds
dt:
	qW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qX = m.G9
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[239])))
	hC = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[240])))
	if qW != qX {
		goto du
	}
	qY = m.Env.PyDict_SetItem(m, b, hC, hB)
	a = m.M
	hD = qY
dv:
	hE = 0
	if hE <= hD {
		goto dw
	}
	c = 143
	d = hE
	e = b
	goto a
du:
	qZ = m.Env.PyObject_SetItem(m, b, hC, hB)
	a = m.M
	hD = qZ
	goto dv
dw:
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q1 = m.G9
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[241])))
	hH = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[242])))
	if q0 != q1 {
		goto dx
	}
	q2 = m.Env.PyDict_SetItem(m, b, hH, hG)
	a = m.M
	hI = q2
dy:
	hJ = 0
	if hJ <= hI {
		goto dz
	}
	c = 145
	d = hJ
	e = b
	goto a
dx:
	q3 = m.Env.PyObject_SetItem(m, b, hH, hG)
	a = m.M
	hI = q3
	goto dy
dz:
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q5 = m.G9
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[243])))
	hM = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[244])))
	if q4 != q5 {
		goto dA
	}
	q6 = m.Env.PyDict_SetItem(m, b, hM, hL)
	a = m.M
	hN = q6
dB:
	hO = 0
	if hO <= hN {
		goto dC
	}
	c = 147
	d = hO
	e = b
	goto a
dA:
	q7 = m.Env.PyObject_SetItem(m, b, hM, hL)
	a = m.M
	hN = q7
	goto dB
dC:
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q9 = m.G9
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[245])))
	hR = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[246])))
	if q8 != q9 {
		goto dD
	}
	ra = m.Env.PyDict_SetItem(m, b, hR, hQ)
	a = m.M
	hS = ra
dE:
	hT = 0
	if hT <= hS {
		goto dF
	}
	c = 149
	d = hT
	e = b
	goto a
dD:
	rb = m.Env.PyObject_SetItem(m, b, hR, hQ)
	a = m.M
	hS = rb
	goto dE
dF:
	rc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rd = m.G9
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[247])))
	hW = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[248])))
	if rc != rd {
		goto dG
	}
	re = m.Env.PyDict_SetItem(m, b, hW, hV)
	a = m.M
	hX = re
dH:
	hY = 0
	if hY <= hX {
		goto dI
	}
	c = 152
	d = hY
	e = b
	goto a
dG:
	rf = m.Env.PyObject_SetItem(m, b, hW, hV)
	a = m.M
	hX = rf
	goto dH
dI:
	rg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rh = m.G9
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[249])))
	h1 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[250])))
	if rg != rh {
		goto dJ
	}
	ri = m.Env.PyDict_SetItem(m, b, h1, h0)
	a = m.M
	h2 = ri
dK:
	h3 = 0
	if h3 <= h2 {
		goto dL
	}
	c = 156
	d = h3
	e = b
	goto a
dJ:
	rj = m.Env.PyObject_SetItem(m, b, h1, h0)
	a = m.M
	h2 = rj
	goto dK
dL:
	rk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rl = m.G9
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[251])))
	h6 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[252])))
	if rk != rl {
		goto dM
	}
	rm = m.Env.PyDict_SetItem(m, b, h6, h5)
	a = m.M
	h7 = rm
dN:
	h8 = 0
	if h8 <= h7 {
		goto dO
	}
	c = 162
	d = h8
	e = b
	goto a
dM:
	rn = m.Env.PyObject_SetItem(m, b, h6, h5)
	a = m.M
	h7 = rn
	goto dN
dO:
	ro = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rp = m.G9
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[253])))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[254])))
	if ro != rp {
		goto dP
	}
	rq = m.Env.PyDict_SetItem(m, b, ib, ia)
	a = m.M
	ic = rq
dQ:
	id = 0
	if id <= ic {
		goto dR
	}
	c = 164
	d = id
	e = b
	goto a
dP:
	rr = m.Env.PyObject_SetItem(m, b, ib, ia)
	a = m.M
	ic = rr
	goto dQ
dR:
	rs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rt = m.G9
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[255])))
	ih = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[256])))
	if rs != rt {
		goto dS
	}
	ru = m.Env.PyDict_SetItem(m, b, ih, ig)
	a = m.M
	ii = ru
dT:
	ij = 0
	if ij <= ii {
		goto dU
	}
	c = 166
	d = ij
	e = b
	goto a
dS:
	rv = m.Env.PyObject_SetItem(m, b, ih, ig)
	a = m.M
	ii = rv
	goto dT
dU:
	rw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rx = m.G9
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[257])))
	im = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[258])))
	if rw != rx {
		goto dV
	}
	ry = m.Env.PyDict_SetItem(m, b, im, il)
	a = m.M
	in = ry
dW:
	io = 0
	if io <= in {
		goto dX
	}
	c = 168
	d = io
	e = b
	goto a
dV:
	rz = m.Env.PyObject_SetItem(m, b, im, il)
	a = m.M
	in = rz
	goto dW
dX:
	rA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rB = m.G9
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[259])))
	ir = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[260])))
	if rA != rB {
		goto dY
	}
	rC = m.Env.PyDict_SetItem(m, b, ir, iq)
	a = m.M
	is = rC
dZ:
	it = 0
	if it <= is {
		goto d0
	}
	c = 170
	d = it
	e = b
	goto a
dY:
	rD = m.Env.PyObject_SetItem(m, b, ir, iq)
	a = m.M
	is = rD
	goto dZ
d0:
	rE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rF = m.G9
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[261])))
	iw = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[262])))
	if rE != rF {
		goto d1
	}
	rG = m.Env.PyDict_SetItem(m, b, iw, iv)
	a = m.M
	ix = rG
d2:
	iy = 0
	if iy <= ix {
		goto d3
	}
	j = iy
	k = 172
	l = 0
	n = b
	goto c
d1:
	rH = m.Env.PyObject_SetItem(m, b, iw, iv)
	a = m.M
	ix = rH
	goto d2
d3:
	rI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rJ = m.G9
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[263])))
	iB = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[264])))
	if rI != rJ {
		goto d4
	}
	rK = m.Env.PyDict_SetItem(m, b, iB, iA)
	a = m.M
	iC = rK
d5:
	iD = 0
	if iD <= iC {
		goto d6
	}
	j = iD
	k = 174
	l = 0
	n = b
	goto c
d4:
	rL = m.Env.PyObject_SetItem(m, b, iB, iA)
	a = m.M
	iC = rL
	goto d5
d6:
	rM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rN = m.G9
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[265])))
	iG = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[266])))
	if rM != rN {
		goto d7
	}
	rO = m.Env.PyDict_SetItem(m, b, iG, iF)
	a = m.M
	iH = rO
d8:
	iI = 0
	if iI <= iH {
		goto d9
	}
	j = iI
	k = 176
	l = 0
	n = b
	goto c
d7:
	rP = m.Env.PyObject_SetItem(m, b, iG, iF)
	a = m.M
	iH = rP
	goto d8
d9:
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rR = m.G9
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[267])))
	iL = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[268])))
	if rQ != rR {
		goto ea
	}
	rS = m.Env.PyDict_SetItem(m, b, iL, iK)
	a = m.M
	iM = rS
eb:
	iN = 0
	if iN <= iM {
		goto ec
	}
	j = iN
	k = 178
	l = 0
	n = b
	goto c
ea:
	rT = m.Env.PyObject_SetItem(m, b, iL, iK)
	a = m.M
	iM = rT
	goto eb
ec:
	rU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rV = m.G9
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[269])))
	iQ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[270])))
	if rU != rV {
		goto ed
	}
	rW = m.Env.PyDict_SetItem(m, b, iQ, iP)
	a = m.M
	iR = rW
ee:
	iS = 0
	if iS <= iR {
		goto ef
	}
	j = iS
	k = 180
	l = 0
	n = b
	goto c
ed:
	rX = m.Env.PyObject_SetItem(m, b, iQ, iP)
	a = m.M
	iR = rX
	goto ee
ef:
	rY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rZ = m.G9
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[271])))
	iV = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[272])))
	if rY != rZ {
		goto eg
	}
	r0 = m.Env.PyDict_SetItem(m, b, iV, iU)
	a = m.M
	iW = r0
eh:
	aQ = 0
	if aQ <= iW {
		goto ei
	}
	kv = 182
	goto N
eg:
	r1 = m.Env.PyObject_SetItem(m, b, iV, iU)
	a = m.M
	iW = r1
	goto eh
ei:
	iX = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[120])))
	r3 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[100])))
	y = Fn9958(m, r2, r3, b)
	a = m.M
	if y == 0 {
		kv = 7
		goto N
	}
	r4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	aR = 6
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[117])))
	ad = Fn9957(m, r6)
	a = m.M
	if ad == 0 {
		iY = 0
		t = y
		u = iY
		v = aQ
		w = aR
		x = iY
		D = b
		goto h
	}
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[116])))
	at = Fn9957(m, r8)
	a = m.M
	if at == 0 {
		t = y
		u = ad
		v = aQ
		w = aR
		x = 0
		D = b
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = at
	au = Fn9956(m, ad, g+68, -2147483647)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iZ {
		goto W
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i0
	if i0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
W:
	i1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < i1 {
		goto X
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = i2
	if i2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	if au == 0 {
		kr = y
		ks = aR
		kt = b
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = y
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = i3
	ae = Fn9956(m, au, g+68, -2147483647)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i4 {
		goto Z
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i5
	if i5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Z:
	if ae == 0 {
		p = y
		q = i3
		r = aR
		s = b
		goto d
	}
	i6 = 0
	i7 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[97])))
	sa = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[120])))
	sb = m.Env.PyDict_SetItem(m, r9, sa, ae)
	a = m.M
	if i6 <= sb {
		goto ej
	}
	t = y
	u = i6
	v = ae
	w = 7
	x = 0
	D = b
	goto h
Y:
	p = kr
	q = 0
	r = ks
	s = kt
	goto d
ej:
	i8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < i8 {
		goto aa
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = i9
	if i9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	ja = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ja {
		goto ab
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jb
	if jb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	jc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jc {
		goto ac
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = jd
	if jd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ac:
	bD = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[121])))
	sd = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[123])))
	se = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[273])))
	f = Fn9953(m, sc, sd, se)
	a = m.M
	if f == 0 {
		h = 1
		i = 188
		goto b
	}
	je = 196
	av = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[274])))
	sg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[123])))
	sh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[97])))
	si = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[275])))
	S = Fn9954(m, av+867792, 1, sf, sg, sh, si)
	a = m.M
	if S == 0 {
		jf = 0
		j = jf
		k = je
		l = jf
		n = f
		goto c
	}
	sj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	jg = 0
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[128])))
	sm = Fn9955(m, f, sl, S)
	a = m.M
	if sm < jg {
		p = S
		q = jg
		r = je
		s = f
		goto d
	}
	jh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jh {
		goto ad
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ji
	if ji != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	bE = 0
	jj = 202
	aw = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[276])))
	so = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[123])))
	sp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[97])))
	sq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[277])))
	G = Fn9954(m, aw+867808, bE, sn, so, sp, sq)
	a = m.M
	if G == bE {
		A = bE
		B = jj
		C = f
		goto e
	}
	sr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	ss = *(*int32)(unsafe.Add(a, uint32(f)+4))
	st = m.G9
	su = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[278])))
	if ss != st {
		goto ek
	}
	sv = m.Env.PyDict_SetItem(m, f, jk, G)
	a = m.M
	jl = sv
el:
	jm = 0
	if jl < jm {
		p = G
		q = jm
		r = jj
		s = f
		goto d
	}
	jn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jn {
		goto ae
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jo
	if jo != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ae:
	sx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sy = m.G9
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[279])))
	jr = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[280])))
	if sx != sy {
		goto em
	}
	sz = m.Env.PyDict_SetItem(m, f, jr, jq)
	a = m.M
	js = sz
en:
	jt = 0
	if jt <= js {
		goto eo
	}
	j = jt
	k = 205
	l = 0
	n = f
	goto c
ek:
	sw = m.Env.PyObject_SetItem(m, f, jk, G)
	a = m.M
	jl = sw
	goto el
em:
	sA = m.Env.PyObject_SetItem(m, f, jr, jq)
	a = m.M
	js = sA
	goto en
eo:
	sB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sC = m.G9
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[281])))
	jw = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[282])))
	if sB != sC {
		goto ep
	}
	sD = m.Env.PyDict_SetItem(m, f, jw, jv)
	a = m.M
	jx = sD
eq:
	jy = 0
	if jy <= jx {
		goto er
	}
	j = jy
	k = 206
	l = 0
	n = f
	goto c
ep:
	sE = m.Env.PyObject_SetItem(m, f, jw, jv)
	a = m.M
	jx = sE
	goto eq
er:
	sF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sG = m.G9
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[283])))
	jB = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[284])))
	if sF != sG {
		goto es
	}
	sH = m.Env.PyDict_SetItem(m, f, jB, jA)
	a = m.M
	jC = sH
et:
	jD = 0
	if jD <= jC {
		goto eu
	}
	j = jD
	k = 207
	l = 0
	n = f
	goto c
es:
	sI = m.Env.PyObject_SetItem(m, f, jB, jA)
	a = m.M
	jC = sI
	goto et
eu:
	sJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sK = m.G9
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[285])))
	jG = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[286])))
	if sJ != sK {
		goto ev
	}
	sL = m.Env.PyDict_SetItem(m, f, jG, jF)
	a = m.M
	jH = sL
ew:
	jI = 0
	if jI <= jH {
		goto ex
	}
	j = jI
	k = 208
	l = 0
	n = f
	goto c
ev:
	sM = m.Env.PyObject_SetItem(m, f, jG, jF)
	a = m.M
	jH = sM
	goto ew
ex:
	sN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sO = m.G9
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[287])))
	jL = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[288])))
	if sN != sO {
		goto ey
	}
	sP = m.Env.PyDict_SetItem(m, f, jL, jK)
	a = m.M
	jM = sP
ez:
	jN = 0
	if jN <= jM {
		goto eA
	}
	j = jN
	k = 209
	l = 0
	n = f
	goto c
ey:
	sQ = m.Env.PyObject_SetItem(m, f, jL, jK)
	a = m.M
	jM = sQ
	goto ez
eA:
	sR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sS = m.G9
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[289])))
	jQ = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[290])))
	if sR != sS {
		goto eB
	}
	sT = m.Env.PyDict_SetItem(m, f, jQ, jP)
	a = m.M
	jR = sT
eC:
	jS = 0
	if jS <= jR {
		goto eD
	}
	j = jS
	k = 210
	l = 0
	n = f
	goto c
eB:
	sU = m.Env.PyObject_SetItem(m, f, jQ, jP)
	a = m.M
	jR = sU
	goto eC
eD:
	sV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sW = m.G9
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[291])))
	jV = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[292])))
	if sV != sW {
		goto eE
	}
	sX = m.Env.PyDict_SetItem(m, f, jV, jU)
	a = m.M
	jW = sX
eF:
	jX = 0
	if jX <= jW {
		goto eG
	}
	j = jX
	k = 211
	l = 0
	n = f
	goto c
eE:
	sY = m.Env.PyObject_SetItem(m, f, jV, jU)
	a = m.M
	jW = sY
	goto eF
eG:
	sZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s0 = m.G9
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[293])))
	j0 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[294])))
	if sZ != s0 {
		goto eH
	}
	s1 = m.Env.PyDict_SetItem(m, f, j0, jZ)
	a = m.M
	j1 = s1
eI:
	j2 = 0
	if j2 <= j1 {
		goto eJ
	}
	j = j2
	k = 212
	l = 0
	n = f
	goto c
eH:
	s2 = m.Env.PyObject_SetItem(m, f, j0, jZ)
	a = m.M
	j1 = s2
	goto eI
eJ:
	s3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s4 = m.G9
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[295])))
	j5 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[296])))
	if s3 != s4 {
		goto eK
	}
	s5 = m.Env.PyDict_SetItem(m, f, j5, j4)
	a = m.M
	j6 = s5
eL:
	ax = 0
	if ax <= j6 {
		goto eM
	}
	j = ax
	k = 213
	l = 0
	n = f
	goto c
eK:
	s6 = m.Env.PyObject_SetItem(m, f, j5, j4)
	a = m.M
	j6 = s6
	goto eL
eM:
	j7 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[121])))
	s8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[100])))
	z = Fn9958(m, s7, s8, f)
	a = m.M
	if z == 0 {
		j = ax
		k = 188
		l = 0
		n = f
		goto c
	}
	s9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	aS = 187
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[117])))
	af = Fn9957(m, tb)
	a = m.M
	if af == 0 {
		p = z
		q = ax
		r = aS
		s = f
		goto d
	}
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[115])))
	ay = Fn9957(m, td)
	a = m.M
	if ay == 0 {
		t = z
		u = ax
		v = 0
		w = aS
		x = af
		D = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = ay
	az = Fn9956(m, af, g+68, -2147483647)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < j8 {
		goto af
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = j9
	if j9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
af:
	ka = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ka {
		goto ag
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kb
	if kb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	if az == 0 {
		kr = z
		ks = aS
		kt = f
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = z
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = kc
	ag = Fn9956(m, az, g+68, -2147483647)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kd {
		goto ah
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ke
	if ke != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ah:
	if ag == 0 {
		p = z
		q = kc
		r = aS
		s = f
		goto d
	}
	kf = 0
	kg = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[97])))
	tf = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[121])))
	tg = m.Env.PyDict_SetItem(m, te, tf, ag)
	a = m.M
	if !(kf <= tg) {
		t = z
		u = kf
		v = ag
		w = 188
		x = 0
		D = f
		goto h
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kh {
		goto ai
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ki
	if ki != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	kj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kj {
		goto aj
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kk
	if kk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	kl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kl {
		goto ak
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = km
	if km != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		goto f
	}
	kn = 0
	ko = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[97])))
	ti = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[297])))
	tj = m.Env.PyDict_SetItem(m, th, ti, ah)
	a = m.M
	if !(kn <= tj) {
		j = kn
		k = 1
		l = 0
		n = ah
		goto c
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kp {
		goto g
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kq
	if kq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto g
ap:
	tr = m.Env.PyErr_Occurred(m)
	a = m.M
	if tr != 0 {
		goto g
	}
	ts = m.G1
	tt = m.G3
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	m.Env.PyErr_SetString(m, tu, ts+45384)
	a = m.M
	goto g
ar:
	kU = 0
	goto as
}
