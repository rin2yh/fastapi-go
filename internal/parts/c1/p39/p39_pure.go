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
	Fn277(m, nq+68526, p, nq+2009)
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
	m.Env.PyErr_SetString(m, pN, pL+58079)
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
	cg = *(*int32)(unsafe.Add(a, uint32(gG+906420+gH<<2)+2944))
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
	g8 = g2 + 907052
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
	g8 = g4 + 907056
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
	aO = *(*int32)(unsafe.Add(a, uint32(h3+906420+h4<<2)+2980))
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
	oH = m.Env.PyErr_Format(m, oG, oE+71579, b+128)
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
	oC = m.Env.PyErr_Format(m, oB, oz+71579, b+112)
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
	is = ir + 912188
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
	pb = m.Env.PyErr_Format(m, pa, o8+71579, b+96)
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
	o6 = m.Env.PyErr_Format(m, o5, o3+71579, b+80)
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
	pg = m.Env.PyErr_Format(m, pf, pd+71579, b)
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
	iw = iv + 912172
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
	pW = m.Env.PyErr_Format(m, pV, pT+71579, b+16)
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
	r4 = m.Env.PyErr_Format(m, r3, r1+71579, b+32)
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
	rq = m.Env.PyErr_Format(m, rp, rn+71579, b+64)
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
	rQ = m.Env.PyErr_Format(m, rP, rN+71579, b+48)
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
func Fn8426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var pd, b, gf, dk, gg, pe, gh, gi, cb, pf, pg, gj, gk, gl, gm, gn int32
	var n, gp, ph, gq, pi, gr, pj, pk, aZ, d8, pl, gs, gt, gu, pm, dl int32
	var pn, gv, po, pp, as, d9, gw, gx, gy, gz, pq, pr, ps, pt, bN, gA int32
	var gB, pu, gC, pv, pw, az, gD, px, py, gE, pz, pA, pB, at, q, gF int32
	var gG, ea, gH, gI, gJ, gK, pC, pD, pE, pF, h, gL, gM, cc, pG, pH int32
	var pI, pJ, f, gN, j, gO, gP, a0, pK, eb, gQ, pL, pM, cd, gR, pN int32
	var pO, gS, pP, pQ, pR, C, aA, gT, pS, pT, gU, gV, gW, gX, gY, dm int32
	var a1, pU, gZ, bO, pV, ec, dn, do, dp, g0, k, dq, ce, g1, dr, a2 int32
	var c, a3, e, a4, D, a5, aB, a6, t, a7, r, a8, i, a9, A, ba int32
	var E, bb, pW, pX, g2, pY, ed, g3, ee, g4, g5, ef, eg, g6, g7, pZ int32
	var p0, p1, g8, g9, ha, hb, hc, p2, eh, p3, cf, hd, he, p4, p5, p6 int32
	var hf, aC, p7, hg, p8, hh, p9, qa, aD, hi, hj, qb, qc, cg, ch, hk int32
	var hl, ei, hm, hn, aT, bc, ds, dt, ho, bd, hp, hq, hr, hs, qd, ht int32
	var qe, hu, qf, qg, hv, hw, hx, hy, hz, qh, qi, hA, qj, qk, ql, aU int32
	var qm, hB, qn, hC, qo, qp, hD, hE, hF, hG, hH, hI, qq, qr, be, qs int32
	var hJ, qt, hK, qu, qv, hL, hM, hN, hO, qw, hP, qx, hQ, qy, qz, bf int32
	var hR, qA, qB, hS, hT, hU, ej, du, dv, dw, bg, d, dx, hV, hW, hX int32
	var hY, hZ, h0, qC, qD, bP, ek, h1, h2, h3, qE, qF, qG, qH, qI, qJ int32
	var qK, qL, h4, h5, qM, bQ, bh, o, h6, h7, h8, qN, qO, h9, qP, qQ int32
	var qR, bR, el, ia, qS, l, ib, ic, id, ie, ig, qT, em, qU, ci, ih int32
	var ii, qV, qW, qX, ij, aE, qY, ik, qZ, il, q0, q1, aF, im, in, q2 int32
	var io, q3, ip, q4, q5, aG, cj, iq, ir, q6, q7, q8, is, it, u, iu int32
	var iv, iw, ix, iy, q9, ra, iz, rb, rc, rd, g, p, bS, iA, iB, re int32
	var ck, rf, rg, en, rh, ri, rj, rk, iC, aH, rl, rm, rn, ro, rp, eo int32
	var iD, iE, iF, iG, rq, cl, rr, rs, ep, rt, ru, rv, rw, iH, aI, rx int32
	var ry, rz, rA, rB, eq, iI, iJ, iK, iL, rC, iM, rD, iN, rE, rF, ag int32
	var er, iO, rG, rH, iP, rI, rJ, rK, aJ, iQ, iR, iS, iT, rL, rM, rN int32
	var rO, F, iU, iV, iW, iX, iY, iZ, i0, rP, es, rQ, cm, i1, i2, rR int32
	var rS, rT, i3, v, i4, rU, et, rV, cn, i5, i6, rW, rX, rY, i7, J int32
	var i8, rZ, eu, r0, co, i9, ja, r1, r2, r3, jb, aK, r4, jc, r5, jd int32
	var r6, r7, G, bi, je, jf, jg, jh, r8, r9, w, ji, jj, sa, sb, sc int32
	var sd, jk, jl, jm, se, cp, sf, sg, ev, sh, si, sj, sk, jn, aL, sl int32
	var sm, sn, so, sp, ew, jo, jp, jq, jr, js, sq, sr, ss, st, jt, su int32
	var ex, sv, cq, ju, jv, sw, sx, sy, jw, s, jx, jy, sz, sA, jz, sB int32
	var sC, sD, bT, aV, dy, sE, sF, bj, jA, jB, jC, jD, jE, jF, jG, sG int32
	var ey, sH, cr, jH, jI, sI, sJ, sK, jJ, au, jK, jL, jM, jN, sL, sM int32
	var sN, sO, H, jO, jP, K, ez, jQ, sP, sQ, jR, sR, sS, sT, bk, jS int32
	var jT, sU, sV, sW, jU, jV, eA, sX, sY, sZ, s0, s1, s2, jW, jX, s3 int32
	var jY, s4, jZ, s5, s6, j0, s7, s8, s9, ta, j1, eB, j2, j3, j4, j5 int32
	var av, j6, j7, j8, j9, ka, tb, tc, td, te, bl, kb, kc, kd, ke, kf int32
	var kg, kh, ki, kj, kk, kl, km, kn, bm, ko, kp, aW, kq, cs, eC, I int32
	var tf, tg, dz, ct, kr, ks, kt, ku, th, kv, eD, ti, kw, kx, cu, bn int32
	var ky, cv, kz, eE, kA, kB, kC, kD, kE, kF, kG, kH, aw, eF, kI, kJ int32
	var kK, kL, tj, tk, tl, tm, bo, kM, kN, kO, kP, kQ, kR, kS, kT, kU int32
	var kV, eG, eH, kW, kX, kY, kZ, k0, cw, cx, cy, cz, cA, cB, cC, cD int32
	var eI, eJ, eK, eL, dA, eM, eN, k1, tn, eO, to, cE, k2, k3, tp, tq int32
	var tr, k4, x, k5, ts, eP, tt, cF, k6, k7, tu, tv, tw, k8, aM, k9 int32
	var tx, eQ, ty, cG, la, lb, tz, tA, tB, lc, aN, tC, ld, tD, le, tE int32
	var tF, ah, cH, lf, lg, lh, li, lj, tG, tH, lk, tI, tJ, tK, bU, eR int32
	var tL, tM, cI, ll, lm, ln, lo, eS, tN, tO, eT, eU, lp, lq, lr, ls int32
	var lt, cJ, bV, lu, lv, eV, lw, lx, ly, lz, lA, lB, lC, ax, lD, lE int32
	var lF, lG, tP, tQ, tR, tS, bp, lH, lI, lJ, lK, lL, lM, eW, eX, z int32
	var y, lN, tT, eY, tU, cK, lO, lP, tV, tW, tX, lQ, aO, tY, lR, tZ int32
	var lS, t0, t1, B, cL, dB, lT, lU, eZ, t2, lV, t3, t4, t5, t6, t7 int32
	var t8, t9, ua, ub, uc, ud, dC, e0, lW, lX, lY, lZ, l2, l3, l4, l5 int32
	var bq, ue, uf, aP, e1, l6, l7, l8, l9, ma, mb, mc, md, ug, e2, uh int32
	var cM, me, mf, ui, uj, uk, mg, aQ, ul, mh, um, mi, un, uo, aR, mj int32
	var mk, up, ml, uq, mm, ur, us, br, mn, mo, mp, ut, uu, e3, e4, mq int32
	var mr, ms, mt, bs, mu, bW, mv, uv, bt, mw, aS, mx, my, mz, mA, mB int32
	var mC, mD, mE, mF, mG, dD, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, dE, mS, uw, ux, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3 int32
	var m4, m5, e5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, e6 int32
	var e7, e8, e9, fa, fb, fc, ni, nj, nk, fd, bX, fe, ff, fg, dF, nl int32
	var nm, nn, no, np, nq, nr, ai, aj, ak, al, am, an, ao, ap, aq, ns int32
	var cN, nt, nu, nv, nw, nx, ny, nz, bY, nA, nB, nC, nD, nE, nF, nG int32
	var nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, cO, fh, fi, fj int32
	var ar, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, nT int32
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9 int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo int32
	var op, oq, or, os, fB, fC, fD, cP, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, ot, ou, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ov, ow, bu, cQ, bv, cR, bw, cS, cT, cU, bx, by, bz, bA int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, ox, oy, oz, oA, oB, oC, oD int32
	var oE, oF, oG, oH, oI, oJ, oK, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, oL, oM, bZ, b0, b1, c4, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, oN, ge, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, oO, oP, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4 int32
	var o5, o6, o7, di, dj, o8, aX, ay, aY, o9, pa int32
	var uy, uz, pb, pc int64
	var uA float64
	_ = pf
	pd = m.G0
	b = pd - 32
	m.G0 = b
	gf = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[67])))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[68])))
	if gg < 1 {
		goto ag
	}
	pe = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	if pe != 12 {
		goto ag
	}
	gh = m.G1
	gi = gg + -1
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[68]))) = gi
	cb = *(*int32)(unsafe.Add(a, uint32(gh+978452+gi<<2)+2700))
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(cb))) = 0
	pf = m.Env.PyObject_Init(m, cb, dk)
	a = m.M
	m.Env.PyObject_GC_Track(m, cb)
	a = m.M
	n = cb
cp:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l1
	gp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gp {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gp + 1
cq:
	ph = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[69])))
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if gr == 0 {
		goto cr
	}
	pj = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, l0, gq)
	a = m.M
	aZ = pj
cs:
	if aZ != 0 {
		goto ct
	}
	di = 385
	dj = n
h:
	o8 = m.G1
	Fn8161(m, o8+48538, di, o8+1010)
	a = m.M
	aX = b
	ay = dj
	aY = 0
