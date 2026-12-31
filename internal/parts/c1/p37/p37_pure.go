//go:build !arm64 && !amd64

package p37

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p36"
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
	Fn277(m, nq+69146, p, nq+2009)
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
	Fn277(m, hJ+36420, hI, hJ+2009)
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
	m.Env.PyErr_SetString(m, pN, pL+58699)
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
	cg = *(*int32)(unsafe.Add(a, uint32(gG+912244+gH<<2)+2944))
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
	g8 = g2 + 912876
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
	g8 = g4 + 912880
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
	aO = *(*int32)(unsafe.Add(a, uint32(h3+912244+h4<<2)+2980))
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
	Fn277(m, ib+36420, ia, ib+2009)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = md + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t0
	t1 = m.G16
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	t3 = m.Env.PyErr_Format(m, t2, md+29047, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lA + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tv
	tw = m.G16
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	ty = m.Env.PyErr_Format(m, tx, lA+29047, b+16)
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
func Fn1106(m *base.Module, l0 int32) int32 {
	a := m.M
	var fU, oS, b, fV, fW, fX, oT, dG, oU, a4, fY, fZ, oV, oW, oX, f0 int32
	var dH, f1, f2, f3, am, oY, oZ, aA, dI, f4, f5, dJ, dK, f6, f7, cc int32
	var cd, W, f8, o0, c, f9, ga, ce, dL, gb, gc, gd, o1, ge, o2, o3 int32
	var o4, o5, o6, gf, gg, o7, gh, o8, cf, o9, X, gi, pa, dM, pb, a5 int32
	var gj, gk, gl, gm, pc, pd, pe, pf, dN, pg, gn, gp, gq, ph, gr, gs int32
	var dO, gt, gu, pi, gv, pj, dP, pk, a6, gw, gx, pl, pm, pn, gy, po int32
	var dQ, pp, Y, pq, pr, cg, dR, gz, gA, gB, gC, gD, aB, a7, gE, ps int32
	var gF, gG, gH, gI, a8, L, an, pt, gJ, pu, pv, gK, gL, a9, gM, pw int32
	var gN, dS, gO, gP, ba, px, py, pz, pA, pB, dT, pC, gQ, gR, pD, pE int32
	var pF, pG, bb, gS, dU, gT, gU, gV, dV, bc, bd, dW, gW, C, pH, dX int32
	var gX, gY, dY, pI, dZ, aC, be, gZ, g0, g1, ch, pJ, pK, g2, pL, pM int32
	var pN, g3, g4, g5, g6, g7, pO, pP, pQ, pR, g8, g9, ha, hb, hc, hd int32
	var bf, bg, bh, pS, he, pT, hf, pU, hg, hh, d, e, pV, pW, pX, pY int32
	var hi, hj, hk, pZ, p0, Z, ci, p1, hl, p2, hm, p3, p4, I, hn, ho int32
	var p5, cj, hp, d0, p6, p7, aa, hq, p8, p9, hr, qa, qb, qc, qd, qe int32
	var qf, ck, d1, hs, ht, hu, hv, d2, bi, hw, hx, qg, hy, hz, hA, hB int32
	var hC, hD, hE, d3, d4, hF, hG, cl, t, hH, qh, hI, hJ, qi, qj, d5 int32
	var qk, bj, d6, hK, hL, ql, hM, qm, qn, qo, qp, qq, hN, qr, hO, qs int32
	var bk, hP, qt, hQ, qu, aD, ab, hR, hS, hT, hU, qv, d7, qw, bl, hV int32
	var hW, qx, qy, qz, hX, d8, bm, ac, qA, d9, ao, qB, hY, ea, hZ, eb int32
	var h0, qC, ap, J, K, h1, h2, qD, ec, qE, bn, h3, h4, qF, qG, qH int32
	var ed, ad, qI, qJ, cm, cn, h5, h6, h7, h8, bo, h9, aE, ia, qK, ib int32
	var ic, id, ie, N, ig, qL, qM, ih, ii, co, ij, qN, ik, cp, il, im int32
	var bp, qO, qP, qQ, qR, in, io, qS, qT, qU, bq, ip, br, iq, ee, ef int32
	var eg, ir, is, A, eh, it, iu, ei, qV, ej, O, bs, iv, iw, ix, qW int32
	var iy, iz, qX, qY, qZ, q0, q1, cq, iA, aq, ar, iB, iC, iD, iE, iF int32
	var iG, iH, iI, iJ, iK, iL, iM, cr, iN, iO, cs, ct, iP, iQ, ae, cu int32
	var ek, iR, bt, iS, af, iT, q2, el, q3, bu, iU, iV, q4, q5, q6, iW int32
	var P, q7, iX, q8, iY, q9, ra, v, em, iZ, i0, G, rb, rc, rd, re int32
	var i1, rf, i2, en, i3, eo, ep, i4, i5, eq, i6, rg, bv, i7, er, es int32
	var i8, rh, i9, et, aF, ri, rj, rk, cv, eu, ja, ev, jb, rl, jc, ew int32
	var jd, rm, je, bw, ex, rn, cw, jf, jg, cx, ro, rp, cy, jh, ji, jj int32
	var jk, jl, jm, bx, cz, rq, ey, rr, by, jn, jo, rs, rt, ru, jp, Q int32
	var rv, rw, ez, eA, jq, jr, js, jt, bz, aG, ju, jv, w, jw, jx, jy int32
	var jz, eB, bA, jA, rx, ry, jB, jC, cA, jD, rz, jE, eC, jF, jG, bB int32
	var rA, rB, rC, rD, eD, jH, jI, rE, rF, rG, cB, jJ, eE, jK, jL, eF int32
	var jM, bC, bD, jN, jO, D, cC, jP, jQ, jR, rH, eG, ag, bE, jS, rI int32
	var rJ, jT, jU, jV, jW, jX, bF, bG, jY, jZ, rK, eH, rL, rM, j0, j1 int32
	var j2, j3, rN, j4, j5, rO, rP, rQ, j6, aH, aI, aJ, j7, cD, cE, cF int32
	var cG, cH, j8, cI, j9, ka, kb, kc, kd, ke, k, f, rR, rS, rT, kf int32
	var rU, kg, kh, ki, cJ, x, kj, rV, kk, kl, rW, rX, rY, bH, eI, km int32
	var kn, rZ, ko, r0, r1, r2, r3, r4, kp, r5, kq, r6, bI, kr, ks, r7 int32
	var kt, r8, aK, cK, ku, kv, cL, kw, r9, sa, ah, cM, sb, kx, sc, ky int32
	var sd, se, R, kz, kA, sf, sg, aL, bJ, kB, kC, eJ, eK, kD, kE, as int32
	var cN, cO, cP, sh, si, sj, sk, kF, kG, kH, eL, eM, kI, kJ, sl, eN int32
	var eO, eP, kK, sm, kL, sn, kM, kN, kO, kP, so, sp, sq, sr, kQ, ss int32
	var kR, st, su, sv, eQ, kS, kT, sw, sx, kU, cQ, kV, sy, kW, sz, sA int32
	var sB, eR, cR, kX, kY, sC, kZ, k0, k1, cS, y, k2, sD, k3, k4, sE int32
	var sF, sG, bK, eS, k5, k6, sH, k7, sI, sJ, sK, sL, sM, k8, sN, k9 int32
	var sO, bL, la, lb, sP, lc, sQ, aM, cT, ld, le, lf, sR, lg, sS, lh int32
	var sT, sU, eT, bM, cU, sV, sW, ai, sX, li, sY, lj, sZ, s0, S, lk int32
	var ll, s1, s2, aN, bN, lm, ln, eU, eV, lo, lp, at, cV, cW, cX, s3 int32
	var s4, aO, s5, lq, lr, eW, s6, s7, eX, ls, lt, eY, lu, lv, eZ, e0 int32
	var aj, s8, lw, s9, lx, ta, tb, e1, ly, lz, tc, lA, td, te, lB, e2 int32
	var lC, lD, cY, e3, e4, e5, lE, lF, lG, tf, tg, th, ti, tj, lH, tk int32
	var tl, tm, e6, lI, lJ, n, l, tn, to, tp, tq, lK, lL, lM, cZ, u int32
	var lN, tr, lO, e7, lP, ts, tt, tu, bO, e8, lQ, lR, tv, lS, tw, tx int32
	var ty, tz, tA, lT, tB, lU, tC, bP, lV, tD, lW, tE, ak, aP, lX, lY int32
	var lZ, tF, e9, tG, bQ, l1, l2, tH, tI, tJ, l3, fa, aQ, tK, tL, l4 int32
	var c0, l5, tM, l6, tN, tO, tP, fb, c1, l7, l8, fc, l9, ma, mb, mc int32
	var tQ, fd, tR, bR, md, me, tS, tT, tU, mf, H, mg, mh, mi, tV, tW int32
	var tX, tY, tZ, t0, t1, fe, t2, t3, ff, fg, mj, mk, ml, mm, aR, mn int32
	var bS, mo, t4, mp, mq, fh, mr, ms, mt, mu, bT, c2, T, mv, t5, t6 int32
	var mw, mx, fi, my, t7, mz, fj, mA, mB, bU, t8, t9, ua, ub, fk, mC int32
	var mD, uc, ud, ue, c3, mE, fl, mF, fm, fn, mG, mH, E, fo, mI, mJ int32
	var fp, uf, fq, au, mK, mL, mM, mN, mO, ug, mP, uh, ui, mQ, mR, B int32
	var mS, mT, bV, mU, mV, uj, uk, mW, c4, mX, ul, mY, um, un, uo, mZ int32
	var c5, m0, m1, m2, m3, up, uq, ur, m4, m5, aS, av, fr, m6, us, fs int32
	var m7, m8, ft, fu, fv, fw, fx, fy, fz, m9, na, nb, nc, nd, ne, nf int32
	var ng, nh, ni, nj, nk, nl, nm, nn, al, ut, uu, c6, c7, no, np, nq int32
	var nr, aT, ns, bW, nt, uv, nu, nv, c8, nw, nx, ny, aw, U, nz, uw int32
	var ux, nA, nB, c9, nC, uy, nD, da, nE, nF, bX, uz, uA, uB, uC, fA int32
	var nG, nH, uD, uE, uF, bY, nI, bZ, nJ, fB, fC, fD, nK, nL, F, fE int32
	var nM, nN, fF, uG, fG, db, fH, nO, nP, nQ, nR, uH, nS, nT, uI, uJ int32
	var uK, nU, uL, uM, nV, nW, nX, nY, nZ, n0, n1, z, V, n2, n3, uN int32
	var fI, fJ, fK, n4, uO, n5, uP, n6, n7, n8, n9, uQ, uR, uS, uT, oa int32
	var uU, ob, uV, uW, uX, fL, oc, od, uY, uZ, oe, dc, of, u0, og, u1 int32
	var u2, u3, fM, dd, oh, oi, fN, oj, u4, fO, ok, ol, om, fP, u5, fQ int32
	var de, df, on, g, h, i, j, fR, o, p, q, r, s, oo, b0, b1 int32
	var b2, b3, op, aU, aV, aW, aX, aY, aZ, a0, oq, or, os, ot, dg, dh int32
	var di, dj, dk, dl, ou, b4, b5, b6, b7, b8, b9, ca, cb, ov, ow, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, fS, dw, a1, a2, a3, dx, ox int32
	var oy, dy, oz, oA, dz, oB, oC, oD, oE, oF, oG, oH, oI, oJ, fT, dA int32
	var dB, dC, dD, dE, oK, oL, ax, ay, az, dF, oM, oN, oO, oP, oQ, oR int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pA, pF, pQ, qd, qR, qU, qZ, rp, rD, rG, rQ, ss, tj, tZ, ub, ue
	_, _, _, _, _ = ur, uC, uF, uK, uU
	fU = 0
	oS = m.G0
	b = oS - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fV {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fV + 1
ck:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fW
	fX = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[46])))
	dG = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[47])))
	oU = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, oT, dG, oU)
	a = m.M
	if a4 == fW {
		goto cl
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fY {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fY + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = a4
	am = a4
cn:
	oY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	oZ = m.G32
	if oY == oZ {
		goto co
	}
	cc = b + 332
	cd = -2147483648
	W = 0
C:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = W
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	c = Fn772(m, o0, cc, cd)
	a = m.M
	if W == f8 {
		goto D
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < f9 {
		goto D
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ga
	if ga != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ce
	dL = *(*int32)(unsafe.Add(a, uint32(b)+320))
	gb = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < gb {
		goto ao
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = gc
	if gc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	if c != 0 {
		goto cp
	}
	gd = 0
	o = l0
	p = ce
	q = gd
	r = 1653
	s = gd
b:
	oo = 0
	aU = o
	aV = p
	aW = q
	aX = r
	aY = s
	aZ = oo
	a0 = oo
e:
	dt = aU
	du = aV
	dv = aW
	fS = aX
	dw = aY
	a1 = aZ
	a2 = 0
	a3 = a0
ap:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dx == 0 {
		goto E
	}
	ox = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ox {
		goto E
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = oy
	if oy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
E:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dy == 0 {
		goto F
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < oz {
		goto F
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = oA
	if oA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
F:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dz == 0 {
		goto G
	}
	oB = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < oB {
		goto G
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = oC
	if oC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
G:
	if a1 == 0 {
		goto H
	}
	oD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oD {
		goto H
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = oE
	if oE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
H:
	if a3 == 0 {
		goto I
	}
	oF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < oF {
		goto I
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = oG
	if oG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
I:
	if a2 == 0 {
		goto J
	}
	oH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oH {
		goto J
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oI
	if oI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
J:
	oJ = m.G1
	Fn780(m, oJ+50367, fS, oJ+2244)
	a = m.M
	fT = 0
	if dv == fT {
		ax = dt
		ay = du
		az = dw
		dF = fT
		goto K
	}
	dA = dt
	dB = du
	dC = dv
	dD = dw
	dE = fT
cq:
	oK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < oK {
		ax = dA
		ay = dB
		az = dD
		dF = dE
		goto K
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = oL
	if oL != 0 {
		ax = dA
		ay = dB
		az = dD
		dF = dE
		goto K
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	ax = dA
	ay = dB
	az = dD
	dF = dE
K:
	if az == 0 {
		goto L
	}
	oM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < oM {
		goto L
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = oN
	if oN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
L:
	if ay == 0 {
		goto M
	}
	oO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < oO {
		goto M
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = oP
	if oP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
M:
	if ax == 0 {
		goto N
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < oQ {
		goto N
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = oR
	if oR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
N:
	m.G0 = b + 336
	return dF
m:
	dt = dp
	du = dm
	dv = c
	fS = dn
	dw = do
	a1 = dq
	a2 = dr
	a3 = ds
	goto ap
O:
	ov = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ov {
		dm = b4
		dn = b5
		do = b6
		dp = b7
		dq = b9
		dr = ca
		ds = cb
		goto m
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ow
	if ow != 0 {
		dm = b4
		dn = b5
		do = b6
		dp = b7
		dq = b9
		dr = ca
		ds = cb
		goto m
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	dm = b4
	dn = b5
	do = b6
	dp = b7
	dq = b9
	dr = ca
	ds = cb
	goto m
n:
	ou = 0
	b4 = dg
	b5 = dh
	b6 = di
	b7 = dj
	b8 = dk
	b9 = dl
	ca = ou
	cb = ou
	goto O
aq:
	dg = 0
	dh = oq
	di = or
	dj = l0
	dk = os
	dl = ot
	goto n
f:
	op = 0
	aU = b0
	aV = op
	aW = c
	aX = b1
	aY = b2
	aZ = b3
	a0 = op
	goto e
cl:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto ar
	}
	oV = m.G20
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = m.Env.PyErr_GivenExceptionMatches(m, fZ, oW)
	a = m.M
	if oX != 0 {
		goto cr
	}
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = f0
	f1 = f0
	f2 = 1653
cs:
	f3 = 0
	o = l0
	p = f3
	q = f1
	r = f2
	s = f3
	goto b
ar:
	dH = Fn783(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dH
	if dH != 0 {
		am = dH
		goto cn
	}
	f1 = 0
	f2 = 1653
	goto cs
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
co:
	aA = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aA
	dI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < f4 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = f4 + 1
ct:
	f5 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < f5 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = f5 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dI
	dJ = 1
	dK = b + 328
	f6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f6 {
		cc = dK
		cd = dJ
		W = aA
		goto C
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f7
	if f7 != 0 {
		cc = dK
		cd = dJ
		W = aA
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	cc = dK
	cd = dJ
	W = aA
	goto C
cp:
	o1 = m.G5
	ge = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < ge {
		goto cv
	}
	o2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o2))) = ge + 1
cv:
	o3 = m.G26
	if l0 == o3 {
		goto as
	}
	o4 = m.G14
	if l0 == o4 {
		goto as
	}
	o5 = m.G5
	if l0 != o5 {
		goto cw
	}
as:
	o6 = m.G26
	gh = base.B2i32(l0 == o6)
cx:
	o8 = m.G5
	if gh == 0 {
		d = l0
		e = o8
		goto P
	}
	cf = 0
	o9 = m.G5
	X = Fn948(m, l0, cf, cf)
	a = m.M
	if X == cf {
		gk = o9
		gl = cf
		goto at
	}
	gi = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[46])))
	dM = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[48])))
	pb = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, pa, dM, pb)
	a = m.M
	if a5 == 0 {
		goto cy
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gj {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gj + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = a5
	gn = a5
cA:
	gp = 0
	gq = m.Env.PySequence_Contains(m, gn, X)
	a = m.M
	ph = m.G5
	if gp <= gq {
		goto cB
	}
	oq = 1655
	or = ph
	os = X
	ot = gp
	goto aq
au:
	fR = 0
	dt = d
	du = d0
	dv = c
	fS = 1659
	dw = e
	a1 = fR
	a2 = fR
	a3 = fR
	goto ap
a:
	aU = i
	aV = g
	aW = c
	aX = h
	aY = e
	aZ = j
	a0 = 0
	goto e
av:
	g = z
	h = 1664
	i = V
	j = on
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(df)+20)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	dA = de
	dB = fQ
	dC = c
	dD = e
	dE = df
	goto cq
aw:
	*(*int32)(unsafe.Add(a, uint32(fP))) = ol + 1
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fQ = om
	de = fP
	df = u5
	goto Q
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	n2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n2 {
		goto ay
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n3
	if n3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	uN = m.G5
	if e == uN {
		goto az
	}
	fI = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fI
	fJ = 1663
	fK = 0
	if fI == fK {
		g = z
		h = fJ
		i = V
		j = fK
		goto a
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n4 {
		n5 = fI
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n4 + 1
	uO = *(*int32)(unsafe.Add(a, uint32(b)+320))
	n5 = uO
cC:
	uP = *(*int32)(unsafe.Add(a, uint32(n5)+12))
	*(*int32)(unsafe.Add(a, uint32(uP))) = e
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	n7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+56))
	if n8 == 0 {
		goto cD
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+8))
	if n9 != 0 {
		goto cE
	}
cD:
	uQ = *(*int32)(unsafe.Add(a, uint32(n7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = uQ
	uR = m.G1
	uS = m.G16
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	if n6 != 0 {
		goto cF
	}
	oa = 48667
cG:
	uU = m.Env.PyErr_Format(m, uT, uR+oa, b+208)
	a = m.M
	g = z
	h = fJ
	i = V
	j = fK
	goto a
cH:
	n0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < n0 {
		goto aA
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = n1
	if n1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aA:
	z = db
	V = fH
	goto ax
aB:
	dg = nW
	dh = nX
	di = nY
	dj = nV
	dk = nZ
	dl = 0
	goto n
aC:
	ut = *(*int32)(unsafe.Add(a, uint32(al)+4))
	uu = m.G32
	if ut == uu {
		goto cI
	}
	aT = 0
	ns = b + 332
	bW = al
	nt = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aT
	uv = Fn772(m, bW, ns, nt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = uv
	if aT == 0 {
		goto R
	}
	nu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nu {
		goto R
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nv
	if nv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
R:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c8
	nw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < nw {
		goto aD
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = nx
	if nx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aD:
	ny = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ny
	aw = 1661
	U = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if U == ny {
		o = d
		p = c8
		q = c
		r = aw
		s = e
		goto b
	}
	nz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	uw = m.G13
	if nz == uw {
		goto cK
	}
	ux = m.G11
	if nz != ux {
		goto cL
	}
	nA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if nA != 2 {
		bX = nA
		goto aE
	}
	nB = *(*int32)(unsafe.Add(a, uint32(U)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < nC {
		nD = nB
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = nC + 1
	uy = *(*int32)(unsafe.Add(a, uint32(U)+12))
	nD = uy
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(nD)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nE {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = nE + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = da
	fB = c9
	fC = da
aF:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+320))
	nK = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < nK {
		goto aG
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = nL
	if nL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	z = fB
	V = fC
	goto ax
aH:
	g = k
	h = nn
	i = f
	j = 0
	goto a
aI:
	g = k
	h = 1674
	i = f
	j = nm
	goto a
aJ:
	aU = f
	aV = k
	aW = c
	aX = nk
	aY = e
	aZ = 0
	a0 = nl
	goto e
aK:
	aU = f
	aV = k
	aW = c
	aX = nh
	aY = e
	aZ = ni
	a0 = nj
	goto e
aL:
	g = n
	h = 1681
	i = l
	j = ng
	goto a
aM:
	g = n
	h = 1682
	i = l
	j = 0
	goto a
aN:
	nf = 0
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf
	dg = m9
	dh = na
	di = nb
	dj = nc
	dk = ne
	dl = nf
	goto n
P:
	pV = m.G26
	if d == pV {
		goto aO
	}
	pW = m.G14
	if d == pW {
		goto aO
	}
	pX = m.G5
	if d != pX {
		goto cO
	}
aO:
	pY = m.G26
	hk = base.B2i32(d == pY)
cP:
	if hk != 0 {
		goto cQ
	}
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[49])))
	Z = Fn769(m, p0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Z
	ci = 1658
	if Z == 0 {
		o = d
		p = ce
		q = c
		r = ci
		s = e
		goto b
	}
	p1 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[50])))
	p2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if hm == 0 {
		goto cR
	}
	p3 = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, Z, hl)
	a = m.M
	I = p3
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = I
	if I == 0 {
		o = d
		p = ce
		q = c
		r = ci
		s = e
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hn {
		goto aP
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ho
	if ho != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	p5 = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[51])))
	hp = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hp {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hp + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cj
	d0 = 0
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[52])))
	aa = m.Env.PyObject_VectorcallMethod(m, p7, b+328, int32(-2147483646), d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aa
	Fn746(m, cj)
	a = m.M
	if aa == d0 {
		goto au
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	p8 = m.G33
	if hq == p8 {
		goto aQ
	}
	p9 = m.G5
	if aa == p9 {
		goto aQ
	}
	hr = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hr + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qa
	qb = m.G16
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = m.Env.PyErr_Format(m, qc, hr+29047, b)
	a = m.M
	goto au
cy:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto aR
	}
	pc = m.G20
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = m.G5
	pf = m.Env.PyErr_GivenExceptionMatches(m, gm, pd)
	a = m.M
	if pf != 0 {
		goto cU
	}
	m9 = 0
	na = 1655
	nb = pe
	nc = l0
	nd = b + 320
	ne = X
	goto aN
at:
	b0 = l0
	b1 = 1655
	b2 = gk
	b3 = gl
	goto f
cw:
	gf = 0
	gg = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	o7 = m.G5
	if gg < gf {
		gk = o7
		gl = gf
		goto at
	}
	gh = gg
	goto cx
aR:
	dN = Fn783(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dN
	pg = m.G5
	if dN != 0 {
		gn = dN
		goto cA
	}
	nV = l0
	nW = 0
	nX = 1655
	nY = pg
	nZ = X
	goto aB
cU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
cB:
	gr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gr {
		goto aS
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gs
	if gs != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aS:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+320))
	gt = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < gt {
		goto aT
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = gu
	if gu != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	pi = m.G5
	if gq != 1 {
		d = l0
		e = pi
		goto P
	}
	gv = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[46])))
	dP = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[53])))
	pk = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, pj, dP, pk)
	a = m.M
	if a6 == 0 {
		goto cV
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gw {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gw + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = a6
	Y = a6
cX:
	pq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	pr = m.G32
	if pq == pr {
		goto cY
	}
	gD = b + 332
	aB = 0
	a7 = Y
	gE = -2147483647
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aB
	ps = Fn772(m, a7, gD, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ps
	if aB == 0 {
		goto S
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gF {
		goto S
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gG
	if gG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
S:
	gH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gH {
		goto aU
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gI
	if gI != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aU:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = a8
	L = *(*int32)(unsafe.Add(a, uint32(b)+320))
	an = 1656
	pt = m.G5
	if L == a8 {
		b0 = l0
		b1 = an
		b2 = pt
		b3 = a8
		goto f
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	pu = m.G13
	if gJ == pu {
		goto c0
	}
	pv = m.G11
	if gJ != pv {
		goto c1
	}
	gK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if gK != 2 {
		ba = gK
		goto aV
	}
	gL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gM {
		gN = gL
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gM + 1
	pw = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gN = pw
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = a9
	dS = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(dS)))
	if gO <= 1073741823 {
		gU = gO
		gV = a9
		dV = dS
		goto aW
	}
	bc = a9
	bd = dS
aX:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+320))
	gW = *(*int32)(unsafe.Add(a, uint32(dW)))
	if gW <= 1073741823 {
		goto c3
	}
	bf = b + 320
	bg = bc
	bh = bd
o:
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	pS = m.G5
	he = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 1073741823 < he {
		goto aY
	}
	pT = m.G5
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(pT))) = hf
	if hf != 0 {
		goto aY
	}
	pU = m.G5
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hg {
		goto aZ
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hh
	if hh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aZ:
	d = bh
	e = bg
	goto P
cV:
	gx = m.Env.PyErr_Occurred(m)
	a = m.M
	if gx == 0 {
		goto a0
	}
	pl = m.G20
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	pn = m.Env.PyErr_GivenExceptionMatches(m, gx, pm)
	a = m.M
	if pn != 0 {
		goto c4
	}
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gy
	po = m.G5
	o = l0
	p = gy
	q = c
	r = 1656
	s = po
	goto b
a0:
	dQ = Fn783(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dQ
	pp = m.G5
	if dQ != 0 {
		Y = dQ
		goto cX
	}
	o = l0
	p = 0
	q = c
	r = 1656
	s = pp
	goto b
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cY:
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < gz {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = gz + 1
c5:
	gA = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gA {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gA + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cg
	gB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gB {
		goto a1
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gC
	if gC != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a1:
	gD = b + 328
	aB = dR
	a7 = cg
	gE = 2
	goto cZ
a2:
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	bf = ha
	bg = hb
	bh = hc
	goto o
c3:
	g8 = gW + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = g8
	g9 = b + 320
	if g8 != 0 {
		bf = g9
		bg = bc
		bh = bd
		goto o
	}
	ha = g9
	hb = bc
	hc = bd
	hd = dW
	goto a2
c1:
	C = m.Env.PyObject_GetIter(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = C
	pH = m.G5
	if C == 0 {
		b0 = l0
		b1 = an
		b2 = pH
		b3 = a8
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+320))
	gX = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < gX {
		goto a3
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = gY
	if gY != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
a3:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dY
	pI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(pI)+112))
	aC = m.T0[dZ].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aC
	if aC == dY {
		gZ = dY
		goto c7
	}
	be = m.T0[dZ].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if be != 0 {
		goto c8
	}
	gZ = 1
c7:
	g0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g0 {
		goto a4
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g1
	if g1 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a4:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ch
	pJ = m.G5
	pK = Fn1035(m)
	a = m.M
	if pK == ch {
		goto c9
	}
	o = l0
	p = ch
	q = c
	r = an
	s = pJ
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(dV))) = gU + 1
	bc = gV
	bd = dV
	goto aX
da:
	bb = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bb
	gS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gS {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gS + 1
db:
	dU = *(*int32)(unsafe.Add(a, uint32(L)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741824 <= gT {
		bc = bb
		bd = dU
		goto aX
	}
	gU = gT
	gV = bb
	dV = dU
	goto aW
aV:
	if ba < 3 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 2
	px = m.G1
	py = m.G34
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.Env.PyErr_Format(m, pz, px+107363, b+272)
	a = m.M
	pB = m.G5
	b0 = l0
	b1 = an
	b2 = pB
	b3 = a8
	goto f
c0:
	gP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if gP == 2 {
		goto da
	}
	ba = gP
	goto aV
dc:
	dT = 0
	pC = m.G5
	if ba < dT {
		o = l0
		p = dT
		q = c
		r = an
		s = pC
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ba
	gQ = m.G1
	if ba == 1 {
		goto dd
	}
	gR = 29282
de:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gQ + gR
	pD = m.G34
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, gQ+56102, b+288)
	a = m.M
	pG = m.G5
	o = l0
	p = dT
	q = c
	r = an
	s = pG
	goto b
dd:
	gR = 107899
	goto de
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gZ
	g6 = m.G1
	if aC != 0 {
		goto df
	}
	g7 = 29282
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g6 + g7
	pO = m.G34
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = m.Env.PyErr_Format(m, pP, g6+56102, b+304)
	a = m.M
	pR = m.G5
	o = l0
	p = ch
	q = c
	r = an
	s = pR
	goto b
c8:
	g2 = 0
	pL = m.T0[dZ].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	pM = Fn1038(m, pL, 2)
	a = m.M
	pN = m.G5
	if !(g2 <= pM) {
		oq = 1656
		or = pN
		os = be
		ot = g2
		goto aq
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if !(g3 <= 1073741823) {
		bf = b + 316
		bg = aC
		bh = be
		goto o
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g4
	g5 = b + 316
	if g4 == 0 {
		ha = g5
		hb = aC
		hc = be
		hd = C
		goto a2
	}
	bf = g5
	bg = aC
	bh = be
	goto o
df:
	g7 = 107899
	goto dg
cO:
	hi = 0
	hj = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if hi <= hj {
		hk = hj
		goto cP
	}
	b0 = d
	b1 = 1657
	b2 = e
	b3 = hi
	goto f
cQ:
	cl = 0
	t = Fn948(m, d, cl, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = t
	hH = 1660
	if t == cl {
		o = d
		p = cl
		q = c
		r = hH
		s = e
		goto b
	}
	qh = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[54])))
	if t != hI {
		goto dh
	}
	aD = 0
	ab = t
g:
	hR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hR {
		goto a5
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hS
	if hS != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	if aD != 0 {
		goto di
	}
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hT
	hU = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[46])))
	d7 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[55])))
	qw = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, qv, d7, qw)
	a = m.M
	if bl == hT {
		goto dj
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hV {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = hV + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bl
	al = bl
	goto aC
cR:
	p4 = m.Env.PyObject_GetAttr(m, Z, hl)
	a = m.M
	I = p4
	goto cS
aQ:
	qe = *(*int32)(unsafe.Add(a, uint32(I)+4))
	qf = m.G32
	if qe == qf {
		goto dl
	}
	d2 = 0
	bi = I
	hw = b + 332
	hx = -2147483647
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aa
	qg = Fn772(m, bi, hw, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = qg
	Fn746(m, d2)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hy {
		goto a6
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hz
	if hz != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a6:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hB {
		goto a7
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hC
	if hC != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a7:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if hE == hD {
		o = d
		p = hA
		q = c
		r = ci
		s = e
		goto b
	}
	d3 = 0
	Fn815(m, hE, d3, d3)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	hF = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < hF {
		goto a8
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = hG
	if hG != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	o = d
	p = d3
	q = c
	r = ci
	s = e
	goto b
dl:
	ck = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < hs {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = hs + 1
dn:
	ht = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ht {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ht + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ck
	hu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hu {
		goto a9
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hv
	if hv != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a9:
	d2 = d1
	bi = ck
	hw = b + 328
	hx = 2
	goto dm
dh:
	hJ = m.G5
	if t == hJ {
		aD = 1
		ab = hJ
		goto g
	}
	qi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	qj = m.G33
	if qi != qj {
		goto dp
	}
	d5 = 1
	qk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if qk != d5 {
		aD = d5
		ab = t
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t)+16))
	d6 = bj & 32
	hK = int32(uint32(bj)>>2) & 7
	if hK == 1 {
		goto dq
	}
	if hK != 2 {
		goto dr
	}
	if d6 == 0 {
		goto ds
	}
	if bj&64 != 0 {
		goto dt
	}
	hL = 28
du:
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(t+hL))))
	bk = ql
p:
	if bk != 91 {
		aD = d5
		ab = t
		goto g
	}
	aD = 0
	ab = t
	goto g
dp:
	hP = 0
	qt = m.Env.PyObject_RichCompare(m, t, hI, int32(2))
	a = m.M
	hQ = Fn963(m, qt)
	a = m.M
	if hQ < hP {
		o = d
		p = hP
		q = c
		r = hH
		s = e
		goto b
	}
	qu = *(*int32)(unsafe.Add(a, uint32(b)+320))
	aD = base.B2i32(hQ == 0)
	ab = qu
	goto g
dr:
	if d6 == 0 {
		goto dv
	}
	if bj&64 != 0 {
		goto dw
	}
	hN = 28
dx:
	hO = t + hN
dy:
	qs = *(*int32)(unsafe.Add(a, uint32(hO)))
	bk = qs
	goto p
ds:
	qp = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qq = int32(*(*uint16)(unsafe.Add(a, uint32(qp))))
	bk = qq
	goto p
dq:
	if d6 == 0 {
		goto dz
	}
	if bj&64 != 0 {
		goto dA
	}
	hM = 28
dB:
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(t+hM))))
	bk = qm
	goto p
dt:
	hL = 20
	goto du
dz:
	qn = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(qn))))
	bk = qo
	goto p
dA:
	hM = 20
	goto dB
dv:
	qr = *(*int32)(unsafe.Add(a, uint32(t)+28))
	hO = qr
	goto dy
dw:
	hN = 20
	goto dx
di:
	bm = b + 332
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	qA = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	d9 = qA
dC:
	ao = *(*int32)(unsafe.Add(a, uint32(d9)))
	if ao == 0 {
		goto dD
	}
	qB = m.G5
	if ao != qB {
		goto dE
	}
dD:
	hY = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if hY != 0 {
		d9 = hY
		goto dC
	}
	ea = 0
	ap = ea
	J = ea
	K = ea
dF:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h1
	h2 = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[46])))
	ec = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[56])))
	qE = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, qD, ec, qE)
	a = m.M
	if bn == h1 {
		goto dG
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h3 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = h3 + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bn
	ad = bn
dI:
	qI = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	qJ = m.G32
	if qI == qJ {
		goto dJ
	}
	bo = ad
	h9 = -2147483647
	aE = 0
	ia = bm
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aE
	qK = Fn772(m, bo, ia, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = qK
	if aE == 0 {
		goto T
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ib {
		goto T
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ic
	if ic != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < id {
		goto ba
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ie
	if ie != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ba:
	N = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if N == 0 {
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(N)+4))
	qL = m.G13
	if ig == qL {
		goto dL
	}
	qM = m.G11
	if ig != qM {
		goto dM
	}
	ih = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if ih != 2 {
		bp = ih
		goto bb
	}
	ii = *(*int32)(unsafe.Add(a, uint32(N)+12))
	co = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ij {
		ik = ii
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ij + 1
	qN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ik = qN
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	il = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < il {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = il + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cp
	ee = co
	ef = cp
bc:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ir = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < ir {
		goto bd
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = is
	if is != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	aq = ee
	ar = ef
U:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	iB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iB {
		goto be
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iC
	if iC != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
be:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = iD
	if J == iD {
		goto V
	}
	iE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iE {
		goto V
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iF
	if iF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	if ap == 0 {
		goto W
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iG {
		goto W
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iH
	if iH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
W:
	if K == 0 {
		k = aq
		f = ar
		goto q
	}
	iI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iI {
		k = aq
		f = ar
		goto q
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iJ
	if iJ != 0 {
		k = aq
		f = ar
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	k = aq
	f = ar
q:
	rR = m.G5
	rS = m.G14
	rT = m.G26
	kf = base.B2i32(f == rT) | (base.B2i32(f == rS) | base.B2i32(f == rR))
	if kf != 1 {
		goto dP
	}
	rU = m.G26
	ki = base.B2i32(f == rU)
dQ:
	if ki == 0 {
		goto bf
	}
	cJ = 0
	x = Fn948(m, f, cJ, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = x
	kj = 1670
	if x == cJ {
		g = k
		h = kj
		i = f
		j = cJ
		goto a
	}
	rV = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[57])))
	if x != kk {
		goto dR
	}
	aK = x
	cK = 1
X:
	ku = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ku {
		goto bg
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kv
	if kv != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bg:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cL
	if cK == cL {
		goto bf
	}
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = kw
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[49])))
	ah = Fn769(m, sa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ah
	cM = 1671
	if ah == kw {
		g = k
		h = cM
		i = f
		j = cL
		goto a
	}
	sb = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[50])))
	sc = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(sc)+72))
	if ky == 0 {
		goto dS
	}
	sd = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, ah, kx)
	a = m.M
	R = sd
dT:
	if R == 0 {
		g = k
		h = cM
		i = f
		j = cL
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kz {
		goto bh
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kA
	if kA != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	sf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	sg = m.G32
	if sf == sg {
		goto dU
	}
	as = R
	cN = 0
	cO = -2147483647
	cP = bm
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cN
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = si
	sj = Fn772(m, as, cP, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = sj
	sk = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn746(m, sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kF {
		goto bi
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kG
	if kG != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bi:
	kH = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if kH == 0 {
		nn = cM
		goto aH
	}
	eL = 0
	Fn815(m, kH, eL, eL)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(b)+320))
	kI = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < kI {
		goto bj
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = kJ
	if kJ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	g = k
	h = cM
	i = f
	j = eL
	goto a
dj:
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW == 0 {
		goto bk
	}
	qx = m.G20
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_GivenExceptionMatches(m, hW, qy)
	a = m.M
	if qz != 0 {
		goto dV
	}
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hX
	o = d
	p = hX
	q = c
	r = 1661
	s = e
	goto b
bk:
	d8 = Fn783(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = d8
	if d8 != 0 {
		al = d8
		goto aC
	}
	o = d
	p = 0
	q = c
	r = 1661
	s = e
	goto b
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bk
dE:
	hZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hZ {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = hZ + 1
dW:
	eb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < h0 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = h0 + 1
dX:
	qC = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	ap = ao
	J = eb
	K = qC
	goto dF
bl:
	if fw == 0 {
		dm = ft
		dn = fu
		do = e
		dp = fv
		dq = fx
		dr = fy
		ds = fz
		goto m
	}
	b4 = ft
	b5 = fu
	b6 = e
	b7 = fv
	b8 = fw
	b9 = fx
	ca = fy
	cb = fz
	goto O
h:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ct == cs {
		goto Z
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iP {
		goto Z
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iQ
	if iQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ae
	if ae == cu {
		af = cs
		goto bm
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ek
	iR = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < iR {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = iR + 1
dY:
	bt = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bt
	if bt == 0 {
		af = cs
		goto bm
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iS {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = iS + 1
dZ:
	af = bt
bm:
	iT = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[46])))
	el = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[49])))
	q3 = *(*int32)(unsafe.Add(a, uint32(el)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, q2, el, q3)
	a = m.M
	if bu == 0 {
		goto d0
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iU {
		P = bu
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = iU + 1
	P = bu
bn:
	q7 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[50])))
	q8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(q8)+72))
	if iY == 0 {
		goto d1
	}
	q9 = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, P, iX)
	a = m.M
	v = q9
d2:
	if v != 0 {
		goto d3
	}
	em = 0
	cD = em
	cE = 1668
	cF = P
	cG = em
	cH = em
aa:
	j8 = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	cI = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ap
	if cI == 0 {
		goto ab
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < j9 {
		goto ab
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ka
	if ka != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ab:
	if J == 0 {
		goto ac
	}
	kb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kb {
		goto ac
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kc
	if kc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	if K == 0 {
		goto ad
	}
	kd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kd {
		goto ad
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ke
	if ke != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	ft = 0
	fu = cE
	fv = d
	fw = cF
	fx = cG
	fy = cH
	fz = cD
	goto bl
c:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if cr == 0 {
		goto h
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iN {
		goto h
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iO
	if iO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto h
dG:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto bo
	}
	qF = m.G20
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = m.Env.PyErr_GivenExceptionMatches(m, h4, qG)
	a = m.M
	if qH != 0 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	goto c
bo:
	ed = Fn783(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ed
	if ed == 0 {
		goto c
	}
	ad = ed
	goto dI
d4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
dJ:
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < h5 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = h5 + 1
d5:
	h6 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < h6 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = h6 + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cn
	h7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < h7 {
		goto bp
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h8
	if h8 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bp:
	bo = cn
	h9 = 2
	aE = cm
	ia = b + 328
	goto dK
r:
	iL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iL {
		goto c
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iM
	if iM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
d7:
	if 1073741823 < cq {
		goto r
	}
	iK = cq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iK
	if iK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto r
dM:
	A = m.Env.PyObject_GetIter(m, N)
	a = m.M
	if A == 0 {
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+320))
	it = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < it {
		goto bq
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = iu
	if iu != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bq:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ei
	qV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(qV)+112))
	O = m.T0[ej].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if O == ei {
		iv = ei
		goto d8
	}
	bs = m.T0[ej].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bs
	if bs != 0 {
		goto d9
	}
	iv = 1
d8:
	iw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iw {
		goto br
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ix
	if ix != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
br:
	qW = Fn1035(m)
	a = m.M
	if qW != 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iv
	iy = m.G1
	if O != 0 {
		goto eb
	}
	iz = 29282
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iy + iz
	qX = m.G34
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_Format(m, qY, iy+56102, b+192)
	a = m.M
ea:
	if O != 0 {
		goto r
	}
	goto c
ed:
	bq = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bq
	ip = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ip {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ip + 1
ee:
	br = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = br
	iq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iq {
		ee = bq
		ef = br
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = iq + 1
	ee = bq
	ef = br
	goto bc
bb:
	if bp < 3 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	qO = m.G1
	qP = m.G34
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	qR = m.Env.PyErr_Format(m, qQ, qO+107363, b+160)
	a = m.M
	goto c
dL:
	im = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if im == 2 {
		goto ed
	}
	bp = im
	goto bb
ef:
	if bp < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bp
	in = m.G1
	if bp == 1 {
		goto eg
	}
	io = 29282
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = in + io
	qS = m.G34
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = m.Env.PyErr_Format(m, qT, in+56102, b+176)
	a = m.M
	goto c
eg:
	io = 107899
	goto eh
d9:
	q0 = m.T0[ej].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	q1 = Fn1038(m, q0, 2)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(A)))
	if q1 < 0 {
		goto d7
	}
	if 1073741823 < cq {
		aq = O
		ar = bs
		goto U
	}
	iA = cq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iA
	if iA != 0 {
		aq = O
		ar = bs
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aq = O
	ar = bs
	goto U
eb:
	iz = 107899
	goto ec
d:
	j7 = 0
	cD = aH
	cE = aI
	cF = j7
	cG = j7
	cH = aJ
	goto aa
bs:
	j6 = 0
	aH = j6
	aI = 1668
	aJ = j6
	goto d
d0:
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto ei
	}
	q4 = m.G20
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = m.Env.PyErr_GivenExceptionMatches(m, iV, q5)
	a = m.M
	if q6 == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	iW = Fn783(m, el)
	a = m.M
	if iW == 0 {
		goto bs
	}
	P = iW
	goto bn
d1:
	ra = m.Env.PyObject_GetAttr(m, P, iX)
	a = m.M
	v = ra
	goto d2
d3:
	iZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iZ {
		goto bt
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = i0
	if i0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bt:
	G = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if G == v {
		cw = 1
		goto ae
	}
	rb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+84))
	if -1 < rc {
		goto af
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if rd&64 == 0 {
		goto af
	}
	re = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(re)+84))
	if -1 < i1 {
		goto bu
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if rf&64 == 0 {
		goto bu
	}
	i2 = 1
	if G == v {
		bv = i2
		goto i
	}
	en = *(*int32)(unsafe.Add(a, uint32(G)+172))
	if en == 0 {
		goto ej
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(en)+8))
	if 1 <= i3 {
		goto ek
	}
	i7 = 0
el:
	cw = i7
ae:
	jf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jf {
		goto bv
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jg
	if jg != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bv:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ae == 0 {
		goto bw
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if ro == af {
		goto bw
	}
	rp = m.Env.PyException_SetTraceback(m, ae, af)
	a = m.M
bw:
	cy = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = ae
	if cy == 0 {
		goto ag
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jh {
		goto ag
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ji
	if ji != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ag:
	if cx == 0 {
		goto ah
	}
	jj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jj {
		goto ah
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jk
	if jk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ah:
	if af == 0 {
		goto ai
	}
	jl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jl {
		goto ai
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jm
	if jm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ai:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bx
	if cw != 0 {
		goto em
	}
	aH = 0
	aI = 1667
	aJ = bx
	goto d
af:
	rn = m.Env.PyErr_GivenExceptionMatches(m, G, v)
	a = m.M
	cw = rn
	goto ae
bu:
	if i1&67108864 == 0 {
		goto af
	}
	er = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= er {
		goto en
	}
	ex = 0
bx:
	cw = ex
	goto ae
i:
	i7 = bv
	goto el
ej:
	eq = G
eo:
	if eq == 0 {
		goto ep
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(eq)+128))
	if i6 != v {
		eq = i6
		goto eo
	}
	bv = i2
	goto i
ek:
	eo = en + 16
	ep = i3 + -1
eq:
	i4 = *(*int32)(unsafe.Add(a, uint32(eo)))
	i5 = base.B2i32(i4 == v)
	if i4 == v {
		bv = i5
		goto i
	}
	if ep != 0 {
		eo = eo + 4
		ep = ep + -1
		goto eq
	}
	bv = i5
	goto i
ep:
	rg = m.G23
	bv = base.B2i32(v == rg)
	goto i
en:
	es = v + 16
	i8 = er
er:
	rh = *(*int32)(unsafe.Add(a, uint32(es)))
	if G == rh {
		goto es
	}
	i9 = i8 + -1
	if i9 != 0 {
		es = es + 4
		i8 = i9
		goto er
	}
	et = 0
et:
	aF = *(*int32)(unsafe.Add(a, uint32(v+16+et<<2)))
	ri = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+84))
	if -1 < rj {
		goto j
	}
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if rk&64 == 0 {
		goto j
	}
	cv = 1
	if G == aF {
		bw = cv
		goto k
	}
	eu = *(*int32)(unsafe.Add(a, uint32(G)+172))
	if eu == 0 {
		goto eu
	}
	ja = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	if ja < 1 {
		goto j
	}
	ev = eu + 16
	jb = ja
ev:
	rl = *(*int32)(unsafe.Add(a, uint32(ev)))
	if rl == aF {
		bw = cv
		goto k
	}
	jc = jb + -1
	if jc == 0 {
		goto j
	}
	ev = ev + 4
	jb = jc
	goto ev
es:
	ex = 1
	goto bx
k:
	ex = bw
	goto bx
ew:
	bw = 0
	goto k
j:
	je = et + 1
	if je != er {
		et = je
		goto et
	}
	goto ew
eu:
	ew = G
ex:
	if ew == 0 {
		goto ey
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ew)+128))
	if jd != aF {
		ew = jd
		goto ex
	}
	bw = cv
	goto k
ey:
	rm = m.G23
	if aF == rm {
		bw = cv
		goto k
	}
	goto j
em:
	cz = m.G1
	Fn780(m, cz+50367, 1667, cz+2244)
	a = m.M
	Fn941(m, ac, b+324, b+316, b+320)
	a = m.M
	rq = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[46])))
	ey = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[59])))
	rr = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, rq, ey, rr)
	a = m.M
	if by == 0 {
		goto ez
	}
	jn = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jn {
		Q = by
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = jn + 1
	Q = by
by:
	rv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	rw = m.G32
	if rv == rw {
		goto eA
	}
	bz = Q
	aG = 0
	ju = -2147483647
	jv = bm
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aG
	w = Fn772(m, bz, jv, ju)
	a = m.M
	if aG == 0 {
		goto aj
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jw {
		goto aj
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jx
	if jx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aj:
	jy = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jy {
		goto bz
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jz
	if jz != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bz:
	eB = 0
	bA = 1669
	if w != 0 {
		goto eC
	}
	aH = 0
	aI = bA
	aJ = eB
	goto d
bA:
	aH = 0
	aI = 1669
	aJ = bx
	goto d
ez:
	jo = m.Env.PyErr_Occurred(m)
	a = m.M
	if jo == 0 {
		goto eD
	}
	rs = m.G20
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_GivenExceptionMatches(m, jo, rt)
	a = m.M
	if ru == 0 {
		goto bA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	jp = Fn783(m, ey)
	a = m.M
	if jp == 0 {
		goto bA
	}
	Q = jp
	goto by
eA:
	ez = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < jq {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = jq + 1
eE:
	jr = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < jr {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = jr + 1
eF:
	js = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < js {
		goto bB
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jt
	if jt != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bB:
	bz = ez
	aG = eA
	ju = 2
	jv = b + 328
	goto eB
eC:
	jA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	rx = m.G13
	if jA == rx {
		goto eG
	}
	ry = m.G11
	if jA != ry {
		goto eH
	}
	jB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if jB != 2 {
		bB = jB
		goto bC
	}
	jC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jD {
		jE = jC
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = jD + 1
	rz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	jE = rz
eI:
	eC = *(*int32)(unsafe.Add(a, uint32(jE)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(eC)))
	if jF <= 1073741823 {
		jL = cA
		eF = eC
		jM = jF
		goto bD
	}
	bC = cA
	bD = eC
bE:
	jN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jN {
		bF = bC
		bG = bD
		goto s
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jO
	if jO == 0 {
		jV = bC
		jW = bD
		jX = w
		goto bF
	}
	bF = bC
	bG = bD
s:
	jY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jY {
		goto bG
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jZ
	if jZ != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bG:
	rK = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn746(m, rK)
	a = m.M
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eH
	rL = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn746(m, rL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eH
	rM = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn746(m, rM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eH
	Fn1040(m, ac, J, ap, K)
	a = m.M
	k = bF
	f = bG
	goto q
bH:
	j1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < j1 {
		goto bI
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = j2
	if j2 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bI:
	j3 = 0
	rN = Fn1035(m)
	a = m.M
	if rN != 0 {
		aH = ag
		aI = bA
		aJ = j3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j0
	j4 = m.G1
	if ag != 0 {
		goto eJ
	}
	j5 = 29282
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j4 + j5
	rO = m.G34
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_Format(m, rP, j4+56102, b+144)
	a = m.M
	aH = ag
	aI = bA
	aJ = j3
	goto d
bF:
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
	bF = jV
	bG = jW
	goto s
eL:
	jQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jQ {
		goto bJ
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jR
	if jR != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bJ:
	rH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(rH)+112))
	ag = m.T0[eG].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ag != 0 {
		goto eM
	}
	j0 = 0
	goto bH
t:
	jP = 0
	cD = jP
	cE = bA
	cF = jP
	cG = w
	cH = cC
	goto aa
eH:
	D = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if D != 0 {
		goto eL
	}
	cC = eB
	goto t
bD:
	*(*int32)(unsafe.Add(a, uint32(eF))) = jM + 1
	bC = jL
	bD = eF
	goto bE
eN:
	cB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	jJ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jJ {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = jJ + 1
eO:
	eE = *(*int32)(unsafe.Add(a, uint32(w)+20))
	jK = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741824 <= jK {
		bC = cB
		bD = eE
		goto bE
	}
	jL = cB
	eF = eE
	jM = jK
	goto bD
bC:
	if bB < 3 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	rA = m.G1
	rB = m.G34
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_Format(m, rC, rA+107363, b+112)
	a = m.M
	cC = eB
	goto t
eG:
	jG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if jG == 2 {
		goto eN
	}
	bB = jG
	goto bC
eP:
	eD = 0
	if bB < eD {
		cC = eD
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bB
	jH = m.G1
	if bB == 1 {
		goto eQ
	}
	jI = 29282
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jH + jI
	rE = m.G34
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = m.Env.PyErr_Format(m, rF, jH+56102, b+128)
	a = m.M
	cC = eD
	goto t
eQ:
	jI = 107899
	goto eR
eM:
	bE = m.T0[eG].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if bE == 0 {
		j0 = 1
		goto bH
	}
	jS = 0
	rI = m.T0[eG].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	rJ = Fn1038(m, rI, 2)
	a = m.M
	if !(jS <= rJ) {
		cD = ag
		cE = bA
		cF = bE
		cG = jS
		cH = D
		goto aa
	}
	jT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jT {
		bF = ag
		bG = bE
		goto s
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jU
	if jU != 0 {
		bF = ag
		bG = bE
		goto s
	}
	jV = ag
	jW = bE
	jX = D
	goto bF
eJ:
	j5 = 107899
	goto eK
dP:
	kg = 0
	kh = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if kg <= kh {
		ki = kh
		goto dQ
	}
	g = k
	h = 1670
	i = f
	j = kg
	goto a
bf:
	sl = m.G5
	if e == sl {
		goto bK
	}
	eN = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eN
	eO = 1673
	eP = 0
	if eN == eP {
		g = k
		h = eO
		i = f
		j = eP
		goto a
	}
	kK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kK {
		kL = eN
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kK + 1
	sm = *(*int32)(unsafe.Add(a, uint32(b)+320))
	kL = sm
eS:
	sn = *(*int32)(unsafe.Add(a, uint32(kL)+12))
	*(*int32)(unsafe.Add(a, uint32(sn))) = e
	kM = *(*int32)(unsafe.Add(a, uint32(b)+320))
	kN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+56))
	if kO == 0 {
		goto eT
	}
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+8))
	if kP != 0 {
		goto eU
	}
eT:
	so = *(*int32)(unsafe.Add(a, uint32(kN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = so
	sp = m.G1
	sq = m.G16
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	if kM != 0 {
		goto eV
	}
	kQ = 48667
eW:
	ss = m.Env.PyErr_Format(m, sr, sp+kQ, b+96)
	a = m.M
	g = k
	h = eO
	i = f
	j = eP
	goto a
dR:
	kl = m.G5
	if x == kl {
		aK = kl
		cK = 0
		goto X
	}
	rW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	rX = m.G33
	if rW != rX {
		goto eX
	}
	rY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if rY != 1 {
		goto eY
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eI = bH & 32
	km = int32(uint32(bH)>>2) & 7
	if km == 1 {
		goto eZ
	}
	if km != 2 {
		goto e0
	}
	if eI == 0 {
		goto e1
	}
	if bH&64 != 0 {
		goto e2
	}
	kn = 28
e3:
	rZ = int32(*(*uint16)(unsafe.Add(a, uint32(x+kn))))
	bI = rZ
u:
	if bI == 64 {
		kr = 2
		goto e4
	}
eY:
	kr = 3
e4:
	aK = x
	cK = base.B2i32(2 == kr)
	goto X
eX:
	ks = 0
	r7 = m.Env.PyObject_RichCompare(m, x, kk, int32(2))
	a = m.M
	kt = Fn963(m, r7)
	a = m.M
	if kt < ks {
		g = k
		h = kj
		i = f
		j = ks
		goto a
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	aK = r8
	cK = kt
	goto X
e0:
	if eI == 0 {
		goto e5
	}
	if bH&64 != 0 {
		goto e6
	}
	kp = 28
e7:
	kq = x + kp
e8:
	r6 = *(*int32)(unsafe.Add(a, uint32(kq)))
	bI = r6
	goto u
e1:
	r3 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(r3))))
	bI = r4
	goto u
eZ:
	if eI == 0 {
		goto e9
	}
	if bH&64 != 0 {
		goto fa
	}
	ko = 28
fb:
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(x+ko))))
	bI = r0
	goto u
e2:
	kn = 20
	goto e3
e9:
	r1 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(r1))))
	bI = r2
	goto u
fa:
	ko = 20
	goto fb
e5:
	r5 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	kq = r5
	goto e8
e6:
	kp = 20
	goto e7
dS:
	se = m.Env.PyObject_GetAttr(m, ah, kx)
	a = m.M
	R = se
	goto dT
dU:
	aL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aL
	bJ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	kB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kB {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = kB + 1
fc:
	kC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kC {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kC + 1
fd:
	eJ = 2
	eK = b + 328
	kD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kD {
		as = bJ
		cN = aL
		cO = eJ
		cP = eK
		goto Y
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kE
	if kE != 0 {
		as = bJ
		cN = aL
		cO = eJ
		cP = eK
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	as = bJ
	cN = aL
	cO = eJ
	cP = eK
	goto Y
bK:
	sw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sx = m.G11
	if sw != sx {
		goto fe
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kU <= cQ {
		goto bL
	}
	if cQ <= kU>>1 {
		goto bL
	}
	kV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kV {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = kV + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cQ + 1
	sy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sy+cQ<<2))) = k
v:
	if kf == 0 {
		goto fg
	}
	sC = m.G26
	k1 = base.B2i32(f == sC)
fh:
	if k1 == 0 {
		aS = k
		av = f
		goto w
	}
	cS = 0
	y = Fn948(m, f, cS, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = y
	k2 = 1675
	if y == cS {
		g = k
		h = k2
		i = f
		j = cS
		goto a
	}
	sD = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[60])))
	if y != k3 {
		goto fi
	}
	aM = y
	cT = 1
ak:
	ld = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ld {
		goto bM
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = le
	if le != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bM:
	lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = lf
	if cT == lf {
		aS = k
		av = f
		goto w
	}
	sR = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[61])))
	sS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(sS)+72))
	if lh == 0 {
		goto fj
	}
	sT = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, c, lg)
	a = m.M
	eT = sT
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eT
	bM = 1676
	if eT == 0 {
		nn = bM
		goto aH
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cU
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[49])))
	ai = Fn769(m, sW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ai
	if ai == cU {
		g = k
		h = bM
		i = f
		j = cU
		goto a
	}
	sX = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[62])))
	sY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(sY)+72))
	if lj == 0 {
		goto fl
	}
	sZ = m.T0[lj].(func(*base.Module, int32, int32) int32)(m, ai, li)
	a = m.M
	S = sZ
fm:
	if S == 0 {
		g = k
		h = bM
		i = f
		j = cU
		goto a
	}
	lk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lk {
		goto bN
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ll
	if ll != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	s1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	s2 = m.G32
	if s1 == s2 {
		goto fn
	}
	at = S
	cV = 0
	cW = -2147483647
	cX = bm
al:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cV
	s3 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = s4
	aO = Fn772(m, at, cX, cW)
	a = m.M
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn746(m, s5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	lq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lq {
		goto bO
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lr
	if lr != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bO:
	eW = 0
	if aO == eW {
		nk = bM
		nl = eW
		goto aJ
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	s7 = Fn1026(m, s6, aO)
	a = m.M
	if s7 == -1 {
		nh = bM
		ni = aO
		nj = eW
		goto aK
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ls = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < ls {
		goto bP
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = lt
	if lt != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bP:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eY
	lu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lu {
		goto bQ
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lv
	if lv != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bQ:
	eZ = 1678
	e0 = 0
	aj = Fn948(m, c, e0, e0)
	a = m.M
	if aj == e0 {
		nk = eZ
		nl = eY
		goto aJ
	}
	s8 = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[64])))
	s9 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if lx == 0 {
		goto fo
	}
	ta = m.T0[lx].(func(*base.Module, int32, int32) int32)(m, aj, lw)
	a = m.M
	e1 = ta
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = e1
	if e1 == 0 {
		nh = eZ
		ni = aj
		nj = eY
		goto aK
	}
	ly = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ly {
		goto bR
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lz
	if lz != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bR:
	tc = m.G1
	lA = 0
	td = *(*int32)(unsafe.Add(a, uint32(b)+320))
	te = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[65])))
	lB = Fn962(m, td, te)
	a = m.M
	if lB < lA {
		g = k
		h = eZ
		i = f
		j = lA
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	lC = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lC {
		goto bS
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = lD
	if lD != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
bS:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cY
	if lB == cY {
		goto bT
	}
	e3 = 0
	e4 = Fn948(m, c, e3, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = e4
	e5 = 1679
	if e4 == e3 {
		g = k
		h = e5
		i = f
		j = cY
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+56))
	if lF == 0 {
		goto fq
	}
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+8))
	if lG != 0 {
		goto fr
	}
fq:
	tf = *(*int32)(unsafe.Add(a, uint32(lE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tf
	tg = m.G1
	th = m.G16
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	tj = m.Env.PyErr_Format(m, ti, tg+10760, b+80)
	a = m.M
	g = k
	h = e5
	i = f
	j = cY
	goto a
eU:
	kR = 0
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[66])))
	sv = m.T0[kP].(func(*base.Module, int32, int32, int32) int32)(m, k, su, kM)
	a = m.M
	if sv < kR {
		g = k
		h = eO
		i = f
		j = kR
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	kS = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < kS {
		goto bU
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = kT
	if kT != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	goto bK
eV:
	kQ = 10760
	goto eW
fe:
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
	eR = 0
	cR = m.Env.PyObject_VectorcallMethod(m, sB, b+328, int32(-2147483646), eR)
	a = m.M
	if cR == eR {
		nm = eR
		goto aI
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kX {
		goto v
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = kY
	if kY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	goto v
bL:
	kW = 0
	sz = m.Env.PyList_Append(m, c, k)
	a = m.M
	if kW <= sz {
		goto v
	}
	nm = kW
	goto aI
fg:
	kZ = 0
	k0 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if kZ <= k0 {
		k1 = k0
		goto fh
	}
	g = k
	h = 1675
	i = f
	j = kZ
	goto a
bV:
	m8 = 0
	ft = n
	fu = 1682
	fv = l
	fw = au
	fx = m8
	fy = mO
	fz = m8
	goto bl
w:
	fr = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fr
	if fr != 0 {
		goto fs
	}
	g = aS
	h = 1684
	i = av
	j = 0
	goto a
fi:
	k4 = m.G5
	if y == k4 {
		aM = k4
		cT = 0
		goto ak
	}
	sE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	sF = m.G33
	if sE != sF {
		goto ft
	}
	sG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if sG != 1 {
		goto fu
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eS = bK & 32
	k5 = int32(uint32(bK)>>2) & 7
	if k5 == 1 {
		goto fv
	}
	if k5 != 2 {
		goto fw
	}
	if eS == 0 {
		goto fx
	}
	if bK&64 != 0 {
		goto fy
	}
	k6 = 28
fz:
	sH = int32(*(*uint16)(unsafe.Add(a, uint32(y+k6))))
	bL = sH
x:
	if bL == 46 {
		la = 2
		goto fA
	}
fu:
	la = 3
fA:
	aM = y
	cT = base.B2i32(2 == la)
	goto ak
ft:
	lb = 0
	sP = m.Env.PyObject_RichCompare(m, y, k3, int32(2))
	a = m.M
	lc = Fn963(m, sP)
	a = m.M
	if lc < lb {
		g = k
		h = k2
		i = f
		j = lb
		goto a
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	aM = sQ
	cT = lc
	goto ak
fw:
	if eS == 0 {
		goto fB
	}
	if bK&64 != 0 {
		goto fC
	}
	k8 = 28
fD:
	k9 = y + k8
fE:
	sO = *(*int32)(unsafe.Add(a, uint32(k9)))
	bL = sO
	goto x
fx:
	sL = *(*int32)(unsafe.Add(a, uint32(y)+28))
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(sL))))
	bL = sM
	goto x
fv:
	if eS == 0 {
		goto fF
	}
	if bK&64 != 0 {
		goto fG
	}
	k7 = 28
fH:
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(y+k7))))
	bL = sI
	goto x
fy:
	k6 = 20
	goto fz
fF:
	sJ = *(*int32)(unsafe.Add(a, uint32(y)+28))
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(sJ))))
	bL = sK
	goto x
fG:
	k7 = 20
	goto fH
fB:
	sN = *(*int32)(unsafe.Add(a, uint32(y)+28))
	k9 = sN
	goto fE
fC:
	k8 = 20
	goto fD
fj:
	sU = m.Env.PyObject_GetAttr(m, c, lg)
	a = m.M
	eT = sU
	goto fk
fl:
	s0 = m.Env.PyObject_GetAttr(m, ai, li)
	a = m.M
	S = s0
	goto fm
fn:
	aN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aN
	bN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lm {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = lm + 1
fI:
	ln = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ln {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = ln + 1
fJ:
	eU = 2
	eV = b + 328
	lo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < lo {
		at = bN
		cV = aN
		cW = eU
		cX = eV
		goto al
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = lp
	if lp != 0 {
		at = bN
		cV = aN
		cW = eU
		cX = eV
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	at = bN
	cV = aN
	cW = eU
	cX = eV
	goto al
fo:
	tb = m.Env.PyObject_GetAttr(m, aj, lw)
	a = m.M
	e1 = tb
	goto fp
bT:
	n = k
	l = f
y:
	tn = m.G26
	if l == tn {
		goto bW
	}
	to = m.G14
	if l == to {
		goto bW
	}
	tp = m.G5
	if l != tp {
		goto fK
	}
bW:
	tq = m.G26
	lM = base.B2i32(l == tq)
fL:
	if lM == 0 {
		aS = n
		av = l
		goto w
	}
	cZ = 0
	u = Fn948(m, l, cZ, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = u
	lN = 1680
	if u == cZ {
		g = n
		h = lN
		i = l
		j = cZ
		goto a
	}
	tr = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[60])))
	if u != lO {
		goto fM
	}
	ak = u
	aP = 0
l:
	lX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lX {
		goto bX
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lY
	if lY != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	if aP != 0 {
		aS = n
		av = l
		goto w
	}
	lZ = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[46])))
	e9 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[68])))
	tG = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, tF, e9, tG)
	a = m.M
	if bQ == 0 {
		goto fN
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < l1 {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = l1 + 1
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bQ
	aQ = bQ
fP:
	tK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tL = m.G11
	if tK != tL {
		goto fQ
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l4 <= c0 {
		goto bY
	}
	if c0 <= l4>>1 {
		goto bY
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < l5 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = l5 + 1
fR:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c0 + 1
	tM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(tM+c0<<2))) = aQ
z:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+320))
	l9 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < l9 {
		goto bZ
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = ma
	if ma != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
bZ:
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = mb
	mc = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[46])))
	fd = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[59])))
	tR = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, tQ, fd, tR)
	a = m.M
	if bR == mb {
		goto fS
	}
	md = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < md {
		H = bR
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = md + 1
	H = bR
b0:
	mg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+56))
	if mh == 0 {
		goto fT
	}
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	if mi != 0 {
		goto fU
	}
