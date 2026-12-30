//go:build !arm64 && !amd64

package p35

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p34"
	"unsafe"
)

func Fn1115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eH, ng, b, eI, nh, eJ, eK, ni, cH, nj, ba, eL, eM, nk, nl, nm int32
	var nn, no, eN, J, np, nq, bU, cI, eO, eP, eQ, eR, eS, eT, bb, eU int32
	var eV, bV, bW, eW, eX, eY, eZ, e0, nr, ns, e1, nt, e2, nu, e, e3 int32
	var nv, e4, nw, e5, nx, ny, al, e6, e7, nz, nA, h, e8, e9, fa, fb int32
	var fc, nB, nC, nD, nE, fd, fe, ff, fg, fh, cJ, fi, nF, fj, nG, bc int32
	var fk, nH, nI, nJ, nK, nL, fl, fm, bX, cK, nM, nN, nO, fn, fo, nP int32
	var nQ, aF, fp, fq, fr, cL, nR, nS, f, fs, ft, cM, fu, fv, g, fw int32
	var nT, nU, fx, nV, fy, cN, nW, nX, nY, nZ, fz, fA, n0, n1, fB, n2 int32
	var fC, n3, fD, n4, n5, n6, n7, fE, n8, fF, fG, fH, n9, fI, cO, oa int32
	var cP, ob, fJ, fK, oc, od, fL, fM, oe, fN, of, fO, og, fP, oh, oi int32
	var oj, ok, ol, om, on, oo, op, cQ, oq, or, B, os, cR, fQ, bY, r int32
	var cS, fR, fS, fT, fU, ot, ou, fV, cT, ov, fW, fX, ow, ox, oy, oz int32
	var oA, oB, oC, oD, fY, fZ, oE, c, f0, bd, f1, f2, oF, f3, oG, f4 int32
	var oH, oI, d, be, oJ, f5, oK, oL, oM, oN, f6, oO, bf, cU, f7, cV int32
	var f8, f9, ga, gb, bg, cW, gc, cX, cY, cZ, oP, oQ, c0, gd, oR, oS int32
	var oT, oU, oV, ge, oW, oX, gf, oY, oZ, o0, o1, o2, gg, o3, o4, o5 int32
	var o6, K, o7, o8, o9, pa, pb, bZ, gh, gi, aG, gj, pc, pd, bh, gk int32
	var b0, u, gl, gm, gn, gp, c1, gq, pe, c2, pf, bi, gr, gs, pg, ph int32
	var pi, gt, L, pj, gu, pk, gv, pl, pm, C, gw, gx, gy, pn, gz, po int32
	var gA, pp, pq, aH, aI, pr, ps, c3, c4, gB, gC, gD, gE, gF, gG, aJ int32
	var bj, pt, pu, pv, gH, gI, gJ, gK, gL, gM, b1, gN, gO, c5, gP, j int32
	var gQ, gR, pw, c6, px, bk, gS, gT, py, pz, pA, gU, o, gV, pB, c7 int32
	var pC, bl, gW, gX, pD, pE, pF, gY, N, pG, pH, c8, c9, gZ, g0, g1 int32
	var g2, aK, g3, bm, g4, O, g5, g6, g7, g8, b2, pI, g9, pJ, ha, pK int32
	var pL, P, da, db, dc, dd, de, hb, pM, hc, pN, hd, pO, pP, X, b3 int32
	var pQ, he, pR, hf, pS, pT, b4, df, pU, pV, dg, dh, hg, hh, hi, hj int32
	var hk, hl, aL, am, pW, bn, hm, pX, hn, ho, hp, hq, hr, hs, ht, hu int32
	var di, hv, hw, dj, hx, hy, hz, hA, D, bo, hB, hC, hD, hE, hF, dk int32
	var hG, pY, pZ, hH, hI, hJ, b5, p0, hK, p1, dl, b6, b7, b8, hL, i int32
	var b9, bp, ca, dm, cb, hM, k, hN, hO, hP, Y, Z, aa, ab, p2, p3 int32
	var hQ, p4, dn, hR, do, hS, hT, dp, cc, dq, hU, p5, p6, p7, hV, hW int32
	var hX, p, cd, hY, hZ, bq, p8, dr, an, p9, h0, ds, h1, dt, h2, qa int32
	var ao, E, F, qb, h3, qc, h4, qd, qe, v, du, qf, h5, qg, h6, qh int32
	var qi, h7, dv, qj, qk, ql, qm, h8, h9, dw, l, ia, ib, ic, qn, qo int32
	var id, ie, ce, ig, qp, ih, dx, ii, ij, br, qq, qr, qs, qt, dy, ik int32
	var il, qu, qv, qw, dz, bs, im, dA, in, dB, io, ip, iq, s, ir, is int32
	var dC, qx, dD, Q, it, iu, iv, iw, ix, qy, iy, iz, qz, qA, qB, qC int32
	var qD, iA, iB, w, iC, iD, iE, t, iF, iG, iH, iI, iJ, iK, iL, iM int32
	var iN, qE, aM, iO, qF, qG, iP, R, iQ, iR, iS, dE, iT, iU, iV, iW int32
	var qH, qI, x, iX, iY, dF, dG, iZ, i0, dH, i1, qJ, dI, qK, bt, i2 int32
	var i3, qL, qM, qN, i4, dJ, ac, qO, qP, cf, cg, i5, i6, i7, i8, i9 int32
	var bu, aN, ja, G, jb, jc, jd, je, ad, jf, qQ, qR, qS, qT, jg, jh int32
	var ji, jj, jk, ch, qU, qV, S, jl, qW, qX, ae, qY, qZ, dK, dL, jm int32
	var jn, jo, jp, bv, jq, dM, jr, bw, js, jt, q0, q1, ci, cj, ju, jv int32
	var jw, jx, jy, bx, dN, jz, jA, q2, q3, by, jB, jC, jD, jE, dO, jF int32
	var jG, q4, jH, q5, jI, q6, q7, H, ap, q8, jJ, q9, jK, ra, rb, jL int32
	var dP, rc, rd, re, rf, dQ, jM, dR, n, jN, jO, af, rg, rh, ri, dS int32
	var jP, rj, rk, dT, jQ, dU, jR, rl, rm, rn, ro, dV, bz, dW, jS, jT int32
	var rp, rq, rr, rs, jU, bA, dX, dY, dZ, jV, jW, rt, jX, jY, jZ, ru int32
	var j0, j1, rv, j2, j3, rw, rx, y, q, j4, j5, j6, j7, ry, rz, bB int32
	var j8, j9, ka, kb, kc, kd, ke, kf, rA, d0, rB, ck, kg, kh, rC, rD int32
	var rE, ki, kj, kk, kl, rF, d1, rG, bC, km, kn, rH, rI, rJ, ko, T int32
	var rK, rL, d2, d3, kp, kq, kr, ks, kt, aO, bD, ku, rM, kv, kw, kx int32
	var ky, bE, aq, rN, rO, cl, d4, kz, kA, kB, kC, kD, bF, kE, ar, rP int32
	var as, kF, d5, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var d6, d7, kT, kU, kV, kW, kX, kY, U, V, kZ, k0, k1, d8, d9, ea int32
	var eb, z, A, cm, k2, k3, k4, cn, k5, k6, k7, k8, k9, la, lb, lc int32
	var ld, rQ, at, co, au, ag, rR, le, rS, rT, rU, rV, rW, ec, lf, ed int32
	var lg, rX, lh, ee, li, rY, rZ, ef, cp, r0, eg, r1, bG, lj, lk, r2 int32
	var r3, r4, ll, I, lm, r5, eh, r6, bH, ln, lo, r7, r8, r9, lp, W int32
	var sa, sb, ei, ej, lq, lr, ls, lt, bI, lu, aP, lv, bJ, lw, lx, ly int32
	var lz, sc, sd, ek, el, lA, lB, lC, lD, aQ, bK, lE, lF, lG, se, sf int32
	var cq, lH, lI, lJ, lK, lL, lM, lN, lO, em, lP, lQ, en, lR, lS, lT int32
	var sg, eo, aR, aS, lU, cr, lV, lW, lX, lY, lZ, l4, l5, l6, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, cs, ep, ct, l7, l8, l9, ma, eq int32
	var bL, bM, bN, bO, er, es, et, eu, ev, ew, ex, ey, ez, eA, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, mb, mc, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, eB, eC, md, me, mf, mg, ah, ai, aj, ak, mh int32
	var mi, mj, mk, ml, eD, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw int32
	var mx, my, mz, mA, mB, mC, mD, mE, mF, mG, bP, bQ, mH, mI, mJ, mK int32
	var bR, mL, bS, bT, cE, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, cF int32
	var mW, mX, cG, mY, mZ, m0, a4, a5, eE, eF, a6, a7, a8, a9, m1, m2 int32
	var m3, m4, m5, m6, m7, m8, m9, na, nb, nc int32
	var nd, eG, sh, si, sj, sk float64
	var sl, sm, ne, nf int64
	_, _, _, _, _, _ = nG, nL, op, qt, qw, qB
	eH = 0
	ng = m.G0
	b = ng - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eI {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eI + 1
b8:
	nh = m.G5
	if l2 != nh {
		e = l2
		goto n
	}
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eJ
	eK = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[0])))
	cH = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[1])))
	nj = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, ni, cH, nj)
	a = m.M
	if ba == eJ {
		goto b9
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eL {
		J = ba
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = eL + 1
	J = ba
aD:
	np = *(*int32)(unsafe.Add(a, uint32(J)+4))
	nq = m.G12
	if np == nq {
		goto ca
	}
	eS = 0
	eT = b + 84
	bb = J
	eU = -2147483648
cb:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eS
	bV = Fn982(m, bb, eT, eU)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bW == eV {
		goto y
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eW {
		goto y
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = eX
	if eX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
y:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eZ {
		goto aE
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e0
	if e0 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aE:
	nr = m.G5
	if bV != 0 {
		goto cc
	}
	me = eY
	mf = nr
	mg = 129
cd:
	ah = me
	ai = 0
	aj = mf
	ak = mg
e:
	mh = ah
	mi = ai
	mj = aj
	mk = 0
	ml = ak
ce:
	eD = 0
	mm = eD
	mn = eD
	mo = eD
	mp = mh
	mq = mi
	mr = mj
	ms = mk
	mt = ml
cf:
	mu = 0
	mv = mm
	mw = mn
	mx = mo
	my = mp
	mz = mq
	mA = mr
	mB = ms
	mC = mt
	mD = mu
	mE = mu
cg:
	mF = mv
	mG = mw
	bP = mx
	bQ = b
	mH = my
	mI = mz
	mJ = mA
	mK = mB
	bR = 0
	mL = mC
	bS = mD
	bT = mE
ch:
	cE = *(*int32)(unsafe.Add(a, uint32(bQ)+124))
	if cE == 0 {
		goto z
	}
	mM = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < mM {
		goto z
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = mN
	if mN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
z:
	if bP == 0 {
		goto A
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mO {
		goto A
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mP
	if mP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
A:
	if bT == 0 {
		goto B
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < mQ {
		goto B
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = mR
	if mR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
B:
	if bS == 0 {
		goto C
	}
	mS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < mS {
		goto C
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = mT
	if mT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
C:
	if bR == 0 {
		goto D
	}
	mU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < mU {
		goto D
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = mV
	if mV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
D:
	cF = *(*int32)(unsafe.Add(a, uint32(bQ)+120))
	if cF == 0 {
		goto E
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < mW {
		goto E
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = mX
	if mX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
E:
	cG = *(*int32)(unsafe.Add(a, uint32(bQ)+116))
	if cG == 0 {
		goto F
	}
	mY = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mY {
		goto F
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mZ
	if mZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
F:
	m0 = m.G1
	Fn992(m, m0+13197, mL, m0+4056)
	a = m.M
	a4 = mF
	a5 = mG
	eE = 0
	eF = bQ
	a6 = mH
	a7 = mI
	a8 = mJ
	a9 = mK
aF:
	if a6 == 0 {
		goto G
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < m1 {
		goto G
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = m2
	if m2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
G:
	if a7 == 0 {
		goto H
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < m3 {
		goto H
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = m4
	if m4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
H:
	if a9 == 0 {
		goto I
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < m5 {
		goto I
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = m6
	if m6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
I:
	if a5 == 0 {
		goto J
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < m7 {
		goto J
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = m8
	if m8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
J:
	if a4 == 0 {
		goto K
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < m9 {
		goto K
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = na
	if na != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
K:
	if a8 == 0 {
		goto L
	}
	nb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nb {
		goto L
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = nc
	if nc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
L:
	m.G0 = eF + 128
	return eE
aG:
	me = 0
	mf = md
	mg = 129
	goto cd
n:
	e3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < e3 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = e3 + 1
ci:
	nv = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[2])))
	nw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if e5 == 0 {
		goto cj
	}
	nx = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, l0, e4)
	a = m.M
	al = nx
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	e6 = 131
	if al != 0 {
		goto cl
	}
	e7 = 0
	l7 = l3
	l8 = e7
	l9 = e7
	ma = e6
cm:
	eq = 0
	mm = eq
	mn = eq
	mo = l7
	mp = l8
	mq = l9
	mr = e
	ms = eq
	mt = ma
	goto cf
b9:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto cn
	}
	nk = m.G22
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = m.G5
	nn = m.Env.PyErr_GivenExceptionMatches(m, eM, nl)
	a = m.M
	if nn == 0 {
		md = nm
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	no = m.G5
	eN = Fn995(m, cH)
	a = m.M
	if eN == 0 {
		md = no
		goto aG
	}
	J = eN
	goto aD
ca:
	bU = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
	cI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eO {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eO + 1
co:
	eP = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < eP {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = eP + 1
cp:
	eQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eQ {
		goto aH
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eR
	if eR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	eS = bU
	eT = b + 80
	bb = cI
	eU = 1
	goto cb
cc:
	ns = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < e1 {
		e = bV
		goto n
	}
	nt = m.G5
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(nt))) = e2
	if e2 != 0 {
		e = bV
		goto n
	}
	nu = m.G5
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
	e = bV
	goto n
cj:
	ny = m.Env.PyObject_GetAttr(m, l0, e4)
	a = m.M
	al = ny
	goto ck
M:
	ah = h
	ai = eB
	aj = e
	ak = eC
	goto e
o:
	mF = cu
	mG = cv
	bP = cx
	bQ = b
	mH = h
	mI = cA
	mJ = cw
	mK = cB
	bR = cy
	mL = cz
	bS = cC
	bT = cD
	goto ch
p:
	mb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mb {
		cu = aT
		cv = aU
		cw = aV
		cx = aW
		cy = aX
		cz = aY
		cA = a0
		cB = a1
		cC = a2
		cD = a3
		goto o
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mc
	if mc != 0 {
		cu = aT
		cv = aU
		cw = aV
		cx = aW
		cy = aX
		cz = aY
		cA = a0
		cB = a1
		cC = a2
		cD = a3
		goto o
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	cu = aT
	cv = aU
	cw = aV
	cx = aW
	cy = aX
	cz = aY
	cA = a0
	cB = a1
	cC = a2
	cD = a3
	goto o
N:
	eA = 0
	aT = es
	aU = et
	aV = eu
	aW = ev
	aX = eA
	aY = ew
	aZ = ex
	a0 = ey
	a1 = ez
	a2 = eA
	a3 = eA
	goto p
h:
	er = 0
	es = er
	et = er
	eu = e
	ev = er
	ew = bL
	ex = bM
	ey = bN
	ez = bO
	goto N
aI:
	bL = cM
	bM = f
	bN = fu
	bO = 0
	goto h
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l3
	h = m.Env.PyObject_VectorcallMethod(m, nA, b+80, int32(-2147483645), int32(0))
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < e8 {
		goto aJ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = e9
	if e9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
aJ:
	fa = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fa {
		goto aK
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fb
	if fb != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aK:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fc
	if h == 0 {
		ah = 0
		ai = fc
		aj = e
		ak = e6
		goto e
	}
	nB = m.G18
	if h == nB {
		goto aL
	}
	nC = m.G17
	if h == nC {
		goto aL
	}
	nD = m.G5
	if h != nD {
		goto cq
	}
aL:
	nE = m.G18
	ff = base.B2i32(h == nE)
cr:
	if ff != 0 {
		goto cs
	}
	fg = 0
	fh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fh {
		cs = fg
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fh + 1
	cs = fg
O:
	ep = 0
	a4 = cs
	a5 = ep
	eE = e
	eF = b
	a6 = h
	a7 = ep
	a8 = e
	a9 = ep
	goto aF
cq:
	fd = 0
	fe = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if fd <= fe {
		ff = fe
		goto cr
	}
	ah = h
	ai = fd
	aj = e
	ak = 133
	goto e
q:
	l7 = c
	l8 = h
	l9 = ct
	ma = f0
	goto cm
P:
	ah = h
	ai = 0
	aj = e
	ak = 137
	goto e
cs:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cJ
	fi = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[4])))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[5])))
	nG = m.Env.PyObject_GetOptionalAttr(m, nF, fj, b+80)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bc != 0 {
		goto ct
	}
	fk = 136
	nH = m.Env.PyErr_Occurred(m)
	a = m.M
	if nH != 0 {
		eB = cJ
		eC = fk
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = fj
	nI = m.G1
	nJ = m.G11
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_Format(m, nK, nI+71259, b)
	a = m.M
	ah = h
	ai = cJ
	aj = e
	ak = fk
	goto e
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fl = b + 84
	fm = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[6])))
	cK = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[7])))
	if cK != nM {
		goto cu
	}
	fn = 24
cv:
	fo = *(*int32)(unsafe.Add(a, uint32(bX+fn)))
	if fo == 0 {
		goto aM
	}
	nP = m.T0[fo].(func(*base.Module, int32, int32, int32, int32) int32)(m, bX, fl, -2147483646, 0)
	a = m.M
	aF = nP
cw:
	fp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fp {
		goto aN
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fq
	if fq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aN:
	fr = 136
	if aF != 0 {
		goto cx
	}
	ah = h
	ai = 0
	aj = e
	ak = fr
	goto e
aM:
	nQ = m.Env.PyObject_VectorcallDict(m, bX, fl, int32(-2147483646), int32(0))
	a = m.M
	aF = nQ
	goto cw
cu:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+85)))
	if nN&8 == 0 {
		goto aM
	}
	nO = *(*int32)(unsafe.Add(a, uint32(cK)+28))
	fn = nO
	goto cv
cx:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cL
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	f = Fn982(m, nS, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cL
	fs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fs {
		goto aO
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ft
	if ft != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aO:
	if f == 0 {
		eB = cL
		eC = fr
		goto M
	}
	cM = 136
	fu = 0
	fv = m.Env.PyObject_Size(m, h)
	a = m.M
	if fv == -1 {
		goto aI
	}
	g = m.Env.PyLong_FromSsize_t(m, fv)
	a = m.M
	if g == 0 {
		goto aI
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nT = m.G10
	if fw != nT {
		goto cy
	}
	nU = m.G5
	if g == nU {
		goto cz
	}
	fx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fx) {
		goto cA
	}
	nV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fy = nV * (1 - fx&3)
	if fy != 0 {
		goto cB
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if cN < 1073741824 {
		cR = cN
		goto Q
	}
	bY = cN
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	r = f
	cS = bY
cC:
	if 1073741823 < cS {
		goto aP
	}
	fR = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fR
	if fR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aP:
	fS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fS {
		goto aQ
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fT
	if fT != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aQ:
	fU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ot = m.G26
	ou = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[9])))
	if fU != ot {
		goto cD
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cT&1 == 0 {
		goto cE
	}
	ov = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	c = ov
i:
	f0 = 136
	bd = 0
	if c == bd {
		eB = bd
		eC = f0
		goto M
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f1 {
		goto aR
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f2
	if f2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	oF = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[10])))
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(oG)+72))
	if f4 == 0 {
		goto cF
	}
	oH = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, l0, f3)
	a = m.M
	d = oH
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if d == 0 {
		ct = bd
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oJ = m.G10
	if be != oJ {
		goto cH
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oK = m.G10
	if f5 != oK {
		goto cI
	}
	sj = *(*float64)(unsafe.Add(a, uint32(c)+8))
	sk = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_gt(sj, sk) != 0 {
		u = 1
		goto a
	}
r:
	u = 0
a:
	gl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gl {
		goto aS
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gm
	if gm != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	gn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gn {
		goto aT
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gp
	if gp != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c1
	if u == c1 {
		goto cJ
	}
	gq = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[0])))
	c2 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[11])))
	pf = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, pe, c2, pf)
	a = m.M
	if bi == 0 {
		goto cK
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gr {
		L = bi
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gr + 1
	L = bi
aU:
	pj = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[12])))
	pk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(pk)+72))
	if gv == 0 {
		goto cL
	}
	pl = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, L, gu)
	a = m.M
	C = pl
cM:
	if C != 0 {
		goto cN
	}
	gw = 0
	bL = 137
	bM = L
	bN = gw
	bO = gw
	goto h
S:
	mh = h
	mi = j
	mj = e
	mk = 0
	ml = 144
	goto ce
aV:
	bL = 145
	bM = o
	bN = j
	bO = 0
	goto h
cO:
	pM = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[13])))
	pN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(pN)+72))
	if hd == 0 {
		goto cP
	}
	pO = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, l0, hc)
	a = m.M
	X = pO
cQ:
	if X != 0 {
		goto cR
	}
	b3 = 0
	aT = b3
	aU = b3
	aV = e
	aW = O
	aX = P
	aY = 147
	aZ = o
	a0 = j
	a1 = b2
	a2 = b3
	a3 = b3
	goto p
T:
	hb = 0
	es = hb
	et = hb
	eu = e
	ev = da
	ew = db
	ex = dc
	ey = dd
	ez = de
	goto N
Q:
	fQ = cR + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = fQ
	bY = fQ
	goto R
c:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	if B != 0 {
		goto cS
	}
	da = g
	db = cM
	dc = f
	dd = fu
	de = 0
	goto T
cT:
	or = m.Env.PyLong_FromSsize_t(m, fI+fF)
	a = m.M
	B = or
	goto c
cU:
	oq = m.Env.PyNumber_Add(m, f, g)
	a = m.M
	B = oq
	goto c
U:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	da = g
	db = cM
	dc = f
	dd = cQ
	de = cQ
	goto T
cy:
	n6 = m.G26
	if fw != n6 {
		goto cU
	}
	n7 = m.G5
	if g == n7 {
		goto V
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(fE) {
		goto cV
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fF = n8 * (1 - fE&3)
	if fF != 0 {
		goto cW
	}
	fG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fG {
		B = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fG + 1
	B = g
	goto c
cz:
	nY = m.G5
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(nZ)+48))
	if fz == 0 {
		goto s
	}
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	if fA == 0 {
		goto s
	}
	n0 = m.G33
	n1 = m.G5
	fB = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, f, n1)
	a = m.M
	if n0 != fB {
		B = fB
		goto c
	}
	n2 = m.G33
	fC = *(*int32)(unsafe.Add(a, uint32(n2)))
	if 1073741823 < fC {
		goto s
	}
	n3 = m.G33
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = fD
	if fD != 0 {
		goto s
	}
	n4 = m.G33
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
s:
	n5 = m.G5
	Fn1113(m, f, n5, 0)
	a = m.M
	goto U
W:
	sh = *(*float64)(unsafe.Add(a, uint32(f)+8))
	nX = m.Env.PyFloat_FromDouble(m, base.F64_add(eG, sh))
	a = m.M
	B = nX
	goto c
cA:
	nd = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(nd, float64(-1)) != 0 {
		eG = nd
		goto W
	}
	nW = m.Env.PyErr_Occurred(m)
	a = m.M
	if nW != 0 {
		goto U
	}
	eG = float64(-1)
	goto W
cB:
	eG = base.F64_convert_i32_s(fy)
	goto W
V:
	od = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(od)+48))
	if fL == 0 {
		goto t
	}
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if fM == 0 {
		goto t
	}
	oe = m.G33
	fN = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	if oe != fN {
		B = fN
		goto c
	}
	of = m.G33
	fO = *(*int32)(unsafe.Add(a, uint32(of)))
	if 1073741823 < fO {
		goto t
	}
	og = m.G33
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(og))) = fP
	if fP != 0 {
		goto t
	}
	oh = m.G33
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 43
	oi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+12))
	ok = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ol
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oj
	om = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 80
	on = m.G15
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_Format(m, oo, om+124702, b+64)
	a = m.M
	goto U
aW:
	ob = m.G26
	fJ = *(*int32)(unsafe.Add(a, uint32(ob)+48))
	if fJ == 0 {
		goto V
	}
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if fK == 0 {
		goto V
	}
	oc = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	B = oc
	goto c
cV:
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if oa&1 == 0 {
		goto aW
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if cP < 1073741824 {
		cR = cP
		goto Q
	}
	bY = cP
	goto R
cW:
	fH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fH) {
		goto aW
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fI = n9 * (1 - fH&3)
	if fI != 0 {
		goto cT
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= cO {
		bY = cO
		goto R
	}
	cR = cO
	goto Q
cS:
	os = *(*int32)(unsafe.Add(a, uint32(f)))
	r = B
	cS = os
	goto cC
cX:
	fY = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if fW != 0 {
		goto cY
	}
	fZ = fY
cZ:
	oE = m.Env.PyLong_FromLong(m, fZ+-1)
	a = m.M
	c = oE
	goto i
cD:
	oB = m.G10
	if fU != oB {
		goto c0
	}
	si = *(*float64)(unsafe.Add(a, uint32(r)+8))
	oC = m.Env.PyFloat_FromDouble(m, base.F64_add(si, float64(-1)))
	a = m.M
	c = oC
	goto i
cE:
	fW = cT & 2
	fX = int32(uint32(cT) >> 3)
	if fX == 1 {
		goto cX
	}
	if fX != 2 {
		goto c1
	}
	sl = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	sm = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	ne = sl<<30 | sm
	if fW != 0 {
		goto c2
	}
	nf = ne
c3:
	ow = m.Env.PyLong_FromLongLong(m, nf+-1)
	a = m.M
	c = ow
	goto i
c1:
	ox = m.G26
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+48))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+4))
	oA = m.T0[oz].(func(*base.Module, int32, int32) int32)(m, r, fV)
	a = m.M
	c = oA
	goto i
c2:
	nf = 0 - ne
	goto c3
c0:
	oD = m.Env.PyNumber_Subtract(m, r, fV)
	a = m.M
	c = oD
	goto i
cY:
	fZ = 0 - fY
	goto cZ
cF:
	oI = m.Env.PyObject_GetAttr(m, l0, f3)
	a = m.M
	d = oI
	goto cG
u:
	u = base.B2i32(0 < b0)
	goto a
X:
	if bh == 0 {
		u = cW
		goto a
	}
	if bf&2 != 0 {
		goto c4
	}
	gk = bh
c5:
	b0 = gk
	goto u
c6:
	pc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	pd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = pc - pd
	goto X
j:
	gj = 0
	if aG < gj {
		ct = gj
		goto q
	}
	u = aG
	goto a
g:
	K = m.Env.PyObject_RichCompare(m, c, d, int32(4))
	a = m.M
	if K == 0 {
		ct = bd
		goto q
	}
	o7 = m.G18
	if K == o7 {
		goto aX
	}
	o8 = m.G17
	if K == o8 {
		goto aX
	}
	o9 = m.G5
	if K != o9 {
		goto c7
	}
aX:
	pa = m.G18
	bZ = base.B2i32(K == pa)
c8:
	gh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gh {
		aG = bZ
		goto j
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gi
	if gi != 0 {
		aG = bZ
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	aG = bZ
	goto j
cH:
	oN = m.G26
	if be != oN {
		goto c9
	}
	if c == d {
		goto r
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oO = m.G26
	if f6 != oO {
		goto da
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bf != cU {
		goto db
	}
	bg = int32(uint32(bf) >> 3)
dc:
	cW = 0
	if bg == cW {
		u = cW
		goto a
	}
	if bg == 1 {
		goto c6
	}
	gc = bg<<2 + 8
	cX = bg
	cY = c + gc
	cZ = d + gc
dd:
	oP = *(*int32)(unsafe.Add(a, uint32(cY)))
	oQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = oP - oQ
	if uint32(cX) < 2 {
		bh = c0
		goto X
	}
	gd = -4
	if c0 == 0 {
		cX = cX + -1
		cY = cY + gd
		cZ = cZ + gd
		goto dd
	}
	bh = c0
	goto X
cI:
	oL = m.G26
	if f5 != oL {
		goto g
	}
	oM = Fn1112(m, c, d)
	a = m.M
	aG = oM
	goto j
c9:
	oT = m.G27
	if be != oT {
		goto de
	}
	if c == d {
		goto r
	}
	oU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oV = m.G27
	if oU != oV {
		goto g
	}
	ge = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if ge != -1 {
		goto df
	}
	oW = m.Env.PyErr_Occurred(m)
	a = m.M
	if oW != 0 {
		ct = bd
		goto q
	}
df:
	u = base.B2i32(0 < ge)
	goto a
da:
	oR = m.G10
	if f6 != oR {
		goto g
	}
	oS = Fn1104(m, c, d)
	a = m.M
	aG = oS
	goto j
db:
	f7 = 3
	cV = bf & f7
	f8 = cU & f7
	if !(uint32(cV) <= uint32(f8)) {
		b0 = -1
		goto u
	}
	if !(uint32(f8) <= uint32(cV)) {
		b0 = 1
		goto u
	}
	f9 = 3
	ga = int32(uint32(bf) >> (uint(f9) % 32))
	gb = (ga - int32(uint32(cU)>>(uint(f9)%32))) * (1 - cV)
	if gb != 0 {
		b0 = gb
		goto u
	}
	bg = ga
	goto dc
de:
	oX = m.G31
	if be != oX {
		goto dg
	}
	if c == d {
		goto r
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oY = m.G31
	if gf != oY {
		goto dh
	}
	oZ = Fn1116(m, c, d)
	a = m.M
	u = oZ
	goto a
dg:
	o2 = m.G32
	if be != o2 {
		goto g
	}
	if c == d {
		goto r
	}
	gg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o3 = m.G32
	if gg != o3 {
		goto di
	}
	o4 = Fn1118(m, c, d)
	a = m.M
	u = o4
	goto a
dh:
	o0 = m.G32
	if gf != o0 {
		goto g
	}
	o1 = Fn1117(m, c, d)
	a = m.M
	u = o1
	goto a
di:
	o5 = m.G31
	if gg != o5 {
		goto g
	}
	o6 = Fn1119(m, c, d)
	a = m.M
	u = o6
	goto a
c7:
	pb = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	bZ = pb
	goto c8
c4:
	gk = 0 - bh
	goto c5
cJ:
	j = m.Env.PySet_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	if j != 0 {
		goto dj
	}
	ah = h
	ai = c1
	aj = e
	ak = 143
	goto e
cK:
	gs = m.Env.PyErr_Occurred(m)
	a = m.M
	if gs == 0 {
		goto dk
	}
	pg = m.G22
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = m.Env.PyErr_GivenExceptionMatches(m, gs, ph)
	a = m.M
	if pi == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	gt = Fn995(m, c2)
	a = m.M
	if gt == 0 {
		goto P
	}
	L = gt
	goto aU
cL:
	pm = m.Env.PyObject_GetAttr(m, L, gu)
	a = m.M
	C = pm
	goto cM
cN:
	gx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gx {
		goto aY
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gy
	if gy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aY:
	pn = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[10])))
	po = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(po)+72))
	if gA == 0 {
		goto dl
	}
	pp = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, l0, gz)
	a = m.M
	aH = pp
dm:
	if aH != 0 {
		goto dn
	}
	aI = 0
	mv = aI
	mw = aI
	mx = aI
	my = h
	mz = aI
	mA = e
	mB = aI
	mC = 139
	mD = C
	mE = aI
	goto cg
dl:
	pq = m.Env.PyObject_GetAttr(m, l0, gz)
	a = m.M
	aH = pq
	goto dm
dn:
	pr = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ps = m.G12
	if pr == ps {
		goto do
	}
	gF = b + 84
	gG = -2147483646
	aJ = 0
	bj = C
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pu
	pv = Fn982(m, bj, gF, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = pv
	if aJ == 0 {
		goto Y
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gH {
		goto Y
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gI
	if gI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Y:
	gJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gJ {
		goto aZ
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gK
	if gK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aZ:
	gL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gL {
		goto a0
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gM
	if gM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a0:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b1 == 0 {
		goto P
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gN {
		goto a1
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gO
	if gO != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
a1:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c5
	gP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gP {
		cs = c5
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gP + 1
	cs = c5
	goto O
do:
	c3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < gB {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = gB + 1
dq:
	gC = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gC {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = gC + 1
dr:
	gD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gD {
		goto a2
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gE
	if gE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a2:
	gF = b + 80
	gG = 3
	aJ = c4
	bj = c3
	goto dp
dj:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gQ
	gR = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[0])))
	c6 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[15])))
	px = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, pw, c6, px)
	a = m.M
	if bk == gQ {
		goto ds
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gS {
		o = bk
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gS + 1
	o = bk
a3:
	gV = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[0])))
	c7 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[16])))
	pC = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, pB, c7, pC)
	a = m.M
	if bl == 0 {
		goto dt
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gW {
		N = bl
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gW + 1
	N = bl
a4:
	pG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	pH = m.G12
	if pG == pH {
		goto du
	}
	aK = 0
	g3 = b + 84
	bm = N
	g4 = -2147483647
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	O = Fn982(m, bm, g3, g4)
	a = m.M
	if aK == 0 {
		goto Z
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < g5 {
		goto Z
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = g6
	if g6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Z:
	g7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g7 {
		goto a5
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g8
	if g8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a5:
	b2 = 0
	if O != 0 {
		goto dw
	}
	bL = 145
	bM = o
	bN = j
	bO = b2
	goto h
ds:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto dx
	}
	py = m.G22
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.Env.PyErr_GivenExceptionMatches(m, gT, pz)
	a = m.M
	if pA == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	gU = Fn995(m, c6)
	a = m.M
	if gU == 0 {
		goto S
	}
	o = gU
	goto a3
dt:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto dy
	}
	pD = m.G22
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_GivenExceptionMatches(m, gX, pE)
	a = m.M
	if pF == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dy:
	gY = Fn995(m, c7)
	a = m.M
	if gY == 0 {
		goto aV
	}
	N = gY
	goto a4
du:
	c8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gZ {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gZ + 1
dz:
	g0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < g0 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = g0 + 1
dA:
	g1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g1 {
		goto a6
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = g2
	if g2 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a6:
	aK = c9
	g3 = b + 80
	bm = c8
	g4 = 2
	goto dv
dw:
	pI = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[17])))
	pJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(pJ)+72))
	if ha == 0 {
		goto dB
	}
	pK = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, l0, g9)
	a = m.M
	P = pK
dC:
	if P != 0 {
		goto cO
	}
	da = O
	db = 146
	dc = o
	dd = j
	de = b2
	goto T
dB:
	pL = m.Env.PyObject_GetAttr(m, l0, g9)
	a = m.M
	P = pL
	goto dC
cP:
	pP = m.Env.PyObject_GetAttr(m, l0, hc)
	a = m.M
	X = pP
	goto cQ
cR:
	pQ = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[18])))
	pR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(pR)+72))
	if hf == 0 {
		goto dD
	}
	pS = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, l0, he)
	a = m.M
	b4 = pS
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	if b4 != 0 {
		goto dF
	}
	df = 0
	aT = df
	aU = df
	aV = e
	aW = O
	aX = P
	aY = 148
	aZ = o
	a0 = j
	a1 = b2
	a2 = df
	a3 = X
	goto p
dD:
	pT = m.Env.PyObject_GetAttr(m, l0, he)
	a = m.M
	b4 = pT
	goto dE
