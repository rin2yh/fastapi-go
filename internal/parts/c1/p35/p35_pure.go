//go:build !arm64 && !amd64

package p35

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p34"
	"unsafe"
)

func Fn694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn508(m, nq+60323, p, nq+2099)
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
	G = Fn695(m, A, n4)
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
	n5 = m.G33
	if G == n5 {
		goto aj
	}
	n6 = m.G34
	if G == n6 {
		goto aj
	}
	n7 = m.G5
	if G != n7 {
		goto ct
	}
aj:
	n8 = m.G33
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
	on = m.G33
	if d == on {
		goto an
	}
	oo = m.G34
	if d == oo {
		goto an
	}
	op = m.G5
	if d != op {
		goto cz
	}
an:
	oq = m.G33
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
	od = m.G33
	if F == od {
		goto ao
	}
	oe = m.G34
	if F == oe {
		goto ao
	}
	of = m.G5
	if F != of {
		goto cG
	}
ao:
	og = m.G33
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
	aq = Fn695(m, aJ, om)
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
	oy = m.G33
	if A == oy {
		goto at
	}
	oz = m.G34
	if A == oz {
		goto at
	}
	oA = m.G5
	if A != oA {
		goto cR
	}
at:
	oB = m.G33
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
	q9 = m.G15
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
	iV = Fn692(m, b+48, cx, q5+q6+q7+q8+3, iS<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(iS)>>(uint(dI)%32))&cx|(iT<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(iT)>>(uint(dI)%32))&cx|(iU<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(iU)>>(uint(dI)%32))&cx|(iR<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(iR)>>(uint(dI)%32))&cx))))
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
	qE = m.G15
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
	qS = m.G15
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
	qq = m.G15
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
	qc = m.G15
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
	pP = Fn530(m, Z, pO, b+48)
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
	Fn508(m, hJ+33635, hI, hJ+2099)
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
	Z = Fn697(m, pE, pD+128, pF, aN, pG, pH, pI)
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
	pM = m.G39
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	m.Env.PyErr_SetString(m, pN, pL+51096)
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
	oG = m.G33
	if R == oG {
		goto aS
	}
	oH = m.G34
	if R == oH {
		goto aS
	}
	oI = m.G5
	if R != oI {
		goto dm
	}
aS:
	oJ = m.G33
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
	o3 = m.G33
	if ah == o3 {
		goto aU
	}
	o4 = m.G34
	if ah == o4 {
		goto aU
	}
	o5 = m.G5
	if ah != o5 {
		goto du
	}
aU:
	o6 = m.G33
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
	oO = m.G33
	if n == oO {
		goto aW
	}
	oP = m.G34
	if n == oP {
		goto aW
	}
	oQ = m.G5
	if n != oQ {
		goto dB
	}
aW:
	oR = m.G33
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
	cg = *(*int32)(unsafe.Add(a, uint32(gG+878996+gH<<2)+2944))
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
	g8 = g2 + 879628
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
	pg = m.G15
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
	g8 = g4 + 879632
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
	pq = m.G8
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_GivenExceptionMatches(m, hl, pr)
	a = m.M
	if ps == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dY:
	hm = Fn509(m, ey)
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
	pQ = m.G33
	if S == pQ {
		goto a8
	}
	pR = m.G34
	if S == pR {
		goto a8
	}
	pS = m.G5
	if S != pS {
		goto dZ
	}
a8:
	pT = m.G33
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
	aO = *(*int32)(unsafe.Add(a, uint32(h3+878996+h4<<2)+2980))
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
	T = Fn697(m, p3, p2+129, p4, aP, p5, p6, p7)
	a = m.M
	if T != 0 {
		goto d5
	}
	cq = aP