fT:
	tV = *(*int32)(unsafe.Add(a, uint32(mg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = tV
	tW = m.G1
	tX = m.G16
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = m.Env.PyErr_Format(m, tY, tW+72199, b+16)
	a = m.M
	m9 = n
	na = 1682
	nb = e
	nc = l
	nd = b + 316
	ne = H
	goto aN
fr:
	lH = 0
	tk = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[69])))
	tm = m.T0[lG].(func(*base.Module, int32, int32, int32) int32)(m, c, tl, e4)
	a = m.M
	if tm < lH {
		g = k
		h = e5
		i = f
		j = lH
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	lI = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < lI {
		goto b1
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lJ
	if lJ != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	goto bT
fK:
	lK = 0
	lL = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if lK <= lL {
		lM = lL
		goto fL
	}
	g = n
	h = 1680
	i = l
	j = lK
	goto a
fM:
	e7 = 1
	lP = m.G5
	if u == lP {
		ak = lP
		aP = e7
		goto l
	}
	ts = *(*int32)(unsafe.Add(a, uint32(u)+4))
	tt = m.G33
	if ts != tt {
		goto fV
	}
	tu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if tu != 1 {
		ak = u
		aP = e7
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	e8 = bO & 32
	lQ = int32(uint32(bO)>>2) & 7
	if lQ == 1 {
		goto fW
	}
	if lQ != 2 {
		goto fX
	}
	if e8 == 0 {
		goto fY
	}
	if bO&64 != 0 {
		goto fZ
	}
	lR = 28
f0:
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(u+lR))))
	bP = tv