d:
	o9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < o9 {
		goto ah
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = pa
	if pa != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ah:
	m.G0 = aX + 32
	return aY
ag:
	pg = *(*int32)(unsafe.Add(a, uint32(dk)+152))
	gj = m.T0[pg].(func(*base.Module, int32, int32) int32)(m, dk, 0)
	a = m.M
	if gj != 0 {
		n = gj
		goto cp
	}
	gk = 383
	gl = m.G5
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < gm {
		di = gk
		dj = gl
		goto h
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = gm + 1
	di = gk
	dj = gn
	goto h
cr:
	pk = m.Env.PyObject_GetAttr(m, l0, gq)
	a = m.M
	aZ = pk
	goto cs
ct:
	d8 = 0
	pl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gs = m.Env.PySequence_Contains(m, aZ, pl)
	a = m.M
	if d8 <= gs {
		goto cu
	}
	fh = aZ
	fi = d8
	fj = 385
ai:
	ar = 0
	dG = fh
	dH = fi
	dI = fj
	dJ = ar
	dK = ar
	dL = ar
	dM = ar
	dN = ar
	dO = ar
	dP = ar
	dQ = ar
	dR = ar
	dS = ar
	dT = ar
p:
	nT = 0
	nU = nT
	nV = dG
	nW = nT
	nX = dH
	nY = dI
	nZ = dJ
	n0 = dK
	n1 = dL
	n2 = dM
	n3 = dN
	n4 = dO
	n5 = dP
	n6 = dQ
	n7 = dR
	n8 = dS
	n9 = dT
cv:
	fk = nU
	fl = nV
	fm = nW
	fn = nX
	fo = nY
	fp = nZ
	fq = n0
	fr = n1
	fs = n2
	ft = n3
	fu = n4
	fv = n5
	fw = n6
	fx = n7
	fy = n8
	fz = n9
	fA = 0
aj:
	oa = fk
	ob = fl
	oc = fm
	od = fn
	oe = fo
	of = fp
	og = 0
	oh = fq
	oi = fr
	oj = fs
	ok = ft
	ol = fu
	om = fv
	on = fw
	oo = fx
	op = fy
	oq = fz
	or = fA
cw:
	os = 0
	fB = os
	fC = oa
	fD = os
	cP = ob
	fE = oc
	fF = od
	fG = oe
	fH = of
	fI = og
	fJ = oh
	fK = oi
	fL = oj
	fM = ok
	fN = ol
	fO = om
	fP = on
	fQ = oo
	fR = op
	fS = oq
	fT = or
ak:
	ot = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ot {
		goto al
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ou
	if ou != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
al:
	fU = fC
	fV = fD
	fW = fE
	fX = fF
	fY = fG
	fZ = fH
	f0 = fB
	f1 = fI
	f2 = fT
	f3 = fJ
	f4 = fK
	f5 = fS
	f6 = fR
	f7 = fQ
	f8 = fL
	f9 = fM
	ga = fP
	gb = fN
	gc = fO
cx:
	gd = 0
	if fZ == gd {
		bu = fU
		cQ = b
		bv = fV
		cR = gd
		bw = fW
		cS = n
		cT = fX
		cU = fY
		bx = f0
		by = f1
		bz = f2
		bA = f3
		cV = f4
		cW = f5
		cX = f6
		cY = f7
		cZ = f8
		c0 = f9
		c1 = ga
		c2 = gb
		c3 = gc
		goto q
	}
	L = fU
	N = fV
	O = gd
	P = fW
	Q = fX
	R = fY
	S = fZ
	T = f0
	U = f1
	V = f2
	W = f3
	X = f4
	Y = f5
	Z = f6
	aa = f7
	ab = f8
	ac = f9
	ad = ga
	ae = gb
	af = gc
c:
	ov = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ov {
		bu = L
		cQ = b
		bv = N
		cR = O
		bw = P
		cS = n
		cT = Q
		cU = R
		bx = T
		by = U
		bz = V
		bA = W
		cV = X
		cW = Y
		cX = Z
		cY = aa
		cZ = ab
		c0 = ac
		c1 = ad
		c2 = ae
		c3 = af
		goto q
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ow
	if ow != 0 {
		bu = L
		cQ = b
		bv = N
		cR = O
		bw = P
		cS = n
		cT = Q
		cU = R
		bx = T
		by = U
		bz = V
		bA = W
		cV = X
		cW = Y
		cX = Z
		cY = aa
		cZ = ab
		c0 = ac
		c1 = ad
		c2 = ae
		c3 = af
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	bu = L
	cQ = b
	bv = N
	cR = O
	bw = P
	cS = n
	cT = Q
	cU = R
	bx = T
	by = U
	bz = V
	bA = W
	cV = X
	cW = Y
	cX = Z
	cY = aa
	cZ = ab
	c0 = ac
	c1 = ad
	c2 = ae
	c3 = af
q:
	if bA == 0 {
		goto r
	}
	ox = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ox {
		goto r
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = oy
	if oy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
r:
	if bu == 0 {
		goto s
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < oz {
		goto s
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oA
	if oA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
s:
	if bw == 0 {
		goto t
	}
	oB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < oB {
		goto t
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = oC
	if oC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
t:
	if bz == 0 {
		goto u
	}
	oD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < oD {
		goto u
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = oE
	if oE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
u:
	if by == 0 {
		goto v
	}
	oF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < oF {
		goto v
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = oG
	if oG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
v:
	if bv == 0 {
		goto w
	}
	oH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < oH {
		goto w
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = oI
	if oI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
w:
	if bx == 0 {
		goto x
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < oJ {
		goto x
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = oK
	if oK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
x:
	if cR == 0 {
		bZ = cQ
		b0 = cS
		b1 = cT
		c4 = cU
		b2 = cV
		b3 = cW
		b4 = cX
		b5 = cY
		b6 = cZ
		b7 = c0
		b8 = c1
		b9 = c2
		ca = c3
		goto i
	}
	dU = cQ
	dV = cR
	dW = cS
	dX = cT
	dY = cU
	dZ = cV
	d0 = cW
	d1 = cX
	d2 = cY
	d3 = cZ
	d4 = c0
	d5 = c1
	d6 = c2
	d7 = c3
cy:
	oL = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < oL {
		bZ = dU
		b0 = dW
		b1 = dX
		c4 = dY
		b2 = dZ
		b3 = d0
		b4 = d1
		b5 = d2
		b6 = d3
		b7 = d4
		b8 = d5
		b9 = d6
		ca = d7
		goto i
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = oM
	if oM != 0 {
		bZ = dU
		b0 = dW
		b1 = dX
		c4 = dY
		b2 = dZ
		b3 = d0
		b4 = d1
		b5 = d2
		b6 = d3
		b7 = d4
		b8 = d5
		b9 = d6
		ca = d7
		goto i
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	bZ = dU
	b0 = dW
	b1 = dX
	c4 = dY
	b2 = dZ
	b3 = d0
	b4 = d1
	b5 = d2
	b6 = d3
	b7 = d4
	b8 = d5
	b9 = d6
	ca = d7
i:
	oN = m.G1
	Fn8161(m, oN+48538, c4, oN+1010)
	a = m.M
	ge = 0
	if b1 == ge {
		bB = bZ
		bC = b0
		bD = ge
		bE = b2
		bF = b3
		bG = b4
		bH = b5
		bI = b6
		bJ = b7
		bK = b8
		bL = b9
		bM = ca
		goto y
	}
	c5 = bZ
	c6 = b0
	c7 = b1
	c8 = ge
	c9 = b2
	da = b3
	db = b4
	dc = b5
	dd = b6
	de = b7
	df = b8
	dg = b9
	dh = ca
am:
	oO = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < oO {
		bB = c5
		bC = c6
		bD = c8
		bE = c9
		bF = da
		bG = db
		bH = dc
		bI = dd
		bJ = de
		bK = df
		bL = dg
		bM = dh
		goto y
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = oP
	if oP != 0 {
		bB = c5
		bC = c6
		bD = c8
		bE = c9
		bF = da
		bG = db
		bH = dc
		bI = dd
		bJ = de
		bK = df
		bL = dg
		bM = dh
		goto y
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	bB = c5
	bC = c6
	bD = c8
	bE = c9
	bF = da
	bG = db
	bH = dc
	bI = dd
	bJ = de
	bK = df
	bL = dg
	bM = dh
y:
	if bM == 0 {
		goto z
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oQ {
		goto z
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oR
	if oR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
z:
	if bL == 0 {
		goto A
	}
	oS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < oS {
		goto A
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = oT
	if oT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
A:
	if bK == 0 {
		goto B
	}
	oU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < oU {
		goto B
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = oV
	if oV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
B:
	if bJ == 0 {
		goto C
	}
	oW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < oW {
		goto C
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = oX
	if oX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
C:
	if bI == 0 {
		goto D
	}
	oY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oY {
		goto D
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = oZ
	if oZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
D:
	if bH == 0 {
		goto E
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < o0 {
		goto E
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = o1
	if o1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
E:
	if bG == 0 {
		goto F
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < o2 {
		goto F
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = o3
	if o3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
F:
	if bF == 0 {
		goto G
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < o4 {
		goto G
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = o5
	if o5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
G:
	if bE == 0 {
		aX = bB
		ay = bC
		aY = bD
		goto d
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < o6 {
		aX = bB
		ay = bC
		aY = bD
		goto d
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = o7
	if o7 != 0 {
		aX = bB
		ay = bC
		aY = bD
		goto d
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	aX = bB
	ay = bC
	aY = bD
	goto d
cu:
	gt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gt {
		goto an
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gu
	if gu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
an:
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if gs != 1 {
		goto cz
	}
	pn = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[69])))
	if dl == 0 {
		goto cA
	}
	po = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, l0, gv)
	a = m.M
	as = po
cB:
	if as != 0 {
		goto cC
	}
	di = 386
	dj = n
	goto h
cz:
	pu = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[70])))
	if dl == 0 {
		goto cD
	}
	pv = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, l0, gC)
	a = m.M
	az = pv
cE:
	if az != 0 {
		goto cF
	}
	di = 387
	dj = n
	goto h
cA:
	pp = m.Env.PyObject_GetAttr(m, l0, gv)
	a = m.M
	as = pp
	goto cB
cC:
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+52))
	gy = *(*int32)(unsafe.Add(a, uint32(gw)+56))
	if gy == 0 {
		goto ao
	}
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	if gz == 0 {
		goto ao
	}
	pq = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, as, d9)
	a = m.M
	bN = pq
ap:
	if bN != 0 {
		goto cG
	}
	fh = as
	fi = d8
	fj = 386
	goto ai
ao:
	if gx == 0 {
		goto cH
	}
	pr = *(*int32)(unsafe.Add(a, uint32(gx)+12))
	if pr != 0 {
		ps = Fn8405(m, as, d9)
		a = m.M
		bN = ps
		goto ap
	}
cH:
	pt = Fn8406(m, as, d9)
	a = m.M
	bN = pt
	goto ap
cG:
	gA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gA {
		aX = b
		ay = n
		aY = bN
		goto d
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gB
	if gB != 0 {
		aX = b
		ay = n
		aY = bN
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aX = b
	ay = n
	aY = bN
	goto d
cD:
	pw = m.Env.PyObject_GetAttr(m, l0, gC)
	a = m.M
	az = pw
	goto cE
cF:
	gD = *(*int32)(unsafe.Add(a, uint32(az)+4))
	px = m.G9
	py = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[69])))
	if gD == px {
		goto cI
	}
	pz = m.G10
	if gD != pz {
		goto cJ
	}
cI:
	pA = Fn8371(m, az, gE)
	a = m.M
	at = pA
cK:
	if at != 0 {
		goto cL
	}
	q = 0
	L = q
	N = q
	O = q
	P = q
	Q = q
	R = 387
	S = az
	T = q
	U = q
	V = q
	W = q
	X = q
	Y = q
	Z = q
	aa = q
	ab = q
	ac = q
	ad = q
	ae = q
	af = q
	goto c
cJ:
	pB = m.Env.PyObject_GetItem(m, az, gE)
	a = m.M
	at = pB
	goto cK
cL:
	gF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gF {
		goto aq
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gG
	if gG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	ea = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+52))
	gJ = *(*int32)(unsafe.Add(a, uint32(gH)+56))
	if gJ == 0 {
		goto ar
	}
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	if gK == 0 {
		goto ar
	}
	pC = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, at, ea)
	a = m.M
	h = pC
as:
	if h != 0 {
		goto cM
	}
	fh = at
	fi = 0
	fj = 387
	goto ai
ar:
	if gI == 0 {
		goto cN
	}
	pD = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	if pD != 0 {
		pE = Fn8405(m, at, ea)
		a = m.M
		h = pE
		goto as
	}
cN:
	pF = Fn8406(m, at, ea)
	a = m.M
	h = pF
	goto as
cM:
	gL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gL {
		goto at
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gM
	if gM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
at:
	cc = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[71])))
	pH = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[72])))
	pI = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[73])))
	pJ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[74])))
	f = Fn8155(m, cc+843760, 8, pG, n, pH, pI, pJ)
	a = m.M
	if f != 0 {
		goto cO
	}
	gO = 389
	gP = 0
cP:
	a0 = 0
	mW = gO
	mX = gP
	mY = a0
	mZ = a0
	m0 = a0
	m1 = a0
	m2 = a0
	m3 = a0
	m4 = a0
cQ:
	m5 = m.G1
	Fn8161(m, m5+48538, mW, m5+1010)
	a = m.M
	c5 = b
	c6 = n
	c7 = h
	c8 = 0
	c9 = mX
	da = mY
	db = mZ
	dc = m0
	dd = m1
	de = m2
	df = m3
	dg = m4
	dh = f
	goto am
au:
	cO = 0
	fU = nJ
	fV = cO
	fW = cO
	fX = h
	fY = 393
	fZ = nK
	f0 = cO
	f1 = cO
	f2 = cO
	f3 = nL
	f4 = nM
	f5 = nN
	f6 = nO
	f7 = nP
	f8 = nQ
	f9 = nR
	ga = nS
	gb = j
	gc = f
	goto cx
av:
	L = nA
	N = nB
	O = nC
	P = nD
	Q = h
	R = nE
	S = nF
	T = nG
	U = nH
	V = nI
	W = k
	X = e
	Y = i
	Z = r
	aa = t
	ab = A
	ac = d
	ad = c
	ae = j
	af = f
	goto c
aw:
	bY = 0
	nA = bY
	nB = el
	nC = bY
	nD = bY
	nE = 394
	nF = o
	nG = bY
	nH = bY
	nI = bY
	goto av
ax:
	L = 0
	N = nt
	O = nu
	P = nv
	Q = h
	R = nw
	S = o
	T = nx
	U = ny
	V = nz
	W = k
	X = e
	Y = i
	Z = r
	aa = t
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
ay:
	cN = 0
	nt = el
	nu = cN
	nv = cN
	nw = 395
	nx = cN
	ny = cN
	nz = cN
	goto ax
az:
	dG = ns
	dH = h
	dI = 395
	dJ = o
	dK = k
	dL = e
	dM = l
	dN = d
	dO = j
	dP = f
	dQ = c
	dR = t
	dS = r
	dT = i
	goto p
a:
	L = ai
	N = aj
	O = ak
	P = al
	Q = h
	R = am
	S = o
	T = an
	U = ao
	V = ap
	W = k
	X = aq
	Y = i
	Z = g
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
aA:
	ai = 0
	aj = nl
	ak = nm
	al = nn
	am = no
	an = np
	ao = nq
	ap = nr
	aq = e
	goto a
H:
	dF = 0
	nl = fe
	nm = dF
	nn = dF
	no = ff
	np = fg
	nq = dF
	nr = dF
	goto aA
f:
	fe = 0
	ff = bX
	fg = p
	goto H
aB:
	bX = 398
	goto f
aC:
	fd = 0
	nl = ni
	nm = fd
	nn = x
	no = nj
	np = nk
	nq = fd
	nr = fd
	goto aA
aD:
	ni = 0
	nj = 398
	nk = p
	goto aC
aE:
	nU = 0
	nV = aM
	nW = x
	nX = h
	nY = 398
	nZ = o
	n0 = k
	n1 = e
	n2 = l
	n3 = d
	n4 = j
	n5 = f
	n6 = c
	n7 = u
	n8 = g
	n9 = i
	goto cv
I:
	L = 0
	N = e6
	O = e7
	P = e8
	Q = h
	R = e9
	S = o
	T = fa
	U = fb
	V = fc
	W = k
	X = z
	Y = y
	Z = g
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
aF:
	e6 = nc
	e7 = nd
	e8 = 0
	e9 = ne
	fa = nf
	fb = ng
	fc = nh
	goto I
aG:
	nb = 0
	nc = m7
	nd = m8
	ne = m9
	nf = na
	ng = nb
	nh = nb
	goto aF
aH:
	m6 = 0
	m7 = m6
	m8 = m6
	m9 = 407
	na = p
	goto aG
aI:
	e5 = 0
	e6 = e5
	e7 = e5
	e8 = aP
	e9 = cL
	fa = p
	fb = e5
	fc = B
	goto I
cR:
	pK = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[75])))
	gQ = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < gQ {
		cd = eb
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = gQ + 1
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[75])))
	cd = pM
cS:
	gR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pN = m.G9
	pO = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[76])))
	if gR == pN {
		goto cT
	}
	pP = m.G10
	if gR != pP {
		goto cU
	}
cT:
	pQ = Fn8371(m, h, gS)
	a = m.M
	C = pQ
cV:
	if C != 0 {
		goto cW
	}
	aA = 0
	nJ = aA
	nK = cd
	nL = aA
	nM = aA
	nN = aA
	nO = aA
	nP = aA
	nQ = aA
	nR = aA
	nS = aA
	goto au
cO:
	gN = 0
	j = m.Env.PyList_New(m, gN)
	a = m.M
	if j != 0 {
		goto cR
	}
	gO = 392
	gP = gN
	goto cP
cU:
	pR = m.Env.PyObject_GetItem(m, h, gS)
	a = m.M
	C = pR
	goto cV
cW:
	gT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	pS = m.G11
	if gT == pS {
		goto cX
	}
	pT = m.G13
	if gT != pT {
		goto cY
	}
cX:
	gU = *(*int32)(unsafe.Add(a, uint32(C)))
	if gU <= 1073741823 {
		goto cZ
	}
	k = C
	dq = 0
	ce = 0
J:
	g1 = 4
	dr = b + g1
	a2 = 0
	a3 = cd
	a4 = a2
	a5 = a2
	a6 = dq
	a7 = a2
	a8 = a2
	a9 = a2
	ba = a2
	bb = a2
	c = a3
	e = a4
	D = a5
	aB = a6
	t = a7
	r = a8
	i = a9
	A = ba
	E = bb
K:
	if ce != 0 {
		goto c0
	}
	pW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pX = m.G11
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if pW != pX {
		goto c1
	}
	if g2 <= aB {
		goto j
	}
	pY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(pY+aB<<2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if g3 < 1073741824 {
		g5 = g3
		ef = ed
		goto aJ
	}
	eg = ed
aK:
	d = eg
	dx = aB + 1
c2:
	if E == 0 {
		goto L
	}
	hV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hV {
		goto L
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hW
	if hW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	hX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hX {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hX + 1
c3:
	if D == 0 {
		goto M
	}
	hY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hY {
		goto M
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hZ
	if hZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qC = m.G27
	qD = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[77])))
	if h0 != qC {
		goto c4
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ek&1 == 0 {
		goto c5
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < h1 {
		o = bP
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = h1 + 1
	o = bP
aL:
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h6 {
		goto aM
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h7
	if h7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qN = m.G9
	qO = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[78])))
	if h8 == qN {
		goto c6
	}
	qP = m.G10
	if h8 != qP {
		goto c7
	}
c6:
	qQ = Fn8371(m, d, h9)
	a = m.M
	bR = qQ
c8:
	el = 0
	if bR == el {
		goto aw
	}
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	qS = m.G9
	l = Fn8154(m, qS, dr, -2147483647, ia)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ib {
		goto aN
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ic
	if ic != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aN:
	if l == 0 {
		goto aw
	}
	if A == 0 {
		goto N
	}
	id = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < id {
		goto N
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ie
	if ie != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	ig = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[73])))
	em = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[79])))
	qU = *(*int32)(unsafe.Add(a, uint32(em)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, qT, em, qU)
	a = m.M
	if ci == 0 {
		goto c9
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ih {
		aE = ci
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ih + 1
	aE = ci
aO:
	qY = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[80])))
	qZ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	il = *(*int32)(unsafe.Add(a, uint32(qZ)+72))
	if il == 0 {
		goto da
	}
	q0 = m.T0[il].(func(*base.Module, int32, int32) int32)(m, aE, ik)
	a = m.M
	aF = q0