dF:
	pU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	pV = m.G12
	if pU == pV {
		goto dG
	}
	hk = b + 80 | 4
	hl = -2147483647
	aL = o
	am = 0
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	pW = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	if bn == 0 {
		hB = O
		hC = P
		hD = aL
		hE = am
		hF = X
		goto dI
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hm {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = hm + 1
dJ:
	pX = m.Env.PyObject_Vectorcall(m, aL, hk, hl, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = pX
	if am == 0 {
		goto aa
	}
	hn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hn {
		goto aa
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ho
	if ho != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aa:
	hp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hp {
		goto a7
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hq
	if hq != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	hr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hr {
		goto a8
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hs
	if hs != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a8:
	ht = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ht {
		goto a9
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hu
	if hu != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a9:
	di = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hv = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hv {
		goto ba
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = hw
	if hw != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hx = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < hx {
		goto bb
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = hy
	if hy != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hz {
		goto bc
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hA
	if hA != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bc:
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if D != 0 {
		goto dK
	}
	bo = 0
	hB = bo
	hC = bo
	hD = bo
	hE = bo
	hF = bo
dI:
	dk = 0
	av = dk
	aw = dk
	ax = e
	ay = hB
	az = hC
	aA = 144
	aB = hD
	aC = dk
	aD = hE
	aE = hF
k:
	if aB == 0 {
		cu = av
		cv = aw
		cw = ax
		cx = ay
		cy = az
		cz = aA
		cA = j
		cB = aC
		cC = aD
		cD = aE
		goto o
	}
	aT = av
	aU = aw
	aV = ax
	aW = ay
	aX = az
	aY = aA
	aZ = aB
	a0 = j
	a1 = aC
	a2 = aD
	a3 = aE
	goto p
dG:
	dg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hg {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = hg + 1
dL:
	hh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hh {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hh + 1
dM:
	hi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hi {
		goto bd
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hj
	if hj != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bd:
	hk = b + 80
	hl = 2
	aL = dg
	am = dh
	goto dH
dK:
	hG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pY = m.G14
	if hG == pY {
		goto dN
	}
	pZ = m.G13
	if hG != pZ {
		goto dO
	}
dN:
	hH = *(*int32)(unsafe.Add(a, uint32(D)))
	if hH <= 1073741823 {
		goto dP
	}
	i = D
	b9 = 0
	bp = 0
ab:
	ca = b + 84
	dm = b + 80 | 4
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cb
	hM = cb
	k = e
	hN = cb
	hO = cb
	hP = b9
dQ:
	Y = hN
	Z = hM
	aa = hO
	ab = hP
be:
	if bp != 0 {
		goto dR
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p3 = m.G14
	hQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p2 != p3 {
		goto dS
	}
	if hQ <= ab {
		goto v
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(p4+ab<<2)))
	hR = *(*int32)(unsafe.Add(a, uint32(dn)))
	if hR < 1073741824 {
		hT = hR
		dp = dn
		goto bf
	}
	cc = dn
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cc
	p = cc
	cd = ab + 1
dT:
	if aa == 0 {
		goto ac
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hY {
		goto ac
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hZ
	if hZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	p8 = *(*int32)(unsafe.Add(a, uint32(bq)+92))
	dr = p8
dU:
	an = *(*int32)(unsafe.Add(a, uint32(dr)))
	if an == 0 {
		goto dV
	}
	p9 = m.G5
	if an != p9 {
		goto dW
	}
dV:
	h0 = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	if h0 != 0 {
		dr = h0
		goto dU
	}
	ds = 0
	ao = ds
	E = ds
	F = ds
dX:
	qb = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[20])))
	qc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(qc)+72))
	if h4 == 0 {
		goto dY
	}
	qd = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, p, h3)
	a = m.M
	v = qd
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	du = 0
	if v != 0 {
		goto d0
	}
	z = 0
	A = du
f:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cm == 0 {
		goto ad
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < k2 {
		goto ad
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = k3
	if k3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ad:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k4
	cn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cn == k4 {
		goto ae
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < k5 {
		goto ae
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = k6
	if k6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ae:
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k7
	if z == k7 {
		goto af
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < k8 {
		goto af
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = k9
	if k9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	la = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = la
	if A == la {
		goto ag
	}
	lb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lb {
		goto ag
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lc
	if lc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	ld = *(*int32)(unsafe.Add(a, uint32(bq)+88))
	rQ = m.G22
	at = 0
	co = 152
	if ld == at {
		aR = at
		aS = co
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(rQ)))
	if au == ag {
		goto ah
	}
	rR = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	le = *(*int32)(unsafe.Add(a, uint32(rR)+84))
	if le&67108864 == 0 {
		goto d1
	}
	rS = Fn1124(m, au, ag)
	a = m.M
	ef = rS
bh:
	if ef == 0 {
		aR = at
		aS = co
		goto l
	}
ah:
	cp = m.G1
	Fn992(m, cp+13197, 152, cp+4056)
	a = m.M
	Fn1105(m, bq, b+116, b+120, b+124)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[0])))
	eg = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[21])))
	r1 = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, r0, eg, r1)
	a = m.M
	if bG == 0 {
		goto d2
	}
	lj = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lj {
		I = bG
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = lj + 1
	I = bG
bi:
	lm = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[0])))
	eh = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[22])))
	r6 = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, r5, eh, r6)
	a = m.M
	if bH == 0 {
		goto d3
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ln {
		W = bH
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ln + 1
	W = bH
bj:
	sa = *(*int32)(unsafe.Add(a, uint32(W)+4))
	sb = m.G12
	if sa == sb {
		goto d4
	}
	bI = W
	lu = -2147483647
	aP = 0
	lv = ca
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	bJ = Fn982(m, bI, lv, lu)
	a = m.M
	if aP == 0 {
		goto ai
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lw {
		goto ai
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lx
	if lx != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ai:
	ly = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ly {
		goto bk
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = lz
	if lz != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bk:
	if bJ == 0 {
		goto aj
	}
	sc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	sd = m.G12
	if sc == sd {
		goto d6
	}
	aQ = 0
	bK = I
	lE = -2147483644
	lF = dm
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bJ
	lG = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = se
	sf = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sf
	cq = Fn982(m, bK, lF, lE)
	a = m.M
	if aQ == 0 {
		goto ak
	}
	lH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lH {
		goto ak
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lI
	if lI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ak:
	lJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < lJ {
		goto bl
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = lK
	if lK != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bl:
	lL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < lL {
		goto bm
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = lM
	if lM != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bm:
	if cq != 0 {
		goto d8
	}
	eo = 0
bn:
	aR = eo
	aS = 154
l:
	lU = *(*int32)(unsafe.Add(a, uint32(bq)+92))
	cr = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = ao
	if cr == 0 {
		goto al
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lV {
		goto al
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lW
	if lW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
al:
	if E == 0 {
		goto am
	}
	lX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lX {
		goto am
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lY
	if lY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	lZ = 0
	if F == lZ {
		goto an
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < l4 {
		goto an
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = l5
	if l5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	l6 = 0
	av = Y
	aw = Z
	ax = k
	ay = aR
	az = lZ
	aA = aS
	aB = i
	aC = p
	aD = l6
	aE = l6
	goto k
bo:
	if 1073741823 < dl {
		i = b6
		b9 = b7
		bp = b8
		goto ab
	}
	hL = dl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hL
	if hL != 0 {
		i = b6
		b9 = b7
		bp = b8
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	i = b6
	b9 = b7
	bp = b8
	goto ab
dO:
	b5 = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if b5 == 0 {
		goto S
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(p0)+112))
	if hK != 0 {
		goto d9
	}
	bL = 144
	bM = b5
	bN = j
	bO = 0
	goto h
dP:
	hI = hH + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = hI
	hJ = 0
	dl = hI
	b6 = D
	b7 = hJ
	b8 = hJ
	goto bo
d9:
	p1 = *(*int32)(unsafe.Add(a, uint32(D)))
	dl = p1
	b6 = b5
	b7 = -1
	b8 = hK
	goto bo
ea:
	aR = I
	aS = 158
	goto l
v:
	hV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hV {
		goto bp
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hW
	if hW != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bp:
	hX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hX {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hX + 1
eb:
	a4 = Y
	a5 = Z
	eE = k
	eF = b
	a6 = h
	a7 = j
	a8 = k
	a9 = aa
	goto aF
dR:
	dq = m.T0[bp].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dq
	if dq != 0 {
		p = dq
		cd = ab
		goto dT
	}
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto v
	}
	p5 = m.G25
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = Fn1014(m, hU, p6)
	a = m.M
	if p7 != 0 {
		goto ec
	}
	es = Y
	et = Z
	eu = k
	ev = 0
	ew = 144
	ex = i
	ey = j
	ez = aa
	goto N
bf:
	*(*int32)(unsafe.Add(a, uint32(dp))) = hT + 1
	cc = dp
	goto bg
dS:
	if hQ <= ab {
		goto v
	}
	do = *(*int32)(unsafe.Add(a, uint32(i+16+ab<<2)))
	hS = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < hS {
		cc = do
		goto bg
	}
	hT = hS
	dp = do
	goto bf
ec:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
dW:
	h1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < h1 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = h1 + 1
ed:
	dt = *(*int32)(unsafe.Add(a, uint32(an)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < h2 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = h2 + 1
ee:
	qa = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	ao = an
	E = dt
	F = qa
	goto dX
dY:
	qe = m.Env.PyObject_GetAttr(m, p, h3)
	a = m.M
	v = qe
	goto dZ
d0:
	qf = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[25])))
	qg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(qg)+64))
	if h6 == 0 {
		goto ef
	}
	qh = m.G1
	qi = m.Env.Py_EnterRecursiveCall(m, qh+12755)
	a = m.M
	if qi != 0 {
		goto ao
	}
	h7 = 0
	dv = m.T0[h6].(func(*base.Module, int32, int32, int32) int32)(m, v, h5, h7)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dv == h7 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dv
	l = dv
eh:
	ia = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ia {
		goto bq
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ib
	if ib != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ic = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qn = m.G13
	if ic == qn {
		goto ei
	}
	qo = m.G14
	if ic != qo {
		goto ej
	}
	id = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if id != 2 {
		br = id
		goto br
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ig {
		ih = ie
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ig + 1
	qp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ih = qp
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ce
	dx = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ii {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = ii + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
	dB = ce
bs:
	io = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < io {
		goto bt
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ip
	if ip != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	w = dB
ap:
	if Z == 0 {
		goto aq
	}
	iC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iC {
		goto aq
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iD
	if iD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aq:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iE
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Y == iE {
		goto ar
	}
	iF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iF {
		goto ar
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iG
	if iG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	if E == 0 {
		goto as
	}
	iH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iH {
		goto as
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iI
	if iI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	if ao == 0 {
		goto at
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iJ {
		goto at
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iK
	if iK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
at:
	if F == 0 {
		goto au
	}
	iL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iL {
		goto au
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iM
	if iM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	iN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iN {
		aM = w
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = iN + 1
	qE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aM = qE
em:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	iO = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qF
	qG = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[27])))
	iP = 0
	R = m.Env.PyObject_VectorcallMethod(m, qG, b+80, int32(-2147483646), iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	if aM == iP {
		goto av
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iQ {
		goto av
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iR
	if iR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
av:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iS
	if R != 0 {
		goto en
	}
	dE = 0
	av = t
	aw = w
	ax = k
	ay = dE
	az = iS
	aA = 163
	aB = i
	aC = p
	aD = dE
	aE = dE
	goto k
ej:
	iq = 0
	s = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if s == iq {
		z = iq
		A = du
		goto f
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ir {
		goto bu
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = is
	if is != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bu:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dC
	qx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(qx)+112))
	Q = m.T0[dD].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	if Q == dC {
		iu = dC
		goto eo
	}
	it = m.T0[dD].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = it
	if it != 0 {
		goto ep
	}
	iu = 1
eo:
	iv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iv {
		goto bv
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iw
	if iw != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bv:
	ix = 0
	qy = Fn1120(m)
	a = m.M
	if qy != 0 {
		z = Q
		A = ix
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iu
	iy = m.G1
	if Q != 0 {
		goto eq
	}
	iz = 27538
er:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iy + iz
	qz = m.G9
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	qB = m.Env.PyErr_Format(m, qA, iy+52812, b+48)
	a = m.M
	z = Q
	A = ix
	goto f
es:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bs
	im = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < im {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = im + 1
et:
	dA = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dA
	in = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < in {
		dB = bs
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = in + 1
	dB = bs
	goto bs
aw:
	z = dz
	A = 0
	goto f
ef:
	h9 = 0
	dw = m.Env.PyObject_Call(m, v, h5, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dw
	if dw == h9 {
		dz = v
		goto aw
	}
	l = dw
	goto eh
ao:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h8
	z = v
	A = h8
	goto f
eg:
	qj = m.Env.PyErr_Occurred(m)
	a = m.M
	if qj != 0 {
		goto ao
	}
	qk = m.G1
	ql = m.G20
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	m.Env.PyErr_SetString(m, qm, qk+51292)
	a = m.M
	goto ao
br:
	if br < 3 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	qq = m.G1
	qr = m.G9
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = m.Env.PyErr_Format(m, qs, qq+124482, b+16)
	a = m.M
	z = 0
	A = du
	goto f
ei:
	ij = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ij == 2 {
		goto es
	}
	br = ij
	goto br
eu:
	dy = 0
	if br < dy {
		dz = dy
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br
	ik = m.G1
	if br == 1 {
		goto ev
	}
	il = 27538
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ik + il
	qu = m.G9
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	qw = m.Env.PyErr_Format(m, qv, ik+52812, b+32)
	a = m.M
	dz = dy
	goto aw
ev:
	il = 124857
	goto ew
ep:
	qC = m.T0[dD].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	qD = Fn1121(m, qC)
	a = m.M
	if 0 <= qD {
		goto ex
	}
	z = Q
	A = s
	goto f
eq:
	iz = 124857
	goto er
ex:
	iA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iA {
		w = Q
		goto ap
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iB
	if iB != 0 {
		w = Q
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	w = Q
	goto ap
en:
	iT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iT {
		goto bw
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iU
	if iU != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	iV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iV {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = iV + 1
ey:
	iW = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qH
	qI = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	x = m.Env.PyObject_VectorcallMethod(m, qI, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	iX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iX {
		goto bx
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iY
	if iY != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bx:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dF
	if x == 0 {
		dG = 0
		av = t
		aw = R
		ax = k
		ay = dG
		az = dF
		aA = 164
		aB = i
		aC = p
		aD = dG
		aE = dG
		goto k
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iZ {
		goto by
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = i0
	if i0 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
by:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dH
	i1 = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[0])))
	dI = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[28])))
	qK = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, qJ, dI, qK)
	a = m.M
	if bt == dH {
		goto ez
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < i2 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = i2 + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	ac = bt
eB:
	qO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	qP = m.G12
	if qO == qP {
		goto eC
	}
	i9 = -2147483646
	bu = ac
	aN = 0
	ja = ca
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	G = Fn982(m, bu, ja, i9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	if aN == 0 {
		goto ax
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jb {
		goto ax
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jc
	if jc != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	jd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jd {
		goto bz
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = je
	if je != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bz:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	jf = 166
	if G == ad {
		U = ad
		V = jf
		goto d
	}
	qQ = m.G18
	if G == qQ {
		goto bA
	}
	qR = m.G17
	if G == qR {
		goto bA
	}
	qS = m.G5
	if G != qS {
		goto eE
	}
bA:
	qT = m.G18
	ji = base.B2i32(G == qT)
eF:
	jj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jj {
		goto bB
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jk
	if jk != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if ji != 0 {
		goto eG
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[21])))
	S = Fn981(m, qV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	if S == ch {
		kY = ch
		goto bC
	}
	jl = 171
	qW = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[22])))
	ae = Fn981(m, qX)
	a = m.M
	if ae == 0 {
		U = ch
		V = jl
		goto d
	}
	qY = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	qZ = m.G12
	if qY == qZ {
		goto eH
	}
	bv = ae
	jq = -2147483647
	dM = 0
	jr = ca
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dM
	bw = Fn982(m, bv, jr, jq)
	a = m.M
	Fn967(m, dM)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < js {
		goto bD
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jt
	if jt != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bD:
	if bw != 0 {
		goto eJ
	}
	U = 0
	V = jl
d:
	kZ = U
	k0 = V
	k1 = 0
eK:
	d8 = kZ
	d9 = k0
	ea = k1
	eb = 0
bE:
	av = x
	aw = R
	ax = k
	ay = 0
	az = d8
	aA = d9
	aB = i
	aC = p
	aD = ea
	aE = eb
	goto k
ez:
	i3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i3 == 0 {
		goto bF
	}
	qL = m.G22
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = m.Env.PyErr_GivenExceptionMatches(m, i3, qM)
	a = m.M
	if qN != 0 {
		goto eL
	}
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i4
	U = i4
	V = 166
	goto d
bF:
	dJ = Fn995(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dJ
	if dJ != 0 {
		ac = dJ
		goto eB
	}
	U = dF
	V = 166
	goto d
eL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bF
eC:
	cf = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < i5 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = i5 + 1
eM:
	i6 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < i6 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = i6 + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cg
	i7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < i7 {
		goto bG
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = i8
	if i8 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bG:
	i9 = 3
	bu = cg
	aN = cf
	ja = b + 80
	goto eD
bC:
	U = kY
	V = 167
	goto d
w:
	j4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < j4 {
		goto bH
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = j5
	if j5 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	j6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < j6 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = j6 + 1
eO:
	j7 = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	bB = m.Env.PyObject_VectorcallMethod(m, rz, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bB
	j8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < j8 {
		goto bI
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = j9
	if j9 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ka = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ka {
		goto bJ
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kb
	if kb != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bJ:
	if bB == 0 {
		U = ad
		V = ap
		goto d
	}
	kc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kc {
		goto bK
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kd
	if kd != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bK:
	ke = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ke
	kf = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[0])))
	d0 = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[30])))
	rB = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, rA, d0, rB)
	a = m.M
	if ck == ke {
		goto eP
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kg {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = kg + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ck
eR:
	kl = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[0])))
	d1 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[31])))
	rG = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, rF, d1, rG)
	a = m.M
	if bC == 0 {
		goto eS
	}
	km = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < km {
		T = bC
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = km + 1
	T = bC
bL:
	rK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	rL = m.G12
	if rK == rL {
		goto eT
	}
	kt = -2147483647
	aO = 0
	bD = T
	ku = ca
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	rM = Fn982(m, bD, ku, kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = rM
	if aO == 0 {
		goto ay
	}
	kv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kv {
		goto ay
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = kw
	if kw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ay:
	kx = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kx {
		goto bM
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ky
	if ky != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bM:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bE != 0 {
		goto eV
	}
	d6 = 0
	d7 = 180
bN:
	kT = 0
	kU = d6
	kV = d7
	kW = kT
	kX = kT
eW:
	av = bB
	aw = R
	ax = k
	ay = 0
	az = kU
	aA = kV
	aB = i
	aC = p
	aD = kW
	aE = kX
	goto k
b:
	if y == 0 {
		U = ad
		V = ap
		goto d
	}
	q = y
	goto w
m:
	rx = Fn1123(m, n, 0)
	a = m.M
	y = rx
	goto b
eX:
	rt = *(*int32)(unsafe.Add(a, uint32(af)+84))
	jX = rt & 96
	if jX == 32 {
		goto az
	}
	jY = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if jY == 0 {
		goto az
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	if jZ == 0 {
		goto az
	}
	ru = Fn1122(m, n, jZ, 0)
	a = m.M
	y = ru
	goto b
eY:
	dZ = m.T0[rs].(func(*base.Module, int32, int32) int32)(m, n, bA)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < jV {
		y = dZ
		goto b
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = jW
	if jW != 0 {
		y = dZ
		goto b
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	y = dZ
	goto b
aA:
	kZ = 0
	k0 = dX
	k1 = dY
	goto eK
eE:
	jg = 0
	jh = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if jh < jg {
		dX = jf
		dY = jg
		goto aA
	}
	ji = jh
	goto eF
eG:
	q4 = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[20])))
	q5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(q5)+72))
	if jI == 0 {
		goto eZ
	}
	q6 = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, x, jH)
	a = m.M
	H = q6
e0:
	ap = 176
	if H == 0 {
		U = ad
		V = ap
		goto d
	}
	q8 = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[32])))
	q9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(q9)+64))
	if jK == 0 {
		goto e1
	}
	ra = m.G1
	rb = m.Env.Py_EnterRecursiveCall(m, ra+12755)
	a = m.M
	if rb != 0 {
		goto aB
	}
	jL = 0
	dP = m.T0[jK].(func(*base.Module, int32, int32, int32) int32)(m, H, jJ, jL)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dP == jL {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dP
	n = dP
e3:
	jN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jN {
		goto bO
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jO
	if jO != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bO:
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	rg = m.G14
	if af != rg {
		goto e4
	}
	rh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if rh == 0 {
		goto m
	}
	ri = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(ri)))
	jP = *(*int32)(unsafe.Add(a, uint32(dS)))
	if jP < 1073741824 {
		dU = dS
		jR = jP
		goto bP
	}
	q = dS
	goto w
eH:
	dK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	jm = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < jm {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = jm + 1
e5:
	jn = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jn {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jn + 1
e6:
	jo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jo {
		goto bQ
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jp
	if jp != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bQ:
	bv = dK
	jq = 2
	dM = dL
	jr = b + 80
	goto eI
eJ:
	q0 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	q1 = m.G12
	if q0 == q1 {
		goto e7
	}
	jy = -2147483644
	bx = S
	dN = 0
	jz = dm
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dN
	jA = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q2
	q3 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	by = Fn982(m, bx, jz, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = by
	Fn967(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	jB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jB {
		goto bR
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = jC
	if jC != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bR:
	jD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jD {
		goto bS
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jE
	if jE != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bS:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dO
	if by == dO {
		kY = dO
		goto bC
	}
	jF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jF {
		goto bT
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jG
	if jG != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Y = x
	Z = R
	aa = p
	ab = cd
	goto be
e7:
	ci = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ju {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ju + 1
e9:
	jv = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jv {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = jv + 1
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cj
	jw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jw {
		goto bU
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jx
	if jx != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bU:
	jy = 5
	bx = cj
	dN = ci
	jz = b + 80
	goto e8
eZ:
	q7 = m.Env.PyObject_GetAttr(m, x, jH)
	a = m.M
	H = q7
	goto e0
e1:
	jM = 0
	dR = m.Env.PyObject_Call(m, H, jJ, jM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dR
	if dR != 0 {
		n = dR
		goto e3
	}
	d8 = 0
	d9 = ap
	ea = jM
	eb = H
	goto bE
aB:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dQ
	d8 = dQ
	d9 = ap
	ea = dQ
	eb = H
	goto bE
e2:
	rc = m.Env.PyErr_Occurred(m)
	a = m.M
	if rc != 0 {
		goto aB
	}
	rd = m.G1
	re = m.G20
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	m.Env.PyErr_SetString(m, rf, rd+51292)
	a = m.M
	goto aB
fb:
	rl = m.G16
	if af != rl {
		goto fc
	}
	rm = m.G16
	rn = *(*int32)(unsafe.Add(a, uint32(rm)+56))
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+4))
	dV = 0
	bz = m.Env.PyLong_FromSsize_t(m, dV)
	a = m.M
	if bz == dV {
		dX = ap
		dY = dV
		goto aA
	}
	dW = m.T0[ro].(func(*base.Module, int32, int32) int32)(m, n, bz)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jS {
		y = dW
		goto b
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jT
	if jT != 0 {
		y = dW
		goto b
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	y = dW
	goto b
bP:
	*(*int32)(unsafe.Add(a, uint32(dU))) = jR + 1
	q = dU
	goto w
e4:
	rj = m.G13
	if af != rj {
		goto fb
	}
	rk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if rk == 0 {
		goto m
	}
	dT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	jQ = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741824 <= jQ {
		q = dT
		goto w
	}
	dU = dT
	jR = jQ
	goto bP
fc:
	rp = m.G35
	if af != rp {
		goto eX
	}
	rq = m.G35
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+56))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+4))
	jU = 0
	bA = m.Env.PyLong_FromSsize_t(m, jU)
	a = m.M
	if bA != 0 {
		goto eY
	}
	dX = ap
	dY = jU
	goto aA
az:
	j0 = *(*int32)(unsafe.Add(a, uint32(af)+52))
	if j0 == 0 {
		goto fd
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+12))
	if j1 != 0 {
		rv = m.T0[j1].(func(*base.Module, int32, int32) int32)(m, n, 0)
		a = m.M
		y = rv
		goto b
	}
fd:
	if jX != 32 {
		goto m
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if j2 == 0 {
		goto m
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+4))
	if j3 == 0 {
		goto m
	}
	rw = Fn1122(m, n, j3, 0)
	a = m.M
	y = rw
	goto b
eP:
	kh = m.Env.PyErr_Occurred(m)
	a = m.M
	if kh == 0 {
		goto bV
	}
	rC = m.G22
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = m.Env.PyErr_GivenExceptionMatches(m, kh, rD)
	a = m.M
	if rE != 0 {
		goto fe
	}
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ki
	kk = ki
ff:
	d6 = kk
	d7 = 178
	goto bN
bV:
	kj = Fn995(m, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kj
	if kj != 0 {
		goto eR
	}
	kk = ad
	goto ff
fe:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bV
bW:
	d6 = ad
	d7 = 180
	goto bN
eS:
	kn = m.Env.PyErr_Occurred(m)
	a = m.M
	if kn == 0 {
		goto fg
	}
	rH = m.G22
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	rJ = m.Env.PyErr_GivenExceptionMatches(m, kn, rI)
	a = m.M
	if rJ == 0 {
		goto bW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fg:
	ko = Fn995(m, d1)
	a = m.M
	if ko == 0 {
		goto bW
	}
	T = ko
	goto bL
eT:
	d2 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	kp = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < kp {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = kp + 1
fh:
	kq = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < kq {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = kq + 1
fi:
	kr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kr {
		goto bX
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ks
	if ks != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bX:
	kt = 2
	aO = d3
	bD = d2
	ku = b + 80
	goto eU
eV:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	rN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	rO = m.G12
	if rN == rO {
		goto fj
	}
	kD = -2147483646
	bF = aq
	kE = dm
	ar = 0
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	rP = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[35])))
	if as == 0 {
		kP = ar
		goto fl
	}
	kF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kF {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = kF + 1
fm:
	d5 = m.Env.PyObject_Vectorcall(m, bF, kE, kD, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d5
	if ar == 0 {
		goto aC
	}
	kG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kG {
		goto aC
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kH
	if kH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aC:
	kI = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < kI {
		goto bY
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = kJ
	if kJ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	kK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kK {
		goto bZ
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kL
	if kL != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bZ:
	kM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < kM {
		goto b0
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = kN
	if kN != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
b0:
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kO
	if d5 != 0 {
		goto fn
	}
	kP = kO
fl:
	kQ = 0
	kU = kQ
	kV = 178
	kW = kQ
	kX = kP
	goto eW
fj:
	cl = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < kz {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = kz + 1
fo:
	kA = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kA {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = kA + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	kB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kB {
		goto b1
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kC
	if kC != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
b1:
	kD = 3
	bF = cl
	kE = b + 80
	ar = d4
	goto fk
fn:
	kR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kR {
		goto b2
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kS
	if kS != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hM = R
	k = d5
	hN = bB
	hO = p
	hP = cd
	goto dQ
d1:
	rT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+84))
	if -1 < rU {
		goto x
	}
	if -1 < le {
		goto x
	}
	rV = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if rV&1073741824 == 0 {
		goto x
	}
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if rW&64 == 0 {
		goto x
	}
	ec = *(*int32)(unsafe.Add(a, uint32(au)+172))
	if ec == 0 {
		goto fq
	}
	lf = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	if lf < 1 {
		aR = at
		aS = co
		goto l
	}
	ed = ec + 16
	lg = lf
fr:
	rX = *(*int32)(unsafe.Add(a, uint32(ed)))
	if rX == ag {
		goto ah
	}
	lh = lg + -1
	if lh == 0 {
		aR = at
		aS = co
		goto l
	}
	ed = ed + 4
	lg = lh
	goto fr
x:
	rZ = m.Env.PyErr_GivenExceptionMatches(m, au, ag)
	a = m.M
	ef = rZ
	goto bh
fq:
	ee = au
fs:
	if ee == 0 {
		goto ft
	}
	li = *(*int32)(unsafe.Add(a, uint32(ee)+128))
	if li != ag {
		ee = li
		goto fs
	}
	goto ah
ft:
	rY = m.G24
	ef = base.B2i32(ag == rY)
	goto bh
d2:
	lk = m.Env.PyErr_Occurred(m)
	a = m.M
	if lk == 0 {
		goto fu
	}
	r2 = m.G22
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_GivenExceptionMatches(m, lk, r3)
	a = m.M
	if r4 == 0 {
		eo = at
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fu:
	ll = Fn995(m, eg)
	a = m.M
	if ll == 0 {
		eo = at
		goto bn
	}
	I = ll
	goto bi
aj:
	goto ea
d3:
	lo = m.Env.PyErr_Occurred(m)
	a = m.M
	if lo == 0 {
		goto fv
	}
	r7 = m.G22
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	r9 = m.Env.PyErr_GivenExceptionMatches(m, lo, r8)
	a = m.M
	if r9 == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fv:
	lp = Fn995(m, eh)
	a = m.M
	if lp == 0 {
		goto aj
	}
	W = lp
	goto bj
d4:
	ei = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(W)+12))
	lq = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < lq {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = lq + 1
fw:
	lr = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < lr {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = lr + 1
fx:
	ls = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ls {
		goto b3
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lt
	if lt != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
b3:
	bI = ei
	lu = 2
	aP = ej
	lv = b + 80
	goto d5
d6:
	ek = *(*int32)(unsafe.Add(a, uint32(I)+8))
	el = *(*int32)(unsafe.Add(a, uint32(I)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < lA {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = lA + 1
fy:
	lB = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < lB {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = lB + 1
fz:
	lC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lC {
		goto b4
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lD
	if lD != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
b4:
	aQ = el
	bK = ek
	lE = 5
	lF = b + 80
	goto d7
d8:
	lN = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < lN {
		goto b5
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = lO
	if lO != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
b5:
	em = *(*int32)(unsafe.Add(a, uint32(b)+116))
	lP = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < lP {
		goto b6
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = lQ
	if lQ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(b)+120))
	lR = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < lR {
		goto b7
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = lS
	if lS != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
b7:
	lT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lT
	sg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn967(m, sg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lT
	Fn1125(m, bq, E, ao, F)
	a = m.M
	aa = p
	ab = cd
	goto be
}
func Fn6355(m *base.Module, l0 int32) int32 {
	a := m.M
	var lr, b, ls, dV, lt, lu, lv, dW, dX, cv, cR, dY, dZ, d0, d1, d2 int32
	var d3, cS, lw, lx, ly, lz, cT, d4, cU, d5, lA, d6, cV, lB, d7, lC int32
	var d8, d9, ea, eb, ec, ed, ee, cW, P, bP, ef, eg, cX, lD, lE, a9 int32
	var cw, aO, lF, lG, eh, ei, lH, ej, ek, cY, bQ, lI, lJ, cZ, cx, c0 int32
	var c1, cy, cz, c2, c3, cA, c4, lK, el, em, cB, lL, cC, en, eo, lM int32
	var ep, eq, c5, cD, er, es, et, c6, c7, eu, ev, ew, ex, ey, c8, ez int32
	var eA, lN, lO, lP, eB, lQ, eC, lR, eD, bR, eE, eF, eG, eH, lS, lT int32
	var eI, lU, lV, lW, lX, lY, c9, lZ, l1, l2, l3, da, l4, l5, eJ, l6 int32
	var l7, ap, db, l8, l9, ma, mb, mc, md, me, mf, C, mg, cE, mh, mi int32
	var mj, eK, mk, dc, Q, dd, eL, eM, ba, eN, bb, eO, ml, mm, mn, eP int32
	var eQ, bc, eR, mo, mp, mq, eS, eT, bd, eU, mr, ms, mt, eV, eW, eX int32
	var eY, aP, mu, mv, mw, mx, my, mz, mA, eZ, be, bf, mB, mC, mD, mE int32
	var mF, mG, de, e0, bg, mH, mI, mJ, e1, e2, e3, e4, e5, df, mK, dg int32
	var mL, R, dh, e6, e7, bh, e8, bi, e9, mM, mN, mO, fa, fb, bj, fc int32
	var mP, mQ, mR, fd, fe, bk, ff, mS, mT, mU, fg, fh, fi, fj, di, mV int32
	var fk, mW, ah, fl, fm, cF, fn, bl, fo, mX, mY, mZ, fp, fq, bm, fr int32
	var m0, m1, m2, fs, ft, fu, fv, dj, m3, m4, m5, aQ, fw, m6, fx, bn int32
	var fy, m7, m8, m9, fz, fA, fB, fC, na, nb, ai, nc, nd, ne, nf, fD int32
	var fE, dk, fF, fG, fH, fI, dl, ng, nh, ni, aR, fJ, nj, fK, bo, fL int32
	var nk, nl, nm, fM, fN, fO, fP, dm, nn, no, np, aS, fQ, nq, fR, bp int32
	var fS, nr, ns, nt, fT, fU, fV, fW, dn, nu, nv, nw, aT, fX, nx, fY int32
	var bq, fZ, ny, nz, nA, f0, f1, f2, f3, nB, nC, aj, cG, nD, nE, aU int32
	var nF, nG, br, f4, aV, f5, f6, f7, f8, nH, nI, bs, f9, ga, bt, gb int32
	var gc, gd, ge, do, gf, nJ, aW, gg, bu, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, gs, nK, nL, nM, dp, gt, gu, gv, nN, nO, bS, nP, nQ int32
	var bv, gw, gx, gy, gz, nR, nS, nT, dq, gA, gB, nU, nV, bw, dr, nW int32
	var gC, nX, aX, gD, bx, gE, gF, gG, gH, gI, gJ, gK, gL, gM, cH, gN int32
	var nY, nZ, n0, ds, gO, gP, n1, n2, aY, gQ, n3, n4, by, bz, gR, gS int32
	var gT, gU, D, gV, gW, gX, gY, z, gZ, g0, g1, bT, G, g2, g3, g4 int32
	var n5, A, g5, n6, n7, g6, g7, V, g8, g9, n8, n9, oa, ob, W, ha int32
	var hb, oc, od, oe, hc, hd, of, og, oh, he, bU, oi, oj, ok, ol, ak int32
	var om, hf, hg, hh, hi, hj, hk, on, oo, op, hl, oq, or, hm, hn, ho int32
	var hp, os, ot, aZ, ou, hq, hr, ov, ow, ox, hs, ht, hu, hv, hw, hx int32
	var hy, hz, oy, oz, aD, cI, dt, oA, oB, bA, oC, bB, hA, hB, bC, hC int32
	var hD, hE, hF, hG, hH, hI, E, hJ, hK, hL, e, hM, hN, hO, p, hP int32
	var du, hQ, oD, oE, c, hR, oF, oG, hS, hT, oH, oI, hU, hV, hW, oJ int32
	var oK, hX, dv, aE, J, hY, oL, oM, oN, oO, H, hZ, h0, oP, oQ, oR int32
	var h1, h2, oS, oT, oU, h3, h4, oV, oW, oX, h5, h6, oY, oZ, o0, h7 int32
	var bV, o1, o2, o3, o4, al, o5, h8, h9, ia, ib, ic, id, o6, o7, o8 int32
	var ie, o9, pa, ig, ih, ii, ij, bW, Y, ik, il, pb, pc, pd, im, in int32
	var pe, pf, pg, dw, bX, ph, pi, pj, pk, aq, pl, bY, pm, pn, po, io int32
	var pp, pq, ip, iq, ir, is, cJ, ar, it, iu, pr, ps, pt, iv, bZ, pu int32
	var pv, pw, px, as, py, b0, pz, pA, pB, iw, pC, pD, ix, iy, iz, iA int32
	var cK, at, iB, iC, pE, pF, pG, dx, b1, pH, pI, pJ, pK, au, pL, b2 int32
	var pM, pN, pO, iD, pP, pQ, iE, iF, iG, iH, cL, av, iI, iJ, pR, pS int32
	var pT, iK, b3, pU, pV, pW, pX, aw, pY, b4, pZ, p0, p1, iL, p2, p3 int32
	var iM, iN, iO, iP, cM, ax, iQ, iR, p4, p5, p6, dy, b5, p7, p8, p9 int32
	var qa, ay, qb, b6, qc, qd, qe, iS, qf, qg, iT, iU, iV, iW, qh, qi int32
	var a0, iX, qj, iY, iZ, qk, ql, qm, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var qn, qo, a1, dz, i8, qp, qq, bD, bE, i9, ja, jb, jc, F, jd, je int32
	var jf, x, jg, jh, ji, y, jj, dA, jk, qr, qs, f, jl, qt, qu, jm int32
	var jn, qv, qw, jo, jp, jq, qx, qy, jr, dB, am, I, dC, qz, qA, qB int32
	var qC, B, js, jt, qD, qE, qF, ju, jv, qG, qH, qI, jw, jx, qJ, qK int32
	var qL, jy, jz, qM, qN, qO, jA, jB, qP, qQ, qR, dD, b7, qS, qT, qU int32
	var qV, an, qW, jC, jD, jE, jF, jG, jH, qX, qY, qZ, jI, q0, q1, jJ int32
	var jK, jL, jM, b8, Z, jN, jO, q2, q3, q4, jP, jQ, q5, q6, q7, jR int32
	var b9, q8, q9, ra, rb, az, rc, ca, rd, re, rf, jS, rg, rh, jT, jU int32
	var jV, jW, a2, S, dE, jX, ri, rj, rk, X, jY, jZ, rl, rm, rn, j0 int32
	var j1, ro, rp, rq, j2, cb, rr, rs, rt, ru, ao, rv, j3, j4, j5, j6 int32
	var j7, j8, rw, rx, ry, j9, rz, rA, ka, kb, kc, kd, rB, rC, a3, rD int32
	var ke, kf, rE, rF, rG, kg, kh, ki, kj, kk, kl, km, kn, aa, ko, dF int32
	var kp, rH, rI, rJ, kq, kr, rK, rL, rM, dG, cc, rN, rO, rP, rQ, aF int32
	var rR, cd, ks, rS, rT, rU, kt, ku, T, cN, kv, rV, rW, rX, kw, rY int32
	var rZ, r0, kx, r1, r2, r3, ce, r4, ky, r5, r6, r7, aA, r8, r9, dH int32
	var kz, cf, kA, kB, sa, sb, sc, dI, kC, kD, U, kE, cO, kF, sd, se int32
	var sf, kG, kH, sg, sh, si, kI, kJ, sj, sk, sl, dJ, cg, sm, sn, so int32
	var sp, aB, sq, sr, dK, kK, ch, kL, ss, st, su, kM, kN, bF, kO, sv int32
	var sw, sx, kP, kQ, K, L, N, O, ci, cj, ck, cl, cm, kR, kS, kT int32
	var dL, dM, dN, dO, bG, bH, bI, bJ, kU, kV, kW, kX, kY, kZ, k0, k1 int32
	var k2, k3, k4, aG, aH, aI, dP, ab, ac, cP, r, s, t, u, v, w int32
	var i, j, q, k, l, n, o, k5, k6, k7, k8, bK, bL, bM, bN, bO int32
	var aJ, aK, aL, aM, aN, k9, la, cn, co, cp, cq, a4, a5, a6, a7, lb int32
	var lc, cr, cs, ct, cu, a8, ld, le, ad, ae, af, ag, lf, lg, lh, sy int32
	var sz, sA, dQ, dR, li, lj, lk, ll, d, g, h, sB, lm, sC, sD, dS int32
	var ln, cQ, sE, lo, lp, sF, sG, sH, sI, aC, sJ, sK, lq, dT, dU int32
	var sL, sM int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lA, om, ou, o5, pl, py, pL, pY, qb, qj, qW, rc, rv, rD, rR, r8
	_ = sq
	lr = m.G0
	b = lr - 256
	m.G0 = b
	ls = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[36])))
	if dV == 0 {
		goto bn
	}
	if dV != l0 {
		goto bo
	}
	dT = 0
	dU = b
C:
	m.G0 = dU + 256
	return dT
bn:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dW {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dW + 1
bp:
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[36]))) = l0
	cv = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[37]))) = cv
	cR = 0
	if cv != 0 {
		goto bq
	}
	d = b
	g = cR
	h = 1
a:
	sB = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[36])))
	if lm == 0 {
		goto br
	}
	sC = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[37])))
	if g^1|base.B2i32(sD == 0) != 0 {
		cQ = lm
		goto bs
	}
	dS = m.G1
	Fn6377(m, dS+41164, h, dS+2793)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[36])))
	if ln == 0 {
		aC = d
		goto h
	}
	cQ = ln
bs:
	sE = m.G1
	*(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[36]))) = 0
	lo = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lo {
		aC = d
		goto h
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lp
	if lp != 0 {
		aC = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	aC = d
h:
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[36])))
	if sK != 0 {
		goto bt
	}
	lq = -1
bu:
	dT = lq
	dU = aC
	goto C
bo:
	lt = m.G1
	lu = m.G6
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	m.Env.PyErr_SetString(m, lv, lt+121426)
	a = m.M
	dT = -1
	dU = b
	goto C
bq:
	dY = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dY {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dY + 1
bv:
	dZ = m.G1
	d0 = m.Env.PyImport_AddModuleRef(m, dZ+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[38]))) = d0
	if d0 == 0 {
		d = b
		g = cR
		h = 1
		goto a
	}
	d1 = m.G1
	d2 = m.Env.PyImport_AddModuleRef(m, d1+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[39]))) = d2
	if d2 == 0 {
		d = b
		g = cR
		h = 1
		goto a
	}
	d3 = 0
	cS = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[36])))
	lx = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[38])))
	ly = m.Env.PyObject_SetAttrString(m, lw, cS+95542, lx)
	a = m.M
	if !(d3 <= ly) {
		d = b
		g = d3
		h = 1
		goto a
	}
	lz = m.G7
	cT = *(*int32)(unsafe.Add(a, uint32(lz)))
	if cT&-65536 == 51314688 {
		goto bw
	}
	d4 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cT) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cT)>>(uint(d4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cU + 41169
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cU + 54148
	d5 = b + 48
	lA = m.Env.PyOS_snprintf(m, d5, int32(200), cU+72410, b+d4)
	a = m.M
	d6 = 1
	cV = 0
	lB = m.Env.PyErr_WarnEx(m, cV, d5, d6)
	a = m.M
	if lB < cV {
		d = b
		g = cV
		h = d6
		goto a
	}
bw:
	d7 = 0
	lC = m.G1
	d8 = m.Env.PyTuple_New(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[40]))) = d8
	if d8 == 0 {
		d = b
		g = d7
		h = 1
		goto a
	}
	d9 = 0
	ea = m.G1
	eb = m.Env.PyBytes_FromStringAndSize(m, ea+124857, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[41]))) = eb
	if eb == 0 {
		d = b
		g = d9
		h = 1
		goto a
	}
	ec = 0
	ed = m.G1
	ee = m.Env.PyUnicode_FromStringAndSize(m, ed+124857, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[42]))) = ee
	if ee == 0 {
		d = b
		g = ec
		h = 1
		goto a
	}
	cW = 0
	P = m.Env.PyBytes_FromStringAndSize(m, cW, int32(4244))
	a = m.M
	if P == cW {
		d = b
		g = cW
		h = 1
		goto a
	}
	bP = P + 16
	ef = 0
	eg = ef
	cX = ef
bx:
	lD = m.G1
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(lD+447296+cX))))
	a9 = eg
	cw = lE | 65280
	aO = cX + 1
by:
	if cw&1 == 0 {
		goto bz
	}
	lF = m.G1
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(lF+447296+aO))))
	*(*uint8)(unsafe.Add(a, uint32(bP+a9))) = uint8(lG)
	eh = 1
	cy = a9 + eh
	cz = aO + eh
bA:
	if 4244 <= uint32(cy) {
		goto bB
	}
	if cw&512 == 0 {
		eg = cy
		cX = cz
		goto bx
	}
	a9 = cy
	cw = int32(uint32(cw) >> 1)
	aO = cz
	goto by
bB:
	if cz != 2176 {
		goto bC
	}
	c2 = 0
	c3 = c2
	cA = c2
	c4 = c2
bD:
	lK = m.G1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(lK+446528+cA))))
	em = 0
	cB = m.Env.PyUnicode_DecodeUTF8(m, bP+c3, el, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cB
	if cB == em {
		cC = cB
		goto D
	}
	if uint32(c4) < 40 {
		cC = cB
		goto D
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cC = lL
D:
	if cC != 0 {
		goto bE
	}
	en = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < en {
		goto E
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eo
	if eo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	d = b
	g = 0
	h = 1
	goto a
bz:
	ei = aO + 2
	lH = m.G1
	ej = lH + 447296 + aO
	ek = int32(*(*int8)(unsafe.Add(a, uint32(ej))))
	cY = ek & 255
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ej+1))))
	if ek <= -1 {
		goto bF
	}
	cZ = ei
	cx = bQ
	c0 = cY
F:
	c1 = cx + 3
	if c1 == 0 {
		goto bG
	}
	base.MemoryCopy(m, bP+a9, bP+(a9-(c0+cx))+-3, c1)
bG:
	cy = c1 + a9
	cz = cZ
	goto bA
bF:
	if !(base.I32_extend8_s(bQ) < 0) {
		cZ = ei
		cx = bQ & 31
		c0 = bQ<<2&384 + cY
		goto F
	}
	lI = m.G1
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(lI+447296+aO+2))))
	cZ = aO + 3
	cx = lJ
	c0 = bQ<<7&16256 + cY
	goto F
G:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	d = b
	g = lk
	h = ll
	goto a
bC:
	sy = m.G1
	sz = m.G6
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	m.Env.PyErr_SetString(m, sA, sy+71391)
	a = m.M
	dQ = 0
	dR = 1
	li = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < li {
		d = b
		g = dQ
		h = dR
		goto a
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lj
	if lj != 0 {
		d = b
		g = dQ
		h = dR
		goto a
	}
	lk = dQ
	ll = dR
	goto G
bH:
	c5 = ep
	cD = -84
bI:
	er = m.G1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er+447200+cD+84))))
	et = m.Env.PyBytes_FromStringAndSize(m, bP+c5, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er+1005156+cD+1040))) = et
	if et != 0 {
		goto bJ
	}
	c6 = 0
	c7 = 1
	eu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eu {
		d = b
		g = c6
		h = c7
		goto a
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ev
	if ev == 0 {
		lk = c6
		ll = c7
		goto G
	}
	d = b
	g = c6
	h = c7
	goto a
bE:
	lM = m.G1
	*(*int32)(unsafe.Add(a, uint32(lM+1005156+cA+284))) = cC
	ep = c3 + el
	eq = c4 + 1
	if eq != 168 {
		c3 = ep
		cA = cA + 4
		c4 = eq
		goto bD
	}
	goto bH
bK:
	ex = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ex {
		goto H
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ey
	if ey != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	c8 = 284
bL:
	ez = 0
	eA = 1
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN+1005156+c8)))
	lP = m.Env.PyObject_Hash(m, lO)
	a = m.M
	if lP == -1 {
		d = b
		g = ez
		h = eA
		goto a
	}
	eB = c8 + 4
	if eB != 1040 {
		c8 = eB
		goto bL
	}
	lQ = m.G1
	eC = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[43]))) = eC
	if eC == 0 {
		d = b
		g = ez
		h = eA
		goto a
	}
	lR = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = lR
	eD = 1
	bR = m.Env.PyTuple_Pack(m, eD, b)
	a = m.M
	if bR == 0 {
		goto bM
	}
	eE = m.G1
	eF = Fn6356(m, 0, eE+858576, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[44]))) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eG {
		eI = eF
		goto bN
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = eH
	if eH != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bO:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[44])))
	eI = lT