A:
	if bP != 46 {
		ak = u
		aP = e7
		goto l
	}
	ak = u
	aP = 0
	goto l
fV:
	lV = 0
	tD = m.Env.PyObject_RichCompare(m, u, lO, int32(2))
	a = m.M
	lW = Fn963(m, tD)
	a = m.M
	if lW < lV {
		g = n
		h = lN
		i = l
		j = lV
		goto a
	}
	tE = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ak = tE
	aP = base.B2i32(lW == 0)
	goto l
fX:
	if e8 == 0 {
		goto f1
	}
	if bO&64 != 0 {
		goto f2
	}
	lT = 28
f3:
	lU = u + lT
f4:
	tC = *(*int32)(unsafe.Add(a, uint32(lU)))
	bP = tC
	goto A
fY:
	tz = *(*int32)(unsafe.Add(a, uint32(u)+28))
	tA = int32(*(*uint16)(unsafe.Add(a, uint32(tz))))
	bP = tA
	goto A
fW:
	if e8 == 0 {
		goto f5
	}
	if bO&64 != 0 {
		goto f6
	}
	lS = 28
f7:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(u+lS))))
	bP = tw
	goto A
fZ:
	lR = 20
	goto f0
f5:
	tx = *(*int32)(unsafe.Add(a, uint32(u)+28))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(tx))))
	bP = ty
	goto A