db:
	if aF == 0 {
		ns = aE
		goto az
	}
	im = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < im {
		goto aP
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = in
	if in != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aP:
	q2 = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[81])))
	q3 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(q3)+72))
	if ip == 0 {
		goto dc
	}
	q4 = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, aF, io)
	a = m.M
	aG = q4
dd:
	if aG != 0 {
		goto de
	}
	cj = 0
	nt = cj
	nu = cj
	nv = aF
	nw = 395
	nx = cj
	ny = cj
	nz = cj
	goto ax
aQ:
	if 1073741823 < ec {
		k = dn
		dq = do
		ce = dp
		goto J
	}
	g0 = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g0
	if g0 != 0 {
		k = dn
		dq = do
		ce = dp
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = dn
	dq = do
	ce = dp
	goto J
cY:
	gX = 393
	gY = 0
	dm = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if dm != 0 {
		goto df
	}
	a1 = 0
	dG = C
	dH = h
	dI = gX
	dJ = cd
	dK = a1
	dL = a1
	dM = a1
	dN = a1
	dO = j
	dP = f
	dQ = gY
	dR = a1
	dS = a1
	dT = a1
	goto p
cZ:
	gV = gU + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = gV
	gW = 0
	ec = gV
	dn = C
	do = gW
	dp = gW
	goto aQ
df:
	pU = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(pU)+112))
	if gZ == 0 {
		bO = 0
		dG = C
		dH = h
		dI = gX
		dJ = cd
		dK = dm
		dL = bO
		dM = bO
		dN = bO
		dO = j
		dP = f
		dQ = gY
		dR = bO
		dS = bO
		dT = bO
		goto p
	}
	pV = *(*int32)(unsafe.Add(a, uint32(C)))
	ec = pV
	dn = dm
	do = -1
	dp = gZ
	goto aQ
j:
	g8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g8 {
		goto aR
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g9
	if g9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aR:
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ha {
		goto aS
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hb
	if hb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	hc = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[73])))
	eh = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[79])))
	p3 = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, p2, eh, p3)
	a = m.M
	if cf == 0 {
		goto dg
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hd {
		aC = cf
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hd + 1
	aC = cf
aT:
	p7 = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[82])))
	p8 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(p8)+72))
	if hh == 0 {
		goto dh
	}
	p9 = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, aC, hg)
	a = m.M
	aD = p9
di:
	if aD != 0 {
		goto dj
	}
	dU = b
	dV = aC
	dW = n
	dX = h
	dY = 409
	dZ = e
	d0 = i
	d1 = r
	d2 = t
	d3 = A
	d4 = E
	d5 = D
	d6 = j
	d7 = f
	goto cy
c0:
	g6 = m.T0[ce].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if g6 != 0 {
		d = g6
		dx = aB
		goto c2
	}
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto j
	}
	pZ = m.G15
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = Fn8195(m, g7, p0)
	a = m.M
	if p1 != 0 {
		goto dk
	}
	nJ = 0
	nK = c
	nL = k
	nM = e
	nN = i
	nO = r
	nP = t
	nQ = A
	nR = E
	nS = D
	goto au
aJ:
	*(*int32)(unsafe.Add(a, uint32(ef))) = g5 + 1
	eg = ef
	goto aK
c1:
	if g2 <= aB {
		goto j
	}
	ee = *(*int32)(unsafe.Add(a, uint32(k+16+aB<<2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < g4 {
		eg = ee
		goto aK
	}
	g5 = g4
	ef = ee
	goto aJ
dk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
O:
	bZ = b
	b0 = n
	b1 = h
	c4 = 409
	b2 = e
	b3 = i
	b4 = r
	b5 = t
	b6 = A
	b7 = E
	b8 = D
	b9 = j
	ca = f
	goto i
dg:
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he == 0 {
		goto dl
	}
	p4 = m.G20
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = m.Env.PyErr_GivenExceptionMatches(m, he, p5)
	a = m.M
	if p6 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	hf = Fn8164(m, eh)
	a = m.M
	if hf == 0 {
		goto O
	}
	aC = hf
	goto aT
dh:
	qa = m.Env.PyObject_GetAttr(m, aC, hg)
	a = m.M
	aD = qa
	goto di
dj:
	hi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hi {
		goto aU
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hj
	if hj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aU:
	qb = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	qc = m.G32
	if qb == qc {
		goto dm
	}
	aT = 0
	bc = aD
	ds = -2147483647
	dt = dr
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	ho = 0
	bd = Fn8154(m, bc, dt, ds, ho)
	a = m.M
	if aT == ho {
		goto Q
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hp {
		goto Q
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hq
	if hq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Q:
	hr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hr {
		goto aV
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hs
	if hs != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aV:
	if bd == 0 {
		goto O
	}
	qd = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[83])))
	qe = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(qe)+76))
	if hu == 0 {
		goto dn
	}
	qf = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, f, ht, bd)
	a = m.M
	hv = qf
do:
	hw = 0
	if hw <= hv {
		goto dp
	}
	du = hw
	dv = 409
	dw = bd
R:
	bg = 0
	L = bg
	N = du
	O = bg
	P = bg
	Q = h
	R = dv
	S = dw
	T = bg
	U = bg
	V = bg
	W = bg
	X = e
	Y = i
	Z = r
	aa = t
	ab = A
	ac = E
	ad = D
	ae = j
	af = f
	goto c
dm:
	cg = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hk {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = hk + 1
dq:
	hl = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hl {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hl + 1
dr:
	ei = 2
	hm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hm {
		aT = ch
		bc = cg
		ds = ei
		dt = b
		goto P
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hn
	if hn != 0 {
		aT = ch
		bc = cg
		ds = ei
		dt = b
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	aT = ch
	bc = cg
	ds = ei
	dt = b
	goto P
dn:
	qg = m.Env.PyObject_SetAttr(m, f, ht, bd)
	a = m.M
	hv = qg
	goto do
dp:
	hx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hx {
		goto aW
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hy
	if hy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aW:
	hz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qh = m.G9
	qi = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[84])))
	if hz == qh {
		goto ds
	}
	qj = m.G10
	if hz != qj {
		goto dt
	}
ds:
	qk = Fn8371(m, h, hA)
	a = m.M
	aU = qk
du:
	if aU != 0 {
		goto dv
	}
	ej = 410
aX:
	mW = ej
	mX = e
	mY = i
	mZ = r
	m0 = t
	m1 = A
	m2 = E
	m3 = D
	m4 = j
	goto cQ
dt:
	ql = m.Env.PyObject_GetItem(m, h, hA)
	a = m.M
	aU = ql
	goto du
dv:
	qm = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[85])))
	qn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(qn)+76))
	if hC == 0 {
		goto dw
	}
	qo = m.T0[hC].(func(*base.Module, int32, int32, int32) int32)(m, f, hB, aU)
	a = m.M
	hD = qo
dx:
	hE = 0
	if hE <= hD {
		goto dy
	}
	du = hE
	dv = 410
	dw = aU
	goto R
dw:
	qp = m.Env.PyObject_SetAttr(m, f, hB, aU)
	a = m.M
	hD = qp
	goto dx
dy:
	hF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hF {
		goto aY
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hG
	if hG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aY:
	hH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hH {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hH + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	hI = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qq
	qr = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[87])))
	be = m.Env.PyObject_VectorcallMethod(m, qr, b, int32(-2147483646), int32(0))
	a = m.M
	Fn8127(m, h)
	a = m.M
	if be == 0 {
		ej = 411
		goto aX
	}
	qs = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[88])))
	qt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(qt)+76))
	if hK == 0 {
		goto dA
	}
	qu = m.T0[hK].(func(*base.Module, int32, int32, int32) int32)(m, f, hJ, be)
	a = m.M
	hL = qu
dB:
	hM = 0
	if hM <= hL {
		goto dC
	}
	du = hM
	dv = 411
	dw = be
	goto R
dA:
	qv = m.Env.PyObject_SetAttr(m, f, hJ, be)
	a = m.M
	hL = qv
	goto dB
dC:
	hN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hN {
		goto aZ
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hO
	if hO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aZ:
	qw = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[69])))
	qx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(qx)+72))
	if hQ == 0 {
		goto dD
	}
	qy = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, l0, hP)
	a = m.M
	bf = qy
dE:
	if bf != 0 {
		goto dF
	}
	ej = 412
	goto aX
dD:
	qz = m.Env.PyObject_GetAttr(m, l0, hP)
	a = m.M
	bf = qz
	goto dE