bb:
	ia = 503
	ib = m.G1
	Fn508(m, ib+33635, ia, ib+2099)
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
	pW = m.G8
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
	h0 = Fn509(m, eG)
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
	p9 = m.G16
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
	ip = Fn667(m, B, io)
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
	qd = m.G11
	if eI != qd {
		goto ec
	}
	qe = m.G11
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
	qh = m.G12
	if eI == qh {
		qi = m.G12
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
	iu = Fn667(m, B, 2)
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
	qr = m.G11
	if eK != qr {
		goto ee
	}
	qs = m.G11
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
	qv = m.G12
	if eK == qv {
		qw = m.G12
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
	iG = Fn667(m, B, 1)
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
	qF = m.G11
	if eM != qF {
		goto ef
	}
	qG = m.G11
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
	qJ = m.G12
	if eM == qJ {
		qK = m.G12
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
	iL = Fn667(m, B, 3)
	a = m.M
	if iL == 0 {
		goto aD
	}
	N = iL
	goto aL
c8:
	qT = m.G11
	if eO != qT {
		goto eh
	}
	qU = m.G11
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
	qX = m.G12
	if eO == qX {
		qY = m.G12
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
	ra = m.G11
	if eW != ra {
		goto ei
	}
	rb = m.G11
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
	re = m.G12
	if eW == re {
		rf = m.G12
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
	jV = Fn699(m, e, r7)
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
	rw = m.G15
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
	jz = Fn692(m, b+36, 3, rL+jx, jy<<25>>31+int32(uint32(jy)>>(uint(jx)%32))&7)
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
	ry = m.G11
	if e1 == ry {
		rz = m.G11
		rA = *(*int32)(unsafe.Add(a, uint32(rz)+44))
		rB = m.T0[rA].(func(*base.Module, int32) int32)(m, ab)
		a = m.M
		cz = rB
		goto aa
	}
	rC = m.G12
	if e1 == rC {
		rD = m.G12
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
	rM = m.G15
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
	rN = m.G11
	if e3 != rN {
		goto eu
	}
	rO = m.G11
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
	rR = m.G12
	if e3 == rR {
		rS = m.G12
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
	sc = m.G15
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
	al = Fn700(m, b+76, sr)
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
	su = m.G33
	if l2 == su {
		goto bB
	}
	sv = m.G34
	if l2 == sv {
		goto bB
	}
	sw = m.G5
	if l2 != sw {
		goto eF
	}
bB:
	sx = m.G33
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
	sd = m.G11
	if e9 != sd {
		goto eT
	}
	se = m.G11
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
	sh = m.G12
	if e9 == sh {
		si = m.G12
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
	sJ = m.G8
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	sL = m.Env.PyErr_GivenExceptionMatches(m, kv, sK)
	a = m.M
	if sL == 0 {
		goto bM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eX:
	kw = Fn509(m, ff)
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
	s7 = m.G11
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
	tY = m.G15
	if mc == tY {
		goto bT
	}
	tZ = m.G5
	if ad == tZ {
		goto bT
	}
	md = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(mc)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = md + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t0
	t1 = m.G26
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	t3 = m.Env.PyErr_Format(m, t2, md+26051, b)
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
	s2 = m.G8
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
	kU = Fn509(m, fh)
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
	te = Fn701(m, D, O, 0)
	a = m.M
	E = te
	goto e
bR:
	tc = m.G11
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
	k8 = Fn699(m, E, bp)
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
	cG = Fn702(m, aV, C, lq)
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
	to = m.G8
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	tq = m.Env.PyErr_GivenExceptionMatches(m, lo, tp)
	a = m.M
	if tq == 0 {
		goto bS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fi:
	lp = Fn509(m, fk)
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
	tt = m.G15
	if lz == tt {
		goto b5
	}
	tu = m.G5
	if P == tu {
		goto b5
	}
	lA = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(lz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lA + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tv
	tw = m.G26
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	ty = m.Env.PyErr_Format(m, tx, lA+26051, b+16)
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
	tF = m.G33
	if V == tF {
		goto ca
	}
	tG = m.G34
	if V == tG {
		goto ca
	}
	tH = m.G5
	if V != tH {
		goto fs
	}
ca:
	tI = m.G33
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
func Fn1669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cy, b, aF, cz, U, aG, ak, aH, al, aI, am, cA, cB, an, aJ, ao int32
	var aK, V, cC, cD, cE, ap, cF, cG, aL, aq, ar, aM, cH, aN, aO, as int32
	var v, w, cI, cJ, cK, cL, aP, aQ, at, l, aR, cM, aS, cN, aT, cO int32
	var cP, g, W, aU, aV, cQ, aW, cR, aX, au, cS, cT, aY, av, aZ, cU int32
	var cV, cW, cX, a0, a1, c, a2, a3, a4, cY, cZ, a5, a6, X, a7, c0 int32
	var a8, aw, a9, ba, A, c1, c2, c3, c4, ax, bb, bc, c5, c6, c7, Y int32
	var bd, ay, be, bf, bg, az, B, C, bh, bi, h, bj, bk, c8, aA, n int32
	var D, c9, da, bl, bm, bn, bo, bp, e, d, j, bq, db, br, bs, bt int32
	var dc, dd, de, df, dg, bu, dh, di, x, bv, bw, bx, dj, by, bz, y int32
	var bA, bB, dk, dl, i, bC, bD, bE, bF, bG, dm, dn, f, bH, aB, bI int32
	var bJ, bK, bL, do, dp, bM, bN, bO, bP, dq, dr, aC, bQ, bR, Z, bS int32
	var bT, ds, dt, du, dv, bU, bV, bW, bX, bY, bZ, dw, b0, b1, dx, dy int32
	var dz, b2, b3, b4, b5, E, F, G, H, b6, z, o, p, q, r, s int32
	var b7, b8, b9, ca, cb, cc, cd, I, J, K, L, N, O, ce, cf, cg int32
	var ch, ci, cj, aa, ab, ac, ad, ae, aD, ck, aE, P, Q, R, cl, cm int32
	var t, u, cn, co, k, af, cp, cq, ag, cr, cs, S, ah, dA, dB, dC int32
	var ai, ct, cu, aj, cv, cw, cx, T int32
	var dD int64
	_, _, _, _, _, _, _ = cE, c4, c7, dg, dv, dz, dC
	cy = m.G0
	b = cy - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	aF = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	dD = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dD
	if l3 == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
		goto s
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 56717
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 26280
	cC = m.G26
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, V+98397, b+80)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aj == 0 {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		goto j
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	cx = m.G1
	Fn1560(m, cx+56690, 310, cx+2901)
	a = m.M
	T = 0
f:
	m.G0 = b + 160
	return T
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ai == 0 {
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah + 56717
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah + 26280
	dA = m.G26
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, ah+98397, b+112)
	a = m.M
	goto d
S:
	S = v + 2
	goto a
T:
	S = v + 3
	goto a
g:
	aQ = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l = Fn1655(m, at, aQ)
	a = m.M
	if l != 0 {
		goto U
	}
	aR = m.G1
	Fn1560(m, aR+56690, 318, aR+2901)
	a = m.M
	k = aQ
b:
	af = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if af == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ag == 0 {
		T = k
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		T = k
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		T = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	T = k
	goto f
u:
	aL = (2 - l2) & 3
	if aL == 0 {
		as = l2
		goto V
	}
	aq = l2
	ar = b + 152 + l2<<2
	aM = aL
W:
	cH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cH == 0 {
		S = aq
		goto a
	}
	aN = aq + 1
	aO = aM + -1
	if aO != 0 {
		aq = aN
		ar = ar + 4
		aM = aO
		goto W
	}
	as = aN
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = as
	w = b + 152 + as<<2
X:
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if cI == 0 {
		S = v
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cJ != 0 {
		goto Y
	}
	S = v + 1
	goto a
P:
	ap = 0
	cF = m.G1
	cG = Fn1635(m, l3, aG, b+136, ap, b+152, l2, U, cF+56717, ap)
	a = m.M
	if cG < ap {
		goto d
	}
	goto u
s:
	if l2 != 2 {
		goto R
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aJ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aJ + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aK {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aK + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ao
	goto g
t:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	am = 0
	cA = m.G1
	cB = Fn1635(m, l3, aG, b+136, am, b+152, l2, U, cA+56717, am)
	a = m.M
	if cB < am {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	goto t
Y:
	cK = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cK == 0 {
		goto S
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cL == 0 {
		goto T
	}
	aP = v + 4
	if aP != 2 {
		v = aP
		w = w + 16
		goto X
	}
	goto g
U:
	cM = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[48])))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aT == 0 {
		goto ad
	}
	cO = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l, aS)
	a = m.M
	g = cO
ae:
	W = 0
	if g == W {
		I = W
		J = l
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	cQ = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[49])))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cR)+64))
	if aX == 0 {
		goto af
	}
	au = 318
	cS = m.G1
	cT = m.Env.Py_EnterRecursiveCall(m, cS+12836)
	a = m.M
	if cT == 0 {
		goto ag
	}
	aY = 0
	E = g
	F = aY
	G = aY
	H = au
h:
	b6 = 0
	z = E
	o = b6
	p = F
	q = b6
	r = G
	s = H
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if r == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if p == 0 {
		aa = o
		ab = q
		ac = s
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		aa = o
		ab = q
		ac = s
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		ad = q
		ae = o
		aD = s
		goto x
	}
	cg = o
	ch = p
	ci = q
	cj = s
ah:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	aa = cg
	ab = ci
	ac = cj
n:
	ad = ab
	ae = aa
	aD = ac
x:
	ck = m.G1
	Fn1560(m, ck+56690, aD, ck+2901)
	a = m.M
	aE = 0
	if ae == aE {
		t = ad
		u = aE
		goto o
	}
	P = ad
	Q = ae
	R = aE
y:
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		t = P
		u = R
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		t = P
		u = R
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	t = P
	u = R
o:
	if t == 0 {
		k = u
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		k = u
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		k = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
	goto b
ad:
	cP = m.Env.PyObject_GetAttr(m, l, aS)
	a = m.M
	g = cP
	goto ae
p:
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		aa = K
		ab = N
		ac = O
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		ad = N
		ae = K
		aD = O
		goto x
	}
	cg = K
	ch = L
	ci = N
	cj = O
	goto ah
c:
	K = I
	L = J
	N = 0
	O = 318
	goto p
ai:
	cd = m.G1
	Fn1560(m, cd+56690, 318, cd+2901)
	a = m.M
	k = 0
	goto b
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G16
	if a4 == cY {
		goto aj
	}
	cZ = m.G22
	if a4 != cZ {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 2 {
		A = a5
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		a8 = a6
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a7 + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = c0
al:
	aw = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if a9 <= 1073741823 {
		bf = a9
		bg = X
		az = aw
		goto C
	}
	B = X
	C = aw
D:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		e = B
		d = C
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bn = B
		bo = c
		bp = C
		goto E
	}
	e = B
	d = C
i:
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bq + 1
am:
	db = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(db))) = d
	br = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+56))
	if bs == 0 {
		goto an
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt != 0 {
		goto ao
	}
an:
	dc = *(*int32)(unsafe.Add(a, uint32(br)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	dd = m.G1
	de = m.G26
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, dd+62991, b)
	a = m.M
	bv = 319
ap:
	bw = 0
	z = j
	o = e
	p = bw
	q = d
	r = bw
	s = bv
	goto l
af:
	a0 = 0
	a1 = m.Env.PyObject_Call(m, g, aW, a0)
	a = m.M
	if a1 != 0 {
		c = a1
		goto z
	}
	E = g
	F = 0
	G = a0
	H = 318
	goto h
ag:
	av = 0
	aZ = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, g, aW, av)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aZ != 0 {
		c = aZ
		goto z
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU != 0 {
		E = g
		F = 0
		G = av
		H = au
		goto h
	}
	cV = m.G1
	cW = m.G28
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	m.Env.PyErr_SetString(m, cX, cV+47128)
	a = m.M
	E = g
	F = 0
	G = av
	H = au
	goto h
F:
	E = n
	F = b3
	G = b4
	H = b5
	goto h
G:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto H
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	dw = Fn1644(m)
	a = m.M
	if dw != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	b0 = m.G1
	if n != 0 {
		goto ar
	}
	b1 = 26280
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0 + b1
	dx = m.G39
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, b0+49410, b+64)
	a = m.M
aq:
	if n == 0 {
		goto ai
	}
	b2 = 0
	b3 = b2
	b4 = b2
	b5 = 318
	goto F
E:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	e = bn
	d = bp
	goto i
ak:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h == 0 {
		I = W
		J = c
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	n = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if n != 0 {
		goto at
	}
	bX = 0
	goto G
C:
	*(*int32)(unsafe.Add(a, uint32(az))) = bf + 1
	B = bg
	C = az
	goto D
au:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
av:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741824 <= be {
		B = Y
		C = ay
		goto D
	}
	bf = be
	bg = Y
	az = ay
	goto C
B:
	if A < 3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	c1 = m.G1
	c2 = m.G39
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, c1+98481, b+32)
	a = m.M
	I = W
	J = c
	goto c
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba == 2 {
		goto au
	}
	A = ba
	goto B
aw:
	ax = 0
	if A < ax {
		I = ax
		J = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	bb = m.G1
	if A == 1 {
		goto ax
	}
	bc = 26280
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb + bc
	c5 = m.G39
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, bb+49410, b+48)
	a = m.M
	I = ax
	J = c
	goto c
ax:
	bc = 99017
	goto ay
at:
	D = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if D == 0 {
		bX = 1
		goto G
	}
	c9 = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	da = Fn1647(m, c9)
	a = m.M
	if !(0 <= da) {
		b3 = h
		b4 = D
		b5 = 318
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		e = n
		d = D
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		e = n
		d = D
		goto i
	}
	bn = n
	bo = h
	bp = D
	goto E
J:
	bW = m.G1
	Fn1560(m, bW+56690, bV, bW+2901)
	a = m.M
	P = bU
	Q = e
	R = 0
	goto y
q:
	bU = d
	bV = 319
	goto J
az:
	bx = 0
	dj = m.Env.PyList_Extend(m, j, x)
	a = m.M
	if dj < bx {
		z = j
		o = e
		p = x
		q = d
		r = bx
		s = bu
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	y = m.Env.PyList_AsTuple(m, j)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if y == 0 {
		goto q
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[50])))
	i = m.Env.PyUnicode_Join(m, dl, y)
	a = m.M
	if i != 0 {
		goto aA
	}
	bC = 0
	z = y
	o = e
	p = bC
	q = d
	r = bC
	s = 319
	goto l
ao:
	bu = 319
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[51])))
	x = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, at, di)
	a = m.M
	if x != 0 {
		goto az
	}
	bv = bu
	goto ap
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
aB:
	bG = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	f = m.Env.PyObject_VectorcallMethod(m, dn, b+136, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto r
	}
	aB = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		bJ = aB
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI
aC:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if f == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	do = m.G15
	if bL == do {
		goto aD
	}
	dp = m.G5
	if f != dp {
		goto aE
	}
aD:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bO + 1
aF:
	bP = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aC = m.Env.PyObject_VectorcallMethod(m, dr, b+136, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if aC != 0 {
		goto aG
	}
	bU = f
	bV = 320
	goto J
aE:
	bT = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ds
	dt = m.G26
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, bT+26051, b+16)
	a = m.M
	K = e
	L = f
	N = d
	O = 319
	goto p
aG:
	Z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Z == 0 {
		K = e
		L = aC
		N = f
		O = 320
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bS + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = e
	P = f
	Q = e
	R = Z
	goto y
ar:
	b1 = 99017
	goto as
}
func Fn4991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var qv, b, h6, h7, qw, qx, h8, i, h9, ia, qy, ib, qz, ic, qA, qB int32
	var aD, qC, id, qD, ie, fF, qE, qF, fG, ig, qG, qH, qI, qJ, ih, ii int32
	var d5, ij, ik, il, im, j, in, f, bd, io, d, bi, qK, fH, ip, qL int32
	var qM, d6, iq, qN, qO, ir, d7, x, qP, is, bj, it, l, fI, iu, da int32
	var bk, y, ag, p, db, n, dc, k, aE, r, ah, v, ai, z, aj, c int32
	var ak, al, am, qQ, qR, iv, qS, fJ, iw, fK, ix, iy, fL, fM, iz, iA int32
	var qT, qU, qV, iB, iC, iD, iE, qW, qX, qY, qZ, q0, q1, q2, q3, q4 int32
	var q5, q6, iF, iG, iH, g, b0, iI, iJ, iK, iL, iM, iN, q7, q8, b1 int32
	var fN, iO, iP, iQ, q9, ra, rb, rc, rd, re, rf, rg, iR, iS, rh, b2 int32
	var iT, iU, iV, iW, o, iX, iY, fO, ri, iZ, rj, rk, rl, rm, rn, ro int32
	var rp, rq, rr, rs, rt, d8, bl, ru, rv, bm, i0, i1, i2, rw, rx, ry int32
	var rz, e, i3, i4, i5, i6, i7, rA, fP, rB, dd, i8, i9, rC, rD, rE int32
	var ja, aF, rF, rG, fQ, fR, jb, jc, jd, je, de, b3, jf, jg, jh, h int32
	var ji, jj, jk, jl, b4, jm, jn, rH, rI, rJ, rK, jo, jp, jq, jr, rL int32
	var fS, rM, df, js, jt, rN, rO, rP, ju, aG, rQ, rR, fT, fU, jv, jw int32
	var jx, jy, jz, dg, b5, jA, jB, b6, jC, jD, jE, jF, fV, d9, b7, jG int32
	var jH, fW, w, jI, jJ, jK, jL, fX, jM, ea, Z, bn, jN, rS, jO, rT int32
	var rU, rV, jP, jQ, jR, eb, jS, rW, rX, jT, rY, rZ, jU, r0, jV, r1 int32
	var r2, aa, dh, r3, jW, r4, jX, r5, r6, jY, r7, r8, r9, sa, jZ, j0 int32
	var j1, j2, j3, ec, j4, j5, j6, j7, j8, sb, fY, sc, di, j9, ka, sd int32
	var se, sf, kb, an, sg, kc, sh, kd, si, sj, aH, ed, sk, ke, sl, kf int32
	var sm, sn, b8, kg, kh, so, sp, fZ, f0, ki, kj, kk, kl, dj, km, kn int32
	var b9, ko, ca, kp, kq, kr, ks, kt, ku, kv, sq, sr, kw, kx, ky, dk int32
	var A, kz, kA, ss, st, kB, su, sv, sw, G, f1, kC, sx, sy, kD, kE int32
	var kF, ee, sz, kG, sA, f2, ef, eg, eh, kH, ei, B, dl, H, aI, sB int32
	var sC, kI, sD, f3, kJ, f4, kK, kL, f5, f6, kM, kN, sE, sF, sG, kO int32
	var kP, kQ, kR, f7, sH, sI, sJ, kS, kT, kU, kV, kW, kX, ej, kY, sK int32
	var kZ, k0, dm, sL, sM, k1, k2, k3, k4, bo, k5, sN, dn, sO, sP, sQ int32
	var sR, sS, ao, k6, k7, sT, sU, k8, do, f8, k9, la, lb, lc, ek, sV int32
	var sW, ld, aw, le, lf, sX, sY, sZ, s0, lg, lh, li, lj, lk, ll, el int32
	var lm, ln, s1, s2, s3, lo, lp, em, ax, lq, s4, s5, lr, ls, lt, lu int32
	var en, s6, lv, lw, ap, eo, f9, ep, aJ, aK, aL, aM, aN, s7, s8, lx int32
	var s9, ga, ly, gb, lz, lA, gc, gd, lB, lC, ta, tb, tc, cb, lD, lE int32
	var lF, q, lG, lH, lI, td, te, be, dp, ge, aO, lJ, ab, eq, lK, lL int32
	var gf, cc, lM, lN, tf, tg, ay, lO, lP, lQ, gg, az, bp, lR, th, ti int32
	var tj, tk, lS, lT, tl, gh, tm, gi, lU, lV, er, lW, lX, lY, tn, to int32
	var tp, gj, lZ, l2, l3, tq, tr, ts, l4, l5, l6, dq, dr, ds, dt, l7 int32
	var l8, es, bf, l9, ma, mb, tt, gk, tu, du, mc, md, tv, tw, tx, me int32
	var aP, ty, tz, gl, gm, mf, mg, mh, mi, dv, mj, mk, cd, ml, ac, mm int32
	var mn, mo, mp, ce, mq, tA, tB, mr, ms, mt, et, gn, tC, mu, mv, tD int32
	var gp, eu, ev, ew, mw, F, ex, dw, aq, ar, as, aQ, tE, tF, mx, tG int32
	var gq, my, gr, mz, mA, gs, gt, mB, mC, tH, tI, tJ, mD, mE, mF, ey int32
	var bq, mG, mH, mI, tK, gu, tL, dx, mJ, mK, tM, tN, tO, mL, aR, tP int32
	var tQ, gv, gw, mM, mN, mO, mP, dy, mQ, mR, cf, mS, ad, mT, mU, mV int32
	var mW, dz, aS, mX, tR, tS, mY, mZ, m0, ez, m1, tT, m2, tU, gx, eA int32
	var eB, eC, m3, s, eD, dA, C, br, D, tV, tW, m4, tX, gy, m5, gz int32
	var m6, m7, gA, gB, m8, m9, tY, tZ, t0, na, nb, t, nc, nd, t1, t2 int32
	var ne, nf, eE, ng, t3, nh, gC, ni, nj, dB, t4, t5, t6, t7, gD, nk int32
	var nl, t8, t9, ua, eF, nm, gE, nn, no, gF, np, dC, dD, nq, nr, ae int32
	var ns, nt, ub, gG, bs, dE, nu, uc, ud, nv, nw, nx, ny, nz, bt, cg int32
	var nA, nB, nC, nD, ue, eG, at, bu, uf, nE, ug, nF, uh, ui, au, gH int32
	var gI, nG, nH, uj, uk, aA, nI, gJ, nJ, nK, nL, ul, um, un, uo, nM int32
	var nN, nO, nP, nQ, E, gK, gL, up, uq, ur, nR, eH, nS, us, ut, nT int32
	var nU, gM, bg, nV, nW, nX, uu, nY, nZ, uv, uw, ux, n0, n1, n2, n3 int32
	var n4, n5, gN, gO, gP, eI, n6, n7, n8, uy, n9, oa, uz, uA, uB, ob int32
	var oc, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo, ch, ci, cj int32
	var ck, cl, cm, cn, gQ, gR, gS, gT, gU, gV, gW, gX, op, gY, oq, or int32
	var os, ot, ou, ov, ow, ox, gZ, g0, g1, g2, g3, g4, g5, g6, g7, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, oy, oz, e5, e6, e7, e8, bv, e9, fa, fb, bw int32
	var bx, oA, oB, oC, oD, oE, oF, fc, fd, fe, oG, oH, oI, oJ, g8, ff int32
	var u, oK, oL, oM, oN, uC, uD, af, oO, oP, g9, ha, uE, dF, uF, uG int32
	var hb, uH, uI, uJ, aT, uK, uL, uM, uN, uO, hc, oQ, oR, uP, dG, oS int32
	var oT, uQ, hd, oU, uR, uS, by, bz, bA, he, oV, oW, oX, oY, oZ, fg int32
	var fh, bh, o0, fi, o1, uT, uU, o2, o3, o4, dH, fj, fk, fl, fm, bB int32
	var bC, bD, o5, o6, uV, o7, uW, o8, uX, uY, av, fn, o9, pa, uZ, u0 int32
	var aB, pb, hf, pc, pd, pe, u1, u2, u3, u4, pf, pg, ph, pi, pj, hg int32
	var pk, pl, fo, pm, u5, u6, pn, po, pp, pq, hh, hi, pr, hj, hk, hl int32
	var fp, hm, hn, ps, pt, pu, pv, pw, fq, fr, aC, px, py, pz, pA, pB int32
	var pC, pD, pE, pF, pG, pH, pI, pJ, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, ho, hp, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, pK, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var pL, pM, bE, fs, bF, ft, fu, fv, fw, fx, fy, fz, bG, bH, fA, fB int32
	var bI, fC, fD, fE, bJ, bK, bL, bM, pN, pO, pP, pQ, pR, pS, pT, pU int32
	var pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, h3, bc, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, p5, h4, h5, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, p6, p7, p8, p9, qa, qb, qc, qd, qe int32
	var qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr int32
	var u7, u8, qs, qt, qu int64
	var u9 float64
	_, _, _, _, _ = sL, sW, t7, ua, uB
	qv = m.G0
	b = qv - 48
	m.G0 = b
	h6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h6 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h6 + 1
cz:
	h7 = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qw
	qx = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	h8 = 0
	i = m.Env.PyObject_VectorcallMethod(m, qx, b+40, int32(-2147483646), h8)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h9 {
		goto aJ
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ia
	if ia != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aJ:
	if i != 0 {
		goto cA
	}
	h3 = 1423
aK:
	bc = 0
	bN = b
	bO = bc
	bP = h8
	bQ = i
	bR = h3
	bS = bc
	bT = bc
	bU = bc
	bV = bc
	bW = bc
	bX = bc
	bY = bc
	bZ = bc
d:
	p5 = m.G1
	Fn4607(m, p5+71871, bR, p5+1913)
	a = m.M
	h4 = 0
	h5 = bN
	cZ = bO
	c0 = bP
	c1 = bQ
	c2 = bS
	c3 = bT
	c4 = bU
	c5 = bV
	c6 = bW
	c7 = bX
	c8 = bY
	c9 = bZ
aL:
	if c1 == 0 {
		goto A
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < p6 {
		goto A
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = p7
	if p7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
A:
	if c2 == 0 {
		goto B
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < p8 {
		goto B
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = p9
	if p9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
B:
	if c3 == 0 {
		goto C
	}
	qa = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < qa {
		goto C
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = qb
	if qb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
C:
	if c9 == 0 {
		goto D
	}
	qc = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < qc {
		goto D
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = qd
	if qd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
D:
	if c8 == 0 {
		goto E
	}
	qe = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < qe {
		goto E
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = qf
	if qf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
E:
	if cZ == 0 {
		goto F
	}
	qg = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qg {
		goto F
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qh
	if qh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
F:
	if c7 == 0 {
		goto G
	}
	qi = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < qi {
		goto G
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = qj
	if qj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
G:
	if c6 == 0 {
		goto H
	}
	qk = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < qk {
		goto H
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ql
	if ql != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
H:
	if c5 == 0 {
		goto I
	}
	qm = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < qm {
		goto I
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = qn
	if qn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
I:
	if c4 == 0 {
		goto J
	}
	qo = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < qo {
		goto J
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = qp
	if qp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
J:
	if c0 == 0 {
		goto K
	}
	qq = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < qq {
		goto K
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = qr
	if qr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
K:
	m.G0 = h5 + 48
	return h4
cA:
	qy = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[57])))
	qz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(qz)+72))
	if ic == 0 {
		goto cB
	}
	qA = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, l1, ib)
	a = m.M
	aD = qA
cC:
	if aD != 0 {
		goto cD
	}
	h3 = 1424
	goto aK
cB:
	qB = m.Env.PyObject_GetAttr(m, l1, ib)
	a = m.M
	aD = qB
	goto cC
cD:
	qC = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[58])))
	qD = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(qD)+64))
	if ie == 0 {
		goto cE
	}
	fF = 1424
	qE = m.G1
	qF = m.Env.Py_EnterRecursiveCall(m, qE+12836)
	a = m.M
	if qF == 0 {
		goto cF
	}
	fq = fF
	fr = 0
L:
	aC = 0
	px = aC
	py = fq
	pz = aD
	pA = fr
	pB = aC
	pC = aC
	pD = aC
	pE = aC
	pF = aC
	pG = aC
	pH = aC
	pI = aC
	pJ = aC
cG:
	I = 0
	J = b
	K = px
	L = i
	N = py
	O = pz
	P = pA
	Q = pB
	R = pC
	S = pD
	T = pE
	U = pF
	V = pG
	W = pH
	X = pI
	Y = pJ
a:
	co = I
	cp = J
	cq = 0
	cr = K
	cs = L
	ct = N
	cu = O
	cv = P
	cw = Q
	cx = R
	cy = S
	cz = T
	cA = U
	cB = V
	cC = W
	cD = X
	cE = Y
f:
	aU = co
	aV = cp
	aW = cq
	aX = cr
	aY = cs
	aZ = ct
	a0 = cu
	a1 = cv
	a2 = cw
	a3 = cx
	a4 = cy
	a5 = 0
	a6 = cz
	a7 = cA
	a8 = cB
	a9 = cC
	ba = cD
	bb = cE
b:
	ho = aU
	hp = aV
	hq = aW
	hr = aX
	hs = aY
	ht = aZ
	hu = a0
	hv = a1
	hw = a2
	hx = a3
	hy = a4
	hz = a5
	hA = a6
	hB = a7
	hC = a8
	hD = a9
	hE = ba
	hF = bb
	hG = 0
aM:
	cF = ho
	cG = hp
	cH = hq
	cI = hr
	cJ = hs
	cK = ht
	cL = hu
	cM = hv
	cN = hw
	cO = hx
	cP = hy
	cQ = hz
	cR = hA
	cS = hB
	cT = hC
	cU = hD
	cV = hE
	cW = hF
	cX = hG
	cY = 0
g:
	pK = 0
	hH = cF
	hI = cG
	hJ = cH
	hK = cI
	hL = cJ
	hM = cK
	hN = cL
	hO = cM
	hP = cN
	hQ = cO
	hR = cP
	hS = pK
	hT = cQ
	hU = cR
	hV = cS
	hW = cT
	hX = cU
	hY = cV
	hZ = cW
	h0 = cX
	h1 = cY
	h2 = pK
aN:
	dI = hH
	dJ = hI
	dK = hJ
	dL = hK
	dM = hL
	dN = hM
	dO = hN
	dP = hO
	dQ = hP
	dR = hQ
	dS = hR
	dT = hS
	dU = hT
	dV = hU
	dW = hV
	dX = hW
	dY = hX
	dZ = hY
	d0 = hZ
	d1 = h0
	d2 = h1
	d3 = h2
	d4 = 0
aO:
	pL = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < pL {
		bE = dI
		fs = dJ
		bF = dK
		ft = dL
		fu = dM
		fv = dN
		fw = dP
		fx = dQ
		fy = dR
		fz = dS
		bG = dT
		bH = dU
		fA = dV
		fB = dW
		bI = dX
		fC = dY
		fD = dZ
		fE = d0
		bJ = d1
		bK = d2
		bL = d3
		bM = d4
		goto M
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = pM
	if pM != 0 {
		bE = dI
		fs = dJ
		bF = dK
		ft = dL
		fu = dM
		fv = dN
		fw = dP
		fx = dQ
		fy = dR
		fz = dS
		bG = dT
		bH = dU
		fA = dV
		fB = dW
		bI = dX
		fC = dY
		fD = dZ
		fE = d0
		bJ = d1
		bK = d2
		bL = d3
		bM = d4
		goto M
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
	bE = dI
	fs = dJ
	bF = dK
	ft = dL
	fu = dM
	fv = dN
	fw = dP
	fx = dQ
	fy = dR
	fz = dS
	bG = dT
	bH = dU
	fA = dV
	fB = dW
	bI = dX
	fC = dY
	fD = dZ
	fE = d0
	bJ = d1
	bK = d2
	bL = d3
	bM = d4
M:
	if bI == 0 {
		goto N
	}
	pN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < pN {
		goto N
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = pO
	if pO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
N:
	if bE == 0 {
		goto O
	}
	pP = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < pP {
		goto O
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = pQ
	if pQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
O:
	if bF == 0 {
		goto P
	}
	pR = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < pR {
		goto P
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = pS
	if pS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
P:
	if bH == 0 {
		goto Q
	}
	pT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < pT {
		goto Q
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = pU
	if pU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
Q:
	if bJ == 0 {
		goto R
	}
	pV = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < pV {
		goto R
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = pW
	if pW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
R:
	if bK == 0 {
		goto S
	}
	pX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < pX {
		goto S
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = pY
	if pY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
S:
	if bG == 0 {
		goto T
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < pZ {
		goto T
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = p0
	if p0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
T:
	if bL == 0 {
		goto U
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < p1 {
		goto U
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = p2
	if p2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
U:
	if bM == 0 {
		goto V
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < p3 {
		goto V
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = p4
	if p4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
V:
	bN = fs
	bO = fC
	bP = ft
	bQ = fu
	bR = fv
	bS = fw
	bT = fx
	bU = fy
	bV = fz
	bW = fE
	bX = fD
	bY = fA
	bZ = fB
	goto d
aP:
	ij = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ij {
		goto aQ
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ik
	if ik != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aQ:
	il = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < il {
		goto aR
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = im
	if im != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
aR:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto cH
	}
	h3 = 1425
	goto aK
cE:
	ih = 0
	ii = m.Env.PyObject_Call(m, aD, id, ih)
	a = m.M
	if ii != 0 {
		d5 = ii
		goto aP
	}
	fq = 1424
	fr = ih
	goto L
cF:
	fG = 0
	ig = m.T0[ie].(func(*base.Module, int32, int32, int32) int32)(m, aD, id, fG)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ig != 0 {
		d5 = ig
		goto aP
	}
	qG = m.Env.PyErr_Occurred(m)
	a = m.M
	if qG != 0 {
		fq = fF
		fr = fG
		goto L
	}
	qH = m.G1
	qI = m.G28
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	m.Env.PyErr_SetString(m, qJ, qH+47128)
	a = m.M
	fq = fF
	fr = fG
	goto L
cH:
	in = 0
	f = m.Env.PyList_New(m, in)
	a = m.M
	if f == 0 {
		bd = 0
		bN = b
		bO = bd
		bP = in
		bQ = i
		bR = 1426
		bS = j
		bT = bd
		bU = bd
		bV = bd
		bW = bd
		bX = bd
		bY = bd
		bZ = bd
		goto d
	}
	io = 0
	d = m.Env.PyList_New(m, io)
	a = m.M
	if d == 0 {
		bi = 0
		bN = b
		bO = bi
		bP = io
		bQ = i
		bR = 1427
		bS = j
		bT = f
		bU = bi
		bV = bi
		bW = bi
		bX = bi
		bY = bi
		bZ = bi
		goto d
	}
	qK = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[59])))
	ip = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < ip {
		d6 = fH
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = ip + 1
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[59])))
	d6 = qM
cI:
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qN = m.G22
	if iq == qN {
		goto cJ
	}
	qO = m.G16
	if iq != qO {
		goto cK
	}
cJ:
	ir = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ir {
		it = 0
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ir + 1
	it = 0
cL:
	l = l0
	fI = it
	iu = 0
cM:
	da = b + 44
	bk = 0
	ag = bk
	db = bk
	dc = bk
	aE = bk
	ah = bk
	ai = bk
	aj = bk
	ak = d6
	am = iu
	y = ag
	p = db
	n = dc
	k = aE
	r = ah
	v = ai
	z = aj
	c = ak
	al = am
h:
	if fI != 0 {
		goto cN
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qR = m.G22
	iv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if qQ != qR {
		goto cO
	}
	if iv <= al {
		goto l
	}
	qS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(qS+al<<2)))
	iw = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if iw < 1073741824 {
		iy = iw
		fL = fJ
		goto aS
	}
	fM = fJ
aT:
	g = fM
	b0 = al + 1
cP:
	if y == 0 {
		goto W
	}
	iI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iI {
		goto W
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iJ
	if iJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	iK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iK {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iK + 1
cQ:
	if z == 0 {
		goto X
	}
	iL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iL {
		goto X
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iM
	if iM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	iN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q7 = m.G11
	q8 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[60])))
	if iN != q7 {
		goto cR
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fN&1 == 0 {
		goto cS
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iO {
		o = b1
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = iO + 1
	o = b1
aU:
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iX {
		goto aV
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iY
	if iY != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	fO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ri = m.G15
	if fO != ri {
		goto cT
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iZ {
		bl = c
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iZ + 1
	bl = c
aW:
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[61])))
	bm = m.Env.PyUnicode_Concat(m, rv, bl)
	a = m.M
	if bm != 0 {
		goto cU
	}
	pv = bl
	pw = 0
cV:
	co = pv
	cp = b
	cq = pw
	cr = p
	cs = i
	ct = 1429
	cu = l
	cv = j
	cw = f
	cx = n
	cy = k
	cz = c
	cA = d
	cB = o
	cC = g
	cD = v
	cE = r
	goto f
cK:
	d7 = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if d7 == 0 {
		x = 0
		bE = x
		fs = b
		bF = x
		ft = x
		fu = i
		fv = 1428
		fw = j
		fx = f
		fy = x
		fz = x
		bG = x
		bH = x
		fA = x
		fB = d
		bI = d6
		fC = x
		fD = x
		fE = x
		bJ = x
		bK = x
		bL = x
		bM = x
		goto M
	}
	qP = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	is = *(*int32)(unsafe.Add(a, uint32(qP)+112))
	if is != 0 {
		l = d7
		fI = is
		iu = -1
		goto cM
	}
	bj = 0
	px = bj
	py = 1428
	pz = d7
	pA = j
	pB = f
	pC = bj
	pD = bj
	pE = bj
	pF = d
	pG = d6
	pH = bj
	pI = bj
	pJ = bj
	goto cG
aX:
	I = 0
	J = b
	K = p
	L = i
	N = 1430
	O = l
	P = j
	Q = f
	R = n
	S = k
	T = c
	U = d
	V = o
	W = g
	X = e
	Y = r
	goto a
aY:
	pu = 0
	aU = pu
	aV = b
	aW = pu
	aX = p
	aY = i
	aZ = ps
	a0 = l
	a1 = j
	a2 = f
	a3 = n
	a4 = k
	a5 = b4
	a6 = c
	a7 = d
	a8 = o
	a9 = g
	ba = e
	bb = pt
	goto b
Y:
	ps = hn
	pt = h
	goto aY
aZ:
	hn = 1432
	goto Y
Z:
	I = 0
	J = b
	K = p
	L = i
	N = hm
	O = l
	P = j
	Q = f
	R = n
	S = k
	T = c
	U = d
	V = o
	W = g
	X = e
	Y = h
	goto a
m:
	co = 0
	cp = b
	cq = fX
	cr = p
	cs = i
	ct = fp
	cu = l
	cv = j
	cw = f
	cx = n
	cy = w
	cz = c
	cA = d
	cB = o
	cC = g
	cD = e
	cE = h
	goto f
aa:
	co = hj
	cp = b
	cq = hk
	cr = p
	cs = i
	ct = hl
	cu = l
	cv = j
	cw = f
	cx = n
	cy = w
	cz = c
	cA = d
	cB = o
	cC = g
	cD = e
	cE = h
	goto f
a0:
	aU = Z
	aV = b
	aW = bn
	aX = p
	aY = i
	aZ = ea
	a0 = l
	a1 = j
	a2 = f
	a3 = n
	a4 = w
	a5 = pr
	a6 = c
	a7 = d
	a8 = o
	a9 = g
	ba = e
	bb = h
	goto b
cW:
	I = hh
	J = b
	K = p
	L = i
	N = hi
	O = l
	P = j
	Q = f
	R = n
	S = w
	T = c
	U = d
	V = o
	W = g
	X = e
	Y = h
	goto a
a1:
	I = iT
	J = b
	K = p
	L = i
	N = iU
	O = l
	P = j
	Q = f
	R = n
	S = k
	T = iV
	U = d
	V = c
	W = iW
	X = v
	Y = r
	goto a
l:
	iB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iB {
		goto a2
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iC
	if iC != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a2:
	iD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iD {
		goto a3
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iE
	if iE != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a3:
	qW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if qW == 0 {
		goto a4
	}
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[56])))
	qZ = m.Env.PyObject_SetItem(m, l1, qY, j)
	a = m.M
	if 0 <= qZ {
		goto a4
	}
	bN = b
	bO = y
	bP = p
	bQ = i
	bR = 1474
	bS = j
	bT = f
	bU = n
	bV = k
	bW = r
	bX = v
	bY = z
	bZ = d
	goto d
cN:
	iz = m.T0[fI].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if iz != 0 {
		g = iz
		b0 = al
		goto cP
	}
	iA = m.Env.PyErr_Occurred(m)
	a = m.M
	if iA == 0 {
		goto l
	}
	qT = m.G37
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	qV = Fn4642(m, iA, qU)
	a = m.M
	if qV != 0 {
		goto cX
	}
	iT = 0
	iU = 1428
	iV = z
	iW = y
	goto a1
aS:
	*(*int32)(unsafe.Add(a, uint32(fL))) = iy + 1
	fM = fL
	goto aT
cO:
	if iv <= al {
		goto l
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l+16+al<<2)))
	ix = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < ix {
		fM = fK
		goto aT
	}
	iy = ix
	fL = fK
	goto aS
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
a4:
	q0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q0 == 0 {
		goto cY
	}
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[62])))
	q3 = m.Env.PyObject_SetItem(m, l1, q2, f)
	a = m.M
	if !(0 <= q3) {
		bN = b
		bO = y
		bP = p
		bQ = i
		bR = 1476
		bS = j
		bT = f
		bU = n
		bV = k
		bW = r
		bX = v
		bY = z
		bZ = d
		goto d
	}
cY:
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[63])))
	q6 = m.Env.PyObject_SetItem(m, l1, q5, d)
	a = m.M
	if !(0 <= q6) {
		bN = b
		bO = y
		bP = p
		bQ = i
		bR = 1477
		bS = j
		bT = f
		bU = n
		bV = k
		bW = r
		bX = v
		bY = z
		bZ = d
		goto d
	}
	iF = m.G5
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < iG {
		h4 = iF
		h5 = b
		cZ = y
		c0 = p
		c1 = i
		c2 = j
		c3 = f
		c4 = n
		c5 = k
		c6 = r
		c7 = v
		c8 = z
		c9 = d
		goto aL
	}
	iH = m.G5
	*(*int32)(unsafe.Add(a, uint32(iH))) = iG + 1
	h4 = iH
	h5 = b
	cZ = y
	c0 = p
	c1 = i
	c2 = j
	c3 = f
	c4 = n
	c5 = k
	c6 = r
	c7 = v
	c8 = z
	c9 = d
	goto aL
i:
	if b2 != 0 {
		o = b2
		goto aU
	}
	iT = 0
	iU = 1428
	iV = c
	iW = g
	goto a1
cZ:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if iP != 0 {
		goto c0
	}
	iS = iR
c1:
	rh = m.Env.PyLong_FromLong(m, iS+1)
	a = m.M
	b2 = rh
	goto i
cR:
	re = m.G12
	if iN != re {
		goto c2
	}
	u9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	rf = m.Env.PyFloat_FromDouble(m, base.F64_add(u9, float64(1)))
	a = m.M
	b2 = rf
	goto i
cS:
	iP = fN & 2
	iQ = int32(uint32(fN) >> 3)
	if iQ == 1 {
		goto cZ
	}
	if iQ != 2 {
		goto c3
	}
	u7 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	u8 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	qs = u7<<30 | u8
	if iP != 0 {
		goto c4
	}
	qt = qs
c5:
	q9 = m.Env.PyLong_FromLongLong(m, qt+1)
	a = m.M
	b2 = q9
	goto i
c3:
	ra = m.G11
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+48))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = m.T0[rc].(func(*base.Module, int32, int32) int32)(m, c, b1)
	a = m.M
	b2 = rd
	goto i
c4:
	qt = 0 - qs
	goto c5
c2:
	rg = m.Env.PyNumber_Add(m, c, b1)
	a = m.M
	b2 = rg
	goto i
c0:
	iS = 0 - iR
	goto c1
cT:
	rj = m.G11
	if fO != rj {
		goto c6
	}
	rk = m.G11
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+44))
	rm = m.T0[rl].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d8 = rm
a5:
	if d8 != 0 {
		bl = d8
		goto aW
	}
	I = 0
	J = b
	K = p
	L = i
	N = 1429
	O = l
	P = j
	Q = f
	R = n
	S = k
	T = c
	U = d
	V = o
	W = g
	X = v
	Y = r
	goto a
c6:
	rn = m.G12
	if fO == rn {
		ro = m.G12
		rp = *(*int32)(unsafe.Add(a, uint32(ro)+44))
		rq = m.T0[rp].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		d8 = rq
		goto a5
	}
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[64])))
	rt = m.Env.PyObject_Format(m, c, rs)
	a = m.M
	d8 = rt
	goto a5
cU:
	i0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < i0 {
		goto a6
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = i1
	if i1 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a6:
	i2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rw = m.G23
	if i2 == rw {
		goto c7
	}
	rx = m.G18
	if i2 != rx {
		goto c8
	}
c7:
	ry = Fn4940(m, i, bm)
	a = m.M
	e = ry
c9:
	if e != 0 {
		goto da
	}
	pv = 0
	pw = bm
	goto cV
c8:
	rz = m.Env.PyObject_GetItem(m, i, bm)
	a = m.M
	e = rz
	goto c9
da:
	i3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < i3 {
		goto a7
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i4
	if i4 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a7:
	if v == 0 {
		goto ab
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i5 {
		goto ab
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i6
	if i6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	i7 = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[65])))
	fP = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[66])))
	rB = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	dd = m.Env.X_PyDict_GetItem_KnownHash(m, rA, fP, rB)
	a = m.M
	if dd == 0 {
		goto db
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < i8 {
		aF = dd
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = i8 + 1
	aF = dd
a8:
	rF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	rG = m.G32
	if rF == rG {
		goto dc
	}
	de = aF
	b3 = 0
	jf = -2147483647
	jg = da
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
	jh = 0
	h = Fn4603(m, de, jg, jf, jh)
	a = m.M
	if b3 == jh {
		goto ac
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ji {
		goto ac
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jj
	if jj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ac:
	jk = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < jk {
		goto a9
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = jl
	if jl != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
a9:
	b4 = 0
	if h != 0 {
		goto de
	}
	ps = 1430
	pt = r
	goto aY
db:
	i9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i9 == 0 {
		goto df
	}
	rC = m.G8
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = m.Env.PyErr_GivenExceptionMatches(m, i9, rD)
	a = m.M
	if rE == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	ja = Fn4614(m, fP)
	a = m.M
	if ja == 0 {
		goto aX
	}
	aF = ja
	goto a8
dc:
	fQ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < jb {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = jb + 1
dg:
	jc = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < jc {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = jc + 1
dh:
	jd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jd {
		goto ba
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = je
	if je != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ba:
	de = fQ
	b3 = fR
	jf = 2
	jg = b + 40
	goto dd
de:
	if r == 0 {
		goto ad
	}
	jm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jm {
		goto ad
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jn
	if jn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	rH = m.G33
	if h == rH {
		goto bb
	}
	rI = m.G34
	if h == rI {
		goto bb
	}
	rJ = m.G5
	if h != rJ {
		goto di
	}
bb:
	rK = m.G33
	jq = base.B2i32(h == rK)
dj:
	if jq != 0 {
		goto dk
	}
	jr = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[65])))
	fS = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[67])))
	rM = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	df = m.Env.X_PyDict_GetItem_KnownHash(m, rL, fS, rM)
	a = m.M
	if df == 0 {
		goto dl
	}
	js = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < js {
		aG = df
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = js + 1
	aG = df
bc:
	rQ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	rR = m.G32
	if rQ == rR {
		goto dm
	}
	jz = -2147483647
	dg = aG
	b5 = 0
	jA = da
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	jB = 0
	b6 = Fn4603(m, dg, jA, jz, jB)
	a = m.M
	if b5 == jB {
		goto ae
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jC {
		goto ae
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jD
	if jD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ae:
	jE = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < jE {
		goto bd
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = jF
	if jF != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bd:
	fV = 1432
	if b6 == 0 {
		hm = fV
		goto Z
	}
	d9 = 0
	b7 = Fn4912(m, b6, d9, d9)
	a = m.M
	if b7 == d9 {
		j1 = b6
		j2 = d9
		j3 = fV
		goto be
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jG {
		goto bf
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jH
	if jH != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bf:
	fW = 0
	w = Fn4912(m, b7, fW, fW)
	a = m.M
	if w != 0 {
		goto do
	}
	co = fW
	cp = b
	cq = b7
	cr = p
	cs = i
	ct = fV
	cu = l
	cv = j
	cw = f
	cx = n
	cy = k
	cz = c
	cA = d
	cB = o
	cC = g
	cD = e
	cE = h
	goto f
di:
	jo = 0
	jp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if jo <= jp {
		jq = jp
		goto dj
	}
	I = jo
	J = b
	K = p
	L = i
	N = 1431
	O = l
	P = j
	Q = f
	R = n
	S = k
	T = c
	U = d
	V = o
	W = g
	X = e
	Y = h
	goto a
af:
	goto cW
bg:
	ag = g
	db = pn
	dc = po
	aE = pp
	ah = h
	ai = pq
	aj = c
	ak = o
	am = b0
	y = ag
	p = db
	n = dc
	k = aE
	r = ah
	v = ai
	z = aj
	c = ak
	al = am
	goto h
n:
	uV = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[68])))
	uW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o8 = *(*int32)(unsafe.Add(a, uint32(uW)+72))
	if o8 == 0 {
		goto dp
	}
	uX = m.T0[o8].(func(*base.Module, int32, int32) int32)(m, g, o7)
	a = m.M
	av = uX
dq:
	fn = 1437
	if av == 0 {
		fp = fn
		goto m
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < o9 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = o9 + 1
dr:
	pa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pa
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	aB = m.Env.PyObject_VectorcallMethod(m, u0, b+40, int32(-2147483647), pa)
	a = m.M
	pb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < pb {
		goto ag
	}
	hf = pb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hf
	if hf != 0 {
		pd = hf
		goto ds
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	pc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < pc {
		goto ag
	}
	pd = pc
ds:
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = pe
	if pe != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ag:
	if aB == 0 {
		fp = fn
		goto m
	}
	u1 = m.G33
	if aB == u1 {
		goto bh
	}
	u2 = m.G34
	if aB == u2 {
		goto bh
	}
	u3 = m.G5
	if aB != u3 {
		goto dt
	}
bh:
	u4 = m.G33
	ph = base.B2i32(aB == u4)
du:
	pi = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < pi {
		goto bi
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = pj
	if pj != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bi:
	if ph == 0 {
		ag = g
		aE = w
		ah = h
		ai = e
		aj = c
		ak = o
		am = b0
		y = ag
		k = aE
		r = ah
		v = ai
		z = aj
		c = ak
		al = am
		goto h
	}
	hg = 0
	pk = m.Env.PySequence_Contains(m, f, w)
	a = m.M
	if pk < hg {
		hh = hg
		hi = fn
		goto af
	}
	if pk != 0 {
		ag = g
		aE = w
		ah = h
		ai = e
		aj = c
		ak = o
		am = b0
		y = ag
		k = aE
		r = ah
		v = ai
		z = aj
		c = ak
		al = am
		goto h
	}
	pl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if pl <= fo {
		goto bj
	}
	if fo <= pl>>1 {
		goto bj
	}
	pm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < pm {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = pm + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fo + 1
	u5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(u5+fo<<2))) = w
	pn = p
	po = n
	pp = w
	pq = e
	goto bg
bk:
	o5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < o5 {
		goto n
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = o6
	if o6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto n
c:
	aU = bB
	aV = b
	aW = 0
	aX = p
	aY = i
	aZ = bC
	a0 = l
	a1 = j
	a2 = f
	a3 = n
	a4 = k
	a5 = bD
	a6 = c
	a7 = d
	a8 = o
	a9 = g
	ba = e
	bb = h
	goto b
bl:
	j4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < j4 {
		goto bm
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = j5
	if j5 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bm:
	j6 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < j6 {
		goto bn
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = j7
	if j7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
bn:
	j8 = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[65])))
	fY = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[70])))
	sc = *(*int32)(unsafe.Add(a, uint32(fY)+12))
	di = m.Env.X_PyDict_GetItem_KnownHash(m, sb, fY, sc)
	a = m.M
	if di == 0 {
		goto dw
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < j9 {
		an = di
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = j9 + 1
	an = di
bo:
	sg = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[68])))
	sh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(sh)+72))
	if kd == 0 {
		goto dx
	}
	si = m.T0[kd].(func(*base.Module, int32, int32) int32)(m, g, kc)
	a = m.M
	aH = si
dy:
	ed = 1442
	if aH != 0 {
		goto dz
	}
	aU = 0
	aV = b
	aW = an
	aX = p
	aY = i
	aZ = ed
	a0 = l
	a1 = j
	a2 = f
	a3 = n
	a4 = k
	a5 = b4
	a6 = c
	a7 = d
	a8 = o
	a9 = g
	ba = e
	bb = h
	goto b
be:
	co = j1
	cp = b
	cq = j2
	cr = p
	cs = i
	ct = j3
	cu = l
	cv = j
	cw = f
	cx = n
	cy = k
	cz = c
	cA = d
	cB = o
	cC = g
	cD = e
	cE = h
	goto f
dk:
	rZ = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[57])))
	r0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(r0)+72))
	if jV == 0 {
		goto dA
	}
	r1 = m.T0[jV].(func(*base.Module, int32, int32) int32)(m, e, jU)
	a = m.M
	aa = r1