f6:
	lS = 20
	goto f7
f1:
	tB = *(*int32)(unsafe.Add(a, uint32(u)+28))
	lU = tB
	goto f4
f2:
	lT = 20
	goto f3
fN:
	l2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l2 == 0 {
		goto b2
	}
	tH = m.G20
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	tJ = m.Env.PyErr_GivenExceptionMatches(m, l2, tI)
	a = m.M
	if tJ != 0 {
		goto f8
	}
	l3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = l3
	g = n
	h = 1681
	i = l
	j = l3
	goto a
b2:
	fa = Fn783(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fa
	if fa != 0 {
		aQ = fa
		goto fP
	}
	g = n
	h = 1681
	i = l
	j = 0
	goto a
f8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b2
fQ:
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
	fb = 0
	c1 = m.Env.PyObject_VectorcallMethod(m, tP, b+328, int32(-2147483646), fb)
	a = m.M
	if c1 == fb {
		ng = fb
		goto aL
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < l7 {
		goto z
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = l8
	if l8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	goto z
bY:
	l6 = 0
	tN = m.Env.PyList_Append(m, c, aQ)
	a = m.M
	if l6 <= tN {
		goto z
	}
	ng = l6
	goto aL
fS:
	me = m.Env.PyErr_Occurred(m)
	a = m.M
	if me == 0 {
		goto f9
	}
	tS = m.G20
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = m.Env.PyErr_GivenExceptionMatches(m, me, tT)
	a = m.M
	if tU == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f9:
	mf = Fn783(m, fd)
	a = m.M
	if mf == 0 {
		goto aM
	}
	H = mf
	goto b0
fU:
	t0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[70])))
	fe = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, l, t1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fe
	if fe == 0 {
		dg = n
		dh = 1682
		di = e
		dj = l
		dk = H
		dl = 0
		goto n
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	t3 = m.G32
	if t2 == t3 {
		goto ga
	}
	aR = 0
	mn = -2147483647
	bS = H
	mo = bm
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aR
	t4 = Fn772(m, bS, mo, mn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = t4
	if aR == 0 {
		goto am
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mp {
		goto am
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mq
	if mq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
am:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+316))
	mr = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < mr {
		goto b3
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = ms
	if ms != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	mt = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < mt {
		goto b4
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = mu
	if mu != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
b4:
	bT = 1682
	c2 = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if T == c2 {
		g = n
		h = bT
		i = l
		j = c2
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	t5 = m.G13
	if mv == t5 {
		goto gc
	}
	t6 = m.G11
	if mv != t6 {
		goto gd
	}
	mw = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if mw != 2 {
		bU = mw
		goto b5
	}
	mx = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(mx)))
	my = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < my {
		mz = mx
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = my + 1
	t7 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	mz = t7
ge:
	fj = *(*int32)(unsafe.Add(a, uint32(mz)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < mA {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = mA + 1
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fj
	fm = fi
b6:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+320))
	mG = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mG {
		goto b7
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = mH
	if mH != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	B = fm
an:
	mS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mS {
		goto b8
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mT
	if mT != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b8:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+316))
	mU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mU {
		goto b9
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mV
	if mV != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	uj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uk = m.G11
	if uj != uk {
		goto gg
	}
	mW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mW <= c4 {
		goto ca
	}
	if c4 <= mW>>1 {
		goto ca
	}
	mX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mX {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = mX + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c4 + 1
	ul = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ul+c4<<2))) = B
gi:
	n = B
	l = bV
	goto y
ga:
	ff = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(H)+12))
	mj = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < mj {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = mj + 1
gj:
	mk = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < mk {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = mk + 1
gk:
	ml = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ml {
		goto cb
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mm
	if mm != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cb:
	aR = fg
	mn = 2
	bS = ff
	mo = b + 328
	goto gb
cc:
	aU = bV
	aV = B
	aW = c
	aX = m4
	aY = e
	aZ = m5
	a0 = 0
	goto e
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mL
	m2 = m.G1
	if au != 0 {
		goto gm
	}
	m3 = 29282
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m2 + m3
	up = m.G34
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	ur = m.Env.PyErr_Format(m, uq, m2+56102, b+64)
	a = m.M
	goto bV
gd:
	E = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if E == 0 {
		g = n
		h = bT
		i = l
		j = c2
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+320))
	mI = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mI {
		goto cd
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = mJ
	if mJ != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
cd:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fp
	uf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(uf)+112))
	au = m.T0[fq].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if au == fp {
		mL = fp
		goto gp
	}
	mK = m.T0[fq].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = mK
	if mK != 0 {
		goto gq
	}
	mL = 1
gp:
	mM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mM {
		goto ce
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mN
	if mN != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ce:
	mO = 0
	ug = Fn1035(m)
	a = m.M
	if ug == mO {
		goto gl
	}
	goto bV
gr:
	c3 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	mE = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mE {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = mE + 1
gs:
	fl = *(*int32)(unsafe.Add(a, uint32(T)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fl
	mF = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mF {
		fm = c3
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = mF + 1
	fm = c3
	goto b6
b5:
	if bU < 3 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	t8 = m.G1
	t9 = m.G34
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = m.Env.PyErr_Format(m, ua, t8+107363, b+32)
	a = m.M
	g = n
	h = bT
	i = l
	j = c2
	goto a
gc:
	mB = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if mB == 2 {
		goto gr
	}
	bU = mB
	goto b5
gt:
	fk = 0
	if bU < fk {
		g = n
		h = bT
		i = l
		j = fk
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bU
	mC = m.G1
	if bU == 1 {
		goto gu
	}
	mD = 29282
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mC + mD
	uc = m.G34
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = m.Env.PyErr_Format(m, ud, mC+56102, b+48)
	a = m.M
	g = n
	h = bT
	i = l
	j = fk
	goto a
gu:
	mD = 107899
	goto gv
gq:
	mP = 0
	uh = m.T0[fq].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	ui = Fn1038(m, uh, 2)
	a = m.M
	if !(mP <= ui) {
		b4 = n
		b5 = 1682
		b6 = e
		b7 = l
		b8 = au
		b9 = E
		ca = 0
		cb = mP
		goto O
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mQ {
		B = au
		goto an
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mR
	if mR != 0 {
		B = au
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	B = au
	goto an
gg:
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
	mZ = 0
	c5 = m.Env.PyObject_VectorcallMethod(m, uo, b+328, int32(-2147483646), mZ)
	a = m.M
	if c5 != 0 {
		goto gw
	}
	m4 = 1683
	m5 = mZ
	goto cc
ca:
	mY = 0
	um = m.Env.PyList_Append(m, c, B)
	a = m.M
	if mY <= um {
		n = B
		l = bV
		goto y
	}
	m4 = 1683
	m5 = mY
	goto cc
gw:
	m0 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < m0 {
		n = B
		l = bV
		goto y
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = m1
	if m1 != 0 {
		n = B
		l = bV
		goto y
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	goto gi
gm:
	m3 = 107899
	goto gn
fs:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m6 {
		fs = fr
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = m6 + 1
	us = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fs = us
gx:
	*(*int32)(unsafe.Add(a, uint32(fs)+16)) = c
	m7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= m7 {
		fQ = aS
		de = av
		df = fs
		goto Q
	}
	ol = m7
	om = aS
	fP = av
	goto aw
cI:
	c6 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	no = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < no {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = no + 1
gy:
	np = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < np {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = np + 1
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = c7
	nq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < nq {
		goto cf
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = nr
	if nr != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cf:
	aT = c6
	ns = b + 328
	bW = c7
	nt = 2
	goto cJ
cL:
	F = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if F == 0 {
		o = d
		p = c8
		q = c
		r = aw
		s = e
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+320))
	nM = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < nM {
		goto cg
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = nN
	if nN != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
cg:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fF
	uG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(uG)+112))
	db = m.T0[fG].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = db
	if db == fF {
		nO = fF
		goto gA
	}
	fH = m.T0[fG].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fH
	if fH != 0 {
		goto gB
	}
	nO = 1
gA:
	nP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < nP {
		goto ch
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = nQ
	if nQ != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ch:
	nR = 0
	uH = Fn1035(m)
	a = m.M
	if uH != 0 {
		o = d
		p = nR
		q = c
		r = aw
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = nO
	nS = m.G1
	if db != 0 {
		goto gC
	}
	nT = 29282
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = nS + nT
	uI = m.G34
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	uK = m.Env.PyErr_Format(m, uJ, nS+56102, b+256)
	a = m.M
	o = d
	p = nR
	q = c
	r = aw
	s = e
	goto b
gE:
	bY = *(*int32)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bY
	nI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < nI {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = nI + 1
gF:
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bZ
	nJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < nJ {
		fB = bY
		fC = bZ
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = nJ + 1
	fB = bY
	fC = bZ
	goto aF
aE:
	if bX < 3 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 2
	uz = m.G1
	uA = m.G34
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = m.Env.PyErr_Format(m, uB, uz+107363, b+224)
	a = m.M
	o = d
	p = c8
	q = c
	r = aw
	s = e
	goto b
cK:
	nF = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if nF == 2 {
		goto gE
	}
	bX = nF
	goto aE
gG:
	fA = 0
	if bX < fA {
		o = d
		p = fA
		q = c
		r = aw
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bX
	nG = m.G1
	if bX == 1 {
		goto gH
	}
	nH = 29282
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nG + nH
	uD = m.G34
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	uF = m.Env.PyErr_Format(m, uE, nG+56102, b+240)
	a = m.M
	o = d
	p = fA
	q = c
	r = aw
	s = e
	goto b
gH:
	nH = 107899
	goto gI
gB:
	nU = 0
	uL = m.T0[fG].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	uM = Fn1038(m, uL, 2)
	a = m.M
	if nU <= uM {
		goto cH
	}
	nV = d
	nW = nU
	nX = 1661
	nY = e
	nZ = F
	goto aB
gC:
	nT = 107899
	goto gD
az:
	uY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uZ = m.G11
	if uY != uZ {
		goto gJ
	}
	oe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oe <= dc {
		goto ci
	}
	if dc <= oe>>1 {
		goto ci
	}
	of = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < of {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = of + 1
gK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dc + 1
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(u0+dc<<2))) = z
B:
	fN = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fN
	if fN != 0 {
		goto gL
	}
	g = z
	h = 1665
	i = V
	j = 0
	goto a
cE:
	ob = 0
	uV = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[66])))
	uX = m.T0[n9].(func(*base.Module, int32, int32, int32) int32)(m, z, uW, n6)
	a = m.M
	if uX < ob {
		g = z
		h = fJ
		i = V
		j = ob
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+320))
	oc = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < oc {
		goto cj
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = od
	if od != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	goto az
cF:
	oa = 10760
	goto cG
gJ:
	u2 = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
	fM = 0
	dd = m.Env.PyObject_VectorcallMethod(m, u3, b+328, int32(-2147483646), fM)
	a = m.M
	if dd == fM {
		on = fM
		goto av
	}
	oh = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < oh {
		goto B
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = oi
	if oi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	goto B
ci:
	og = 0
	u1 = m.Env.PyList_Append(m, c, z)
	a = m.M
	if og <= u1 {
		goto B
	}
	on = og
	goto av
gL:
	oj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oj {
		fO = fN
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = oj + 1
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fO = u4
gM:
	*(*int32)(unsafe.Add(a, uint32(fO)+16)) = c
	ok = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741824 <= ok {
		fQ = z
		de = V
		df = fO
		goto Q
	}
	ol = ok
	om = z
	fP = V
	goto aw
}
func Fn1175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fe = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[71])))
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
	fk = n9 + 2244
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
	Fn780(m, tk+19413, ar, aq)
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
	oh = m.G11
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
	on = m.G13
	if fI == on {
		goto cn
	}
	oo = m.G11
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
	ag = Fn948(m, l1, -1, 1)
	a = m.M
	if ag != 0 {
		goto cr
	}
	bb = oF + 2244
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
	m7 = od + 2244
	m8 = ce
	m9 = 3158
	na = cf
	nb = cf
	nc = cf
	nd = cf
	goto ch
cf:
	fg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	oa = m.G11
	if fg == oa {
		goto cu
	}
	ob = m.G13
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
	fk = oc + 2244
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
	ok = m.G15
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = Fn804(m, fB, ol)
	a = m.M
	if om != 0 {
		goto cz
	}
	bg = oj + 2244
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
	bj = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bj
	oU = m.G1
	if bj != 0 {
		goto cA
	}
	mW = oU + 2244
	goto aN
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fY
	dj = m.G1
	if bi != 0 {
		goto cC
	}
	gs = 29282
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dj + gs
	oR = m.G34
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = m.Env.PyErr_Format(m, oS, dj+56102, b+112)
	a = m.M
	bg = dj + 2244
	bh = df
	goto c
co:
	oy = m.G1
	Q = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if Q != 0 {
		goto cE
	}
	bg = oy + 2244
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
	oq = m.G34
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = m.Env.PyErr_Format(m, or, fP+107363, b+80)
	a = m.M
	bg = fP + 2244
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
		bg = ot + 2244
		bh = c9
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	da = m.G1
	if bF == 1 {
		goto cI
	}
	fQ = 29282
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = da + fQ
	ou = m.G34
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	ow = m.Env.PyErr_Format(m, ov, da+56102, b+96)
	a = m.M
	bg = da + 2244
	bh = c9
	goto c
cI:
	fQ = 107899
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
	oB = Fn1035(m)
	a = m.M
	if oB == df {
		goto cB
	}
	bg = oA + 2244
	bh = df
	goto c
cL:
	oC = m.G1
	f1 = 0
	oD = m.T0[de].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	oE = Fn1038(m, oD, 2)
	a = m.M
	if !(f1 <= oE) {
		f2 = 0
		m1 = oC + 2244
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
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[72])))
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
		bb = oI + 2244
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
	oJ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[74])))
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
	gp = oL + 2244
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
	oM = m.G26
	if R == oM {
		goto aV
	}
	oN = m.G14
	if R == oN {
		goto aV
	}
	oO = m.G5
	if R != oO {
		goto cT
	}
aV:
	oP = m.G26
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
	bb = oQ + 2244
	bc = gn
	bd = gq
	be = v
	bf = w
	goto d
cC:
	gs = 107899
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
	dl = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[75])))
	gE = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gE {
		ac = dl
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gE + 1
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[75])))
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
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[76])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[77])))
	gW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gW {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gW + 1
c6:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gX
	gY = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[46])))
	dp = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[78])))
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
	ql = m.G32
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
	qm = Fn772(m, bQ, iI, iJ)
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
	cS = qn + 2244
	cT = iO
	cU = iP
	cV = iP
	cW = aO
	goto n