dF:
	hR = 0
	qA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	qB = m.Env.PyObject_SetItem(m, bf, qA, f)
	a = m.M
	if !(hR <= qB) {
		du = hR
		dv = 412
		dw = bf
		goto R
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hS {
		goto a0
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hT
	if hT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a0:
	hU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hU {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hU + 1
dG:
	c5 = b
	c6 = n
	c7 = h
	c8 = f
	c9 = e
	da = i
	db = r
	dc = t
	dd = A
	de = E
	df = D
	dg = j
	dh = f
	goto am
g:
	if bQ != 0 {
		o = bQ
		goto aL
	}
	bh = 0
	nA = bh
	nB = bh
	nC = bh
	nD = bh
	nE = 393
	nF = c
	nG = bh
	nH = bh
	nI = bh
	goto av
dH:
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h2 != 0 {
		goto dI
	}
	h5 = h4
dJ:
	qM = m.Env.PyLong_FromLong(m, h5+1)
	a = m.M
	bQ = qM
	goto g
c4:
	qJ = m.G25
	if h0 != qJ {
		goto dK
	}
	uA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	qK = m.Env.PyFloat_FromDouble(m, base.F64_add(uA, float64(1)))
	a = m.M
	bQ = qK
	goto g
c5:
	h2 = ek & 2
	h3 = int32(uint32(ek) >> 3)
	if h3 == 1 {
		goto dH
	}
	if h3 != 2 {
		goto dL
	}
	uy = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	uz = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	pb = uy<<30 | uz
	if h2 != 0 {
		goto dM
	}
	pc = pb
dN:
	qE = m.Env.PyLong_FromLongLong(m, pc+1)
	a = m.M
	bQ = qE
	goto g
dL:
	qF = m.G27
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+48))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = m.T0[qH].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	bQ = qI
	goto g
dM:
	pc = 0 - pb
	goto dN
dK:
	qL = m.Env.PyNumber_Add(m, c, bP)
	a = m.M
	bQ = qL
	goto g
dI:
	h5 = 0 - h4
	goto dJ
c7:
	qR = m.Env.PyObject_GetItem(m, d, h9)
	a = m.M
	bR = qR
	goto c8
c9:
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii == 0 {
		goto dO
	}
	qV = m.G20
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = m.Env.PyErr_GivenExceptionMatches(m, ii, qW)
	a = m.M
	if qX == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	ij = Fn8164(m, em)
	a = m.M
	if ij == 0 {
		goto ay
	}
	aE = ij
	goto aO
da:
	q1 = m.Env.PyObject_GetAttr(m, aE, ik)
	a = m.M
	aF = q1
	goto db
dc:
	q5 = m.Env.PyObject_GetAttr(m, aF, io)
	a = m.M
	aG = q5
	goto dd
de:
	iq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iq {
		goto a1
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ir
	if ir != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a1:
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[89])))
	q8 = m.Env.PyDict_Pop(m, l, q7, b)
	a = m.M
	if q8 != 0 {
		goto dP
	}
	is = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < is {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = is + 1
dQ:
	u = aG
dR:
	iu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iu {
		goto a2
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iv
	if iv != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a2:
	if t == 0 {
		goto S
	}
	iw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iw {
		goto S
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ix
	if ix != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	iy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q9 = m.G9
	ra = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[90])))
	if iy == q9 {
		goto dS
	}
	rb = m.G10
	if iy != rb {
		goto dT
	}
dS:
	rc = Fn8371(m, d, iz)
	a = m.M
	g = rc
dU:
	p = 0
	if g != 0 {
		goto dV
	}
	bS = 0
	L = bS
	N = bS
	O = bS
	P = bS
	Q = h
	R = 396
	S = o
	T = p
	U = bS
	V = bS
	W = k
	X = e
	Y = i
	Z = r
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
dP:
	it = *(*int32)(unsafe.Add(a, uint32(b)))
	if it == 0 {
		ns = aG
		goto az
	}
	u = it
	goto dR
dT:
	rd = m.Env.PyObject_GetItem(m, d, iz)
	a = m.M
	g = rd
	goto dU
dV:
	if r == 0 {
		goto T
	}
	iA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iA {
		goto T
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iB
	if iB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	re = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[91])))
	rf = m.G5
	if ck != rf {
		goto dW
	}
	rg = m.G5
	if g != rg {
		goto k
	}
U:
	k1 = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[73])))
	eO = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[92])))
	to = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, tn, eO, to)
	a = m.M
	if cE == 0 {
		goto dX
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < k2 {
		x = cE
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = k2 + 1
	x = cE
a3:
	k5 = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[73])))
	eP = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[93])))
	tt = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, ts, eP, tt)
	a = m.M
	if cF == 0 {
		goto dY
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < k6 {
		aM = cF
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = k6 + 1
	aM = cF
a4:
	k9 = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[73])))
	eQ = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[94])))
	ty = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, tx, eQ, ty)
	a = m.M
	if cG == 0 {
		goto dZ
	}
	la = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < la {
		aN = cG
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = la + 1
	aN = cG
a5:
	tC = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[95])))
	tD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	le = *(*int32)(unsafe.Add(a, uint32(tD)+72))
	if le == 0 {
		goto d0
	}
	tE = m.T0[le].(func(*base.Module, int32, int32) int32)(m, aN, ld)
	a = m.M
	ah = tE
d1:
	cH = 398
	if ah != 0 {
		goto d2
	}
	lf = 0
	oa = lf
	ob = aM
	oc = x
	od = h
	oe = cH
	of = o
	og = aN
	oh = k
	oi = e
	oj = l
	ok = d
	ol = j
	om = f
	on = c
	oo = u
	op = g
	oq = i
	or = lf
	goto cw
d3:
	mb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mb {
		goto a6
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mc
	if mc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a6:
	md = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[73])))
	e2 = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[79])))
	uh = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, ug, e2, uh)
	a = m.M
	if cM == 0 {
		goto d4
	}
	me = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < me {
		aQ = cM
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = me + 1
	aQ = cM
a7:
	ul = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[80])))
	um = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(um)+72))
	if mi == 0 {
		goto d5
	}
	un = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, aQ, mh)
	a = m.M
	aR = un
d6:
	if aR != 0 {
		goto d7
	}
	mL = aQ
	mM = 0
	mN = aP
	mO = p
	mP = B
d8:
	mQ = 0
	L = mL
	N = mM
	O = mQ
	P = mN
	Q = h
	R = cL
	S = o
	T = mO
	U = mQ
	V = mP
	W = k
	X = z
	Y = y
	Z = g
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
a8:
	L = l6
	N = l7
	O = l8
	P = 0
	Q = h
	R = cL
	S = o
	T = p
	U = l9
	V = ma
	W = k
	X = z
	Y = y
	Z = g
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
V:
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[96])))
	aP = m.Env.PyUnicode_Concat(m, uf, bq)
	a = m.M
	if aP != 0 {
		goto d3
	}
	e1 = 0
	l6 = bq
	l7 = e1
	l8 = e1
	l9 = e1
	ma = B
	goto a8
a9:
	fB = 0
	fC = lW
	fD = lX
	cP = lY
	fE = lZ
	fF = h
	fG = l2
	fH = o
	fI = l3
	fJ = k
	fK = l4
	fL = l
	fM = d
	fN = j
	fO = f
	fP = c
	fQ = u
	fR = g
	fS = i
	fT = l5
	goto ak
b:
	lN = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[73])))
	eY = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[79])))
	tU = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, tT, eY, tU)
	a = m.M
	if cK == 0 {
		goto d9
	}
	lO = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lO {
		aO = cK
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = lO + 1
	aO = cK
ba:
	tY = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[80])))
	tZ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(tZ)+72))
	if lS == 0 {
		goto ea
	}
	t0 = m.T0[lS].(func(*base.Module, int32, int32) int32)(m, aO, lR)
	a = m.M
	B = t0
eb:
	cL = 407
	if B != 0 {
		goto ec
	}
	dB = 0
	l6 = aO
	l7 = dB
	l8 = dB
	l9 = dB
	ma = dB
	goto a8
W:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	z = eW
	y = eX
	goto b
X:
	fe = eM
	ff = eN
	fg = 0
	goto H
bb:
	if iG != 0 {
		goto U
	}
	rq = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[97])))
	rr = m.G5
	if cl != rr {
		goto ed
	}
	rs = m.G5
	if g != rs {
		goto l
	}
Y:
	rC = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[98])))
	rD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(rD)+72))
	if iN == 0 {
		goto ee
	}
	rE = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, l0, iM)
	a = m.M
	ag = rE
ef:
	er = 400
	if ag == 0 {
		bX = er
		goto f
	}
	iO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rG = m.G9
	rH = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[99])))
	if iO == rG {
		goto eg
	}
	rI = m.G10
	if iO != rI {
		goto eh
	}
eg:
	rJ = Fn8371(m, d, iP)
	a = m.M
	aJ = rJ
ei:
	if aJ == 0 {
		jE = ag
		jF = er
		goto bc
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+52))
	iS = *(*int32)(unsafe.Add(a, uint32(iQ)+56))
	if iS == 0 {
		goto bd
	}
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	if iT == 0 {
		goto bd
	}
	rL = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, ag, aJ)
	a = m.M
	F = rL
be:
	if F == 0 {
		eI = ag
		eJ = aJ
		eK = er
		eL = p
		goto Z
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iU {
		goto bf
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iV
	if iV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bf:
	iW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iW {
		goto bg
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iX
	if iX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bg:
	if e == 0 {
		goto aa
	}
	iY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iY {
		goto aa
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iZ
	if iZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	i0 = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[73])))
	es = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[92])))
	rQ = *(*int32)(unsafe.Add(a, uint32(es)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, rP, es, rQ)
	a = m.M
	if cm == 0 {
		goto ej
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < i1 {
		v = cm
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = i1 + 1
	v = cm
bh:
	i4 = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[73])))
	et = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[93])))
	rV = *(*int32)(unsafe.Add(a, uint32(et)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, rU, et, rV)
	a = m.M
	if cn == 0 {
		goto ek
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < i5 {
		J = cn
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = i5 + 1
	J = cn
bi:
	i8 = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[73])))
	eu = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[94])))
	r0 = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, rZ, eu, r0)
	a = m.M
	if co == 0 {
		goto el
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < i9 {
		aK = co
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = i9 + 1
	aK = co
bj:
	r4 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[100])))
	r5 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(r5)+72))
	if jd == 0 {
		goto em
	}
	r6 = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, aK, jc)
	a = m.M
	G = r6
en:
	bi = 401
	if G != 0 {
		goto eo
	}
	kX = J
	kY = 0
	kZ = bi
	k0 = aK
ep:
	cx = kX
	cy = kY
	cz = v
	cA = kZ
	cB = p
	cC = k0
	cD = 0
m:
	ai = 0
	aj = cx
	ak = cy
	al = cz
	am = cA
	an = cB
	ao = cC
	ap = cD
	aq = F
	goto a
k:
	iC = 397
	aH = m.Env.PyObject_RichCompare(m, g, ck, int32(2))
	a = m.M
	if aH == 0 {
		bX = iC
		goto f
	}
	rl = m.G26
	if aH == rl {
		goto bk
	}
	rm = m.G14
	if aH == rm {
		goto bk
	}
	rn = m.G5
	if aH != rn {
		goto eq
	}
bk:
	ro = m.G26
	eo = base.B2i32(aH == ro)
er:
	iD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iD {
		goto bl
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iE
	if iE != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bl:
	iF = 0
	if eo < iF {
		eM = iF
		eN = iC
		goto X
	}
	iG = eo
	goto bb
dW:
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rh = m.G25
	if en == rh {
		goto k
	}
	ri = m.G27
	if en != ri {
		goto es
	}
	if g == ck {
		goto U
	}
	goto k
es:
	rj = m.G33
	if en != rj {
		goto k
	}
	if g == ck {
		goto U
	}
	rk = m.Env.PyUnicode_Equal(m, g, ck)
	a = m.M
	iG = base.B2i32(rk != 0)
	goto bb
eq:
	rp = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	eo = rp
	goto er
Z:
	dA = 0
	ai = eI
	aj = eJ
	ak = dA
	al = dA
	am = eK
	an = eL
	ao = dA
	ap = dA
	aq = e
	goto a
bm:
	cw = 0
	cx = cw
	cy = cw
	cz = cw
	cA = 401
	cB = p
	cC = cw
	cD = cw
	goto m
ab:
	kW = 0
	kX = eG
	kY = kW
	kZ = eH
	k0 = kW
	goto ep
bn:
	eG = 0
	eH = 401
	goto ab
bo:
	eG = J
	eH = 401
	goto ab
bp:
	kV = 0
	cx = kT
	cy = kV
	cz = v
	cA = bi
	cB = p
	cC = kV
	cD = kU
	goto m
bq:
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if kn != 0 {
		goto et
	}
	if 1073741823 < bm {
		goto br
	}
	ko = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ko
	if ko != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
br:
	kp = 0
	aW = m.Env.PyList_New(m, kp)
	a = m.M
	if aW != 0 {
		goto eu
	}
	kq = 0
	cx = J
	cy = kp
	cz = v
	cA = bi
	cB = kq
	cC = kq
	cD = G
	goto m
bs:
	bX = 405
	goto f
ev:
	jG = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[73])))
	ey = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[101])))
	sH = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, sG, ey, sH)
	a = m.M
	if cr == 0 {
		goto ew
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jH {
		au = cr
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = jH + 1
	au = cr
bt:
	jK = *(*int32)(unsafe.Add(a, uint32(au)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+52))
	jM = *(*int32)(unsafe.Add(a, uint32(jK)+56))
	if jM == 0 {
		goto bu
	}
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	if jN == 0 {
		goto bu
	}
	sL = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, au, g)
	a = m.M
	H = sL
bv:
	if H == 0 {
		ki = au
		goto bw
	}
	jO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jO {
		goto bx
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jP
	if jP != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bx:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K != 0 {
		goto ex
	}
	ez = 0
	ai = s
	aj = ez
	ak = ez
	al = H
	am = aV
	an = p
	ao = ez
	ap = bj
	aq = e
	goto a
bc:
	eI = jE
	eJ = 0
	eK = jF
	eL = p
	goto Z
ey:
	se = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[102])))
	sf = m.G5
	if cp != sf {
		goto ez
	}
	sg = m.G5
	if g != sg {
		goto n
	}