bN:
	if eI != 0 {
		goto I
	}
bM:
	lU = m.Env.PyErr_Occurred(m)
	a = m.M
	if lU == 0 {
		goto I
	}
	d = b
	g = 1
	h = eD
	goto a
bJ:
	ew = cD + 4
	if ew != 0 {
		c5 = c5 + es
		cD = ew
		goto bI
	}
	goto bK
I:
	lV = m.Env.PyErr_Occurred(m)
	a = m.M
	if lV != 0 {
		goto d
	}
	lW = m.Env.PyErr_Occurred(m)
	a = m.M
	if lW != 0 {
		goto d
	}
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[45])))
	if lY == 0 {
		goto bP
	}
	c9 = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[36])))
	l1 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[46])))
	l2 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[47])))
	l3 = m.Env.PyObject_SetAttr(m, lZ, l1, l2)
	a = m.M
	if l3 < 0 {
		goto d
	}
bP:
	da = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if da == 0 {
		goto d
	}
	l4 = m.G1
	l5 = m.Env.PyDict_GetItemString(m, da, l4+41169)
	a = m.M
	if l5 != 0 {
		goto bQ
	}
	eJ = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[36])))
	l7 = m.Env.PyDict_SetItemString(m, da, eJ+41169, l6)
	a = m.M
	if l7 < 0 {
		goto d
	}
bQ:
	ap = m.G1
	db = m.G16
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[48]))) = db
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[49]))) = db
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[50]))) = db
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[51]))) = ap + 1006108
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[52]))) = ap + 1005976
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[53]))) = ap + 1005952
	l8 = Fn6357(m)
	a = m.M
	if l8 < 0 {
		goto d
	}
	l9 = Fn6358(m)
	a = m.M
	if l9 < 0 {
		goto d
	}
	ma = Fn6359(m)
	a = m.M
	if ma < 0 {
		goto d
	}
	mb = Fn6360(m)
	a = m.M
	if mb < 0 {
		goto d
	}
	mc = Fn6361(m)
	a = m.M
	if mc < 0 {
		goto d
	}
	md = Fn6362(m)
	a = m.M
	if md < 0 {
		goto d
	}
	me = Fn6363(m)
	a = m.M
	if me < 0 {
		goto d
	}
	mf = Fn6364(m)
	a = m.M
	if mf < 0 {
		goto d
	}
	C = 1
	mg = Fn6365(m)
	a = m.M
	if 0 <= mg {
		goto bR
	}
	d = b
	g = C
	h = 1
	goto a
d:
	lh = 1
	d = b
	g = lh
	h = lh
	goto a
bR:
	cE = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mj
	eK = 3
	mk = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[57])))
	dc = 0
	Q = Fn6366(m, mk, b+48, eK, dc, dc)
	a = m.M
	if Q == dc {
		d = b
		g = C
		h = eK
		goto a
	}
	dd = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[56])))
	eM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[55])))
	ba = 3
	eN = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[54])))
	bb = Fn6367(m, Q, eN)
	a = m.M
	if bb == 0 {
		ab = ba
		ac = Q
		goto f
	}
	eO = 0
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[37])))
	mn = m.Env.PyDict_SetItem(m, mm, eN, bb)
	a = m.M
	if mn < eO {
		K = bb
		L = ba
		N = Q
		O = eO
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eP {
		goto J
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eQ
	if eQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
J:
	bc = Fn6367(m, Q, eM)
	a = m.M
	if bc == 0 {
		ab = ba
		ac = Q
		goto f
	}
	eR = 0
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[37])))
	mq = m.Env.PyDict_SetItem(m, mp, eM, bc)
	a = m.M
	if mq < eR {
		K = bc
		L = ba
		N = Q
		O = eR
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eS {
		goto K
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eT
	if eT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	bd = Fn6367(m, Q, eL)
	a = m.M
	if bd == 0 {
		ab = ba
		ac = Q
		goto f
	}
	eU = 0
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[37])))
	mt = m.Env.PyDict_SetItem(m, ms, eL, bd)
	a = m.M
	if mt < eU {
		K = bd
		L = ba
		N = Q
		O = eU
		goto e
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eV {
		goto L
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eW
	if eW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
L:
	eX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eX {
		goto M
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eY
	if eY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	aP = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[64])))
	eZ = 0
	be = Fn6366(m, mA, b+48, 6, eZ, eZ)
	a = m.M
	if be != 0 {
		goto bS
	}
	d = b
	g = C
	h = 4
	goto a
g:
	lf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lf {
		d = ad
		g = ae
		h = af
		goto a
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lg
	if lg != 0 {
		d = ad
		g = ae
		h = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	d = ad
	g = ae
	h = af
	goto a
o:
	if a8 == 0 {
		goto r
	}
	ld = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ld {
		goto r
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = le
	if le != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
r:
	if cu == 0 {
		d = cr
		g = cs
		h = ct
		goto a
	}
	ad = cr
	ae = cs
	af = ct
	ag = cu
	goto g
l:
	lb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lb {
		cr = b
		cs = C
		ct = a4
		cu = a5
		a8 = a6
		goto o
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lc
	if lc != 0 {
		cr = b
		cs = C
		ct = a4
		cu = a5
		a8 = a6
		goto o
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	cr = b
	cs = C
	ct = a4
	cu = a5
	a8 = a6
	goto o
p:
	if cq == 0 {
		cr = b
		cs = C
		ct = cn
		cu = co
		a8 = cp
		goto o
	}
	a4 = cn
	a5 = co
	a6 = cp
	a7 = cq
	goto l
j:
	k9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < k9 {
		cn = aJ
		co = aL
		cp = aM
		cq = aN
		goto p
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = la
	if la != 0 {
		cn = aJ
		co = aL
		cp = aM
		cq = aN
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	cn = aJ
	co = aL
	cp = aM
	cq = aN
	goto p
m:
	if bL == 0 {
		cn = bK
		co = bM
		cp = bN
		cq = bO
		goto p
	}
	aJ = bK
	aK = bL
	aL = bM
	aM = bN
	aN = bO
	goto j
b:
	k5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < k5 {
		goto N
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = k6
	if k6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	if i == 0 {
		bK = j
		bL = k
		bM = l
		bN = n
		bO = o
		goto m
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k7 {
		bK = j
		bL = k
		bM = l
		bN = n
		bO = o
		goto m
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = k8
	if k8 != 0 {
		bK = j
		bL = k
		bM = l
		bN = n
		bO = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bK = j
	bL = k
	bM = l
	bN = n
	bO = o
	goto m
c:
	i = 0
	j = r
	q = s
	k = t
	l = u
	n = v
	o = w
	goto b
f:
	cP = 0
	r = ab
	s = ac
	t = cP
	u = cP
	v = cP
	w = cP
	goto c
i:
	dP = 0
	r = aG
	s = aH
	t = dP
	u = aI
	v = dP
	w = dP
	goto c
O:
	k4 = 0
	r = k0
	s = k1
	t = k2
	u = k3
	v = k4
	w = k4
	goto c
P:
	r = 23
	s = z
	t = V
	u = g9
	v = A
	w = G
	goto c
Q:
	kZ = 0
	r = kV
	s = kW
	t = kZ
	u = kZ
	v = kX
	w = kY
	goto c
R:
	r = aE
	s = e
	t = hY
	u = c
	v = J
	w = p
	goto c
k:
	kU = 0
	r = bG
	s = bH
	t = kU
	u = bI
	v = kU
	w = bJ
	goto c
s:
	dO = 0
	r = dL
	s = dM
	t = dO
	u = dO
	v = dN
	w = dO
	goto c
S:
	i = f
	j = 76
	q = x
	k = 0
	l = y
	n = kS
	o = kT
	goto b
n:
	kR = 0
	i = ci
	j = cj
	q = ck
	k = kR
	l = cl
	n = cm
	o = kR
	goto b
e:
	ci = K
	cj = L
	ck = N
	cl = O
	cm = 0
	goto n
bS:
	bf = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mG
	de = 0
bT:
	e0 = *(*int32)(unsafe.Add(a, uint32(b+48+de)))
	bg = Fn6367(m, be, e0)
	a = m.M
	if bg == 0 {
		goto T
	}
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[37])))
	mJ = m.Env.PyDict_SetItem(m, mI, e0, bg)
	a = m.M
	if mJ < 0 {
		goto T
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e1 {
		goto U
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = e2
	if e2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
U:
	e3 = de + 4
	if e3 != 24 {
		de = e3
		goto bT
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e4 {
		goto V
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e5
	if e5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
V:
	df = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mK
	sL = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = sL
	dg = 0
	mL = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[67])))
	R = Fn6366(m, mL, b+48, 3, dg, dg)
	a = m.M
	if R != 0 {
		goto bU
	}
	d = b
	g = C
	h = 6
	goto a
W:
	fH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fH {
		goto X
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fI
	if fI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	if fG == 0 {
		goto q
	}
	dl = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[69])))
	ni = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[70])))
	aR = Fn6366(m, nh, b+48, 1, ni, 2)
	a = m.M
	if aR != 0 {
		goto bV
	}
	d = b
	g = 1
	h = 12
	goto a
T:
	fF = 0
	ci = bg
	cj = 4
	ck = be
	cl = fF
	cm = fF
	goto n
bU:
	dh = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[71])))
	e7 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[66])))
	bh = 6
	e8 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[65])))
	bi = Fn6367(m, R, e8)
	a = m.M
	if bi == 0 {
		aG = bh
		aH = R
		aI = dg
		goto i
	}
	e9 = 0
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[37])))
	mO = m.Env.PyDict_SetItem(m, mN, e8, bi)
	a = m.M
	if mO < e9 {
		K = bi
		L = bh
		N = R
		O = e9
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fa {
		goto Y
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fb
	if fb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
Y:
	bj = Fn6367(m, R, e7)
	a = m.M
	if bj == 0 {
		ab = bh
		ac = R
		goto f
	}
	fc = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[37])))
	mR = m.Env.PyDict_SetItem(m, mQ, e7, bj)
	a = m.M
	if mR < fc {
		K = bj
		L = bh
		N = R
		O = fc
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fd {
		goto Z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fe
	if fe != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
Z:
	bk = Fn6367(m, R, e6)
	a = m.M
	if bk == 0 {
		ab = bh
		ac = R
		goto f
	}
	ff = 0
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[37])))
	mU = m.Env.PyDict_SetItem(m, mT, e6, bk)
	a = m.M
	if mU < ff {
		K = bk
		L = bh
		N = R
		O = ff
		goto e
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fg {
		goto aa
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fh
	if fh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aa:
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto ab
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	di = m.G1
	sM = *(*int64)(unsafe.Add(a, uint32(di)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sM
	mV = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[73])))
	fk = 2
	mW = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[74])))
	ah = Fn6366(m, mV, b+48, fk, mW, fk)
	a = m.M
	if ah == 0 {
		d = b
		g = C
		h = 8
		goto a
	}
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[75])))
	cF = 8
	fn = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[72])))
	bl = Fn6367(m, ah, fn)
	a = m.M
	if bl == 0 {
		ab = cF
		ac = ah
		goto f
	}
	fo = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[37])))
	mZ = m.Env.PyDict_SetItem(m, mY, fn, bl)
	a = m.M
	if mZ < fo {
		K = bl
		L = cF
		N = ah
		O = fo
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fp {
		goto ac
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fq
	if fq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ac:
	bm = Fn6367(m, ah, fm)
	a = m.M
	if bm == 0 {
		ab = cF
		ac = ah
		goto f
	}
	fr = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[37])))
	m2 = m.Env.PyDict_SetItem(m, m1, fm, bm)
	a = m.M
	if m2 < fr {
		K = bm
		L = cF
		N = ah
		O = fr
		goto e
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fs {
		goto ad
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ft
	if ft != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ad:
	fu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fu {
		goto ae
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fv
	if fv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ae:
	dj = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[77])))
	m5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[78])))
	aQ = Fn6366(m, m4, b+48, 1, m5, 2)
	a = m.M
	if aQ == 0 {
		d = b
		g = 1
		h = 9
		goto a
	}
	fw = 9
	m6 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[76])))
	bn = Fn6367(m, aQ, fx)
	a = m.M
	if bn == 0 {
		ab = fw
		ac = aQ
		goto f
	}
	fy = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[37])))
	m9 = m.Env.PyDict_SetItem(m, m8, fx, bn)
	a = m.M
	if m9 < fy {
		K = bn
		L = fw
		N = aQ
		O = fy
		goto e
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fz {
		goto af
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fA
	if fA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
af:
	fB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fB {
		goto ag
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fC
	if fC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ag:
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[58])))
	ai = Fn6368(m, nb)
	a = m.M
	if ai == 0 {
		d = b
		g = 1
		h = 11
		goto a
	}
	nc = m.G18
	if ai == nc {
		goto ah
	}
	nd = m.G17
	if ai == nd {
		goto ah
	}
	ne = m.G5
	if ai != ne {
		goto bW
	}
ah:
	nf = m.G18
	fG = base.B2i32(ai == nf)
	goto W
bW:
	fD = 0
	fE = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	if fD <= fE {
		fG = fE
		goto W
	}
	dk = 0
	r = 11
	s = ai
	t = dk
	u = fD
	v = dk
	w = dk
	goto c
q:
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[63])))
	aj = Fn6368(m, nC)
	a = m.M
	if aj != 0 {
		goto bX
	}
	d = b
	g = 1
	h = 17
	goto a
bV:
	fJ = 12
	nj = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[68])))
	bo = Fn6367(m, aR, fK)
	a = m.M
	if bo == 0 {
		ab = fJ
		ac = aR
		goto f
	}
	fL = 0
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[37])))
	nm = m.Env.PyDict_SetItem(m, nl, fK, bo)
	a = m.M
	if nm < fL {
		K = bo
		L = fJ
		N = aR
		O = fL
		goto e
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fM {
		goto ai
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fN
	if fN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ai:
	fO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fO {
		goto aj
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fP
	if fP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aj:
	dm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[80])))
	np = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[81])))
	aS = Fn6366(m, no, b+48, 1, np, 2)
	a = m.M
	if aS == 0 {
		d = b
		g = 1
		h = 13
		goto a
	}
	fQ = 13
	nq = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[79])))
	bp = Fn6367(m, aS, fR)
	a = m.M
	if bp == 0 {
		ab = fQ
		ac = aS
		goto f
	}
	fS = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[37])))
	nt = m.Env.PyDict_SetItem(m, ns, fR, bp)
	a = m.M
	if nt < fS {
		K = bp
		L = fQ
		N = aS
		O = fS
		goto e
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fT {
		goto ak
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fU
	if fU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ak:
	fV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fV {
		goto al
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fW
	if fW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
al:
	dn = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[83])))
	nw = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[84])))
	aT = Fn6366(m, nv, b+48, 1, nw, 2)
	a = m.M
	if aT == 0 {
		d = b
		g = 1
		h = 14
		goto a
	}
	fX = 14
	nx = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[82])))
	bq = Fn6367(m, aT, fY)
	a = m.M
	if bq == 0 {
		ab = fX
		ac = aT
		goto f
	}
	fZ = 0
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[37])))
	nA = m.Env.PyDict_SetItem(m, nz, fY, bq)
	a = m.M
	if nA < fZ {
		K = bq
		L = fX
		N = aT
		O = fZ
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f0 {
		goto am
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f1
	if f1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
am:
	f2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < f2 {
		goto q
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = f3
	if f3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto q
bX:
	cG = 17
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[71])))
	aU = Fn6368(m, nE)
	a = m.M
	if aU != 0 {
		goto bY
	}
	f9 = 0
bZ:
	ga = 0
	aJ = cG
	aK = aj
	aL = f9
	aM = ga
	aN = ga
	goto j
b0:
	bt = Fn6369(m, aV, bs)
	a = m.M
	if bt != 0 {
		goto b1
	}
	aJ = cG
	aK = aj
	aL = aV
	aM = bs
	aN = 0
	goto j
bY:
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[76])))
	br = Fn6368(m, nG)
	a = m.M
	if br == 0 {
		f4 = 0
		aJ = cG
		aK = aj
		aL = f4
		aM = f4
		aN = aU
		goto j
	}
	aV = Fn6369(m, aU, br)
	a = m.M
	if aV == 0 {
		aJ = cG
		aK = aj
		aL = 0
		aM = br
		aN = aU
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < f5 {
		goto an
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = f6
	if f6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
an:
	f7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f7 {
		goto ao
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f8
	if f8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ao:
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[66])))
	bs = Fn6368(m, nI)
	a = m.M
	if bs != 0 {
		goto b0
	}
	f9 = aV
	goto bZ
b1:
	gb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gb {
		goto ap
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gc
	if gc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ap:
	gd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gd {
		goto aq
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ge
	if ge != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aq:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	gf = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nJ
	aW = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[86])))
	if aW == do {
		gp = aj
		gq = bt
		goto b2
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gg {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gg + 1
b3:
	bu = m.Env.PyObject_Vectorcall(m, aj, b+52, int32(-2147483647), aW)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gh {
		goto ar
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gi
	if gi != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ar:
	gj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gj {
		goto as
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gk
	if gk != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
as:
	gl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gl {
		goto at
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gm
	if gm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
at:
	if bu != 0 {
		goto b4
	}
	gn = 0
	gp = gn
	gq = gn
b2:
	gJ = 17
	gK = gp
	gL = do
	gM = gq
b5:
	bK = gJ
	bL = gK
	bM = 0
	bN = gL
	bO = gM
	goto m
b6:
	cH = 0
	gN = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[37])))
	nZ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[87])))
	n0 = m.Env.PyDict_SetItem(m, nY, nZ, bx)
	a = m.M
	if cH <= n0 {
		goto b7
	}
	ds = 0
	r = 19
	s = bx
	t = ds
	u = cH
	v = ds
	w = ds
	goto c
b4:
	gr = 0
	gs = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[37])))
	nL = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[85])))
	nM = m.Env.PyDict_SetItem(m, nK, nL, bu)
	a = m.M
	if !(gr <= nM) {
		dp = 0
		r = 17
		s = bu
		t = dp
		u = gr
		v = dp
		w = dp
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gt {
		goto au
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gu
	if gu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
au:
	gv = 18
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[63])))
	bS = Fn6368(m, nO)
	a = m.M
	if bS == 0 {
		d = b
		g = 1
		h = gv
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nQ
	bv = Fn6370(m, bS, b+52, -2147483647)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gw {
		goto av
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gx
	if gx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
av:
	if bv == 0 {
		d = b
		g = 1
		h = gv
		goto a
	}
	gy = 0
	gz = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[37])))
	nS = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[88])))
	nT = m.Env.PyDict_SetItem(m, nR, nS, bv)
	a = m.M
	if !(gy <= nT) {
		dq = 0
		r = 18
		s = bv
		t = dq
		u = gy
		v = dq
		w = dq
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gA {
		goto aw
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gB
	if gB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aw:
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[63])))
	bw = Fn6368(m, nV)
	a = m.M
	if bw == 0 {
		d = b
		g = 1
		h = 19
		goto a
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dr
	nW = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nW
	gC = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nX
	aX = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[89])))
	if aX == dr {
		gI = bw
		goto b8
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gD {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = gD + 1
b9:
	bx = m.Env.PyObject_Vectorcall(m, bw, b+52, int32(-2147483647), aX)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gE {
		goto ax
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gF
	if gF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ax:
	gG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gG {
		goto ay
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gH
	if gH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ay:
	if bx != 0 {
		goto b6
	}
	gI = 0
b8:
	gJ = 19
	gK = gI
	gL = 0
	gM = dr
	goto b5
b7:
	gO = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gO {
		goto az
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gP
	if gP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
az:
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[62])))
	aY = Fn6368(m, n2)
	a = m.M
	if aY == 0 {
		d = b
		g = 1
		h = 22
		goto a
	}
	gQ = 22
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[87])))
	by = Fn6368(m, n4)
	a = m.M
	if by == 0 {
		aG = gQ
		aH = aY
		aI = cH
		goto i
	}
	bz = Fn6371(m, aY, by)
	a = m.M
	if bz == 0 {
		k0 = gQ
		k1 = aY
		k2 = by
		k3 = cH
		goto O
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gR {
		goto aA
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gS
	if gS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aA:
	gT = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gT {
		goto aB
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gU
	if gU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	D = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if D == 0 {
		gV = 0
		a4 = 22
		a5 = gV
		a6 = gV
		a7 = bz
		goto l
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gW {
		goto aC
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gX
	if gX != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aC:
	gY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gY {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gY + 1
ca:
	z = Fn6372(m, D)
	a = m.M
	if z == 0 {
		gZ = 0
		aJ = 22
		aK = D
		aL = gZ
		aM = gZ
		aN = D
		goto j
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g0 {
		goto aD
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g1
	if g1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	bT = 22
	G = Fn6373(m, z)
	a = m.M
	if G == 0 {
		k0 = bT
		k1 = z
		k2 = D
		k3 = 0
		goto O
	}
	g2 = 0
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[90])))
	n5 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[91])))
	A = Fn6374(m, G, z, g4, g4, n5, g2)
	a = m.M
	if A == 0 {
		r = bT
		s = z
		t = D
		u = g2
		v = 0
		w = G
		goto c
	}
	if z == D {
		goto cb
	}
	g5 = 0
	n6 = m.G1
	n7 = m.Env.PyDict_SetItemString(m, A, n6+96495, D)
	a = m.M
	if n7 < g5 {
		r = bT
		s = z
		t = D
		u = g5
		v = A
		w = G
		goto c
	}
cb:
	g6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g6 {
		goto aE
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g7
	if g7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		g8 = 0
		r = 23
		s = z
		t = g8
		u = g8
		v = A
		w = G
		goto c
	}
	g9 = 0
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[92])))
	oa = m.G52
	ob = m.Env.PyDict_SetItem(m, V, n9, oa)
	a = m.M
	if ob < g9 {
		goto P
	}
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		goto P
	}
	ha = 0
	hb = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[92])))
	od = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[93])))
	oe = m.Env.PyDict_SetItem(m, W, oc, od)
	a = m.M
	if !(ha <= oe) {
		i = W
		j = 23
		q = z
		k = V
		l = ha
		n = A
		o = G
		goto b
	}
	hc = 0
	hd = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[94])))
	og = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[95])))
	oh = m.Env.PyDict_SetItem(m, W, of, og)
	a = m.M
	if !(hc <= oh) {
		i = W
		j = 23
		q = z
		k = V
		l = hc
		n = A
		o = G
		goto b
	}
	he = 0
	bU = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[96])))
	oj = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[91])))
	ok = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[37])))
	ol = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[97])))
	ak = Fn6375(m, bU+858368, oi, he, oj, ok, ol)
	a = m.M
	if ak == 0 {
		i = W
		j = 23
		q = z
		k = V
		l = he
		n = A
		o = G
		goto b
	}
	om = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = V
	hf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hf {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hf + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = W
	hg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hg {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = hg + 1
cd:
	hh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hh {
		goto aF
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hi
	if hi != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aF:
	hj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hj {
		goto aG
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hk
	if hk != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aG:
	on = *(*int32)(unsafe.Add(a, uint32(A)+4))
	oo = m.G16
	op = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[98])))
	if on != oo {
		goto ce
	}
	oq = m.Env.PyDict_SetItem(m, A, hl, ak)
	a = m.M
	hm = oq
cf:
	hn = 0
	if hn <= hm {
		goto cg
	}
	r = 23
	s = z
	t = hn
	u = ak
	v = A
	w = G
	goto c
ce:
	or = m.Env.PyObject_SetItem(m, A, hl, ak)
	a = m.M
	hm = or
	goto cf
cg:
	ho = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ho {
		goto aH
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hp
	if hp != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aH:
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[90])))
	aZ = Fn6376(m, G, ot, z, A)
	a = m.M
	if aZ == 0 {
		kV = bT
		kW = z
		kX = A
		kY = G
		goto Q
	}
	ou = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	hq = 0
	hr = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[37])))
	ow = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[90])))
	ox = m.Env.PyDict_SetItem(m, ov, ow, aZ)
	a = m.M
	if ox < hq {
		r = bT
		s = z
		t = hq
		u = aZ
		v = A
		w = G
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hs {
		goto aI
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ht
	if ht != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aI:
	hu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hu {
		goto aJ
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hv
	if hv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	hw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hw {
		goto aK
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hx
	if hx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aK:
	hy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hy {
		goto aL
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hz
	if hz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aL:
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[56])))
	aD = Fn6368(m, oz)
	a = m.M
	if aD == 0 {
		d = b
		g = 1
		h = 26
		goto a
	}
	cI = 0
	dt = 26
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[59])))
	bA = Fn6368(m, oB)
	a = m.M
	if bA == cI {
		aG = dt
		aH = aD
		aI = cI
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	oC = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oC
	bB = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bB == 0 {
		bG = dt
		bH = aD
		bI = cI
		bJ = bA
		goto k
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hA {
		goto aM
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hB
	if hB != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aM:
	bC = Fn6371(m, aD, bB)
	a = m.M
	if bC == 0 {
		hC = 0
		r = dt
		s = aD
		t = hC
		u = cI
		v = bB
		w = hC
		goto c
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hD {
		goto aN
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hE
	if hE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aN:
	hF = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hF {
		goto aO
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hG
	if hG != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	hH = 26
	hI = 0
	E = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if E == 0 {
		a4 = hH
		a5 = hI
		a6 = 0
		a7 = bC
		goto l
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hJ {
		goto aP
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hK
	if hK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aP:
	hL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hL {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hL + 1
ch:
	e = Fn6372(m, E)
	a = m.M
	if e == 0 {
		a4 = hH
		a5 = hI
		a6 = E
		a7 = E
		goto l
	}
	hM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hM {
		goto aQ
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hN
	if hN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aQ:
	hO = 0
	p = Fn6373(m, e)
	a = m.M
	if p == 0 {
		hP = 0
		r = 26
		s = e
		t = hO
		u = hP
		v = E
		w = hP
		goto c
	}
	du = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[99])))
	oD = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[91])))
	oE = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[100])))
	c = Fn6374(m, p, e, hQ, hQ, oD, oE)
	a = m.M
	if c == 0 {
		r = 26
		s = e
		t = hO
		u = 0
		v = E
		w = p
		goto c
	}
	if e == E {
		goto ci
	}
	hR = 0
	oF = m.G1
	oG = m.Env.PyDict_SetItemString(m, c, oF+96495, E)
	a = m.M
	if !(hR <= oG) {
		r = 26
		s = e
		t = hR
		u = c
		v = E
		w = p
		goto c
	}
ci:
	hS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hS {
		goto aR
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hT
	if hT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	oH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oI = m.G16
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[101])))
	hW = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[102])))
	if oH != oI {
		goto cj
	}
	oJ = m.Env.PyDict_SetItem(m, c, hW, hV)
	a = m.M
	hX = oJ