cA:
	gw = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[73])))
	bk = m.Env.PyNumber_InPlaceAdd(m, bj, oV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bk
	if bk == 0 {
		mW = gw + 2244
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
	oW = Fn1016(m, l1, -1, bk, 1)
	a = m.M
	oX = m.G1
	if !(dk <= oW) {
		bb = oX + 2244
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
	bq = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bq
	qx = m.G1
	dQ = 3184
	if bq != 0 {
		goto dd
	}
	e2 = qx + 2244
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
	hf = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[79])))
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
	cv = pC + 2244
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
	pu = m.G20
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = m.Env.PyErr_GivenExceptionMatches(m, hc, pv)
	a = m.M
	if pw != 0 {
		goto dh
	}
	he = pt + 2244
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
	pb = m.G51
	g3 = 3169
	if g2 == 0 {
		bO = pa + 2244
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
	a0 = o6 + 2244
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
	pd = Fn1041(m, a1, aP)
	a = m.M
	dv = pd
a7:
	if dv == 0 {
		goto a5
	}
ak:
	dw = m.G1
	Fn780(m, dw+19413, aZ, a0)
	a = m.M
	Fn941(m, bJ, b+152, b+156, b+148)
	a = m.M
	pm = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[46])))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[80])))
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
	bO = pi + 2244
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
	pk = m.G23
	dv = base.B2i32(aP == pk)
	goto a7
do:
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha == 0 {
		goto a8
	}
	po = m.G1
	pp = m.G20
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_GivenExceptionMatches(m, ha, pq)
	a = m.M
	if pr != 0 {
		goto du
	}
	bO = po + 2244
	bP = 3173
	goto g
a8:
	ps = m.G1
	hb = Fn783(m, dx)
	a = m.M
	if hb != 0 {
		aG = hb
		goto ai
	}
	bO = ps + 2244
	bP = 3173
	goto g
du:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
a6:
	px = m.G1
	hd = Fn783(m, dp)
	a = m.M
	if hd != 0 {
		aI = hd
		goto aY
	}
	he = px + 2244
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
	pE = m.G32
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
	ah = Fn772(m, bM, ho, hn)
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
	cv = pF + 2244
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
	pG = m.G26
	if ah == pG {
		goto bc
	}
	pH = m.G14
	if ah == pH {
		goto bc
	}
	pI = m.G5
	if ah != pI {
		goto dA
	}
bc:
	pJ = m.G26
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
	dB = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[81])))
	hz = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < hz {
		cn = dB
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = hz + 1
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[81])))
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
	dC = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[82])))
	hC = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hC {
		co = dC
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hC + 1
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[82])))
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
	pU = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[46])))
	dE = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[83])))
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
	h5 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[84])))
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
	bb = p5 + 2244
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
	cv = pK + 2244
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
	dD = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[85])))
	hF = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < hF {
		cp = dD
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = hF + 1
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[85])))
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
	pW = m.G20
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_GivenExceptionMatches(m, h3, pX)
	a = m.M
	if pY != 0 {
		goto dM
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h4
	pZ = m.G1
	bb = pZ + 2244
	bc = 3179
	bd = h4
	be = s
	bf = t
	goto d
bg:
	dF = Fn783(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dF
	p0 = m.G1
	if dF != 0 {
		a2 = dF
		goto dH
	}
	bb = p0 + 2244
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
	p6 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p6
	aQ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[87])))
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
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[88])))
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
	e4 = p9 + 2244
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
	bn = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[89])))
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
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[52])))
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
	iu = qd + 2244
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
	qe = m.G33
	if ir == qe {
		goto dU
	}
	qf = m.G5
	if aS != qf {
		dG = m.G1
		qg = *(*int32)(unsafe.Add(a, uint32(ir)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = dG + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = qg
		qh = m.G16
		qi = *(*int32)(unsafe.Add(a, uint32(qh)))
		qj = m.Env.PyErr_Format(m, qi, dG+29047, b+48)
		a = m.M
		iu = dG + 2244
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
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[52])))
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
		mU = qq + 2244
		goto aO
	}
	iV = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	qr = m.G33
	if iV == qr {
		goto dX
	}
	qs = m.G5
	if a3 != qs {
		dJ = m.G1
		qt = *(*int32)(unsafe.Add(a, uint32(iV)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = dJ + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = qt
		qu = m.G16
		qv = *(*int32)(unsafe.Add(a, uint32(qu)))
		qw = m.Env.PyErr_Format(m, qv, dJ+29047, b+64)
		a = m.M
		mU = dJ + 2244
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
		e2 = qy + 2244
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
		D = qz + 2244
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
		D = qA + 2244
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
	qC = m.G27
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
	br = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = br
	qN = m.G1
	cB = 3185
	if br != 0 {
		goto d7
	}
	D = qN + 2244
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
	e2 = qJ + 2244
	e3 = jg
	goto a2
bq:
	qH = m.Env.PyObject_RichCompare(m, q, j, int32(0))
	a = m.M
	qI = Fn963(m, qH)
	a = m.M
	dY = qI
	goto bt
dY:
	qF = m.G25
	if i8 != qF {
		goto bq
	}
	qG = Fn1176(m, q, j)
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
	d4 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[90])))
	jI = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < jI {
		d5 = d4
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = jI + 1
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[90])))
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
	q5 = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[91])))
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
	eQ = jL + 2244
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
	D = qS + 2244
	E = d0
	F = aU
	G = 0
	goto a
d7:
	jm = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[92])))
	bs = m.Env.PyNumber_Add(m, br, qO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bs
	if bs == 0 {
		D = jm + 2244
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
		D = qP + 2244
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
	qQ = Fn1016(m, l1, -1, bt, 1)
	a = m.M
	qR = m.G1
	if !(dZ <= qQ) {
		D = qR + 2244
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
		D = qT + 2244
		E = d0
		F = aU
		G = 0
		goto a
	}
	qU = m.G1
	bV = 0
	ju = Fn1157(m, d1, j)
	a = m.M
	if !(bV <= ju) {
		D = qU + 2244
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
	qV = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[92])))
	ai = m.Env.PyUnicode_Concat(m, qV, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	d3 = 3188
	if ai == 0 {
		D = jy + 2244
		E = d3
		F = bV
		G = 0
		goto a
	}
	qW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qX = m.G11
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
	q1 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l1
	jD = 0
	cD = m.Env.PyObject_VectorcallMethod(m, q1, b+128, int32(-2147483646), jD)
	a = m.M
	if cD != 0 {
		goto ef
	}
	D = jC + 2244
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
	D = qZ + 2244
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
	q6 = m.G26
	if e == q6 {
		goto bA
	}
	q7 = m.G14
	if e == q7 {
		goto bA
	}
	q8 = m.G5
	if e != q8 {
		goto eg
	}
bA:
	q9 = m.G26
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
	ml = tj + 2244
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
	tg = m.G16
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = m.Env.PyErr_Format(m, th, tf+72199, b)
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
	cO = ra + 2244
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
		eA = rb + 2244
		goto aw
	}
	rc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rd = m.G33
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
	eA = rf + 2244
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
	eA = re + 2244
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
		cO = rg + 2244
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
		cO = rh + 2244
		cP = cE
		cQ = 0
		cR = cF
		goto v
	}
	ri = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	rj = m.G27
	if ri == rj {
		g = cG
		goto bJ
	}
	rk = m.G1
	jX = 0
	rl = Fn1066(m, b+148)
	a = m.M
	if jX <= rl {
		goto eo
	}
	jY = 0
	mN = rk + 2244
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
	rn = m.G27
	ro = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[93])))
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
	j8 = Fn1172(m, U, j7)
	a = m.M
	if bX <= j8 {
		goto et
	}
	j9 = rz + 2244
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
	eb = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[94])))
	ke = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ke {
		kf = eb
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = ke + 1
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[94])))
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
	B = Fn1156(m, A, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	rD = m.G1
	ki = 3202
	if B != 0 {
		goto ex
	}
	ev = A
	ew = rD + 2244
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
	j9 = ry + 2244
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
	ru = m.G25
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
	rq = m.G27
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
	rE = m.G27
	rF = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[95])))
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
	ew = rQ + 2244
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
	rM = m.G25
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
	rI = m.G27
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
		mH = rT + 2244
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
	rU = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[46])))
	eh = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[83])))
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
	kM = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[84])))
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
	mD = r5 + 2244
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
	rX = m.G20
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = m.Env.PyErr_GivenExceptionMatches(m, kJ, rY)
	a = m.M
	if rZ != 0 {
		goto eX
	}
	kL = rW + 2244
eY:
	mA = kL
	mB = 3205
	mC = 0
	goto bE
bR:
	r0 = m.G1
	kK = Fn783(m, eh)
	a = m.M
	if kK != 0 {
		aK = kK
		goto bQ
	}
	kL = r0 + 2244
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
	r6 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r6
	a8 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[87])))
	if a8 != 0 {
		goto e0
	}
	k0 = C
e1:
	r9 = m.G1
	mA = r9 + 2244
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
	bA = sa + 2244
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
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[88])))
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
		bA = sb + 2244
		bB = ej
		bC = ei
		goto f
	}
	sc = m.G1
	aV = 0
	k4 = Fn1157(m, bv, X)
	a = m.M
	if !(aV <= k4) {
		bA = sc + 2244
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
	sd = m.G27
	se = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[96])))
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
	bA = tc + 2244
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
	lH = sW + 2244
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
	bw = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[97])))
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
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[52])))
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
	bA = sr + 2244
	bB = el
	bC = aV
	goto f
e6:
	sl = m.G25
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
	sh = m.G27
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
	ss = m.G33
	if le == ss {
		goto fk
	}
	st = m.G5
	if Y != st {
		em = m.G1
		su = *(*int32)(unsafe.Add(a, uint32(le)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = em + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = su
		sv = m.G16
		sw = *(*int32)(unsafe.Add(a, uint32(sv)))
		sx = m.Env.PyErr_Format(m, sw, em+29047, b+32)
		a = m.M
		bA = em + 2244
		bB = el
		bC = aV
		goto f
	}
fk:
	sy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sz = m.G11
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
	en = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[86])))
	lo = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < lo {
		aW = en
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = lo + 1
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[86])))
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
	sH = m.G27
	sI = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[96])))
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
	sD = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l1
	lj = 0
	cI = m.Env.PyObject_VectorcallMethod(m, sD, b+128, int32(-2147483646), lj)
	a = m.M
	if cI != 0 {
		goto fr
	}
	mc = li + 2244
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
	mc = sB + 2244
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
	eQ = sS + 2244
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
	sO = m.G25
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
	sK = m.G27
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
	s3 = m.G26
	if Z == s3 {
		goto b8
	}
	s4 = m.G14
	if Z == s4 {
		goto b8
	}
	s5 = m.G5
	if Z != s5 {
		goto fz
	}
b8:
	s6 = m.G26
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
	by = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	s8 = m.G1
	lR = 3216
	if by != 0 {
		goto fB
	}
	l5 = s8 + 2244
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
	lH = s2 + 2244
	lI = 3214
	lJ = cJ
	lK = cJ
	lL = cJ
	goto fa
b0:
	sX = *(*int32)(unsafe.Add(a, uint32(lC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = sX
	sY = m.G1
	sZ = m.G16
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = m.Env.PyErr_Format(m, s0, sY+72199, b+16)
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
	lV = s7 + 2244
	lW = 3215
	lX = 0
	lY = lO
	goto b9
fB:
	lS = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[73])))
	bz = m.Env.PyNumber_InPlaceAdd(m, by, s9)
	a = m.M
	if bz == 0 {
		l5 = lS + 2244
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
	ta = Fn1016(m, l1, -1, bz, 1)
	a = m.M
	tb = m.G1
	if er <= ta {
		goto fE
	}
	lV = tb + 2244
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
func Fn2311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn9266(m *base.Module, l0 int32) int32 {
	a := m.M
	var kM, e, kN, dP, kO, kP, kQ, dQ, dR, b7, cA, dS, dT, dU, dV, dW int32
	var dX, cB, kR, kS, kT, kU, cC, dY, cD, dZ, kV, d0, cE, kW, d1, kX int32
	var d2, d3, d4, d5, d6, d7, d8, cF, z, bi, d9, ea, cG, kY, kZ, aI int32
	var b8, ah, k0, k1, eb, ec, k2, ed, ee, cH, bj, k3, k4, cI, b9, cJ int32
	var cK, ca, cb, cL, cM, cc, cN, k5, k6, ef, eg, cd, k7, ce, eh, ei int32
	var k8, ej, ek, cO, cf, el, k9, em, en, cP, cQ, eo, ep, eq, er, es int32
	var cR, et, la, lb, lc, eu, aJ, ld, ev, cg, le, ew, lf, ex, lg, ey int32
	var ez, lh, bk, bl, eA, eB, eC, eD, eE, li, eF, lj, lk, ll, eG, bm int32
	var eH, eI, eJ, eK, lm, ln, cS, lo, lp, lq, eL, eM, eN, lr, ls, lt int32
	var lu, lv, cT, lw, lx, ly, lz, cU, lA, lB, eO, lC, lD, lE, lF, lG int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, f int32
	var lW, lX, aK, eP, eQ, lY, lZ, l1, eR, eS, l2, l3, aL, eT, eU, l4 int32
	var l5, l6, eV, eW, l7, l8, aM, eX, eY, l9, ma, mb, eZ, e0, mc, md int32
	var aN, e1, e2, me, mf, mg, e3, e4, mh, mi, aO, e5, e6, mj, mk, ml int32
	var e7, e8, mm, mn, aP, e9, fa, mo, mp, mq, fb, fc, mr, ms, aQ, fd int32
	var fe, mt, mu, mv, ff, fg, mw, mx, aR, fh, fi, my, mz, mA, fj, fk int32
	var mB, mC, aS, fl, fm, mD, mE, mF, fn, fo, ch, mG, mH, mI, mJ, aT int32
	var fp, fq, mK, mL, mM, fr, fs, x, ft, bn, mN, mO, mP, mQ, fu, mR int32
	var mS, mT, mU, fv, mV, mW, mX, mY, fw, mZ, m0, m1, m2, cV, ci, fx int32
	var m3, m4, O, m5, bo, fy, fz, m6, m7, m8, fA, fB, y, fC, bp, m9 int32
	var na, nb, nc, fD, nd, ne, nf, ng, fE, nh, ni, nj, nk, fF, nl, nm int32
	var nn, no, cj, bq, np, nq, nr, ns, P, nt, br, fG, fH, nu, nv, nw int32
	var fI, fJ, bs, fK, nx, ny, nz, nA, Q, nB, nC, cW, fL, fM, fN, nD int32
	var nE, nF, fO, fP, bt, fQ, nG, nH, nI, nJ, R, nK, nL, cX, fR, fS int32
	var fT, nM, nN, nO, fU, fV, bu, fW, nP, nQ, nR, nS, S, nT, nU, cY int32
	var fX, fY, fZ, nV, nW, nX, f0, f1, bv, f2, nY, nZ, n0, n1, T, n2 int32
	var n3, cZ, f3, f4, f5, n4, n5, n6, f6, f7, c0, bw, n7, n8, n9, oa int32
	var ai, ob, f8, oc, od, oe, f9, ga, c1, bx, of, og, oh, oi, aj, oj int32
	var gb, ok, ol, om, gc, gd, by, ge, on, oo, op, oq, U, or, os, c2 int32
	var gf, gg, gh, ot, ou, ov, gi, gj, c3, bz, ow, ox, oy, oz, ak, oA int32
	var gk, oB, oC, oD, gl, gm, c4, bA, oE, oF, oG, oH, al, oI, gn, oJ int32
	var oK, oL, gp, gq, c5, bB, oM, oN, oO, oP, am, oQ, gr, oR, oS, oT int32
	var gs, gt, oU, oV, V, oW, gu, oX, gv, oY, oZ, aU, gw, gx, o0, o1 int32
	var aV, gy, gz, gA, gB, o2, o3, o4, gC, gD, o5, o6, W, o7, gE, o8 int32
	var gF, o9, pa, aW, gG, gH, pb, pc, aX, gI, gJ, gK, gL, pd, pe, pf int32
	var gM, gN, c6, bC, pg, ph, pi, pj, an, pk, gO, pl, pm, pn, gP, gQ int32
	var c7, bD, po, pp, pq, pr, ao, ps, gR, pt, pu, pv, gS, gT, c8, bE int32
	var pw, px, py, pz, ap, pA, gU, pB, pC, pD, gV, gW, c9, bF, pE, pF int32
	var pG, pH, aq, pI, gX, pJ, pK, pL, gY, gZ, da, pM, pN, pO, pP, pQ int32
	var pR, X, pS, g0, pT, g1, pU, pV, H, g2, g3, pW, pX, aY, g4, pY int32
	var pZ, aZ, g5, g6, a0, g7, g8, g9, ha, hb, hc, hd, p0, p1, p2, he int32
	var hf, p3, p4, a1, hg, hh, p5, p6, p7, hi, hj, A, hk, ck, p8, p9 int32
	var qa, qb, hl, qc, qd, qe, qf, hm, qg, qh, qi, qj, cl, bG, qk, ql int32
	var qm, qn, Y, qo, bH, hn, ho, qp, qq, qr, hp, hq, cm, qs, qt, I int32
	var qu, hr, qv, hs, qw, qx, ar, cn, ht, db, hu, qy, as, hv, a2, hw int32
	var hx, hy, hz, hA, dc, bI, qz, qA, qB, qC, at, dd, de, df, hB, qD int32
	var qE, dg, hC, a3, hD, hE, hF, hG, hH, hI, qF, qG, qH, hJ, hK, hL int32
	var co, qI, hM, qJ, qK, b, bJ, hN, qL, qM, qN, qO, J, qP, qQ, dh int32
	var hO, qR, qS, qT, hP, qU, qV, hQ, hR, hS, hT, hU, hV, bK, qW, qX int32
	var qY, qZ, a4, q0, hW, q1, q2, au, hX, hY, q3, q4, q5, hZ, q6, q7 int32
	var h0, h1, h2, h3, h4, h5, bL, q8, q9, ra, rb, a5, rc, h6, rd, re int32
	var av, h7, h8, rf, rg, rh, h9, ri, rj, ia, ib, ic, id, ie, ig, bM int32
	var rk, rl, rm, rn, a6, ro, ih, rp, rq, aw, ii, ij, rr, rs, rt, ik int32
	var ru, rv, il, im, in, io, ip, iq, bN, rw, rx, ry, rz, a7, rA, ir int32
	var rB, rC, ax, is, it, rD, rE, rF, iu, rG, rH, iv, iw, ix, iy, di int32
	var bO, rI, rJ, rK, rL, K, rM, rN, dj, iz, rO, rP, rQ, iA, rR, rS int32
	var iB, iC, iD, iE, dk, bP, rT, rU, rV, rW, Z, rX, rY, rZ, r0, iF int32
	var r1, r2, iG, iH, iI, iJ, dl, bQ, r3, r4, r5, r6, aa, r7, r8, r9 int32
	var sa, iK, sb, sc, iL, iM, iN, iO, dm, bR, sd, se, sf, sg, ab, sh int32
	var si, sj, sk, iP, sl, sm, iQ, iR, iS, iT, dn, bS, sn, so, sp, sq int32
	var ac, sr, ss, st, su, iU, sv, sw, iV, iW, iX, iY, do, bT, sx, sy int32
	var sz, sA, ad, sB, sC, sD, sE, iZ, sF, sG, i0, i1, i2, i3, dp, bU int32
	var sH, sI, sJ, sK, L, sL, sM, dq, i4, sN, sO, sP, i5, sQ, sR, i6 int32
	var i7, i8, i9, ja, sS, sT, sU, ay, sV, jb, jc, sW, sX, sY, jd, je int32
	var jf, jg, sZ, s0, a8, w, jh, ji, jj, dr, k, jk, jl, jm, jn, v int32
	var ds, jo, s1, s2, j, jp, s3, s4, jq, jr, bV, dt, s5, s6, ae, s7 int32
	var js, s8, jt, s9, ta, N, ju, jv, tb, jw, tc, jx, td, te, a9, jy int32
	var jz, jA, tf, tg, az, jB, jC, th, ti, tj, jD, tk, tl, jE, jF, jG int32
	var jH, du, dv, tm, tn, af, to, jI, tp, jJ, tq, tr, ag, jK, jL, ts int32
	var tt, tu, jM, tv, tw, jN, jO, jP, jQ, dw, dx, bW, tx, ty, tz, tA int32
	var ba, tB, jR, tC, tD, aA, jS, jT, tE, tF, tG, jU, tH, tI, jV, jW int32
	var jX, jY, dy, dz, bX, tJ, tK, tL, tM, bb, tN, jZ, tO, tP, aB, j0 int32
	var j1, tQ, tR, tS, j2, tT, tU, j3, j4, j5, j6, j7, tV, tW, aC, j8 int32
	var tX, j9, ka, tY, tZ, t0, kb, kc, kd, ke, kf, kg, kh, ki, bc, kj int32
	var kk, t1, t2, t3, kl, km, kn, bd, be, ko, kp, kq, aD, aE, aF, dA int32
	var g, h, i, dB, dC, dD, dE, kr, B, C, D, E, F, G, dF, cp int32
	var dG, dH, dI, dJ, dK, ks, kt, cq, cr, cs, ct, cu, cv, ku, kv, bY int32
	var bZ, b0, b1, b2, q, r, s, t, u, kw, kx, b3, b4, b5, b6, l int32
	var n, o, p, ky, kz, bf, bg, bh, cw, cx, cy, kA, kB, aG, aH, kC int32
	var kD, kE, t4, t5, t6, dL, dM, kF, kG, c, d, t7, kH, t8, t9, dN int32
	var kI, cz, ua, kJ, kK, ub, uc, ud, ue, uf, ug, kL, dO int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kV, m5, nt, nB, nK, nT, n2, ob, oj, or, oA, oI, oQ, pk, ps, pA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pI, qo, qD, qP, q0, rc, ro, rA, rM, rX, r7, sh, sr, sB, sL, sV
	_, _, _ = tB, tN, tX
	kM = m.G0
	e = kM - 256
	m.G0 = e
	kN = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[98])))
	if dP == 0 {
		goto a5
	}
	if dP != l0 {
		goto a6
	}
	dO = 0