ac:
	js = 0
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[103])))
	ss = m.G14
	st = m.Env.PyDict_SetItem(m, l, sr, ss)
	a = m.M
	if js <= st {
		goto by
	}
	fe = js
	ff = 404
	fg = 0
	goto H
bz:
	if iL == 0 {
		goto ey
	}
	goto Y
l:
	iH = 399
	aI = m.Env.PyObject_RichCompare(m, g, cl, int32(2))
	a = m.M
	if aI == 0 {
		bX = iH
		goto f
	}
	rx = m.G26
	if aI == rx {
		goto bA
	}
	ry = m.G14
	if aI == ry {
		goto bA
	}
	rz = m.G5
	if aI != rz {
		goto eA
	}
bA:
	rA = m.G26
	eq = base.B2i32(aI == rA)
eB:
	iI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iI {
		goto bB
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iJ
	if iJ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bB:
	iK = 0
	if eq < iK {
		eM = iK
		eN = iH
		goto X
	}
	iL = eq
	goto bz
ed:
	ep = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rt = m.G25
	if ep == rt {
		goto l
	}
	ru = m.G27
	if ep != ru {
		goto eC
	}
	if g == cl {
		goto Y
	}
	goto l
eC:
	rv = m.G33
	if ep != rv {
		goto l
	}
	if g == cl {
		goto Y
	}
	rw = m.Env.PyUnicode_Equal(m, g, cl)
	a = m.M
	iL = base.B2i32(rw != 0)
	goto bz
eA:
	rB = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	eq = rB
	goto eB
ee:
	rF = m.Env.PyObject_GetAttr(m, l0, iM)
	a = m.M
	ag = rF
	goto ef
eh:
	rK = m.Env.PyObject_GetItem(m, d, iP)
	a = m.M
	aJ = rK
	goto ei
bd:
	if iR == 0 {
		goto eD
	}
	rM = *(*int32)(unsafe.Add(a, uint32(iR)+12))
	if rM != 0 {
		rN = Fn8405(m, ag, aJ)
		a = m.M
		F = rN
		goto be
	}
eD:
	rO = Fn8406(m, ag, aJ)
	a = m.M
	F = rO
	goto be
ej:
	i2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i2 == 0 {
		goto eE
	}
	rR = m.G20
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	rT = m.Env.PyErr_GivenExceptionMatches(m, i2, rS)
	a = m.M
	if rT == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eE:
	i3 = Fn8164(m, es)
	a = m.M
	if i3 == 0 {
		goto bm
	}
	v = i3
	goto bh
ek:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto eF
	}
	rW = m.G20
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = m.Env.PyErr_GivenExceptionMatches(m, i6, rX)
	a = m.M
	if rY == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eF:
	i7 = Fn8164(m, et)
	a = m.M
	if i7 == 0 {
		goto bn
	}
	J = i7
	goto bi
el:
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja == 0 {
		goto eG
	}
	r1 = m.G20
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	r3 = m.Env.PyErr_GivenExceptionMatches(m, ja, r2)
	a = m.M
	if r3 == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eG:
	jb = Fn8164(m, eu)
	a = m.M
	if jb == 0 {
		goto bo
	}
	aK = jb
	goto bj
em:
	r7 = m.Env.PyObject_GetAttr(m, aK, jc)
	a = m.M
	G = r7
	goto en
eo:
	je = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < je {
		goto bC
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jf
	if jf != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bC:
	jg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jg {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jg + 1
eH:
	jh = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	w = m.Env.PyObject_VectorcallMethod(m, r9, b, int32(-2147483646), int32(0))
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ji {
		goto bD
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jj
	if jj != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bD:
	if w == 0 {
		kT = J
		kU = G
		goto bp
	}
	sa = m.G26
	if w == sa {
		goto bE
	}
	sb = m.G14
	if w == sb {
		goto bE
	}
	sc = m.G5
	if w != sc {
		goto eI
	}
bE:
	sd = m.G26
	kn = base.B2i32(w == sd)
	goto bq
eI:
	jk = 0
	jl = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if jk <= jl {
		kn = jl
		goto bq
	}
	jm = 0
	ai = jk
	aj = J
	ak = w
	al = v
	am = bi
	an = jm
	ao = jm
	ap = G
	aq = F
	goto a
by:
	jt = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[73])))
	ex = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[92])))
	sv = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, su, ex, sv)
	a = m.M
	if cq == 0 {
		goto eJ
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ju {
		s = cq
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = ju + 1
	s = cq
bF:
	jx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jx {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jx + 1
eK:
	jy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sz = m.G9
	sA = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[105])))
	if jy == sz {
		goto eL
	}
	sB = m.G10
	if jy != sB {
		goto eM
	}
eL:
	sC = Fn8371(m, d, jz)
	a = m.M
	bT = sC
eN:
	aV = 405
	if bT != 0 {
		goto eO
	}
	dy = 0
	ai = s
	aj = dy
	ak = dy
	al = l0
	am = aV
	an = p
	ao = dy
	ap = dy
	aq = e
	goto a
bG:
	if jr == 0 {
		goto by
	}
	goto ac
n:
	jn = 403
	aL = m.Env.PyObject_RichCompare(m, g, cp, int32(2))
	a = m.M
	if aL == 0 {
		bX = jn
		goto f
	}
	sl = m.G26
	if aL == sl {
		goto bH
	}
	sm = m.G14
	if aL == sm {
		goto bH
	}
	sn = m.G5
	if aL != sn {
		goto eP
	}
bH:
	so = m.G26
	ew = base.B2i32(aL == so)
eQ:
	jo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jo {
		goto bI
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jp
	if jp != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bI:
	jq = 0
	if ew < jq {
		eM = jq
		eN = jn
		goto X
	}
	jr = ew
	goto bG
ez:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+4))
	sh = m.G25
	if ev == sh {
		goto n
	}
	si = m.G27
	if ev != si {
		goto eR
	}
	if g == cp {
		goto ac
	}
	goto n
eR:
	sj = m.G33
	if ev != sj {
		goto n
	}
	if g == cp {
		goto ac
	}
	sk = m.Env.PyUnicode_Equal(m, g, cp)
	a = m.M
	jr = base.B2i32(sk != 0)
	goto bG
eP:
	sp = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	ew = sp
	goto eQ
eJ:
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv == 0 {
		goto eS
	}
	sw = m.G20
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.Env.PyErr_GivenExceptionMatches(m, jv, sx)
	a = m.M
	if sy == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eS:
	jw = Fn8164(m, ex)
	a = m.M
	if jw == 0 {
		goto bs
	}
	s = jw
	goto bF
eM:
	sD = m.Env.PyObject_GetItem(m, d, jz)
	a = m.M
	bT = sD
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bT
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	bj = m.Env.PyObject_VectorcallMethod(m, sF, b, int32(-2147483646), int32(0))
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jA {
		goto bJ
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = jB
	if jB != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bJ:
	jC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jC {
		goto bK
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jD
	if jD != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bK:
	if bj != 0 {
		goto ev
	}
	jE = s
	jF = aV
	goto bc
bL:
	km = 0
	ai = s
	aj = kj
	ak = kk
	al = km
	am = aV
	an = kl
	ao = km
	ap = bj
	aq = e
	goto a
bw:
	kj = ki
	kk = 0
	kl = p
	goto bL
bM:
	ki = 0
	goto bw
ew:
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI == 0 {
		goto eT
	}
	sI = m.G20
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_GivenExceptionMatches(m, jI, sJ)
	a = m.M
	if sK == 0 {
		goto bM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eT:
	jJ = Fn8164(m, ey)
	a = m.M
	if jJ == 0 {
		goto bM
	}
	au = jJ
	goto bt
bu:
	if jL == 0 {
		goto eU
	}
	sM = *(*int32)(unsafe.Add(a, uint32(jL)+12))
	if sM != 0 {
		sN = Fn8405(m, au, g)
		a = m.M
		H = sN
		goto bv
	}
eU:
	sO = Fn8406(m, au, g)
	a = m.M
	H = sO
	goto bv
ex:
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sP = m.G9
	sQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[84])))
	if jQ == sP {
		goto eV
	}
	sR = m.G10
	if jQ != sR {
		goto eW
	}
eV:
	sS = Fn8371(m, d, jR)
	a = m.M
	bk = sS
eX:
	if bk != 0 {
		goto eY
	}
	jS = 0
	ai = s
	aj = jS
	ak = K
	al = H
	am = aV
	an = p
	ao = jS
	ap = bj
	aq = e
	goto a
eW:
	sT = m.Env.PyObject_GetItem(m, d, jR)
	a = m.M
	bk = sT
	goto eX
eY:
	jT = 0
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[106])))
	sW = m.Env.PyDict_SetItem(m, K, sV, bk)
	a = m.M
	if !(jT <= sW) {
		ai = s
		aj = jT
		ak = K
		al = H
		am = aV
		an = 0
		ao = bk
		ap = bj
		aq = e
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jU {
		goto bN
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jV
	if jV != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bN:
	eA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(eA)+84))
	sY = m.G10
	if eA == sY {
		goto bO
	}
	if sX&536870912 != 0 {
		goto bO
	}
	sZ = m.G10
	s0 = m.Env.PyType_IsSubtype(m, eA, sZ)
	a = m.M
	if s0 == 0 {
		goto eZ
	}
bO:
	s1 = Fn8422(m, K, l)
	a = m.M
	jW = s1
e0:
	jX = 0
	if jW < jX {
		goto o
	}
	s3 = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[107])))
	s4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(s4)+64))
	if jZ == 0 {
		goto e1
	}
	s5 = m.G1
	s6 = m.Env.Py_EnterRecursiveCall(m, s5+14034)
	a = m.M
	if s6 != 0 {
		goto o
	}
	j0 = m.T0[jZ].(func(*base.Module, int32, int32, int32) int32)(m, H, jY, K)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if j0 != 0 {
		eB = j0
		goto bP
	}
	s7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s7 != 0 {
		goto o
	}
	s8 = m.G1
	s9 = m.G24
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	m.Env.PyErr_SetString(m, ta, s8+53068)
	a = m.M
o:
	kh = 0
	ai = s
	aj = K
	ak = jX
	al = H
	am = aV
	an = kh
	ao = kh
	ap = bj
	aq = e
	goto a
eZ:
	s2 = Fn8423(m, K, l)
	a = m.M
	jW = s2
	goto e0
bP:
	j2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < j2 {
		goto bQ
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = j3
	if j3 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bQ:
	j4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < j4 {
		goto bR
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = j5
	if j5 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bR:
	av = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if av != 0 {
		goto e2
	}
	j6 = 0
	kj = j6
	kk = eB
	kl = j6
	goto bL
e1:
	j1 = m.Env.PyObject_Call(m, H, jY, K)
	a = m.M
	if j1 == 0 {
		goto o
	}
	eB = j1
	goto bP
e2:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = eB
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = bj
	j7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+52))
	j9 = *(*int32)(unsafe.Add(a, uint32(j7)+56))
	if j9 == 0 {
		goto bS
	}
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	if ka == 0 {
		goto bS
	}
	tb = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, s, av)
	a = m.M
	bl = tb
bT:
	if bl != 0 {
		goto e3
	}
	eI = s
	eJ = av
	eK = aV
	eL = 0
	goto Z
bS:
	if j8 == 0 {
		goto e4
	}
	tc = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	if tc != 0 {
		td = Fn8405(m, s, av)
		a = m.M
		bl = td
		goto bT
	}
e4:
	te = Fn8406(m, s, av)
	a = m.M
	bl = te
	goto bT