dB:
	dh = 1441
	if aa == 0 {
		hn = dh
		goto Y
	}
	r3 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[71])))
	r4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(r4)+64))
	if jX == 0 {
		goto dC
	}
	r5 = m.G1
	r6 = m.Env.Py_EnterRecursiveCall(m, r5+12836)
	a = m.M
	if r6 != 0 {
		bB = aa
		bC = dh
		bD = b4
		goto c
	}
	jY = m.T0[jX].(func(*base.Module, int32, int32, int32) int32)(m, aa, jW, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jY != 0 {
		ec = jY
		goto bl
	}
	r7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if r7 != 0 {
		bB = aa
		bC = dh
		bD = b4
		goto c
	}
	r8 = m.G1
	r9 = m.G28
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	m.Env.PyErr_SetString(m, sa, r8+47128)
	a = m.M
	bB = aa
	bC = dh
	bD = b4
	goto c
dl:
	jt = m.Env.PyErr_Occurred(m)
	a = m.M
	if jt == 0 {
		goto dD
	}
	rN = m.G8
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = m.Env.PyErr_GivenExceptionMatches(m, jt, rO)
	a = m.M
	if rP == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	ju = Fn4614(m, fS)
	a = m.M
	if ju == 0 {
		goto aZ
	}
	aG = ju
	goto bc
dm:
	fT = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < jv {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = jv + 1
dE:
	jw = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < jw {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = jw + 1
dF:
	jx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jx {
		goto bp
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jy
	if jy != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bp:
	jz = 2
	dg = fT
	b5 = fU
	jA = b + 40
	goto dn
do:
	jI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jI {
		goto bq
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jJ
	if jJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bq:
	if k == 0 {
		goto ah
	}
	jK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jK {
		goto ah
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jL
	if jL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	fX = 0
	jM = m.Env.PyDict_Contains(m, j, w)
	a = m.M
	if !(fX <= jM) {
		fp = 1433
		goto m
	}
	if jM != 1 {
		goto dG
	}
	ea = 1434
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		fp = ea
		goto m
	}
	bn = m.Env.PyDict_New(m)
	a = m.M
	if bn == 0 {
		hj = Z
		hk = fX
		hl = ea
		goto aa
	}
	jN = 0
	rS = m.Env.PyDict_SetItem(m, bn, w, e)
	a = m.M
	if rS < jN {
		pr = jN
		goto a0
	}
	jO = 0
	rT = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[56])))
	rV = m.Env.PyDict_SetItem(m, Z, rU, bn)
	a = m.M
	if rV < jO {
		pr = jO
		goto a0
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jP {
		goto br
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jQ
	if jQ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
br:
	jR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jR <= eb {
		goto bs
	}
	if eb <= jR>>1 {
		goto bs
	}
	jS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jS {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = jS + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eb + 1
	rW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(rW+eb<<2))) = Z
	goto bk
dG:
	jT = 0
	rY = m.Env.PyDict_SetItem(m, j, w, e)
	a = m.M
	if jT <= rY {
		goto n
	}
	hh = jT
	hi = 1436
	goto af
bs:
	rX = m.Env.PyList_Append(m, d, Z)
	a = m.M
	if rX != -1 {
		goto bk
	}
	hj = Z
	hk = 0
	hl = ea
	goto aa
dA:
	r2 = m.Env.PyObject_GetAttr(m, e, jU)
	a = m.M
	aa = r2
	goto dB
dC:
	jZ = 0
	j0 = m.Env.PyObject_Call(m, aa, jW, jZ)
	a = m.M
	if j0 != 0 {
		ec = j0
		goto bl
	}
	j1 = aa
	j2 = jZ
	j3 = dh
	goto be
bt:
	hn = 1442
	goto Y
dw:
	ka = m.Env.PyErr_Occurred(m)
	a = m.M
	if ka == 0 {
		goto dI
	}
	sd = m.G8
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	sf = m.Env.PyErr_GivenExceptionMatches(m, ka, se)
	a = m.M
	if sf == 0 {
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	kb = Fn4614(m, fY)
	a = m.M
	if kb == 0 {
		goto bt
	}
	an = kb
	goto bo
dx:
	sj = m.Env.PyObject_GetAttr(m, g, kc)
	a = m.M
	aH = sj
	goto dy
dz:
	sk = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[72])))
	sl = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(sl)+72))
	if kf == 0 {
		goto dJ
	}
	sm = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, aH, ke)
	a = m.M
	b8 = sm
dK:
	if b8 != 0 {
		goto dL
	}
	ho = 0
	hp = b
	hq = an
	hr = p
	hs = i
	ht = ed
	hu = l
	hv = j
	hw = f
	hx = n
	hy = k
	hz = b4
	hA = c
	hB = d
	hC = o
	hD = g
	hE = e
	hF = h
	hG = aH
	goto aM
dJ:
	sn = m.Env.PyObject_GetAttr(m, aH, ke)
	a = m.M
	b8 = sn
	goto dK
dL:
	kg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kg {
		goto bu
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kh
	if kh != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bu:
	so = *(*int32)(unsafe.Add(a, uint32(an)+4))
	sp = m.G32
	if so == sp {
		goto dM
	}
	dj = an
	km = -2147483647
	kn = da
	b9 = 0
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b9
	ko = 0
	ca = Fn4603(m, dj, kn, km, ko)
	a = m.M
	if b9 == ko {
		goto ai
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kp {
		goto ai
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = kq
	if kq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ai:
	kr = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kr {
		goto bv
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ks
	if ks != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bv:
	kt = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kt {
		goto bw
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = ku
	if ku != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bw:
	if ca == 0 {
		hm = ed
		goto Z
	}
	kv = 0
	sq = m.G5
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+4))
	kw = m.Env.PySequence_Contains(m, ca, sr)
	a = m.M
	if kw < kv {
		bB = kv
		bC = ed
		bD = ca
		goto c
	}
	kx = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kx {
		goto bx
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ky
	if ky != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bx:
	if kw != 1 {
		oX = p
		oY = n
		oZ = e
		goto by
	}
	dk = 0
	A = m.Env.PyList_New(m, dk)
	a = m.M
	if A != 0 {
		goto dO
	}
	kz = 0
	o2 = dk
	o3 = kz
	o4 = kz
dP:
	dH = 0
	dI = o2
	dJ = b
	dK = o3
	dL = p
	dM = i
	dN = 1444
	dO = l
	dP = j
	dQ = f
	dR = n
	dS = k
	dT = dH
	dU = o4
	dV = c
	dW = d
	dX = o
	dY = g
	dZ = e
	d0 = h
	d1 = dH
	d2 = dH
	d3 = dH
	d4 = dH
	goto aO
dM:
	fZ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < ki {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = ki + 1
dQ:
	kj = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < kj {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = kj + 1
dR:
	kk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kk {
		goto bz
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kl
	if kl != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bz:
	dj = fZ
	km = 2
	kn = b + 40
	b9 = f0
	goto dN
o:
	cF = fj
	cG = b
	cH = fk
	cI = p
	cJ = i
	cK = fl
	cL = l
	cM = j
	cN = f
	cO = n
	cP = k
	cQ = A
	cR = c
	cS = d
	cT = o
	cU = g
	cV = e
	cW = h
	cX = 0
	cY = fm
	goto g
bA:
	o0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o0 <= fi {
		goto bB
	}
	if fi <= o0>>1 {
		goto bB
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < o1 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = o1 + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fi + 1
	uT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(uT+fi<<2))) = bh
	pn = fg
	po = fh
	pp = k
	pq = bh
	goto bg
by:
	fg = oX
	fh = oY
	bh = oZ
	goto bA
dO:
	kA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ss = m.G23
	st = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[73])))
	if kA == ss {
		goto dT
	}
	su = m.G18
	if kA != su {
		goto dU
	}
dT:
	sv = Fn4940(m, e, kB)
	a = m.M
	G = sv
dV:
	f1 = 1446
	if G == 0 {
		bB = dk
		bC = f1
		bD = A
		goto c
	}
	kC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	sx = m.G22
	if kC == sx {
		goto dW
	}
	sy = m.G16
	if kC != sy {
		goto dX
	}
dW:
	kD = *(*int32)(unsafe.Add(a, uint32(G)))
	if kD <= 1073741823 {
		goto dY
	}
	ei = 0
	B = G
	dl = 0
aj:
	H = 0
	aI = ei
ak:
	if dl != 0 {
		goto dZ
	}
	sB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	sC = m.G22
	kI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if sB != sC {
		goto d0
	}
	if kI <= aI {
		goto p
	}
	sD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(sD+aI<<2)))
	kJ = *(*int32)(unsafe.Add(a, uint32(f3)))
	if kJ < 1073741824 {
		kL = kJ
		f5 = f3
		goto bC
	}
	f6 = f3
bD:
	ff = aI + 1
	u = f6
d1:
	if H == 0 {
		goto al
	}
	oK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < oK {
		goto al
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = oL
	if oL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
al:
	oM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oM {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = oM + 1
d2:
	oN = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uC
	uD = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	af = m.Env.PyObject_VectorcallMethod(m, uD, b+40, int32(-2147483646), int32(0))
	a = m.M
	oO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oO {
		goto bE
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = oP
	if oP != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bE:
	g9 = 1447
	ha = 0
	if af == ha {
		by = ha
		bz = g9
		bA = u
		goto j
	}
	uE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[76])))
	uF = m.G5
	if dF != uF {
		goto d3
	}
	uG = m.G5
	if af != uG {
		goto q
	}
	dG = 0
r:
	oS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < oS {
		goto bF
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = oT
	if oT != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bF:
	if dG == 0 {
		H = u
		aI = ff
		goto ak
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	hd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uQ <= hd {
		goto d4
	}
	oU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oU {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = oU + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = hd + 1
	uR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(uR+hd<<2))) = u
	H = u
	aI = ff
	goto ak
dU:
	sw = m.Env.PyObject_GetItem(m, e, kB)
	a = m.M
	G = sw
	goto dV
bG:
	if 1073741823 < f2 {
		ei = ef
		B = eg
		dl = eh
		goto aj
	}
	kH = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kH
	if kH != 0 {
		ei = ef
		B = eg
		dl = eh
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ei = ef
	B = eg
	dl = eh
	goto aj
dX:
	ee = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if ee != 0 {
		goto d6
	}
	aU = dk
	aV = b
	aW = G
	aX = p
	aY = i
	aZ = f1
	a0 = l
	a1 = j
	a2 = f
	a3 = n
	a4 = k
	a5 = A
	a6 = c
	a7 = d
	a8 = o
	a9 = g
	ba = e
	bb = h
	goto b
dY:
	kE = kD + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = kE
	kF = 0
	f2 = kE
	ef = kF
	eg = G
	eh = kF
	goto bG
d6:
	sz = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(sz)+112))
	if kG == 0 {
		fj = dk
		fk = G
		fl = f1
		fm = ee
		goto o
	}
	sA = *(*int32)(unsafe.Add(a, uint32(G)))
	f2 = sA
	ef = -1
	eg = ee
	eh = kG
	goto bG
j:
	he = 0
	oV = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < oV {
		fj = he
		fk = by
		fl = bz
		fm = B
		goto o
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = oW
	if oW != 0 {
		fj = he
		fk = by
		fl = bz
		fm = B
		goto o
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	fj = he
	fk = by
	fl = bz
	fm = B
	goto o
d7:
	by = ha
	bz = 1444
	bA = u
	goto j
d8:
	kV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kV {
		goto bH
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kW
	if kW != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bH:
	kX = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[77])))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[78])))
	if kY < 1 {
		goto bI
	}
	sK = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	if sK != 16 {
		goto bI
	}
	kZ = m.G1
	k0 = kY + -1
	*(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[78]))) = k0
	dm = *(*int32)(unsafe.Add(a, uint32(kZ+914436+k0<<2)+uint32(_consts[79])))
	qu = 0
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = qu
	*(*int64)(unsafe.Add(a, uint32(dm))) = qu
	sL = m.Env.PyObject_Init(m, dm, ej)
	a = m.M
	m.Env.PyObject_GC_Track(m, dm)
	a = m.M
	bo = dm
d9:
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = h
	k5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < k5 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = k5 + 1
ea:
	sN = m.G2
	dn = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[80])))
	sP = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[81])))
	sQ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[82])))
	sR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[83])))
	sS = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[84])))
	ao = Fn4890(m, sO, sN+2470, sP, bo, sQ, sR, sS)
	a = m.M
	if ao == 0 {
		do = bo
		goto am
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < k6 {
		goto bJ
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = k7
	if k7 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bJ:
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+60)))
	sU = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+60)) = uint8(sU)
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k8
	if sT == k8 {
		goto eb
	}
	Fn4624(m, ao)
	a = m.M
	bB = f7
	bC = 1450
	bD = ao
	goto c
ec:
	kS = 1446
	kT = 0
	if H != 0 {
		by = kT
		bz = kS
		bA = H
		goto j
	}
	kU = 0
	cF = kU
	cG = b
	cH = kT
	cI = p
	cJ = i
	cK = kS
	cL = l
	cM = j
	cN = f
	cO = n
	cP = k
	cQ = A
	cR = c
	cS = d
	cT = o
	cU = g
	cV = e
	cW = h
	cX = kU
	cY = B
	goto g
p:
	kO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kO {
		goto bK
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kP
	if kP != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bK:
	if H == 0 {
		goto an
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kQ {
		goto an
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kR
	if kR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	f7 = 0
	sH = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[73])))
	sJ = m.Env.PyObject_SetItem(m, e, sI, A)
	a = m.M
	if f7 <= sJ {
		goto d8
	}
	o2 = f7
	o3 = 0
	o4 = A
	goto dP
dZ:
	kM = m.T0[dl].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if kM != 0 {
		ff = aI
		u = kM
		goto d1
	}
	kN = m.Env.PyErr_Occurred(m)
	a = m.M
	if kN == 0 {
		goto p
	}
	sE = m.G37
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = Fn4642(m, kN, sF)
	a = m.M
	if sG == 0 {
		goto ec
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bC:
	*(*int32)(unsafe.Add(a, uint32(f5))) = kL + 1
	f6 = f5
	goto bD
d0:
	if kI <= aI {
		goto p
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(B+16+aI<<2)))
	kK = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < kK {
		f6 = f4
		goto bD
	}
	kL = kK
	f5 = f4
	goto bC
bL:
	I = la
	J = b
	K = p
	L = i
	N = f8
	O = l
	P = j
	Q = f
	R = n
	S = k
	T = c
	U = d
	V = o
	W = g
	X = e
	Y = h
	goto a
eb:
	ek = 0
	sV = m.G5
	sW = Fn4627(m, ao, sV, b+40, ek)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(ao)+60)) = uint8(ek)
	ld = 1450
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aw == ek {
		bB = ek
		bC = ld
		bD = ao
		goto c
	}
	le = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < le {
		goto bM
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = lf
	if lf != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bM:
	sX = m.G33
	if aw == sX {
		goto bN
	}
	sY = m.G34
	if aw == sY {
		goto bN
	}
	sZ = m.G5
	if aw != sZ {
		goto ed
	}
bN:
	s0 = m.G33
	li = base.B2i32(aw == s0)
ee:
	lj = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lj {
		goto bO
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lk
	if lk != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bO:
	if li == 0 {
		goto ef
	}
	ll = 1453
	el = m.Env.PyDict_New(m)
	a = m.M
	if el == 0 {
		hm = ll
		goto Z
	}
	lm = 0
	ln = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[85])))
	s2 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[59])))
	s3 = m.Env.PyDict_SetItem(m, el, s1, s2)
	a = m.M
	if s3 < lm {
		fc = lm
		fd = ll
		fe = el
		goto s
	}
	if n == 0 {
		goto ao
	}
	lo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lo {
		goto ao
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lp
	if lp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	at = el
	bu = p
eg:
	uf = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[68])))
	ug = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(ug)+72))
	if nF == 0 {
		goto eh
	}
	uh = m.T0[nF].(func(*base.Module, int32, int32) int32)(m, g, nE)
	a = m.M
	au = uh
ei:
	gH = 1468
	gI = 0
	if au == gI {
		eI = gH
		goto t
	}
	nG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nG {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = nG + 1
ej:
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nH
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	aA = m.Env.PyObject_VectorcallMethod(m, uk, b+40, int32(-2147483647), nH)
	a = m.M
	nI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nI {
		goto ap
	}
	gJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gJ
	if gJ != 0 {
		nK = gJ
		goto ek
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nJ {
		goto ap
	}
	nK = nJ
ek:
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = nL
	if nL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	if aA == 0 {
		eI = gH
		goto t
	}
	ul = m.G33
	if aA == ul {
		goto bP
	}
	um = m.G34
	if aA == um {
		goto bP
	}
	un = m.G5
	if aA != un {
		goto el
	}
bP:
	uo = m.G33
	nO = base.B2i32(aA == uo)
em:
	nP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < nP {
		goto bQ
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nQ
	if nQ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bQ:
	E = m.Env.PyDict_New(m)
	a = m.M
	if nO == 0 {
		goto en
	}
	gK = 1469
	if E == 0 {
		eI = gK
		goto t
	}
	gL = 0
	up = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[86])))
	ur = m.Env.PyDict_SetItem(m, E, uq, at)
	a = m.M
	if ur < gL {
		gO = gL
		gP = gK
		goto aq
	}
	nR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if nR <= eH {
		goto bR
	}
	if eH <= nR>>1 {
		goto bR
	}
	nS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < nS {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = nS + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eH + 1
	us = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(us+eH<<2))) = E
ep:
	nT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < nT {
		gN = e
		goto bS
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = nU
	if nU == 0 {
		n4 = E
		n5 = e
		goto bT
	}
	gN = e
bS:
	oX = bu
	oY = at
	oZ = gN
	goto by
am:
	f8 = 1450
	k9 = m.G1
	Fn4607(m, k9+34149, f8, k9+1913)
	a = m.M
	la = 0
	lb = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lb {
		goto bL
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = lc
	if lc != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	I = la
	J = b
	K = p
	L = i
	N = f8
	O = l
	P = j
	Q = f
	R = n
	S = k
	T = c
	U = d
	V = o
	W = g
	X = e
	Y = h
	goto a
bI:
	sM = *(*int32)(unsafe.Add(a, uint32(ej)+152))
	k1 = m.T0[sM].(func(*base.Module, int32, int32) int32)(m, ej, 0)
	a = m.M
	if k1 != 0 {
		bo = k1
		goto d9
	}
	k2 = m.G5
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < k3 {
		do = k2
		goto am
	}
	k4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k4))) = k3 + 1
	do = k4
	goto am
bU:
	g8 = 0
	cF = oG
	cG = b
	cH = g8
	cI = oH
	cJ = i
	cK = oI
	cL = l
	cM = j
	cN = f
	cO = n
	cP = k
	cQ = g8
	cR = c
	cS = d
	cT = o
	cU = g
	cV = e
	cW = h
	cX = g8
	cY = oJ
	goto g
s:
	oG = fc
	oH = p
	oI = fd
	oJ = fe
	goto bU
ed:
	lg = 0
	lh = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	if lh < lg {
		fc = lg
		fd = ld
		fe = aw
		goto s
	}
	li = lh
	goto ee