r:
	m.G0 = e + 256
	return dO
a5:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dQ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dQ + 1
a7:
	dR = m.G1
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[98]))) = l0
	b7 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[99]))) = b7
	cA = 0
	if b7 != 0 {
		goto a8
	}
	c = cA
	d = 1
a:
	t7 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[98])))
	if kH == 0 {
		goto a9
	}
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[99])))
	if c^1|base.B2i32(t9 == 0) != 0 {
		cz = kH
		goto ba
	}
	dN = m.G1
	Fn9297(m, dN+80944, d, dN+3054)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[98])))
	if kI == 0 {
		goto g
	}
	cz = kI
ba:
	ua = m.G1
	*(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[98]))) = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kJ {
		goto g
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kK
	if kK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
g:
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[98])))
	if ug != 0 {
		goto bb
	}
	kL = -1
bc:
	dO = kL
	goto r
a6:
	kO = m.G1
	kP = m.G6
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	m.Env.PyErr_SetString(m, kQ, kO+106639)
	a = m.M
	dO = -1
	goto r
a8:
	dS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dS {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dS + 1
bd:
	dT = m.G1
	dU = m.Env.PyImport_AddModuleRef(m, dT+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[100]))) = dU
	if dU == 0 {
		c = cA
		d = 1
		goto a
	}
	dV = m.G1
	dW = m.Env.PyImport_AddModuleRef(m, dV+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[101]))) = dW
	if dW == 0 {
		c = cA
		d = 1
		goto a
	}
	dX = 0
	cB = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[98])))
	kS = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[100])))
	kT = m.Env.PyObject_SetAttrString(m, kR, cB+89047, kS)
	a = m.M
	if !(dX <= kT) {
		c = dX
		d = 1
		goto a
	}
	kU = m.G7
	cC = *(*int32)(unsafe.Add(a, uint32(kU)))
	if cC&-65536 == 51314688 {
		goto be
	}
	dY = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(cC) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(cC)>>(uint(dY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cD + 80949
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cD + 58501
	dZ = e + 48
	kV = m.Env.PyOS_snprintf(m, dZ, int32(200), cD+80033, e+dY)
	a = m.M
	d0 = 1
	cE = 0
	kW = m.Env.PyErr_WarnEx(m, cE, dZ, d0)
	a = m.M
	if kW < cE {
		c = cE
		d = d0
		goto a
	}
be:
	d1 = 0
	kX = m.G1
	d2 = m.Env.PyTuple_New(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[102]))) = d2
	if d2 == 0 {
		c = d1
		d = 1
		goto a
	}
	d3 = 0
	d4 = m.G1
	d5 = m.Env.PyBytes_FromStringAndSize(m, d4+107899, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[103]))) = d5
	if d5 == 0 {
		c = d3
		d = 1
		goto a
	}
	d6 = 0
	d7 = m.G1
	d8 = m.Env.PyUnicode_FromStringAndSize(m, d7+107899, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[104]))) = d8
	if d8 == 0 {
		c = d6
		d = 1
		goto a
	}
	cF = 0
	z = m.Env.PyBytes_FromStringAndSize(m, cF, int32(4167))
	a = m.M
	if z == cF {
		c = cF
		d = 1
		goto a
	}
	bi = z + 16
	d9 = 0
	ea = d9
	cG = d9
bf:
	kY = m.G1
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(kY+499776+cG))))
	aI = ea
	b8 = kZ | 65280
	ah = cG + 1
bg:
	if b8&1 == 0 {
		goto bh
	}
	k0 = m.G1
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(k0+499776+ah))))
	*(*uint8)(unsafe.Add(a, uint32(bi+aI))) = uint8(k1)
	eb = 1
	ca = aI + eb
	cb = ah + eb
bi:
	if 4167 <= uint32(ca) {
		goto bj
	}
	if b8&512 == 0 {
		ea = ca
		cG = cb
		goto bf
	}
	aI = ca
	b8 = int32(uint32(b8) >> 1)
	ah = cb
	goto bg
bj:
	if cb != 2895 {
		goto bk
	}
	cL = 0
	cM = cL
	cc = cL
	cN = cL
bl:
	k5 = m.G1
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(k5+498704+cc))))
	ef = k6 & 127
	eg = 0
	cd = m.Env.PyUnicode_DecodeUTF8(m, bi+cM, ef, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cd
	if cd == eg {
		ce = cd
		goto s
	}
	if uint32(cN) < 32 {
		ce = cd
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ce = k7
s:
	if ce != 0 {
		goto bm
	}
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto t
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ei
	if ei != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	c = 0
	d = 1
	goto a
bh:
	ec = ah + 2
	k2 = m.G1
	ed = k2 + 499776 + ah
	ee = int32(*(*int8)(unsafe.Add(a, uint32(ed))))
	cH = ee & 255
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ed+1))))
	if ee <= -1 {
		goto bn
	}
	cI = ec
	b9 = bj
	cJ = cH
u:
	cK = b9 + 3
	if cK == 0 {
		goto bo
	}
	base.MemoryCopy(m, bi+aI, bi+(aI-(cJ+b9))+-3, cK)
bo:
	ca = cK + aI
	cb = cI
	goto bi
bn:
	if !(base.I32_extend8_s(bj) < 0) {
		cI = ec
		b9 = bj & 31
		cJ = bj<<2&384 + cH
		goto u
	}
	k3 = m.G1
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(k3+499776+ah+2))))
	cI = ah + 3
	b9 = k4
	cJ = bj<<7&16256 + cH
	goto u
bk:
	t4 = m.G1
	t5 = m.G6
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	m.Env.PyErr_SetString(m, t6, t4+78537)
	a = m.M
	dL = 1
	dM = 0
	kF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kF {
		c = dM
		d = dL
		goto a
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kG
	if kG != 0 {
		c = dM
		d = dL
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = dM
	d = dL
	goto a
bp:
	cO = ej
	cf = -156
bq:
	el = m.G1
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(el+499616+cf+156))))
	em = k9 & 511
	en = m.Env.PyBytes_FromStringAndSize(m, bi+cO, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el+994404+cf+1492))) = en
	if en != 0 {
		goto br
	}
	cP = 1
	cQ = 0
	eo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eo {
		c = cQ
		d = cP
		goto a
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ep
	if ep != 0 {
		c = cQ
		d = cP
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = cQ
	d = cP
	goto a
bm:
	k8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k8+994404+cc+436))) = ce
	ej = cM + ef
	ek = cN + 1
	if ek != 225 {
		cM = ej
		cc = cc + 4
		cN = ek
		goto bl
	}
	goto bp
bs:
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		goto v
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = es
	if es != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	cR = 436
bt:
	et = 1
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la+994404+cR)))
	lc = m.Env.PyObject_Hash(m, lb)
	a = m.M
	if lc == -1 {
		goto bu
	}
	eu = cR + 4
	if eu == 1492 {
		goto bv
	}
	cR = eu
	goto bt
br:
	eq = cf + 4
	if eq != 0 {
		cO = cO + em
		cf = eq
		goto bq
	}
	goto bs
bv:
	aJ = 0
	ld = m.G1
	ev = m.Env.PyLong_FromLong(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[105]))) = ev
	if ev == aJ {
		c = aJ
		d = et
		goto a
	}
	cg = 1
	le = m.G1
	ew = m.Env.PyLong_FromLong(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[106]))) = ew
	if ew == 0 {
		c = aJ
		d = cg
		goto a
	}
	lf = m.G1
	ex = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[107]))) = ex
	if ex == 0 {
		c = aJ
		d = cg
		goto a
	}
	lg = m.G1
	ey = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[108]))) = ey
	if ey == 0 {
		c = aJ
		d = cg
		goto a
	}
	ez = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ez == 0 {
		goto j
	}
	lh = m.G1
	bk = m.Env.PyUnicode_FromStringAndSize(m, lh+95848, int32(9))
	a = m.M
	if bk == 0 {
		goto j
	}
	bl = m.Env.PyObject_GetItem(m, ez, bk)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eA {
		goto w
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eB
	if eB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
w:
	if bl == 0 {
		goto j
	}
	eC = m.Env.PyObject_IsTrue(m, bl)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
x:
	if eC == -1 {
		goto j
	}
	li = m.G1
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[109]))) = eC
bw:
	ll = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = ll
	eG = 1
	bm = m.Env.PyTuple_Pack(m, eG, e)
	a = m.M
	if bm == 0 {
		goto bx
	}
	eH = m.G1
	eI = Fn9267(m, 0, eH+861328, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[110]))) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eJ {
		cS = eI
		goto by
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eK
	if eK != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bz:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[110])))
	cS = ln
by:
	if cS != 0 {
		eL = cS
		goto y
	}
bx:
	lo = m.Env.PyErr_Occurred(m)
	a = m.M
	if lo == 0 {
		goto bA
	}
	c = eG
	d = 1
	goto a
bu:
	c = 0
	d = et
	goto a
j:
	eF = 1
	lj = m.G1
	*(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[109]))) = eF
	lk = m.Env.PyErr_Occurred(m)
	a = m.M
	if lk == 0 {
		goto bw
	}
	c = eF
	d = 1
	goto a
y:
	eM = m.G1
	eN = Fn9267(m, eL, eM+861416, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[111]))) = eN
	if eN != 0 {
		goto bB
	}
	lr = m.Env.PyErr_Occurred(m)
	a = m.M
	if lr != 0 {
		goto c
	}
bB:
	ls = m.Env.PyErr_Occurred(m)
	a = m.M
	if ls != 0 {
		goto c
	}
	lt = m.Env.PyErr_Occurred(m)
	a = m.M
	if lt != 0 {
		goto c
	}
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[112])))
	if lv == 0 {
		goto bC
	}
	cT = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[98])))
	lx = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[113])))
	ly = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[114])))
	lz = m.Env.PyObject_SetAttr(m, lw, lx, ly)
	a = m.M
	if lz < 0 {
		goto c
	}
bC:
	cU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cU == 0 {
		goto c
	}
	lA = m.G1
	lB = m.Env.PyDict_GetItemString(m, cU, lA+80949)
	a = m.M
	if lB != 0 {
		goto bD
	}
	eO = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[98])))
	lD = m.Env.PyDict_SetItemString(m, cU, eO+80949, lC)
	a = m.M
	if lD < 0 {
		goto c
	}
bD:
	lE = Fn9268(m)
	a = m.M
	if lE < 0 {
		goto c
	}
	lF = Fn9269(m)
	a = m.M
	if lF < 0 {
		goto c
	}
	lG = Fn9270(m)
	a = m.M
	if lG < 0 {
		goto c
	}
	lH = Fn9271(m)
	a = m.M
	if lH < 0 {
		goto c
	}
	lI = Fn9272(m)
	a = m.M
	if lI < 0 {
		goto c
	}
	lJ = Fn9273(m)
	a = m.M
	if lJ < 0 {
		goto c
	}
	lK = Fn9274(m)
	a = m.M
	if lK < 0 {
		goto c
	}
	lL = Fn9275(m)
	a = m.M
	if lL < 0 {
		goto c
	}
	lM = Fn9276(m)
	a = m.M
	if lM < 0 {
		goto c
	}
	lN = Fn9277(m)
	a = m.M
	if lN < 0 {
		goto c
	}
	lO = Fn9278(m)
	a = m.M
	if lO < 0 {
		goto c
	}
	lP = Fn9279(m)
	a = m.M
	if lP < 0 {
		goto c
	}
	lQ = Fn9280(m)
	a = m.M
	if lQ < 0 {
		goto c
	}
	lR = Fn9281(m)
	a = m.M
	if lR < 0 {
		goto c
	}
	lS = Fn9282(m)
	a = m.M
	if lS < 0 {
		goto c
	}
	lT = Fn9283(m)
	a = m.M
	if lT < 0 {
		goto c
	}
	lU = Fn9284(m)
	a = m.M
	if lU < 0 {
		goto c
	}
	lV = Fn9285(m)
	a = m.M
	if lV < 0 {
		goto c
	}
	f = 1
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[115])))
	aK = Fn9286(m, lX)
	a = m.M
	if aK != 0 {
		goto bE
	}
	c = f
	d = 3
	goto a
bA:
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[110])))
	eL = lq
	goto y
c:
	kE = 1
	c = kE
	d = kE
	goto a
bE:
	eP = 0
	eQ = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[99])))
	lZ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[115])))
	l1 = m.Env.PyDict_SetItem(m, lY, lZ, aK)
	a = m.M
	if eP <= l1 {
		goto bF
	}
	g = 3
	h = aK
	i = eP
b:
	dB = g
	dC = h
	dD = i
	dE = 0
z:
	kr = 0
	B = dB
	C = dC
	D = dD
	E = dE
	F = kr
	G = kr
f:
	dF = B
	cp = C
	dG = D
	dH = 0
	dI = E
	dJ = F
	dK = G
bG:
	ks = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ks {
		goto A
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kt
	if kt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
A:
	if dG == 0 {
		bY = dF
		bZ = dH
		b0 = dI
		b1 = dJ
		b2 = dK
		goto l
	}
	cq = dF
	cr = dG
	cs = dH
	ct = dI
	cu = dJ
	cv = dK
bH:
	ku = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ku {
		bY = cq
		bZ = cs
		b0 = ct
		b1 = cu
		b2 = cv
		goto l
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = kv
	if kv != 0 {
		bY = cq
		bZ = cs
		b0 = ct
		b1 = cu
		b2 = cv
		goto l
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	bY = cq
	bZ = cs
	b0 = ct
	b1 = cu
	b2 = cv
l:
	if b0 == 0 {
		b3 = bY
		b4 = bZ
		b5 = b1
		b6 = b2
		goto m
	}
	q = bY
	r = bZ
	s = b0
	t = b1
	u = b2
e:
	kw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kw {
		b3 = q
		b4 = r
		b5 = t
		b6 = u
		goto m
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kx
	if kx != 0 {
		b3 = q
		b4 = r
		b5 = t
		b6 = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b3 = q
	b4 = r
	b5 = t
	b6 = u
m:
	if b5 == 0 {
		bf = b3
		bg = b4
		bh = b6
		goto k
	}
	l = b3
	n = b4
	o = b5
	p = b6
d:
	ky = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ky {
		bf = l
		bg = n
		bh = p
		goto k
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kz
	if kz != 0 {
		bf = l
		bg = n
		bh = p
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bf = l
	bg = n
	bh = p
k:
	if bh == 0 {
		aG = bf
		aH = bg
		goto n
	}
	cw = bf
	cx = bg
	cy = bh
bI:
	kA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kA {
		aG = cw
		aH = cx
		goto n
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kB
	if kB != 0 {
		aG = cw
		aH = cx
		goto n
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	aG = cw
	aH = cx
n:
	if aH == 0 {
		c = f
		d = aG
		goto a
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kC {
		c = f
		d = aG
		goto a
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kD
	if kD != 0 {
		c = f
		d = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	c = f
	d = aG
	goto a
bF:
	eR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eR {
		goto B
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eS
	if eS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
B:
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[116])))
	aL = Fn9286(m, l3)
	a = m.M
	if aL == 0 {
		c = f
		d = 4
		goto a
	}
	eT = 0
	eU = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[99])))
	l5 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[116])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, aL)
	a = m.M
	if !(eT <= l6) {
		g = 4
		h = aL
		i = eT
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eV {
		goto C
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eW
	if eW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
C:
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[117])))
	aM = Fn9286(m, l8)
	a = m.M
	if aM == 0 {
		c = f
		d = 5
		goto a
	}
	eX = 0
	eY = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[99])))
	ma = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[117])))
	mb = m.Env.PyDict_SetItem(m, l9, ma, aM)
	a = m.M
	if !(eX <= mb) {
		g = 5
		h = aM
		i = eX
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
D:
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[118])))
	aN = Fn9286(m, md)
	a = m.M
	if aN == 0 {
		c = f
		d = 6
		goto a
	}
	e1 = 0
	e2 = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[99])))
	mf = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[118])))
	mg = m.Env.PyDict_SetItem(m, me, mf, aN)
	a = m.M
	if !(e1 <= mg) {
		g = 6
		h = aN
		i = e1
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e3 {
		goto E
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e4
	if e4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
E:
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[119])))
	aO = Fn9286(m, mi)
	a = m.M
	if aO == 0 {
		c = f
		d = 7
		goto a
	}
	e5 = 0
	e6 = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[99])))
	mk = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[119])))
	ml = m.Env.PyDict_SetItem(m, mj, mk, aO)
	a = m.M
	if !(e5 <= ml) {
		g = 7
		h = aO
		i = e5
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e7 {
		goto F
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e8
	if e8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
F:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[120])))
	aP = Fn9286(m, mn)
	a = m.M
	if aP == 0 {
		c = f
		d = 8
		goto a
	}
	e9 = 0
	fa = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[99])))
	mp = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[120])))
	mq = m.Env.PyDict_SetItem(m, mo, mp, aP)
	a = m.M
	if !(e9 <= mq) {
		g = 8
		h = aP
		i = e9
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fb {
		goto G
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fc
	if fc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[121])))
	aQ = Fn9286(m, ms)
	a = m.M
	if aQ == 0 {
		c = f
		d = 9
		goto a
	}
	fd = 0
	fe = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[99])))
	mu = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[121])))
	mv = m.Env.PyDict_SetItem(m, mt, mu, aQ)
	a = m.M
	if !(fd <= mv) {
		g = 9
		h = aQ
		i = fd
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ff {
		goto H
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fg
	if fg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
H:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[122])))
	aR = Fn9286(m, mx)
	a = m.M
	if aR == 0 {
		c = f
		d = 10
		goto a
	}
	fh = 0
	fi = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[99])))
	mz = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[122])))
	mA = m.Env.PyDict_SetItem(m, my, mz, aR)
	a = m.M
	if !(fh <= mA) {
		g = 10
		h = aR
		i = fh
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fj {
		goto I
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fk
	if fk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
I:
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[123])))
	aS = Fn9286(m, mC)
	a = m.M
	if aS == 0 {
		c = f
		d = 11
		goto a
	}
	fl = 0
	fm = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[99])))
	mE = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[123])))
	mF = m.Env.PyDict_SetItem(m, mD, mE, aS)
	a = m.M
	if !(fl <= mF) {
		g = 11
		h = aS
		i = fl
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fn {
		goto J
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fo
	if fo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
J:
	ch = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = mJ
	aT = Fn9287(m, e+48)
	a = m.M
	if aT == 0 {
		c = f
		d = 14
		goto a
	}
	fp = 0
	fq = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[99])))
	mL = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[128])))
	mM = m.Env.PyDict_SetItem(m, mK, mL, aT)
	a = m.M
	if !(fp <= mM) {
		g = 14
		h = aT
		i = fp
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fr {
		goto K
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fs
	if fs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
K:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = f
		d = 16
		goto a
	}
	ft = 0
	bn = 16
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[129])))
	mP = m.G5
	mQ = m.Env.PyDict_SetItem(m, x, mO, mP)
	a = m.M
	if mQ < ft {
		g = bn
		h = x
		i = ft
		goto b
	}
	fu = 0
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[130])))
	mT = m.G5
	mU = m.Env.PyDict_SetItem(m, x, mS, mT)
	a = m.M
	if mU < fu {
		g = bn
		h = x
		i = fu
		goto b
	}
	fv = 0
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[131])))
	mX = m.G14
	mY = m.Env.PyDict_SetItem(m, x, mW, mX)
	a = m.M
	if mY < fv {
		g = bn
		h = x
		i = fv
		goto b
	}
	fw = 0
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[132])))
	m1 = m.G14
	m2 = m.Env.PyDict_SetItem(m, x, m0, m1)
	a = m.M
	if m2 < fw {
		g = bn
		h = x
		i = fw
		goto b
	}
	cV = 0
	ci = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[124])))
	m3 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[99])))
	m4 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[133])))
	O = Fn9288(m, ci+860816, cV, fx, cV, fx, m3, m4)
	a = m.M
	if O == 0 {
		dB = bn
		dC = x
		dD = 0
		dE = cV
		goto z
	}
	m5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+68)) = x
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bo + 1
	if bo == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	fy = 0
	fz = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[99])))
	m7 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[124])))
	m8 = m.Env.PyDict_SetItem(m, m6, m7, O)
	a = m.M
	if fy <= m8 {
		goto bJ
	}
	aD = 16
	aE = O
	aF = fy