e3:
	kb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kb {
		goto bU
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kc
	if kc != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bU:
	kd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kd {
		goto bV
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ke
	if ke != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bV:
	if i == 0 {
		z = e
		y = bl
		goto b
	}
	kf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kf {
		z = e
		y = bl
		goto b
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kg
	if kg != 0 {
		z = e
		y = bl
		goto b
	}
	eW = e
	eX = bl
	goto W
e:
	tf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	tg = m.G32
	if tf != tg {
		goto e5
	}
	dz = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+12))
	kr = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kr {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = kr + 1
e6:
	ks = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < ks {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = ks + 1
e7:
	kt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kt {
		goto bW
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ku
	if ku != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	th = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[108])))
	if kv == 0 {
		goto e8
	}
	kx = b
	cu = ct
	bn = kv
	ky = 2
	cv = dz
e9:
	kz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kz {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = kz + 1
fa:
	eE = m.Env.PyObject_Vectorcall(m, cv, kx, ky, bn)
	a = m.M
	if cu == 0 {
		goto ad
	}
	kA = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kA {
		goto ad
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kB
	if kB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ad:
	kC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kC {
		goto bX
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kD
	if kD != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bX:
	kE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kE {
		goto bY
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = kF
	if kF != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bY:
	kG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kG {
		goto bZ
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kH
	if kH != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bZ:
	if eE == 0 {
		eG = J
		eH = bi
		goto ab
	}
	aw = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aw != 0 {
		goto fb
	}
	eF = 0
	ai = eE
	aj = J
	ak = eF
	al = v
	am = bi
	an = p
	ao = eF
	ap = eF
	aq = F
	goto a
b0:
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
	I = eC
	goto e
eu:
	cs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cs {
		I = aW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cs + 1
	if cs == 1073741823 {
		I = aW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cs
	if cs != 0 {
		I = aW
		goto e
	}
	eC = aW
	goto b0
et:
	if 1073741823 < bm {
		I = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bm + 1
	if bm == 1073741823 {
		I = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	if bm == 0 {
		eC = w
		goto b0
	}
	I = w
	goto e
fc:
	kS = 0
	cx = J
	cy = kS
	cz = v
	cA = bi
	cB = kS
	cC = I
	cD = G
	goto m
e8:
	lW = 0
	lX = J
	lY = ct
	lZ = v
	l2 = 401
	l3 = I
	l4 = F
	l5 = dz
	goto a9
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	ti = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[108])))
	if kw == eD {
		goto fc
	}
	kx = dr
	cu = eD
	bn = kw
	ky = -2147483647
	cv = G
	goto e9
fb:
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = eE
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = J
	kI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+52))
	kK = *(*int32)(unsafe.Add(a, uint32(kI)+56))
	if kK == 0 {
		goto b1
	}
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+4))
	if kL == 0 {
		goto b1
	}
	tj = m.T0[kL].(func(*base.Module, int32, int32) int32)(m, v, aw)
	a = m.M
	bo = tj
b2:
	if bo != 0 {
		goto fd
	}
	kT = 0
	kU = aw
	goto bp
b1:
	if kJ == 0 {
		goto fe
	}
	tk = *(*int32)(unsafe.Add(a, uint32(kJ)+12))
	if tk != 0 {
		tl = Fn8405(m, v, aw)
		a = m.M
		bo = tl
		goto b2
	}
fe:
	tm = Fn8406(m, v, aw)
	a = m.M
	bo = tm
	goto b2
fd:
	kM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kM {
		goto b3
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kN
	if kN != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
b3:
	kO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kO {
		goto b4
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kP
	if kP != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
b4:
	if i == 0 {
		z = F
		y = bo
		goto b
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(kQ <= 1073741823) {
		z = F
		y = bo
		goto b
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kR
	if kR == 0 {
		eW = F
		eX = bo
		goto W
	}
	z = F
	y = bo
	goto b
dX:
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 == 0 {
		goto ff
	}
	tp = m.G20
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	tr = m.Env.PyErr_GivenExceptionMatches(m, k3, tq)
	a = m.M
	if tr == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ff:
	k4 = Fn8164(m, eO)
	a = m.M
	if k4 == 0 {
		goto aB
	}
	x = k4
	goto a3
dY:
	k7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k7 == 0 {
		goto fg
	}
	tu = m.G20
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	tw = m.Env.PyErr_GivenExceptionMatches(m, k7, tv)
	a = m.M
	if tw == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fg:
	k8 = Fn8164(m, eP)
	a = m.M
	if k8 == 0 {
		goto aD
	}
	aM = k8
	goto a4
dZ:
	lb = m.Env.PyErr_Occurred(m)
	a = m.M
	if lb == 0 {
		goto fh
	}
	tz = m.G20
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = m.Env.PyErr_GivenExceptionMatches(m, lb, tA)
	a = m.M
	if tB == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fh:
	lc = Fn8164(m, eQ)
	a = m.M
	if lc == 0 {
		goto aE
	}
	aN = lc
	goto a5
d0:
	tF = m.Env.PyObject_GetAttr(m, aN, ld)
	a = m.M
	ah = tF
	goto d1
d2:
	lg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lg {
		goto b5
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lh
	if lh != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b5:
	li = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < li {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = li + 1
fi:
	lj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tG = m.G9
	tH = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[109])))
	if lj == tG {
		goto fj
	}
	tI = m.G10
	if lj != tI {
		goto fk
	}
fj:
	tJ = Fn8371(m, d, lk)
	a = m.M
	bU = tJ
fl:
	if bU != 0 {
		goto fm
	}
	eR = 0
	fB = l0
	fC = eR
	fD = ah
	cP = aM
	fE = x
	fF = h
	fG = cH
	fH = o
	fI = eR
	fJ = k
	fK = e
	fL = l
	fM = d
	fN = j
	fO = f
	fP = c
	fQ = u
	fR = g
	fS = i
	fT = eR
	goto ak
fk:
	tK = m.Env.PyObject_GetItem(m, d, lk)
	a = m.M
	bU = tK
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	cI = m.Env.PyObject_VectorcallMethod(m, tM, b, int32(-2147483646), int32(0))
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ll {
		goto b6
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = lm
	if lm != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b6:
	ln = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ln {
		goto b7
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lo
	if lo != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
b7:
	if cI == 0 {
		eS = 0
		lW = eS
		lX = ah
		lY = aM
		lZ = x
		l2 = cH
		l3 = eS
		l4 = e
		l5 = eS
		goto a9
	}
	tN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	tO = m.G32
	if tN == tO {
		goto fn
	}
	lt = -2147483647
	cJ = ah
	bV = 0
	lu = dr
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	lv = 0
	eV = Fn8154(m, cJ, lu, lt, lv)
	a = m.M
	if bV == lv {
		goto ae
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lw {
		goto ae
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lx
	if lx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ae:
	ly = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ly {
		goto b8
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lz
	if lz != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
b8:
	lA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lA {
		goto b9
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lB
	if lB != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
b9:
	lC = 0
	if eV != 0 {
		goto fp
	}
	fk = 0
	fl = aM
	fm = x
	fn = h
	fo = cH
	fp = o
	fq = k
	fr = e
	fs = l
	ft = d
	fu = j
	fv = f
	fw = c
	fx = u
	fy = g
	fz = i
	fA = lC
	goto aj
fn:
	eT = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	lp = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < lp {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = lp + 1
fq:
	lq = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < lq {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = lq + 1
fr:
	lr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < lr {
		goto ca
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ls
	if ls != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ca:
	lt = 2
	cJ = eT
	bV = eU
	lu = b
	goto fo
fp:
	ax = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ax == 0 {
		fk = eV
		fl = aM
		fm = x
		fn = h
		fo = cH
		fp = o
		fq = k
		fr = e
		fs = l
		ft = d
		fu = j
		fv = f
		fw = c
		fx = u
		fy = g
		fz = i
		fA = lC
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = eV
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = aM
	lD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+52))
	lF = *(*int32)(unsafe.Add(a, uint32(lD)+56))
	if lF == 0 {
		goto cb
	}
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+4))
	if lG == 0 {
		goto cb
	}
	tP = m.T0[lG].(func(*base.Module, int32, int32) int32)(m, x, ax)
	a = m.M
	bp = tP
cc:
	if bp != 0 {
		goto fs
	}
	ni = ax
	nj = 398
	nk = 0
	goto aC
cb:
	if lE == 0 {
		goto ft
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(lE)+12))
	if tQ != 0 {
		tR = Fn8405(m, x, ax)
		a = m.M
		bp = tR
		goto cc
	}
ft:
	tS = Fn8406(m, x, ax)
	a = m.M
	bp = tS
	goto cc
fs:
	lH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lH {
		goto cd
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lI
	if lI != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cd:
	lJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lJ {
		goto ce
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lK
	if lK != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ce:
	if i == 0 {
		z = e
		y = bp
		goto b
	}
	lL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lL {
		z = e
		y = bp
		goto b
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lM
	if lM != 0 {
		z = e
		y = bp
		goto b
	}
	eW = e
	eX = bp
	goto W
d9:
	lP = m.Env.PyErr_Occurred(m)
	a = m.M
	if lP == 0 {
		goto fu
	}
	tV = m.G20
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	tX = m.Env.PyErr_GivenExceptionMatches(m, lP, tW)
	a = m.M
	if tX == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fu:
	lQ = Fn8164(m, eY)
	a = m.M
	if lQ == 0 {
		goto aH
	}
	aO = lQ
	goto ba
ea:
	t1 = m.Env.PyObject_GetAttr(m, aO, lR)
	a = m.M
	B = t1
	goto eb
ec:
	lT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lT {
		goto cf
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lU
	if lU != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cf:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t2 = m.G33
	if eZ != t2 {
		goto fv
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lV {
		bq = c
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lV + 1
	bq = c
	goto V
fv:
	t3 = m.G27
	if eZ != t3 {
		goto fw
	}
	t4 = m.G27
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+44))
	t6 = m.T0[t5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	dC = t6
cg:
	if dC != 0 {
		bq = dC
		goto V
	}
	e0 = 0
	nc = e0
	nd = e0
	ne = cL
	nf = p
	ng = e0
	nh = B
	goto aF
fw:
	t7 = m.G25
	if eZ == t7 {
		t8 = m.G25
		t9 = *(*int32)(unsafe.Add(a, uint32(t8)+44))
		ua = m.T0[t9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		dC = ua
		goto cg
	}
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[111])))
	ud = m.Env.PyObject_Format(m, c, uc)
	a = m.M
	dC = ud
	goto cg
d4:
	mf = m.Env.PyErr_Occurred(m)
	a = m.M
	if mf == 0 {
		goto fx
	}
	ui = m.G20
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	uk = m.Env.PyErr_GivenExceptionMatches(m, mf, uj)
	a = m.M
	if uk == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fx:
	mg = Fn8164(m, e2)
	a = m.M
	if mg == 0 {
		goto aI
	}
	aQ = mg
	goto a7
d5:
	uo = m.Env.PyObject_GetAttr(m, aQ, mh)
	a = m.M
	aR = uo
	goto d6
fy:
	mR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if mR <= dE {
		goto ch
	}
	if dE <= mR>>1 {
		goto ch
	}
	mS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mS {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = mS + 1
fz:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dE + 1
	uw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(uw+dE<<2))) = aS
fA:
	mU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mU {
		a3 = o
		a4 = z
		a5 = c
		a6 = dx
		a7 = u
		a8 = g
		a9 = y
		ba = l
		bb = d
		c = a3
		e = a4
		D = a5
		aB = a6
		t = a7
		r = a8
		i = a9
		A = ba
		E = bb
		goto K
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mV
	if mV != 0 {
		a3 = o
		a4 = z
		a5 = c
		a6 = dx
		a7 = u
		a8 = g
		a9 = y
		ba = l
		bb = d
		c = a3
		e = a4
		D = a5
		aB = a6
		t = a7
		r = a8
		i = a9
		A = ba
		E = bb
		goto K
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	a3 = o
	a4 = z
	a5 = c
	a6 = dx
	a7 = u
	a8 = g
	a9 = y
	ba = l
	bb = d
	c = a3
	e = a4
	D = a5
	aB = a6
	t = a7
	r = a8
	i = a9
	A = ba
	E = bb
	goto K
d7:
	mj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mj {
		goto ci
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mk
	if mk != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ci:
	up = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[112])))
	uq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	mm = *(*int32)(unsafe.Add(a, uint32(uq)+72))
	if mm == 0 {
		goto fB
	}
	ur = m.T0[mm].(func(*base.Module, int32, int32) int32)(m, aR, ml)
	a = m.M
	br = ur
fC:
	if br != 0 {
		goto fD
	}
	mn = 0
	e6 = mn
	e7 = mn
	e8 = aP
	e9 = cL
	fa = p
	fb = aR
	fc = B
	goto I
fB:
	us = m.Env.PyObject_GetAttr(m, aR, ml)
	a = m.M
	br = us
	goto fC
fD:
	mo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mo {
		goto cj
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mp
	if mp != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cj:
	ut = *(*int32)(unsafe.Add(a, uint32(B)+4))
	uu = m.G32
	if ut == uu {
		goto fE
	}
	bs = 0
	mu = -2147483646
	bW = B
	mv = b | g1
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	uv = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[113])))
	if bt == 0 {
		mH = br
		mI = bs
		mJ = aP
		mK = bW
		goto fG
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mw {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = mw + 1
fH:
	aS = m.Env.PyObject_Vectorcall(m, bW, mv, mu, bt)
	a = m.M
	if bs == 0 {
		goto af
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mx {
		goto af
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = my
	if my != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
af:
	mz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < mz {
		goto ck
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mA
	if mA != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ck:
	mB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mB {
		goto cl
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mC
	if mC != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cl:
	mD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mD {
		goto cm
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mE
	if mE != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cm:
	mF = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < mF {
		goto cn
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = mG
	if mG != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cn:
	if aS != 0 {
		goto fy
	}
	dD = 0
	mH = dD
	mI = dD
	mJ = dD
	mK = dD
fG:
	mL = mH
	mM = mI
	mN = mJ
	mO = 0
	mP = mK
	goto d8
fE:
	e3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	mq = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < mq {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = mq + 1
fI:
	mr = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < mr {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = mr + 1
fJ:
	ms = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ms {
		goto co
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mt
	if mt != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
co:
	bs = e4
	mu = 3
	bW = e3
	mv = b
	goto fF
ch:
	ux = m.Env.PyList_Append(m, j, aS)
	a = m.M
	if ux != -1 {
		goto fA
	}
	mT = 0
	m7 = mT
	m8 = aS
	m9 = 406
	na = mT
	goto aG
}
func Fn9925(m *base.Module, l0 int32) int32 {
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
	bM = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[114])))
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
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[114]))) = l0
	aE = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[115]))) = aE
	aV = 0
	if aE != 0 {
		goto ao
	}
	h = aV
	i = 1
b:
	tn = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[114])))
	if kQ == 0 {
		goto ap
	}
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[115])))
	if h^1|base.B2i32(tp == 0) != 0 {
		aU = kQ
		goto aq
	}
	bK = m.G1
	Fn9939(m, bK+45181, i, bK+3230)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[114])))
	if kR == 0 {
		goto g
	}
	aU = kR
aq:
	tq = m.G1
	*(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[114]))) = 0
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
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[114])))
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
	m.Env.PyErr_SetString(m, kZ, kX+103881)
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
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[116]))) = bR
	if bR == 0 {
		h = aV
		i = 1
		goto b
	}
	bS = m.G1
	bT = m.Env.PyImport_AddModuleRef(m, bS+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[117]))) = bT
	if bT == 0 {
		h = aV
		i = 1
		goto b
	}
	bU = 0
	aW = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[114])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[116])))
	k2 = m.Env.PyObject_SetAttrString(m, k0, aW+88284, k1)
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
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aY + 45186
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aY + 57881
	bV = g + 64
	k4 = m.Env.PyOS_snprintf(m, bV, int32(200), aY+79303, g+32)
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
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[118]))) = bY
	if bY == 0 {
		h = bX
		i = 1
		goto b
	}
	bZ = 0
	b0 = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, b0+107136, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[119]))) = b1
	if b1 == 0 {
		h = bZ
		i = 1
		goto b
	}
	b2 = 0
	b3 = m.G1
	b4 = m.Env.PyUnicode_FromStringAndSize(m, b3+107136, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[120]))) = b4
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
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k7+557248+a1))))
	T = b6
	aF = k8 | 65280
	H = a1 + 1