ck:
	dv = 0
	if dv <= hX {
		goto cl
	}
	r = 31
	s = e
	t = 0
	u = c
	v = dv
	w = p
	goto c
cj:
	oK = m.Env.PyObject_SetItem(m, c, hW, hV)
	a = m.M
	hX = oK
	goto ck
cl:
	aE = 33
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		r = aE
		s = e
		t = 0
		u = c
		v = dv
		w = p
		goto c
	}
	hY = 0
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[103])))
	oN = m.G5
	oO = m.Env.PyDict_SetItem(m, J, oM, oN)
	a = m.M
	if oO < hY {
		goto R
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		goto R
	}
	hZ = 0
	h0 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[104])))
	oQ = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[105])))
	oR = m.Env.PyDict_SetItem(m, H, oP, oQ)
	a = m.M
	if !(hZ <= oR) {
		i = H
		j = aE
		q = e
		k = hZ
		l = c
		n = J
		o = p
		goto b
	}
	h1 = 0
	h2 = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[106])))
	oT = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[72])))
	oU = m.Env.PyDict_SetItem(m, H, oS, oT)
	a = m.M
	if !(h1 <= oU) {
		i = H
		j = aE
		q = e
		k = h1
		l = c
		n = J
		o = p
		goto b
	}
	h3 = 0
	h4 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[103])))
	oW = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[107])))
	oX = m.Env.PyDict_SetItem(m, H, oV, oW)
	a = m.M
	if !(h3 <= oX) {
		i = H
		j = aE
		q = e
		k = h3
		l = c
		n = J
		o = p
		goto b
	}
	h5 = 0
	h6 = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[94])))
	oZ = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[108])))
	o0 = m.Env.PyDict_SetItem(m, H, oY, oZ)
	a = m.M
	if !(h5 <= o0) {
		i = H
		j = aE
		q = e
		k = h5
		l = c
		n = J
		o = p
		goto b
	}
	h7 = 0
	bV = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[109])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[91])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[37])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[110])))
	al = Fn6375(m, bV+858384, o1, h7, o2, o3, o4)
	a = m.M
	if al == 0 {
		i = H
		j = aE
		q = e
		k = h7
		l = c
		n = J
		o = p
		goto b
	}
	o5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = J
	h8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h8 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = h8 + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = H
	h9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < h9 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = h9 + 1
cn:
	ia = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ia {
		goto aS
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ib
	if ib != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aS:
	ic = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ic {
		goto aT
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = id
	if id != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aT:
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o7 = m.G16
	o8 = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[111])))
	if o6 != o7 {
		goto co
	}
	o9 = m.Env.PyDict_SetItem(m, c, ie, al)
	a = m.M
	ig = o9
cp:
	ih = 0
	if ih <= ig {
		goto cq
	}
	r = aE
	s = e
	t = al
	u = c
	v = ih
	w = p
	goto c
co:
	pa = m.Env.PyObject_SetItem(m, c, ie, al)
	a = m.M
	ig = pa
	goto cp
cq:
	ii = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ii {
		goto aU
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ij
	if ij != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aU:
	bW = 45
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		bG = bW
		bH = e
		bI = c
		bJ = p
		goto k
	}
	ik = 0
	il = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[112])))
	pc = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[105])))
	pd = m.Env.PyDict_SetItem(m, Y, pb, pc)
	a = m.M
	if pd < ik {
		r = bW
		s = e
		t = Y
		u = c
		v = ik
		w = p
		goto c
	}
	im = 0
	in = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[94])))
	pf = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[59])))
	pg = m.Env.PyDict_SetItem(m, Y, pe, pf)
	a = m.M
	if pg < im {
		r = bW
		s = e
		t = Y
		u = c
		v = im
		w = p
		goto c
	}
	dw = 0
	bX = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[113])))
	pi = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[91])))
	pj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[37])))
	pk = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[114])))
	aq = Fn6375(m, bX+858400, ph, dw, pi, pj, pk)
	a = m.M
	if aq == dw {
		r = bW
		s = e
		t = Y
		u = c
		v = dw
		w = p
		goto c
	}
	pl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = Y
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY + 1
	if bY == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	pm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pn = m.G16
	po = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[115])))
	if pm != pn {
		goto cr
	}
	pp = m.Env.PyDict_SetItem(m, c, io, aq)
	a = m.M
	ip = pp
cs:
	iq = 0
	if iq <= ip {
		goto ct
	}
	i = aq
	j = bW
	q = e
	k = 0
	l = c
	n = iq
	o = p
	goto b
cr:
	pq = m.Env.PyObject_SetItem(m, c, io, aq)
	a = m.M
	ip = pq
	goto cs
ct:
	ir = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ir {
		goto aV
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = is
	if is != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aV:
	cJ = 48
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		bG = cJ
		bH = e
		bI = c
		bJ = p
		goto k
	}
	it = 0
	iu = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[94])))
	ps = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[93])))
	pt = m.Env.PyDict_SetItem(m, ar, pr, ps)
	a = m.M
	if !(it <= pt) {
		i = ar
		j = cJ
		q = e
		k = 0
		l = c
		n = it
		o = p
		goto b
	}
	iv = 0
	bZ = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[116])))
	pv = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[91])))
	pw = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[37])))
	px = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[117])))
	as = Fn6375(m, bZ+858416, pu, iv, pv, pw, px)
	a = m.M
	if as == 0 {
		i = ar
		j = cJ
		q = e
		k = 0
		l = c
		n = iv
		o = p
		goto b
	}
	py = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = ar
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
	if b0 == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	pz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pA = m.G16
	pB = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[118])))
	if pz != pA {
		goto cu
	}
	pC = m.Env.PyDict_SetItem(m, c, iw, as)
	a = m.M
	ix = pC
cv:
	iy = 0
	if ix < iy {
		r = cJ
		s = e
		t = as
		u = c
		v = iy
		w = p
		goto c
	}
	iz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iz {
		goto aW
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iA
	if iA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aW:
	cK = 51
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		bG = cK
		bH = e
		bI = c
		bJ = p
		goto k
	}
	iB = 0
	iC = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[94])))
	pF = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[119])))
	pG = m.Env.PyDict_SetItem(m, at, pE, pF)
	a = m.M
	if pG < iB {
		r = cK
		s = e
		t = at
		u = c
		v = iB
		w = p
		goto c
	}
	dx = 0
	b1 = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[120])))
	pI = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[91])))
	pJ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[37])))
	pK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[121])))
	au = Fn6375(m, b1+858432, pH, dx, pI, pJ, pK)
	a = m.M
	if au == dx {
		r = cK
		s = e
		t = at
		u = c
		v = dx
		w = p
		goto c
	}
	pL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = at
	b2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b2 + 1
	if b2 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	pM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pN = m.G16
	pO = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[122])))
	if pM != pN {
		goto cw
	}
	pP = m.Env.PyDict_SetItem(m, c, iD, au)
	a = m.M
	iE = pP
cx:
	iF = 0
	if iF <= iE {
		goto cy
	}
	i = au
	j = cK
	q = e
	k = 0
	l = c
	n = iF
	o = p
	goto b
cu:
	pD = m.Env.PyObject_SetItem(m, c, iw, as)
	a = m.M
	ix = pD
	goto cv
cw:
	pQ = m.Env.PyObject_SetItem(m, c, iD, au)
	a = m.M
	iE = pQ
	goto cx
cy:
	iG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iG {
		goto aX
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iH
	if iH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aX:
	cL = 54
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		bG = cL
		bH = e
		bI = c
		bJ = p
		goto k
	}
	iI = 0
	iJ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[94])))
	pS = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[65])))
	pT = m.Env.PyDict_SetItem(m, av, pR, pS)
	a = m.M
	if !(iI <= pT) {
		i = av
		j = cL
		q = e
		k = 0
		l = c
		n = iI
		o = p
		goto b
	}
	iK = 0
	b3 = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[123])))
	pV = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[91])))
	pW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[37])))
	pX = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[124])))
	aw = Fn6375(m, b3+858448, pU, iK, pV, pW, pX)
	a = m.M
	if aw == 0 {
		i = av
		j = cL
		q = e
		k = 0
		l = c
		n = iK
		o = p
		goto b
	}
	pY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = av
	b4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b4 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b4 + 1
	if b4 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
w:
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p0 = m.G16
	p1 = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[125])))
	if pZ != p0 {
		goto cz
	}
	p2 = m.Env.PyDict_SetItem(m, c, iL, aw)
	a = m.M
	iM = p2
cA:
	iN = 0
	if iM < iN {
		r = cL
		s = e
		t = aw
		u = c
		v = iN
		w = p
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iO {
		goto aY
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iP
	if iP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aY:
	cM = 65
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		bG = cM
		bH = e
		bI = c
		bJ = p
		goto k
	}
	iQ = 0
	iR = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[94])))
	p5 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[126])))
	p6 = m.Env.PyDict_SetItem(m, ax, p4, p5)
	a = m.M
	if p6 < iQ {
		r = cM
		s = e
		t = ax
		u = c
		v = iQ
		w = p
		goto c
	}
	dy = 0
	b5 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[127])))
	p8 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[91])))
	p9 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[37])))
	qa = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[128])))
	ay = Fn6375(m, b5+858464, p7, dy, p8, p9, qa)
	a = m.M
	if ay == dy {
		r = cM
		s = e
		t = ax
		u = c
		v = dy
		w = p
		goto c
	}
	qb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = ax
	b6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b6 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b6 + 1
	if b6 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
x:
	qc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qd = m.G16
	qe = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[129])))
	if qc != qd {
		goto cB
	}
	qf = m.Env.PyDict_SetItem(m, c, iS, ay)
	a = m.M
	iT = qf
cC:
	iU = 0
	if iU <= iT {
		goto cD
	}
	i = ay
	j = cM
	q = e
	k = 0
	l = c
	n = iU
	o = p
	goto b
cz:
	p3 = m.Env.PyObject_SetItem(m, c, iL, aw)
	a = m.M
	iM = p3
	goto cA
cB:
	qg = m.Env.PyObject_SetItem(m, c, iS, ay)
	a = m.M
	iT = qg
	goto cC
cD:
	iV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iV {
		goto aZ
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iW
	if iW != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aZ:
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[99])))
	a0 = Fn6376(m, p, qi, e, c)
	a = m.M
	if a0 == 0 {
		iX = 0
		r = 26
		s = e
		t = iX
		u = c
		v = iX
		w = p
		goto c
	}
	qj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	iY = 0
	iZ = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[37])))
	ql = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[99])))
	qm = m.Env.PyDict_SetItem(m, qk, ql, a0)
	a = m.M
	if !(iY <= qm) {
		i = a0
		j = 26
		q = e
		k = 0
		l = c
		n = iY
		o = p
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i0 {
		goto a0
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = i1
	if i1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a0:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i2 {
		goto a1
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i3
	if i3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a1:
	i4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i4 {
		goto a2
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i5
	if i5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	i6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i6 {
		goto a3
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i7
	if i7 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a3:
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[60])))
	a1 = Fn6368(m, qo)
	a = m.M
	if a1 == 0 {
		d = b
		g = 1
		h = 76
		goto a
	}
	dz = 0
	i8 = 76
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[85])))
	bD = Fn6368(m, qq)
	a = m.M
	if bD == dz {
		dL = i8
		dM = a1
		dN = dz
		goto s
	}
	bE = Fn6371(m, a1, bD)
	a = m.M
	if bE == 0 {
		kV = i8
		kW = a1
		kX = dz
		kY = bD
		goto Q
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < i9 {
		goto a4
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ja
	if ja != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a4:
	jb = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jb {
		goto a5
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jc
	if jc != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	F = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if F == 0 {
		ad = b
		ae = C
		af = 76
		ag = bE
		goto g
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jd {
		goto a6
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = je
	if je != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a6:
	jf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jf {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = jf + 1
cE:
	x = Fn6372(m, F)
	a = m.M
	if x == 0 {
		a4 = 76
		a5 = F
		a6 = 0
		a7 = F
		goto l
	}
	jg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jg {
		goto a7
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jh
	if jh != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a7:
	ji = 0
	y = Fn6373(m, x)
	a = m.M
	if y == 0 {
		jj = 0
		r = 76
		s = x
		t = jj
		u = jj
		v = ji
		w = F
		goto c
	}
	dA = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[130])))
	qr = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[91])))
	qs = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[131])))
	f = Fn6374(m, y, x, jk, jk, qr, qs)
	a = m.M
	if f == 0 {
		r = 76
		s = x
		t = 0
		u = y
		v = ji
		w = F
		goto c
	}
	if x == F {
		goto cF
	}
	jl = 0
	qt = m.G1
	qu = m.Env.PyDict_SetItemString(m, f, qt+96495, F)
	a = m.M
	if qu < jl {
		kS = jl
		kT = F
		goto S
	}
cF:
	jm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jm {
		goto a8
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jn
	if jn != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a8:
	qv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qw = m.G16
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[132])))
	jq = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[102])))
	if qv != qw {
		goto cG
	}
	qx = m.Env.PyDict_SetItem(m, f, jq, jp)
	a = m.M
	jr = qx
cH:
	dB = 0
	if dB <= jr {
		goto cI
	}
	ci = f
	cj = 81
	ck = x
	cl = y
	cm = dB
	goto n
cG:
	qy = m.Env.PyObject_SetItem(m, f, jq, jp)
	a = m.M
	jr = qy
	goto cH
cI:
	am = 83
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		ci = f
		cj = am
		ck = x
		cl = y
		cm = dB
		goto n
	}
	dC = 0
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[103])))
	qB = m.G5
	qC = m.Env.PyDict_SetItem(m, I, qA, qB)
	a = m.M
	if !(dC <= qC) {
		i = f
		j = am
		q = x
		k = 0
		l = y
		n = dC
		o = I
		goto b
	}
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		i = f
		j = am
		q = x
		k = 0
		l = y
		n = dC
		o = I
		goto b
	}
	js = 0
	jt = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[104])))
	qE = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[105])))
	qF = m.Env.PyDict_SetItem(m, B, qD, qE)
	a = m.M
	if qF < js {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = js
		o = I
		goto b
	}
	ju = 0
	jv = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[106])))
	qH = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[72])))
	qI = m.Env.PyDict_SetItem(m, B, qG, qH)
	a = m.M
	if qI < ju {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = ju
		o = I
		goto b
	}
	jw = 0
	jx = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[133])))
	qK = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[134])))
	qL = m.Env.PyDict_SetItem(m, B, qJ, qK)
	a = m.M
	if qL < jw {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = jw
		o = I
		goto b
	}
	jy = 0
	jz = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[103])))
	qN = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[135])))
	qO = m.Env.PyDict_SetItem(m, B, qM, qN)
	a = m.M
	if qO < jy {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = jy
		o = I
		goto b
	}
	jA = 0
	jB = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[94])))
	qQ = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[108])))
	qR = m.Env.PyDict_SetItem(m, B, qP, qQ)
	a = m.M
	if qR < jA {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = jA
		o = I
		goto b
	}
	dD = 0
	b7 = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[136])))
	qT = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[91])))
	qU = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[37])))
	qV = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[137])))
	an = Fn6375(m, b7+858480, qS, dD, qT, qU, qV)
	a = m.M
	if an == dD {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = dD
		o = I
		goto b
	}
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = I
	jC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jC {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = jC + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = B
	jD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jD {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = jD + 1
cK:
	jE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jE {
		goto a9
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jF
	if jF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a9:
	jG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jG {
		goto ba
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jH
	if jH != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ba:
	qX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qY = m.G16
	qZ = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[111])))
	if qX != qY {
		goto cL
	}
	q0 = m.Env.PyDict_SetItem(m, f, jI, an)
	a = m.M
	jJ = q0
cM:
	jK = 0
	if jK <= jJ {
		goto cN
	}
	i = f
	j = am
	q = x
	k = 0
	l = y
	n = an
	o = jK
	goto b
cL:
	q1 = m.Env.PyObject_SetItem(m, f, jI, an)
	a = m.M
	jJ = q1
	goto cM
cN:
	jL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jL {
		goto bb
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jM
	if jM != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bb:
	b8 = 96
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		K = f
		L = b8
		N = x
		O = y
		goto e
	}
	jN = 0
	jO = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[138])))
	q3 = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[105])))
	q4 = m.Env.PyDict_SetItem(m, Z, q2, q3)
	a = m.M
	if !(jN <= q4) {
		i = f
		j = b8
		q = x
		k = 0
		l = y
		n = Z
		o = jN
		goto b
	}
	jP = 0
	jQ = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[94])))
	q6 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[108])))
	q7 = m.Env.PyDict_SetItem(m, Z, q5, q6)
	a = m.M
	if !(jP <= q7) {
		i = f
		j = b8
		q = x
		k = 0
		l = y
		n = Z
		o = jP
		goto b
	}
	jR = 0
	b9 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[139])))
	q9 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[91])))
	ra = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[37])))
	rb = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[140])))
	az = Fn6375(m, b9+858496, q8, jR, q9, ra, rb)
	a = m.M
	if az == 0 {
		i = f
		j = b8
		q = x
		k = 0
		l = y
		n = Z
		o = jR
		goto b
	}
	rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = Z
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ca + 1
	if ca == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ca
	if ca != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	rd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	re = m.G16
	rf = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[141])))
	if rd != re {
		goto cO
	}
	rg = m.Env.PyDict_SetItem(m, f, jS, az)
	a = m.M
	jT = rg
cP:
	jU = 0
	if jU <= jT {
		goto cQ
	}
	i = f
	j = b8
	q = x
	k = az
	l = y
	n = jU
	o = 0
	goto b
cO:
	rh = m.Env.PyObject_SetItem(m, f, jS, az)
	a = m.M
	jT = rh
	goto cP
cQ:
	jV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jV {
		goto bc
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jW
	if jW != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bc:
	a2 = 111
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		K = f
		L = a2
		N = x
		O = y
		goto e
	}
	dE = 0
	jX = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[92])))
	rj = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[43])))
	rk = m.Env.PyDict_SetItem(m, S, ri, rj)
	a = m.M
	if !(dE <= rk) {
		i = f
		j = a2
		q = x
		k = S
		l = y
		n = dE
		o = 0
		goto b
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		i = f
		j = a2
		q = x
		k = S
		l = y
		n = dE
		o = 0
		goto b
	}
	jY = 0
	jZ = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[92])))
	rm = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[93])))
	rn = m.Env.PyDict_SetItem(m, X, rl, rm)
	a = m.M
	if !(jY <= rn) {
		i = f
		j = a2
		q = x
		k = S
		l = y
		n = X
		o = jY
		goto b
	}
	j0 = 0
	j1 = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[94])))
	rp = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[142])))
	rq = m.Env.PyDict_SetItem(m, X, ro, rp)
	a = m.M
	if !(j0 <= rq) {
		i = f
		j = a2
		q = x
		k = S
		l = y
		n = X
		o = j0
		goto b
	}
	j2 = 0
	cb = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[143])))
	rs = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[91])))
	rt = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[37])))
	ru = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[144])))
	ao = Fn6375(m, cb+858512, rr, j2, rs, rt, ru)
	a = m.M
	if ao == 0 {
		i = f
		j = a2
		q = x
		k = S
		l = y
		n = X
		o = j2
		goto b
	}
	rv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+68)) = S
	j3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < j3 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = j3 + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = X
	j4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < j4 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = j4 + 1
cS:
	j5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < j5 {
		goto bd
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = j6
	if j6 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	j7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < j7 {
		goto be
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = j8
	if j8 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
be:
	rw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rx = m.G16
	ry = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[129])))
	if rw != rx {
		goto cT
	}
	rz = m.Env.PyDict_SetItem(m, f, j9, ao)
	a = m.M
	ka = rz
cU:
	kb = 0
	if kb <= ka {
		goto cV
	}
	i = f
	j = a2
	q = x
	k = 0
	l = y
	n = kb
	o = ao
	goto b
cT:
	rA = m.Env.PyObject_SetItem(m, f, j9, ao)
	a = m.M
	ka = rA
	goto cU
cV:
	kc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kc {
		goto bf
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kd
	if kd != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bf:
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[130])))
	a3 = Fn6376(m, y, rC, x, f)
	a = m.M
	if a3 == 0 {
		ci = f
		cj = 76
		ck = x
		cl = y
		cm = 0
		goto n
	}
	rD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	ke = 0
	kf = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[37])))
	rF = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[130])))
	rG = m.Env.PyDict_SetItem(m, rE, rF, a3)
	a = m.M
	if rG < ke {
		kS = ke
		kT = a3
		goto S
	}
	kg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kg {
		goto bg
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kh
	if kh != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bg:
	ki = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ki {
		goto bh
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kj
	if kj != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bh:
	kk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kk {
		goto bi
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kl
	if kl != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bi:
	km = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < km {
		goto bj
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kn
	if kn != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bj:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		d = b
		g = 1
		h = 121
		goto a
	}
	ko = 0
	dF = 121
	kp = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[145])))
	rI = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[82])))
	rJ = m.Env.PyDict_SetItem(m, aa, rH, rI)
	a = m.M
	if rJ < ko {
		aG = dF
		aH = aa
		aI = ko
		goto i
	}
	kq = 0
	kr = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[94])))
	rL = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[108])))
	rM = m.Env.PyDict_SetItem(m, aa, rK, rL)
	a = m.M
	if rM < kq {
		aG = dF
		aH = aa
		aI = kq
		goto i
	}
	dG = 0
	cc = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[146])))
	rO = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[91])))
	rP = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[37])))
	rQ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[147])))
	aF = Fn6375(m, cc+858528, rN, dG, rO, rP, rQ)
	a = m.M
	if aF == dG {
		dL = dF
		dM = aa
		dN = dG
		goto s
	}
	rR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = aa
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd + 1
	if cd == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	ks = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[37])))
	rT = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[146])))
	rU = m.Env.PyDict_SetItem(m, rS, rT, aF)
	a = m.M
	if !(0 <= rU) {
		ad = b
		ae = C
		af = 121
		ag = aF
		goto g
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kt {
		goto bk
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ku
	if ku != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bk:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		d = b
		g = 1
		h = 160
		goto a
	}
	cN = 160
	kv = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[148])))
	rW = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[149])))
	rX = m.Env.PyDict_SetItem(m, T, rV, rW)
	a = m.M
	if rX < 0 {
		ad = b
		ae = C
		af = cN
		ag = T
		goto g
	}
	kw = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[150])))
	rZ = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[151])))
	r0 = m.Env.PyDict_SetItem(m, T, rY, rZ)
	a = m.M
	if r0 < 0 {
		ad = b
		ae = C
		af = cN
		ag = T
		goto g
	}
	kx = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[94])))
	r2 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[108])))
	r3 = m.Env.PyDict_SetItem(m, T, r1, r2)
	a = m.M
	if r3 < 0 {
		ad = b
		ae = C
		af = cN
		ag = T
		goto g
	}
	ce = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[152])))
	ky = 0
	r5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[91])))
	r6 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[37])))
	r7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[153])))
	aA = Fn6375(m, ce+858544, r4, ky, r5, r6, r7)
	a = m.M
	if aA == ky {
		ad = b
		ae = C
		af = cN
		ag = T
		goto g
	}
	r8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	r9 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = dH
	kz = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < kz {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = kz + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = T
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cf + 1
	if cf == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	kA = 0
	kB = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[37])))
	sb = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[152])))
	sc = m.Env.PyDict_SetItem(m, sa, sb, aA)
	a = m.M
	if !(kA <= sc) {
		dI = 0
		r = 160
		s = aA
		t = dI
		u = kA
		v = dI
		w = dI
		goto c
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kC {
		goto bl
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kD
	if kD != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bl:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		d = b
		g = 1
		h = 201
		goto a
	}
	kE = 0
	cO = 201
	kF = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[148])))
	se = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[155])))
	sf = m.Env.PyDict_SetItem(m, U, sd, se)
	a = m.M
	if sf < kE {
		aG = cO
		aH = U
		aI = kE
		goto i
	}
	kG = 0
	kH = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[150])))
	sh = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[151])))
	si = m.Env.PyDict_SetItem(m, U, sg, sh)
	a = m.M
	if si < kG {
		aG = cO
		aH = U
		aI = kG
		goto i
	}
	kI = 0
	kJ = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[94])))
	sk = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[108])))
	sl = m.Env.PyDict_SetItem(m, U, sj, sk)
	a = m.M
	if sl < kI {
		aG = cO
		aH = U
		aI = kI
		goto i
	}
	dJ = 0
	cg = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[156])))
	sn = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[91])))
	so = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[37])))
	sp = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[157])))
	aB = Fn6375(m, cg+858560, sm, dJ, sn, so, sp)
	a = m.M
	if aB == dJ {
		dL = cO
		dM = U
		dN = dJ
		goto s
	}
	sq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	sr = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = dK
	kK = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < kK {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = kK + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = U
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ch + 1
	if ch == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	kL = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[37])))
	st = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[156])))
	su = m.Env.PyDict_SetItem(m, ss, st, aB)
	a = m.M
	if !(0 <= su) {
		ad = b
		ae = C
		af = 201
		ag = aB
		goto g
	}
	kM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kM {
		goto bm
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kN
	if kN != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bm:
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		goto d
	}
	kO = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[37])))
	sw = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[158])))
	sx = m.Env.PyDict_SetItem(m, sv, sw, bF)
	a = m.M
	if !(0 <= sx) {
		ad = b
		ae = C
		af = 1
		ag = bF
		goto g
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < kP {
		aC = b
		goto h
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = kQ
	if kQ != 0 {
		aC = b
		goto h
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	aC = b
	goto h
br:
	sF = m.Env.PyErr_Occurred(m)
	a = m.M
	if sF != 0 {
		aC = d
		goto h
	}
	sG = m.G1
	sH = m.G3
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	m.Env.PyErr_SetString(m, sI, sG+41164)
	a = m.M
	aC = d
	goto h
bt:
	lq = 0
	goto bu
}
func Fn9246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, Y, br, w, Z, H, aa, I, ab, bs, bt, J, ac, K, ad int32
	var x, bu, bv, bw, bx, by, ae, L, N, af, bz, ag, ah, O, k, l int32
	var bA, bB, bC, bD, ai, P, c, aj, g, ak, bE, bF, bG, al, f, am int32
	var an, ao, ap, aq, ar, bH, Q, bI, q, as, at, bJ, bK, bL, au, h int32
	var av, aw, ax, bM, bN, ay, az, aA, bO, R, y, aB, i, aC, bP, bQ int32
	var S, T, aD, aE, aF, aG, aH, aI, n, r, o, aJ, aK, aL, aM, d int32
	var aN, bR, bS, bT, aO, aP, aQ, bU, bV, aR, e, aS, aT, bW, aU, bX int32
	var aV, bY, bZ, aW, aX, aY, b0, b1, b2, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, U, p, a7, a8, a9, ba, z, bb, bc, bd, be, s, t, bf, A int32
	var V, b3, W, B, X, bg, j, C, bh, bi, D, bj, bk, u, E, b4 int32
	var b5, b6, F, bl, bm, G, bn, bo, bp, v int32
	var b7 int64
	_, _, _, _, _ = bw, bG, bT, b2, b6
	bq = m.G0
	b = bq - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	Y = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	b7 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b7
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto n
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 51838
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 27538
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, x+124398, b+48)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if G == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bp = m.G1
	Fn9125(m, bp+51782, 358, bp+2093)
	a = m.M
	v = 0
d:
	m.G0 = b + 128
	return v
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E + 51838
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E + 27538
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, E+124398, b+80)
	a = m.M
	goto b
F:
	u = k + 2
	goto a
G:
	u = k + 3
	goto a
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
H:
	g = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if g != 0 {
		goto I
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 67302
	bE = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, ak+62460, b)
	a = m.M
	s = c
	t = 359
f:
	bf = m.G1
	Fn9125(m, bf+51782, t, bf+2093)
	a = m.M
	A = s
	V = 0
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	W = A
	B = V
	X = b3
J:
	if 1073741823 < X {
		j = B
		goto i
	}
	bg = X + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bg
	if bg != 0 {
		j = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	j = B
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if C == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if D == 0 {
		v = j
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		v = j
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		v = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = j
	goto d
p:
	ae = (2 - l2) & 3
	if ae == 0 {
		O = l2
		goto K
	}
	L = l2
	N = b + 120 + l2<<2
	af = ae
L:
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if bz == 0 {
		u = L
		goto a
	}
	ag = L + 1
	ah = af + -1
	if ah != 0 {
		L = ag
		N = N + 4
		af = ah
		goto L
	}
	O = ag
K:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = O
	l = b + 120 + O<<2
M:
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if bA == 0 {
		u = k
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bB != 0 {
		goto N
	}
	u = k + 1
	goto a
C:
	bx = m.G1
	by = Fn9182(m, l3, Z, b+104, b+120, l2, w, bx+51838)
	a = m.M
	if by < 0 {
		goto b
	}
	goto p
m:
	if l2 != 2 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	goto e
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	bs = m.G1
	bt = Fn9182(m, l3, Z, b+104, b+120, l2, w, bs+51838)
	a = m.M
	if bt < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	goto n
N:
	bC = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bC == 0 {
		goto F
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bD == 0 {
		goto G
	}
	ai = k + 4
	if ai != 2 {
		k = ai
		l = l + 16
		goto M
	}
	goto e
I:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
S:
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	am = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	if am != -1 {
		goto T
	}
	z = g
	bb = 359
U:
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	be = m.G1
	Fn9125(m, be+51782, bb, be+2093)
	a = m.M
	A = c
	V = 0
	goto o
T:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if am == 0 {
		goto V
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap <= 1073741823 {
		goto W
	}
	j = c
	goto i
V:
	ar = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[161])))
	Q = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[162])))
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bH, Q, bI)
	a = m.M
	if q == 0 {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		h = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	h = q
s:
	av = m.Env.PyObject_IsInstance(m, c, h)
	a = m.M
	if av != -1 {
		goto Y
	}
	z = h
	bb = 361
	goto U
W:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	W = c
	B = c
	X = aq
	goto J
X:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto t
	}
	bJ = m.G22
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, at, bK)
	a = m.M
	if bL != 0 {
		goto Z
	}
	s = c
	t = 361
	goto f
t:
	au = Fn9128(m, Q)
	a = m.M
	if au != 0 {
		h = au
		goto s
	}
	s = c
	t = 361
	goto f
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if av != 0 {
		goto aa
	}
	i = c
g:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bQ = m.G12
	if bP == bQ {
		goto ac
	}
	aH = -2147483647
	aI = b + 108
	n = 0
	r = f
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	o = Fn9118(m, r, aI, aH)
	a = m.M
	if n == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if o != 0 {
		goto ae
	}
	s = i
	t = 363
	goto f
aa:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G27
	if bM != bN {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay <= 1073741823 {
		goto ag
	}
	i = c
	goto g
w:
	if 1073741823 < R {
		i = y
		goto g
	}
	aB = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		i = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = y
	goto g
af:
	aA = m.Env.PyObject_Str(m, c)
	a = m.M
	if aA != 0 {
		goto ah
	}
	s = c
	t = 362
	goto f
ag:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	R = az
	y = c
	goto w
ah:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	R = bO
	y = aA
	goto w
ac:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aD + 1
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aH = 2
	aI = b + 104
	n = T
	r = S
	goto ad
ae:
	d = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if d != 0 {
		goto ak
	}
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 67302
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aN+62460, b+16)
	a = m.M
	a2 = 0
al:
	a3 = 364
	a4 = a2
am:
	a5 = m.G1
	Fn9125(m, a5+51782, a3, a5+2093)
	a = m.M
	a6 = a4
an:
	U = 0
	p = a6
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if p == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	A = i
	V = U
	goto o
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		aQ = d
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
	aP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aP == 0 {
		goto ap
	}
	aQ = aP
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aR = 0
	e = m.Env.PyObject_VectorcallMethod(m, bV, b+104, int32(-2147483646), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if e == 0 {
		a2 = aR
		goto al
	}
	bW = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[164])))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(bX)+76))
	if aV == 0 {
		goto aq
	}
	bY = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, e, aU, o)
	a = m.M
	aW = bY
ar:
	if 0 <= aW {
		goto as
	}
	a3 = 365
	a4 = e
	goto am
ap:
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY + 67302
	b0 = m.G11
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, aY+62460, b+32)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	a1 = m.G1
	Fn9125(m, a1+51782, 364, a1+2093)
	a = m.M
	a6 = 0
	goto an
aq:
	bZ = m.Env.PyObject_SetAttr(m, e, aU, o)
	a = m.M
	aW = bZ
	goto ar
as:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(aX <= 1073741823) {
		U = e
		p = e
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aX + 1
	U = e
	p = e
	goto y
}
func Fn10948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dy, nr, b, dz, ns, nt, nu, bq, E, e7, cR, e8, nv, nw, dA, bY int32
	var bZ, nx, as, cS, e9, fa, fb, dB, cT, cU, fc, e, c, fd, fe, ff int32
	var fg, fh, fi, ny, nz, dC, b0, fj, fk, dD, dE, fl, fm, av, cV, cW int32
	var cX, fn, aw, fo, fp, fq, fr, fs, S, nA, ft, nB, fu, nC, nD, g int32
	var fv, fw, fx, b1, nE, nF, br, fy, fz, dF, fA, nG, dG, nH, b2, fB int32
	var fC, nI, nJ, nK, fD, X, fE, nL, dH, nM, b3, fF, fG, nN, nO, nP int32
	var fH, Y, fI, nQ, dI, nR, b4, fJ, fK, nS, nT, nU, fL, Z, fM, nV int32
	var dJ, nW, b5, fN, fO, nX, nY, nZ, fP, aa, dK, am, fQ, fR, n0, fS int32
	var fT, fU, n1, fV, fW, fX, fY, cY, n2, fZ, f0, f1, n3, f2, f3, an int32
	var f4, f5, f6, f7, n4, n5, n6, n7, f8, f9, ga, gb, gc, cZ, n8, n9 int32
	var gd, b6, oa, ob, L, dL, oc, ge, gf, od, oe, of, og, oh, oi, oj int32
	var ok, ol, om, on, c0, gg, c1, oo, dM, c2, gh, n, op, oq, N, dN int32
	var or, gi, gj, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, c3, gk int32
	var dO, oD, c4, dP, gl, r, ax, oE, oF, O, dQ, dR, oG, gm, gn, oH int32
	var oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, c5, oS, c6, dS, gp, x int32
	var oT, oU, P, gq, dT, oV, gr, gs, oW, oX, oY, oZ, o0, o1, o2, o3 int32
	var o4, o5, o6, c7, gt, o7, c8, dU, gu, Q, o8, o9, ay, pa, gv, pb int32
	var gw, pc, pd, F, gx, gy, dV, pe, gz, gA, pf, pg, ph, pi, pj, pk int32
	var pl, pm, pn, po, pp, c9, pq, dW, da, gB, ao, b7, pr, gC, ps, pt int32
	var pu, pv, pw, px, py, pz, gD, gE, b8, b9, ca, cb, gF, gG, gH, gI int32
	var gJ, cc, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, aX, pA, pB, pC int32
	var db, dc, gU, gV, gW, gX, cd, gY, dX, gZ, g0, ce, g1, g2, g3, g4 int32
	var dY, dd, g5, g6, pD, g7, pE, g8, pF, pG, g9, dZ, ha, aY, pH, hb int32
	var pI, hc, pJ, pK, hd, he, hf, hg, hh, hi, aZ, hj, pL, hk, pM, hl int32
	var pN, pO, hm, hn, ho, hp, hq, hr, hs, pP, ht, pQ, pR, hu, hv, hw int32
	var hx, hy, pS, hz, pT, pU, hA, hB, d0, hC, pV, pW, az, pX, pY, cf int32
	var cg, hD, hE, d1, d2, hF, hG, a0, ch, de, df, hH, T, hI, hJ, d3 int32
	var i, ap, pZ, d4, hK, p0, p1, d5, hL, p2, hM, p3, p4, p5, p6, p7 int32
	var p8, aA, d6, hN, hO, aB, R, o, y, p, z, f, A, j, B, s int32
	var C, q, D, aC, d7, aq, a1, hP, p9, qa, qb, k, hQ, hR, hS, d int32
	var hT, hU, hV, hW, hX, hY, qc, qd, bs, d8, hZ, h0, h1, qe, qf, qg int32
	var qh, qi, qj, qk, ql, h2, h3, qm, a2, h4, h5, h6, h7, qn, h8, qo int32
	var h9, qp, qq, a3, ia, ib, ic, id, ie, ig, qr, qs, a4, qt, ih, qu int32
	var ii, qv, qw, ij, ik, il, im, qx, in, qy, io, qz, qA, a5, ip, iq int32
	var ir, is, it, iu, qB, qC, a6, qD, iv, qE, iw, qF, qG, ix, iy, iz int32
	var iA, d9, ci, qH, qI, a7, qJ, qK, bt, ea, iB, iC, iD, iE, at, qL int32
	var iF, qM, qN, qO, iG, qP, iH, qQ, qR, a8, iI, qS, iJ, iK, iL, iM int32
	var bu, dg, qT, qU, a9, iN, qV, qW, eb, qX, qY, ec, aD, iO, ed, ee int32
	var iP, iQ, iR, iS, aE, qZ, iT, q0, q1, q2, iU, q3, iV, q4, q5, ba int32
	var iW, q6, iX, iY, iZ, i0, i1, q7, q8, bb, i2, q9, ra, bc, i3, rb int32
	var rc, cj, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, ef, eg, eh, ei int32
	var ej, je, ck, cl, cm, cn, jf, co, cp, cq, ek, el, em, en, jg, U int32
	var jh, ji, rd, jj, re, jk, rf, rg, bd, rh, jl, ri, jm, rj, rk, be int32
	var jn, jo, jp, jq, rl, rm, eo, ep, h, jr, rn, js, ro, jt, rp, rq int32
	var bf, rr, ju, rs, jv, rt, ru, bv, jw, jx, jy, jz, jA, jB, jC, rv int32
	var jD, rw, jE, rx, ry, eq, l, jF, jG, rz, jH, rA, jI, rB, rC, er int32
	var rD, jJ, rE, jK, rF, rG, bg, jL, dh, jM, jN, jO, jP, jQ, rH, jR int32
	var rI, jS, rJ, rK, bh, jT, jU, rL, jV, jW, jX, jY, aF, jZ, j0, j1 int32
	var j2, rM, j3, j4, j5, j6, di, rN, rO, bw, rP, es, j7, j8, aG, rQ int32
	var j9, rR, rS, rT, rU, bx, ka, rV, kb, kc, kd, ke, rW, kf, rX, kg int32
	var rY, rZ, ar, kh, ki, r0, r1, kj, dj, kk, kl, km, kn, ko, kp, kq int32
	var r2, kr, r3, ks, r4, r5, bi, kt, r6, ku, r7, kv, r8, r9, bj, kw int32
	var kx, ky, kz, kA, kB, sa, kC, sb, kD, sc, sd, dk, kE, et, se, kF int32
	var kG, eu, kH, kI, dl, kJ, kK, sf, by, dm, sg, kL, kM, kN, kO, sh int32
	var si, bz, sj, ev, kP, kQ, aH, sk, kR, sl, sm, sn, so, bA, kS, sp int32
	var kT, kU, kV, kW, sq, kX, sr, kY, ss, st, ew, kZ, su, k0, sv, k1 int32
	var sw, sx, bk, k2, dn, k3, k4, k5, k6, k7, aI, k8, k9, la, lb, sy int32
	var lc, ld, le, lf, sz, lg, sA, lh, sB, sC, bl, li, sD, lj, sE, lk int32
	var sF, sG, bm, ll, lm, ln, lo, lp, lq, lr, sH, ls, sI, lt, sJ, sK int32
	var lu, do, sL, sM, bB, aJ, lv, sN, lw, sO, sP, ex, lx, ly, lz, lA int32
	var aK, sQ, lB, sR, sS, ey, sT, ez, lC, lD, sU, sV, sW, lE, sX, lF int32
	var sY, sZ, bn, eA, s0, lG, s1, lH, s2, s3, bo, lI, lJ, lK, lL, lM int32
	var lN, s4, lO, s5, lP, s6, s7, bp, eB, cr, lQ, lR, eC, s8, s9, lS int32
	var lT, ta, lU, tb, lV, tc, td, lW, cs, te, tf, bC, aL, tg, lX, th int32
	var ti, lY, eD, lZ, l3, l4, l5, aM, tj, l6, tk, tl, eE, tm, l7, l8 int32
	var eF, l9, ma, mb, eG, dp, dq, eH, eI, mc, md, me, mf, mg, mh, mi int32
	var mj, ct, cu, eJ, eK, mk, ml, mm, mn, eL, eM, mo, mp, t, u, v int32
	var w, mq, mr, ms, mt, mu, mv, eN, eO, mw, mx, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, my, dr, ds, dt, eY, eZ, e0, e1, e2, e3, mz, du int32
	var dv, cv, cw, cx, cy, cz, cA, cB, V, W, mA, cC, cD, cE, cF, e4 int32
	var mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, cG, aN, aO, au, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, mM, mN, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, e5, mO, mP, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, ab, G, ac, ad, ae, H, I, J, K, af, ag, ah, ai, aj, ak int32
	var al, dw, mQ, mR, mS, mT, mU, mV, dx, mW, mX, mY, mZ, m0, m1, m2 int32
	var m3, m4, bO, e6, bP, bQ, bR, bS, bT, bU, bV, bW, bX, m5, m6, m7 int32
	var m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn int32
	var no int32
	var tn, to, np, nq int64
	var tp float64
	_ = p5
	dy = 0
	nr = m.G0
	b = nr - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	dz = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[167])))
	bq = Fn10861(m, nu, b+16, 2)
	a = m.M
	if bq != 0 {
		goto b8
	}
	E = 0
	ab = E
	G = dy
	ac = E
	ad = E
	ae = 62
	H = E
	I = E
	J = E
	K = E
	af = E
	ag = E
	ah = E
	ai = E
	aj = E
	ak = E
	al = E
c:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dw == 0 {
		goto v
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mQ {
		goto v
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = mR
	if mR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
v:
	if G == 0 {
		goto w
	}
	mS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mS {
		goto w
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mT
	if mT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if H == 0 {
		goto x
	}
	mU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < mU {
		goto x
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mV
	if mV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dx == 0 {
		goto y
	}
	mW = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mW {
		goto y
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = mX
	if mX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
y:
	if I == 0 {
		goto z
	}
	mY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mY {
		goto z
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mZ
	if mZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	if J == 0 {
		goto A
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < m0 {
		goto A
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = m1
	if m1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	if K == 0 {
		goto B
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < m2 {
		goto B
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = m3
	if m3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	m4 = m.G1
	Fn10869(m, m4+91723, ae, m4+2645)
	a = m.M
	bO = ab
	e6 = 0
	bP = ac
	bQ = ad
	bR = af
	bS = ag
	bT = ah
	bU = ai
	bV = aj
	bW = ak
	bX = al
ak:
	if bX == 0 {
		goto C
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < m5 {
		goto C
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = m6
	if m6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
C:
	if bW == 0 {
		goto D
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < m7 {
		goto D
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = m8
	if m8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
D:
	if bP == 0 {
		goto E
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < m9 {
		goto E
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = na
	if na != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
E:
	if bV == 0 {
		goto F
	}
	nb = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < nb {
		goto F
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = nc
	if nc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
F:
	if bU == 0 {
		goto G
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nd {
		goto G
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ne
	if ne != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
G:
	if bT == 0 {
		goto H
	}
	nf = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nf {
		goto H
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ng
	if ng != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
H:
	if bO == 0 {
		goto I
	}
	nh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < nh {
		goto I
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ni
	if ni != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
I:
	if bQ == 0 {
		goto J
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < nj {
		goto J
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = nk
	if nk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
J:
	if bS == 0 {
		goto K
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < nl {
		goto K
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = nm
	if nm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
K:
	if bR == 0 {
		goto L
	}
	nn = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nn {
		goto L
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = no
	if no != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
L:
	m.G0 = b + 80
	return e6
b8:
	e7 = b + 20
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
	e8 = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nw
	dA = cR
	bY = cR
	bZ = cR
b9:
	nx = *(*int32)(unsafe.Add(a, uint32(b+16+dA<<2)))
	as = Fn10862(m, bq, nx)
	a = m.M
	if as == 0 {
		goto ca
	}
	cS = *(*int32)(unsafe.Add(a, uint32(as)))
	switch dA {
	case 0:
		goto cb
	case 1:
		goto cc
	default:
		dB = cS
		cT = bY
		cU = bZ
	}
cd:
	if 1073741823 < dB {
		e = cT
		c = cU
		goto n
	}
	fc = dB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fc
	if fc != 0 {
		e = cT
		c = cU
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	e = cT
	c = cU
n:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fe = 1
	ff = fd + fe
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ff
	if fd < fe {
		dA = ff
		bY = e
		bZ = c
		goto b9
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fg {
		goto al
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fh
	if fh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
al:
	fi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fi {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fi + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	ny = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nz = m.G12
	if ny != nz {
		av = 0
		cV = -2147483647
		cW = e7
		goto M
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fj {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fj + 1
cf:
	fk = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < fk {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = fk + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dC
	dD = 2
	dE = b + 16
	fl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fl {
		av = b0
		cV = dD
		cW = dE
		goto M
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fm
	if fm != 0 {
		av = b0
		cV = dD
		cW = dE
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	av = b0
	cV = dD
	cW = dE
M:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	cX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fn = 0
	aw = Fn10866(m, cX, cW, cV, fn)
	a = m.M
	if av == fn {
		goto N
	}
	fo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fo {
		goto N
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fp
	if fp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
N:
	fq = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fq {
		goto am
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = fr
	if fr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
am:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fs
	if aw != 0 {
		goto ch
	}
	S = 0
	ab = S
	G = fs
	ac = S
	ad = S
	ae = 64
	H = S
	I = S
	J = S
	K = S
	af = S
	ag = S
	ah = S
	ai = S
	aj = S
	ak = e
	al = c
	goto c
f:
	bN = 0
	ab = bN
	G = bD
	ac = bE
	ad = bN
	ae = bF
	H = bG
	I = bH
	J = bI
	K = bJ
	af = bK
	ag = bN
	ah = bN
	ai = bN
	aj = bN
	ak = bL
	al = bM
	goto c
O:
	e5 = 0
	mO = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < mO {
		bD = cH
		bE = cI
		bF = cJ
		bG = cK
		bH = cL
		bI = cM
		bJ = cN
		bK = e5
		bL = cP
		bM = cQ
		goto f
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = mP
	if mP != 0 {
		bD = cH
		bE = cI
		bF = cJ
		bG = cK
		bH = cL
		bI = cM
		bJ = cN
		bK = e5
		bL = cP
		bM = cQ
		goto f
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	bD = cH
	bE = cI
	bF = cJ
	bG = cK
	bH = cL
	bI = cM
	bJ = cN
	bK = e5
	bL = cP
	bM = cQ
	goto f
d:
	mM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mM {
		goto an
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mN
	if mN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
an:
	if aU != 0 {
		cH = aN
		cI = aO
		cJ = aP
		cK = aQ
		cL = aR
		cM = aS
		cN = aT
		cO = aU
		cP = aV
		cQ = aW
		goto O
	}
	bD = aN
	bE = aO
	bF = aP
	bG = aQ
	bH = aR
	bI = aS
	bJ = aT
	bK = 0
	bL = aV
	bM = aW
	goto f
ao:
	cG = 0
	aN = cG
	aO = mG
	au = mH
	aP = mI
	aQ = cG
	aR = cG
	aS = cG
	aT = mJ
	aU = cG
	aV = mK
	aW = mL
	goto d
ap:
	mF = 0
	mG = mF
	mH = mB
	mI = mC
	mJ = mF
	mK = mD
	mL = mE
	goto ao
ch:
	nA = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[168])))
	nB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if fu == 0 {
		goto ci
	}
	nC = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, aw, ft)
	a = m.M
	g = nC
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	if g != 0 {
		goto ck
	}
	mB = aw
	mC = 64
	mD = e
	mE = c
	goto ap
ca:
	mB = bq
	mC = 62
	mD = bY
	mE = bZ
	goto ap
aq:
	fb = cS + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = fb
	dB = fb
	cT = e9
	cU = fa
	goto cd
cc:
	if cS <= 1073741823 {
		e9 = as
		fa = bZ
		goto aq
	}
	e = as
	c = bZ
	goto n
cb:
	if cS < 1073741824 {
		e9 = bY
		fa = as
		goto aq
	}
	e = bY
	c = as
	goto n
ci:
	nD = m.Env.PyObject_GetAttr(m, aw, ft)
	a = m.M
	g = nD
	goto cj
ck:
	fv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fv {
		goto ar
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fw
	if fw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ar:
	fx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fx {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fx + 1
cl:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b1
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	br = m.Env.PyObject_VectorcallMethod(m, nF, b+16, int32(-2147483647), b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	fy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fy {
		goto as
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fz
	if fz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	dF = 66
	if br == 0 {
		V = b1
		W = dF
		goto b
	}
	fA = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[170])))
	dG = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[171])))
	nH = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, nG, dG, nH)
	a = m.M
	if b2 == 0 {
		goto cm
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fB {
		X = b2
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fB + 1
	X = b2
at:
	fE = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[170])))
	dH = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[172])))
	nM = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	b3 = m.Env.X_PyDict_GetItem_KnownHash(m, nL, dH, nM)
	a = m.M
	if b3 == 0 {
		goto cn
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fF {
		Y = b3
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fF + 1
	Y = b3
au:
	fI = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[170])))
	dI = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[173])))
	nR = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, nQ, dI, nR)
	a = m.M
	if b4 == 0 {
		goto co
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fJ {
		Z = b4
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fJ + 1
	Z = b4
av:
	fM = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[170])))
	dJ = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[174])))
	nW = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	b5 = m.Env.X_PyDict_GetItem_KnownHash(m, nV, dJ, nW)
	a = m.M
	if b5 == 0 {
		goto cp
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fN {
		aa = b5
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fN + 1
	aa = b5
aw:
	dK = 0
	am = m.Env.PySet_New(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	fQ = 66
	if am == dK {
		eY = Z
		eZ = X
		e0 = fQ
		e1 = aa
		e2 = dK
		e3 = Y
		goto P
	}
	fR = 0
	n0 = m.Env.PySet_Add(m, am, X)
	a = m.M
	if n0 < fR {
		eY = Z
		eZ = X
		e0 = fQ
		e1 = aa
		e2 = fR
		e3 = Y
		goto P
	}
	fS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fS {
		goto ax
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fT
	if fT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	fU = 0
	n1 = m.Env.PySet_Add(m, am, Y)
	a = m.M
	if fU <= n1 {
		goto cq
	}
	fV = 0
	cH = Z
	cI = g
	cJ = 66
	cK = aa
	cL = fU
	cM = fV
	cN = fV
	cO = Y
	cP = e
	cQ = c
	goto O
g:
	e4 = 0
	bD = cC
	bE = g
	bF = cD
	bG = cE
	bH = cF
	bI = e4
	bJ = e4
	bK = e4
	bL = e
	bM = c
	goto f
b:
	mA = 0
	cC = V
	cD = W
	cE = mA
	cF = mA
	goto g
cm:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto cr
	}
	nI = m.G22
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_GivenExceptionMatches(m, fC, nJ)
	a = m.M
	if nK == 0 {
		V = b1
		W = dF
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	fD = Fn10872(m, dG)
	a = m.M
	if fD == 0 {
		V = b1
		W = dF
		goto b
	}
	X = fD
	goto at
ay:
	mG = g
	mH = X
	mI = 66
	mJ = 0
	mK = e
	mL = c
	goto ao
cn:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto cs
	}
	nN = m.G22
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = m.Env.PyErr_GivenExceptionMatches(m, fG, nO)
	a = m.M
	if nP == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	fH = Fn10872(m, dH)
	a = m.M
	if fH == 0 {
		goto ay
	}
	Y = fH
	goto au
h:
	aN = 0
	aO = g
	au = cv
	aP = cw
	aQ = cx
	aR = cy
	aS = cz
	aT = cA
	aU = cB
	aV = e
	aW = c
	goto d
az:
	dv = 0
	cv = X
	cw = 66
	cx = dv
	cy = dv
	cz = dv
	cA = dv
	cB = Y
	goto h
co:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto ct
	}
	nS = m.G22
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = m.Env.PyErr_GivenExceptionMatches(m, fK, nT)
	a = m.M
	if nU == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	fL = Fn10872(m, dI)
	a = m.M
	if fL == 0 {
		goto az
	}
	Z = fL
	goto av
aA:
	du = 0
	aN = Z
	aO = g
	au = X
	aP = 66
	aQ = du
	aR = du
	aS = du
	aT = du
	aU = Y
	aV = e
	aW = c
	goto d
cp:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto cu
	}
	nX = m.G22
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = m.Env.PyErr_GivenExceptionMatches(m, fO, nY)
	a = m.M
	if nZ == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	fP = Fn10872(m, dJ)
	a = m.M
	if fP == 0 {
		goto aA
	}
	aa = fP
	goto aw
P:
	mz = 0
	aN = eY
	aO = g
	au = eZ
	aP = e0
	aQ = e1
	aR = mz
	aS = mz
	aT = e2
	aU = e3
	aV = e
	aW = c
	goto d
cq:
	fW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fW {
		goto aB
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fX
	if fX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	fY = 0
	cY = 66
	n2 = m.Env.PySet_Add(m, am, Z)
	a = m.M
	if n2 < fY {
		cC = Z
		cD = cY
		cE = aa
		cF = fY
		goto g
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fZ {
		goto aC
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f0
	if f0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	f1 = 0
	n3 = m.Env.PySet_Add(m, am, aa)
	a = m.M
	if n3 < f1 {
		dr = cY
		ds = aa
		dt = f1
		goto o
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f2 {
		goto aD
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f3
	if f3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	an = m.Env.PyNumber_And(m, br, am)
	a = m.M
	if an != 0 {
		goto cv
	}
	V = 0
	W = cY
	goto b
o:
	cC = 0
	cD = dr
	cE = ds
	cF = dt
	goto g
cv:
	f4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f4 {
		goto aE
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f5
	if f5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f6 {
		goto aF
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f7
	if f7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	n4 = m.G18
	if an == n4 {
		goto aG
	}
	n5 = m.G17
	if an == n5 {
		goto aG
	}
	n6 = m.G5
	if an != n6 {
		goto cw
	}
aG:
	n7 = m.G18
	ga = base.B2i32(an == n7)
cx:
	gb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gb {
		goto aH
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gc
	if gc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aH:
	if ga == 0 {
		goto cy
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[175])))
	gd = Fn10863(m, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gd
	b6 = 67
	if gd == cZ {
		eW = b6
		eX = cZ
		goto Q
	}
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[171])))
	L = Fn10863(m, ob)
	a = m.M
	if L != 0 {
		goto cz
	}
	gg = 0
cA:
	c1 = 0
	bD = gg
	bE = g
	bF = 68
	bG = cZ
	bH = c1
	bI = c1
	bJ = c1
	bK = c1
	bL = e
	bM = c
	goto f
cw:
	f8 = 0
	f9 = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if f9 < f8 {
		dr = cY
		ds = an
		dt = f8
		goto o
	}
	ga = f9
	goto cx
Q:
	my = 0
	cC = my
	cD = eW
	cE = eX
	cF = my
	goto g
cy:
	pD = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[176])))
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(pE)+76))
	if g8 == 0 {
		goto cB
	}
	pF = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, l0, g7, l1)
	a = m.M
	g9 = pF
cC:
	dZ = 0
	if dZ <= g9 {
		goto cD
	}
	V = dZ
	W = 72
	goto b
p:
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[172])))
	N = Fn10863(m, oq)
	a = m.M
	if N != 0 {
		goto cE
	}
	gk = 0
cF:
	dO = 0
	cH = gk
	cI = g
	cJ = 68
	cK = 0
	cL = dO
	cM = dO
	cN = dO
	cO = n
	cP = e
	cQ = c
	goto O
aI:
	if 1073741823 < dM {
		n = c2
		goto p
	}
	gh = dM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gh
	if gh != 0 {
		n = c2
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = c2
	goto p
cG:
	oo = *(*int32)(unsafe.Add(a, uint32(L)))
	dM = oo
	c2 = c0
	goto aI
cz:
	dL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	oc = m.G27
	if dL != oc {
		goto cH
	}
	ge = *(*int32)(unsafe.Add(a, uint32(L)))
	if ge <= 1073741823 {
		goto cI
	}
	n = L
	goto p
cH:
	od = m.G26
	if dL != od {
		goto cJ
	}
	oe = m.G26
	of = *(*int32)(unsafe.Add(a, uint32(oe)+44))
	og = m.T0[of].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	c0 = og
aJ:
	if c0 != 0 {
		goto cG
	}
	gg = L
	goto cA
cI:
	gf = ge + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = gf
	dM = gf
	c2 = L
	goto aI
cJ:
	oh = m.G10
	if dL == oh {
		oi = m.G10
		oj = *(*int32)(unsafe.Add(a, uint32(oi)+44))
		ok = m.T0[oj].(func(*base.Module, int32) int32)(m, L)
		a = m.M
		c0 = ok
		goto aJ
	}
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[177])))
	on = m.Env.PyObject_Format(m, L, om)
	a = m.M
	c0 = on
	goto aJ
q:
	ax = 0
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[173])))
	O = Fn10863(m, oF)
	a = m.M
	if O != 0 {
		goto cK
	}
	dQ = 0
	cv = r
	cw = 68
	cx = ax
	cy = dQ
	cz = dQ
	cA = dQ
	cB = n
	goto h
aK:
	if 1073741823 < dP {
		r = c4
		goto q
	}
	gl = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gl
	if gl != 0 {
		r = c4
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	r = c4
	goto q
cL:
	oD = *(*int32)(unsafe.Add(a, uint32(N)))
	c4 = c3
	dP = oD
	goto aK
cE:
	dN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	or = m.G27
	if dN != or {
		goto cM
	}
	gi = *(*int32)(unsafe.Add(a, uint32(N)))
	if gi <= 1073741823 {
		goto cN
	}
	r = N
	goto q
cM:
	os = m.G26
	if dN != os {
		goto cO
	}
	ot = m.G26
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+44))
	ov = m.T0[ou].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	c3 = ov
aL:
	if c3 != 0 {
		goto cL
	}
	gk = N
	goto cF
cN:
	gj = gi + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = gj
	c4 = N
	dP = gj
	goto aK
cO:
	ow = m.G10
	if dN == ow {
		ox = m.G10
		oy = *(*int32)(unsafe.Add(a, uint32(ox)+44))
		oz = m.T0[oy].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		c3 = oz
		goto aL
	}
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[177])))
	oC = m.Env.PyObject_Format(m, N, oB)
	a = m.M
	c3 = oC
	goto aL
cK:
	dR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	oG = m.G27
	if dR != oG {
		goto cP
	}
	gm = *(*int32)(unsafe.Add(a, uint32(O)))
	if gm <= 1073741823 {
		goto cQ
	}
	x = O
R:
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[174])))
	P = Fn10863(m, oU)
	a = m.M
	if P != 0 {
		goto cR
	}
	gq = 0
	cv = r
	cw = 68
	cx = ax
	cy = x
	cz = gq
	cA = gq
	cB = n
	goto h
aM:
	if 1073741823 < dS {
		x = c6
		goto R
	}
	gp = dS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gp
	if gp != 0 {
		x = c6
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	x = c6
	goto R
cP:
	oH = m.G26
	if dR != oH {
		goto cS
	}
	oI = m.G26
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+44))
	oK = m.T0[oJ].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	c5 = oK
aN:
	if c5 != 0 {
		goto cT
	}
	eY = O
	eZ = r
	e0 = 68
	e1 = ax
	e2 = 0
	e3 = n
	goto P
cQ:
	gn = gm + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = gn
	c6 = O
	dS = gn
	goto aM
cS:
	oL = m.G10
	if dR == oL {
		oM = m.G10
		oN = *(*int32)(unsafe.Add(a, uint32(oM)+44))
		oO = m.T0[oN].(func(*base.Module, int32) int32)(m, O)
		a = m.M
		c5 = oO
		goto aN
	}
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[177])))
	oR = m.Env.PyObject_Format(m, O, oQ)
	a = m.M
	c5 = oR
	goto aN
cT:
	oS = *(*int32)(unsafe.Add(a, uint32(O)))
	c6 = c5
	dS = oS
	goto aM
cR:
	dT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	oV = m.G27
	if dT != oV {
		goto cU
	}
	gr = *(*int32)(unsafe.Add(a, uint32(P)))
	if gr <= 1073741823 {
		goto cV
	}
	Q = P
S:
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[178])))
	ay = Fn10863(m, o9)
	a = m.M
	if ay != 0 {
		goto cW
	}
	cv = r
	cw = 69
	cx = ax
	cy = x
	cz = Q
	cA = 0
	cB = n
	goto h
aO:
	if 1073741823 < dU {
		Q = c8
		goto S
	}
	gu = dU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gu
	if gu != 0 {
		Q = c8
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	Q = c8
	goto S
cU:
	oW = m.G26
	if dT != oW {
		goto cX
	}
	oX = m.G26
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+44))
	oZ = m.T0[oY].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	c7 = oZ
aP:
	if c7 != 0 {
		goto cY
	}
	gt = 0
	aN = P
	aO = g
	au = r
	aP = 68
	aQ = ax
	aR = x
	aS = gt
	aT = gt
	aU = n
	aV = e
	aW = c
	goto d
cV:
	gs = gr + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = gs
	c8 = P
	dU = gs
	goto aO
cX:
	o0 = m.G10
	if dT == o0 {
		o1 = m.G10
		o2 = *(*int32)(unsafe.Add(a, uint32(o1)+44))
		o3 = m.T0[o2].(func(*base.Module, int32) int32)(m, P)
		a = m.M
		c7 = o3
		goto aP
	}
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[177])))
	o6 = m.Env.PyObject_Format(m, P, o5)
	a = m.M
	c7 = o6
	goto aP
cY:
	o7 = *(*int32)(unsafe.Add(a, uint32(P)))
	c8 = c7
	dU = o7
	goto aO
cW:
	pa = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[179])))
	pb = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if gw == 0 {
		goto cZ
	}
	pc = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, ay, gv)
	a = m.M
	F = pc
c0:
	if F != 0 {
		goto c1
	}
	aN = ay
	aO = g
	au = r
	aP = 69
	aQ = ax
	aR = x
	aS = Q
	aT = 0
	aU = n
	aV = e
	aW = c
	goto d
cZ:
	pd = m.Env.PyObject_GetAttr(m, ay, gv)
	a = m.M
	F = pd
	goto c0
c1:
	gx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gx {
		goto aQ
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gy
	if gy != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aQ:
	dV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	pe = m.G27
	if dV != pe {
		goto c2
	}
	gz = *(*int32)(unsafe.Add(a, uint32(F)))
	if gz <= 1073741823 {
		goto c3
	}
	ao = F
T:
	b7 = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pr
	gC = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gC
	ps = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ps
	pt = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pt
	pu = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pu
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	pv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	pw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	px = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	py = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	pz = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	gD = py + (px + (pw + pv)) + pz + 81
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	b8 = 25
	b9 = 31
	ca = 2
	cb = 7
	gF = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gG = *(*int32)(unsafe.Add(a, uint32(x)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gJ = gE<<(uint(b8)%32)>>(uint(b9)%32) + int32(uint32(gE)>>(uint(ca)%32))&cb | (gF<<(uint(b8)%32)>>(uint(b9)%32) + int32(uint32(gF)>>(uint(ca)%32))&cb | (gG<<(uint(b8)%32)>>(uint(b9)%32) + int32(uint32(gG)>>(uint(ca)%32))&cb | (gH<<(uint(b8)%32)>>(uint(b9)%32) + int32(uint32(gH)>>(uint(ca)%32))&cb | (gI<<(uint(b8)%32)>>(uint(b9)%32) + int32(uint32(gI)>>(uint(ca)%32))&cb))))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gJ
	cc = Fn10949(m, b+16, 11, gD, gJ)
	a = m.M
	if cc != 0 {
		goto c4
	}
	aN = ao
	aO = g
	au = r
	aP = 68
	aQ = ax
	aR = x
	aS = Q
	aT = 0
	aU = n
	aV = e
	aW = c
	goto d
aR:
	if 1073741823 < dW {
		ao = da
		goto T
	}
	gB = dW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gB
	if gB != 0 {
		ao = da
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ao = da
	goto T
c2:
	pf = m.G26
	if dV != pf {
		goto c5
	}
	pg = m.G26
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+44))
	pi = m.T0[ph].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	c9 = pi
aS:
	if c9 != 0 {
		goto c6
	}
	cv = r
	cw = 69
	cx = ax
	cy = x
	cz = Q
	cA = F
	cB = n
	goto h
c3:
	gA = gz + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = gA
	dW = gA
	da = F
	goto aR
c5:
	pj = m.G10
	if dV == pj {
		pk = m.G10
		pl = *(*int32)(unsafe.Add(a, uint32(pk)+44))
		pm = m.T0[pl].(func(*base.Module, int32) int32)(m, F)
		a = m.M
		c9 = pm
		goto aS
	}
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[177])))
	pp = m.Env.PyObject_Format(m, F, po)
	a = m.M
	c9 = pp
	goto aS
c6:
	pq = *(*int32)(unsafe.Add(a, uint32(F)))
	dW = pq
	da = c9
	goto aR
c4:
	gK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gK {
		goto aT
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gL
	if gL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aT:
	gM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gM {
		goto aU
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gN
	if gN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aU:
	gO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gO {
		goto aV
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gP
	if gP != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aV:
	gQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gQ {
		goto aW
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gR
	if gR != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aW:
	gS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gS {
		goto aX
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gT
	if gT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aX:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pA = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	pB = m.G12
	if pA == pB {
		goto c7
	}
	pC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cd = aX
	gY = -2147483647
	dX = pC
	gZ = b + 8
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	g0 = 0
	ce = Fn10866(m, cd, gZ, gY, g0)
	a = m.M
	Fn10851(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < g1 {
		goto aY
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = g2
	if g2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aY:
	g3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < g3 {
		goto aZ
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = g4
	if g4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aZ:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dY
	if ce == dY {
		eW = b6
		eX = dY
		goto Q
	}
	dd = 0
	Fn10950(m, ce, dd)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < g5 {
		V = dd
		W = b6
		goto b
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = g6
	if g6 != 0 {
		V = dd
		W = b6
		goto b
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	V = dd
	W = b6
	goto b
c7:
	db = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gU {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gU + 1
c9:
	gV = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gV {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gV + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dc
	gW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gW {
		goto a0
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gX
	if gX != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a0:
	cd = dc
	gY = 2
	dX = db
	gZ = b + 4
	goto c8
cB:
	pG = m.Env.PyObject_SetAttr(m, l0, g7, l1)
	a = m.M
	g9 = pG
	goto cC
cD:
	ha = 73
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		V = dZ
		W = ha
		goto b
	}
	pH = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[185])))
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(pI)+76))
	if hc == 0 {
		goto db
	}
	pJ = m.T0[hc].(func(*base.Module, int32, int32, int32) int32)(m, l0, hb, aY)
	a = m.M
	hd = pJ
dc:
	he = 0
	if hd < he {
		dr = ha
		ds = aY
		dt = he
		goto o
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hf {
		goto a1
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hg
	if hg != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a1:
	hh = 74
	hi = 0
	aZ = m.Env.PySet_New(m, hi)
	a = m.M
	if aZ != 0 {
		goto dd
	}
	hj = 0
	cC = hj
	cD = hh
	cE = hj
	cF = hi
	goto g
db:
	pK = m.Env.PyObject_SetAttr(m, l0, hb, aY)
	a = m.M
	hd = pK
	goto dc
dd:
	pL = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[186])))
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(pM)+76))
	if hl == 0 {
		goto de
	}
	pN = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, l0, hk, aZ)
	a = m.M
	hm = pN
df:
	hn = 0
	if hm < hn {
		dr = hh
		ds = aZ
		dt = hn
		goto o
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ho {
		goto a2
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hp
	if hp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a2:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[187])))
	hs = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[188])))
	pP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(pP)+76))
	if ht == 0 {
		goto dg
	}
	pQ = m.T0[ht].(func(*base.Module, int32, int32, int32) int32)(m, l0, hs, hr)
	a = m.M
	hu = pQ
dh:
	hv = 0
	if hv <= hu {
		goto di
	}
	V = hv
	W = 75
	goto b
de:
	pO = m.Env.PyObject_SetAttr(m, l0, hk, aZ)
	a = m.M
	hm = pO
	goto df
dg:
	pR = m.Env.PyObject_SetAttr(m, l0, hs, hr)
	a = m.M
	hu = pR
	goto dh
di:
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[189])))
	hy = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[190])))
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(pS)+76))
	if hz == 0 {
		goto dj
	}
	pT = m.T0[hz].(func(*base.Module, int32, int32, int32) int32)(m, l0, hy, hx)
	a = m.M
	hA = pT
dk:
	hB = 0
	if hB <= hA {
		goto dl
	}
	V = hB
	W = 76
	goto b
dj:
	pU = m.Env.PyObject_SetAttr(m, l0, hy, hx)
	a = m.M
	hA = pU
	goto dk
dl:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d0
	hC = 78
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[191])))
	az = Fn10863(m, pW)
	a = m.M
	if az == d0 {
		eW = hC
		eX = d0
		goto Q
	}
	pX = *(*int32)(unsafe.Add(a, uint32(az)+4))
	pY = m.G12
	if pX == pY {
		goto dm
	}
	a0 = az
	ch = 0
	de = -2147483647
	df = e7
U:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ch
	hH = 0
	T = Fn10866(m, a0, df, de, hH)
	a = m.M
	Fn10851(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hI {
		goto a3
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hJ
	if hJ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a3:
	d3 = 0
	if T == d3 {
		V = d3
		W = hC
		goto b
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto dn
	}
	ap = 0
	ab = ap
	G = d3
	ac = g
	ad = ap
	ae = 81
	H = ap
	I = ap
	J = ap
	K = ap
	af = ap
	ag = ap
	ah = ap
	ai = ap
	aj = T
	ak = e
	al = c
	goto c
dm:
	cf = *(*int32)(unsafe.Add(a, uint32(az)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(az)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hD {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hD + 1
do:
	hE = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hE {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hE + 1
dp:
	d1 = 2
	d2 = b + 16
	hF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hF {
		a0 = cf
		ch = cg
		de = d1
		df = d2
		goto U
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hG
	if hG != 0 {
		a0 = cf
		ch = cg
		de = d1
		df = d2
		goto U
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	a0 = cf
	ch = cg
	de = d1
	df = d2
	goto U
dn:
	pZ = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[192])))
	hK = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < hK {
		d5 = d4
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = hK + 1
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[192])))
	d5 = p1
dq:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hL
	p2 = m.G5
	if g != p2 {
		goto dr
	}
	hM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = hM + 20011
	p3 = m.G4
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = m.Env.PyErr_Format(m, p4, hM+124562, b)
	a = m.M
	p6 = m.G5
	hN = p6
	hO = 82
ds:
	aB = 0
	ab = aB
	G = hL
	ac = hN
	ad = aB
	ae = hO
	H = d5
	I = aB
	J = aB
	K = aB
	af = aB
	ag = aB
	ah = aB
	ai = i
	aj = T
	ak = e
	al = c
	goto c
dt:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	y = R
	z = R
	A = d5
	B = R
	C = R
	D = R
	d7 = R
	a1 = R
	o = y
	p = z
	f = A
	j = B
	s = C
	q = D
	aC = d7
	aq = a1
e:
	hP = 0
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qb = Fn10952(m, aA, p9, b+76, b+72, b+68, qa)
	a = m.M
	switch qb + 1 {
	case 0:
		ab = o
		G = R
		ac = g
		ad = p
		ae = d6
		H = f
		I = hP
		J = hP
		K = aA
		af = j
		ag = s
		ah = q
		ai = i
		aj = T
		ak = e
		al = c
		goto c
	case 1:
		goto du
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto V
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hQ {
		goto V
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hR
	if hR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hS
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == hS {
		goto W
	}
	hT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hT {
		goto W
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hU
	if hU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	hV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hV {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hV + 1
dv:
	if q == 0 {
		goto X
	}
	hW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hW {
		goto X
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hX
	if hX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	hY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qc = m.G26
	qd = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[193])))
	if hY != qc {
		goto dw
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d8&1 == 0 {
		goto dx
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hZ {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = hZ + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	U = bs
dz:
	jh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jh {
		goto a4
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ji
	if ji != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a4:
	rd = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[194])))
	re = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(re)+72))
	if jk == 0 {
		goto dA
	}
	rf = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, d, jj)
	a = m.M
	bd = rf
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	if bd == 0 {
		goto a5
	}
	rh = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[195])))
	ri = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(ri)+72))
	if jm == 0 {
		goto dC
	}
	rj = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, d, jl)
	a = m.M
	be = rj
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	if be == 0 {
		goto a5
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jn {
		goto a6
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jo
	if jo != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jp = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jp {
		goto a7
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jq
	if jq != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a7:
	if bd != be {
		goto dE
	}
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[196])))
	eo = Fn10863(m, rm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eo
	if eo != 0 {
		h = eo
		goto a8
	}
	eN = 84
	eO = U
a9:
	mw = 0
	eP = R
	eQ = eN
	eR = eO
	eS = mw
	eT = mw
	eU = j
	eV = s
ba:
	ab = k
	G = eP
	ac = g
	ad = d
	ae = eQ
	H = eR
	I = eS
	J = eT
	K = aA
	af = eU
	ag = eV
	ah = f
	ai = i
	aj = T
	ak = e
	al = c
	goto c
dr:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[197])))
	aA = Fn10951(m, g, 0, p8, b+4, b+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d6 = 82
	if aA != 0 {
		goto dt
	}
	hN = g
	hO = d6
	goto ds
a5:
	mx = 0
	eP = R
	eQ = 83
	eR = U
	eS = mx
	eT = mx
	eU = j
	eV = s
	goto ba
bb:
	eP = mr
	eQ = ms
	eR = U
	eS = mt
	eT = mu
	eU = mv
	eV = h
	goto ba
Y:
	mq = 0
	mr = R
	ms = 88
	mt = mq
	mu = mq
	mv = j
	goto bb
a:
	mr = t
	ms = u
	mt = v
	mu = w
	mv = l
	goto bb
bc:
	t = mo
	u = 89
	v = mp
	w = 0
	goto a
bd:
	mo = R
	mp = 0
	goto bc
Z:
	t = eL
	u = 92
	v = eM
	w = 0
	goto a
be:
	eL = 0
	eM = di
	goto Z
bf:
	eL = aG
	eM = mn
	goto Z
bg:
	t = ml
	u = 94
	v = mm
	w = 0
	goto a
bh:
	ml = bi
	mm = mk
	goto bg
aa:
	t = eJ
	u = 97
	v = eK
	w = 0
	goto a
dF:
	eJ = 0
	eK = dm
	goto aa
du:
	h4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h4 {
		goto bi
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h5
	if h5 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bi:
	h6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h6 {
		goto bj
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h7
	if h7 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bj:
	if aq != 0 {
		goto r
	}
	qn = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[188])))
	qo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(qo)+72))
	if h9 == 0 {
		goto dG
	}
	qp = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, l0, h8)
	a = m.M
	a3 = qp
dH:
	ia = 111
	if a3 == 0 {
		cn = ia
		goto i
	}
	ib = 0
	ic = m.Env.PyDict_Contains(m, i, a3)
	a = m.M
	if ic < ib {
		ck = ia
		cl = a3
		cm = ib
		goto j
	}
	id = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < id {
		goto bk
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ie
	if ie != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bk:
	if ic != 1 {
		goto r
	}
	ig = 112
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[171])))
	a4 = Fn10863(m, qs)
	a = m.M
	if a4 == 0 {
		cn = ig
		goto i
	}
	qt = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[188])))
	qu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(qu)+76))
	if ii == 0 {
		goto dI
	}
	qv = m.T0[ii].(func(*base.Module, int32, int32, int32) int32)(m, l0, ih, a4)
	a = m.M
	ij = qv
dJ:
	ik = 0
	if ij < ik {
		ck = ig
		cl = a4
		cm = ik
		goto j
	}
	il = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < il {
		goto r
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = im
	if im != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	if aC != 0 {
		goto s
	}
	qx = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[190])))
	qy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	io = *(*int32)(unsafe.Add(a, uint32(qy)+72))
	if io == 0 {
		goto dK
	}
	qz = m.T0[io].(func(*base.Module, int32, int32) int32)(m, l0, in)
	a = m.M
	a5 = qz
dL:
	ip = 115
	if a5 == 0 {
		cn = ip
		goto i
	}
	iq = 0
	ir = m.Env.PyDict_Contains(m, i, a5)
	a = m.M
	if ir < iq {
		ck = ip
		cl = a5
		cm = iq
		goto j
	}
	is = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < is {
		goto bl
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = it
	if it != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bl:
	if ir != 1 {
		goto s
	}
	iu = 116
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[172])))
	a6 = Fn10863(m, qC)
	a = m.M
	if a6 == 0 {
		cn = iu
		goto i
	}
	qD = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[190])))
	qE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(qE)+76))
	if iw == 0 {
		goto dM
	}
	qF = m.T0[iw].(func(*base.Module, int32, int32, int32) int32)(m, l0, iv, a6)
	a = m.M
	ix = qF
dN:
	iy = 0
	if ix < iy {
		ck = iu
		cl = a6
		cm = iy
		goto j
	}
	iz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iz {
		goto s
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iA
	if iA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
s:
	if aq != 0 {
		goto t
	}
	d9 = 120
	ci = 0
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[198])))
	a7 = Fn10863(m, qI)
	a = m.M
	if a7 == ci {
		goto bm
	}
	qJ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[196])))
	bt = Fn10863(m, qK)
	a = m.M
	if bt == 0 {
		co = ci
		cp = d9
		cq = a7
		goto k
	}
	ea = Fn10864(m, a7, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ea
	if ea == 0 {
		eh = ci
		ei = a7
		ej = bt
		goto bn
	}
	iB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iB {
		goto bo
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iC
	if iC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bo:
	iD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iD {
		goto bp
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iE
	if iE != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bp:
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = ea
	qL = m.G5
	iF = *(*int32)(unsafe.Add(a, uint32(qL)))
	if 1073741823 < iF {
		goto dO
	}
	qM = m.G5
	*(*int32)(unsafe.Add(a, uint32(qM))) = iF + 1
dO:
	qN = m.G5
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = qN
	qO = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[188])))
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(qP)+72))
	if iH == 0 {
		goto dP
	}
	qQ = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, l0, iG)
	a = m.M
	a8 = qQ
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	if a8 != 0 {
		goto dR
	}
	eh = ci
	ei = 0
	ej = at
bn:
	je = 0
	ab = o
	G = eh
	ac = g
	ad = p
	ae = d9
	H = ei
	I = je
	J = je
	K = ej
	af = j
	ag = s
	ah = q
	ai = i
	aj = T
	ak = e
	al = c
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	if a2 != 0 {
		U = a2
		goto dz
	}
	eN = d6
	eO = f
	goto a9
dS:
	h2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h0 != 0 {
		goto dT
	}
	h3 = h2
dU:
	qm = m.Env.PyLong_FromLong(m, h3+1)
	a = m.M
	a2 = qm
	goto l
dw:
	qj = m.G10
	if hY != qj {
		goto dV
	}
	tp = *(*float64)(unsafe.Add(a, uint32(f)+8))
	qk = m.Env.PyFloat_FromDouble(m, base.F64_add(tp, float64(1)))
	a = m.M
	a2 = qk
	goto l
dx:
	h0 = d8 & 2
	h1 = int32(uint32(d8) >> 3)
	if h1 == 1 {
		goto dS
	}
	if h1 != 2 {
		goto dW
	}
	tn = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	to = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	np = tn<<30 | to
	if h0 != 0 {
		goto dX
	}
	nq = np
dY:
	qe = m.Env.PyLong_FromLongLong(m, nq+1)
	a = m.M
	a2 = qe
	goto l
dW:
	qf = m.G26
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+48))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = m.T0[qh].(func(*base.Module, int32, int32) int32)(m, f, bs)
	a = m.M
	a2 = qi
	goto l
dX:
	nq = 0 - np
	goto dY
dV:
	ql = m.Env.PyNumber_Add(m, f, bs)
	a = m.M
	a2 = ql
	goto l
dT:
	h3 = 0 - h2
	goto dU
ab:
	jg = 0
	ab = o
	G = ek
	ac = g
	ad = p
	ae = el
	H = em
	I = en
	J = jg
	K = jg
	af = j
	ag = s
	ah = q
	ai = i
	aj = T
	ak = e
	al = c
	goto c
k:
	ek = co
	el = cp
	em = cq
	en = 0
	goto ab
i:
	jf = 0
	co = jf
	cp = cn
	cq = jf
	goto k
j:
	ek = 0
	el = ck
	em = cl
	en = cm
	goto ab
dG:
	qq = m.Env.PyObject_GetAttr(m, l0, h8)
	a = m.M
	a3 = qq
	goto dH
dI:
	qw = m.Env.PyObject_SetAttr(m, l0, ih, a4)
	a = m.M
	ij = qw
	goto dJ
dK:
	qA = m.Env.PyObject_GetAttr(m, l0, in)
	a = m.M
	a5 = qA
	goto dL
dM:
	qG = m.Env.PyObject_SetAttr(m, l0, iv, a6)
	a = m.M
	ix = qG
	goto dN
bm:
	co = ci
	cp = d9
	cq = 0
	goto k
t:
	if aC != 0 {
		goto u
	}
	bu = 124
	dg = 0
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[199])))
	a9 = Fn10863(m, qU)
	a = m.M
	if a9 != 0 {
		goto dZ
	}
	iN = 0
	ek = iN
	el = bu
	em = iN
	en = dg
	goto ab
dP:
	qR = m.Env.PyObject_GetAttr(m, l0, iG)
	a = m.M
	a8 = qR
	goto dQ
dR:
	iI = 0
	qS = m.Env.PyDict_SetItem(m, i, a8, at)
	a = m.M
	if !(iI <= qS) {
		eh = 0
		ei = iI
		ej = at
		goto bn
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iJ {
		goto bq
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iK
	if iK != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iL {
		goto t
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iM
	if iM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto t
ac:
	eg = 0
	ab = o
	G = eg
	ac = g
	ad = p
	ae = bu
	H = eg
	I = ef
	J = eg
	K = a9
	af = j
	ag = s
	ah = q
	ai = i
	aj = T
	ak = e
	al = c
	goto c
u:
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i1 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i1 + 1
d0:
	q7 = m.G17
	q8 = m.G18
	if aq != 0 {
		goto d1
	}
	bb = q7
d2:
	i2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < i2 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = i2 + 1
d3:
	q9 = m.G17
	ra = m.G18
	if aC != 0 {
		goto d4
	}
	bc = q9
d5:
	i3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < i3 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = i3 + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bb
	cj = m.Env.PyObject_VectorcallMethod(m, rc, b+16, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	Fn10851(m, l0)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < i4 {
		goto br
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = i5
	if i5 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
br:
	i6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < i6 {
		goto bs
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = i7
	if i7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bs:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i8
	if cj != 0 {
		goto d7
	}
	co = i8
	cp = 126
	cq = 0
	goto k
dZ:
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[196])))
	eb = Fn10863(m, qW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eb
	if eb == 0 {
		ef = dg
		goto ac
	}
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[196])))
	ec = Fn10863(m, qY)
	a = m.M
	if ec == 0 {
		ef = dg
		goto ac
	}
	aD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	if aD == 0 {
		iO = 0
		ab = o
		G = iO
		ac = g
		ad = p
		ae = bu
		H = ec
		I = dg
		J = iO
		K = a9
		af = j
		ag = s
		ah = q
		ai = i
		aj = T
		ak = e
		al = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = ec
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = eb
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ed
	ee = Fn10864(m, a9, aD)
	a = m.M
	if ee == ed {
		ef = ed
		goto ac
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iP {
		goto bt
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iQ
	if iQ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bt:
	iR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iR {
		goto bu
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iS
	if iS != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bu:
	aE = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	if aE == 0 {
		co = 0
		cp = bu
		cq = ee
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = ee
	qZ = m.G5
	iT = *(*int32)(unsafe.Add(a, uint32(qZ)))
	if 1073741823 < iT {
		goto d8
	}
	q0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(q0))) = iT + 1
d8:
	q1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = q1
	q2 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[190])))
	q3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(q3)+72))
	if iV == 0 {
		goto d9
	}
	q4 = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, l0, iU)
	a = m.M
	ba = q4
ea:
	if ba == 0 {
		cn = bu
		goto i
	}
	iW = 0
	q6 = m.Env.PyDict_SetItem(m, i, ba, aE)
	a = m.M
	if q6 < iW {
		ck = bu
		cl = ba
		cm = iW
		goto j
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iX {
		goto bv
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iY
	if iY != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bv:
	iZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iZ {
		goto u
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = i0
	if i0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto u
d9:
	q5 = m.Env.PyObject_GetAttr(m, l0, iU)
	a = m.M
	ba = q5
	goto ea
d1:
	bb = q8
	goto d2
d4:
	bc = ra
	goto d5
d7:
	i9 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < i9 {
		goto bw
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ja
	if ja != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jb = m.G5
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < jc {
		bO = o
		e6 = jb
		bP = g
		bQ = p
		bR = j
		bS = s
		bT = q
		bU = i
		bV = T
		bW = e
		bX = c
		goto ak
	}
	jd = m.G5
	*(*int32)(unsafe.Add(a, uint32(jd))) = jc + 1
	bO = o
	e6 = jd
	bP = g
	bQ = p
	bR = j
	bS = s
	bT = q
	bU = i
	bV = T
	bW = e
	bX = c
	goto ak
dA:
	rg = m.Env.PyObject_GetAttr(m, d, jj)
	a = m.M
	bd = rg
	goto dB
dC:
	rk = m.Env.PyObject_GetAttr(m, d, jl)
	a = m.M
	be = rk
	goto dD
a8:
	Fn10851(m, s)
	a = m.M
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jr
	rn = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[201])))
	ro = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(ro)+72))
	if jt == jr {
		goto eb
	}
	rp = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, d, js)
	a = m.M
	bf = rp
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	if bf == 0 {
		goto Y
	}
	rr = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[195])))
	rs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(rs)+72))
	if jv == 0 {
		goto ed
	}
	rt = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, d, ju)
	a = m.M
	bv = rt
ee:
	if bv == 0 {
		goto Y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jw {
		goto bx
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jx
	if jx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jy {
		goto by
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jz
	if jz != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
by:
	if bf != bv {
		goto ef
	}
	jA = m.G52
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < jB {
		l = jA
		goto bz
	}
	jC = m.G52
	*(*int32)(unsafe.Add(a, uint32(jC))) = jB + 1
	l = jC
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	if j == 0 {
		goto ad
	}
	jF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jF {
		goto ad
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jG
	if jG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	rz = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[202])))
	rA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(rA)+72))
	if jI == 0 {
		goto eg
	}
	rB = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, d, jH)
	a = m.M
	er = rB
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = er
	if er == 0 {
		goto bd
	}
	rD = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[203])))
	rE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(rE)+72))
	if jK == 0 {
		goto ei
	}
	rF = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, c, jJ)
	a = m.M
	bg = rF
ej:
	if bg == 0 {
		goto bd
	}
	jL = 0
	dh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jM = Fn10953(m, dh, bg)
	a = m.M
	if jL <= jM {
		goto ek
	}
	mo = bg
	mp = jL
	goto bc
dE:
	ep = Fn10864(m, T, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ep
	if ep != 0 {
		h = ep
		goto a8
	}
	eN = 86
	eO = U
	goto a9
eb:
	rq = m.Env.PyObject_GetAttr(m, d, js)
	a = m.M
	bf = rq
	goto ec
ed:
	ru = m.Env.PyObject_GetAttr(m, d, ju)
	a = m.M
	bv = ru
	goto ee
ef:
	rv = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[201])))
	rw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(rw)+72))
	if jE == 0 {
		goto el
	}
	rx = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, d, jD)
	a = m.M
	eq = rx
em:
	if eq == 0 {
		goto Y
	}
	l = eq
	goto bz
el:
	ry = m.Env.PyObject_GetAttr(m, d, jD)
	a = m.M
	eq = ry
	goto em
eg:
	rC = m.Env.PyObject_GetAttr(m, d, jH)
	a = m.M
	er = rC
	goto eh
ei:
	rG = m.Env.PyObject_GetAttr(m, c, jJ)
	a = m.M
	bg = rG
	goto ej
ek:
	jN = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < jN {
		goto bA
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = jO
	if jO != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	jP = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jP {
		goto bB
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jQ
	if jQ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bB:
	if jM == 0 {
		goto en
	}
	rH = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[185])))
	rI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(rI)+72))
	if jS == 0 {
		goto eo
	}
	rJ = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, l0, jR)
	a = m.M
	bh = rJ
ep:
	if bh != 0 {
		goto eq
	}
	jT = 0
	jV = jT
	jW = jT
er:
	t = jV
	u = 90
	v = jW
	w = 0
	goto a
ae:
	goto dF
m:
	y = k
	z = d
	A = U
	B = l
	C = h
	D = f
	d7 = ct
	a1 = cu
	o = y
	p = z
	f = A
	j = B
	s = C
	q = D
	aC = d7
	aq = a1
	goto e
en:
	r2 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[202])))
	r3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(r3)+72))
	if ks == 0 {
		goto es
	}
	r4 = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, d, kr)
	a = m.M
	bi = r4
et:
	kt = 0
	if bi != 0 {
		goto eu
	}
	ml = 0
	mm = kt
	goto bg
eo:
	rK = m.Env.PyObject_GetAttr(m, l0, jR)
	a = m.M
	bh = rK
	goto ep
ev:
	jX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jX {
		goto bC
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jY
	if jY != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bC:
	aF = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aF != 0 {
		goto ew
	}
	jZ = 0
	j3 = jZ
	j4 = jZ
ex:
	t = j3
	u = 91
	v = j4
	w = 0
	goto a
eq:
	jU = 0
	rL = m.Env.PyObject_SetItem(m, bh, f, k)
	a = m.M
	if jU <= rL {
		goto ev
	}
	jV = bh
	jW = jU
	goto er
ey:
	j5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < j5 {
		goto bD
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = j6
	if j6 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bD:
	di = 0
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[198])))
	bw = Fn10863(m, rO)
	a = m.M
	if bw == di {
		goto be
	}
	rP = m.G27
	es = Fn10864(m, bw, rP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	if es != 0 {
		goto ez
	}
	eL = bw
	eM = di
	goto Z
ew:
	j0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j0 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = j0 + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = h
	j1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < j1 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = j1 + 1
eB:
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = l
	j2 = 0
	rM = m.Env.PyDict_SetItem(m, i, k, aF)
	a = m.M
	if j2 <= rM {
		goto ey
	}
	j3 = aF
	j4 = j2
	goto ex
ez:
	j7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < j7 {
		goto bE
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = j8
	if j8 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bE:
	aG = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aG == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = es
	rQ = m.G5
	j9 = *(*int32)(unsafe.Add(a, uint32(rQ)))
	if 1073741823 < j9 {
		goto eC
	}
	rR = m.G5
	*(*int32)(unsafe.Add(a, uint32(rR))) = j9 + 1
eC:
	rS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = rS
	rT = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[173])))
	bx = Fn10863(m, rU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	if bx == 0 {
		mn = di
		goto bf
	}
	ka = 0
	rV = m.Env.PyDict_SetItem(m, i, bx, aG)
	a = m.M
	if rV < ka {
		mn = ka
		goto bf
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kb {
		goto bF
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = kc
	if kc != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	kd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kd {
		goto bG
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ke
	if ke != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bG:
	rW = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[186])))
	rX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(rX)+72))
	if kg == 0 {
		goto eD
	}
	rY = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, l0, kf)
	a = m.M
	ar = rY
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	if ar != 0 {
		goto eF
	}
	kh = 0
	kn = kh
	ko = kh
eG:
	t = kn
	u = 93
	v = ko
	w = 0
	goto a
eD:
	rZ = m.Env.PyObject_GetAttr(m, l0, kf)
	a = m.M
	ar = rZ
	goto eE
eH:
	kp = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kp {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		goto e
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kq
	if kq != 0 {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	ct = aC
	cu = aq
	goto m
eF:
	ki = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ki {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ki + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[204])))
	kj = 0
	dj = m.Env.PyObject_VectorcallMethod(m, r1, b+16, int32(-2147483646), kj)
	a = m.M
	Fn10851(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kk {
		goto bH
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kl
	if kl != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bH:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = km
	if dj != 0 {
		goto eH
	}
	kn = 0
	ko = km
	goto eG
es:
	r5 = m.Env.PyObject_GetAttr(m, d, kr)
	a = m.M
	bi = r5
	goto et
eu:
	r6 = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[205])))
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(r7)+72))
	if kv == 0 {
		goto eJ
	}
	r8 = m.T0[kv].(func(*base.Module, int32, int32) int32)(m, c, ku)
	a = m.M
	bj = r8
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	if bj == 0 {
		mk = kt
		goto bh
	}
	kw = 0
	kx = Fn10953(m, bi, bj)
	a = m.M
	if kx < kw {
		mk = kw
		goto bh
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ky {
		goto bI
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kz
	if kz != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bI:
	kA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kA {
		goto bJ
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kB
	if kB != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bJ:
	if kx == 0 {
		goto eL
	}
	sa = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[185])))
	sb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(sb)+72))
	if kD == 0 {
		goto eM
	}
	sc = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, l0, kC)
	a = m.M
	dk = sc
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	if dk != 0 {
		goto eO
	}
	kE = 0
	kF = kE
	kG = kE
eP:
	t = kF
	u = 95
	v = kG
	w = 0
	goto a
eJ:
	r9 = m.Env.PyObject_GetAttr(m, c, ku)
	a = m.M
	bj = r9
	goto eK
eL:
	sq = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[202])))
	sr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(sr)+72))
	if kY == 0 {
		goto eQ
	}
	ss = m.T0[kY].(func(*base.Module, int32, int32) int32)(m, d, kX)
	a = m.M
	ew = ss
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ew
	kZ = 0
	if ew == kZ {
		goto bK
	}
	su = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[206])))
	sv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(sv)+72))
	if k1 == 0 {
		goto eS
	}
	sw = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, c, k0)
	a = m.M
	bk = sw
eT:
	if bk == 0 {
		goto bK
	}
	k2 = 0
	dn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k3 = Fn10953(m, dn, bk)
	a = m.M
	if k2 <= k3 {
		goto eU
	}
	mi = bk
	mj = k2
eV:
	t = mi
	u = 98
	v = mj
	w = 0
	goto a
eM:
	sd = m.Env.PyObject_GetAttr(m, l0, kC)
	a = m.M
	dk = sd
	goto eN
eW:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kH = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < kH {
		goto bL
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = kI
	if kI != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bL:
	dl = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl
	if dl == 0 {
		kL = et
		goto eX
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kJ {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = kJ + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = h
	kK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kK {
		by = dl
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = kK + 1
	sf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	by = sf
eZ:
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = l
	dm = 0
	sg = m.Env.PyDict_SetItem(m, i, k, by)
	a = m.M
	if dm <= sg {
		goto e0
	}
	kL = dm
eX:
	kM = 0
	t = kM
	u = 96
	v = kL
	w = kM
	goto a
eO:
	et = 0
	se = m.Env.PyObject_SetItem(m, dk, f, k)
	a = m.M
	if et <= se {
		goto eW
	}
	kF = 0
	kG = et
	goto eP
e0:
	kN = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kN {
		goto bM
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kO
	if kO != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bM:
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[198])))
	bz = Fn10863(m, si)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	if bz == 0 {
		goto ae
	}
	sj = m.G27
	ev = Fn10864(m, bz, sj)
	a = m.M
	if ev == 0 {
		goto ae
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kP {
		goto bN
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = kQ
	if kQ != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bN:
	aH = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	if aH == 0 {
		eJ = ev
		eK = dm
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = ev
	sk = m.G5
	kR = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < kR {
		goto e1
	}
	sl = m.G5
	*(*int32)(unsafe.Add(a, uint32(sl))) = kR + 1
e1:
	sm = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = sm
	sn = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[174])))
	bA = Fn10863(m, so)
	a = m.M
	if bA == 0 {
		goto ae
	}
	kS = 0
	sp = m.Env.PyDict_SetItem(m, i, bA, aH)
	a = m.M
	if !(kS <= sp) {
		eJ = bA
		eK = kS
		goto aa
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < kT {
		goto bO
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = kU
	if kU != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bO:
	kV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kV {
		goto bP
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kW
	if kW != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ct = aC
	cu = aq
	goto m
eQ:
	st = m.Env.PyObject_GetAttr(m, d, kX)
	a = m.M
	ew = st
	goto eR
bK:
	mi = 0
	mj = kZ
	goto eV
eS:
	sx = m.Env.PyObject_GetAttr(m, c, k0)
	a = m.M
	bk = sx
	goto eT
eU:
	k4 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < k4 {
		goto bQ
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = k5
	if k5 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < k6 {
		goto bR
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = k7
	if k7 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bR:
	if k3 == 0 {
		goto e2
	}
	aI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aI != 0 {
		goto e3
	}
	k8 = 0
	lc = k8
	ld = k8
e4:
	t = lc
	u = 99
	v = ld
	w = 0
	goto a
e2:
	sz = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[202])))
	sA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(sA)+72))
	if lh == 0 {
		goto e5
	}
	sB = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, d, lg)
	a = m.M
	bl = sB
e6:
	li = 0
	if bl != 0 {
		goto e7
	}
	mg = 0
	mh = li
e8:
	t = mg
	u = 100
	v = mh
	w = 0
	goto a
e9:
	le = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < le {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		goto e
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lf
	if lf != 0 {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ct = aC
	cu = aq
	goto m
e3:
	k9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < k9 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = k9 + 1
fa:
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = h
	la = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < la {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = la + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = l
	lb = 0
	sy = m.Env.PyDict_SetItem(m, i, k, aI)
	a = m.M
	if lb <= sy {
		goto e9
	}
	lc = aI
	ld = lb
	goto e4
e5:
	sC = m.Env.PyObject_GetAttr(m, d, lg)
	a = m.M
	bl = sC
	goto e6
e7:
	sD = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[207])))
	sE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(sE)+72))
	if lk == 0 {
		goto fc
	}
	sF = m.T0[lk].(func(*base.Module, int32, int32) int32)(m, c, lj)
	a = m.M
	bm = sF
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	if bm == 0 {
		mf = li
		goto bS
	}
	ll = 0
	lm = Fn10953(m, bl, bm)
	a = m.M
	if lm < ll {
		mf = ll
		goto bS
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ln {
		goto bT
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lo
	if lo != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bT:
	lp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lp {
		goto bU
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lq
	if lq != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bU:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lr
	if lm == lr {
		goto fe
	}
	sH = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[188])))
	sI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(sI)+76))
	if lt == 0 {
		goto ff
	}
	sJ = m.T0[lt].(func(*base.Module, int32, int32, int32) int32)(m, l0, ls, k)
	a = m.M
	lu = sJ
fg:
	do = 0
	if do <= lu {
		goto fh
	}
	mc = 101
	md = do
fi:
	me = 0
	t = me
	u = mc
	v = md
	w = me
	goto a
fc:
	sG = m.Env.PyObject_GetAttr(m, c, lj)
	a = m.M
	bm = sG
	goto fd
bS:
	mg = bl
	mh = mf
	goto e8
af:
	t = eH
	u = 102
	v = eI
	w = 0
	goto a
ag:
	eH = 0
	eI = do
	goto af
fe:
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[208])))
	if sV == 0 {
		goto bV
	}
	sW = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[202])))
	sX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(sX)+72))
	if lF == 0 {
		goto fj
	}
	sY = m.T0[lF].(func(*base.Module, int32, int32) int32)(m, d, lE)
	a = m.M
	bn = sY