h:
	dA = 0
	cq = aD
	cr = aE
	cs = dA
	ct = aF
	cu = dA
	cv = dA
	goto bH
bJ:
	fA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fA {
		goto L
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fB
	if fB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = f
		d = 46
		goto a
	}
	fC = 0
	bp = 46
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[129])))
	nb = m.G5
	nc = m.Env.PyDict_SetItem(m, y, na, nb)
	a = m.M
	if nc < fC {
		aD = bp
		aE = y
		aF = fC
		goto h
	}
	fD = 0
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[130])))
	nf = m.G5
	ng = m.Env.PyDict_SetItem(m, y, ne, nf)
	a = m.M
	if ng < fD {
		aD = bp
		aE = y
		aF = fD
		goto h
	}
	fE = 0
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[131])))
	nj = m.G14
	nk = m.Env.PyDict_SetItem(m, y, ni, nj)
	a = m.M
	if nk < fE {
		aD = bp
		aE = y
		aF = fE
		goto h
	}
	fF = 0
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[132])))
	nn = m.G14
	no = m.Env.PyDict_SetItem(m, y, nm, nn)
	a = m.M
	if no < fF {
		aD = bp
		aE = y
		aF = fF
		goto h
	}
	cj = 0
	bq = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[125])))
	nq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[124])))
	nr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[99])))
	ns = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[134])))
	P = Fn9288(m, bq+860832, cj, np, cj, nq, nr, ns)
	a = m.M
	if P == cj {
		aD = bp
		aE = y
		aF = cj
		goto h
	}
	nt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+68)) = y
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = br + 1
	if br == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	fG = 0
	fH = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[99])))
	nv = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[125])))
	nw = m.Env.PyDict_SetItem(m, nu, nv, P)
	a = m.M
	if !(fG <= nw) {
		g = 46
		h = P
		i = fG
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fI {
		goto M
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fJ
	if fJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	bs = m.G1
	fK = 0
	nx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[135])))
	ny = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[124])))
	nz = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[99])))
	nA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[136])))
	Q = Fn9288(m, bs+860848, fK, nx, fK, ny, nz, nA)
	a = m.M
	if Q == 0 {
		c = f
		d = 90
		goto a
	}
	nB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	nC = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = cW
	fL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fL {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fL + 1
bK:
	fM = 0
	fN = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[99])))
	nE = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[135])))
	nF = m.Env.PyDict_SetItem(m, nD, nE, Q)
	a = m.M
	if !(fM <= nF) {
		g = 90
		h = Q
		i = fM
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fO {
		goto N
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fP
	if fP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	bt = m.G1
	fQ = 0
	nG = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[138])))
	nH = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[124])))
	nI = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[99])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[139])))
	R = Fn9288(m, bt+860864, fQ, nG, fQ, nH, nI, nJ)
	a = m.M
	if R == 0 {
		c = f
		d = 135
		goto a
	}
	nK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	nL = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = cX
	fR = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fR {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fR + 1
bL:
	fS = 0
	fT = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[99])))
	nN = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[138])))
	nO = m.Env.PyDict_SetItem(m, nM, nN, R)
	a = m.M
	if !(fS <= nO) {
		g = 135
		h = R
		i = fS
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fU {
		goto O
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fV
	if fV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	bu = m.G1
	fW = 0
	nP = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[140])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[124])))
	nR = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[99])))
	nS = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[141])))
	S = Fn9288(m, bu+860880, fW, nP, fW, nQ, nR, nS)
	a = m.M
	if S == 0 {
		c = f
		d = 141
		goto a
	}
	nT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	nU = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cY
	fX = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fX {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fX + 1
bM:
	fY = 0
	fZ = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[99])))
	nW = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[140])))
	nX = m.Env.PyDict_SetItem(m, nV, nW, S)
	a = m.M
	if !(fY <= nX) {
		g = 141
		h = S
		i = fY
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f0 {
		goto P
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f1
	if f1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	bv = m.G1
	f2 = 0
	nY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[142])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[124])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[99])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[143])))
	T = Fn9288(m, bv+860896, f2, nY, f2, nZ, n0, n1)
	a = m.M
	if T == 0 {
		c = f
		d = 155
		goto a
	}
	n2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	n3 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = cZ
	f3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < f3 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = f3 + 1
bN:
	f4 = 0
	f5 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[99])))
	n5 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[142])))
	n6 = m.Env.PyDict_SetItem(m, n4, n5, T)
	a = m.M
	if !(f4 <= n6) {
		g = 155
		h = T
		i = f4
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f6 {
		goto Q
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f7
	if f7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	c0 = 0
	bw = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[144])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[124])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[99])))
	oa = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[145])))
	ai = Fn9288(m, bw+860912, c0, n7, c0, n8, n9, oa)
	a = m.M
	if ai == 0 {
		c = f
		d = 164
		goto a
	}
	ob = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	f8 = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[99])))
	od = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[144])))
	oe = m.Env.PyDict_SetItem(m, oc, od, ai)
	a = m.M
	if !(0 <= oe) {
		g = 164
		h = ai
		i = c0
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f9 {
		goto R
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ga
	if ga != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
R:
	c1 = 0
	bx = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[146])))
	og = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[124])))
	oh = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[99])))
	oi = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[147])))
	aj = Fn9288(m, bx+860928, c1, of, c1, og, oh, oi)
	a = m.M
	if aj == 0 {
		c = f
		d = 198
		goto a
	}
	oj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	gb = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[99])))
	ol = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[146])))
	om = m.Env.PyDict_SetItem(m, ok, ol, aj)
	a = m.M
	if !(0 <= om) {
		g = 198
		h = aj
		i = c1
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gc {
		goto S
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gd
	if gd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	by = m.G1
	ge = 0
	on = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[148])))
	oo = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[124])))
	op = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[99])))
	oq = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[149])))
	U = Fn9288(m, by+860944, ge, on, ge, oo, op, oq)
	a = m.M
	if U == 0 {
		c = f
		d = 203
		goto a
	}
	or = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	os = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = c2
	gf = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gf {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gf + 1
bO:
	gg = 0
	gh = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[99])))
	ou = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[148])))
	ov = m.Env.PyDict_SetItem(m, ot, ou, U)
	a = m.M
	if !(gg <= ov) {
		g = 203
		h = U
		i = gg
		goto b
	}
	gi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gi {
		goto T
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gj
	if gj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	c3 = 0
	bz = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[150])))
	ox = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[124])))
	oy = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[99])))
	oz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[151])))
	ak = Fn9288(m, bz+860960, c3, ow, c3, ox, oy, oz)
	a = m.M
	if ak == 0 {
		c = f
		d = 214
		goto a
	}
	oA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	gk = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[99])))
	oC = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[150])))
	oD = m.Env.PyDict_SetItem(m, oB, oC, ak)
	a = m.M
	if !(0 <= oD) {
		g = 214
		h = ak
		i = c3
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gl {
		goto U
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gm
	if gm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
U:
	c4 = 0
	bA = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[152])))
	oF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[124])))
	oG = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[99])))
	oH = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[153])))
	al = Fn9288(m, bA+860976, c4, oE, c4, oF, oG, oH)
	a = m.M
	if al == 0 {
		c = f
		d = 225
		goto a
	}
	oI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	gn = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[99])))
	oK = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[152])))
	oL = m.Env.PyDict_SetItem(m, oJ, oK, al)
	a = m.M
	if !(0 <= oL) {
		g = 225
		h = al
		i = c4
		goto b
	}
	gp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gp {
		goto V
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gq
	if gq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
V:
	c5 = 0
	bB = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[154])))
	oN = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[124])))
	oO = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[99])))
	oP = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[155])))
	am = Fn9288(m, bB+860992, c5, oM, c5, oN, oO, oP)
	a = m.M
	if am == 0 {
		c = f
		d = 236
		goto a
	}
	oQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	gr = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[99])))
	oS = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[154])))
	oT = m.Env.PyDict_SetItem(m, oR, oS, am)
	a = m.M
	if !(0 <= oT) {
		g = 236
		h = am
		i = c5
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gs {
		goto W
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gt
	if gt != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
W:
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[117])))
	V = Fn9289(m, oV)
	a = m.M
	if V == 0 {
		c = f
		d = 242
		goto a
	}
	oW = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[156])))
	oX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if gv == 0 {
		goto bP
	}
	oY = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, V, gu)
	a = m.M
	aU = oY
bQ:
	if aU != 0 {
		goto bR
	}
	dd = 242
	de = 0
	df = V
X:
	hB = 0
	q = dd
	r = de
	s = df
	t = hB
	u = hB
	goto e
bP:
	oZ = m.Env.PyObject_GetAttr(m, V, gu)
	a = m.M
	aU = oZ
	goto bQ
Y:
	kq = 0
	l = ko
	n = kq
	o = kp
	p = kq
	goto d
i:
	B = bd
	C = j
	D = be
	E = 0
	F = v
	G = k
	goto f
bS:
	if 1073741823 < cn {
		c = f
		d = cm
		goto a
	}
	kn = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kn
	if kn != 0 {
		c = f
		d = cm
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = f
	d = cm
	goto a
bT:
	qD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	qE = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = dg
	hC = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hC {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hC + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = at
	a3 = Fn9290(m, a2, e+52, -2147483647)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hD {
		goto Z
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hE
	if hE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	hF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hF {
		goto aa
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hG
	if hG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aa:
	if a3 != 0 {
		goto bV
	}
	c = f
	d = 334
	goto a
bR:
	gw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gw {
		goto ab
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gx
	if gx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = o1
	aV = Fn9290(m, aU, e+52, -2147483647)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gy {
		goto ac
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gz
	if gz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ac:
	if aV == 0 {
		c = f
		d = 242
		goto a
	}
	gA = 0
	gB = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[99])))
	o3 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[159])))
	o4 = m.Env.PyDict_SetItem(m, o2, o3, aV)
	a = m.M
	if !(gA <= o4) {
		g = 242
		h = aV
		i = gA
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gC {
		goto ad
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gD
	if gD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ad:
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[117])))
	W = Fn9289(m, o6)
	a = m.M
	if W == 0 {
		c = f
		d = 243
		goto a
	}
	o7 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[156])))
	o8 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(o8)+72))
	if gF == 0 {
		goto bW
	}
	o9 = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, W, gE)
	a = m.M
	aW = o9
bX:
	if aW != 0 {
		goto bY
	}
	aD = 243
	aE = W
	aF = 0
	goto h
bW:
	pa = m.Env.PyObject_GetAttr(m, W, gE)
	a = m.M
	aW = pa
	goto bX
bY:
	gG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gG {
		goto ae
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gH
	if gH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = pc
	aX = Fn9290(m, aW, e+52, -2147483647)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gI {
		goto af
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gJ
	if gJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
af:
	if aX == 0 {
		c = f
		d = 243
		goto a
	}
	gK = 0
	gL = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[99])))
	pe = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[161])))
	pf = m.Env.PyDict_SetItem(m, pd, pe, aX)
	a = m.M
	if !(gK <= pf) {
		g = 243
		h = aX
		i = gK
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gM {
		goto ag
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gN
	if gN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ag:
	c6 = 0
	bC = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[162])))
	ph = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[124])))
	pi = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[99])))
	pj = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[163])))
	an = Fn9288(m, bC+861008, c6, pg, c6, ph, pi, pj)
	a = m.M
	if an == 0 {
		c = f
		d = 245
		goto a
	}
	pk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	gO = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[99])))
	pm = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[162])))
	pn = m.Env.PyDict_SetItem(m, pl, pm, an)
	a = m.M
	if !(0 <= pn) {
		g = 245
		h = an
		i = c6
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gP {
		goto ah
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gQ
	if gQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ah:
	c7 = 0
	bD = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[164])))
	pp = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[124])))
	pq = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[99])))
	pr = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[165])))
	ao = Fn9288(m, bD+861024, c7, po, c7, pp, pq, pr)
	a = m.M
	if ao == 0 {
		c = f
		d = 252
		goto a
	}
	ps = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	gR = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[99])))
	pu = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[164])))
	pv = m.Env.PyDict_SetItem(m, pt, pu, ao)
	a = m.M
	if !(0 <= pv) {
		g = 252
		h = ao
		i = c7
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gS {
		goto ai
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gT
	if gT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ai:
	c8 = 0
	bE = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[166])))
	px = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[124])))
	py = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[99])))
	pz = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[167])))
	ap = Fn9288(m, bE+861040, c8, pw, c8, px, py, pz)
	a = m.M
	if ap == 0 {
		c = f
		d = 255
		goto a
	}
	pA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	gU = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[99])))
	pC = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[166])))
	pD = m.Env.PyDict_SetItem(m, pB, pC, ap)
	a = m.M
	if !(0 <= pD) {
		g = 255
		h = ap
		i = c8
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gV {
		goto aj
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gW
	if gW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aj:
	c9 = 0
	bF = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[126])))
	pF = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[124])))
	pG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[99])))
	pH = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[168])))
	aq = Fn9288(m, bF+861056, c9, pE, c9, pF, pG, pH)
	a = m.M
	if aq == 0 {
		c = f
		d = 261
		goto a
	}
	pI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	gX = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[99])))
	pK = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[126])))
	pL = m.Env.PyDict_SetItem(m, pJ, pK, aq)
	a = m.M
	if !(0 <= pL) {
		g = 261
		h = aq
		i = c9
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gY {
		goto ak
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gZ
	if gZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ak:
	da = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[99])))
	pN = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[169])))
	pO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[170])))
	pP = m.Env.PyDict_SetItem(m, pM, pN, pO)
	a = m.M
	if !(0 <= pP) {
		c = f
		d = 274
		goto a
	}
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[116])))
	X = Fn9289(m, pR)
	a = m.M
	if X == 0 {
		c = f
		d = 275
		goto a
	}
	pS = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[171])))
	pT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(pT)+72))
	if g1 == 0 {
		goto bZ
	}
	pU = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, X, g0)
	a = m.M
	H = pU
b0:
	if H != 0 {
		goto b1
	}
	g = 275
	h = X
	i = 0
	goto b
bZ:
	pV = m.Env.PyObject_GetAttr(m, X, g0)
	a = m.M
	H = pV
	goto b0
b1:
	g2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g2 {
		goto al
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g3
	if g3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
al:
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[116])))
	aY = Fn9289(m, pX)
	a = m.M
	if aY == 0 {
		dd = 275
		de = 0
		df = H
		goto X
	}
	g4 = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[172])))
	pZ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[105])))
	aZ = Fn9291(m, aY, pY, pZ)
	a = m.M
	if aZ == 0 {
		dB = 275
		dC = aY
		dD = 0
		dE = H
		goto z
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g5 {
		goto am
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = g6
	if g6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
am:
	a0 = Fn9292(m, H, aZ)
	a = m.M
	if a0 == 0 {
		g7 = 0
		q = 275
		r = g7
		s = H
		t = aZ
		u = g7
		goto e
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g8 {
		goto an
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g9
	if g9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	ha = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ha {
		goto ao
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hb
	if hb != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ao:
	hc = 0
	hd = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[99])))
	p1 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[173])))
	p2 = m.Env.PyDict_SetItem(m, p0, p1, a0)
	a = m.M
	if !(hc <= p2) {
		g = 275
		h = a0
		i = hc
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < he {
		goto ap
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hf
	if hf != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ap:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[174])))
	a1 = Fn9290(m, p4, e+52, -2147483648)
	a = m.M
	if a1 == 0 {
		c = f
		d = 276
		goto a
	}
	hg = 0
	hh = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[99])))
	p6 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[175])))
	p7 = m.Env.PyDict_SetItem(m, p5, p6, a1)
	a = m.M
	if !(hg <= p7) {
		g = 276
		h = a1
		i = hg
		goto b
	}
	hi = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hi {
		goto aq
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hj
	if hj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aq:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		c = f
		d = 279
		goto a
	}
	hk = 0
	ck = 279
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[131])))
	qa = m.G14
	qb = m.Env.PyDict_SetItem(m, A, p9, qa)
	a = m.M
	if qb < hk {
		g = ck
		h = A
		i = hk
		goto b
	}
	hl = 0
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[132])))
	qe = m.G14
	qf = m.Env.PyDict_SetItem(m, A, qd, qe)
	a = m.M
	if qf < hl {
		g = ck
		h = A
		i = hl
		goto b
	}
	hm = 0
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[176])))
	qi = m.G5
	qj = m.Env.PyDict_SetItem(m, A, qh, qi)
	a = m.M
	if qj < hm {
		g = ck
		h = A
		i = hm
		goto b
	}
	cl = 0
	bG = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[127])))
	ql = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[124])))
	qm = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[99])))
	qn = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[177])))
	Y = Fn9288(m, bG+861072, cl, qk, cl, ql, qm, qn)
	a = m.M
	if Y == cl {
		g = ck
		h = A
		i = cl
		goto b
	}
	qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+68)) = A
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bH + 1
	if bH == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	hn = 0
	ho = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[99])))
	qq = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[127])))
	qr = m.Env.PyDict_SetItem(m, qp, qq, Y)
	a = m.M
	if !(hn <= qr) {
		l = 279
		n = 0
		o = Y
		p = hn
		goto d
	}
	hp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hp {
		goto ar
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hq
	if hq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	cm = 334
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[119])))
	I = Fn9289(m, qt)
	a = m.M
	if I == 0 {
		c = f
		d = cm
		goto a
	}
	qu = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[178])))
	qv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(qv)+72))
	if hs == 0 {
		goto b2
	}
	qw = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, I, hr)
	a = m.M
	ar = qw
b3:
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if ar == 0 {
		goto bS
	}
	if 1073741823 < cn {
		goto as
	}
	ht = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ht
	if ht != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = db
	hu = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = qy
	as = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[179])))
	if as == db {
		hA = ar
		goto b4
	}
	hv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hv {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = hv + 1
b5:
	a2 = m.Env.PyObject_Vectorcall(m, ar, e+52, int32(-2147483648), as)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hw {
		goto at
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hx
	if hx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
at:
	hy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hy {
		goto au
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hz
	if hz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
au:
	if a2 != 0 {
		goto b6
	}
	hA = 0
b4:
	bf = 334
	bg = db
	bh = hA
	goto k
b2:
	qx = m.Env.PyObject_GetAttr(m, I, hr)
	a = m.M
	ar = qx
	goto b3
b6:
	dc = 0
	bI = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[180])))
	qA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[124])))
	qB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[99])))
	qC = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[181])))
	at = Fn9288(m, bI+861088, dc, qz, dc, qA, qB, qC)
	a = m.M
	if at != 0 {
		goto bT
	}
	dd = 334
	de = dc
	df = a2
	goto X
bV:
	hH = 0
	hI = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[99])))
	qG = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[180])))
	qH = m.Env.PyDict_SetItem(m, qF, qG, a3)
	a = m.M
	if !(hH <= qH) {
		l = 334
		n = 0
		o = a3
		p = hH
		goto d
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hJ {
		goto av
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hK
	if hK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
av:
	hL = 0
	co = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[102])))
	hM = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[182])))
	qJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[124])))
	qK = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[183])))
	b = Fn9293(m, hL, qI, hM, hM, qJ, qK)
	a = m.M
	if b == 0 {
		c = f
		d = 343
		goto a
	}
	bJ = m.G1
	hN = 0
	qL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[184])))
	qM = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[124])))
	qN = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[99])))
	qO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[185])))
	J = Fn9288(m, bJ+861104, hN, qL, hN, qM, qN, qO)
	a = m.M
	if J == 0 {
		l = 347
		n = 0
		o = b
		p = hL
		goto d
	}
	qP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	qQ = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = dh
	hO = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hO {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = hO + 1
b7:
	qR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qS = m.G9
	qT = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[187])))
	if qR != qS {
		goto b8
	}
	qU = m.Env.PyDict_SetItem(m, b, hP, J)
	a = m.M
	hQ = qU