aw:
	if aF&1 == 0 {
		goto ax
	}
	k9 = m.G1
	la = int32(*(*uint8)(unsafe.Add(a, uint32(k9+557248+H))))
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
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(le+556192+aJ))))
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
	b9 = lb + 557248 + H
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
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc+557248+H+2))))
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
	m.Env.PyErr_SetString(m, tm, tk+77807)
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
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[121]))) = ch
	if ch == 0 {
		goto i
	}
	lj = m.G1
	ci = m.Env.PyBytes_FromStringAndSize(m, aM+34, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[122]))) = ci
	if ci == 0 {
		goto i
	}
	lk = m.G1
	cj = m.Env.PyBytes_FromStringAndSize(m, aM+51, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[123]))) = cj
	if cj == 0 {
		goto i
	}
	ll = m.G1
	ck = m.Env.PyBytes_FromStringAndSize(m, aM+64, int32(44))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[124]))) = ck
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
	ln = *(*int32)(unsafe.Add(a, uint32(lm+1009588+a9)))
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
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[125]))) = co
	if co == 0 {
		h = V
		i = U
		goto b
	}
	lq = m.G1
	cp = m.Env.PyLong_FromLong(m, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[126]))) = cp
	if cp == 0 {
		h = V
		i = U
		goto b
	}
	lr = m.G1
	cq = m.Env.PyLong_FromLong(m, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[127]))) = cq
	if cq == 0 {
		h = V
		i = U
		goto b
	}
	ls = m.G1
	cr = m.Env.PyLong_FromLong(m, int32(103))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[128]))) = cr
	if cr == 0 {
		h = V
		i = U
		goto b
	}
	lt = m.G1
	ba = lt + 1011080
	bb = -126
aH:
	lu = m.G1
	lv = int32(*(*int16)(unsafe.Add(a, uint32(lu+561600+bb+126))))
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
	cw = Fn9926(m, 0, cv+866304, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[129]))) = cw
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
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[129])))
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
	*(*int32)(unsafe.Add(a, uint32(lh+1009588+aJ+404))) = aL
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
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[130])))
	if lC == 0 {
		goto aL
	}
	bc = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[114])))
	lE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[131])))
	lF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[132])))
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
	lI = m.Env.PyDict_GetItemString(m, bd, lH+45186)
	a = m.M
	if lI != 0 {
		goto aM
	}
	cA = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[114])))
	lK = m.Env.PyDict_SetItemString(m, bd, cA+45186, lJ)
	a = m.M
	if lK < 0 {
		goto f
	}
aM:
	lL = Fn9927(m)
	a = m.M
	if lL < 0 {
		goto f
	}
	lM = Fn9928(m)
	a = m.M
	if lM < 0 {
		goto f
	}
	lN = Fn9929(m)
	a = m.M
	if lN < 0 {
		goto f
	}
	lO = Fn9930(m)
	a = m.M
	if lO < 0 {
		goto f
	}
	aN = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = lR
	lS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[136])))
	E = Fn9931(m, lS, g+64)
	a = m.M
	if E == 0 {
		goto f
	}
	be = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[135])))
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
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[137])))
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
	Fn9924(m, bl)
	a = m.M
	Fn9924(m, bk)
	a = m.M
	Fn9924(m, bj)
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
	l9 = m.Env.PyErr_Format(m, l8, l6+96664, g)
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
	md = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = md
	me = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = me
	cL = 1
	X = Fn9932(m, g+64, 2)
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
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[115])))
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
	mf = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[115])))
	mg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[140])))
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
	mi = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[138])))
	mj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[141])))
	mk = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[142])))
	b = Fn9933(m, mi, mj, mk)
	a = m.M
	if b == 0 {
		h = cL
		i = 7
		goto b
	}
	cP = 26
	an = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[143])))
	mm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[141])))
	mn = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[115])))
	mo = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[144])))
	F = Fn9934(m, an+866176, 1, ml, mm, mn, mo)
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
	bo = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = bo
	cQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cQ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cQ + 1
aW:
	cR = 0
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[146])))
	mt = Fn9935(m, b, ms, F)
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
	mu = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[147])))
	mv = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[141])))
	mw = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[115])))
	mx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[148])))
	Y = Fn9934(m, ao+866192, bp, mu, mv, mw, mx)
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
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[149])))
	I = Fn9936(m, mA, g+68, -2147483647)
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
	cX = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[150])))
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
	mG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[151])))
	mH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[141])))
	mI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[115])))
	mJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[152])))
	Z = Fn9934(m, ap+866208, br, mG, mH, mI, mJ)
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
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[149])))
	J = Fn9936(m, mM, g+68, -2147483647)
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
	c5 = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[153])))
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
	mS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[154])))
	mT = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[141])))
	mU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[115])))
	mV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[155])))
	aa = Fn9934(m, aq+866224, bt, mS, mT, mU, mV)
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
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[149])))
	K = Fn9936(m, mY, g+68, -2147483647)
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
	dd = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[156])))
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
	m4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[157])))
	m5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[141])))
	m6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[115])))
	m7 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[158])))
	ab = Fn9934(m, ar+866240, bv, m4, m5, m6, m7)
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
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[149])))
	L = Fn9936(m, na, g+68, -2147483647)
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
	dl = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[159])))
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
	ng = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[160])))
	nh = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[141])))
	ni = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[115])))
	nj = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[161])))
	ac = Fn9934(m, as+866256, bx, ng, nh, ni, nj)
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
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[149])))
	N = Fn9936(m, nm, g+68, -2147483647)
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
	dt = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[162])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[163])))
	dA = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[164])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[165])))
	dF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[166])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[167])))
	dK = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[168])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[169])))
	dP = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[170])))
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
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[171])))
	dU = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[172])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[173])))
	dZ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[174])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[175])))
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[176])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[177])))
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[178])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[179])))
	ee = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[180])))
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
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[181])))
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[182])))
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
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[183])))
	eo = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[184])))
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
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[185])))
	et = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[186])))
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
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[187])))
	ey = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[188])))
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
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[189])))
	eD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[190])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[191])))
	eI = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[192])))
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
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[193])))
	eN = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[194])))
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
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[195])))
	eS = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[196])))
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
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[197])))
	eX = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[198])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[199])))
	e2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[200])))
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
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[201])))
	e7 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[202])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[203])))
	fc = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[204])))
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
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[205])))
	fh = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[206])))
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
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[207])))
	fm = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[208])))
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
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[209])))
	fr = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[210])))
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
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[211])))
	fw = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[212])))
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
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[213])))
	fB = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[214])))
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
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[215])))
	fG = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[216])))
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
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[217])))
	fL = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[218])))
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
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[219])))
	fQ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[220])))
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
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[221])))
	fV = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[222])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[223])))
	f0 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[224])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[225])))
	f5 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[226])))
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
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[227])))
	ga = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[228])))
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
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[229])))
	gf = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[230])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[231])))
	gk = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[232])))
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
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[233])))
	gq = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[234])))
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
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[234])))
	gs = m.Env.PyObject_GetItem(m, b, pN)
	a = m.M
	if gs != 0 {
		O = gs
		goto O
	}
	pO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[234])))
	gt = Fn9937(m, pP)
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
	gu = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[235])))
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
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[236])))
	gB = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[237])))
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
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[237])))
	gD = m.Env.PyObject_GetItem(m, b, p0)
	a = m.M
	if gD != 0 {
		P = gD
		goto Q
	}
	p1 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[237])))
	gE = Fn9937(m, p2)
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
	gF = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[238])))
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
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[239])))
	gM = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[240])))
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
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[241])))
	gR = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[242])))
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
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[242])))
	gT = m.Env.PyObject_GetItem(m, b, qh)
	a = m.M
	if gT != 0 {
		Q = gT
		goto S
	}
	qi = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[242])))
	gU = Fn9937(m, qj)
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
	gV = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[243])))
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
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[244])))
	g2 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[245])))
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
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[246])))
	g7 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[247])))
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
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[248])))
	hc = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[249])))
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
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[250])))
	hh = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[251])))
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
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[251])))
	hj = m.Env.PyObject_GetItem(m, b, qG)
	a = m.M
	if hj != 0 {
		R = hj
		goto U
	}
	qH = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[251])))
	hk = Fn9937(m, qI)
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
	hl = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[252])))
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
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[253])))
	hs = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[254])))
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
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[255])))
	hx = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[256])))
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
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[257])))
	hC = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[258])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[259])))
	hH = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[260])))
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
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[261])))
	hM = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[262])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[263])))
	hR = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[264])))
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
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[265])))
	hW = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[266])))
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
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[267])))
	h1 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[268])))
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[269])))
	h6 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[270])))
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
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[271])))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[272])))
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
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[273])))
	ih = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[274])))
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
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[275])))
	im = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[276])))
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
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[277])))
	ir = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[278])))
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
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[279])))
	iw = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[280])))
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
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[281])))
	iB = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[282])))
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
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[283])))
	iG = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[284])))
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
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[285])))
	iL = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[286])))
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
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[287])))
	iQ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[288])))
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
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[289])))
	iV = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[290])))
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
	r2 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[138])))
	r3 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[118])))
	y = Fn9938(m, r2, r3, b)
	a = m.M
	if y == 0 {
		kv = 7
		goto N
	}
	r4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	aR = 6
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[135])))
	ad = Fn9937(m, r6)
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
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[134])))
	at = Fn9937(m, r8)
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
	au = Fn9936(m, ad, g+68, -2147483647)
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
	ae = Fn9936(m, au, g+68, -2147483647)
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
	r9 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[115])))
	sa = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[138])))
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
	sc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[139])))
	sd = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[141])))
	se = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[291])))
	f = Fn9933(m, sc, sd, se)
	a = m.M
	if f == 0 {
		h = 1
		i = 188
		goto b
	}
	je = 196
	av = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[292])))
	sg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[141])))
	sh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[115])))
	si = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[293])))
	S = Fn9934(m, av+866272, 1, sf, sg, sh, si)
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
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[146])))
	sm = Fn9935(m, f, sl, S)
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
	sn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[294])))
	so = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[141])))
	sp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[115])))
	sq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[295])))
	G = Fn9934(m, aw+866288, bE, sn, so, sp, sq)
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
	jk = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[296])))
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
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[297])))
	jr = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[298])))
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[299])))
	jw = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[300])))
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
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[301])))
	jB = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[302])))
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
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[303])))
	jG = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[304])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[305])))
	jL = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[306])))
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
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[307])))
	jQ = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[308])))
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
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[309])))
	jV = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[310])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[311])))
	j0 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[312])))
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
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[313])))
	j5 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[314])))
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
	s7 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[139])))
	s8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[118])))
	z = Fn9938(m, s7, s8, f)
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
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[135])))
	af = Fn9937(m, tb)
	a = m.M
	if af == 0 {
		p = z
		q = ax
		r = aS
		s = f
		goto d
	}
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[133])))
	ay = Fn9937(m, td)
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
	az = Fn9936(m, af, g+68, -2147483647)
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
	ag = Fn9936(m, az, g+68, -2147483647)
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
	te = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[115])))
	tf = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[139])))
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
	th = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[115])))
	ti = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[315])))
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
	m.Env.PyErr_SetString(m, tu, ts+45181)
	a = m.M
	goto g