u:
	if bv == 0 {
		goto ar
	}
	oA = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < oA {
		goto ar
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = oB
	if oB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ar:
	if bw == 0 {
		goto as
	}
	oC = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < oC {
		goto as
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = oD
	if oD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
as:
	if bx == 0 {
		goto at
	}
	oE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < oE {
		goto at
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = oF
	if oF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
at:
	dI = e5
	dJ = b
	dK = e6
	dL = p
	dM = i
	dN = e7
	dO = l
	dP = j
	dQ = f
	dR = n
	dS = k
	dT = e8
	dU = ap
	dV = c
	dW = d
	dX = o
	dY = g
	dZ = e
	d0 = h
	d1 = e9
	d2 = ax
	d3 = fa
	d4 = fb
	goto aO
bV:
	oy = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < oy {
		e5 = eU
		e6 = eV
		e7 = eW
		e8 = eX
		bv = eY
		e9 = eZ
		fa = e0
		fb = e1
		bw = e2
		bx = e4
		goto u
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = oz
	if oz != 0 {
		e5 = eU
		e6 = eV
		e7 = eW
		e8 = eX
		bv = eY
		e9 = eZ
		fa = e0
		fb = e1
		bw = e2
		bx = e4
		goto u
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	e5 = eU
	e6 = eV
	e7 = eW
	e8 = eX
	bv = eY
	e9 = eZ
	fa = e0
	fb = e1
	bw = e2
	bx = e4
	goto u
au:
	if eS == 0 {
		e5 = eJ
		e6 = eK
		e7 = eL
		e8 = eM
		bv = eN
		e9 = eO
		fa = eP
		fb = eQ
		bw = eR
		bx = eT
		goto u
	}
	eU = eJ
	eV = eK
	eW = eL
	eX = eM
	eY = eN
	eZ = eO
	e0 = eP
	e1 = eQ
	e2 = eR
	e3 = eS
	e4 = eT
	goto bV
av:
	eJ = 0
	eK = gZ
	eL = g0
	eM = g1
	eN = g2
	eO = g3
	eP = g4
	eQ = g5
	eR = g6
	eS = g7
	eT = bf
	goto au
bW:
	gZ = 0
	g0 = oq
	g1 = or
	g2 = os
	g3 = ot
	g4 = ou
	g5 = ov
	g6 = ow
	g7 = ox
	goto av
bX:
	gY = 0
	oq = 1459
	or = gY
	os = aJ
	ot = gY
	ou = gY
	ov = op
	ow = aK
	ox = aL
	goto bW
bY:
	op = 0
	goto bX
aw:
	eJ = gQ
	eK = gR
	eL = gS
	eM = gT
	eN = gU
	eO = F
	eP = gV
	eQ = gW
	eR = bq
	eS = gX
	eT = bf
	goto au
e:
	gQ = 0
	gR = ch
	gS = ci
	gT = cj
	gU = ck
	gV = cl
	gW = cm
	gX = cn
	goto aw
bZ:
	ch = 0
	ci = oj
	cj = ok
	ck = ol
	cl = om
	cm = on
	cn = oo
	goto e
b0:
	oj = og
	ok = 0
	ol = aq
	om = oh
	on = oi
	oo = as
	goto bZ
b1:
	og = 1460
	oh = 0
	oi = ce
	goto b0
b2:
	ch = oc
	ci = aS
	cj = od
	ck = oe
	cl = dz
	cm = 0
	cn = of
	goto e
b3:
	n7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < n7 {
		goto b4
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = n8
	if n8 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
b4:
	uy = Fn4878(m)
	a = m.M
	if uy != 0 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n6
	n9 = m.G1
	if bs != 0 {
		goto er
	}
	oa = 26280
es:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n9 + oa
	uz = m.G39
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	uB = m.Env.PyErr_Format(m, uA, n9+49410, b+32)
	a = m.M
eq:
	ob = 0
	gQ = bs
	gR = ob
	gS = aS
	gT = s
	gU = C
	gV = ob
	gW = 0
	gX = D
	goto aw
ef:
	em = 0
	ax = m.Env.PySet_New(m, em)
	a = m.M
	if ax == 0 {
		I = em
		J = b
		K = p
		L = i
		N = 1456
		O = l
		P = j
		Q = f
		R = n
		S = k
		T = c
		U = d
		V = o
		W = g
		X = e
		Y = h
		goto a
	}
	lq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s4 = m.G22
	if lq == s4 {
		goto et
	}
	s5 = m.G16
	if lq != s5 {
		goto eu
	}
et:
	lr = 0
	ls = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ls {
		ap = h
		eo = lr
		f9 = lr
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ls + 1
	lt = 0
	ap = h
	eo = lt
	f9 = lt
b5:
	ep = 0
	aJ = ep
	aK = ep
	aL = ep
	aM = f9
	aN = ep
ax:
	if eo != 0 {
		goto ev
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	s8 = m.G22
	lx = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if s7 != s8 {
		goto ew
	}
	if lx <= aM {
		goto v
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(s9+aM<<2)))
	ly = *(*int32)(unsafe.Add(a, uint32(ga)))
	if ly < 1073741824 {
		lA = ly
		gc = ga
		goto b6
	}
	gd = ga
b7:
	es = aM + 1
	bf = gd
ex:
	if aN == 0 {
		goto ay
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < l9 {
		goto ay
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ma
	if ma != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ay:
	mb = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[65])))
	gk = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[87])))
	tu = *(*int32)(unsafe.Add(a, uint32(gk)+12))
	du = m.Env.X_PyDict_GetItem_KnownHash(m, tt, gk, tu)
	a = m.M
	if du == 0 {
		goto ey
	}
	mc = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < mc {
		aP = du
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = mc + 1
	aP = du
b8:
	ty = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	tz = m.G32
	if ty == tz {
		goto ez
	}
	dv = aP
	mj = -2147483647
	mk = da
	cd = 0
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cd
	ml = 0
	ac = Fn4603(m, dv, mk, mj, ml)
	a = m.M
	if cd == ml {
		goto az
	}
	mm = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < mm {
		goto az
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = mn
	if mn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
az:
	mo = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < mo {
		goto b9
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = mp
	if mp != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
b9:
	ce = 0
	if ac == ce {
		op = ce
		goto bX
	}
	mq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	tA = m.G22
	if mq == tA {
		goto eB
	}
	tB = m.G16
	if mq != tB {
		goto eC
	}
eB:
	mr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if mr <= 1073741823 {
		goto eD
	}
	F = ac
	ex = 0
	dw = 0
aA:
	aq = aJ
	ar = aK
	as = aL
	aQ = ex
aB:
	if dw != 0 {
		goto eE
	}
	tE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	tF = m.G22
	mx = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if tE != tF {
		goto eF
	}
	if mx <= aQ {
		goto w
	}
	tG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(tG+aQ<<2)))
	my = *(*int32)(unsafe.Add(a, uint32(gq)))
	if my < 1073741824 {
		mA = my
		gs = gq
		goto ca
	}
	gt = gq
cb:
	ey = aQ + 1
	bq = gt
eG:
	if ar == 0 {
		goto aC
	}
	mG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mG {
		goto aC
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mH
	if mH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aC:
	mI = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[65])))
	gu = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[67])))
	tL = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	dx = m.Env.X_PyDict_GetItem_KnownHash(m, tK, gu, tL)
	a = m.M
	if dx == 0 {
		goto eH
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mJ {
		aR = dx
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = mJ + 1
	aR = dx
cc:
	tP = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	tQ = m.G32
	if tP == tQ {
		goto eI
	}
	dy = aR
	mQ = -2147483647
	mR = da
	cf = 0
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cf
	mS = 0
	ad = Fn4603(m, dy, mR, mQ, mS)
	a = m.M
	if cf == mS {
		goto aD
	}
	mT = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mT {
		goto aD
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = mU
	if mU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aD:
	mV = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < mV {
		goto cd
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = mW
	if mW != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
cd:
	dz = 0
	aS = 1460
	if ad != 0 {
		goto eK
	}
	og = aS
	oh = dz
	oi = 0
	goto b0
eu:
	lu = 1458
	en = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if en == 0 {
		fc = em
		fd = lu
		fe = ax
		goto s
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(en)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(s6)+112))
	if lv != 0 {
		ap = en
		eo = lv
		f9 = -1
		goto b5
	}
	lw = 0
	cF = em
	cG = b
	cH = lw
	cI = p
	cJ = i
	cK = lu
	cL = l
	cM = j
	cN = f
	cO = n
	cP = k
	cQ = en
	cR = c
	cS = d
	cT = o
	cU = g
	cV = e
	cW = h
	cX = lw
	cY = ax
	goto g
eL:
	eG = 0
	eU = eG
	eV = eG
	eW = 1457
	eX = s
	eY = bt
	eZ = F
	e0 = eG
	e1 = eG
	e2 = bq
	e3 = cg
	e4 = bf
	goto bV
v:
	lD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lD {
		goto ce
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lE
	if lE != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ce:
	Fn4564(m, aL)
	a = m.M
	Fn4564(m, aJ)
	a = m.M
	Fn4564(m, aK)
	a = m.M
	Fn4564(m, aN)
	a = m.M
	lF = 1455
	q = m.Env.PySequence_List(m, ax)
	a = m.M
	if q != 0 {
		goto eM
	}
	fc = 0
	fd = lF
	fe = ax
	goto s
ev:
	lB = m.T0[eo].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	if lB != 0 {
		es = aM
		bf = lB
		goto ex
	}
	lC = m.Env.PyErr_Occurred(m)
	a = m.M
	if lC == 0 {
		goto v
	}
	ta = m.G37
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = Fn4642(m, lC, tb)
	a = m.M
	if tc != 0 {
		goto eN
	}
	cb = 0
	eJ = cb
	eK = cb
	eL = 1458
	eM = cb
	eN = aJ
	eO = cb
	eP = cb
	eQ = cb
	eR = aK
	eS = aL
	eT = aN
	goto au
b6:
	*(*int32)(unsafe.Add(a, uint32(gc))) = lA + 1
	gd = gc
	goto b7
ew:
	if lx <= aM {
		goto v
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ap+16+aM<<2)))
	lz = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < lz {
		gd = gb
		goto b7
	}
	lA = lz
	gc = gb
	goto b6
eN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
eM:
	lG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lG {
		goto cf
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lH
	if lH != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cf:
	lI = 0
	td = m.Env.PyList_Sort(m, q)
	a = m.M
	if !(lI <= td) {
		aU = lI
		aV = b
		aW = 0
		aX = p
		aY = i
		aZ = lF
		a0 = l
		a1 = j
		a2 = f
		a3 = n
		a4 = k
		a5 = q
		a6 = c
		a7 = d
		a8 = o
		a9 = g
		ba = e
		bb = h
		goto b
	}
	Fn4564(m, p)
	a = m.M
	te = *(*int32)(unsafe.Add(a, uint32(q)+8))
	be = m.Env.PyDict_New(m)
	a = m.M
	if te == 0 {
		goto eO
	}
	dp = 1464
	ge = 0
	if be == ge {
		l7 = ge
		l8 = dp
		goto cg
	}
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		goto eP
	}
	oG = ge
	oH = q
	oI = dp
	oJ = be
	goto bU
cg:
	I = l7
	J = b
	K = q
	L = i
	N = l8
	O = l
	P = j
	Q = f
	R = n
	S = k
	T = c
	U = d
	V = o
	W = g
	X = e
	Y = h
	goto a
k:
	Fn4564(m, ds)
	a = m.M
	hH = dq
	hI = b
	hJ = dr
	hK = q
	hL = i
	hM = dp
	hN = l
	hO = j
	hP = f
	hQ = n
	hR = k
	hS = ab
	hT = lJ
	hU = c
	hV = d
	hW = o
	hX = g
	hY = e
	hZ = h
	h0 = aO
	h1 = be
	h2 = dt
	goto aN
x:
	Fn4564(m, n)
	a = m.M
	at = be
	bu = q
	goto eg
eO:
	if be != 0 {
		goto x
	}
	l7 = 0
	l8 = 1466
	goto cg
eP:
	lJ = 0
	ab = m.Env.PyList_New(m, lJ)
	a = m.M
	if ab == 0 {
		eq = 0
		dq = eq
		dr = eq
		ds = eq
		dt = eq
		goto k
	}
	lK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lK {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = lK + 1
eQ:
	lL = 0
	gf = lL
	cc = lL
	lM = -1
eR:
	lN = lM + 1
	tf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if tf <= lN {
		goto eS
	}
	tg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(tg+gf)))
	lO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lO {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = lO + 1
eT:
	if cc == 0 {
		goto aE
	}
	lP = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < lP {
		goto aE
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = lQ
	if lQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aE:
	gg = 0
	az = m.Env.PyDict_New(m)
	a = m.M
	if az != 0 {
		goto eU
	}
	dq = gg
	dr = q
	ds = ay
	dt = 0
	goto k
eS:
	lW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lW {
		goto ch
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lX
	if lX != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ch:
	Fn4564(m, cc)
	a = m.M
	lY = 0
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[73])))
	tp = m.Env.PyDict_SetItem(m, aO, to, ab)
	a = m.M
	if lY <= tp {
		goto eV
	}
	gj = 0
	hH = lY
	hI = b
	hJ = gj
	hK = q
	hL = i
	hM = dp
	hN = l
	hO = j
	hP = f
	hQ = n
	hR = k
	hS = ab
	hT = gj
	hU = c
	hV = d
	hW = o
	hX = g
	hY = e
	hZ = h
	h0 = aO
	h1 = be
	h2 = gj
	goto aN
eW:
	dq = gg
	dr = q
	ds = ay
	dt = az
	goto k
eU:
	bp = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bp == 0 {
		dq = gg
		dr = q
		ds = ay
		dt = az
		goto k
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lR {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = lR + 1
eX:
	th = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	*(*int32)(unsafe.Add(a, uint32(th))) = ay
	ti = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[62])))
	tk = m.Env.PyDict_SetItem(m, az, tj, bp)
	a = m.M
	if !(0 <= tk) {
		dq = bp
		dr = q
		ds = ay
		dt = az
		goto k
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lS {
		goto ci
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = lT
	if lT != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ci:
	tl = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	gh = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if tl <= gh {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = gh + 1
	tm = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(tm+gh<<2))) = az
	er = 0
aF:
	if er == 0 {
		gf = gf + 4
		cc = ay
		lM = lN
		goto eR
	}
	goto eW
eY:
	gi = m.Env.PyList_Append(m, ab, az)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lU {
		er = gi
		goto aF
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lV
	if lV != 0 {
		er = gi
		goto aF
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	er = gi
	goto aF
eV:
	lZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lZ {
		goto cj
	}
	l2 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = l2
	if l2 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cj:
	l3 = 0
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[86])))
	ts = m.Env.PyDict_SetItem(m, be, tr, aO)
	a = m.M
	if !(l3 <= ts) {
		l4 = 0
		cF = l3
		cG = b
		cH = l4
		cI = q
		cJ = i
		cK = dp
		cL = l
		cM = j
		cN = f
		cO = n
		cP = k
		cQ = l4
		cR = c
		cS = d
		cT = o
		cU = g
		cV = e
		cW = h
		cX = aO
		cY = be
		goto g
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < l5 {
		goto x
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = l6
	if l6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto x
ey:
	md = m.Env.PyErr_Occurred(m)
	a = m.M
	if md == 0 {
		goto eZ
	}
	tv = m.G8
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = m.Env.PyErr_GivenExceptionMatches(m, md, tw)
	a = m.M
	if tx == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eZ:
	me = Fn4614(m, gk)
	a = m.M
	if me == 0 {
		goto bY
	}
	aP = me
	goto b8
ez:
	gl = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	mf = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < mf {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = mf + 1
e0:
	mg = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < mg {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = mg + 1
e1:
	mh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < mh {
		goto ck
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mi
	if mi != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ck:
	dv = gl
	mj = 2
	mk = b + 40
	cd = gm
	goto eA
cl:
	if 1073741823 < gp {
		F = eu
		ex = ev
		dw = ew
		goto aA
	}
	mw = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mw
	if mw != 0 {
		F = eu
		ex = ev
		dw = ew
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	F = eu
	ex = ev
	dw = ew
	goto aA
eC:
	et = m.Env.PyObject_GetIter(m, ac)
	a = m.M
	if et != 0 {
		goto e2
	}
	gn = 0
	gZ = ac
	g0 = 1459
	g1 = gn
	g2 = aJ
	g3 = gn
	g4 = gn
	g5 = ce
	g6 = aK
	g7 = aL
	goto av
eD:
	ms = mr + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ms
	mt = 0
	gp = ms
	eu = ac
	ev = mt
	ew = mt
	goto cl
e2:
	tC = *(*int32)(unsafe.Add(a, uint32(et)+4))
	mu = *(*int32)(unsafe.Add(a, uint32(tC)+112))
	if mu == 0 {
		mv = 0
		gZ = ac
		g0 = 1459
		g1 = mv
		g2 = aJ
		g3 = et
		g4 = mv
		g5 = ce
		g6 = aK
		g7 = aL
		goto av
	}
	tD = *(*int32)(unsafe.Add(a, uint32(ac)))
	gp = tD
	eu = et
	ev = -1
	ew = mu
	goto cl
w:
	mE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mE {
		aJ = aq
		aK = ar
		aL = as
		aM = es
		aN = bf
		goto ax
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mF
	if mF != 0 {
		aJ = aq
		aK = ar
		aL = as
		aM = es
		aN = bf
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aJ = aq
	aK = ar
	aL = as
	aM = es
	aN = bf
	goto ax
eE:
	mB = m.T0[dw].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if mB != 0 {
		ey = aQ
		bq = mB
		goto eG
	}
	mC = m.Env.PyErr_Occurred(m)
	a = m.M
	if mC == 0 {
		goto w
	}
	tH = m.G37
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	tJ = Fn4642(m, mC, tI)
	a = m.M
	if tJ != 0 {
		goto e3
	}
	mD = 0
	oq = 1459
	or = mD
	os = aq
	ot = F
	ou = mD
	ov = ce
	ow = ar
	ox = as
	goto bW
ca:
	*(*int32)(unsafe.Add(a, uint32(gs))) = mA + 1
	gt = gs
	goto cb
eF:
	if mx <= aQ {
		goto w
	}
	gr = *(*int32)(unsafe.Add(a, uint32(F+16+aQ<<2)))
	mz = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < mz {
		gt = gr
		goto cb
	}
	mA = mz
	gs = gr
	goto ca
e3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
eH:
	mK = m.Env.PyErr_Occurred(m)
	a = m.M
	if mK == 0 {
		goto e4
	}
	tM = m.G8
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	tO = m.Env.PyErr_GivenExceptionMatches(m, mK, tN)
	a = m.M
	if tO == 0 {
		goto b1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e4:
	mL = Fn4614(m, gu)
	a = m.M
	if mL == 0 {
		goto b1
	}
	aR = mL
	goto cc
eI:
	gv = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	mM = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < mM {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = mM + 1
e5:
	mN = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < mN {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = mN + 1
e6:
	mO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mO {
		goto cm
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mP
	if mP != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cm:
	dy = gv
	mQ = 2
	mR = b + 40
	cf = gw
	goto eJ
eK:
	mX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	tR = m.G22
	if mX == tR {
		goto e7
	}
	tS = m.G16
	if mX != tS {
		goto e8
	}
e7:
	mY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if mY <= 1073741823 {
		goto e9
	}
	s = ad
	eD = 0
	dA = 0
aG:
	C = aq
	br = eD
	D = as
fa:
	if dA != 0 {
		goto fb
	}
	tV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	tW = m.G22
	m4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if tV != tW {
		goto fc
	}
	if m4 <= br {
		goto y
	}
	tX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(tX+br<<2)))
	m5 = *(*int32)(unsafe.Add(a, uint32(gy)))
	if m5 < 1073741824 {
		m7 = m5
		gA = gy
		goto cn
	}
	gB = gy
co:
	t = gB
	nc = br + 1
fd:
	nd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	t1 = m.G16
	if nd == t1 {
		goto fe
	}
	t2 = m.G22
	if nd != t2 {
		goto ff
	}
	ne = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ne != 2 {
		dB = ne
		goto cp
	}
	nf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(nf)))
	ng = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < ng {
		nh = nf
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = ng + 1
	t3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	nh = t3
fg:
	gC = *(*int32)(unsafe.Add(a, uint32(nh)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(gC)))
	if ni <= 1073741823 {
		no = eE
		gF = gC
		np = ni
		goto cq
	}
	dC = eE
	dD = gC
cr:
	nq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nq {
		bt = dC
		cg = dD
		goto z
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nr
	if nr == 0 {
		nx = dC
		ny = t
		nz = dD
		goto cs
	}
	bt = dC
	cg = dD
z:
	if C == 0 {
		goto aH
	}
	nA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nA {
		goto aH
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = nB
	if nB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aH:
	if D == 0 {
		goto aI
	}
	nC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nC {
		goto aI
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = nD
	if nD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aI:
	ue = m.Env.PySet_Add(m, ax, bt)
	a = m.M
	if ue == 0 {
		C = bt
		br = nc
		D = cg
		goto fa
	}
	goto eL
ct:
	if 1073741823 < gx {
		s = eA
		eD = eB
		dA = eC
		goto aG
	}
	m3 = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = m3
	if m3 != 0 {
		s = eA
		eD = eB
		dA = eC
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	s = eA
	eD = eB
	dA = eC
	goto aG
e8:
	ez = m.Env.PyObject_GetIter(m, ad)
	a = m.M
	if ez != 0 {
		goto fh
	}
	m1 = 0
	ch = ad
	ci = aS
	cj = m1
	ck = aq
	cl = dz
	cm = m1
	cn = as
	goto e
e9:
	mZ = mY + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = mZ
	m0 = 0
	gx = mZ
	eA = ad
	eB = m0
	eC = m0
	goto ct
fh:
	tT = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(tT)+112))
	if m2 == 0 {
		oc = ad
		od = ez
		oe = aq
		of = as
		goto b2
	}
	tU = *(*int32)(unsafe.Add(a, uint32(ad)))
	gx = tU
	eA = ez
	eB = -1
	eC = m2
	goto ct
y:
	na = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < na {
		aq = C
		ar = bq
		as = D
		aQ = ey
		goto aB
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nb
	if nb != 0 {
		aq = C
		ar = bq
		as = D
		aQ = ey
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	aq = C
	ar = bq
	as = D
	aQ = ey
	goto aB
fb:
	m8 = m.T0[dA].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if m8 != 0 {
		t = m8
		nc = br
		goto fd
	}
	m9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m9 == 0 {
		goto y
	}
	tY = m.G37
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	t0 = Fn4642(m, m9, tZ)
	a = m.M
	if t0 != 0 {
		goto fi
	}
	oj = aS
	ok = s
	ol = C
	om = dz
	on = 0
	oo = D
	goto bZ
cn:
	*(*int32)(unsafe.Add(a, uint32(gA))) = m7 + 1
	gB = gA
	goto co
fc:
	if m4 <= br {
		goto y
	}
	gz = *(*int32)(unsafe.Add(a, uint32(s+16+br<<2)))
	m6 = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < m6 {
		gB = gz
		goto co
	}
	m7 = m6
	gA = gz
	goto cn
fi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
cs:
	m.Env.X_Py_Dealloc(m, ny)
	a = m.M
	bt = nx
	cg = nz
	goto z
ff:
	ae = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if ae == 0 {
		oc = t
		od = s
		oe = C
		of = D
		goto b2
	}
	ns = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ns {
		goto cu
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nt
	if nt != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cu:
	ub = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(ub)+112))
	bs = m.T0[gG].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	if bs != 0 {
		goto fj
	}
	n6 = 0
	goto b3
cq:
	*(*int32)(unsafe.Add(a, uint32(gF))) = np + 1
	dC = no
	dD = gF
	goto cr
fk:
	eF = *(*int32)(unsafe.Add(a, uint32(t)+16))
	nm = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < nm {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = nm + 1
fl:
	gE = *(*int32)(unsafe.Add(a, uint32(t)+20))
	nn = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741824 <= nn {
		dC = eF
		dD = gE
		goto cr
	}
	no = eF
	gF = gE
	np = nn
	goto cq
cp:
	if dB < 3 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	t4 = m.G1
	t5 = m.G39
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	t7 = m.Env.PyErr_Format(m, t6, t4+98481, b)
	a = m.M
	ch = t
	ci = aS
	cj = s
	ck = C
	cl = dz
	cm = 0
	cn = D
	goto e
fe:
	nj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if nj == 2 {
		goto fk
	}
	dB = nj
	goto cp
fm:
	gD = 0
	if !(gD <= dB) {
		ch = t
		ci = aS
		cj = s
		ck = C
		cl = 0
		cm = gD
		cn = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dB
	nk = m.G1
	if dB == 1 {
		goto fn
	}
	nl = 26280
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nk + nl
	t8 = m.G39
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = m.Env.PyErr_Format(m, t9, nk+49410, b+16)
	a = m.M
	ch = t
	ci = aS
	cj = s
	ck = C
	cl = 0
	cm = gD
	cn = D
	goto e
fn:
	nl = 99017
	goto fo
fj:
	dE = m.T0[gG].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	if dE == 0 {
		n6 = 1
		goto b3
	}
	nu = 0
	uc = m.T0[gG].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	ud = Fn4881(m, uc, 2)
	a = m.M
	if !(nu <= ud) {
		gQ = bs
		gR = nu
		gS = aS
		gT = s
		gU = C
		gV = dE
		gW = ae
		gX = D
		goto aw
	}
	nv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < nv {
		bt = bs
		cg = dE
		goto z
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = nw
	if nw != 0 {
		bt = bs
		cg = dE
		goto z
	}
	nx = bs
	ny = ae
	nz = dE
	goto cs
eh:
	ui = m.Env.PyObject_GetAttr(m, g, nE)
	a = m.M
	au = ui
	goto ei
t:
	I = gI
	J = b
	K = bu
	L = i
	N = eI
	O = l
	P = j
	Q = f
	R = at
	S = k
	T = c
	U = d
	V = o
	W = g
	X = e
	Y = h
	goto a
el:
	nM = 0
	nN = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if nM <= nN {
		nO = nN
		goto em
	}
	aU = 0
	aV = b
	aW = nM
	aX = bu
	aY = i
	aZ = gH
	a0 = l
	a1 = j
	a2 = f
	a3 = at
	a4 = k
	a5 = aA
	a6 = c
	a7 = d
	a8 = o
	a9 = g
	ba = e
	bb = h
	goto b
aq:
	aU = gO
	aV = b
	aW = 0
	aX = bu
	aY = i
	aZ = gP
	a0 = l
	a1 = j
	a2 = f
	a3 = at
	a4 = k
	a5 = E
	a6 = c
	a7 = d
	a8 = o
	a9 = g
	ba = e
	bb = h
	goto b
cv:
	fg = bu
	fh = at
	bh = E
	goto bA
bT:
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
	gN = n5
	goto bS
en:
	gM = 1471
	if E == 0 {
		eI = gM
		goto t
	}
	bg = m.Env.PyList_New(m, int32(2))
	a = m.M
	if bg == 0 {
		gO = gI
		gP = gM
		goto aq
	}
	nV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < nV {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = nV + 1
fp:
	nW = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(nW))) = at
	nX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nX {
		nY = nW
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = nX + 1
	uu = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	nY = uu
fq:
	*(*int32)(unsafe.Add(a, uint32(nY)+4)) = e
	nZ = 0
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[73])))
	ux = m.Env.PyDict_SetItem(m, E, uw, bg)
	a = m.M
	if nZ <= ux {
		goto fr
	}
	ho = nZ
	hp = b
	hq = 0
	hr = bu
	hs = i
	ht = gM
	hu = l
	hv = j
	hw = f
	hx = at
	hy = k
	hz = E
	hA = c
	hB = d
	hC = o
	hD = g
	hE = e
	hF = h
	hG = bg
	goto aM
bR:
	ut = m.Env.PyList_Append(m, d, E)
	a = m.M
	if ut == -1 {
		gO = gL
		gP = gK
		goto aq
	}
	goto ep
fr:
	n0 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < n0 {
		goto cw
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = n1
	if n1 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cw:
	n2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n2 {
		goto cv
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n3
	if n3 != 0 {
		goto cv
	}
	n4 = e
	n5 = E
	goto bT
er:
	oa = 99017
	goto es
fs:
	uP = m.Env.PyUnicode_Equal(m, af, dF)
	a = m.M
	dG = base.B2i32(uP == 0)
	goto r
q:
	aT = m.Env.PyObject_RichCompare(m, af, dF, int32(3))
	a = m.M
	if aT != 0 {
		goto ft
	}
	by = af
	bz = g9
	bA = u
	goto j
d3:
	hb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	uH = m.G12
	if hb == uH {
		goto q
	}
	uI = m.G11
	if hb != uI {
		goto fu
	}
	if af != dF {
		goto q
	}
	dG = 0
	goto r
fu:
	uJ = m.G15
	if hb != uJ {
		goto q
	}
	if af != dF {
		goto fs
	}
	dG = 0
	goto r
ft:
	uK = m.G33
	if aT == uK {
		goto cx
	}
	uL = m.G34
	if aT == uL {
		goto cx
	}
	uM = m.G5
	if aT != uM {
		goto fv
	}
cx:
	uN = m.G33
	hc = base.B2i32(aT == uN)
fw:
	oQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < oQ {
		goto cy
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oR
	if oR != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cy:
	if 0 <= hc {
		dG = hc
		goto r
	}
	by = af
	bz = g9
	bA = u
	goto j
fv:
	uO = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	hc = uO
	goto fw
d4:
	uS = m.Env.PyList_Append(m, A, u)
	a = m.M
	if uS == 0 {
		H = u
		aI = ff
		goto ak
	}
	goto d7
bB:
	uU = m.Env.PyList_Append(m, d, bh)
	a = m.M
	if uU != -1 {
		ag = g
		db = fg
		dc = fh
		ah = h
		ai = bh
		aj = c
		ak = o
		am = b0
		y = ag
		p = db
		n = dc
		r = ah
		v = ai
		z = aj
		c = ak
		al = am
		goto h
	}
	I = 0
	J = b
	K = fg
	L = i
	N = 1472
	O = l
	P = j
	Q = f
	R = fh
	S = k
	T = c
	U = d
	V = o
	W = g
	X = bh
	Y = h
	goto a
dp:
	uY = m.Env.PyObject_GetAttr(m, g, o7)
	a = m.M
	av = uY
	goto dq
dt:
	pf = 0
	pg = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	if pg < pf {
		hj = aB
		hk = pf
		hl = fn
		goto aa
	}
	ph = pg
	goto du
bj:
	u6 = m.Env.PyList_Append(m, f, w)
	a = m.M
	if u6 != -1 {
		ag = g
		aE = w
		ah = h
		ai = e
		aj = c
		ak = o
		am = b0
		y = ag
		k = aE
		r = ah
		v = ai
		z = aj
		c = ak
		al = am
		goto h
	}
	hh = hg
	hi = 1438
	goto af
}
func Fn8751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var rg, b, rh, il, im, ri, rj, rk, rl, in, rm, io, fg, ip, aD, iq int32
	var rn, ro, aE, fh, rp, aF, ir, rq, rr, Y, is, it, fi, iu, fj, iv int32
	var rs, bI, aG, rt, fk, aH, ru, iw, fl, ix, fm, iy, rv, Z, o, p int32
	var iz, fn, iA, rw, iB, rx, ry, rz, rA, rB, iC, bJ, iD, iE, iF, fo int32
	var rC, aI, iG, rD, rE, cC, iH, iI, do, dp, iJ, dq, iK, iL, iM, iN int32
	var iO, dr, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, ds, i1 int32
	var i2, i3, i4, i5, rF, e, i6, c, fp, fq, rG, fr, cD, i7, dt, fs int32
	var rH, rI, rJ, i8, i9, rK, rL, u, ja, jb, du, jc, rM, rN, jd, je int32
	var jf, dv, cE, rO, jg, bK, rP, dw, ft, dx, dy, jh, v, cF, dz, ji int32
	var aa, ab, aJ, rQ, rR, jj, rS, fu, jk, fv, jl, fw, jm, fx, jn, jo int32
	var rT, rU, rV, fy, jp, jq, rW, rX, rY, rZ, jr, js, jt, ju, aK, r0 int32
	var r1, ac, r2, r3, fz, fA, jv, jw, jx, jy, cG, jz, fB, jA, dA, jB int32
	var jC, jD, jE, r4, r5, dB, jF, jG, jH, aL, fC, cH, fD, jI, jJ, jK int32
	var jL, r6, r7, i, jM, r8, r9, jN, jO, jP, dC, sa, jQ, aM, w, fE int32
	var dD, g, dE, q, dF, aN, U, sb, sc, jR, sd, fF, jS, fG, jT, fH int32
	var jU, fI, jV, jW, se, sf, sg, bL, jX, jY, jZ, fJ, sh, si, dG, j0 int32
	var j1, K, dH, j2, sj, sk, j3, j4, j5, ad, dI, aO, sl, j6, fK, dJ int32
	var r, j7, bM, aP, bN, sm, sn, j8, so, fL, j9, fM, ka, kb, fN, fO int32
	var kc, kd, sp, sq, sr, fP, ke, kf, fQ, kg, l, kh, ss, st, ki, kj int32
	var dK, kk, su, kl, fR, km, kn, cI, sv, sw, sx, sy, fS, ko, kp, sz int32
	var sA, sB, dL, kq, fT, kr, ks, kt, fU, cJ, cK, ku, kv, A, kw, kx int32
	var sC, fV, aQ, cL, ky, sD, sE, kz, kA, kB, kC, kD, aR, bO, sF, dM int32
	var kE, kF, kG, sG, kH, kI, sH, sI, sJ, dN, kJ, kK, kL, kM, aS, aT int32
	var aU, aV, aW, aX, aY, H, cM, kN, kO, fW, kP, kQ, kR, aZ, kS, kT int32
	var kU, sK, sL, cN, cO, kV, kW, fX, fY, kX, kY, a0, ae, dO, dP, dQ int32
	var kZ, k0, k1, k2, k3, k4, k5, k6, sM, sN, dR, k7, k8, k9, a1, fZ int32
	var cP, la, lb, lc, ld, le, sO, sP, bP, f0, lf, lg, lh, sQ, sR, sS int32
	var sT, sU, sV, sW, sX, li, lj, sY, bQ, cQ, lk, ll, f1, f2, lm, ln int32
	var lo, f3, lp, lq, lr, ls, lt, lu, lv, n, lw, lx, sZ, s0, ly, lz int32
	var dS, lA, s1, lB, f4, lC, lD, cR, s2, s3, s4, s5, f5, lE, lF, s6 int32
	var s7, s8, dT, lG, f6, lH, lI, lJ, f7, cS, cT, lK, lL, B, lM, lN int32
	var s9, f8, a2, cU, lO, ta, tb, lP, lQ, lR, lS, lT, L, N, lU, lV int32
	var lW, lX, lY, V, f9, lZ, l3, tc, ga, td, gb, l4, l5, dU, gc, l6 int32
	var d, gd, te, ge, cV, l7, dV, gf, tf, tg, th, l8, l9, ti, tj, x int32
	var ma, mb, dW, mc, tk, tl, md, me, mf, dX, tm, mg, tn, dY, gg, dZ int32
	var d0, mh, C, cW, d1, mi, af, ag, a3, to, tp, mj, tq, gh, mk, gi int32
	var ml, mm, gj, gk, mn, mo, tr, ts, tt, mp, mq, mr, tu, tv, tw, tx int32
	var ms, mt, mu, mv, a4, ty, tz, ah, tA, tB, gl, gm, mw, mx, my, mz int32
	var cX, mA, gn, mB, d2, mC, mD, mE, mF, tC, tD, d3, mG, mH, mI, a5 int32
	var gp, cY, W, mJ, mK, mL, mM, tE, tF, h, mN, tG, tH, mO, mP, mQ int32
	var d4, tI, mR, gq, s, d5, mS, f, d6, y, d7, d8, a6, X, O, tJ int32
	var tK, mT, tL, gr, mU, gs, mV, mW, gt, gu, mX, mY, tM, tN, tO, mZ int32
	var m0, m1, gv, tP, tQ, d9, m2, m3, ea, eb, m4, tR, tS, m5, m6, m7 int32
	var ec, ai, tT, m8, t, gw, ed, gx, bR, bS, bT, a7, tU, tV, m9, tW int32
	var gy, na, gz, nb, gA, nc, gB, nd, ne, tX, tY, tZ, ee, nf, ng, nh int32
	var k, ni, nj, t0, t1, nk, nl, ef, nm, t2, gC, eg, nn, t3, no, gD int32
	var np, nq, cZ, t4, t5, t6, t7, gE, nr, ns, t8, t9, ua, eh, nt, ei int32
	var nu, gF, nv, nw, gG, nx, ny, c0, c1, c2, nz, nA, z, nB, nC, ub int32
	var uc, ej, bU, nD, ud, bV, ue, c3, nE, uf, ug, nF, nG, nH, nI, nJ int32
	var nK, bW, a8, bX, uh, c4, gH, gI, gJ, nL, nM, ui, uj, uk, ul, um int32
	var ek, gK, nN, nO, nP, nQ, aj, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var c5, D, nR, nS, nT, un, uo, c6, c7, nU, nV, gL, gM, nW, nX, el int32
	var a9, ak, em, I, nY, nZ, n0, n1, b7, n2, n3, gN, n4, n5, n6, al int32
	var n7, n8, n9, oa, up, uq, c8, c9, ob, oc, gO, gP, od, oe, ba, am int32
	var en, eo, ep, of, og, oh, oi, oj, ok, ol, om, ur, us, eq, on, oo int32
	var op, bb, gQ, da, er, oq, or, os, ot, ou, ut, uu, b8, gR, ov, ow int32
	var ox, uv, uw, ux, uy, uz, uA, uB, uC, oy, oz, uD, b9, ca, db, oA int32
	var oB, gS, gT, gU, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN int32
	var oO, j, oP, oQ, uE, uF, oR, oS, es, oT, uG, oU, gV, oV, oW, dc int32
	var uH, uI, uJ, uK, gW, oX, oY, uL, uM, uN, et, oZ, gX, o0, gY, o1 int32
	var o2, dd, de, o3, o4, E, o5, o6, uO, gZ, cb, df, o7, uP, uQ, o8 int32
	var o9, pa, pb, pc, F, J, pd, pe, pf, pg, ph, uR, uS, dg, dh, pi int32
	var pj, g0, g1, pk, pl, eu, an, ev, bc, g2, pm, pn, po, pp, g3, g4 int32
	var P, pq, pr, ps, uT, g5, uU, g6, pt, pu, ew, g7, pv, pw, px, py int32
	var pz, pA, pB, pC, pD, pE, uV, pF, pG, uW, uX, uY, pH, pI, pJ, pK int32
	var di, dj, pL, g8, g9, ha, hb, cc, ex, ey, ez, eA, eB, pM, pN, pO int32
	var pP, dk, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3 int32
	var bd, p4, p5, p6, p7, p8, p9, qa, qb, uZ, qc, qd, u0, u1, u2, eC int32
	var qe, qf, qg, qh, eD, eE, eF, eG, hc, hd, he, dl, hf, hg, qi, qj int32
	var hh, hi, dm, hj, hk, hl, qk, ql, qm, hm, hn, ho, hp, hq, hr, hs int32
	var ht, cd, qn, dn, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy int32
	var qz, hL, G, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, qA, qB, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, qC int32
	var qD, bs, eW, bt, eX, eY, eZ, e0, bu, e1, e2, e3, e4, bv, bw, qE int32
	var qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, e5, hM, hN, hO int32
	var hP, hQ, Q, R, S, T, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, qR, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, qS, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, qT, qU, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6 int32
	var q7, q8, q9, ra, rb, bG, bH int32
	var u3, u4, u5 float64
	var u6, u7, rc, rd, u8, u9, re, rf int64
	_, _, _, _, _, _, _, _, _, _, _, _ = sy, sB, sJ, s5, s8, t7, ua, um, uK, uN, uY, u2
	rg = m.G0
	b = rg - 208
	m.G0 = b
	rh = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[88])))
	if l0 == il {
		goto cv
	}
	im = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ri = m.G11
	if im != ri {
		goto cw
	}
	rj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if rj&-6 != 8 {
		goto aC
	}
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fg = base.B2i32(rk == 1)
aD:
	if fg == 0 {
		goto aC
	}
cv:
	ip = 0
	aD = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if aD != 0 {
		goto cx
	}
	iq = 0
	Q = iq
	R = iq
	S = 485
	T = ip
a:
	hR = Q
	hS = R
	hT = S
	hU = T
	hV = 0
aE:
	hW = hR
	hX = hS
	hY = hT
	hZ = hU
	h0 = hV
	h1 = 0
aF:
	qR = 0
	h2 = hW
	h3 = hX
	h4 = hY
	h5 = hZ
	h6 = h0
	h7 = qR
	h8 = h1
	h9 = qR
aG:
	ia = b
	ib = h2
	ic = h3
	id = h4
	ie = h5
	ig = h6
	ih = h7
	ii = h8
	ij = h9
	ik = 0
aH:
	qS = m.G1
	Fn8617(m, qS+7579, id, qS+2566)
	a = m.M
	cs = ia
	ct = 0
	cu = ib
	cv = ic
	cw = ie
	cx = ig
	cy = ih
	cz = ii
	cA = ij
	cB = ik
j:
	if cv == 0 {
		bx = cs
		by = ct
		bz = cu
		bA = cw
		bB = cx
		bC = cy
		bD = cz
		bE = cA
		bF = cB
		goto A
	}
	e6 = cs
	e7 = ct
	e8 = cu
	e9 = cv
	fa = cw
	fb = cx
	fc = cy
	fd = cz
	fe = cA
	ff = cB
cy:
	qT = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < qT {
		bx = e6
		by = e7
		bz = e8
		bA = fa
		bB = fb
		bC = fc
		bD = fd
		bE = fe
		bF = ff
		goto A
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = qU
	if qU != 0 {
		bx = e6
		by = e7
		bz = e8
		bA = fa
		bB = fb
		bC = fc
		bD = fd
		bE = fe
		bF = ff
		goto A
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	bx = e6
	by = e7
	bz = e8
	bA = fa
	bB = fb
	bC = fc
	bD = fd
	bE = fe
	bF = ff
A:
	if bz == 0 {
		goto B
	}
	qV = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < qV {
		goto B
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = qW
	if qW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
B:
	if bA == 0 {
		goto C
	}
	qX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qX {
		goto C
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qY
	if qY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
C:
	if bB == 0 {
		goto D
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < qZ {
		goto D
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = q0
	if q0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
D:
	if bD == 0 {
		goto E
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < q1 {
		goto E
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = q2
	if q2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
E:
	if bC == 0 {
		goto F
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < q3 {
		goto F
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = q4
	if q4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
F:
	if bE == 0 {
		goto G
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < q5 {
		goto G
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = q6
	if q6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
G:
	if bF == 0 {
		bG = bx
		bH = by
		goto b
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < q7 {
		bG = bx
		bH = by
		goto b
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = q8
	if q8 != 0 {
		bG = bx
		bH = by
		goto b
	}
	q9 = bx
	ra = by
	rb = bF
cz:
	m.Env.X_Py_Dealloc(m, rb)
	a = m.M
	bG = q9
	bH = ra
b:
	m.G0 = bG + 208
	return bH
H:
	Q = hO
	R = hP
	S = hQ
	T = 0
	goto a
I:
	hO = 0
	hP = hM
	hQ = hN
	goto H
aI:
	e5 = 0
	e6 = b
	e7 = qP
	e8 = aE
	e9 = aD
	fa = Y
	fb = qQ
	fc = e5
	fd = e5
	fe = e5
	ff = e5
	goto cy
aC:
	bI = b + 196
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	rt = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	fk = rt
cA:
	aH = *(*int32)(unsafe.Add(a, uint32(fk)))
	if aH == 0 {
		goto cB
	}
	ru = m.G5
	if aH != ru {
		goto cC
	}
cB:
	iw = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	if iw != 0 {
		fk = iw
		goto cA
	}
	fl = 0
	Z = fl
	o = fl
	p = fl
cD:
	iz = m.Env.PyObject_Size(m, l1)
	a = m.M
	if iz != -1 {
		goto cE
	}
	fn = 0
	iA = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if iA == fn {
		iB = fn
		goto cF
	}
	rw = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	iB = rw
cF:
	rx = m.G4
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = m.G26
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	rB = Fn8652(m, iB, rA, ry)
	a = m.M
	if rB != 0 {
		goto cG
	}
	do = 492
	dp = fn
J:
	iJ = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	dq = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = Z
	if dq == 0 {
		goto K
	}
	iK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < iK {
		goto K
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = iL
	if iL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
K:
	if o == 0 {
		goto L
	}
	iM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iM {
		goto L
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iN
	if iN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	if p != 0 {
		goto cH
	}
M:
	G = 0
	ao = G
	ap = G
	aq = G
	ar = G
	as = do
	at = dp
	au = G
	av = G
	aw = 0
	ax = G
	ay = G
	az = G
	aA = G
	aB = G
	aC = G
c:
	if at == 0 {
		ce = ao
		cf = ap
		cg = aq
		ch = ar
		ci = as
		cj = au
		ck = av
		cl = aw
		cm = ax
		cn = ay
		co = az
		cp = aA
		cq = aB
		cr = aC
		goto k
	}
	eH = ao
	eI = ap
	eJ = aq
	eK = ar
	eL = as
	eM = at
	eN = au
	eO = av
	eP = aw
	eQ = ax
	eR = ay
	eS = az
	eT = aA
	eU = aB
	eV = aC
cI:
	qA = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < qA {
		ce = eH
		cf = eI
		cg = eJ
		ch = eK
		ci = eL
		cj = eN
		ck = eO
		cl = eP
		cm = eQ
		cn = eR
		co = eS
		cp = eT
		cq = eU
		cr = eV
		goto k
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = qB
	if qB != 0 {
		ce = eH
		cf = eI
		cg = eJ
		ch = eK
		ci = eL
		cj = eN
		ck = eO
		cl = eP
		cm = eQ
		cn = eR
		co = eS
		cp = eT
		cq = eU
		cr = eV
		goto k
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
	ce = eH
	cf = eI
	cg = eJ
	ch = eK
	ci = eL
	cj = eN
	ck = eO
	cl = eP
	cm = eQ
	cn = eR
	co = eS
	cp = eT
	cq = eU
	cr = eV
k:
	if cf == 0 {
		bs = ce
		eW = b
		bt = cg
		eX = ch
		eY = ci
		eZ = cj
		e0 = ck
		bu = cl
		e1 = cm
		e2 = cn
		e3 = co
		e4 = cp
		bv = cq
		bw = cr
		goto N
	}
	be = ce
	bf = cf
	bg = cg
	bh = ch
	bi = ci
	bj = cj
	bk = ck
	bl = cl
	bm = cm
	bn = cn
	bo = co
	bp = cp
	bq = cq
	br = cr
l:
	qC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < qC {
		bs = be
		eW = b
		bt = bg
		eX = bh
		eY = bi
		eZ = bj
		e0 = bk
		bu = bl
		e1 = bm
		e2 = bn
		e3 = bo
		e4 = bp
		bv = bq
		bw = br
		goto N
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = qD
	if qD != 0 {
		bs = be
		eW = b
		bt = bg
		eX = bh
		eY = bi
		eZ = bj
		e0 = bk
		bu = bl
		e1 = bm
		e2 = bn
		e3 = bo
		e4 = bp
		bv = bq
		bw = br
		goto N
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	bs = be
	eW = b
	bt = bg
	eX = bh
	eY = bi
	eZ = bj
	e0 = bk
	bu = bl
	e1 = bm
	e2 = bn
	e3 = bo
	e4 = bp
	bv = bq
	bw = br
N:
	if bv == 0 {
		goto O
	}
	qE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < qE {
		goto O
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = qF
	if qF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
O:
	if bs == 0 {
		goto P
	}
	qG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qG {
		goto P
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qH
	if qH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
P:
	if bt == 0 {
		goto Q
	}
	qI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < qI {
		goto Q
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = qJ
	if qJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Q:
	if bw == 0 {
		goto R
	}
	qK = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < qK {
		goto R
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = qL
	if qL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
R:
	qM = 0
	if bu == qM {
		goto S
	}
	qN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < qN {
		goto S
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = qO
	if qO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
S:
	ia = eW
	ib = qM
	ic = eX
	id = eY
	ie = e4
	ig = eZ
	ih = e0
	ii = e1
	ij = e2
	ik = e3
	goto aH
cw:
	rl = m.G12
	if im == rl {
		u3 = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		fg = base.F64_eq(u3, float64(1))
		goto aD
	}
	in = 0
	rm = m.Env.PyObject_RichCompare(m, l0, il, int32(2))
	a = m.M
	io = Fn8720(m, rm)
	a = m.M
	if in <= io {
		fg = io
		goto aD
	}
	hM = in
	hN = 484
	goto I
cx:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	rn = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[89])))
	aE = Fn8616(m, ro, b+196, -2147483648)
	a = m.M
	if aE == 0 {
		Q = 0
		R = aD
		S = 486
		T = ip
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aD
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fh
	rp = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[90])))
	if aF == fh {
		goto cJ
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ir {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ir + 1
cK:
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[91])))
	Y = m.Env.PyObject_Vectorcall(m, rr, b+192|4, int32(-2147483647), aF)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < is {
		goto aJ
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = it
	if it != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aJ:
	if Y != 0 {
		goto cL
	}
cJ:
	Q = aE
	R = aD
	S = 487
	T = fh
	goto a
cL:
	if Y != aE {
		goto cM
	}
	fi = 0
	iu = m.Env.PyList_New(m, fi)
	a = m.M
	if iu != 0 {
		qP = iu
		qQ = fi
		goto aI
	}
	hR = aE
	hS = aD
	hT = 488
	hU = Y
	hV = fi
	goto aE
cM:
	fj = m.Env.PyList_New(m, int32(1))
	a = m.M
	if fj == 0 {
		hR = aE
		hS = aD
		hT = 488
		hU = Y
		hV = 0
		goto aE
	}
	iv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iv {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = iv + 1
cN:
	rs = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	*(*int32)(unsafe.Add(a, uint32(rs))) = Y
	qP = fj
	qQ = 0
	goto aI
cC:
	ix = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ix {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ix + 1
cO:
	fm = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < iy {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = iy + 1
cP:
	rv = m.Env.PyException_GetTraceback(m, aH)
	a = m.M
	Z = aH
	o = fm
	p = rv
	goto cD
e:
	rF = m.G5
	e = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if l2 != rF {
		goto cQ
	}
	if e != 0 {
		goto cR
	}
	hM = 0
	hN = 501
	goto I
cH:
	i4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i4 {
		goto M
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i5
	if i5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto M
cG:
	ds = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+88)) = i1
	if ds == i1 {
		goto T
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < i2 {
		goto T
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = i3
	if i3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
T:
	Fn8613(m, aG, o, Z, p)
	a = m.M
	goto e
cS:
	if o == 0 {
		goto U
	}
	iV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iV {
		goto U
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iW
	if iW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	if Z == 0 {
		goto V
	}
	iX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iX {
		goto V
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iY
	if iY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
V:
	if p == 0 {
		goto e
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iZ {
		goto e
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i0
	if i0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
cT:
	iO = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	dr = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = Z
	if dr == 0 {
		goto W
	}
	iP = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < iP {
		goto W
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = iQ
	if iQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
W:
	if o == 0 {
		goto X
	}
	iR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iR {
		goto X
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iS
	if iS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	if p == 0 {
		bG = b
		bH = cC
		goto b
	}
	iT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iT {
		bG = b
		bH = cC
		goto b
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iU
	if iU == 0 {
		q9 = b
		ra = cC
		rb = p
		goto cz
	}
	bG = b
	bH = cC
	goto b
cE:
	iC = 496
	bJ = m.Env.PyLong_FromSsize_t(m, iz)
	a = m.M
	if bJ == 0 {
		do = iC
		dp = 0
		goto J
	}
	iD = Fn8752(m, l0, bJ)
	a = m.M
	if iD < 0 {
		do = iC
		dp = bJ
		goto J
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iE {
		goto aK
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iF
	if iF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aK:
	if iD == 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fo
	rC = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[92])))
	if aI == fo {
		goto cU
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iG {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = iG + 1
cV:
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[93])))
	cC = m.Env.PyObject_Vectorcall(m, rE, b+196, int32(-2147483647), aI)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iH {
		goto aL
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iI
	if iI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aL:
	if cC != 0 {
		goto cT
	}
cU:
	do = 497
	dp = fo
	goto J
aM:
	hL = 0
	eH = qp
	eI = qq
	eJ = hL
	eK = e
	eL = qr
	eM = qs
	eN = qt
	eO = qu
	eP = hL
	eQ = qv
	eR = qw
	eS = qx
	eT = qy
	eU = qz
	eV = hL
	goto cI
Y:
	qo = 0
	qp = qo
	qq = hC
	qr = hD
	qs = hE
	qt = hF
	qu = hG
	qv = hH
	qw = hI
	qx = hJ
	qy = hK
	qz = qo
	goto aM
Z:
	hC = 0
	hD = hu
	hE = hv
	hF = hw
	hG = hx
	hH = hy
	hI = hz
	hJ = hA
	hK = hB
	goto Y
aN:
	dn = 0
	hu = fq
	hv = c
	hw = dn
	hx = dn
	hy = dn
	hz = dn
	hA = dn
	hB = qn
	goto Z
aa:
	cd = 0
	ao = hm
	ap = hn
	aq = ho
	ar = e
	as = hp
	at = hq
	au = cd
	av = cd
	aw = hr
	ax = cd
	ay = cd
	az = cd
	aA = cd
	aB = hs
	aC = ht
	goto c
aO:
	hl = 0
	qk = 504
	if dm == hl {
		goto ab
	}
	ql = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ql {
		goto ab
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = qm
	if qm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	hm = v
	hn = hh
	ho = hi
	hp = qk
	hq = c
	hr = hl
	hs = hj
	ht = hk
	goto aa
ac:
	qi = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < qi {
		goto aP
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = qj
	if qj != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aP:
	hh = hd
	hi = he
	dm = hc
	hj = hf
	hk = hg
	goto aO
ad:
	if ab == 0 {
		hh = eD
		hi = eE
		dm = aa
		hj = eF
		hk = eG
		goto aO
	}
	hc = aa
	hd = eD
	he = eE
	dl = ab
	hf = eF
	hg = eG
	goto ac
aQ:
	eD = 0
	eE = qf
	eF = qg
	eG = qh
	goto ad
m:
	qe = 0
	eD = n
	eE = qe
	eF = qe
	eG = eC
	goto ad
aR:
	qa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < qa {
		goto aS
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = qb
	if qb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aS:
	uZ = Fn8746(m)
	a = m.M
	if uZ != 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p9
	qc = m.G1
	if a2 != 0 {
		goto cX
	}
	qd = 26280
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qc + qd
	u0 = m.G39
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	u2 = m.Env.PyErr_Format(m, u1, qc+49410, b+32)
	a = m.M
cW:
	qf = 0
	qg = a2
	qh = 0
	goto aQ
aT:
	h2 = p4
	h3 = e
	h4 = p5
	h5 = p6
	h6 = p7
	h7 = p8
	h8 = l0
	h9 = 0
	goto aG
aU:
	bd = 0
	be = p0
	bf = d
	bg = p1
	bh = e
	bi = 521
	bj = bd
	bk = bd
	bl = p2
	bm = bd
	bn = bd
	bo = bd
	bp = bd
	bq = bd
	br = p3
	goto l
aV:
	p0 = 0
	p1 = pX
	p2 = pY
	p3 = pZ
	goto aU
aW:
	pW = 0
	pX = pW
	pY = pV
	pZ = pW
	goto aV
aX:
	pS = 0
	if dk == pS {
		goto ae
	}
	pT = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < pT {
		goto ae
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = pU
	if pU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ae:
	hm = C
	hn = d
	ho = pO
	hp = 521
	hq = pP
	hr = pS
	hs = pQ
	ht = pR
	goto aa
n:
	pM = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < pM {
		goto aY
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = pN
	if pN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aY:
	pO = ex
	pP = ez
	dk = ey
	pQ = eA
	pR = eB
	goto aX
aZ:
	if af == 0 {
		pO = g8
		pP = g9
		dk = ag
		pQ = ha
		pR = hb
		goto aX
	}
	cc = af
	ex = g8
	ey = ag
	ez = g9
	eA = ha
	eB = hb
	goto n
f:
	pL = 0
	g8 = di
	g9 = pL
	ha = pL
	hb = dj
	goto aZ
a0:
	g8 = pI
	g9 = cb
	ha = pJ
	hb = pK
	goto aZ
a1:
	pD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pD {
		goto a2
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pE
	if pE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a2:
	uV = Fn8746(m)
	a = m.M
	if uV != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pC
	pF = m.G1
	if cb != 0 {
		goto c0
	}
	pG = 26280
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = pF + pG
	uW = m.G39
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = m.Env.PyErr_Format(m, uX, pF+49410, b+128)
	a = m.M
cZ:
	pH = 0
	pI = pH
	pJ = pH
	pK = 0
	goto a0
a3:
	hu = pv
	hv = pw
	hw = px
	hx = py
	hy = pz
	hz = pA
	hA = 0
	hB = pB
	goto Z
cQ:
	if e != 0 {
		goto c2
	}
	hM = 0
	hN = 520
	goto I
cR:
	i6 = 0
	c = m.Env.PyList_New(m, i6)
	a = m.M
	if c == 0 {
		hO = i6
		hP = e
		hQ = 504
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fp
	fq = 504
	rG = m.G20
	fr = b + 196
	cD = Fn8616(m, rG, fr, -2147483647)
	a = m.M
	if cD == fp {
		qn = fp
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	i7 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[94])))
	fs = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[95])))
	if fs != rH {
		goto c3
	}
	i8 = 24
c4:
	i9 = *(*int32)(unsafe.Add(a, uint32(dt+i8)))
	if i9 == 0 {
		goto a4
	}
	rK = m.T0[i9].(func(*base.Module, int32, int32, int32, int32) int32)(m, dt, fr, -2147483646, 0)
	a = m.M
	u = rK
c5:
	ja = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ja {
		goto a5
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jb
	if jb != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
a5:
	du = 0
	if u == du {
		qn = du
		goto aN
	}
	jc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	rM = m.G22
	if jc == rM {
		goto c6
	}
	rN = m.G16
	if jc != rN {
		goto c7
	}
c6:
	jd = *(*int32)(unsafe.Add(a, uint32(u)))
	if jd <= 1073741823 {
		goto c8
	}
	v = u
	cF = 0
	dz = 0
af:
	ji = 0
	aa = ji
	ab = ji
	aJ = dz
c9:
	if cF != 0 {
		goto da
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	rR = m.G22
	jj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if rQ != rR {
		goto db
	}
	if jj <= aJ {
		goto o
	}
	rS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(rS+aJ<<2)))
	jk = *(*int32)(unsafe.Add(a, uint32(fu)))
	if jk < 1073741824 {
		fw = fu
		jm = jk
		goto a6
	}
	fx = fu
a7:
	n = fx
	lw = aJ + 1
dc:
	lx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	sZ = m.G16
	if lx == sZ {
		goto dd
	}
	s0 = m.G22
	if lx != s0 {
		goto de
	}
	ly = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ly != 2 {
		cR = ly
		goto a8
	}
	lz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lA {
		lB = lz
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = lA + 1
	s1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	lB = s1
df:
	f4 = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(f4)))
	if lC <= 1073741823 {
		lI = dS
		lJ = lC
		f7 = f4
		goto a9
	}
	cS = dS
	cT = f4
ba:
	lK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lK {
		L = cS
		N = cT
		goto p
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lL
	if lL == 0 {
		lR = cS
		lS = n
		lT = cT
		goto bb
	}
	L = cS
	N = cT
p:
	if aa == 0 {
		goto ag
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lU {
		goto ag
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lV
	if lV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ag:
	if ab == 0 {
		goto ah
	}
	lW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lW {
		goto ah
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lX
	if lX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	lY = 0
	V = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if V != 0 {
		goto dg
	}
	f9 = 0
	hc = L
	hd = f9
	he = f9
	dl = N
	hf = lY
	hg = f9
	goto ac
a4:
	rL = m.Env.PyObject_VectorcallDict(m, dt, fr, int32(-2147483646), int32(0))
	a = m.M
	u = rL
	goto c5
c3:
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+85)))
	if rI&8 == 0 {
		goto a4
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(fs)+28))
	i8 = rJ
	goto c4
bc:
	if 1073741823 < ft {
		v = dw
		cF = dx
		dz = dy
		goto af
	}
	jh = ft + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jh
	if jh != 0 {
		v = dw
		cF = dx
		dz = dy
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = dw
	cF = dx
	dz = dy
	goto af
c7:
	dv = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if dv != 0 {
		goto dh
	}
	cE = 0
	hC = u
	hD = fq
	hE = c
	hF = cE
	hG = cE
	hH = cE
	hI = cE
	hJ = cE
	hK = du
	goto Y
c8:
	je = jd + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = je
	jf = 0
	dw = u
	ft = je
	dx = jf
	dy = jf
	goto bc
dh:
	rO = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(rO)+112))
	if jg == 0 {
		bK = 0
		qp = dv
		qq = u
		qr = fq
		qs = c
		qt = bK
		qu = bK
		qv = bK
		qw = bK
		qx = bK
		qy = du
		qz = bK
		goto aM
	}
	rP = *(*int32)(unsafe.Add(a, uint32(u)))
	dw = dv
	ft = rP
	dx = jg
	dy = -1
	goto bc
o:
	jp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jp {
		goto bd
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jq
	if jq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bd:
	Fn8599(m, ab)
	a = m.M
	Fn8599(m, aa)
	a = m.M
	rW = m.G33
	if c == rW {
		goto be
	}
	rX = m.G34
	if c == rX {
		goto be
	}
	rY = m.G5
	if c != rY {
		goto di
	}
be:
	rZ = m.G33
	jt = base.B2i32(c == rZ)
dj:
	if jt != 0 {
		goto dk
	}
	ju = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ju {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ju + 1
dl:
	aK = 0
	Fn8599(m, aK)
	a = m.M
	cs = b
	ct = c
	cu = aK
	cv = e
	cw = c
	cx = aK
	cy = aK
	cz = aK
	cA = aK
	cB = aK
	goto j
da:
	jn = m.T0[cF].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if jn != 0 {
		n = jn
		lw = aJ
		goto dc
	}
	jo = m.Env.PyErr_Occurred(m)
	a = m.M
	if jo == 0 {
		goto o
	}
	rT = m.G37
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = Fn8643(m, jo, rU)
	a = m.M
	if rV != 0 {
		goto dm
	}
	fy = 0
	qf = fy
	qg = fy
	qh = fy
	goto aQ
a6:
	*(*int32)(unsafe.Add(a, uint32(fw))) = jm + 1
	fx = fw
	goto a7
db:
	if jj <= aJ {
		goto o
	}
	fv = *(*int32)(unsafe.Add(a, uint32(v+16+aJ<<2)))
	jl = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < jl {
		fx = fv
		goto a7
	}
	fw = fv
	jm = jl
	goto a6
dm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
di:
	jr = 0
	js = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if jr <= js {
		jt = js
		goto dj
	}
	Q = jr
	R = e
	S = 505
	T = c
	goto a
dk:
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[96])))
	ac = Fn8614(m, r1)
	a = m.M
	if ac == 0 {
		goto bf
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	r3 = m.G32
	if r2 == r3 {
		goto dn
	}
	cG = ac
	jz = -2147483647
	fB = 0
	jA = bI
do:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fB
	dA = Fn8616(m, cG, jA, jz)
	a = m.M
	Fn8599(m, fB)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jB {
		goto bg
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jC
	if jC != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bg:
	if dA == 0 {
		goto bf
	}
	jD = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < jD {
		goto bh
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = jE
	if jE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bh:
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r4 == 0 {
		goto dp
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(r5)))
	jF = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < jF {
		aL = dB
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = jF + 1
	aL = dB
bi:
	fC = 0
	cH = Fn8703(m, aL, fC, fC)
	a = m.M
	if cH != 0 {
		goto dq
	}
	fD = 0
	pv = 508
	pw = aL
	px = fD
	py = fD
	pz = fC
	pA = fD
	pB = c
	goto a3
bf:
	Q = 0
	R = e
	S = 507
	T = c
	goto a
dn:
	fz = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < jv {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = jv + 1
dr:
	jw = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < jw {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = jw + 1
ds:
	jx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jx {
		goto bj
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jy
	if jy != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bj:
	cG = fz
	jz = 2
	fB = fA
	jA = b + 192
	goto do
dp:
	jG = 0
	jH = Fn8707(m, c, jG)
	a = m.M
	if jH != 0 {
		aL = jH
		goto bi
	}
	Q = jG
	R = e
	S = 508
	T = c
	goto a
dq:
	jI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jI {
		goto bk
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jJ
	if jJ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bk:
	jK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jK {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jK + 1
dt:
	jL = 0
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[97])))
	i = Fn8614(m, r7)
	a = m.M
	if i == 0 {
		hW = jL
		hX = e
		hY = 510
		hZ = c
		h0 = cH
		h1 = l0
		goto aF
	}
	jM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r8 = m.G22
	if jM == r8 {
		goto du
	}
	r9 = m.G16
	if jM != r9 {
		goto dv
	}
du:
	jN = 0
	jO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jO {
		w = e
		fE = jN
		dD = jN
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = jO + 1
	jP = 0
	w = e
	fE = jP
	dD = jP
bl:
	g = l0
	dE = fE
	q = cH
	dF = 0
ai:
	aN = dE
	U = dF
dw:
	if dD != 0 {
		goto dx
	}
	sb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	sc = m.G22
	jR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if sb != sc {
		goto dy
	}
	if jR <= aN {
		goto q
	}
	sd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(sd+aN<<2)))
	jS = *(*int32)(unsafe.Add(a, uint32(fF)))
	if jS < 1073741824 {
		fH = fF
		jU = jS
		goto bm
	}
	fI = fF
bn:
	H = fI
	cM = aN + 1
dz:
	if U == 0 {
		goto aj
	}
	kN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kN {
		goto aj
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kO
	if kO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	fW = 0
	kP = Fn8714(m, H, q)
	a = m.M
	if fW <= kP {
		goto dA
	}
	f1 = 512
	f2 = fW
bo:
	lm = f1
	ln = q
	lo = f2
dB:
	f3 = 0
	lp = f3
	lq = f3
	lr = lm
	ls = ln
	lt = lo
	lu = f3
dC:
	lv = 0
	ce = lp
	cf = w
	cg = lq
	ch = e
	ci = lr
	cj = ls
	ck = i
	cl = lv
	cm = g
	cn = H
	co = lt
	cp = c
	cq = lu
	cr = lv
	goto k
dv:
	dC = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if dC == 0 {
		p4 = jL
		p5 = 511
		p6 = c
		p7 = cH
		p8 = i
		goto aT
	}
	sa = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(sa)+112))
	if jQ != 0 {
		w = dC
		fE = -1
		dD = jQ
		goto bl
	}
	aM = 0
	be = aM
	bf = dC
	bg = aM
	bh = e
	bi = 511
	bj = cH
	bk = i
	bl = aM
	bm = l0
	bn = aM
	bo = aM
	bp = c
	bq = aM
	br = aM
	goto l
dD:
	kQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kQ {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = kQ + 1
dE:
	kR = 513
	aZ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aZ != 0 {
		goto dF
	}
	kS = 0
	lp = kS
	lq = i
	lr = kR
	ls = q
	lt = fW
	lu = kS
	goto dC
q:
	jX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jX {
		goto bp
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jY
	if jY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bp:
	jZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jZ {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jZ + 1
dG:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[98])))
	dG = m.Env.PyObject_VectorcallMethod(m, si, b+192, int32(-2147483647), fJ)
	a = m.M
	Fn8599(m, c)
	a = m.M
	if dG != 0 {
		goto dH
	}
	h2 = fJ
	h3 = e
	h4 = 516
	h5 = c
	h6 = q
	h7 = i
	h8 = g
	h9 = U
	goto aG
dx:
	jV = m.T0[dD].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if jV != 0 {
		H = jV
		cM = aN
		goto dz
	}
	jW = m.Env.PyErr_Occurred(m)
	a = m.M
	if jW == 0 {
		goto q
	}
	se = m.G37
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = Fn8643(m, jW, sf)
	a = m.M
	if sg != 0 {
		goto dI
	}
	bL = 0
	be = bL
	bf = w
	bg = bL
	bh = e
	bi = 511
	bj = q
	bk = i
	bl = bL
	bm = g
	bn = U
	bo = bL
	bp = c
	bq = bL
	br = bL
	goto l
bm:
	*(*int32)(unsafe.Add(a, uint32(fH))) = jU + 1
	fI = fH
	goto bn
dy:
	if jR <= aN {
		goto q
	}
	fG = *(*int32)(unsafe.Add(a, uint32(w+16+aN<<2)))
	jT = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < jT {
		fI = fG
		goto bn
	}
	fH = fG
	jU = jT
	goto bm
dI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
dH:
	j0 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < j0 {
		goto bq
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = j1
	if j1 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bq:
	K = 0
	dH = m.Env.PyList_New(m, K)
	a = m.M
	if dH == K {
		aS = K
		aT = K
		aU = K
		aV = K
		aW = K
		aX = K
		aY = K
		goto d
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sj = m.G22
	if j2 == sj {
		goto dJ
	}
	sk = m.G16
	if j2 != sk {
		goto dK
	}
dJ:
	j3 = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j4 {
		fK = j3
		dJ = j3
		r = c
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j4 + 1
	j5 = 0
	fK = j5
	dJ = j5
	r = c
br:
	j7 = 0
	bM = j7
	aP = fK
	bN = j7
dL:
	if dJ != 0 {
		goto dM
	}
	sm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	sn = m.G22
	j8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if sm != sn {
		goto dN
	}
	if j8 <= aP {
		goto r
	}
	so = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(so+aP<<2)))
	j9 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if j9 < 1073741824 {
		kb = j9
		fN = fL
		goto bs
	}
	fO = fL
bt:
	kg = aP + 1
	l = fO
dO:
	kh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ss = m.G16
	if kh == ss {
		goto dP
	}
	st = m.G22
	if kh != st {
		goto dQ
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ki != 2 {
		cI = ki
		goto bu
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < kk {
		kl = kj
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = kk + 1
	su = *(*int32)(unsafe.Add(a, uint32(l)+12))
	kl = su
dR:
	fR = *(*int32)(unsafe.Add(a, uint32(kl)+4))
	km = *(*int32)(unsafe.Add(a, uint32(fR)))
	if km <= 1073741823 {
		ks = dK
		kt = km
		fU = fR
		goto bv
	}
	cJ = dK
	cK = fR
bw:
	ku = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ku {
		aR = cJ
		bO = cK
		goto s
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kv
	if kv == 0 {
		kB = cJ
		kC = l
		kD = cK
		goto bx
	}
	aR = cJ
	bO = cK
s:
	Fn8599(m, bM)
	a = m.M
	Fn8599(m, bN)
	a = m.M
	sF = Fn8753(m, dH, aR)
	a = m.M
	if sF == 0 {
		bM = aR
		aP = kg
		bN = bO
		goto dL
	}
	dM = 0
	aS = dM
	aT = r
	aU = bO
	aV = dM
	aW = aR
	aX = dM
	aY = dM
d:
	Fn8599(m, aW)
	a = m.M
	Fn8599(m, aU)
	a = m.M
	ao = aS
	ap = dH
	aq = aT
	ar = e
	as = 517
	at = aV
	au = q
	av = i
	aw = K
	ax = g
	ay = U
	az = 0
	aA = c
	aB = aX
	aC = aY
	goto c
dK:
	ad = 0
	dI = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if dI == ad {
		aS = ad
		aT = ad
		aU = ad
		aV = ad
		aW = ad
		aX = ad
		aY = ad
		goto d
	}
	aO = 0
	sl = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(sl)+112))
	if j6 == aO {
		aS = aO
		aT = dI
		aU = aO
		aV = aO
		aW = aO
		aX = aO
		aY = aO
		goto d
	}
	fK = -1
	dJ = j6
	r = dI
	goto br
by:
	aS = kK
	aT = r
	aU = bN
	aV = 0
	aW = bM
	aX = kL
	aY = kM
	goto d
t:
	kJ = 0
	aS = kJ
	aT = r
	aU = bN
	aV = l
	aW = bM
	aX = kJ
	aY = dN
	goto d
bz:
	kF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kF {
		goto bA
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kG
	if kG != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bA:
	sG = Fn8746(m)
	a = m.M
	if sG != 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kE
	kH = m.G1
	if aQ != 0 {
		goto dT
	}
	kI = 26280
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kH + kI
	sH = m.G39
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = m.Env.PyErr_Format(m, sI, kH+49410, b+80)
	a = m.M
dS:
	kK = 0
	kL = aQ
	kM = 0
	goto by
r:
	ke = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ke {
		goto bB
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kf
	if kf != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bB:
	Fn8599(m, bM)
	a = m.M
	Fn8599(m, bN)
	a = m.M
	fQ = 0
	Fn8599(m, fQ)
	a = m.M
	cs = b
	ct = dH
	cu = fQ
	cv = e
	cw = c
	cx = q
	cy = i
	cz = g
	cA = U
	cB = fQ
	goto j
dM:
	kc = m.T0[dJ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if kc != 0 {
		kg = aP
		l = kc
		goto dO
	}
	kd = m.Env.PyErr_Occurred(m)
	a = m.M
	if kd == 0 {
		goto r
	}
	sp = m.G37
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = Fn8643(m, kd, sq)
	a = m.M
	if sr != 0 {
		goto dV
	}
	fP = 0
	kK = fP
	kL = fP
	kM = fP
	goto by
bs:
	*(*int32)(unsafe.Add(a, uint32(fN))) = kb + 1
	fO = fN
	goto bt
dN:
	if j8 <= aP {
		goto r
	}
	fM = *(*int32)(unsafe.Add(a, uint32(r+16+aP<<2)))
	ka = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < ka {
		fO = fM
		goto bt
	}
	kb = ka
	fN = fM
	goto bs
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
bx:
	m.Env.X_Py_Dealloc(m, kC)
	a = m.M
	aR = kB
	bO = kD
	goto s
dQ:
	A = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if A != 0 {
		goto dW
	}
	dN = 0
	goto t
bv:
	*(*int32)(unsafe.Add(a, uint32(fU))) = kt + 1
	cJ = ks
	cK = fU
	goto bw
dX:
	dL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	kq = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < kq {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = kq + 1
dY:
	fT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	kr = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741824 <= kr {
		cJ = dL
		cK = fT
		goto bw
	}
	ks = dL
	kt = kr
	fU = fT
	goto bv
bu:
	if cI < 3 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	sv = m.G1
	sw = m.G39
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.Env.PyErr_Format(m, sx, sv+98481, b+48)
	a = m.M
	dN = 0
	goto t
dP:
	kn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if kn == 2 {
		goto dX
	}
	cI = kn
	goto bu
dZ:
	fS = 0
	if cI < fS {
		dN = fS
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cI
	ko = m.G1
	if cI == 1 {
		goto d0
	}
	kp = 26280
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ko + kp
	sz = m.G39
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	sB = m.Env.PyErr_Format(m, sA, ko+49410, b+64)
	a = m.M
	dN = fS
	goto t
d0:
	kp = 99017
	goto d1
dW:
	kw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kw {
		goto bC
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kx
	if kx != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bC:
	sC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(sC)+112))
	aQ = m.T0[fV].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if aQ == 0 {
		kE = 0
		goto bz
	}
	cL = m.T0[fV].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if cL == 0 {
		kE = 1
		goto bz
	}
	ky = 0
	sD = m.T0[fV].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	sE = Fn8745(m, sD, 2)
	a = m.M
	if !(ky <= sE) {
		aS = cL
		aT = r
		aU = bN
		aV = ky
		aW = bM
		aX = aQ
		aY = A
		goto d
	}
	kz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kz {
		aR = aQ
		bO = cL
		goto s
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kA
	if kA != 0 {
		aR = aQ
		bO = cL
		goto s
	}
	kB = aQ
	kC = A
	kD = cL
	goto bx
dT:
	kI = 99017
	goto dU
dA:
	if kP == 0 {
		aN = cM
		U = H
		goto dw
	}
	goto dD
dF:
	kT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kT {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kT + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = H
	kU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kU {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = kU + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = g
	sK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sL = m.G32
	if sK == sL {
		goto d4
	}
	a0 = i
	ae = 0
	dO = bI
	dP = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae
	dQ = Fn8616(m, a0, dO, dP)
	a = m.M
	if ae == 0 {
		goto al
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kZ {
		goto al
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = k0
	if k0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	k1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < k1 {
		goto bD
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = k2
	if k2 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bD:
	k3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < k3 {
		goto bE
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = k4
	if k4 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bE:
	if dQ != 0 {
		goto d5
	}
	f1 = kR
	f2 = 0
	goto bo
d4:
	cN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	kV = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kV {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = kV + 1
d6:
	kW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kW {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = kW + 1
d7:
	fX = 3
	fY = b + 192
	kX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kX {
		a0 = cN
		ae = cO
		dO = fY
		dP = fX
		goto ak
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kY
	if kY != 0 {
		a0 = cN
		ae = cO
		dO = fY
		dP = fX
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a0 = cN
	ae = cO
	dO = fY
	dP = fX
	goto ak
d5:
	k5 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < k5 {
		goto bF
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = k6
	if k6 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bF:
	sM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if sM == 0 {
		goto d8
	}
	sN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(sN)))
	k7 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < k7 {
		a1 = dR
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = k7 + 1
	a1 = dR
bG:
	fZ = 0
	cP = Fn8703(m, a1, fZ, fZ)
	a = m.M
	if cP != 0 {
		goto d9
	}
	hC = w
	hD = 514
	hE = a1
	hF = q
	hG = i
	hH = g
	hI = H
	hJ = fZ
	hK = c
	goto Y
d8:
	k8 = 0
	k9 = Fn8707(m, c, k8)
	a = m.M
	if k9 != 0 {
		a1 = k9
		goto bG
	}
	f1 = 514
	f2 = k8
	goto bo
d9:
	la = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < la {
		goto bH
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lb
	if lb != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bH:
	lc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lc {
		goto bI
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ld
	if ld != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bI:
	le = *(*int32)(unsafe.Add(a, uint32(g)+4))
	sO = m.G11
	sP = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[88])))
	if le != sO {
		goto ea
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f0&1 == 0 {
		goto eb
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < lf {
		cQ = bP
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = lf + 1
	cQ = bP
bJ:
	lk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lk {
		g = cQ
		dE = cM
		q = cP
		dF = H
		goto ai
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ll
	if ll != 0 {
		g = cQ
		dE = cM
		q = cP
		dF = H
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	g = cQ
	dE = cM
	q = cP
	dF = H
	goto ai
g:
	if bQ != 0 {
		cQ = bQ
		goto bJ
	}
	lm = 515
	ln = cP
	lo = 0
	goto dB
ec:
	li = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if lg != 0 {
		goto ed
	}
	lj = li
ee:
	sY = m.Env.PyLong_FromLong(m, lj+1)
	a = m.M
	bQ = sY
	goto g
ea:
	sV = m.G12
	if le != sV {
		goto ef
	}
	u4 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	sW = m.Env.PyFloat_FromDouble(m, base.F64_add(u4, float64(1)))
	a = m.M
	bQ = sW
	goto g
eb:
	lg = f0 & 2
	lh = int32(uint32(f0) >> 3)
	if lh == 1 {
		goto ec
	}
	if lh != 2 {
		goto eg
	}
	u6 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	u7 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	rc = u6<<30 | u7
	if lg != 0 {
		goto eh
	}
	rd = rc
ei:
	sQ = m.Env.PyLong_FromLongLong(m, rd+1)
	a = m.M
	bQ = sQ
	goto g
eg:
	sR = m.G11
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+48))
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	sU = m.T0[sT].(func(*base.Module, int32, int32) int32)(m, g, bP)
	a = m.M
	bQ = sU
	goto g
eh:
	rd = 0 - rc
	goto ei
ef:
	sX = m.Env.PyNumber_InPlaceAdd(m, g, bP)
	a = m.M
	bQ = sX
	goto g
ed:
	lj = 0 - li
	goto ee
bb:
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
	L = lR
	N = lT
	goto p
de:
	B = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if B != 0 {
		goto ej
	}
	eC = 0
	goto m
a9:
	*(*int32)(unsafe.Add(a, uint32(f7))) = lJ + 1
	cS = lI
	cT = f7
	goto ba
ek:
	dT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	lG = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < lG {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = lG + 1
el:
	f6 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	lH = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741824 <= lH {
		cS = dT
		cT = f6
		goto ba
	}
	lI = dT
	lJ = lH
	f7 = f6
	goto a9
a8:
	if cR < 3 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	s2 = m.G1
	s3 = m.G39
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = m.Env.PyErr_Format(m, s4, s2+98481, b)
	a = m.M
	eC = 0
	goto m
dd:
	lD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if lD == 2 {
		goto ek
	}
	cR = lD
	goto a8
em:
	f5 = 0
	if cR < f5 {
		eC = f5
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cR
	lE = m.G1
	if cR == 1 {
		goto en
	}
	lF = 26280
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lE + lF
	s6 = m.G39
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = m.Env.PyErr_Format(m, s7, lE+49410, b+16)
	a = m.M
	eC = f5
	goto m
en:
	lF = 99017
	goto eo
ej:
	lM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lM {
		goto bK
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lN
	if lN != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bK:
	s9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(s9)+112))
	a2 = m.T0[f8].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if a2 == 0 {
		p9 = 0
		goto aR
	}
	cU = m.T0[f8].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if cU == 0 {
		p9 = 1
		goto aR
	}
	lO = 0
	ta = m.T0[f8].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	tb = Fn8745(m, ta, 2)
	a = m.M
	if !(lO <= tb) {
		eD = lO
		eE = cU
		eF = a2
		eG = B
		goto ad
	}
	lP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lP {
		L = a2
		N = cU
		goto p
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lQ
	if lQ != 0 {
		L = a2
		N = cU
		goto p
	}
	lR = a2
	lS = B
	lT = cU
	goto bb
dg:
	lZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lZ {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = lZ + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = N
	l3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < l3 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = l3 + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = L
	tc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if tc <= ga {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ga + 1
	td = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(td+ga<<2))) = V
	dU = 0
am:
	gc = 0
	if dU == gc {
		aa = L
		ab = N
		aJ = lw
		goto c9
	}
	hc = L
	hd = V
	he = gc
	dl = N
	hf = lY
	hg = gc
	goto ac
er:
	gb = m.Env.PyList_Append(m, c, V)
	a = m.M
	l4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < l4 {
		dU = gb
		goto am
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = l5
	if l5 != 0 {
		dU = gb
		goto am
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	dU = gb
	goto am
c2:
	l6 = 0
	d = m.Env.PyList_New(m, l6)
	a = m.M
	if d == 0 {
		hO = l6
		hP = e
		hQ = 521
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gd
	te = m.G20
	ge = b + 196
	cV = Fn8616(m, te, ge, -2147483647)
	a = m.M
	if cV == gd {
		pV = gd
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	l7 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[94])))
	gf = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	tf = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[95])))
	if gf != tf {
		goto es
	}
	l8 = 24
et:
	l9 = *(*int32)(unsafe.Add(a, uint32(dV+l8)))
	if l9 == 0 {
		goto bL
	}
	ti = m.T0[l9].(func(*base.Module, int32, int32, int32, int32) int32)(m, dV, ge, -2147483646, 0)
	a = m.M
	x = ti
eu:
	ma = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ma {
		goto bM
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = mb
	if mb != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bM:
	dW = 0
	if x == dW {
		pV = dW
		goto aW
	}
	mc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tk = m.G22
	if mc == tk {
		goto ev
	}
	tl = m.G16
	if mc != tl {
		goto ew
	}
ev:
	md = *(*int32)(unsafe.Add(a, uint32(x)))
	if md <= 1073741823 {
		goto ex
	}
	C = x
	cW = 0
	d1 = 0
an:
	mi = 0
	af = mi
	ag = mi
	a3 = d1
ey:
	if cW != 0 {
		goto ez
	}
	to = *(*int32)(unsafe.Add(a, uint32(C)+4))
	tp = m.G22
	mj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if to != tp {
		goto eA
	}
	if mj <= a3 {
		goto u
	}
	tq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(tq+a3<<2)))
	mk = *(*int32)(unsafe.Add(a, uint32(gh)))
	if mk < 1073741824 {
		mm = mk
		gj = gh
		goto bN
	}
	gk = gh
bO:
	j = gk
	oP = a3 + 1
eB:
	oQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	uE = m.G16
	if oQ == uE {
		goto eC
	}
	uF = m.G22
	if oQ != uF {
		goto eD
	}
	oR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if oR != 2 {
		dc = oR
		goto bP
	}
	oS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	es = *(*int32)(unsafe.Add(a, uint32(oS)))
	oT = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < oT {
		oU = oS
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = oT + 1
	uG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	oU = uG
eE:
	gV = *(*int32)(unsafe.Add(a, uint32(oU)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(gV)))
	if oV <= 1073741823 {
		gY = gV
		o1 = es
		o2 = oV
		goto bQ
	}
	dd = gV
	de = es
bR:
	o3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o3 {
		F = dd
		J = de
		goto v
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = o4
	if o4 == 0 {
		pa = dd
		pb = j
		pc = de
		goto bS
	}
	F = dd
	J = de
v:
	if ag == 0 {
		goto ao
	}
	pd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < pd {
		goto ao
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = pe
	if pe != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ao:
	if af == 0 {
		goto ap
	}
	pf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < pf {
		goto ap
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = pg
	if pg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ap:
	ph = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ph {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ph + 1
eF:
	uR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	uS = m.G32
	if uR == uS {
		goto eG
	}
	eu = -2147483647
	an = 0
	ev = bI
	bc = l2
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = an
	g2 = Fn8616(m, bc, ev, eu)
	a = m.M
	if an == 0 {
		goto ar
	}
	pm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < pm {
		goto ar
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = pn
	if pn != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ar:
	po = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < po {
		goto bT
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pp
	if pp != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bT:
	g3 = 0
	if g2 != 0 {
		goto eH
	}
	g4 = 0
	cc = F
	ex = g4
	ey = J
	ez = g4
	eA = g3
	eB = g4
	goto n
bL:
	tj = m.Env.PyObject_VectorcallDict(m, dV, ge, int32(-2147483646), int32(0))
	a = m.M
	x = tj
	goto eu
es:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+85)))
	if tg&8 == 0 {
		goto bL
	}
	th = *(*int32)(unsafe.Add(a, uint32(gf)+28))
	l8 = th
	goto et
bU:
	if 1073741823 < gg {
		C = dY
		cW = dZ
		d1 = d0
		goto an
	}
	mh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mh
	if mh != 0 {
		C = dY
		cW = dZ
		d1 = d0
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	C = dY
	cW = dZ
	d1 = d0
	goto an
ew:
	dX = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if dX != 0 {
		goto eI
	}
	pX = x
	pY = dW
	pZ = 0
	goto aV
ex:
	me = md + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = me
	mf = 0
	dY = x
	gg = me
	dZ = mf
	d0 = mf
	goto bU
eI:
	tm = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(tm)+112))
	if mg == 0 {
		p0 = dX
		p1 = x
		p2 = dW
		p3 = 0
		goto aU
	}
	tn = *(*int32)(unsafe.Add(a, uint32(x)))
	dY = dX
	gg = tn
	dZ = mg
	d0 = -1
	goto bU
u:
	mq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mq {
		goto bV
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mr
	if mr != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bV:
	Fn8599(m, af)
	a = m.M
	Fn8599(m, ag)
	a = m.M
	tu = m.G33
	if d == tu {
		goto bW
	}
	tv = m.G34
	if d == tv {
		goto bW
	}
	tw = m.G5
	if d != tw {
		goto eJ
	}
bW:
	tx = m.G33
	mu = base.B2i32(d == tx)
eK:
	if mu != 0 {
		goto eL
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mv {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = mv + 1
eM:
	a4 = 0
	Fn8599(m, a4)
	a = m.M
	cs = b
	ct = d
	cu = a4
	cv = e
	cw = d
	cx = a4
	cy = a4
	cz = a4
	cA = a4
	cB = a4
	goto j
ez:
	mn = m.T0[cW].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if mn != 0 {
		j = mn
		oP = a3
		goto eB
	}
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo == 0 {
		goto u
	}
	tr = m.G37
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	tt = Fn8643(m, mo, ts)
	a = m.M
	if tt != 0 {
		goto eN
	}
	mp = 0
	di = mp
	dj = mp
	goto f
bN:
	*(*int32)(unsafe.Add(a, uint32(gj))) = mm + 1
	gk = gj
	goto bO
eA:
	if mj <= a3 {
		goto u
	}
	gi = *(*int32)(unsafe.Add(a, uint32(C+16+a3<<2)))
	ml = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < ml {
		gk = gi
		goto bO
	}
	mm = ml
	gj = gi
	goto bN
eN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
eJ:
	ms = 0
	mt = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ms <= mt {
		mu = mt
		goto eK
	}
	Q = ms
	R = e
	S = 522
	T = d
	goto a
eL:
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[96])))
	ah = Fn8614(m, tz)
	a = m.M
	if ah == 0 {
		goto bX
	}
	tA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	tB = m.G32
	if tA == tB {
		goto eO
	}
	cX = ah
	mA = -2147483647
	gn = 0
	mB = bI
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gn
	d2 = Fn8616(m, cX, mB, mA)
	a = m.M
	Fn8599(m, gn)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < mC {
		goto bY
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = mD
	if mD != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bY:
	if d2 == 0 {
		goto bX
	}
	mE = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < mE {
		goto bZ
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = mF
	if mF != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
bZ:
	tC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if tC == 0 {
		goto eQ
	}
	tD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(tD)))
	mG = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < mG {
		a5 = d3
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = mG + 1
	a5 = d3
b0:
	gp = 0
	cY = Fn8703(m, a5, gp, gp)
	a = m.M
	if cY != 0 {
		goto eR
	}
	W = 0
	be = W
	bf = a5
	bg = W
	bh = e
	bi = 525
	bj = W
	bk = W
	bl = gp
	bm = W
	bn = W
	bo = W
	bp = d
	bq = W
	br = W
	goto l
bX:
	Q = 0
	R = e
	S = 524
	T = d
	goto a
eO:
	gl = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	mw = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < mw {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = mw + 1
eS:
	mx = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < mx {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = mx + 1
eT:
	my = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < my {
		goto b1
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mz
	if mz != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
b1:
	cX = gl
	mA = 2
	gn = gm
	mB = b + 192
	goto eP
eQ:
	mH = 0
	mI = Fn8707(m, d, mH)
	a = m.M
	if mI != 0 {
		a5 = mI
		goto b0
	}
	Q = mH
	R = e
	S = 525
	T = d
	goto a
eR:
	mJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < mJ {
		goto b2
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mK
	if mK != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
b2:
	mL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mL {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mL + 1
eU:
	mM = 0
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[97])))
	h = Fn8614(m, tF)
	a = m.M
	if h == 0 {
		hW = mM
		hX = e
		hY = 527
		hZ = d
		h0 = cY
		h1 = l0
		goto aF
	}
	mN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tG = m.G22
	if mN == tG {
		goto eV
	}
	tH = m.G16
	if mN != tH {
		goto eW
	}
eV:
	mO = 0
	mP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mP {
		gq = mO
		s = e
		d5 = mO
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mP + 1
	mQ = 0
	gq = mQ
	s = e
	d5 = mQ
b3:
	mS = 0
	f = l0
	d6 = gq
	y = cY
	d7 = mS
	d8 = mS
as:
	a6 = d6
	X = d7
	O = d8
eX:
	if d5 != 0 {
		goto eY
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	tK = m.G22
	mT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if tJ != tK {
		goto eZ
	}
	if mT <= a6 {
		goto w
	}
	tL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(tL+a6<<2)))
	mU = *(*int32)(unsafe.Add(a, uint32(gr)))
	if mU < 1073741824 {
		mW = mU
		gt = gr
		goto b4
	}
	gu = gr
b5:
	c5 = a6 + 1
	D = gu
e0:
	if X == 0 {
		goto at
	}
	nR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < nR {
		goto at
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = nS
	if nS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	nT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nT {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = nT + 1
e1:
	un = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	uo = m.G32
	if un == uo {
		goto e2
	}
	el = bI
	a9 = l2
	ak = 0
	em = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ak
	I = Fn8616(m, a9, el, em)
	a = m.M
	if ak == 0 {
		goto av
	}
	nY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < nY {
		goto av
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = nZ
	if nZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
av:
	n0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < n0 {
		goto b6
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = n1
	if n1 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
b6:
	if I != 0 {
		goto e3
	}
	b7 = 0
	ao = b7
	ap = b7
	aq = b7
	ar = e
	as = 529
	at = s
	au = y
	av = h
	aw = b7
	ax = f
	ay = D
	az = O
	aA = d
	aB = b7
	aC = b7
	goto c
eW:
	d4 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if d4 == 0 {
		p4 = mM
		p5 = 528
		p6 = d
		p7 = cY
		p8 = h
		goto aT
	}
	tI = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(tI)+112))
	if mR != 0 {
		gq = -1
		s = d4
		d5 = mR
		goto b3
	}
	pv = 528
	pw = d4
	px = cY
	py = h
	pz = l0
	pA = 0
	pB = d
	goto a3
b7:
	ao = oI
	ap = oJ
	aq = oK
	ar = e
	as = oL
	at = s
	au = y
	av = h
	aw = oM
	ax = f
	ay = D
	az = I
	aA = d
	aB = oN
	aC = oO
	goto c
b8:
	oH = 0
	oI = oC
	oJ = oH
	oK = oD
	oL = oE
	oM = oF
	oN = oH
	oO = oG
	goto b7
e4:
	gU = 0
	oC = gU
	oD = gU
	oE = gS
	oF = gT
	oG = gU
	goto b8
aw:
	goto e4
e5:
	n5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n5 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n5 + 1
e6:
	n6 = 531
	al = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if al != 0 {
		goto e7
	}
	n7 = 0
	oC = h
	oD = n7
	oE = n6
	oF = gN
	oG = n7
	goto b8
w:
	mZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mZ {
		goto b9
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = m0
	if m0 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b9:
	m1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m1 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = m1 + 1
e8:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	tP = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[98])))
	d9 = m.Env.PyObject_VectorcallMethod(m, tQ, b+192, int32(-2147483647), gv)
	a = m.M
	Fn8599(m, d)
	a = m.M
	if d9 != 0 {
		goto e9
	}
	ia = b
	ib = gv
	ic = e
	id = 534
	ie = d
	ig = y
	ih = h
	ii = f
	ij = X
	ik = O
	goto aH
eY:
	mX = m.T0[d5].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if mX != 0 {
		c5 = a6
		D = mX
		goto e0
	}
	mY = m.Env.PyErr_Occurred(m)
	a = m.M
	if mY == 0 {
		goto w
	}
	tM = m.G37
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	tO = Fn8643(m, mY, tN)
	a = m.M
	if tO != 0 {
		goto fa
	}
	hu = 528
	hv = s
	hw = y
	hx = h
	hy = f
	hz = X
	hA = O
	hB = d
	goto Z
b4:
	*(*int32)(unsafe.Add(a, uint32(gt))) = mW + 1
	gu = gt
	goto b5
eZ:
	if mT <= a6 {
		goto w
	}
	gs = *(*int32)(unsafe.Add(a, uint32(s+16+a6<<2)))
	mV = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < mV {
		gu = gs
		goto b5
	}
	mW = mV
	gt = gs
	goto b4
fa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
e9:
	m2 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < m2 {
		goto ca
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = m3
	if m3 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
ca:
	ea = 0
	eb = m.Env.PyList_New(m, ea)
	a = m.M
	if eb == ea {
		goto cb
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tR = m.G22
	if m4 == tR {
		goto fb
	}
	tS = m.G16
	if m4 != tS {
		goto fc
	}
fb:
	m5 = 0
	m6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m6 {
		t = d
		gw = m5
		ed = m5
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = m6 + 1
	m7 = 0
	t = d
	gw = m7
	ed = m7
cc:
	gx = 0
	bR = gx
	bS = gx
	bT = gx
	a7 = gw
fd:
	if ed != 0 {
		goto fe
	}
	tU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	tV = m.G22
	m9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if tU != tV {
		goto ff
	}
	if m9 <= a7 {
		goto x
	}
	tW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(tW+a7<<2)))
	na = *(*int32)(unsafe.Add(a, uint32(gy)))
	if na < 1073741824 {
		gA = gy
		nc = na
		goto cd
	}
	gB = gy
ce:
	k = gB
	ni = a7 + 1
fg:
	nj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t0 = m.G16
	if nj == t0 {
		goto fh
	}
	t1 = m.G22
	if nj != t1 {
		goto fi
	}
	nk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if nk != 3 {
		cZ = nk
		goto cf
	}
	nl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(nl)))
	nm = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nm {
		gC = nl
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = nm + 1
	t2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gC = t2
fj:
	eg = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < nn {
		no = gC
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = nn + 1
	t3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	no = t3
fk:
	gD = *(*int32)(unsafe.Add(a, uint32(no)+8))
	np = *(*int32)(unsafe.Add(a, uint32(gD)))
	if np <= 1073741823 {
		nw = eg
		gG = gD
		nx = np
		ny = ef
		goto cg
	}
	c0 = eg
	c1 = gD
	c2 = ef
ch:
	nz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < nz {
		bW = c0
		a8 = c1
		bX = c2
		goto y
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = nA
	if nA == 0 {
		nH = c0
		nI = c1
		nJ = k
		nK = c2
		goto ci
	}
	bW = c0
	a8 = c1
	bX = c2
y:
	Fn8599(m, bT)
	a = m.M
	Fn8599(m, bR)
	a = m.M
	Fn8599(m, bS)
	a = m.M
	uh = Fn8753(m, eb, a8)
	a = m.M
	if uh == 0 {
		bR = bW
		bS = a8
		bT = bX
		a7 = ni
		goto fd
	}
	c4 = 0
	bY = t
	bZ = c4
	b0 = c4
	b1 = c4
	b2 = bW
	b3 = a8
	b4 = bX
	b5 = c4
	b6 = c4
h:
	Fn8599(m, b3)
	a = m.M
	Fn8599(m, b4)
	a = m.M
	Fn8599(m, b2)
	a = m.M
	ao = bY
	ap = bZ
	aq = b0
	ar = e
	as = 535
	at = eb
	au = y
	av = h
	aw = b1
	ax = f
	ay = X
	az = O
	aA = d
	aB = b5
	aC = b6
	goto c
cb:
	aj = 0
	bY = aj
	bZ = aj
	b0 = aj
	b1 = ea
	b2 = aj
	b3 = aj
	b4 = aj
	b5 = aj
	b6 = aj
	goto h
fc:
	ec = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if ec == 0 {
		goto cb
	}
	ai = 0
	tT = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(tT)+112))
	if m8 == ai {
		bY = ec
		bZ = ai
		b0 = ai
		b1 = ea
		b2 = ai
		b3 = ai
		b4 = ai
		b5 = ai
		b6 = ai
		goto h
	}
	t = ec
	gw = -1
	ed = m8
	goto cc
cj:
	bY = t
	bZ = 0
	b0 = nN
	b1 = nO
	b2 = bR
	b3 = bS
	b4 = bT
	b5 = nP
	b6 = nQ
	goto h
z:
	gK = 0
	bY = t
	bZ = k
	b0 = gK
	b1 = ek
	b2 = bR
	b3 = bS
	b4 = bT
	b5 = gK
	b6 = gK
	goto h
ax:
	nL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nL {
		goto ck
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nM
	if nM != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ck:
	ui = Fn8746(m)
	a = m.M
	if ui != 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gI
	uj = m.G1
	uk = m.G39
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	um = m.Env.PyErr_Format(m, ul, uj+49410, b+176)
	a = m.M
fl:
	nN = gH
	nO = 0
	nP = bU
	nQ = 0
	goto cj
x:
	nf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nf {
		goto cl
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ng
	if ng != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cl:
	Fn8599(m, bS)
	a = m.M
	Fn8599(m, bT)
	a = m.M
	Fn8599(m, bR)
	a = m.M
	nh = 0
	Fn8599(m, nh)
	a = m.M
	cs = b
	ct = eb
	cu = nh
	cv = e
	cw = d
	cx = y
	cy = h
	cz = f
	cA = X
	cB = O
	goto j
fe:
	nd = m.T0[ed].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if nd != 0 {
		k = nd
		ni = a7
		goto fg
	}
	ne = m.Env.PyErr_Occurred(m)
	a = m.M
	if ne == 0 {
		goto x
	}
	tX = m.G37
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = Fn8643(m, ne, tY)
	a = m.M
	if tZ != 0 {
		goto fm
	}
	ee = 0
	nN = ee
	nO = ee
	nP = ee
	nQ = ee
	goto cj
cd:
	*(*int32)(unsafe.Add(a, uint32(gA))) = nc + 1
	gB = gA
	goto ce
ff:
	if m9 <= a7 {
		goto x
	}
	gz = *(*int32)(unsafe.Add(a, uint32(t+16+a7<<2)))
	nb = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < nb {
		gB = gz
		goto ce
	}
	gA = gz
	nc = nb
	goto cd
fm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ci:
	m.Env.X_Py_Dealloc(m, nJ)
	a = m.M
	bW = nH
	a8 = nI
	bX = nK
	goto y
fi:
	z = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if z != 0 {
		goto fn
	}
	ek = 0
	goto z
cg:
	*(*int32)(unsafe.Add(a, uint32(gG))) = nx + 1
	c0 = nw
	c1 = gG
	c2 = ny
	goto ch
fo:
	eh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	nt = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < nt {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = nt + 1
fp:
	ei = *(*int32)(unsafe.Add(a, uint32(k)+20))
	nu = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < nu {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = nu + 1
fq:
	gF = *(*int32)(unsafe.Add(a, uint32(k)+24))
	nv = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741824 <= nv {
		c0 = ei
		c1 = gF
		c2 = eh
		goto ch
	}
	nw = ei
	gG = gF
	nx = nv
	ny = eh
	goto cg
cf:
	if cZ < 4 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	t4 = m.G1
	t5 = m.G39
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	t7 = m.Env.PyErr_Format(m, t6, t4+98481, b+144)
	a = m.M
	ek = 0
	goto z
fh:
	nq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if nq == 3 {
		goto fo
	}
	cZ = nq
	goto cf
fr:
	gE = 0
	if cZ < gE {
		ek = gE
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cZ
	nr = m.G1
	if cZ == 1 {
		goto fs
	}
	ns = 26280
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nr + ns
	t8 = m.G39
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = m.Env.PyErr_Format(m, t9, nr+49410, b+160)
	a = m.M
	ek = gE
	goto z
fs:
	ns = 99017
	goto ft
fn:
	nB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < nB {
		goto cm
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = nC
	if nC != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cm:
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(uc)+112))
	bU = m.T0[ej].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if bU == 0 {
		nD = 0
		gH = nD
		gI = ub + 26280
		gJ = nD
		goto ax
	}
	ud = m.G1
	bV = m.T0[ej].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if bV == 0 {
		gH = 0
		gI = ud + 99017
		gJ = 1
		goto ax
	}
	ue = m.G1
	c3 = m.T0[ej].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if c3 == 0 {
		gH = bV
		gI = ue + 26280
		gJ = 2
		goto ax
	}
	nE = 0
	uf = m.T0[ej].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	ug = Fn8745(m, uf, 3)
	a = m.M
	if !(nE <= ug) {
		bY = t
		bZ = nE
		b0 = bV
		b1 = z
		b2 = bR
		b3 = bS
		b4 = bT
		b5 = bU
		b6 = c3
		goto h
	}
	nF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nF {
		bW = bV
		a8 = c3
		bX = bU
		goto y
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nG
	if nG != 0 {
		bW = bV
		a8 = c3
		bX = bU
		goto y
	}
	nH = bV
	nI = c3
	nJ = z
	nK = bU
	goto ci
e2:
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	nU = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < nU {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = nU + 1
fu:
	nV = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < nV {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = nV + 1
fv:
	gL = 2
	gM = b + 192
	nW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nW {
		el = gM
		a9 = c6
		ak = c7
		em = gL
		goto au
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = nX
	if nX != 0 {
		el = gM
		a9 = c6
		ak = c7
		em = gL
		goto au
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	el = gM
	a9 = c6
	ak = c7
	em = gL
	goto au
e3:
	if O == 0 {
		goto ay
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < n2 {
		goto ay
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = n3
	if n3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	gN = 0
	n4 = Fn8714(m, I, y)
	a = m.M
	if !(gN <= n4) {
		gS = 530
		gT = gN
		goto aw
	}
	if n4 == 0 {
		a6 = c5
		X = D
		O = I
		goto eX
	}
	goto e5
e7:
	n8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < n8 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = n8 + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = I
	n9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n9 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n9 + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = f
	oa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < oa {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = oa + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = D
	up = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uq = m.G32
	if up == uq {
		goto fz
	}
	ba = h
	am = 0
	en = bI
	eo = -2147483646
az:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = am
	ep = Fn8616(m, ba, en, eo)
	a = m.M
	if am == 0 {
		goto aA
	}
	of = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < of {
		goto aA
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = og
	if og != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aA:
	oh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oh {
		goto cn
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oi
	if oi != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cn:
	oj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < oj {
		goto co
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ok
	if ok != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
co:
	if ep != 0 {
		goto fA
	}
	gS = n6
	gT = 0
	goto aw
fz:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ob = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ob {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ob + 1
fB:
	oc = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < oc {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = oc + 1
fC:
	gO = 3
	gP = b + 192
	od = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < od {
		ba = c8
		am = c9
		en = gP
		eo = gO
		goto az
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = oe
	if oe != 0 {
		ba = c8
		am = c9
		en = gP
		eo = gO
		goto az
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ba = c8
	am = c9
	en = gP
	eo = gO
	goto az
fA:
	ol = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ol {
		goto cp
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = om
	if om != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cp:
	ur = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ur == 0 {
		goto fD
	}
	us = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(us)))
	on = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < on {
		bb = eq
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = on + 1
	bb = eq
cq:
	gQ = 0
	da = Fn8703(m, bb, gQ, gQ)
	a = m.M
	if da != 0 {
		goto fE
	}
	er = 0
	oI = er
	oJ = bb
	oK = er
	oL = 532
	oM = gQ
	oN = er
	oO = er
	goto b7
fD:
	oo = 0
	op = Fn8707(m, d, oo)
	a = m.M
	if op != 0 {
		bb = op
		goto cq
	}
	gS = 532
	gT = oo
	goto aw
fE:
	oq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < oq {
		goto cr
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = or
	if or != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cr:
	os = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < os {
		goto cs
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ot
	if ot != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cs:
	ou = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ut = m.G11
	uu = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[88])))
	if ou != ut {
		goto fF
	}
	gR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gR&1 == 0 {
		goto fG
	}
	ov = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ov {
		db = b8
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ov + 1
	db = b8
ct:
	oA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oA {
		f = db
		d6 = c5
		y = da
		d7 = D
		d8 = I
		goto as
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = oB
	if oB != 0 {
		f = db
		d6 = c5
		y = da
		d7 = D
		d8 = I
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	f = db
	d6 = c5
	y = da
	d7 = D
	d8 = I
	goto as
i:
	if b9 != 0 {
		db = b9
		goto ct
	}
	ca = 0
	ao = ca
	ap = ca
	aq = ca
	ar = e
	as = 533
	at = s
	au = da
	av = h
	aw = ca
	ax = f
	ay = D
	az = I
	aA = d
	aB = ca
	aC = ca
	goto c
fH:
	oy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ow != 0 {
		goto fI
	}
	oz = oy
fJ:
	uD = m.Env.PyLong_FromLong(m, oz+1)
	a = m.M
	b9 = uD
	goto i
fF:
	uA = m.G12
	if ou != uA {
		goto fK
	}
	u5 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	uB = m.Env.PyFloat_FromDouble(m, base.F64_add(u5, float64(1)))
	a = m.M
	b9 = uB
	goto i
fG:
	ow = gR & 2
	ox = int32(uint32(gR) >> 3)
	if ox == 1 {
		goto fH
	}
	if ox != 2 {
		goto fL
	}
	u8 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	u9 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	re = u8<<30 | u9
	if ow != 0 {
		goto fM
	}
	rf = re
fN:
	uv = m.Env.PyLong_FromLongLong(m, rf+1)
	a = m.M
	b9 = uv
	goto i
fL:
	uw = m.G11
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+48))
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	uz = m.T0[uy].(func(*base.Module, int32, int32) int32)(m, f, b8)
	a = m.M
	b9 = uz
	goto i
fM:
	rf = 0 - re
	goto fN
fK:
	uC = m.Env.PyNumber_InPlaceAdd(m, f, b8)
	a = m.M
	b9 = uC
	goto i
fI:
	oz = 0 - oy
	goto fJ
bS:
	m.Env.X_Py_Dealloc(m, pb)
	a = m.M
	F = pa
	J = pc
	goto v
eD:
	E = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if E != 0 {
		goto fO
	}
	di = j
	dj = 0
	goto f
bQ:
	*(*int32)(unsafe.Add(a, uint32(gY))) = o2 + 1
	dd = gY
	de = o1
	goto bR
fP:
	et = *(*int32)(unsafe.Add(a, uint32(j)+16))
	oZ = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < oZ {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = oZ + 1
fQ:
	gX = *(*int32)(unsafe.Add(a, uint32(j)+20))
	o0 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741824 <= o0 {
		dd = gX
		de = et
		goto bR
	}
	gY = gX
	o1 = et
	o2 = o0
	goto bQ
bP:
	if dc < 3 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	uH = m.G1
	uI = m.G39
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	uK = m.Env.PyErr_Format(m, uJ, uH+98481, b+96)
	a = m.M
	di = j
	dj = 0
	goto f
eC:
	oW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if oW == 2 {
		goto fP
	}
	dc = oW
	goto bP
fR:
	gW = 0
	if dc < gW {
		di = j
		dj = gW
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dc
	oX = m.G1
	if dc == 1 {
		goto fS
	}
	oY = 26280
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oX + oY
	uL = m.G39
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	uN = m.Env.PyErr_Format(m, uM, oX+49410, b+112)
	a = m.M
	di = j
	dj = gW
	goto f
fS:
	oY = 99017
	goto fT
fO:
	o5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o5 {
		goto cu
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = o6
	if o6 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cu:
	uO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(uO)+112))
	cb = m.T0[gZ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if cb == 0 {
		pC = 0
		goto a1
	}
	df = m.T0[gZ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if df == 0 {
		pC = 1
		goto a1
	}
	o7 = 0
	uP = m.T0[gZ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	uQ = Fn8745(m, uP, 2)
	a = m.M
	if !(o7 <= uQ) {
		pI = o7
		pJ = df
		pK = E
		goto a0
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < o8 {
		F = df
		J = cb
		goto v
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = o9
	if o9 != 0 {
		F = df
		J = cb
		goto v
	}
	pa = df
	pb = E
	pc = cb
	goto bS
eG:
	dg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	pi = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < pi {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = pi + 1
fU:
	pj = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < pj {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = pj + 1
fV:
	g0 = 2
	g1 = b + 192
	pk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pk {
		eu = g0
		an = dh
		ev = g1
		bc = dg
		goto aq
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = pl
	if pl != 0 {
		eu = g0
		an = dh
		ev = g1
		bc = dg
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	eu = g0
	an = dh
	ev = g1
	bc = dg
	goto aq
eH:
	P = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if P == 0 {
		pq = 0
		cc = F
		ex = g2
		ey = J
		ez = pq
		eA = g3
		eB = pq
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = g2
	pr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pr {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = pr + 1
fW:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = J
	ps = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ps {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ps + 1
fX:
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = F
	uT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uT <= g5 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g5 + 1
	uU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(uU+g5<<2))) = P
	ew = 0
aB:
	g7 = 0
	if ew == g7 {
		af = F
		ag = J
		a3 = oP
		goto ey
	}
	cc = F
	ex = g7
	ey = J
	ez = P
	eA = g3
	eB = g7
	goto n
fY:
	g6 = m.Env.PyList_Append(m, d, P)
	a = m.M
	pt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < pt {
		ew = g6
		goto aB
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = pu
	if pu != 0 {
		ew = g6
		goto aB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ew = g6
	goto aB
c0:
	pG = 99017
	goto c1
cX:
	qd = 99017
	goto cY
ab:
	hm = v
	hn = hh
	ho = hi
	hp = qk
	hq = c
	hr = hl
	hs = hj
	ht = hk
	goto aa
}
func Fn8994(m *base.Module, l0 int32) int32 {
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
	bM = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[99])))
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
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[99]))) = l0
	aE = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[100]))) = aE
	aV = 0
	if aE != 0 {
		goto ao
	}
	h = aV
	i = 1
b:
	tn = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[99])))
	if kQ == 0 {
		goto ap
	}
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[100])))
	if h^1|base.B2i32(tp == 0) != 0 {
		aU = kQ
		goto aq
	}
	bK = m.G1
	Fn9008(m, bK+40957, i, bK+3429)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[99])))
	if kR == 0 {
		goto g
	}
	aU = kR
aq:
	tq = m.G1
	*(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[99]))) = 0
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
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[99])))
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
	m.Env.PyErr_SetString(m, kZ, kX+95443)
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
	bR = m.Env.PyImport_AddModuleRef(m, bQ+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[101]))) = bR
	if bR == 0 {
		h = aV
		i = 1
		goto b
	}
	bS = m.G1
	bT = m.Env.PyImport_AddModuleRef(m, bS+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[102]))) = bT
	if bT == 0 {
		h = aV
		i = 1
		goto b
	}
	bU = 0
	aW = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[99])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[101])))
	k2 = m.Env.PyObject_SetAttrString(m, k0, aW+79331, k1)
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
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aY + 40962
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aY + 50919
	bV = g + 64
	k4 = m.Env.PyOS_snprintf(m, bV, int32(200), aY+70480, g+32)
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
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[103]))) = bY
	if bY == 0 {
		h = bX
		i = 1
		goto b
	}
	bZ = 0
	b0 = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, b0+99017, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[104]))) = b1
	if b1 == 0 {
		h = bZ
		i = 1
		goto b
	}
	b2 = 0
	b3 = m.G1
	b4 = m.Env.PyUnicode_FromStringAndSize(m, b3+99017, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[105]))) = b4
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
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k7+491696+a1))))
	T = b6
	aF = k8 | 65280
	H = a1 + 1
aw:
	if aF&1 == 0 {
		goto ax
	}
	k9 = m.G1
	la = int32(*(*uint8)(unsafe.Add(a, uint32(k9+491696+H))))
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
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(le+490640+aJ))))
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
	b9 = lb + 491696 + H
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
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc+491696+H+2))))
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
	m.Env.PyErr_SetString(m, tm, tk+69012)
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
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[106]))) = ch
	if ch == 0 {
		goto i
	}
	lj = m.G1
	ci = m.Env.PyBytes_FromStringAndSize(m, aM+34, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[107]))) = ci
	if ci == 0 {
		goto i
	}
	lk = m.G1
	cj = m.Env.PyBytes_FromStringAndSize(m, aM+51, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[108]))) = cj
	if cj == 0 {
		goto i
	}
	ll = m.G1
	ck = m.Env.PyBytes_FromStringAndSize(m, aM+64, int32(44))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[109]))) = ck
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
	ln = *(*int32)(unsafe.Add(a, uint32(lm+969540+a9)))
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
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[110]))) = co
	if co == 0 {
		h = V
		i = U
		goto b
	}
	lq = m.G1
	cp = m.Env.PyLong_FromLong(m, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[111]))) = cp
	if cp == 0 {
		h = V
		i = U
		goto b
	}
	lr = m.G1
	cq = m.Env.PyLong_FromLong(m, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[112]))) = cq
	if cq == 0 {
		h = V
		i = U
		goto b
	}
	ls = m.G1
	cr = m.Env.PyLong_FromLong(m, int32(103))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[113]))) = cr
	if cr == 0 {
		h = V
		i = U
		goto b
	}
	lt = m.G1
	ba = lt + 971032
	bb = -126
aH:
	lu = m.G1
	lv = int32(*(*int16)(unsafe.Add(a, uint32(lu+496048+bb+126))))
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
	lw = m.G10
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = lw
	cu = 1
	ak = m.Env.PyTuple_Pack(m, cu, g+16)
	a = m.M
	if ak == 0 {
		goto aI
	}
	cv = m.G1
	cw = Fn8995(m, 0, cv+827344, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[114]))) = cw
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
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[114])))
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
	*(*int32)(unsafe.Add(a, uint32(lh+969540+aJ+404))) = aL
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
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[115])))
	if lC == 0 {
		goto aL
	}
	bc = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[99])))
	lE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[116])))
	lF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[117])))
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
	lI = m.Env.PyDict_GetItemString(m, bd, lH+40962)
	a = m.M
	if lI != 0 {
		goto aM
	}
	cA = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[99])))
	lK = m.Env.PyDict_SetItemString(m, bd, cA+40962, lJ)
	a = m.M
	if lK < 0 {
		goto f
	}
aM:
	lL = Fn8996(m)
	a = m.M
	if lL < 0 {
		goto f
	}
	lM = Fn8997(m)
	a = m.M
	if lM < 0 {
		goto f
	}
	lN = Fn8998(m)
	a = m.M
	if lN < 0 {
		goto f
	}
	lO = Fn8999(m)
	a = m.M
	if lO < 0 {
		goto f
	}
	aN = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = lR
	lS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[121])))
	E = Fn9000(m, lS, g+64)
	a = m.M
	if E == 0 {
		goto f
	}
	be = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[120])))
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
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[122])))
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
	Fn8993(m, bl)
	a = m.M
	Fn8993(m, bk)
	a = m.M
	Fn8993(m, bj)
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
	l9 = m.Env.PyErr_Format(m, l8, l6+88282, g)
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
	md = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = md
	me = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = me
	cL = 1
	X = Fn9001(m, g+64, 2)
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
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[100])))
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
	mf = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[100])))
	mg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[125])))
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
	mi = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[123])))
	mj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[126])))
	mk = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[127])))
	b = Fn9002(m, mi, mj, mk)
	a = m.M
	if b == 0 {
		h = cL
		i = 7
		goto b
	}
	cP = 26
	an = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[128])))
	mm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[126])))
	mn = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[100])))
	mo = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[129])))
	F = Fn9003(m, an+827216, 1, ml, mm, mn, mo)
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
	bo = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = bo
	cQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cQ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cQ + 1