fk:
	eA = 0
	if bn == eA {
		eG = eA
		goto ah
	}
	s0 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[209])))
	s1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(s1)+72))
	if lH == 0 {
		goto fl
	}
	s2 = m.T0[lH].(func(*base.Module, int32, int32) int32)(m, c, lG)
	a = m.M
	bo = s2
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	if bo == 0 {
		mb = eA
		goto bW
	}
	lI = 0
	lJ = Fn10953(m, bn, bo)
	a = m.M
	if lJ < lI {
		mb = lI
		goto bW
	}
	lK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < lK {
		goto bX
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = lL
	if lL != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bX:
	lM = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lM {
		goto bY
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lN
	if lN != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if lJ != 0 {
		goto bV
	}
	s4 = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[202])))
	s5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(s5)+72))
	if lP == 0 {
		goto fn
	}
	s6 = m.T0[lP].(func(*base.Module, int32, int32) int32)(m, d, lO)
	a = m.M
	bp = s6
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	eB = 0
	if bp == eB {
		eG = eB
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	cr = m.Env.PyTuple_FromArray(m, b+16, int32(1))
	a = m.M
	if cr == 0 {
		eG = eB
		goto ah
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lQ {
		goto bZ
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = lR
	if lR != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bZ:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eC
	s8 = m.G57
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	Fn10950(m, s9, cr)
	a = m.M
	lS = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lS {
		goto b0
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lT
	if lT != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	dp = eC
	dq = 0
ai:
	t = dp
	u = 105
	v = dq
	w = 0
	goto a
ff:
	sK = m.Env.PyObject_SetAttr(m, l0, ls, k)
	a = m.M
	lu = sK
	goto fg
fh:
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[210])))
	bB = Fn10863(m, sM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	if bB == 0 {
		goto ag
	}
	aJ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aJ == 0 {
		goto ag
	}
	lv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lv {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lv + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = h
	sN = m.G52
	lw = *(*int32)(unsafe.Add(a, uint32(sN)))
	if 1073741823 < lw {
		goto fq
	}
	sO = m.G52
	*(*int32)(unsafe.Add(a, uint32(sO))) = lw + 1
fq:
	sP = m.G52
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = sP
	ex = Fn10864(m, bB, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ex
	if ex == 0 {
		eH = aJ
		eI = do
		goto af
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < lx {
		goto b1
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ly
	if ly != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	lz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lz {
		goto b2
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lA
	if lA != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
b2:
	aK = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aK == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = ex
	sQ = m.G5
	lB = *(*int32)(unsafe.Add(a, uint32(sQ)))
	if 1073741823 < lB {
		goto fr
	}
	sR = m.G5
	*(*int32)(unsafe.Add(a, uint32(sR))) = lB + 1
fr:
	sS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = sS
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ey
	sT = m.Env.PyDict_SetItem(m, i, k, aK)
	a = m.M
	if !(ey <= sT) {
		eH = aK
		eI = ey
		goto af
	}
	ez = 1
	lC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lC {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		a1 = ez
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		aq = a1
		goto e
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lD
	if lD != 0 {
		y = k
		z = d
		A = U
		B = l
		C = h
		D = f
		a1 = ez
		o = y
		p = z
		f = A
		j = B
		s = C
		q = D
		aq = a1
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ct = aC
	cu = ez
	goto m
ah:
	dp = 0
	dq = eG
	goto ai
bW:
	dp = bn
	dq = mb
	goto ai
b0:
	dp = eC
	dq = 0
	goto ai
bV:
	ta = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[190])))
	tb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(tb)+76))
	if lV == 0 {
		goto fs
	}
	tc = m.T0[lV].(func(*base.Module, int32, int32, int32) int32)(m, l0, lU, k)
	a = m.M
	lW = tc
ft:
	cs = 0
	if cs <= lW {
		goto fu
	}
	mc = 106
	md = cs
	goto fi
fj:
	sZ = m.Env.PyObject_GetAttr(m, d, lE)
	a = m.M
	bn = sZ
	goto fk
fl:
	s3 = m.Env.PyObject_GetAttr(m, c, lG)
	a = m.M
	bo = s3
	goto fm
fn:
	s7 = m.Env.PyObject_GetAttr(m, d, lO)
	a = m.M
	bp = s7
	goto fo
fs:
	td = m.Env.PyObject_SetAttr(m, l0, lU, k)
	a = m.M
	lW = td
	goto ft
fu:
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[199])))
	bC = Fn10863(m, tf)
	a = m.M
	if bC == 0 {
		eF = cs
		goto aj
	}
	aL = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	if aL == 0 {
		goto b3
	}
	tg = m.G27
	lX = *(*int32)(unsafe.Add(a, uint32(tg)))
	if 1073741823 < lX {
		goto fv
	}
	th = m.G27
	*(*int32)(unsafe.Add(a, uint32(th))) = lX + 1
fv:
	ti = m.G27
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = ti
	lY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lY {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lY + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = h
	eD = Fn10864(m, bC, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD
	if eD == 0 {
		goto b3
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lZ {
		goto b4
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = l3
	if l3 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
b4:
	l4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < l4 {
		goto b5
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = l5
	if l5 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
b5:
	aM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	if aM == 0 {
		eF = cs
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = eD
	tj = m.G5
	l6 = *(*int32)(unsafe.Add(a, uint32(tj)))
	if 1073741823 < l6 {
		goto fx
	}
	tk = m.G5
	*(*int32)(unsafe.Add(a, uint32(tk))) = l6 + 1
fx:
	tl = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = tl
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	tm = m.Env.PyDict_SetItem(m, i, k, aM)
	a = m.M
	if tm < eE {
		eF = eE
		goto aj
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < l7 {
		goto b6
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = l8
	if l8 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ct = 1
	cu = aq
	goto m
b7:
	t = l9
	u = 107
	v = ma
	w = 0
	goto a
aj:
	l9 = 0
	ma = eF
	goto b7
b3:
	l9 = bC
	ma = cs
	goto b7
}
func Fn11711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var nn, b, eE, no, np, nq, eF, nr, eG, ns, nt, T, nu, eH, nv, eI int32
	var nw, nx, ar, eJ, eK, eL, ny, nz, bL, eM, eN, eO, eP, cL, nA, nB int32
	var nC, eQ, nD, eR, nE, nF, U, nG, eS, nH, eT, nI, nJ, as, eU, eV int32
	var eW, eX, nK, dk, nL, bM, eY, eZ, nM, nN, nO, e0, bh, e1, e2, e3 int32
	var e4, nP, nQ, nR, cM, nS, nT, cN, nU, nV, H, nW, e5, nX, e6, nY int32
	var nZ, t, dl, dm, n0, e7, e8, n1, n2, n3, n4, n5, n6, n7, n8, n9 int32
	var oa, ob, cO, e9, fa, oc, dn, cP, fb, I, od, fc, oe, fd, of, og int32
	var u, do, oh, fe, ff, oi, oj, ok, ol, om, on, oo, op, oq, or, os int32
	var cQ, fg, ot, dp, cR, fh, Q, dq, ou, ov, ow, fi, ox, oy, fj, fk int32
	var fl, fm, fn, bN, fo, fp, fq, fr, oz, oA, dr, ds, fs, ft, fu, fv int32
	var fw, dt, bO, fx, bP, fy, fz, fA, fB, bi, fC, fD, oB, fE, oC, fF int32
	var oD, oE, J, oF, oG, oH, oI, fG, fH, fI, fJ, fK, fL, oJ, fM, oK int32
	var fN, oL, oM, bj, fO, oN, oO, k, fP, fQ, fR, fS, fT, oP, oQ, fU int32
	var fV, cS, fW, oR, fX, du, fY, fZ, bQ, oS, oT, oU, oV, dv, f0, f1 int32
	var f2, oW, oX, oY, cT, f3, dw, f4, f5, dx, f6, bR, bS, f7, f8, y int32
	var f9, ga, gb, oZ, dy, at, bT, gc, o0, o1, gd, ge, gf, gg, gh, z int32
	var s, gi, gj, o2, o3, o4, o5, gk, gl, cU, gm, gn, gp, gq, gr, o6 int32
	var gs, gt, o7, o8, o9, gu, d, c, pa, gv, pb, dz, pc, bU, gw, gx int32
	var pd, pe, pf, pg, ph, gy, R, pi, gz, pj, gA, pk, pl, bk, pm, gB int32
	var pn, po, dA, dB, gC, gD, gE, gF, gG, gH, bV, bl, gI, S, gJ, gK int32
	var gL, gM, gN, gO, pp, pq, pr, ps, pt, gP, pu, gQ, gR, gS, pv, gT int32
	var pw, gU, px, py, K, pz, pA, pB, pC, pD, gV, pE, pF, gW, pG, gX int32
	var pH, pI, aa, gY, pJ, dC, pK, bW, gZ, g0, pL, pM, pN, g1, au, g2 int32
	var g3, g4, g5, g6, g7, g8, pO, pP, i, g9, ha, hb, pQ, pR, hc, hd int32
	var cV, he, pS, hf, dD, hg, hh, bX, pT, pU, pV, pW, dE, hi, hj, hk int32
	var pX, pY, pZ, cW, hl, dF, hm, hn, ho, dG, bY, bZ, hp, hq, A, hr int32
	var hs, p0, dH, av, b0, p1, p2, ht, hu, hv, hw, hx, ab, ac, hy, hz int32
	var hA, hB, p3, hC, p4, hD, p5, p6, ad, hE, p7, dI, p8, b1, hF, hG int32
	var p9, qa, qb, hH, aw, hI, hJ, hK, hL, hM, hN, hO, qc, qd, n, hP int32
	var hQ, hR, qe, qf, hS, hT, cX, hU, qg, hV, dJ, hW, hX, b2, qh, qi int32
	var qj, qk, dK, hY, hZ, h0, ql, qm, qn, cY, h1, dL, h2, h3, dM, h4 int32
	var b3, b4, h5, h6, B, h7, h8, qo, dN, ax, b5, qp, qq, h9, ia, ib int32
	var ic, id, ay, az, ie, ig, qr, ih, qs, ii, qt, qu, ae, ij, qv, dO int32
	var qw, b6, ik, il, qx, qy, qz, im, aA, in, io, ip, iq, ir, is, it int32
	var qA, qB, l, iu, iv, iw, qC, qD, ix, iy, cZ, iz, qE, iA, dP, iB int32
	var iC, b7, qF, qG, qH, qI, dQ, iD, iE, iF, qJ, qK, qL, c0, iG, dR int32
	var iH, iI, dS, iJ, b8, b9, iK, iL, C, iM, iN, qM, dT, aB, ca, iO int32
	var qN, qO, iP, iQ, iR, iS, iT, aC, aD, iU, iV, qP, iW, qQ, iX, qR int32
	var qS, af, qT, qU, bm, iY, iZ, i0, i1, i2, i3, i4, qV, qW, j, i5 int32
	var qX, qY, i6, i7, c1, i8, qZ, i9, dU, ja, jb, cb, q0, q1, q2, q3 int32
	var dV, jc, jd, je, q4, q5, q6, c2, jf, dW, jg, jh, dX, ji, cc, cd int32
	var jj, jk, D, jl, jm, q7, dY, ag, ce, q8, q9, jn, jo, jp, jq, jr int32
	var aE, aF, js, jt, ra, ju, rb, jv, rc, rd, ah, jw, re, rf, bn, jx int32
	var jy, jz, jA, jB, jC, c3, rg, jD, rh, jE, ri, rj, bo, rk, rl, o int32
	var jF, jG, jH, rm, rn, jI, jJ, c4, jK, ro, jL, dZ, jM, jN, cf, rp int32
	var rq, rr, rs, d0, jO, jP, jQ, rt, ru, rv, c5, jR, d1, jS, jT, d2 int32
	var jU, cg, ch, jV, jW, E, jX, jY, rw, d3, ai, ci, rx, ry, jZ, j0 int32
	var j1, j2, j3, aG, aH, j4, j5, rz, rA, p, j6, rB, rC, j7, j8, c6 int32
	var j9, rD, ka, d4, kb, kc, cj, rE, rF, rG, rH, d5, kd, ke, kf, rI int32
	var rJ, rK, c7, kg, d6, kh, ki, d7, kj, ck, cl, kk, kl, F, km, kn int32
	var rL, d8, aI, cm, rM, rN, ko, kp, kq, kr, ks, aJ, aK, kt, ku, cn int32
	var co, L, N, h, q, rO, rP, rQ, rR, kv, kw, rS, kx, rT, ky, rU int32
	var rV, O, rW, rX, rY, rZ, kz, kA, kB, kC, kD, kE, r0, kF, r1, kG int32
	var r2, r3, bp, kH, r4, r5, kI, r, kJ, kK, kL, kM, kN, r6, r7, kO int32
	var kP, c8, kQ, r8, kR, d9, kS, kT, cp, r9, sa, sb, sc, ea, kU, kV int32
	var kW, sd, se, sf, c9, kX, eb, kY, kZ, k0, ec, cq, cr, k1, k2, G int32
	var k3, k4, sg, ed, aj, cs, k5, sh, si, k6, k7, k8, k9, la, ct, cu int32
	var lb, lc, ld, le, lf, lg, lh, li, sj, ee, ef, lj, aL, cv, da, lk int32
	var ll, lm, eg, eh, ln, lo, lp, lq, sk, ei, ej, lr, ls, lt, lu, lv int32
	var sl, lw, lx, sm, sn, so, ek, el, ly, lz, lA, lB, lC, sp, lD, lE int32
	var sq, sr, ss, db, dc, dd, lF, lG, lH, st, lI, lJ, su, sv, sw, lK int32
	var lL, lM, lN, lO, lP, lQ, lR, sx, lS, lT, em, lU, lV, lW, lX, lY int32
	var lZ, l5, l6, sy, sz, sA, en, eo, bq, br, bs, bt, bu, l7, l8, l9 int32
	var ma, mb, mc, md, me, sB, mf, mg, sC, sD, sE, mh, mi, mj, mk, cw int32
	var cx, cy, ml, mm, mn, sF, mo, sG, mp, sH, sI, P, sJ, sK, sL, sM int32
	var sN, mq, sO, sP, sQ, sR, V, sS, sT, sU, ak, sV, sW, ep, eq, mr int32
	var ms, mt, mu, er, cz, mv, mw, mx, cA, my, mz, sX, sY, sZ, es, et int32
	var mA, mB, mC, mD, cB, eu, mE, mF, ev, mG, mH, mI, mJ, s0, s1, de int32
	var s2, mK, s3, mL, W, X, Y, Z, al, am, an, ao, cC, cD, cE, cF int32
	var cG, aM, aN, aO, aP, aQ, ew, ex, ey, ez, eA, eB, aR, aS, ap, aT int32
	var aU, aV, aW, mM, mN, mO, mP, mQ, mR, mS, mT, s4, mU, s5, mV, s6 int32
	var s7, bv, s8, mW, s9, ta, tb, mX, mY, mZ, m0, tc, eC, m1, td, te int32
	var tf, tg, m2, m3, df, eD, m4, m5, m6, m7, bw, bx, by, bz, bA, bB int32
	var m8, m9, aX, aY, aZ, a0, a1, cH, aq, bC, bD, bE, bF, bG, bH, na int32
	var nb, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, nc, nd, dg int32
	var be, dh, di, bf, ne, nf, ng, nh, e, f, g, v, w, x, ni, bI int32
	var bJ, bK, cI, cJ, cK, nj, nk, bg, dj, nl, nm int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oV, oY, o9, pW, pZ, qk, qn, qI, qL, q3, q6, rs, rv, rH, rK, sc
	_, _, _, _, _, _ = sf, so, ss, sw, sA, sE
	nn = m.G0
	b = nn - 384
	m.G0 = b
	eE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < eE {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eE + 1
cq:
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[211])))
	if np == 0 {
		goto P
	}
	nq = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[212])))
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if eG == 0 {
		goto cr
	}
	ns = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, l0, eF)
	a = m.M
	T = ns
cs:
	if T != 0 {
		goto ct
	}
	e = l1
	f = 0
	g = 853
a:
	v = e
	w = f
	x = g
b:
	ni = m.G1
	Fn11507(m, ni+60666, x, ni+2541)
	a = m.M
	bI = v
	bJ = w
	bK = 0
q:
	if bJ == 0 {
		bg = bI
		dj = bK
		goto E
	}
	cI = bI
	cJ = bJ
	cK = bK
Q:
	nj = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < nj {
		bg = cI
		dj = cK
		goto E
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = nk
	if nk != 0 {
		bg = cI
		dj = cK
		goto E
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	bg = cI
	dj = cK
E:
	if bg == 0 {
		goto F
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nl {
		goto F
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = nm
	if nm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
F:
	m.G0 = b + 384
	return dj
r:
	if bf == 0 {
		goto G
	}
	ne = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ne {
		goto G
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = nf
	if nf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	if be == 0 {
		goto H
	}
	ng = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ng {
		goto H
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nh
	if nh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
H:
	e = dg
	f = di
	g = dh
	goto a
l:
	nc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nc {
		dg = a8
		be = a9
		dh = bb
		di = bc
		bf = bd
		goto r
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = nd
	if nd != 0 {
		dg = a8
		be = a9
		dh = bb
		di = bc
		bf = bd
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	dg = a8
	be = a9
	dh = bb
	di = bc
	bf = bd
	goto r
g:
	if a4 == 0 {
		dg = a2
		be = a3
		dh = a5
		di = a6
		bf = a7
		goto r
	}
	a8 = a2
	a9 = a3
	ba = a4
	bb = a5
	bc = a6
	bd = a7
	goto l
h:
	na = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < na {
		goto R
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nb
	if nb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	a2 = bC
	a3 = bD
	a4 = bE
	a5 = bF
	a6 = bG
	a7 = bH
	goto g
i:
	cH = 0
	if aX == cH {
		a2 = aY
		a3 = cH
		a4 = aZ
		a5 = a0
		a6 = a1
		a7 = cH
		goto g
	}
	aq = aX
	bC = aY
	bD = cH
	bE = aZ
	bF = a0
	bG = a1
	bH = cH
	goto h
s:
	m8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < m8 {
		aX = bw
		aY = bx
		aZ = by
		a0 = bz
		a1 = bB
		goto i
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = m9
	if m9 != 0 {
		aX = bw
		aY = bx
		aZ = by
		a0 = bz
		a1 = bB
		goto i
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aX = bw
	aY = bx
	aZ = by
	a0 = bz
	a1 = bB
	goto i
S:
	m7 = 0
	bw = m7
	bx = l1
	by = m4
	bz = m5
	bA = m6
	bB = m7
	goto s
T:
	m4 = 0
	m5 = 855
	m6 = as
	goto S
U:
	e = l1
	f = 0
	g = cN
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(df))) = m2 + 1
	*(*int32)(unsafe.Add(a, uint32(eD)+20)) = df
	cI = m3
	cJ = df
	cK = eD
	goto Q
W:
	mR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mR {
		goto X
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mS
	if mS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	if mQ == 0 {
		goto cu
	}
	mT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mT {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mT + 1
cv:
	s4 = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[218])))
	s5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(s5)+72))
	if mV == 0 {
		goto cw
	}
	s6 = m.T0[mV].(func(*base.Module, int32, int32) int32)(m, l0, mU)
	a = m.M
	bv = s6
cx:
	s8 = m.G5
	if bv != 0 {
		goto cy
	}
	mW = 0
	a8 = s8
	a9 = mW
	ba = l0
	bb = 874
	bc = c
	bd = mW
	goto l
Y:
	mP = 0
	a8 = mO
	a9 = mP
	ba = V
	bb = 878
	bc = c
	bd = mP
	goto l
j:
	mM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mM {
		goto Z
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mN
	if mN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Z:
	if aV == 0 {
		aX = aR
		aY = aS
		aZ = aT
		a0 = aU
		a1 = aW
		goto i
	}
	bw = aR
	bx = aS
	by = aT
	bz = aU
	bA = aV
	bB = aW
	goto s
I:
	aR = ew
	aS = ex
	ap = ey
	aT = 0
	aU = ez
	aV = eA
	aW = eB
	goto j
f:
	ew = 0
	ex = aM
	ey = aN
	ez = aO
	eA = aP
	eB = aQ
	goto I
P:
	nC = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[212])))
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if eR == 0 {
		goto cz
	}
	nE = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, l0, eQ)
	a = m.M
	U = nE
cA:
	if U != 0 {
		goto cB
	}
	e = l1
	f = 0
	g = 855
	goto a
cr:
	nt = m.Env.PyObject_GetAttr(m, l0, eF)
	a = m.M
	T = nt
	goto cs
ct:
	nu = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[213])))
	nv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(nv)+72))
	if eI == 0 {
		goto cC
	}
	nw = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, T, eH)
	a = m.M
	ar = nw
cD:
	if ar != 0 {
		goto cE
	}
	eJ = 0
	aM = l1
	aN = T
	aO = 853
	aP = eJ
	aQ = eJ
	goto f
cC:
	nx = m.Env.PyObject_GetAttr(m, T, eH)
	a = m.M
	ar = nx
	goto cD
cE:
	eK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eK {
		goto aa
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eL
	if eL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[219])))
	bL = Fn11493(m, nz)
	a = m.M
	if bL == 0 {
		m4 = 0
		m5 = 853
		m6 = ar
		goto S
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eM {
		goto ab
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eN
	if eN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	eO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eO {
		goto ac
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = eP
	if eP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ac:
	if ar != bL {
		goto P
	}
	cL = 0
	nA = m.G57
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	Fn11542(m, nB, cL, cL, cL)
	a = m.M
	e = l1
	f = cL
	g = 853
	goto a
cz:
	nF = m.Env.PyObject_GetAttr(m, l0, eQ)
	a = m.M
	U = nF
	goto cA
cB:
	nG = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[213])))
	nH = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(nH)+72))
	if eT == 0 {
		goto cF
	}
	nI = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, U, eS)
	a = m.M
	as = nI
cG:
	if as != 0 {
		goto cH
	}
	eU = 0
	aM = l1
	aN = U
	aO = 855
	aP = eU
	aQ = eU
	goto f
cF:
	nJ = m.Env.PyObject_GetAttr(m, U, eS)
	a = m.M
	as = nJ
	goto cG
cH:
	eV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eV {
		goto ad
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eW
	if eW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	eX = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[214])))
	dk = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[215])))
	nL = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, nK, dk, nL)
	a = m.M
	if bM == 0 {
		goto cI
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eY {
		bh = bM
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eY + 1
	bh = bM
ae:
	e1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e1 {
		goto af
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = e2
	if e2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
af:
	e3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e3 {
		goto ag
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e4
	if e4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ag:
	if as != bh {
		goto cJ
	}
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[211])))
	if nQ == 0 {
		goto ah
	}
	nR = m.G5
	if l4 != nR {
		goto ah
	}
	cM = 0
	nS = m.G57
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	Fn11542(m, nT, cM, cM, cM)
	a = m.M
	e = l1
	f = cM
	g = 856
	goto a
cI:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto cK
	}
	nM = m.G22
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_GivenExceptionMatches(m, eZ, nN)
	a = m.M
	if nO == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	e0 = Fn11510(m, dk)
	a = m.M
	if e0 == 0 {
		goto T
	}
	bh = e0
	goto ae
cJ:
	oB = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[216])))
	oC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if fF == 0 {
		goto cL
	}
	oD = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, l0, fE)
	a = m.M
	J = oD
cM:
	if J != 0 {
		goto cN
	}
	e = l1
	f = 0
	g = 863
	goto a
ah:
	cN = 857
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[220])))
	H = Fn11493(m, nV)
	a = m.M
	if H == 0 {
		goto U
	}
	nW = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[221])))
	nX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if e6 == 0 {
		goto cO
	}
	nY = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, l0, e5)
	a = m.M
	t = nY
cP:
	dl = 0
	if t != 0 {
		goto cQ
	}
	e9 = 0
cR:
	fa = 0
	aq = H
	bC = l1
	bD = fa
	bE = e9
	bF = 858
	bG = dl
	bH = fa
	goto h
cO:
	nZ = m.Env.PyObject_GetAttr(m, l0, e5)
	a = m.M
	t = nZ
	goto cP
t:
	od = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[222])))
	oe = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if fd == 0 {
		goto cS
	}
	of = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, l4, fc)
	a = m.M
	u = of
cT:
	if u != 0 {
		goto cU
	}
	fg = 0
cV:
	aq = H
	bC = l1
	bD = 0
	bE = fg
	bF = 859
	bG = dl
	bH = I
	goto h
ai:
	if 1073741823 < dn {
		I = cP
		goto t
	}
	fb = dn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fb
	if fb != 0 {
		I = cP
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	I = cP
	goto t
cW:
	oc = *(*int32)(unsafe.Add(a, uint32(t)))
	dn = oc
	cP = cO
	goto ai
cQ:
	dm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	n0 = m.G27
	if dm != n0 {
		goto cX
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if e7 <= 1073741823 {
		goto cY
	}
	I = t
	goto t
cX:
	n1 = m.G26
	if dm != n1 {
		goto cZ
	}
	n2 = m.G26
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+44))
	n4 = m.T0[n3].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	cO = n4
aj:
	if cO != 0 {
		goto cW
	}
	e9 = t
	goto cR
cY:
	e8 = e7 + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = e8
	dn = e8
	cP = t
	goto ai
cZ:
	n5 = m.G10
	if dm == n5 {
		n6 = m.G10
		n7 = *(*int32)(unsafe.Add(a, uint32(n6)+44))
		n8 = m.T0[n7].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		cO = n8
		goto aj
	}
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[223])))
	ob = m.Env.PyObject_Format(m, t, oa)
	a = m.M
	cO = ob
	goto aj
cS:
	og = m.Env.PyObject_GetAttr(m, l4, fc)
	a = m.M
	u = og
	goto cT
u:
	dq = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ow
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = I
	fi = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = Q
	ox = *(*int32)(unsafe.Add(a, uint32(I)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	fk = 25
	fl = 31
	fm = 2
	fn = 7
	bN = Fn11688(m, b+352, 5, ox+oy+103, fj<<(uint(fk)%32)>>(uint(fl)%32)+int32(uint32(fj)>>(uint(fm)%32))&fn|(fi<<(uint(fk)%32)>>(uint(fl)%32)+int32(uint32(fi)>>(uint(fm)%32))&fn))
	a = m.M
	if bN != 0 {
		goto c0
	}
	aq = H
	bC = l1
	bD = Q
	bE = 0
	bF = 858
	bG = dl
	bH = I
	goto h
ak:
	if 1073741823 < dp {
		Q = cR
		goto u
	}
	fh = dp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fh
	if fh != 0 {
		Q = cR
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	Q = cR
	goto u
c1:
	ot = *(*int32)(unsafe.Add(a, uint32(u)))
	dp = ot
	cR = cQ
	goto ak
cU:
	do = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oh = m.G27
	if do != oh {
		goto c2
	}
	fe = *(*int32)(unsafe.Add(a, uint32(u)))
	if fe <= 1073741823 {
		goto c3
	}
	Q = u
	goto u
c2:
	oi = m.G26
	if do != oi {
		goto c4
	}
	oj = m.G26
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+44))
	ol = m.T0[ok].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	cQ = ol
al:
	if cQ != 0 {
		goto c1
	}
	fg = u
	goto cV
c3:
	ff = fe + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ff
	dp = ff
	cR = u
	goto ak
c4:
	om = m.G10
	if do == om {
		on = m.G10
		oo = *(*int32)(unsafe.Add(a, uint32(on)+44))
		op = m.T0[oo].(func(*base.Module, int32) int32)(m, u)
		a = m.M
		cQ = op
		goto al
	}
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[223])))
	os = m.Env.PyObject_Format(m, u, or)
	a = m.M
	cQ = os
	goto al
c0:
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fo {
		goto am
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fp
	if fp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	fq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fq {
		goto an
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fr
	if fr != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	oz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oA = m.G12
	if oz == oA {
		goto c5
	}
	fw = b + 380
	dt = 0
	bO = H
	fx = -2147483647
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = bN
	bP = Fn11494(m, bO, fw, fx, 0)
	a = m.M
	Fn11476(m, dt)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fy {
		goto ao
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fz
	if fz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ao:
	fA = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fA {
		goto ap
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fB
	if fB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ap:
	if bP == 0 {
		goto U
	}
	bi = 0
	Fn11542(m, bP, bi, bi, bi)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fC {
		e = l1
		f = bi
		g = cN
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fD
	if fD != 0 {
		e = l1
		f = bi
		g = cN
		goto a
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	e = l1
	f = bi
	g = cN
	goto a
c5:
	dr = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < fs {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = fs + 1
c7:
	ft = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < ft {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = ft + 1
c8:
	fu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fu {
		goto aq
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fv
	if fv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	fw = b + 376
	dt = ds
	bO = dr
	fx = 2
	goto c6
cL:
	oE = m.Env.PyObject_GetAttr(m, l0, fE)
	a = m.M
	J = oE
	goto cM
cN:
	oF = m.G18
	if J == oF {
		goto ar
	}
	oG = m.G17
	if J == oG {
		goto ar
	}
	oH = m.G5
	if J != oH {
		goto c9
	}
ar:
	oI = m.G18
	fI = base.B2i32(J == oI)
da:
	fJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fJ {
		goto as
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fK
	if fK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	if fI != 0 {
		goto db
	}
	d = l1
	c = 0
dc:
	pa = m.G5
	if d != pa {
		goto at
	}
	gv = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[214])))
	dz = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[227])))
	pc = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, pb, dz, pc)
	a = m.M
	if bU == 0 {
		goto dd
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gw {
		R = bU
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = gw + 1
	R = bU
au:
	pi = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[212])))
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(pj)+72))
	if gA == 0 {
		goto de
	}
	pk = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, l0, gz)
	a = m.M
	bk = pk
df:
	pm = m.G5
	if bk != 0 {
		goto dg
	}
	gB = 0
	a8 = pm
	a9 = gB
	ba = R
	bb = 869
	bc = c
	bd = gB
	goto l
m:
	aM = cC
	aN = cD
	aO = cF
	aP = cG
	aQ = cE
	goto f
d:
	cC = al
	cD = am
	cE = an
	cF = ao
	cG = 0
	goto m
e:
	if X == 0 {
		e = W
		f = Y
		g = Z
		goto a
	}
	al = W
	am = X
	an = Y
	ao = Z
	goto d
c9:
	fG = 0
	fH = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if fG <= fH {
		fI = fH
		goto da
	}
	W = l1
	X = J
	Y = fG
	Z = 863
	goto e
av:
	mm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < mm {
		goto aw
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mn
	if mn != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aw:
	if ml == 0 {
		goto dh
	}
	sF = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[218])))
	sG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(sG)+72))
	if mp == 0 {
		goto di
	}
	sH = m.T0[mp].(func(*base.Module, int32, int32) int32)(m, l0, mo)
	a = m.M
	P = sH
dj:
	sJ = m.G5
	if P != 0 {
		goto dk
	}
	v = sJ
	w = c
	x = 873
	goto b
n:
	a8 = d
	a9 = cw
	ba = cx
	bb = cy
	bc = c
	bd = 0
	goto l
ax:
	cw = 0
	cx = aa
	cy = 880
	goto n
ay:
	aR = 0
	aS = d
	ap = mh
	aT = mi
	aU = mj
	aV = mk
	aW = c
	goto j
az:
	md = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < md {
		goto aA
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = me
	if me != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aA:
	sB = Fn11646(m)
	a = m.M
	if sB != 0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = mc
	mf = m.G1
	if av != 0 {
		goto dm
	}
	mg = 27538
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = mf + mg
	sC = m.G9
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = m.Env.PyErr_Format(m, sD, mf+52812, b+288)
	a = m.M
dl:
	a2 = d
	a3 = 0
	a4 = av
	a5 = 881
	a6 = c
	a7 = 0
	goto g
aB:
	bw = mb
	bx = d
	by = l8
	bz = l9
	bA = ma
	bB = c
	goto s
aC:
	al = d
	am = ad
	an = c
	ao = 882
	goto d
k:
	l7 = 0
	aq = bq
	bC = br
	bD = l7
	bE = bs
	bF = bt
	bG = bu
	bH = l7
	goto h
J:
	bq = n
	br = d
	bs = en
	bt = eo
	bu = c
	goto k
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lU
	l5 = m.G1
	if lX != 0 {
		goto do
	}
	l6 = 124857
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l5 + l6
	sy = m.G9
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	sA = m.Env.PyErr_Format(m, sz, l5+52812, b+32)
	a = m.M
	W = lV
	X = lW
	Y = lY
	Z = lZ
	goto e
aE:
	lU = lS
	lV = d
	lW = em
	lX = base.B2i32(em == 0)
	lY = c
	lZ = lT
	goto aD
aF:
	lP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lP {
		goto aG
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lQ
	if lQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	lR = 883
	sx = Fn11646(m)
	a = m.M
	if sx == 0 {
		lS = lO
		lT = lR
		em = ax
		goto aE
	}
	W = d
	X = ax
	Y = c
	Z = lR
	goto e
aH:
	aR = 0
	aS = d
	ap = lN
	aT = lM
	aU = lK
	aV = lL
	aW = c
	goto j
aI:
	bq = ae
	br = d
	bs = 0
	bt = 884
	bu = c
	goto k
aJ:
	lG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lG {
		goto aK
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lH
	if lH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	st = Fn11646(m)
	a = m.M
	if st != 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = lF
	lI = m.G1
	if aB != 0 {
		goto dr
	}
	lJ = 27538
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lI + lJ
	su = m.G9
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = m.Env.PyErr_Format(m, sv, lI+52812, b+240)
	a = m.M
dq:
	aX = aB
	aY = d
	aZ = 0
	a0 = 885
	a1 = c
	goto i
v:
	a2 = d
	a3 = 0
	a4 = dd
	a5 = db
	a6 = c
	a7 = dc
	goto g
aL:
	lz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lz {
		goto aM
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lA
	if lA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aM:
	lB = 887
	lC = 0
	sp = Fn11646(m)
	a = m.M
	if sp != 0 {
		db = lB
		dc = lC
		dd = ag
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ly
	lD = m.G1
	if ag != 0 {
		goto dt
	}
	lE = 27538
du:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lD + lE
	sq = m.G9
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = m.Env.PyErr_Format(m, sr, lD+52812, b+192)
	a = m.M
	db = lB
	dc = lC
	dd = ag
	goto v
K:
	bq = o
	br = d
	bs = ek
	bt = el
	bu = c
	goto k
aN:
	ls = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ls {
		goto aO
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lt
	if lt != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aO:
	lu = 889
	lv = 0
	sl = Fn11646(m)
	a = m.M
	if sl != 0 {
		db = lu
		dc = lv
		dd = ai
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lr
	lw = m.G1
	if ai != 0 {
		goto dv
	}
	lx = 27538
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lw + lx
	sm = m.G9
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_Format(m, sn, lw+52812, b+144)
	a = m.M
	db = lu
	dc = lv
	dd = ai
	goto v
L:
	bq = p
	br = d
	bs = ei
	bt = ej
	bu = c
	goto k
aP:
	lo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lo {
		goto aQ
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lp
	if lp != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aQ:
	lq = 892
	sk = Fn11646(m)
	a = m.M
	if sk == 0 {
		lS = ln
		lT = lq
		em = aI
		goto aE
	}
	W = d
	X = aI
	Y = c
	Z = lq
	goto e
aR:
	*(*int32)(unsafe.Add(a, uint32(eh)+20)) = eg
	cI = lm
	cJ = eg
	cK = eh
	goto Q
db:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fL {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fL + 1
dx:
	oJ = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[216])))
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(oK)+72))
	if fN == 0 {
		goto dy
	}
	oL = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, l0, fM)
	a = m.M
	bj = oL
dz:
	if bj != 0 {
		goto dA
	}
	fO = 0
	bq = l0
	br = l1
	bs = fO
	bt = 864
	bu = fO
	goto k
dy:
	oM = m.Env.PyObject_GetAttr(m, l0, fM)
	a = m.M
	bj = oM
	goto dz
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = l1
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	k = m.Env.PyObject_VectorcallMethod(m, oO, b+352, int32(-2147483642), int32(0))
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fP {
		goto aS
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fQ
	if fQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aS:
	fR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fR {
		goto aT
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fS
	if fS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aT:
	if k == 0 {
		e = l1
		f = 0
		g = 864
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	oP = m.G13
	if fT == oP {
		goto dB
	}
	oQ = m.G14
	if fT != oQ {
		goto dC
	}
	fU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fU != 2 {
		bQ = fU
		goto aU
	}
	fV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fW {
		fX = fV
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fW + 1
	oR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fX = oR
dD:
	du = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(du)))
	if fY <= 1073741823 {
		f5 = cS
		dx = du
		f6 = fY
		goto aV
	}
	bR = cS
	bS = du
aW:
	f7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f7 {
		z = bR
		s = bS
		goto w
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f8
	if f8 == 0 {
		gf = k
		gg = bR
		gh = bS
		goto aX
	}
	z = bR
	s = bS
w:
	gi = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gi {
		goto aY
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = gj
	if gj != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aY:
	o2 = m.G18
	if s == o2 {
		goto aZ
	}
	o3 = m.G17
	if s == o3 {
		goto aZ
	}
	o4 = m.G5
	if s != o4 {
		goto dE
	}
aZ:
	o5 = m.G18
	gl = base.B2i32(s == o5)
dF:
	if gl != 0 {
		goto dG
	}
	d = z
	c = s
	goto dc
a0:
	gq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gq {
		goto a1
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gr
	if gr != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a1:
	o6 = Fn11646(m)
	a = m.M
	if o6 != 0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gp
	gs = m.G1
	if at != 0 {
		goto dI
	}
	gt = 27538
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gs + gt
	o7 = m.G9
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = m.Env.PyErr_Format(m, o8, gs+52812, b+336)
	a = m.M
dH:
	gu = 0
	a2 = l1
	a3 = gu
	a4 = at
	a5 = 864
	a6 = 0
	a7 = gu
	goto g
aX:
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
	z = gg
	s = gh
	goto w
dK:
	ga = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ga {
		goto a2
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gb
	if gb != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	oZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(oZ)+112))
	at = m.T0[dy].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if at != 0 {
		goto dL
	}
	gp = 0
	goto a0
a3:
	f9 = 0
	aM = l1
	aN = k
	aO = 864
	aP = f9
	aQ = f9
	goto f
dC:
	y = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if y != 0 {
		goto dK
	}
	goto a3
aV:
	*(*int32)(unsafe.Add(a, uint32(dx))) = f6 + 1
	bR = f5
	bS = dx
	goto aW
dM:
	cT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < f3 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = f3 + 1
dN:
	dw = *(*int32)(unsafe.Add(a, uint32(k)+20))
	f4 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741824 <= f4 {
		bR = cT
		bS = dw
		goto aW
	}
	f5 = cT
	dx = dw
	f6 = f4
	goto aV
aU:
	if bQ < 3 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 2
	oS = m.G1
	oT = m.G9
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = m.Env.PyErr_Format(m, oU, oS+124482, b+304)
	a = m.M
	goto a3
dB:
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fZ == 2 {
		goto dM
	}
	bQ = fZ
	goto aU
dO:
	dv = 0
	f0 = 864
	if !(dv <= bQ) {
		aM = l1
		aN = k
		aO = f0
		aP = 0
		aQ = dv
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bQ
	f1 = m.G1
	if bQ == 1 {
		goto dP
	}
	f2 = 27538
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = f1 + f2
	oW = m.G9
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = m.Env.PyErr_Format(m, oX, f1+52812, b+320)
	a = m.M
	aM = l1
	aN = k
	aO = f0
	aP = 0
	aQ = dv
	goto f
dP:
	f2 = 124857
	goto dQ
dL:
	bT = m.T0[dy].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bT == 0 {
		gp = 1
		goto a0
	}
	gc = 0
	o0 = m.T0[dy].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	o1 = Fn11644(m, o0)
	a = m.M
	if !(gc <= o1) {
		bw = bT
		bx = l1
		by = at
		bz = 864
		bA = y
		bB = gc
		goto s
	}
	gd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gd {
		z = at
		s = bT
		goto w
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ge
	if ge != 0 {
		z = at
		s = bT
		goto w
	}
	gf = y
	gg = at
	gh = bT
	goto aX
dE:
	gk = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= gk {
		gl = gk
		goto dF
	}
	v = z
	w = s
	x = 865
	goto b
dG:
	cU = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cU == 0 {
		v = z
		w = s
		x = 866
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gm {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gm + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = z
	gn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= gn {
		lm = z
		eg = s
		eh = cU
		goto aR
	}
	m2 = gn
	m3 = z
	df = s
	eD = cU
	goto V
dI:
	gt = 124857
	goto dJ
at:
	pF = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[228])))
	pG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(pG)+72))
	if gX == 0 {
		goto dS
	}
	pH = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, l0, gW)
	a = m.M
	aa = pH
dT:
	if aa != 0 {
		goto dU
	}
	e = d
	f = c
	g = 880
	goto a
dd:
	gx = m.Env.PyErr_Occurred(m)
	a = m.M
	if gx == 0 {
		goto a4
	}
	pd = m.G22
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.G5
	pg = m.Env.PyErr_GivenExceptionMatches(m, gx, pe)
	a = m.M
	if pg != 0 {
		goto dV
	}
	v = pf
	w = c
	x = 869
	goto b
a4:
	ph = m.G5
	gy = Fn11510(m, dz)
	a = m.M
	if gy != 0 {
		R = gy
		goto au
	}
	v = ph
	w = c
	x = 869
	goto b
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
de:
	pl = m.Env.PyObject_GetAttr(m, l0, gz)
	a = m.M
	bk = pl
	goto df
dg:
	pn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	po = m.G12
	if pn == po {
		goto dW
	}
	gG = b + 356
	gH = -2147483647
	bV = R
	bl = 0
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bl
	gI = 0
	S = Fn11494(m, bV, gG, gH, gI)
	a = m.M
	if bl == gI {
		goto M
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gJ {
		goto M
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gK
	if gK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
M:
	gL = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gL {
		goto a5
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gM
	if gM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a5:
	gN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gN {
		goto a6
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gO
	if gO != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
a6:
	pp = m.G5
	if S != 0 {
		goto dY
	}
	v = pp
	w = c
	x = 869
	goto b
dW:
	dA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < gC {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = gC + 1
dZ:
	gD = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < gD {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = gD + 1
d0:
	gE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gE {
		goto a7
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gF
	if gF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a7:
	gG = b + 352
	gH = 2
	bV = dA
	bl = dB
	goto dX
dY:
	pq = m.G18
	if S == pq {
		goto a8
	}
	pr = m.G17
	if S == pr {
		goto a8
	}
	ps = m.G5
	if S != ps {
		goto d1
	}
a8:
	pt = m.G18
	gQ = base.B2i32(S == pt)
d2:
	gR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gR {
		goto a9
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gS
	if gS != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a9:
	if gQ != 0 {
		goto at
	}
	pv = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[229])))
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if gU == 0 {
		goto d3
	}
	px = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, l0, gT)
	a = m.M
	K = px
d4:
	pz = m.G5
	if K != 0 {
		goto d5
	}
	v = pz
	w = c
	x = 872
	goto b
d1:
	gP = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	pu = m.G5
	if 0 <= gP {
		gQ = gP
		goto d2
	}
	W = pu
	X = S
	Y = c
	Z = 869
	goto e
d3:
	py = m.Env.PyObject_GetAttr(m, l0, gT)
	a = m.M
	K = py
	goto d4
d5:
	pA = m.G18
	if K == pA {
		goto ba
	}
	pB = m.G17
	if K == pB {
		goto ba
	}
	pC = m.G5
	if K != pC {
		goto d6
	}
ba:
	pD = m.G18
	ml = base.B2i32(K == pD)
	goto av
d6:
	gV = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	pE = m.G5
	if 0 <= gV {
		ml = gV
		goto av
	}
	W = pE
	X = K
	Y = c
	Z = 872
	goto e
dS:
	pI = m.Env.PyObject_GetAttr(m, l0, gW)
	a = m.M
	aa = pI
	goto dT
dU:
	gY = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[214])))
	dC = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[230])))
	pK = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, pJ, dC, pK)
	a = m.M
	if bW == 0 {
		goto d7
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gZ {
		au = bW
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gZ + 1
	au = bW
bb:
	g2 = 0
	g3 = Fn11692(m, aa, au)
	a = m.M
	if g2 <= g3 {
		goto d8
	}
	mh = au
	mi = aa
	mj = 880
	mk = g2
	goto ay
d7:
	g0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g0 == 0 {
		goto d9
	}
	pL = m.G22
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = m.Env.PyErr_GivenExceptionMatches(m, g0, pM)
	a = m.M
	if pN == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d9:
	g1 = Fn11510(m, dC)
	a = m.M
	if g1 == 0 {
		goto ax
	}
	au = g1
	goto bb
d8:
	g4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < g4 {
		goto bc
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g5
	if g5 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bc:
	g6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g6 {
		goto bd
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g7
	if g7 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bd:
	if g3 == 0 {
		goto ea
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g8 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g8 + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	i = m.Env.PyObject_VectorcallMethod(m, pP, b+352, int32(-2147483643), int32(0))
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g9 {
		goto be
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ha
	if ha != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
be:
	if i != 0 {
		goto ec
	}
	e = d
	f = c
	g = 881
	goto a
o:
	rO = m.G18
	if h == rO {
		goto bf
	}
	rP = m.G17
	if h == rP {
		goto bf
	}
	rQ = m.G5
	if h != rQ {
		goto ed
	}
bf:
	rR = m.G18
	kw = base.B2i32(h == rR)
ee:
	if kw != 0 {
		goto bg
	}
	rS = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[218])))
	rT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(rT)+72))
	if ky == 0 {
		goto ef
	}
	rU = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, l0, kx)
	a = m.M
	O = rU
eg:
	if O == 0 {
		goto bh
	}
	rW = m.G18
	if O == rW {
		goto bi
	}
	rX = m.G17
	if O == rX {
		goto bi
	}
	rY = m.G5
	if O != rY {
		goto eh
	}
bi:
	rZ = m.G18
	kB = base.B2i32(O == rZ)
ei:
	kC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kC {
		goto bj
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kD
	if kD != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bj:
	if kB == 0 {
		goto bg
	}
	kE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kE {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kE + 1
ej:
	r0 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[218])))
	r1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(r1)+72))
	if kG == 0 {
		goto ek
	}
	r2 = m.T0[kG].(func(*base.Module, int32, int32) int32)(m, l0, kF)
	a = m.M
	bp = r2