b9:
	hR = 0
	if hR <= hQ {
		goto ca
	}
	q = 347
	r = hR
	s = J
	t = b
	u = 0
	goto e
b8:
	qV = m.Env.PyObject_SetItem(m, b, hP, J)
	a = m.M
	hQ = qV
	goto b9
ca:
	hS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hS {
		goto aw
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hT
	if hT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aw:
	hU = 355
	hV = 0
	bK = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[188])))
	qX = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[124])))
	qY = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[99])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[189])))
	a4 = Fn9288(m, bK+861120, 1, qW, hV, qX, qY, qZ)
	a = m.M
	if a4 == 0 {
		l = hU
		n = 0
		o = b
		p = hV
		goto d
	}
	q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a4
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hW
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[190])))
	au = Fn9290(m, q2, e+52, -2147483647)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hX {
		goto ax
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hY
	if hY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ax:
	if au == 0 {
		l = hU
		n = 0
		o = b
		p = hW
		goto d
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q4 = m.G9
	q5 = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[191])))
	if q3 != q4 {
		goto cb
	}
	q6 = m.Env.PyDict_SetItem(m, b, hZ, au)
	a = m.M
	h0 = q6
cc:
	h1 = 0
	if h1 <= h0 {
		goto cd
	}
	q = 355
	r = h1
	s = au
	t = b
	u = 0
	goto e
cb:
	q7 = m.Env.PyObject_SetItem(m, b, hZ, au)
	a = m.M
	h0 = q7
	goto cc
cd:
	h2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h2 {
		goto ay
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h3
	if h3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ay:
	h4 = 361
	h5 = 0
	bL = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[192])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[124])))
	ra = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[99])))
	rb = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[193])))
	a5 = Fn9288(m, bL+861136, 1, q8, h5, q9, ra, rb)
	a = m.M
	if a5 == 0 {
		l = h4
		n = 0
		o = b
		p = h5
		goto d
	}
	rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a5
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = h6
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[190])))
	av = Fn9290(m, re, e+52, -2147483647)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h7 {
		goto az
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = h8
	if h8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
az:
	if av == 0 {
		l = h4
		n = 0
		o = b
		p = h6
		goto d
	}
	rf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rg = m.G9
	rh = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[194])))
	if rf != rg {
		goto ce
	}
	ri = m.Env.PyDict_SetItem(m, b, h9, av)
	a = m.M
	ia = ri
cf:
	ib = 0
	if ib <= ia {
		goto cg
	}
	q = 361
	r = ib
	s = av
	t = b
	u = 0
	goto e
ce:
	rj = m.Env.PyObject_SetItem(m, b, h9, av)
	a = m.M
	ia = rj
	goto cf
cg:
	ic = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ic {
		goto aA
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = id
	if id != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aA:
	ie = 367
	ig = 0
	bM = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[195])))
	rl = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[124])))
	rm = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[99])))
	rn = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[196])))
	a6 = Fn9288(m, bM+861152, 1, rk, ig, rl, rm, rn)
	a = m.M
	if a6 == 0 {
		l = ie
		n = 0
		o = b
		p = ig
		goto d
	}
	ro = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a6
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ih
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[190])))
	aw = Fn9290(m, rq, e+52, -2147483647)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ii {
		goto aB
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ij
	if ij != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aB:
	if aw == 0 {
		l = ie
		n = 0
		o = b
		p = ih
		goto d
	}
	rr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rs = m.G9
	rt = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[197])))
	if rr != rs {
		goto ch
	}
	ru = m.Env.PyDict_SetItem(m, b, ik, aw)
	a = m.M
	il = ru
ci:
	im = 0
	if im <= il {
		goto cj
	}
	q = 367
	r = im
	s = aw
	t = b
	u = 0
	goto e
ch:
	rv = m.Env.PyObject_SetItem(m, b, ik, aw)
	a = m.M
	il = rv
	goto ci
cj:
	in = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < in {
		goto aC
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = io
	if io != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aC:
	ip = 373
	iq = 0
	bN = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[198])))
	rx = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[124])))
	ry = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[99])))
	rz = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[199])))
	a7 = Fn9288(m, bN+861168, 1, rw, iq, rx, ry, rz)
	a = m.M
	if a7 == 0 {
		l = ip
		n = 0
		o = b
		p = iq
		goto d
	}
	rA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a7
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ir
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[190])))
	ax = Fn9290(m, rC, e+52, -2147483647)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < is {
		goto aD
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = it
	if it != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aD:
	if ax == 0 {
		l = ip
		n = 0
		o = b
		p = ir
		goto d
	}
	rD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rE = m.G9
	rF = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[200])))
	if rD != rE {
		goto ck
	}
	rG = m.Env.PyDict_SetItem(m, b, iu, ax)
	a = m.M
	iv = rG
cl:
	iw = 0
	if iw <= iv {
		goto cm
	}
	q = 373
	r = iw
	s = ax
	t = b
	u = 0
	goto e
ck:
	rH = m.Env.PyObject_SetItem(m, b, iu, ax)
	a = m.M
	iv = rH
	goto cl
cm:
	ix = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ix {
		goto aE
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iy
	if iy != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aE:
	di = 0
	bO = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[201])))
	rJ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[124])))
	rK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[99])))
	rL = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[202])))
	K = Fn9288(m, bO+861184, di, rI, di, rJ, rK, rL)
	a = m.M
	if K == 0 {
		l = 381
		n = 0
		o = b
		p = di
		goto d
	}
	rM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	rN = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = dj
	iz = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iz {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = iz + 1
cn:
	rO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rP = m.G9
	rQ = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[156])))
	if rO != rP {
		goto co
	}
	rR = m.Env.PyDict_SetItem(m, b, iA, K)
	a = m.M
	iB = rR
cp:
	iC = 0
	if iC <= iB {
		goto cq
	}
	q = 381
	r = iC
	s = K
	t = b
	u = 0
	goto e
co:
	rS = m.Env.PyObject_SetItem(m, b, iA, K)
	a = m.M
	iB = rS
	goto cp
cq:
	iD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iD {
		goto aF
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iE
	if iE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	dk = 0
	bP = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[204])))
	rU = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[124])))
	rV = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[99])))
	rW = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[205])))
	Z = Fn9288(m, bP+861200, dk, rT, dk, rU, rV, rW)
	a = m.M
	if Z == 0 {
		l = 385
		n = 0
		o = b
		p = dk
		goto d
	}
	rX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	rY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rZ = m.G9
	r0 = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[206])))
	if rY != rZ {
		goto cr
	}
	r1 = m.Env.PyDict_SetItem(m, b, iF, Z)
	a = m.M
	iG = r1
cs:
	iH = 0
	if iH <= iG {
		goto ct
	}
	q = 385
	r = iH
	s = Z
	t = b
	u = 0
	goto e
cr:
	r2 = m.Env.PyObject_SetItem(m, b, iF, Z)
	a = m.M
	iG = r2
	goto cs
ct:
	iI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iI {
		goto aG
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iJ
	if iJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	dl = 0
	bQ = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[207])))
	r4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[124])))
	r5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[99])))
	r6 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[208])))
	aa = Fn9288(m, bQ+861216, dl, r3, dl, r4, r5, r6)
	a = m.M
	if aa == 0 {
		l = 402
		n = 0
		o = b
		p = dl
		goto d
	}
	r7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r9 = m.G9
	sa = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[209])))
	if r8 != r9 {
		goto cu
	}
	sb = m.Env.PyDict_SetItem(m, b, iK, aa)
	a = m.M
	iL = sb
cv:
	iM = 0
	if iM <= iL {
		goto cw
	}
	q = 402
	r = iM
	s = aa
	t = b
	u = 0
	goto e
cu:
	sc = m.Env.PyObject_SetItem(m, b, iK, aa)
	a = m.M
	iL = sc
	goto cv
cw:
	iN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iN {
		goto aH
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iO
	if iO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aH:
	dm = 0
	bR = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[210])))
	se = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[124])))
	sf = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[99])))
	sg = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[211])))
	ab = Fn9288(m, bR+861232, dm, sd, dm, se, sf, sg)
	a = m.M
	if ab == 0 {
		l = 414
		n = 0
		o = b
		p = dm
		goto d
	}
	sh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	si = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sj = m.G9
	sk = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[212])))
	if si != sj {
		goto cx
	}
	sl = m.Env.PyDict_SetItem(m, b, iP, ab)
	a = m.M
	iQ = sl
cy:
	iR = 0
	if iR <= iQ {
		goto cz
	}
	q = 414
	r = iR
	s = ab
	t = b
	u = 0
	goto e
cx:
	sm = m.Env.PyObject_SetItem(m, b, iP, ab)
	a = m.M
	iQ = sm
	goto cy
cz:
	iS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iS {
		goto aI
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iT
	if iT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aI:
	dn = 0
	bS = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[213])))
	so = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[124])))
	sp = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[99])))
	sq = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[214])))
	ac = Fn9288(m, bS+861248, dn, sn, dn, so, sp, sq)
	a = m.M
	if ac == 0 {
		l = 433
		n = 0
		o = b
		p = dn
		goto d
	}
	sr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	ss = *(*int32)(unsafe.Add(a, uint32(b)+4))
	st = m.G9
	su = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[215])))
	if ss != st {
		goto cA
	}
	sv = m.Env.PyDict_SetItem(m, b, iU, ac)
	a = m.M
	iV = sv
cB:
	iW = 0
	if iW <= iV {
		goto cC
	}
	q = 433
	r = iW
	s = ac
	t = b
	u = 0
	goto e
cA:
	sw = m.Env.PyObject_SetItem(m, b, iU, ac)
	a = m.M
	iV = sw
	goto cB
cC:
	iX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iX {
		goto aJ
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iY
	if iY != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	do = 0
	bT = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[216])))
	sy = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[124])))
	sz = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[99])))
	sA = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[217])))
	ad = Fn9288(m, bT+861264, do, sx, do, sy, sz, sA)
	a = m.M
	if ad == 0 {
		l = 463
		n = 0
		o = b
		p = do
		goto d
	}
	sB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	sC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sD = m.G9
	sE = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[218])))
	if sC != sD {
		goto cD
	}
	sF = m.Env.PyDict_SetItem(m, b, iZ, ad)
	a = m.M
	i0 = sF
cE:
	i1 = 0
	if i1 <= i0 {
		goto cF
	}
	q = 463
	r = i1
	s = ad
	t = b
	u = 0
	goto e
cD:
	sG = m.Env.PyObject_SetItem(m, b, iZ, ad)
	a = m.M
	i0 = sG
	goto cE
cF:
	i2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < i2 {
		goto aK
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = i3
	if i3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	dp = 0
	bU = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[219])))
	sI = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[124])))
	sJ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[99])))
	sK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[220])))
	L = Fn9288(m, bU+861280, dp, sH, dp, sI, sJ, sK)
	a = m.M
	if L == 0 {
		l = 526
		n = 0
		o = b
		p = dp
		goto d
	}
	sL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	sM = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = dq
	i4 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < i4 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = i4 + 1
cG:
	sN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sO = m.G9
	sP = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[221])))
	if sN != sO {
		goto cH
	}
	sQ = m.Env.PyDict_SetItem(m, b, i5, L)
	a = m.M
	i6 = sQ
cI:
	i7 = 0
	if i7 <= i6 {
		goto cJ
	}
	q = 526
	r = i7
	s = L
	t = b
	u = 0
	goto e
cH:
	sR = m.Env.PyObject_SetItem(m, b, i5, L)
	a = m.M
	i6 = sR
	goto cI
cJ:
	i8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i8 {
		goto aL
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i9
	if i9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	ja = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[102])))
	sT = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[182])))
	sU = m.G8
	ay = Fn9294(m, sU, sT, sS, b)
	a = m.M
	if ay == 0 {
		ko = 343
		kp = b
		goto Y
	}
	sV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	jb = 0
	jc = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[99])))
	sX = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[182])))
	sY = m.Env.PyDict_SetItem(m, sW, sX, ay)
	a = m.M
	if !(jb <= sY) {
		q = 343
		r = jb
		s = ay
		t = b
		u = 0
		goto e
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jd {
		goto aM
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = je
	if je != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aM:
	jf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jf {
		goto aN
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = jg
	if jg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aN:
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[182])))
	a8 = Fn9289(m, s0)
	a = m.M
	if a8 == 0 {
		c = 1
		d = 537
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a8
	w = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if w == 0 {
		ko = 537
		kp = a8
		goto Y
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jh {
		goto aO
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ji
	if ji != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aO:
	jj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jj {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = jj + 1
cK:
	dr = 537
	k = Fn9295(m, w)
	a = m.M
	if k == 0 {
		jk = 0
		q = dr
		r = jk
		s = w
		t = w
		u = jk
		goto e
	}
	jl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jl {
		goto aP
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jm
	if jm != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aP:
	jn = 0
	v = Fn9296(m, k)
	a = m.M
	if v == 0 {
		q = dr
		r = jn
		s = w
		t = 0
		u = k
		goto e
	}
	ds = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[222])))
	s1 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[124])))
	s2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[223])))
	j = Fn9293(m, v, k, jo, jo, s1, s2)
	a = m.M
	if j == 0 {
		q = dr
		r = jn
		s = w
		t = v
		u = k
		goto e
	}
	if k == w {
		goto cL
	}
	jp = 0
	s3 = m.G1
	s4 = m.Env.PyDict_SetItemString(m, j, s3+89379, w)
	a = m.M
	if !(jp <= s4) {
		B = 537
		C = j
		D = jp
		E = w
		F = v
		G = k
		goto f
	}
cL:
	jq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jq {
		goto aQ
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jr
	if jr != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aQ:
	bV = 540
	dt = 0
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[116])))
	ae = Fn9289(m, s6)
	a = m.M
	if ae == 0 {
		B = bV
		C = j
		D = 0
		E = dt
		F = v
		G = k
		goto f
	}
	s7 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[224])))
	s8 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(s8)+72))
	if jt == 0 {
		goto cM
	}
	s9 = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, ae, js)
	a = m.M
	N = s9
cN:
	if N == 0 {
		B = bV
		C = j
		D = ae
		E = dt
		F = v
		G = k
		goto f
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ju {
		goto aR
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jv
	if jv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	tb = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[191])))
	tc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(tc)+72))
	if jx == 0 {
		goto cO
	}
	td = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, N, jw)
	a = m.M
	a9 = td
cP:
	if a9 != 0 {
		goto cQ
	}
	dF = bV
	cp = j
	dG = 0
	dH = N
	dI = dt
	dJ = v
	dK = k
	goto bG
cM:
	ta = m.Env.PyObject_GetAttr(m, ae, js)
	a = m.M
	N = ta
	goto cN
cO:
	te = m.Env.PyObject_GetAttr(m, N, jw)
	a = m.M
	a9 = te
	goto cP
cQ:
	jy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jy {
		goto aS
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jz
	if jz != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jA
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a9
	az = Fn9290(m, tg, e+52, -2147483647)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jB {
		goto aT
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jC
	if jC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aT:
	if az == 0 {
		bd = bV
		be = jA
		goto i
	}
	th = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ti = m.G9
	tj = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[191])))
	if th != ti {
		goto cR
	}
	tk = m.Env.PyDict_SetItem(m, j, jD, az)
	a = m.M
	jE = tk
cS:
	jF = 0
	if jE < jF {
		B = bV
		C = j
		D = jF
		E = az
		F = v
		G = k
		goto f
	}
	jG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jG {
		goto aU
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jH
	if jH != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aU:
	du = 541
	dv = 0
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[121])))
	af = Fn9289(m, tn)
	a = m.M
	if af == dv {
		bd = du
		be = dv
		goto i
	}
	to = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[225])))
	tp = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(tp)+72))
	if jJ == 0 {
		goto cT
	}
	tq = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, af, jI)
	a = m.M
	ag = tq
cU:
	if ag == 0 {
		B = du
		C = j
		D = dv
		E = af
		F = v
		G = k
		goto f
	}
	jK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jK {
		goto aV
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jL
	if jL != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aV:
	ts = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tt = m.G9
	tu = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[197])))
	if ts != tt {
		goto cV
	}
	tv = m.Env.PyDict_SetItem(m, j, jM, ag)
	a = m.M
	jN = tv
cW:
	jO = 0
	if jO <= jN {
		goto cX
	}
	B = du
	C = j
	D = ag
	E = jO
	F = v
	G = k
	goto f
cR:
	tl = m.Env.PyObject_SetItem(m, j, jD, az)
	a = m.M
	jE = tl
	goto cS
cT:
	tr = m.Env.PyObject_GetAttr(m, af, jI)
	a = m.M
	ag = tr
	goto cU
cV:
	tw = m.Env.PyObject_SetItem(m, j, jM, ag)
	a = m.M
	jN = tw
	goto cW
cX:
	jP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jP {
		goto aW
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jQ
	if jQ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aW:
	dw = 543
	dx = 0
	bW = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[226])))
	ty = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[124])))
	tz = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[99])))
	tA = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[227])))
	ba = Fn9288(m, bW+861296, 1, tx, dx, ty, tz, tA)
	a = m.M
	if ba == dx {
		bd = dw
		be = dx
		goto i
	}
	tB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ba
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jR
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[190])))
	aA = Fn9290(m, tD, e+52, -2147483647)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jS {
		goto aX
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jT
	if jT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aX:
	if aA == 0 {
		bd = dw
		be = jR
		goto i
	}
	tE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tF = m.G9
	tG = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[194])))
	if tE != tF {
		goto cY
	}
	tH = m.Env.PyDict_SetItem(m, j, jU, aA)
	a = m.M
	jV = tH
cZ:
	jW = 0
	if jW <= jV {
		goto c0
	}
	B = dw
	C = j
	D = aA
	E = jW
	F = v
	G = k
	goto f
cY:
	tI = m.Env.PyObject_SetItem(m, j, jU, aA)
	a = m.M
	jV = tI
	goto cZ
c0:
	jX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jX {
		goto aY
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jY
	if jY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aY:
	dy = 551
	dz = 0
	bX = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[228])))
	tK = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[124])))
	tL = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[99])))
	tM = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[229])))
	bb = Fn9288(m, bX+861312, 1, tJ, dz, tK, tL, tM)
	a = m.M
	if bb == dz {
		bd = dy
		be = dz
		goto i
	}
	tN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bb
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jZ
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[190])))
	aB = Fn9290(m, tP, e+52, -2147483647)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < j0 {
		goto aZ
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = j1
	if j1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aZ:
	if aB == 0 {
		bd = dy
		be = jZ
		goto i
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tR = m.G9
	tS = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[200])))
	if tQ != tR {
		goto c1
	}
	tT = m.Env.PyDict_SetItem(m, j, j2, aB)
	a = m.M
	j3 = tT
c2:
	j4 = 0
	if j4 <= j3 {
		goto c3
	}
	B = dy
	C = j
	D = aB
	E = j4
	F = v
	G = k
	goto f
c1:
	tU = m.Env.PyObject_SetItem(m, j, j2, aB)
	a = m.M
	j3 = tU
	goto c2
c3:
	j5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j5 {
		goto a0
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j6
	if j6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a0:
	j7 = 537
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[222])))
	aC = Fn9294(m, v, tW, k, j)
	a = m.M
	if aC == 0 {
		j8 = 0
		B = j7
		C = j
		D = j8
		E = j8
		F = v
		G = k
		goto f
	}
	tX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	j9 = 0
	ka = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[99])))
	tZ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[222])))
	t0 = m.Env.PyDict_SetItem(m, tY, tZ, aC)
	a = m.M
	if t0 < j9 {
		B = j7
		C = j
		D = aC
		E = j9
		F = v
		G = k
		goto f
	}
	kb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kb {
		goto a1
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kc
	if kc != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a1:
	kd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kd {
		goto a2
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ke
	if ke != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a2:
	kf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kf {
		goto a3
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kg
	if kg != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a3:
	kh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kh {
		goto a4
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ki
	if ki != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a4:
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc == 0 {
		goto c
	}
	kj = 0
	kk = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[99])))
	t2 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[230])))
	t3 = m.Env.PyDict_SetItem(m, t1, t2, bc)
	a = m.M
	if !(kj <= t3) {
		cw = 1
		cx = kj
		cy = bc
		goto bI
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kl {
		goto g
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = km
	if km != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto g
a9:
	ub = m.Env.PyErr_Occurred(m)
	a = m.M
	if ub != 0 {
		goto g
	}
	uc = m.G1
	ud = m.G3
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	m.Env.PyErr_SetString(m, ue, uc+80944)
	a = m.M
	goto g
bb:
	kL = 0
	goto bc
}