aW:
	cR = 0
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[131])))
	mt = Fn9004(m, b, ms, F)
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
	mu = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[132])))
	mv = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[126])))
	mw = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[100])))
	mx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[133])))
	Y = Fn9003(m, ao+827232, bp, mu, mv, mw, mx)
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
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[134])))
	I = Fn9005(m, mA, g+68, -2147483647)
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
	mC = m.G23
	mD = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[135])))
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
	mG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[136])))
	mH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[126])))
	mI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[100])))
	mJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[137])))
	Z = Fn9003(m, ap+827248, br, mG, mH, mI, mJ)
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
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[134])))
	J = Fn9005(m, mM, g+68, -2147483647)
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
	mO = m.G23
	mP = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[138])))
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
	mS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[139])))
	mT = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[126])))
	mU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[100])))
	mV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[140])))
	aa = Fn9003(m, aq+827264, bt, mS, mT, mU, mV)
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
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[134])))
	K = Fn9005(m, mY, g+68, -2147483647)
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
	m0 = m.G23
	m1 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[141])))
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
	m4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[142])))
	m5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[126])))
	m6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[100])))
	m7 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[143])))
	ab = Fn9003(m, ar+827280, bv, m4, m5, m6, m7)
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
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[134])))
	L = Fn9005(m, na, g+68, -2147483647)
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
	nc = m.G23
	nd = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[144])))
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
	ng = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[145])))
	nh = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[126])))
	ni = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[100])))
	nj = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[146])))
	ac = Fn9003(m, as+827296, bx, ng, nh, ni, nj)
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
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[134])))
	N = Fn9005(m, nm, g+68, -2147483647)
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
	no = m.G23
	np = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[147])))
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
	nt = m.G23
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[148])))
	dA = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[149])))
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
	nx = m.G23
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[150])))
	dF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[151])))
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
	nB = m.G23
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[152])))
	dK = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[153])))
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
	nF = m.G23
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[154])))
	dP = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[155])))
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
	nJ = m.G23
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[156])))
	dU = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[157])))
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
	nN = m.G23
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[158])))
	dZ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[159])))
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
	nR = m.G23
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[160])))
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[161])))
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
	nV = m.G23
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[162])))
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[163])))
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
	nZ = m.G23
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[164])))
	ee = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[165])))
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
	n3 = m.G23
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[166])))
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[167])))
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
	n7 = m.G23
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[168])))
	eo = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[169])))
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
	ob = m.G23
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[170])))
	et = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[171])))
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
	of = m.G23
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[172])))
	ey = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[173])))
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
	oj = m.G23
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[174])))
	eD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[175])))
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
	on = m.G23
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[176])))
	eI = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[177])))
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
	or = m.G23
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[178])))
	eN = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[179])))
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
	ov = m.G23
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[180])))
	eS = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[181])))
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
	oz = m.G23
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[182])))
	eX = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[183])))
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
	oD = m.G23
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[184])))
	e2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[185])))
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
	oH = m.G23
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[186])))
	e7 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[187])))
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
	oL = m.G23
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[188])))
	fc = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[189])))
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
	oP = m.G23
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[190])))
	fh = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[191])))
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
	oT = m.G23
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[192])))
	fm = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[193])))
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
	oX = m.G23
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[194])))
	fr = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[195])))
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
	o1 = m.G23
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[196])))
	fw = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[197])))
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
	o5 = m.G23
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[198])))
	fB = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[199])))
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
	o9 = m.G23
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[200])))
	fG = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[201])))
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
	pd = m.G23
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[202])))
	fL = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[203])))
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
	ph = m.G23
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[204])))
	fQ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[205])))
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
	pl = m.G23
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[206])))
	fV = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[207])))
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
	pp = m.G23
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[208])))
	f0 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[209])))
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
	pt = m.G23
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[210])))
	f5 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[211])))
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
	px = m.G23
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[212])))
	ga = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[213])))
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
	pB = m.G23
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[214])))
	gf = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[215])))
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
	pF = m.G23
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[216])))
	gk = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[217])))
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
	pJ = m.G23
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[218])))
	gq = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[219])))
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
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[219])))
	gs = m.Env.PyObject_GetItem(m, b, pN)
	a = m.M
	if gs != 0 {
		O = gs
		goto O
	}
	pO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[219])))
	gt = Fn9006(m, pP)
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
	pR = m.G23
	pS = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[220])))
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
	pW = m.G23
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[221])))
	gB = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[222])))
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
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[222])))
	gD = m.Env.PyObject_GetItem(m, b, p0)
	a = m.M
	if gD != 0 {
		P = gD
		goto Q
	}
	p1 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[222])))
	gE = Fn9006(m, p2)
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
	p4 = m.G23
	p5 = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[223])))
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
	p9 = m.G23
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[224])))
	gM = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[225])))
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
	qd = m.G23
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[226])))
	gR = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[227])))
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
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[227])))
	gT = m.Env.PyObject_GetItem(m, b, qh)
	a = m.M
	if gT != 0 {
		Q = gT
		goto S
	}
	qi = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[227])))
	gU = Fn9006(m, qj)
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
	ql = m.G23
	qm = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[228])))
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
	qq = m.G23
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[229])))
	g2 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[230])))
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
	qu = m.G23
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[231])))
	g7 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[232])))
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
	qy = m.G23
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[233])))
	hc = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[234])))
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
	qC = m.G23
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[235])))
	hh = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[236])))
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
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[236])))
	hj = m.Env.PyObject_GetItem(m, b, qG)
	a = m.M
	if hj != 0 {
		R = hj
		goto U
	}
	qH = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[236])))
	hk = Fn9006(m, qI)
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
	qK = m.G23
	qL = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[237])))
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
	qP = m.G23
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[238])))
	hs = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[239])))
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
	qT = m.G23
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[240])))
	hx = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[241])))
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
	qX = m.G23
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[242])))
	hC = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[243])))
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
	q1 = m.G23
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[244])))
	hH = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[245])))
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
	q5 = m.G23
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[246])))
	hM = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[247])))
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
	q9 = m.G23
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[248])))
	hR = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[249])))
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
	rd = m.G23
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[250])))
	hW = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[251])))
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
	rh = m.G23
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[252])))
	h1 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[253])))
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
	rl = m.G23
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[254])))
	h6 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[255])))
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
	rp = m.G23
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[256])))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[257])))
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
	rt = m.G23
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[258])))
	ih = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[259])))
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
	rx = m.G23
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[260])))
	im = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[261])))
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
	rB = m.G23
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[262])))
	ir = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[263])))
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
	rF = m.G23
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[264])))
	iw = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[265])))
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
	rJ = m.G23
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[266])))
	iB = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[267])))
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
	rN = m.G23
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[268])))
	iG = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[269])))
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
	rR = m.G23
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[270])))
	iL = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[271])))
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
	rV = m.G23
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[272])))
	iQ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[273])))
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
	rZ = m.G23
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[274])))
	iV = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[275])))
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
	r2 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[123])))
	r3 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[103])))
	y = Fn9007(m, r2, r3, b)
	a = m.M
	if y == 0 {
		kv = 7
		goto N
	}
	r4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	aR = 6
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[120])))
	ad = Fn9006(m, r6)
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
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[119])))
	at = Fn9006(m, r8)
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
	au = Fn9005(m, ad, g+68, -2147483647)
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
	ae = Fn9005(m, au, g+68, -2147483647)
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
	r9 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[100])))
	sa = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[123])))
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
	sc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[124])))
	sd = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[126])))
	se = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[276])))
	f = Fn9002(m, sc, sd, se)
	a = m.M
	if f == 0 {
		h = 1
		i = 188
		goto b
	}
	je = 196
	av = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[277])))
	sg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[126])))
	sh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[100])))
	si = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[278])))
	S = Fn9003(m, av+827312, 1, sf, sg, sh, si)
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
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[131])))
	sm = Fn9004(m, f, sl, S)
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
	sn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[279])))
	so = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[126])))
	sp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[100])))
	sq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[280])))
	G = Fn9003(m, aw+827328, bE, sn, so, sp, sq)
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
	st = m.G23
	su = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[281])))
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
	sy = m.G23
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[282])))
	jr = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[283])))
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
	sC = m.G23
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[284])))
	jw = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[285])))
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
	sG = m.G23
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[286])))
	jB = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[287])))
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
	sK = m.G23
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[288])))
	jG = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[289])))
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
	sO = m.G23
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[290])))
	jL = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[291])))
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
	sS = m.G23
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[292])))
	jQ = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[293])))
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
	sW = m.G23
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[294])))
	jV = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[295])))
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
	s0 = m.G23
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[296])))
	j0 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[297])))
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
	s4 = m.G23
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[298])))
	j5 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[299])))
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
	s7 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[124])))
	s8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[103])))
	z = Fn9007(m, s7, s8, f)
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
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[120])))
	af = Fn9006(m, tb)
	a = m.M
	if af == 0 {
		p = z
		q = ax
		r = aS
		s = f
		goto d
	}
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[118])))
	ay = Fn9006(m, td)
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
	az = Fn9005(m, af, g+68, -2147483647)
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
	ag = Fn9005(m, az, g+68, -2147483647)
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
	te = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[100])))
	tf = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[124])))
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
	th = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[100])))
	ti = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[300])))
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
	m.Env.PyErr_SetString(m, tu, ts+40957)
	a = m.M
	goto g
ar:
	kU = 0
	goto as
}