el:
	if bp != 0 {
		goto em
	}
	kH = 0
	a2 = q
	a3 = kH
	a4 = l0
	a5 = 895
	a6 = h
	a7 = kH
	goto g
ea:
	p3 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[228])))
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(p4)+72))
	if hD == 0 {
		goto en
	}
	p5 = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, l0, hC)
	a = m.M
	ad = p5
eo:
	if ad != 0 {
		goto ep
	}
	e = d
	f = c
	g = 882
	goto a
ec:
	hb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	pQ = m.G13
	if hb == pQ {
		goto eq
	}
	pR = m.G14
	if hb != pR {
		goto er
	}
	hc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hc != 2 {
		bX = hc
		goto bk
	}
	hd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < he {
		hf = hd
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = he + 1
	pS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hf = pS
es:
	dD = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(dD)))
	if hg <= 1073741823 {
		hn = cV
		ho = hg
		dG = dD
		goto bl
	}
	bY = cV
	bZ = dD
bm:
	hp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hp {
		ab = bY
		ac = bZ
		goto x
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hq
	if hq == 0 {
		hv = i
		hw = bY
		hx = bZ
		goto bn
	}
	ab = bY
	ac = bZ
x:
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hy {
		goto bo
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	if hz != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bo:
	if c != 0 {
		goto et
	}
	h = ac
	q = ab
	goto o
bn:
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
	ab = hw
	ac = hx
	goto x
er:
	A = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if A != 0 {
		goto eu
	}
	al = d
	am = i
	an = c
	ao = 881
	goto d
bl:
	*(*int32)(unsafe.Add(a, uint32(dG))) = ho + 1
	bY = hn
	bZ = dG
	goto bm
ev:
	cW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hl {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hl + 1
ew:
	dF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	hm = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741824 <= hm {
		bY = cW
		bZ = dF
		goto bm
	}
	hn = cW
	ho = hm
	dG = dF
	goto bl
bk:
	if bX < 3 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 2
	pT = m.G1
	pU = m.G9
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = m.Env.PyErr_Format(m, pV, pT+124482, b+256)
	a = m.M
	al = d
	am = i
	an = c
	ao = 881
	goto d
eq:
	hh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hh == 2 {
		goto ev
	}
	bX = hh
	goto bk
ex:
	dE = 0
	hi = 881
	if bX < dE {
		cC = d
		cD = i
		cE = c
		cF = hi
		cG = dE
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bX
	hj = m.G1
	if bX == 1 {
		goto ey
	}
	hk = 27538
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hj + hk
	pX = m.G9
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = m.Env.PyErr_Format(m, pY, hj+52812, b+272)
	a = m.M
	cC = d
	cD = i
	cE = c
	cF = hi
	cG = dE
	goto m
ey:
	hk = 124857
	goto ez
eu:
	hr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hr {
		goto bp
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hs
	if hs != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bp:
	p0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(p0)+112))
	av = m.T0[dH].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if av == 0 {
		mc = 0
		goto az
	}
	b0 = m.T0[dH].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if b0 == 0 {
		mc = 1
		goto az
	}
	p1 = m.T0[dH].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	p2 = Fn11644(m, p1)
	a = m.M
	if !(0 <= p2) {
		l8 = av
		l9 = 881
		ma = A
		mb = b0
		goto aB
	}
	ht = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ht {
		ab = av
		ac = b0
		goto x
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hu
	if hu != 0 {
		ab = av
		ac = b0
		goto x
	}
	hv = A
	hw = av
	hx = b0
	goto bn
et:
	hA = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(hA <= 1073741823) {
		h = ac
		q = ab
		goto o
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hB
	if hB != 0 {
		h = ac
		q = ab
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = ac
	q = ab
	goto o
en:
	p6 = m.Env.PyObject_GetAttr(m, l0, hC)
	a = m.M
	ad = p6
	goto eo
ep:
	hE = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[214])))
	dI = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[232])))
	p8 = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, p7, dI, p8)
	a = m.M
	if b1 == 0 {
		goto eA
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hF {
		aw = b1
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hF + 1
	aw = b1
bq:
	hI = 0
	hJ = m.Env.PySequence_Contains(m, aw, ad)
	a = m.M
	if hI <= hJ {
		goto eB
	}
	ew = aw
	ex = d
	ey = ad
	ez = 882
	eA = hI
	eB = c
	goto I
eA:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto eC
	}
	p9 = m.G22
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	qb = m.Env.PyErr_GivenExceptionMatches(m, hG, qa)
	a = m.M
	if qb == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eC:
	hH = Fn11510(m, dI)
	a = m.M
	if hH == 0 {
		goto aC
	}
	aw = hH
	goto bq
eB:
	hK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hK {
		goto br
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hL
	if hL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
br:
	hM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hM {
		goto bs
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hN
	if hN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bs:
	if hJ != 1 {
		goto eD
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hO {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hO + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	n = m.Env.PyObject_VectorcallMethod(m, qd, b+352, int32(-2147483643), int32(0))
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hP {
		goto bt
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hQ
	if hQ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bt:
	if n != 0 {
		goto eF
	}
	e = d
	f = c
	g = 883
	goto a
c:
	Fn11476(m, c)
	a = m.M
	h = L
	q = N
	goto o
p:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	L = cn
	N = co
	goto c
eD:
	qr = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[228])))
	qs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(qs)+72))
	if ii == 0 {
		goto eG
	}
	qt = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, l0, ih)
	a = m.M
	ae = qt
eH:
	if ae != 0 {
		goto eI
	}
	e = d
	f = c
	g = 884
	goto a
eF:
	hR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qe = m.G13
	if hR == qe {
		goto eJ
	}
	qf = m.G14
	if hR != qf {
		goto eK
	}
	hS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hS != 2 {
		b2 = hS
		goto bu
	}
	hT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hU {
		hV = hT
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = hU + 1
	qg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hV = qg
eL:
	dJ = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if hW <= 1073741823 {
		h3 = hW
		dM = dJ
		h4 = cX
		goto bv
	}
	b3 = dJ
	b4 = cX
bw:
	h5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h5 {
		ay = b3
		az = b4
		goto y
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h6
	if h6 == 0 {
		ib = n
		ic = b3
		id = b4
		goto bx
	}
	ay = b3
	az = b4
y:
	ie = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ie {
		L = ay
		N = az
		goto c
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ig
	if ig == 0 {
		cn = ay
		co = az
		goto p
	}
	L = ay
	N = az
	goto c
bx:
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	ay = ic
	az = id
	goto y
eM:
	h7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h7 {
		goto by
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h8
	if h8 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
by:
	qo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(qo)+112))
	ax = m.T0[dN].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if ax != 0 {
		goto eN
	}
	lO = 0
	goto aF
bz:
	en = 0
	eo = 883
	goto J
eK:
	B = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if B != 0 {
		goto eM
	}
	goto bz
bv:
	*(*int32)(unsafe.Add(a, uint32(dM))) = h3 + 1
	b3 = dM
	b4 = h4
	goto bw
eO:
	cY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < h1 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = h1 + 1
eP:
	dL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741824 <= h2 {
		b3 = dL
		b4 = cY
		goto bw
	}
	h3 = h2
	dM = dL
	h4 = cY
	goto bv
bu:
	if b2 < 3 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	qh = m.G1
	qi = m.G9
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	qk = m.Env.PyErr_Format(m, qj, qh+124482, b+48)
	a = m.M
	goto bz
eJ:
	hX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hX == 2 {
		goto eO
	}
	b2 = hX
	goto bu
eQ:
	dK = 0
	hY = 883
	if b2 < dK {
		en = dK
		eo = hY
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	hZ = m.G1
	if b2 == 1 {
		goto eR
	}
	h0 = 27538
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hZ + h0
	ql = m.G9
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	qn = m.Env.PyErr_Format(m, qm, hZ+52812, b+64)
	a = m.M
	en = dK
	eo = hY
	goto J
eR:
	h0 = 124857
	goto eS
eN:
	b5 = m.T0[dN].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if b5 == 0 {
		lO = 1
		goto aF
	}
	qp = m.T0[dN].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	qq = Fn11644(m, qp)
	a = m.M
	if !(0 <= qq) {
		lK = 883
		lL = B
		lM = b5
		lN = ax
		goto aH
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h9 {
		ay = b5
		az = ax
		goto y
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ia
	if ia != 0 {
		ay = b5
		az = ax
		goto y
	}
	ib = B
	ic = b5
	id = ax
	goto bx
eG:
	qu = m.Env.PyObject_GetAttr(m, l0, ih)
	a = m.M
	ae = qu
	goto eH
eI:
	ij = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[214])))
	dO = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[234])))
	qw = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, qv, dO, qw)
	a = m.M
	if b6 == 0 {
		goto eT
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ik {
		aA = b6
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ik + 1
	aA = b6
bA:
	in = 0
	io = Fn11692(m, ae, aA)
	a = m.M
	if in <= io {
		goto eU
	}
	aq = ae
	bC = d
	bD = 0
	bE = aA
	bF = 884
	bG = c
	bH = in
	goto h
eT:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto eV
	}
	qx = m.G22
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_GivenExceptionMatches(m, il, qy)
	a = m.M
	if qz == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eV:
	im = Fn11510(m, dO)
	a = m.M
	if im == 0 {
		goto aI
	}
	aA = im
	goto bA
eU:
	ip = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ip {
		goto bB
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iq
	if iq != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bB:
	ir = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ir {
		goto bC
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = is
	if is != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bC:
	if io == 0 {
		goto eW
	}
	it = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < it {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = it + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	l = m.Env.PyObject_VectorcallMethod(m, qB, b+352, int32(-2147483643), int32(0))
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iu {
		goto bD
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iv
	if iv != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bD:
	if l != 0 {
		goto eY
	}
	e = d
	f = c
	g = 885
	goto a
eW:
	qP = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[228])))
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if iX == 0 {
		goto eZ
	}
	qR = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, l0, iW)
	a = m.M
	af = qR
e0:
	if af != 0 {
		goto e1
	}
	e = d
	f = c
	g = 886
	goto a
eY:
	iw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qC = m.G13
	if iw == qC {
		goto e2
	}
	qD = m.G14
	if iw != qD {
		goto e3
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ix != 2 {
		b7 = ix
		goto bE
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < iz {
		iA = iy
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = iz + 1
	qE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iA = qE
e4:
	dP = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(dP)))
	if iB <= 1073741823 {
		iI = iB
		dS = dP
		iJ = cZ
		goto bF
	}
	b8 = dP
	b9 = cZ
bG:
	iK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iK {
		aC = b8
		aD = b9
		goto z
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iL
	if iL == 0 {
		iR = l
		iS = b8
		iT = b9
		goto bH
	}
	aC = b8
	aD = b9
z:
	iU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iU {
		L = aC
		N = aD
		goto c
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iV
	if iV == 0 {
		cn = aC
		co = aD
		goto p
	}
	L = aC
	N = aD
	goto c
bH:
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
	aC = iS
	aD = iT
	goto z
e5:
	iM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iM {
		goto bI
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iN
	if iN != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bI:
	qM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(qM)+112))
	aB = m.T0[dT].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if aB != 0 {
		goto e6
	}
	lF = 0
	goto aJ
bJ:
	cw = 0
	cx = l
	cy = 885
	goto n
e3:
	C = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if C != 0 {
		goto e5
	}
	goto bJ
bF:
	*(*int32)(unsafe.Add(a, uint32(dS))) = iI + 1
	b8 = dS
	b9 = iJ
	goto bG
e7:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	iG = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < iG {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = iG + 1
e8:
	dR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741824 <= iH {
		b8 = dR
		b9 = c0
		goto bG
	}
	iI = iH
	dS = dR
	iJ = c0
	goto bF
bE:
	if b7 < 3 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	qF = m.G1
	qG = m.G9
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = m.Env.PyErr_Format(m, qH, qF+124482, b+208)
	a = m.M
	goto bJ
e2:
	iC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iC == 2 {
		goto e7
	}
	b7 = iC
	goto bE
e9:
	dQ = 0
	iD = 885
	if b7 < dQ {
		cw = dQ
		cx = l
		cy = iD
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b7
	iE = m.G1
	if b7 == 1 {
		goto fa
	}
	iF = 27538
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = iE + iF
	qJ = m.G9
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = m.Env.PyErr_Format(m, qK, iE+52812, b+224)
	a = m.M
	cw = dQ
	cx = l
	cy = iD
	goto n
fa:
	iF = 124857
	goto fb
e6:
	ca = m.T0[dT].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if ca == 0 {
		lF = 1
		goto aJ
	}
	iO = 0
	qN = m.T0[dT].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	qO = Fn11644(m, qN)
	a = m.M
	if !(iO <= qO) {
		aR = aB
		aS = d
		ap = ca
		aT = iO
		aU = 885
		aV = C
		aW = c
		goto j
	}
	iP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iP {
		aC = ca
		aD = aB
		goto z
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iQ
	if iQ != 0 {
		aC = ca
		aD = aB
		goto z
	}
	iR = C
	iS = ca
	iT = aB
	goto bH
eZ:
	qS = m.Env.PyObject_GetAttr(m, l0, iW)
	a = m.M
	af = qS
	goto e0
e1:
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[236])))
	bm = Fn11493(m, qU)
	a = m.M
	if bm == 0 {
		cw = 0
		cx = af
		cy = 886
		goto n
	}
	iY = 0
	iZ = Fn11692(m, af, bm)
	a = m.M
	if !(iY <= iZ) {
		mh = bm
		mi = af
		mj = 886
		mk = iY
		goto ay
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < i0 {
		goto bK
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = i1
	if i1 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bK:
	i2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < i2 {
		goto bL
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i3
	if i3 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bL:
	if iZ == 0 {
		goto fc
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i4 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i4 + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[237])))
	j = m.Env.PyObject_VectorcallMethod(m, qW, b+352, int32(-2147483643), int32(0))
	a = m.M
	Fn11476(m, l0)
	a = m.M
	if j != 0 {
		goto fe
	}
	e = d
	f = c
	g = 887
	goto a
fc:
	ra = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[228])))
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(rb)+72))
	if jv == 0 {
		goto ff
	}
	rc = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, l0, ju)
	a = m.M
	ah = rc
fg:
	if ah != 0 {
		goto fh
	}
	e = d
	f = c
	g = 888
	goto a
fe:
	i5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qX = m.G13
	if i5 == qX {
		goto fi
	}
	qY = m.G14
	if i5 != qY {
		goto fj
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i6 != 2 {
		cb = i6
		goto bM
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < i8 {
		i9 = i7
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = i8 + 1
	qZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	i9 = qZ
fk:
	dU = *(*int32)(unsafe.Add(a, uint32(i9)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(dU)))
	if ja <= 1073741823 {
		jh = ja
		dX = dU
		ji = c1
		goto bN
	}
	cc = dU
	cd = c1
bO:
	jj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jj {
		aE = cc
		aF = cd
		goto A
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jk
	if jk == 0 {
		jp = j
		jq = cc
		jr = cd
		goto bP
	}
	aE = cc
	aF = cd
A:
	js = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < js {
		L = aE
		N = aF
		goto c
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jt
	if jt == 0 {
		cn = aE
		co = aF
		goto p
	}
	L = aE
	N = aF
	goto c
bP:
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
	aE = jq
	aF = jr
	goto A
fj:
	D = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if D != 0 {
		goto fl
	}
	al = d
	am = j
	an = c
	ao = 887
	goto d
bN:
	*(*int32)(unsafe.Add(a, uint32(dX))) = jh + 1
	cc = dX
	cd = ji
	goto bO
fm:
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jf {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = jf + 1
fn:
	dW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	jg = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741824 <= jg {
		cc = dW
		cd = c2
		goto bO
	}
	jh = jg
	dX = dW
	ji = c2
	goto bN
bM:
	if cb < 3 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	q0 = m.G1
	q1 = m.G9
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q3 = m.Env.PyErr_Format(m, q2, q0+124482, b+160)
	a = m.M
	al = d
	am = j
	an = c
	ao = 887
	goto d
fi:
	jb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if jb == 2 {
		goto fm
	}
	cb = jb
	goto bM
fo:
	dV = 0
	jc = 887
	if cb < dV {
		cC = d
		cD = j
		cE = c
		cF = jc
		cG = dV
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cb
	jd = m.G1
	if cb == 1 {
		goto fp
	}
	je = 27538
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jd + je
	q4 = m.G9
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = m.Env.PyErr_Format(m, q5, jd+52812, b+176)
	a = m.M
	cC = d
	cD = j
	cE = c
	cF = jc
	cG = dV
	goto m
fp:
	je = 124857
	goto fq
fl:
	jl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jl {
		goto bQ
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jm
	if jm != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bQ:
	q7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(q7)+112))
	ag = m.T0[dY].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ag == 0 {
		ly = 0
		goto aL
	}
	ce = m.T0[dY].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ce == 0 {
		ly = 1
		goto aL
	}
	q8 = m.T0[dY].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	q9 = Fn11644(m, q8)
	a = m.M
	if !(0 <= q9) {
		l8 = ag
		l9 = 887
		ma = D
		mb = ce
		goto aB
	}
	jn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jn {
		aE = ce
		aF = ag
		goto A
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jo
	if jo != 0 {
		aE = ce
		aF = ag
		goto A
	}
	jp = D
	jq = ce
	jr = ag
	goto bP
ff:
	rd = m.Env.PyObject_GetAttr(m, l0, ju)
	a = m.M
	ah = rd
	goto fg
fh:
	jw = 888
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[238])))
	bn = Fn11493(m, rf)
	a = m.M
	if bn == 0 {
		al = d
		am = ah
		an = c
		ao = jw
		goto d
	}
	jx = 0
	jy = Fn11692(m, ah, bn)
	a = m.M
	if !(jx <= jy) {
		ew = bn
		ex = d
		ey = ah
		ez = jw
		eA = jx
		eB = c
		goto I
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jz {
		goto bR
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jA
	if jA != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bR:
	jB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jB {
		goto bS
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jC
	if jC != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bS:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if jy == 0 {
		goto fr
	}
	if 1073741823 < c3 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c3 + 1
fs:
	rg = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[239])))
	rh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(rh)+72))
	if jE == 0 {
		goto ft
	}
	ri = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, l0, jD)
	a = m.M
	bo = ri
fu:
	if bo != 0 {
		goto fv
	}
	aM = d
	aN = l0
	aO = 889
	aP = 0
	aQ = c
	goto f
fr:
	if 1073741823 < c3 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c3 + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[240])))
	p = m.Env.PyObject_VectorcallMethod(m, rA, b+352, int32(-2147483643), int32(0))
	a = m.M
	Fn11476(m, l0)
	a = m.M
	if p != 0 {
		goto fx
	}
	e = d
	f = c
	g = 892
	goto a
ft:
	rj = m.Env.PyObject_GetAttr(m, l0, jD)
	a = m.M
	bo = rj
	goto fu
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bo
	o = m.Env.PyObject_VectorcallMethod(m, rl, b+352, int32(-2147483642), int32(0))
	a = m.M
	Fn11476(m, l0)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jF {
		goto bT
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jG
	if jG != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bT:
	if o == 0 {
		e = d
		f = c
		g = 889
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	rm = m.G13
	if jH == rm {
		goto fy
	}
	rn = m.G14
	if jH != rn {
		goto fz
	}
	jI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if jI != 2 {
		cf = jI
		goto bU
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jK {
		jL = jJ
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = jK + 1
	ro = *(*int32)(unsafe.Add(a, uint32(o)+12))
	jL = ro
fA:
	dZ = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if jM <= 1073741823 {
		jT = jM
		d2 = dZ
		jU = c4
		goto bV
	}
	cg = dZ
	ch = c4
bW:
	jV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jV {
		aG = cg
		aH = ch
		goto B
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jW
	if jW == 0 {
		j1 = o
		j2 = cg
		j3 = ch
		goto bX
	}
	aG = cg
	aH = ch
B:
	j4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j4 {
		L = aG
		N = aH
		goto c
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j5
	if j5 == 0 {
		cn = aG
		co = aH
		goto p
	}
	L = aG
	N = aH
	goto c
bX:
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
	aG = j2
	aH = j3
	goto B
fB:
	jX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jX {
		goto bY
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jY
	if jY != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bY:
	rw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(rw)+112))
	ai = m.T0[d3].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if ai != 0 {
		goto fC
	}
	lr = 0
	goto aN
bZ:
	ek = 0
	el = 889
	goto K
fz:
	E = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if E != 0 {
		goto fB
	}
	goto bZ
bV:
	*(*int32)(unsafe.Add(a, uint32(d2))) = jT + 1
	cg = d2
	ch = jU
	goto bW
fD:
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	jR = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < jR {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = jR + 1
fE:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	jS = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741824 <= jS {
		cg = d1
		ch = c5
		goto bW
	}
	jT = jS
	d2 = d1
	jU = c5
	goto bV
bU:
	if cf < 3 {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	rp = m.G1
	rq = m.G9
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	rs = m.Env.PyErr_Format(m, rr, rp+124482, b+112)
	a = m.M
	goto bZ
fy:
	jN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if jN == 2 {
		goto fD
	}
	cf = jN
	goto bU
fF:
	d0 = 0
	jO = 889
	if cf < d0 {
		ek = d0
		el = jO
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cf
	jP = m.G1
	if cf == 1 {
		goto fG
	}
	jQ = 27538
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jP + jQ
	rt = m.G9
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	rv = m.Env.PyErr_Format(m, ru, jP+52812, b+128)
	a = m.M
	ek = d0
	el = jO
	goto K
fG:
	jQ = 124857
	goto fH
fC:
	ci = m.T0[d3].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if ci == 0 {
		lr = 1
		goto aN
	}
	rx = m.T0[d3].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	ry = Fn11644(m, rx)
	a = m.M
	if !(0 <= ry) {
		aR = 0
		aS = d
		ap = ci
		aT = ai
		aU = 889
		aV = E
		aW = c
		goto j
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jZ {
		aG = ci
		aH = ai
		goto B
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = j0
	if j0 != 0 {
		aG = ci
		aH = ai
		goto B
	}
	j1 = E
	j2 = ci
	j3 = ai
	goto bX
fx:
	j6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	rB = m.G13
	if j6 == rB {
		goto fI
	}
	rC = m.G14
	if j6 != rC {
		goto fJ
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if j7 != 2 {
		cj = j7
		goto b0
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < j9 {
		ka = j8
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = j9 + 1
	rD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ka = rD
fK:
	d4 = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(d4)))
	if kb <= 1073741823 {
		ki = kb
		d7 = d4
		kj = c6
		goto b1
	}
	ck = d4
	cl = c6
b2:
	kk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kk {
		aJ = ck
		aK = cl
		goto C
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kl
	if kl == 0 {
		kq = p
		kr = ck
		ks = cl
		goto b3
	}
	aJ = ck
	aK = cl
C:
	kt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kt {
		L = aJ
		N = aK
		goto c
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ku
	if ku != 0 {
		L = aJ
		N = aK
		goto c
	}
	cn = aJ
	co = aK
	goto p
b3:
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
	aJ = kr
	aK = ks
	goto C
fL:
	km = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < km {
		goto b4
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kn
	if kn != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b4:
	rL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(rL)+112))
	aI = m.T0[d8].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if aI != 0 {
		goto fM
	}
	ln = 0
	goto aP
b5:
	ei = 0
	ej = 892
	goto L
fJ:
	F = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if F != 0 {
		goto fL
	}
	goto b5
b1:
	*(*int32)(unsafe.Add(a, uint32(d7))) = ki + 1
	ck = d7
	cl = kj
	goto b2
fN:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	kg = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < kg {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = kg + 1
fO:
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	kh = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741824 <= kh {
		ck = d6
		cl = c7
		goto b2
	}
	ki = kh
	d7 = d6
	kj = c7
	goto b1
b0:
	if cj < 3 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	rE = m.G1
	rF = m.G9
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = m.Env.PyErr_Format(m, rG, rE+124482, b+80)
	a = m.M
	goto b5
fI:
	kc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if kc == 2 {
		goto fN
	}
	cj = kc
	goto b0
fP:
	d5 = 0
	kd = 892
	if cj < d5 {
		ei = d5
		ej = kd
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cj
	ke = m.G1
	if cj == 1 {
		goto fQ
	}
	kf = 27538
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ke + kf
	rI = m.G9
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = m.Env.PyErr_Format(m, rJ, ke+52812, b+96)
	a = m.M
	ei = d5
	ej = kd
	goto L
fQ:
	kf = 124857
	goto fR
fM:
	cm = m.T0[d8].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if cm == 0 {
		ln = 1
		goto aP
	}
	rM = m.T0[d8].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	rN = Fn11644(m, rM)
	a = m.M
	if !(0 <= rN) {
		lK = 892
		lL = F
		lM = cm
		lN = aI
		goto aH
	}
	ko = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ko {
		aJ = cm
		aK = aI
		goto C
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kp
	if kp != 0 {
		aJ = cm
		aK = aI
		goto C
	}
	kq = F
	kr = cm
	ks = aI
	goto b3
b6:
	da = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if da != 0 {
		goto fS
	}
	v = aL
	w = cv
	x = 896
	goto b
bg:
	aL = q
	cv = h
	goto b6
b7:
	v = q
	w = h
	x = lj
	goto b
bh:
	lj = 894
	goto b7
ed:
	kv = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if kv < 0 {
		goto bh
	}
	kw = kv
	goto ee
ef:
	rV = m.Env.PyObject_GetAttr(m, l0, kx)
	a = m.M
	O = rV
	goto eg
eh:
	kz = 0
	kA = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if kz <= kA {
		kB = kA
		goto ei
	}
	aX = O
	aY = q
	aZ = kz
	a0 = 894
	a1 = h
	goto i
ek:
	r3 = m.Env.PyObject_GetAttr(m, l0, kF)
	a = m.M
	bp = r3
	goto el
em:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[217])))
	kI = 0
	r = m.Env.PyObject_VectorcallMethod(m, r5, b+352, int32(-2147483642), kI)
	a = m.M
	if l0 == kI {
		goto N
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kJ {
		goto N
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kK
	if kK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
N:
	kL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kL {
		goto b8
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = kM
	if kM != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b8:
	if r == 0 {
		lj = 895
		goto b7
	}
	kN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	r6 = m.G13
	if kN == r6 {
		goto fT
	}
	r7 = m.G14
	if kN != r7 {
		goto fU
	}
	kO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if kO != 2 {
		cp = kO
		goto b9
	}
	kP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kQ {
		kR = kP
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = kQ + 1
	r8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	kR = r8
fV:
	d9 = *(*int32)(unsafe.Add(a, uint32(kR)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(d9)))
	if kS <= 1073741823 {
		kZ = kS
		k0 = c8
		ec = d9
		goto ca
	}
	cq = c8
	cr = d9
cb:
	k1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < k1 {
		ct = cq
		cu = cr
		goto D
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = k2
	if k2 == 0 {
		k8 = cq
		k9 = cr
		la = r
		goto cc
	}
	ct = cq
	cu = cr
D:
	lb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lb {
		goto cd
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lc
	if lc != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cd:
	ld = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ld {
		goto ce
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = le
	if le != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ce:
	aL = ct
	cv = cu
	goto b6
O:
	bq = r
	br = q
	bs = ee
	bt = ef
	bu = h
	goto k
cf:
	lg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lg {
		goto cg
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lh
	if lh != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cg:
	li = 895
	sj = Fn11646(m)
	a = m.M
	if sj == 0 {
		goto fW
	}
	W = q
	X = aj
	Y = h
	Z = li
	goto e
cc:
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
	ct = k8
	cu = k9
	goto D
fX:
	k3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < k3 {
		goto ch
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = k4
	if k4 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ch:
	sg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(sg)+112))
	aj = m.T0[ed].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if aj != 0 {
		goto fY
	}
	lf = 0
	goto cf
ci:
	ee = 0
	ef = 895
	goto O
fU:
	G = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if G != 0 {
		goto fX
	}
	goto ci
ca:
	*(*int32)(unsafe.Add(a, uint32(ec))) = kZ + 1
	cq = k0
	cr = ec
	goto cb
fZ:
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	kX = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < kX {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = kX + 1
f0:
	eb = *(*int32)(unsafe.Add(a, uint32(r)+20))
	kY = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741824 <= kY {
		cq = c9
		cr = eb
		goto cb
	}
	kZ = kY
	k0 = c9
	ec = eb
	goto ca
b9:
	if cp < 3 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	r9 = m.G1
	sa = m.G9
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = m.Env.PyErr_Format(m, sb, r9+124482, b)
	a = m.M
	goto ci
fT:
	kT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if kT == 2 {
		goto fZ
	}
	cp = kT
	goto b9
f1:
	ea = 0
	kU = 895
	if cp < ea {
		ee = ea
		ef = kU
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cp
	kV = m.G1
	if cp == 1 {
		goto f2
	}
	kW = 27538
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kV + kW
	sd = m.G9
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	sf = m.Env.PyErr_Format(m, se, kV+52812, b+16)
	a = m.M
	ee = ea
	ef = kU
	goto O
f2:
	kW = 124857
	goto f3
fY:
	cs = m.T0[ed].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if cs == 0 {
		lf = 1
		goto cf
	}
	k5 = 0
	sh = m.T0[ed].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	si = Fn11644(m, sh)
	a = m.M
	if !(k5 <= si) {
		aR = k5
		aS = q
		ap = aj
		aT = cs
		aU = 895
		aV = G
		aW = h
		goto j
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < k6 {
		ct = aj
		cu = cs
		goto D
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = k7
	if k7 != 0 {
		ct = aj
		cu = cs
		goto D
	}
	k8 = aj
	k9 = cs
	la = G
	goto cc
fW:
	lU = lf
	lV = q
	lW = aj
	lX = base.B2i32(aj == 0)
	lY = h
	lZ = li
	goto aD
fS:
	lk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lk {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = lk + 1
f4:
	*(*int32)(unsafe.Add(a, uint32(da)+16)) = aL
	ll = *(*int32)(unsafe.Add(a, uint32(cv)))
	if ll < 1073741824 {
		m2 = ll
		m3 = aL
		df = cv
		eD = da
		goto V
	}
	lm = aL
	eg = cv
	eh = da
	goto aR
dv:
	lx = 124857
	goto dw
dt:
	lE = 124857
	goto du
dr:
	lJ = 124857
	goto ds
do:
	l6 = 27538
	goto dp
dm:
	mg = 124857
	goto dn
dh:
	sP = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[241])))
	sR = m.G5
	V = Fn11493(m, sQ)
	a = m.M
	if V != 0 {
		goto f5
	}
	v = sR
	w = c
	x = 878
	goto b
di:
	sI = m.Env.PyObject_GetAttr(m, l0, mo)
	a = m.M
	P = sI
	goto dj
dk:
	sK = m.G18
	if P == sK {
		goto cj
	}
	sL = m.G17
	if P == sL {
		goto cj
	}
	sM = m.G5
	if P != sM {
		goto f6
	}
cj:
	sN = m.G18
	mQ = base.B2i32(P == sN)
	goto W
f6:
	mq = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	sO = m.G5
	if 0 <= mq {
		mQ = mq
		goto W
	}
	W = sO
	X = P
	Y = c
	Z = 873
	goto e
f5:
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[242])))
	sU = m.G5
	ak = Fn11493(m, sT)
	a = m.M
	if ak == 0 {
		mO = sU
		goto Y
	}
	sV = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	sW = m.G12
	if sV == sW {
		goto f7
	}
	er = 0
	cz = ak
	mv = b + 356
	mw = -2147483648
f8:
	mx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = mx
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = er
	cA = Fn11494(m, cz, mv, mw, mx)
	a = m.M
	Fn11476(m, er)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < my {
		goto ck
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mz
	if mz != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ck:
	sX = m.G5
	if cA == 0 {
		mO = sX
		goto Y
	}
	sY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	sZ = m.G12
	if sY == sZ {
		goto f9
	}
	cB = V
	eu = 0
	mE = b + 356
	mF = -2147483646
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cA
	ev = Fn11494(m, cB, mE, mF, 0)
	a = m.M
	Fn11476(m, eu)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mG {
		goto cl
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mH
	if mH != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cl:
	mI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < mI {
		goto cm
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = mJ
	if mJ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cm:
	s0 = m.G5
	if ev != 0 {
		goto gb
	}
	v = s0
	w = c
	x = 878
	goto b
f7:
	ep = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < mr {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = mr + 1
gc:
	ms = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ms {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = ms + 1
gd:
	mt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < mt {
		goto cn
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = mu
	if mu != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cn:
	er = eq
	cz = ep
	mv = b + 352
	mw = 1
	goto f8
f9:
	es = *(*int32)(unsafe.Add(a, uint32(V)+8))
	et = *(*int32)(unsafe.Add(a, uint32(V)+12))
	mA = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < mA {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = mA + 1
ge:
	mB = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < mB {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = mB + 1
gf:
	mC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mC {
		goto co
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = mD
	if mD != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
co:
	cB = es
	eu = et
	mE = b + 352
	mF = 3
	goto ga
gb:
	s1 = m.G5
	de = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if de == 0 {
		al = s1
		am = ev
		an = c
		ao = 878
		goto d
	}
	s2 = m.G5
	mK = *(*int32)(unsafe.Add(a, uint32(s2)))
	if 1073741823 < mK {
		goto gg
	}
	s3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(s3))) = mK + 1
gg:
	*(*int32)(unsafe.Add(a, uint32(de)+20)) = ev
	mL = m.G5
	*(*int32)(unsafe.Add(a, uint32(de)+16)) = mL
	bI = mL
	bJ = c
	bK = de
	goto q
cu:
	tc = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[243])))
	m1 = *(*int32)(unsafe.Add(a, uint32(eC)))
	td = m.G5
	if 1073741823 < m1 {
		bI = td
		bJ = c
		bK = eC
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = m1 + 1
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[243])))
	tg = m.G5
	bI = tg
	bJ = c
	bK = tf
	goto q
cw:
	s7 = m.Env.PyObject_GetAttr(m, l0, mU)
	a = m.M
	bv = s7
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	s9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = s9
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bv
	mX = m.Env.PyObject_VectorcallMethod(m, tb, b+352, int32(-2147483642), int32(0))
	a = m.M
	Fn11476(m, l0)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mY {
		goto cp
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mZ
	if mZ != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cp:
	m0 = m.G5
	if mX != 0 {
		bI = m0
		bJ = c
		bK = mX
		goto q
	}
	v = m0
	w = c
	x = 874
	goto b
}