ar:
	kU = 0
	goto as
}
func Fn10224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aw, cJ, ae, af, ax, ag, ay, ah, cK, cL, az, cM, L, aA int32
	var ai, cN, N, cO, cP, cQ, O, aB, aC, P, aD, aj, ak, aE, cR, Q int32
	var aF, d, c, aG, cS, aH, cT, aI, cU, C, cV, aJ, aK, aL, cW, cX int32
	var cY, R, aM, aN, aO, cZ, D, aP, aQ, aR, c0, c1, aS, c2, aT, c3 int32
	var c4, i, c5, I, c6, c7, al, c8, c9, da, aU, t, db, dc, dd, de int32
	var df, am, aV, aW, aX, dg, J, aY, aZ, dh, an, a0, di, dj, dk, a1 int32
	var dl, a2, dm, dn, o, do, dp, dq, dr, a3, a4, a5, a6, a7, v, ds int32
	var dt, du, a8, a9, ba, S, ao, dv, dw, dx, bb, bc, dy, dz, p, bd int32
	var be, bf, bg, dA, dB, bh, bi, ap, bj, bk, bl, dC, bm, dD, bn, dE int32
	var dF, E, aq, bo, bp, dG, dH, dI, bq, dJ, br, dK, bs, dL, dM, w int32
	var bt, bu, bv, bw, dN, bx, dO, by, dP, dQ, ar, bz, bA, e, dR, bB int32
	var dS, bC, dT, dU, q, bD, bE, dV, dW, f, bF, as, bG, bH, bI, dX int32
	var dY, dZ, d0, bJ, bK, d1, d2, d3, d4, bL, bM, bN, bO, d5, d6, T int32
	var bP, bQ, bR, bS, d7, bT, d8, bU, d9, ea, F, bV, bW, eb, ec, bX int32
	var ed, bY, ee, ef, u, bZ, at, b0, G, x, b1, b2, b3, b4, eg, b5 int32
	var eh, b6, ei, ej, b7, b8, b9, ek, ca, el, cb, em, en, r, eo, ep int32
	var eq, er, cc, cd, ce, cf, cg, ch, es, et, U, ci, cj, ck, cl, cm int32
	var cn, co, V, W, cp, cq, k, l, cr, X, Y, Z, y, H, z, A int32
	var B, cs, ct, cu, cv, cw, cx, cy, cz, h, g, j, cA, eu, au, aa int32
	var ab, av, cB, n, s, cC, cD, ac, cE, cF, ad, cG, cH, K int32
	var ev int64
	_, _, _ = cQ, cV, cY
	cI = m.G0
	b = cI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aw = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cJ
	ev = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	if l3 == 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto l
	}
	if ae == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 68517
	cV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ab
	}
	aJ = C + 7696
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 1 {
		goto ad
	}
	aK = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	if l2 < 1 {
		goto af
	}
	aL = C + 29060
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, C+106516, b)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	aO = m.G1
	Fn10030(m, aO+68450, 733, aO+1036)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
u:
	aP = 734
	if D == 0 {
		k = d
		l = aP
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	c0 = m.G5
	if D == c0 {
		goto ah
	}
	c1 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[321])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aT == 0 {
		goto ai
	}
	c3 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	i = c3
aj:
	if i == 0 {
		k = d
		l = aP
		goto b
	}
	c5 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[322])))
	c6 = m.G5
	if I != c6 {
		goto ak
	}
	c7 = m.G5
	if i != c7 {
		goto g
	}
	J = 1
h:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if J == 0 {
		goto al
	}
ah:
	dh = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[320])))
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a0 {
		n = an
		s = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a0 + 1
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[320])))
	n = dj
	s = d
c:
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cC {
		goto x
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cD
	if cD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac == 0 {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cE {
		goto n
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
	if cF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		K = n
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cG {
		K = n
		goto f
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH
	if cH != 0 {
		K = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	K = n
	goto f
am:
	cZ = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	D = cZ
	goto u
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
an:
	cS = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[319])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if aI == 0 {
		goto am
	}
	cU = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	D = cU
	goto u
r:
	switch l2 + -1 {
	case 0:
		aj = 0
		goto y
	case 1:
		goto ao
	default:
		goto aa
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
s:
	ah = 0
	cK = m.G1
	cL = Fn10131(m, l3, l1+l2<<2, b+64, ah, b+56, l2, ae, cK+68517, ah)
	a = m.M
	if cL < ah {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az != 0 {
		ai = az
		goto ap
	}
	cM = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[318])))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aA {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aA + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	ai = L
ap:
	if l2 != 0 {
		d = ai
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cN != 0 {
		d = ai
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 68517
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 107136
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, N+106516, b+32)
	a = m.M
	goto l
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ay {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ay + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	goto s
Z:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ax {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ax + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto t
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aE {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aE + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	if aj != 0 {
		d = aj
		goto i
	}
	cR = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[318])))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	d = Q
	goto i
ao:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aj = P
	goto y
ab:
	aJ = C + 8377
	goto ac
ad:
	aK = 1
	goto ae
af:
	aL = C + 107136
	goto ag
z:
	if 1073741823 < au {
		n = aa
		s = ab
		goto c
	}
	cB = au + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cB
	if cB != 0 {
		n = aa
		s = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	n = aa
	s = ab
	goto c
a:
	cA = m.G1
	Fn10030(m, cA+68450, j, cA+1036)
	a = m.M
	if g != 0 {
		goto aw
	}
	n = 0
	s = h
	goto c
A:
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	h = cx
	g = cy
	j = cz
	goto a
j:
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cs {
		goto B
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ct
	if ct != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	if y == 0 {
		h = z
		g = A
		j = B
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		h = z
		g = A
		j = B
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		h = z
		g = A
		j = B
		goto a
	}
	cw = y
	cx = z
	cy = A
	cz = B
	goto A
k:
	y = 0
	H = X
	z = d
	A = Y
	B = Z
	goto j
b:
	cr = m.G1
	Fn10030(m, cr+68450, l, cr+1036)
	a = m.M
	n = 0
	s = k
	goto c
al:
	dk = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[323])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if a2 == 0 {
		goto ax
	}
	dm = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	o = dm
ay:
	if o != 0 {
		goto az
	}
	k = d
	l = 736
	goto b
ai:
	c4 = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	i = c4
	goto aj
aA:
	dg = m.Env.PyUnicode_Equal(m, i, I)
	a = m.M
	J = base.B2i32(dg != 0)
	goto h
g:
	aU = 734
	t = m.Env.PyObject_RichCompare(m, i, I, int32(2))
	a = m.M
	if t != 0 {
		goto aB
	}
	X = i
	Y = 0
	Z = aU
	goto k
ak:
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c8 = m.G25
	if al == c8 {
		goto g
	}
	c9 = m.G27
	if al != c9 {
		goto aC
	}
	if i != I {
		goto g
	}
	J = 1
	goto h
aC:
	da = m.G33
	if al != da {
		goto g
	}
	if i != I {
		goto aA
	}
	J = 1
	goto h
aB:
	db = m.G26
	if t == db {
		goto C
	}
	dc = m.G14
	if t == dc {
		goto C
	}
	dd = m.G5
	if t != dd {
		goto aD
	}
C:
	de = m.G26
	am = base.B2i32(t == de)
aE:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	aX = 0
	if am < aX {
		X = i
		Y = aX
		Z = aU
		goto k
	}
	J = am
	goto h
aD:
	df = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	am = df
	goto aE
ax:
	dn = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	o = dn
	goto ay
az:
	do = m.G26
	if o == do {
		goto E
	}
	dp = m.G14
	if o == dp {
		goto E
	}
	dq = m.G5
	if o != dq {
		goto aF
	}
E:
	dr = m.G26
	a5 = base.B2i32(o == dr)
aG:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if a5 == 0 {
		goto aH
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto aI
	}
	ds = m.G1
	dt = m.G6
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	m.Env.PyErr_SetString(m, du, ds+52915)
	a = m.M
	k = d
	l = 738
	goto b
aF:
	a3 = 0
	a4 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if a3 <= a4 {
		a5 = a4
		goto aG
	}
	X = o
	Y = a3
	Z = 736
	goto k
aH:
	dC = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[324])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bn == 0 {
		goto aJ
	}
	dE = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	E = dE
aK:
	aq = 739
	if E == 0 {
		k = d
		l = aq
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	dG = m.G5
	if E == dG {
		e = d
		goto o
	}
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[325])))
	bq = Fn10162(m, d, dI)
	a = m.M
	if bq < 0 {
		k = d
		l = aq
		goto b
	}
	if bq != 0 {
		goto H
	}
	dJ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[324])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bs == 0 {
		goto aL
	}
	dL = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	w = dL
aM:
	if w == 0 {
		k = d
		l = aq
		goto b
	}
	bt = 0
	bu = Fn10184(m, d, w)
	a = m.M
	if bt <= bu {
		goto aN
	}
	X = w
	Y = bt
	Z = 739
	goto k
aI:
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a8 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a9 = b + 68
	ba = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[326])))
	ao = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[327])))
	if ao != dv {
		goto aP
	}
	bb = 24
aQ:
	bc = *(*int32)(unsafe.Add(a, uint32(S+bb)))
	if bc == 0 {
		goto I
	}
	dy = m.T0[bc].(func(*base.Module, int32, int32, int32, int32) int32)(m, S, a9, -2147483646, 0)
	a = m.M
	p = dy
aR:
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	bf = 738
	if p == 0 {
		k = d
		l = bf
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bg + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bh = m.Env.PyObject_VectorcallMethod(m, dB, b+64, int32(-2147483646), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto p
	}
	ap = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		bk = ap
		goto aT
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj
aT:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if bh != 0 {
		n = bh
		s = d
		goto c
	}
	k = d
	l = bf
	goto b
I:
	dz = m.Env.PyObject_VectorcallDict(m, S, a9, int32(-2147483646), int32(0))
	a = m.M
	p = dz
	goto aR
aP:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+85)))
	if dw&8 == 0 {
		goto I
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	bb = dx
	goto aQ
aJ:
	dF = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	E = dF
	goto aK
o:
	dR = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[319])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bC == 0 {
		goto aU
	}
	dT = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	q = dT
aV:
	bD = 741
	if q == 0 {
		k = e
		l = bD
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bE {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bE + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	f = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483646), int32(0))
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto q
	}
	as = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		bH = as
		goto aX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG
aX:
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if f == 0 {
		k = e
		l = bD
		goto b
	}
	dX = m.G26
	if f == dX {
		goto K
	}
	dY = m.G14
	if f == dY {
		goto K
	}
	dZ = m.G5
	if f != dZ {
		goto aY
	}
K:
	d0 = m.G26
	bK = base.B2i32(f == d0)
aZ:
	if bK != 0 {
		goto L
	}
	d1 = m.G26
	if e == d1 {
		goto M
	}
	d2 = m.G14
	if e == d2 {
		goto M
	}
	d3 = m.G5
	if e != d3 {
		goto a0
	}
M:
	d4 = m.G26
	bM = base.B2i32(e == d4)
a1:
	if bM == 0 {
		goto L
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
a2:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = m.Env.PyObject_VectorcallMethod(m, d6, b+64, int32(-2147483647), bO)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if T != 0 {
		goto a3
	}
	h = e
	g = f
	j = 743
	goto a
H:
	dN = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[324])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if by == 0 {
		goto a4
	}
	dP = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	ar = dP
a5:
	if ar != 0 {
		goto a6
	}
	k = d
	l = 740
	goto b
aL:
	dM = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	w = dM
	goto aM
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	if bu == 0 {
		e = d
		goto o
	}
	goto H
a4:
	dQ = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	ar = dQ
	goto a5
a6:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	e = ar
	goto o
aU:
	dU = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	q = dU
	goto aV
aY:
	bJ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bJ {
		bK = bJ
		goto aZ
	}
	h = e
	g = f
	j = 742
	goto a
Q:
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		h = e
		g = f
		j = W
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		h = e
		g = f
		j = W
		goto a
	}
	cw = V
	cx = e
	cy = f
	cz = W
	goto A
d:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if cn <= 1073741823 {
		goto a7
	}
	n = f
	s = e
	goto c
R:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto d
L:
	d7 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[324])))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bU == 0 {
		goto a8
	}
	d9 = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	F = d9
a9:
	if F != 0 {
		goto ba
	}
	h = e
	g = f
	j = 744
	goto a
a0:
	bL = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bL {
		bM = bL
		goto a1
	}
	h = e
	g = f
	j = 742
	goto a
a3:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bS
	if bS == 0 {
		cm = T
		goto R
	}
	goto d
a8:
	ea = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	F = ea
	goto a9
ba:
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	eb = m.G5
	if F == eb {
		goto d
	}
	ec = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[324])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bY == 0 {
		goto bb
	}
	ee = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	u = ee
bc:
	if u != 0 {
		goto bd
	}
	h = e
	g = f
	j = 745
	goto a
bb:
	ef = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	u = ef
	goto bc
bd:
	bZ = 0
	at = 745
	b0 = m.Env.PyObject_Size(m, f)
	a = m.M
	if b0 == -1 {
		y = bZ
		H = u
		z = e
		A = f
		B = at
		goto j
	}
	G = m.Env.PyLong_FromSsize_t(m, b0)
	a = m.M
	if G == 0 {
		y = bZ
		H = u
		z = e
		A = f
		B = at
		goto j
	}
	x = Fn10185(m, u, G, 1)
	a = m.M
	if x == 0 {
		y = G
		H = u
		z = e
		A = f
		B = at
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	eg = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[324])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eh)+76))
	if b6 == 0 {
		goto be
	}
	ei = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, c, b5, x)
	a = m.M
	b7 = ei
bf:
	if 0 <= b7 {
		goto bg
	}
	V = x
	W = 745
	goto Q
be:
	ej = m.Env.PyObject_SetAttr(m, c, b5, x)
	a = m.M
	b7 = ej
	goto bf
bg:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	ek = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[324])))
	el = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cb == 0 {
		goto bh
	}
	em = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	r = em
bi:
	if r != 0 {
		goto bj
	}
	h = e
	g = f
	j = 746
	goto a
bh:
	en = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	r = en
	goto bi
bj:
	eo = m.G26
	if r == eo {
		goto W
	}
	ep = m.G14
	if r == ep {
		goto W
	}
	eq = m.G5
	if r != eq {
		goto bk
	}
W:
	er = m.G26
	cd = base.B2i32(r == er)
bl:
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	if cd != 0 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
bm:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = m.Env.PyObject_VectorcallMethod(m, et, b+64, int32(-2147483647), ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto Y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if U != 0 {
		goto bn
	}
	h = e
	g = f
	j = 747
	goto a
bk:
	cc = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= cc {
		cd = cc
		goto bl
	}
	V = r
	W = 746
	goto Q
bn:
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto d
	}
	cm = U
	goto R
a7:
	co = cn + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	au = co
	aa = f
	ab = e
	av = f
	goto z
aw:
	eu = *(*int32)(unsafe.Add(a, uint32(g)))
	au = eu
	aa = 0
	ab = h
	av = g
	goto z
}
