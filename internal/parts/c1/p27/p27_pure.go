//go:build !arm64 && !amd64

package p27

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p26"
	"unsafe"
)

func Fn2190(m *base.Module, l0 int32, l1 int32) int32 {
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
	qw = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qw
	qx = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[1])))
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
	Fn1806(m, p5+67473, bR, p5+2056)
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
	ib = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[1])))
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
	id = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[2])))
	qD = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(qD)+64))
	if ie == 0 {
		goto cE
	}
	fF = 1424
	qE = m.G1
	qF = m.Env.Py_EnterRecursiveCall(m, qE+12646)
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
	qI = m.G14
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	m.Env.PyErr_SetString(m, qJ, qH+45831)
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
	fH = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[3])))
	ip = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < ip {
		d6 = fH
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = ip + 1
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[3])))
	d6 = qM
cI:
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qN = m.G30
	if iq == qN {
		goto cJ
	}
	qO = m.G31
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
	qR = m.G30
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
	q7 = m.G34
	q8 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[4])))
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
	ri = m.G20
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
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[5])))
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
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[0])))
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
	qT = m.G25
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	qV = Fn1841(m, iA, qU)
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
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[6])))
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
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[7])))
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
	re = m.G33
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
	ra = m.G34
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
	rj = m.G34
	if fO != rj {
		goto c6
	}
	rk = m.G34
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
	rn = m.G33
	if fO == rn {
		ro = m.G33
		rp = *(*int32)(unsafe.Add(a, uint32(ro)+44))
		rq = m.T0[rp].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		d8 = rq
		goto a5
	}
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[8])))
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
	rw = m.G9
	if i2 == rw {
		goto c7
	}
	rx = m.G32
	if i2 != rx {
		goto c8
	}
c7:
	ry = Fn2139(m, i, bm)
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
	rA = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[9])))
	fP = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[10])))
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
	rG = m.G21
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
	h = Fn1802(m, de, jg, jf, jh)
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
	rC = m.G15
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = m.Env.PyErr_GivenExceptionMatches(m, i9, rD)
	a = m.M
	if rE == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	ja = Fn1813(m, fP)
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
	rH = m.G12
	if h == rH {
		goto bb
	}
	rI = m.G11
	if h == rI {
		goto bb
	}
	rJ = m.G5
	if h != rJ {
		goto di
	}
bb:
	rK = m.G12
	jq = base.B2i32(h == rK)
dj:
	if jq != 0 {
		goto dk
	}
	jr = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[9])))
	fS = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[11])))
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
	rR = m.G21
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
	b6 = Fn1802(m, dg, jA, jz, jB)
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
	b7 = Fn2111(m, b6, d9, d9)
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
	w = Fn2111(m, b7, fW, fW)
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
	o7 = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[12])))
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
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[13])))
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
	u1 = m.G12
	if aB == u1 {
		goto bh
	}
	u2 = m.G11
	if aB == u2 {
		goto bh
	}
	u3 = m.G5
	if aB != u3 {
		goto dt
	}
bh:
	u4 = m.G12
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
	sb = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[9])))
	fY = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[14])))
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
	kc = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[12])))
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
	jU = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[1])))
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
	jW = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[15])))
	r4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(r4)+64))
	if jX == 0 {
		goto dC
	}
	r5 = m.G1
	r6 = m.Env.Py_EnterRecursiveCall(m, r5+12646)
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
	r9 = m.G14
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	m.Env.PyErr_SetString(m, sa, r8+45831)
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
	rN = m.G15
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = m.Env.PyErr_GivenExceptionMatches(m, jt, rO)
	a = m.M
	if rP == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	ju = Fn1813(m, fS)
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
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[0])))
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
	sd = m.G15
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	sf = m.Env.PyErr_GivenExceptionMatches(m, ka, se)
	a = m.M
	if sf == 0 {
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	kb = Fn1813(m, fY)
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
	ke = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[16])))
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
	sp = m.G21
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
	ca = Fn1802(m, dj, kn, km, ko)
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
	ss = m.G9
	st = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[17])))
	if kA == ss {
		goto dT
	}
	su = m.G32
	if kA != su {
		goto dU
	}
dT:
	sv = Fn2139(m, e, kB)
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
	sx = m.G30
	if kC == sx {
		goto dW
	}
	sy = m.G31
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
	sC = m.G30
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
	uC = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uC
	uD = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[19])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[20])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[21])))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[22])))
	if kY < 1 {
		goto bI
	}
	sK = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	if sK != 16 {
		goto bI
	}
	kZ = m.G1
	k0 = kY + -1
	*(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[22]))) = k0
	dm = *(*int32)(unsafe.Add(a, uint32(kZ+826084+k0<<2)+uint32(_consts[23])))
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
	sO = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[24])))
	sP = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[25])))
	sQ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[26])))
	sR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[27])))
	sS = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[28])))
	ao = Fn2089(m, sO, sN+939, sP, bo, sQ, sR, sS)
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
	Fn1823(m, ao)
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
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[17])))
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
	sE = m.G25
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = Fn1841(m, kN, sF)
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
	sW = Fn1826(m, ao, sV, b+40, ek)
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
	sX = m.G12
	if aw == sX {
		goto bN
	}
	sY = m.G11
	if aw == sY {
		goto bN
	}
	sZ = m.G5
	if aw != sZ {
		goto ed
	}
bN:
	s0 = m.G12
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
	s1 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[29])))
	s2 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[3])))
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
	nE = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[12])))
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
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[13])))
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
	ul = m.G12
	if aA == ul {
		goto bP
	}
	um = m.G11
	if aA == um {
		goto bP
	}
	un = m.G5
	if aA != un {
		goto el
	}
bP:
	uo = m.G12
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
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[30])))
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
	Fn1806(m, k9+31809, f8, k9+2056)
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
	uy = Fn2077(m)
	a = m.M
	if uy != 0 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n6
	n9 = m.G1
	if bs != 0 {
		goto er
	}
	oa = 24961
es:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n9 + oa
	uz = m.G24
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	uB = m.Env.PyErr_Format(m, uA, n9+48057, b+32)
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
	s4 = m.G30
	if lq == s4 {
		goto et
	}
	s5 = m.G31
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
	s8 = m.G30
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
	tt = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[9])))
	gk = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[31])))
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
	tz = m.G21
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
	ac = Fn1802(m, dv, mk, mj, ml)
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
	tA = m.G30
	if mq == tA {
		goto eB
	}
	tB = m.G31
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
	tF = m.G30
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
	tK = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[9])))
	gu = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[11])))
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
	tQ = m.G21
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
	ad = Fn1802(m, dy, mR, mQ, mS)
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
	Fn1763(m, aL)
	a = m.M
	Fn1763(m, aJ)
	a = m.M
	Fn1763(m, aK)
	a = m.M
	Fn1763(m, aN)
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
	ta = m.G25
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = Fn1841(m, lC, tb)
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
	Fn1763(m, p)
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
	Fn1763(m, ds)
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
	Fn1763(m, n)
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
	Fn1763(m, cc)
	a = m.M
	lY = 0
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[17])))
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
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[6])))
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
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[30])))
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
	tv = m.G15
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = m.Env.PyErr_GivenExceptionMatches(m, md, tw)
	a = m.M
	if tx == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eZ:
	me = Fn1813(m, gk)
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
	tH = m.G25
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	tJ = Fn1841(m, mC, tI)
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
	tM = m.G15
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	tO = m.Env.PyErr_GivenExceptionMatches(m, mK, tN)
	a = m.M
	if tO == 0 {
		goto b1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e4:
	mL = Fn1813(m, gu)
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
	tR = m.G30
	if mX == tR {
		goto e7
	}
	tS = m.G31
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
	tW = m.G30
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
	t1 = m.G31
	if nd == t1 {
		goto fe
	}
	t2 = m.G30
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
	tY = m.G25
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	t0 = Fn1841(m, m9, tZ)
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
	t5 = m.G24
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	t7 = m.Env.PyErr_Format(m, t6, t4+94881, b)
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
	nl = 24961
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nk + nl
	t8 = m.G24
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = m.Env.PyErr_Format(m, t9, nk+48057, b+16)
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
	nl = 95378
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
	ud = Fn2080(m, uc, 2)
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
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[17])))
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
	oa = 95378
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
	uH = m.G33
	if hb == uH {
		goto q
	}
	uI = m.G34
	if hb != uI {
		goto fu
	}
	if af != dF {
		goto q
	}
	dG = 0
	goto r
fu:
	uJ = m.G20
	if hb != uJ {
		goto q
	}
	if af != dF {
		goto fs
	}
	dG = 0
	goto r
ft:
	uK = m.G12
	if aT == uK {
		goto cx
	}
	uL = m.G11
	if aT == uL {
		goto cx
	}
	uM = m.G5
	if aT != uM {
		goto fv
	}
cx:
	uN = m.G12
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
func Fn4671(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn4667(m, l0)
	return a
}
func Fn5950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	il = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[32])))
	if l0 == il {
		goto cv
	}
	im = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ri = m.G34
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
	Fn5816(m, qS+7575, id, qS+2650)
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
	rz = m.G10
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	rB = Fn5851(m, iB, rA, ry)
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
	rl = m.G33
	if im == rl {
		u3 = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		fg = base.F64_eq(u3, float64(1))
		goto aD
	}
	in = 0
	rm = m.Env.PyObject_RichCompare(m, l0, il, int32(2))
	a = m.M
	io = Fn5919(m, rm)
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
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[33])))
	aE = Fn5815(m, ro, b+196, -2147483648)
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
	aF = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[34])))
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
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[35])))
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
	Fn5812(m, aG, o, Z, p)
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
	iD = Fn5951(m, l0, bJ)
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
	aI = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[36])))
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
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[37])))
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
	uZ = Fn5945(m)
	a = m.M
	if uZ != 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p9
	qc = m.G1
	if a2 != 0 {
		goto cX
	}
	qd = 24961
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qc + qd
	u0 = m.G24
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	u2 = m.Env.PyErr_Format(m, u1, qc+48057, b+32)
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
	uV = Fn5945(m)
	a = m.M
	if uV != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pC
	pF = m.G1
	if cb != 0 {
		goto c0
	}
	pG = 24961
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = pF + pG
	uW = m.G24
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = m.Env.PyErr_Format(m, uX, pF+48057, b+128)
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
	rG = m.G62
	fr = b + 196
	cD = Fn5815(m, rG, fr, -2147483647)
	a = m.M
	if cD == fp {
		qn = fp
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	i7 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[38])))
	fs = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[39])))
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
	rM = m.G30
	if jc == rM {
		goto c6
	}
	rN = m.G31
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
	rR = m.G30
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
	sZ = m.G31
	if lx == sZ {
		goto dd
	}
	s0 = m.G30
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
	Fn5798(m, ab)
	a = m.M
	Fn5798(m, aa)
	a = m.M
	rW = m.G12
	if c == rW {
		goto be
	}
	rX = m.G11
	if c == rX {
		goto be
	}
	rY = m.G5
	if c != rY {
		goto di
	}
be:
	rZ = m.G12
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
	Fn5798(m, aK)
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
	rT = m.G25
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = Fn5842(m, jo, rU)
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
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[40])))
	ac = Fn5813(m, r1)
	a = m.M
	if ac == 0 {
		goto bf
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	r3 = m.G21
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
	dA = Fn5815(m, cG, jA, jz)
	a = m.M
	Fn5798(m, fB)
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
	cH = Fn5902(m, aL, fC, fC)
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
	jH = Fn5906(m, c, jG)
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
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[41])))
	i = Fn5813(m, r7)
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
	r8 = m.G30
	if jM == r8 {
		goto du
	}
	r9 = m.G31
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
	sc = m.G30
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
	kP = Fn5913(m, H, q)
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
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[42])))
	dG = m.Env.PyObject_VectorcallMethod(m, si, b+192, int32(-2147483647), fJ)
	a = m.M
	Fn5798(m, c)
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
	se = m.G25
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = Fn5842(m, jW, sf)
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
	sj = m.G30
	if j2 == sj {
		goto dJ
	}
	sk = m.G31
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
	sn = m.G30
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
	ss = m.G31
	if kh == ss {
		goto dP
	}
	st = m.G30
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
	Fn5798(m, bM)
	a = m.M
	Fn5798(m, bN)
	a = m.M
	sF = Fn5952(m, dH, aR)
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
	Fn5798(m, aW)
	a = m.M
	Fn5798(m, aU)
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
	sG = Fn5945(m)
	a = m.M
	if sG != 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kE
	kH = m.G1
	if aQ != 0 {
		goto dT
	}
	kI = 24961
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kH + kI
	sH = m.G24
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = m.Env.PyErr_Format(m, sI, kH+48057, b+80)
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
	Fn5798(m, bM)
	a = m.M
	Fn5798(m, bN)
	a = m.M
	fQ = 0
	Fn5798(m, fQ)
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
	sp = m.G25
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = Fn5842(m, kd, sq)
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
	sw = m.G24
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.Env.PyErr_Format(m, sx, sv+94881, b+48)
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
	kp = 24961
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ko + kp
	sz = m.G24
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	sB = m.Env.PyErr_Format(m, sA, ko+48057, b+64)
	a = m.M
	dN = fS
	goto t
d0:
	kp = 95378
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
	sE = Fn5944(m, sD, 2)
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
	kI = 95378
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
	sL = m.G21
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
	dQ = Fn5815(m, a0, dO, dP)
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
	cP = Fn5902(m, a1, fZ, fZ)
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
	k9 = Fn5906(m, c, k8)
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
	sO = m.G34
	sP = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[32])))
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
	sV = m.G33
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
	sR = m.G34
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
	s3 = m.G24
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = m.Env.PyErr_Format(m, s4, s2+94881, b)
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
	lF = 24961
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lE + lF
	s6 = m.G24
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = m.Env.PyErr_Format(m, s7, lE+48057, b+16)
	a = m.M
	eC = f5
	goto m
en:
	lF = 95378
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
	tb = Fn5944(m, ta, 2)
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
	te = m.G62
	ge = b + 196
	cV = Fn5815(m, te, ge, -2147483647)
	a = m.M
	if cV == gd {
		pV = gd
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	l7 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[38])))
	gf = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	tf = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[39])))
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
	tk = m.G30
	if mc == tk {
		goto ev
	}
	tl = m.G31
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
	tp = m.G30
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
	uE = m.G31
	if oQ == uE {
		goto eC
	}
	uF = m.G30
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
	uS = m.G21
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
	g2 = Fn5815(m, bc, ev, eu)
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
	Fn5798(m, af)
	a = m.M
	Fn5798(m, ag)
	a = m.M
	tu = m.G12
	if d == tu {
		goto bW
	}
	tv = m.G11
	if d == tv {
		goto bW
	}
	tw = m.G5
	if d != tw {
		goto eJ
	}
bW:
	tx = m.G12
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
	Fn5798(m, a4)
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
	tr = m.G25
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	tt = Fn5842(m, mo, ts)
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
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[40])))
	ah = Fn5813(m, tz)
	a = m.M
	if ah == 0 {
		goto bX
	}
	tA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	tB = m.G21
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
	d2 = Fn5815(m, cX, mB, mA)
	a = m.M
	Fn5798(m, gn)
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
	cY = Fn5902(m, a5, gp, gp)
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
	mI = Fn5906(m, d, mH)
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
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[41])))
	h = Fn5813(m, tF)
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
	tG = m.G30
	if mN == tG {
		goto eV
	}
	tH = m.G31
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
	tK = m.G30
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
	uo = m.G21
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
	I = Fn5815(m, a9, el, em)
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
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[42])))
	d9 = m.Env.PyObject_VectorcallMethod(m, tQ, b+192, int32(-2147483647), gv)
	a = m.M
	Fn5798(m, d)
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
	tM = m.G25
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	tO = Fn5842(m, mY, tN)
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
	tR = m.G30
	if m4 == tR {
		goto fb
	}
	tS = m.G31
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
	tV = m.G30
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
	t0 = m.G31
	if nj == t0 {
		goto fh
	}
	t1 = m.G30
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
	Fn5798(m, bT)
	a = m.M
	Fn5798(m, bR)
	a = m.M
	Fn5798(m, bS)
	a = m.M
	uh = Fn5952(m, eb, a8)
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
	Fn5798(m, b3)
	a = m.M
	Fn5798(m, b4)
	a = m.M
	Fn5798(m, b2)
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
	ui = Fn5945(m)
	a = m.M
	if ui != 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gI
	uj = m.G1
	uk = m.G24
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	um = m.Env.PyErr_Format(m, ul, uj+48057, b+176)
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
	Fn5798(m, bS)
	a = m.M
	Fn5798(m, bT)
	a = m.M
	Fn5798(m, bR)
	a = m.M
	nh = 0
	Fn5798(m, nh)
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
	tX = m.G25
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = Fn5842(m, ne, tY)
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
	t5 = m.G24
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	t7 = m.Env.PyErr_Format(m, t6, t4+94881, b+144)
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
	ns = 24961
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nr + ns
	t8 = m.G24
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = m.Env.PyErr_Format(m, t9, nr+48057, b+160)
	a = m.M
	ek = gE
	goto z
fs:
	ns = 95378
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
		gI = ub + 24961
		gJ = nD
		goto ax
	}
	ud = m.G1
	bV = m.T0[ej].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if bV == 0 {
		gH = 0
		gI = ud + 95378
		gJ = 1
		goto ax
	}
	ue = m.G1
	c3 = m.T0[ej].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if c3 == 0 {
		gH = bV
		gI = ue + 24961
		gJ = 2
		goto ax
	}
	nE = 0
	uf = m.T0[ej].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	ug = Fn5944(m, uf, 3)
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
	n4 = Fn5913(m, I, y)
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
	uq = m.G21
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
	ep = Fn5815(m, ba, en, eo)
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
	da = Fn5902(m, bb, gQ, gQ)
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
	op = Fn5906(m, d, oo)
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
	ut = m.G34
	uu = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[32])))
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
	uA = m.G33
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
	uw = m.G34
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
	uI = m.G24
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	uK = m.Env.PyErr_Format(m, uJ, uH+94881, b+96)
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
	oY = 24961
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oX + oY
	uL = m.G24
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	uN = m.Env.PyErr_Format(m, uM, oX+48057, b+112)
	a = m.M
	di = j
	dj = gW
	goto f
fS:
	oY = 95378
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
	uQ = Fn5944(m, uP, 2)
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
	pG = 95378
	goto c1
cX:
	qd = 95378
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
func Fn6193(m *base.Module, l0 int32) int32 {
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
	bM = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[43]))) = l0
	aE = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[44]))) = aE
	aV = 0
	if aE != 0 {
		goto ao
	}
	h = aV
	i = 1
b:
	tn = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[43])))
	if kQ == 0 {
		goto ap
	}
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[44])))
	if h^1|base.B2i32(tp == 0) != 0 {
		aU = kQ
		goto aq
	}
	bK = m.G1
	Fn6207(m, bK+39677, i, bK+3786)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[43])))
	if kR == 0 {
		goto g
	}
	aU = kR
aq:
	tq = m.G1
	*(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[43]))) = 0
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
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[43])))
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
	m.Env.PyErr_SetString(m, kZ, kX+91602)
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
	bR = m.Env.PyImport_AddModuleRef(m, bQ+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[45]))) = bR
	if bR == 0 {
		h = aV
		i = 1
		goto b
	}
	bS = m.G1
	bT = m.Env.PyImport_AddModuleRef(m, bS+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[46]))) = bT
	if bT == 0 {
		h = aV
		i = 1
		goto b
	}
	bU = 0
	aW = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[43])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[45])))
	k2 = m.Env.PyObject_SetAttrString(m, k0, aW+76223, k1)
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
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aY + 39682
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aY + 49329
	bV = g + 64
	k4 = m.Env.PyOS_snprintf(m, bV, int32(200), aY+66380, g+32)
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
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[47]))) = bY
	if bY == 0 {
		h = bX
		i = 1
		goto b
	}
	bZ = 0
	b0 = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, b0+95378, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[48]))) = b1
	if b1 == 0 {
		h = bZ
		i = 1
		goto b
	}
	b2 = 0
	b3 = m.G1
	b4 = m.Env.PyUnicode_FromStringAndSize(m, b3+95378, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[49]))) = b4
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
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k7+332608+a1))))
	T = b6
	aF = k8 | 65280
	H = a1 + 1
aw:
	if aF&1 == 0 {
		goto ax
	}
	k9 = m.G1
	la = int32(*(*uint8)(unsafe.Add(a, uint32(k9+332608+H))))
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
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(le+331552+aJ))))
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
	b9 = lb + 332608 + H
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
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc+332608+H+2))))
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
	m.Env.PyErr_SetString(m, tm, tk+64509)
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
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[50]))) = ch
	if ch == 0 {
		goto i
	}
	lj = m.G1
	ci = m.Env.PyBytes_FromStringAndSize(m, aM+34, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[51]))) = ci
	if ci == 0 {
		goto i
	}
	lk = m.G1
	cj = m.Env.PyBytes_FromStringAndSize(m, aM+51, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[52]))) = cj
	if cj == 0 {
		goto i
	}
	ll = m.G1
	ck = m.Env.PyBytes_FromStringAndSize(m, aM+64, int32(44))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[53]))) = ck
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
	ln = *(*int32)(unsafe.Add(a, uint32(lm+881188+a9)))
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
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[54]))) = co
	if co == 0 {
		h = V
		i = U
		goto b
	}
	lq = m.G1
	cp = m.Env.PyLong_FromLong(m, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[55]))) = cp
	if cp == 0 {
		h = V
		i = U
		goto b
	}
	lr = m.G1
	cq = m.Env.PyLong_FromLong(m, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[56]))) = cq
	if cq == 0 {
		h = V
		i = U
		goto b
	}
	ls = m.G1
	cr = m.Env.PyLong_FromLong(m, int32(103))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[57]))) = cr
	if cr == 0 {
		h = V
		i = U
		goto b
	}
	lt = m.G1
	ba = lt + 882680
	bb = -126
aH:
	lu = m.G1
	lv = int32(*(*int16)(unsafe.Add(a, uint32(lu+336960+bb+126))))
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
	cw = Fn6194(m, 0, cv+728272, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[58]))) = cw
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
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[58])))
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
	*(*int32)(unsafe.Add(a, uint32(lh+881188+aJ+404))) = aL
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
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[59])))
	if lC == 0 {
		goto aL
	}
	bc = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[43])))
	lE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[60])))
	lF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[61])))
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
	lI = m.Env.PyDict_GetItemString(m, bd, lH+39682)
	a = m.M
	if lI != 0 {
		goto aM
	}
	cA = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[43])))
	lK = m.Env.PyDict_SetItemString(m, bd, cA+39682, lJ)
	a = m.M
	if lK < 0 {
		goto f
	}
aM:
	lL = Fn6195(m)
	a = m.M
	if lL < 0 {
		goto f
	}
	lM = Fn6196(m)
	a = m.M
	if lM < 0 {
		goto f
	}
	lN = Fn6197(m)
	a = m.M
	if lN < 0 {
		goto f
	}
	lO = Fn6198(m)
	a = m.M
	if lO < 0 {
		goto f
	}
	aN = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = lR
	lS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[65])))
	E = Fn6199(m, lS, g+64)
	a = m.M
	if E == 0 {
		goto f
	}
	be = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[64])))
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
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[66])))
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
	Fn6192(m, bl)
	a = m.M
	Fn6192(m, bk)
	a = m.M
	Fn6192(m, bj)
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
	l9 = m.Env.PyErr_Format(m, l8, l6+84550, g)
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
	md = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = md
	me = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = me
	cL = 1
	X = Fn6200(m, g+64, 2)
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
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[44])))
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
	mf = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[44])))
	mg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[69])))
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
	mi = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[67])))
	mj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[70])))
	mk = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[71])))
	b = Fn6201(m, mi, mj, mk)
	a = m.M
	if b == 0 {
		h = cL
		i = 7
		goto b
	}
	cP = 26
	an = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[72])))
	mm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[70])))
	mn = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[44])))
	mo = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[73])))
	F = Fn6202(m, an+728144, 1, ml, mm, mn, mo)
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
	bo = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = bo
	cQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cQ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cQ + 1
aW:
	cR = 0
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[75])))
	mt = Fn6203(m, b, ms, F)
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
	mu = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[76])))
	mv = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[70])))
	mw = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[44])))
	mx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[77])))
	Y = Fn6202(m, ao+728160, bp, mu, mv, mw, mx)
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
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[78])))
	I = Fn6204(m, mA, g+68, -2147483647)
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
	cX = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[79])))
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
	mG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[80])))
	mH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[70])))
	mI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[44])))
	mJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[81])))
	Z = Fn6202(m, ap+728176, br, mG, mH, mI, mJ)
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
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[78])))
	J = Fn6204(m, mM, g+68, -2147483647)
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
	c5 = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[82])))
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
	mS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[83])))
	mT = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[70])))
	mU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[44])))
	mV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[84])))
	aa = Fn6202(m, aq+728192, bt, mS, mT, mU, mV)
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
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[78])))
	K = Fn6204(m, mY, g+68, -2147483647)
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
	dd = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[85])))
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
	m4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[86])))
	m5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[70])))
	m6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[44])))
	m7 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[87])))
	ab = Fn6202(m, ar+728208, bv, m4, m5, m6, m7)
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
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[78])))
	L = Fn6204(m, na, g+68, -2147483647)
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
	dl = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[88])))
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
	ng = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[89])))
	nh = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[70])))
	ni = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[44])))
	nj = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[90])))
	ac = Fn6202(m, as+728224, bx, ng, nh, ni, nj)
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
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[78])))
	N = Fn6204(m, nm, g+68, -2147483647)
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
	dt = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[91])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[92])))
	dA = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[93])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[94])))
	dF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[95])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[96])))
	dK = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[97])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[98])))
	dP = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[99])))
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
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[100])))
	dU = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[101])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[102])))
	dZ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[103])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[104])))
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[105])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[106])))
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[107])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[108])))
	ee = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[109])))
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
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[110])))
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[111])))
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
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[112])))
	eo = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[113])))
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
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[114])))
	et = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[115])))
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
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[116])))
	ey = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[117])))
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
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[118])))
	eD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[119])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[120])))
	eI = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[121])))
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
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[122])))
	eN = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[123])))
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
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[124])))
	eS = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[125])))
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
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[126])))
	eX = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[127])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[128])))
	e2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[129])))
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
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[130])))
	e7 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[131])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[132])))
	fc = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[133])))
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
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[134])))
	fh = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[135])))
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
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[136])))
	fm = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[137])))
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
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[138])))
	fr = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[139])))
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
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[140])))
	fw = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[141])))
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
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[142])))
	fB = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[143])))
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
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[144])))
	fG = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[145])))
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
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[146])))
	fL = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[147])))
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
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[148])))
	fQ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[149])))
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
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[150])))
	fV = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[151])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[152])))
	f0 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[153])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[154])))
	f5 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[155])))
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
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[156])))
	ga = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[157])))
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
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[158])))
	gf = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[159])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[160])))
	gk = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[161])))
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
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[162])))
	gq = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[163])))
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
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[163])))
	gs = m.Env.PyObject_GetItem(m, b, pN)
	a = m.M
	if gs != 0 {
		O = gs
		goto O
	}
	pO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[163])))
	gt = Fn6205(m, pP)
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
	gu = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[164])))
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
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[165])))
	gB = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[166])))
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
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[166])))
	gD = m.Env.PyObject_GetItem(m, b, p0)
	a = m.M
	if gD != 0 {
		P = gD
		goto Q
	}
	p1 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[166])))
	gE = Fn6205(m, p2)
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
	gF = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[167])))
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
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[168])))
	gM = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[169])))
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
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[170])))
	gR = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[171])))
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
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[171])))
	gT = m.Env.PyObject_GetItem(m, b, qh)
	a = m.M
	if gT != 0 {
		Q = gT
		goto S
	}
	qi = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[171])))
	gU = Fn6205(m, qj)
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
	gV = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[172])))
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
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[173])))
	g2 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[174])))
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
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[175])))
	g7 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[176])))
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
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[177])))
	hc = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[178])))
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
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[179])))
	hh = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[180])))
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
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[180])))
	hj = m.Env.PyObject_GetItem(m, b, qG)
	a = m.M
	if hj != 0 {
		R = hj
		goto U
	}
	qH = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[180])))
	hk = Fn6205(m, qI)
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
	hl = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[181])))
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
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[182])))
	hs = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[183])))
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
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[184])))
	hx = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[185])))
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
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[186])))
	hC = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[187])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[188])))
	hH = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[189])))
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
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[190])))
	hM = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[191])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[192])))
	hR = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[193])))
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
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[194])))
	hW = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[195])))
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
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[196])))
	h1 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[197])))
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[198])))
	h6 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[199])))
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
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[200])))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[201])))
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
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[202])))
	ih = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[203])))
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
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[204])))
	im = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[205])))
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
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[206])))
	ir = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[207])))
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
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[208])))
	iw = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[209])))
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
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[210])))
	iB = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[211])))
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
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[212])))
	iG = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[213])))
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
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[214])))
	iL = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[215])))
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
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[216])))
	iQ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[217])))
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
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[218])))
	iV = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[219])))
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
	r2 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[67])))
	r3 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[47])))
	y = Fn6206(m, r2, r3, b)
	a = m.M
	if y == 0 {
		kv = 7
		goto N
	}
	r4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	aR = 6
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[64])))
	ad = Fn6205(m, r6)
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
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[63])))
	at = Fn6205(m, r8)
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
	au = Fn6204(m, ad, g+68, -2147483647)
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
	ae = Fn6204(m, au, g+68, -2147483647)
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
	r9 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[44])))
	sa = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[67])))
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
	sc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[68])))
	sd = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[70])))
	se = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[220])))
	f = Fn6201(m, sc, sd, se)
	a = m.M
	if f == 0 {
		h = 1
		i = 188
		goto b
	}
	je = 196
	av = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[221])))
	sg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[70])))
	sh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[44])))
	si = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[222])))
	S = Fn6202(m, av+728240, 1, sf, sg, sh, si)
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
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[75])))
	sm = Fn6203(m, f, sl, S)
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
	sn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[223])))
	so = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[70])))
	sp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[44])))
	sq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[224])))
	G = Fn6202(m, aw+728256, bE, sn, so, sp, sq)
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
	jk = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[225])))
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
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[226])))
	jr = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[227])))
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[228])))
	jw = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[229])))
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
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[230])))
	jB = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[231])))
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
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[232])))
	jG = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[233])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[234])))
	jL = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[235])))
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
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[236])))
	jQ = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[237])))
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
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[238])))
	jV = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[239])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[240])))
	j0 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[241])))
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
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[242])))
	j5 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[243])))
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
	s7 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[68])))
	s8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[47])))
	z = Fn6206(m, s7, s8, f)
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
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[64])))
	af = Fn6205(m, tb)
	a = m.M
	if af == 0 {
		p = z
		q = ax
		r = aS
		s = f
		goto d
	}
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[62])))
	ay = Fn6205(m, td)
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
	az = Fn6204(m, af, g+68, -2147483647)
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
	ag = Fn6204(m, az, g+68, -2147483647)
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
	te = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[44])))
	tf = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[68])))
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
	th = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[44])))
	ti = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[244])))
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
	m.Env.PyErr_SetString(m, tu, ts+39677)
	a = m.M
	goto g
ar:
	kU = 0
	goto as
}
func Fn9333(m *base.Module, l0 int32) int32 {
	a := m.M
	var mK, c, mL, eb, mM, mN, mO, ec, ed, cg, cW, ee, ef, eg, eh, ei int32
	var ej, cX, mP, mQ, mR, mS, cY, ek, cZ, el, mT, em, c0, mU, en, mV int32
	var eo, ep, eq, er, es, et, eu, c1, z, bx, ev, ew, c2, mW, mX, aX int32
	var ch, aB, mY, mZ, ex, ey, m0, ez, eA, c3, by, m1, m2, c4, ci, c5 int32
	var c6, cj, ck, c7, c8, cl, c9, m3, m4, eB, eC, cm, m5, cn, eD, eE int32
	var m6, eF, eG, da, co, eH, m7, eI, eJ, db, dc, eK, eL, eM, eN, eO int32
	var dd, eP, m8, m9, na, eQ, cp, nb, eR, eS, nc, eT, nd, ne, eU, bz int32
	var eV, eW, eX, eY, nf, ng, eZ, nh, ni, de, nj, e0, nk, nl, nm, df int32
	var nn, no, np, nq, dg, nr, ns, e1, nt, nu, nv, nw, nx, ny, nz, Q int32
	var nA, dh, nB, nC, aY, e2, nD, nE, nF, e3, e4, di, nG, nH, aZ, e5 int32
	var nI, nJ, nK, e6, e7, cq, nL, nM, a0, e8, nN, nO, nP, e9, fa, dj int32
	var nQ, nR, A, dk, fb, fc, a1, fd, a2, fe, nS, nT, nU, ff, fg, a3 int32
	var fh, nV, nW, nX, fi, fj, a4, fk, nY, nZ, n0, fl, fm, fn, fo, fp int32
	var n1, n2, aC, fq, n3, fr, a5, fs, n4, n5, n6, ft, fu, fv, fw, cr int32
	var n7, n8, n9, oa, B, dl, fx, fy, a6, fz, a7, fA, ob, oc, od, fB int32
	var fC, a8, fD, oe, of, og, fE, fF, a9, fG, oh, oi, oj, fH, fI, fJ int32
	var fK, dm, ok, ol, om, L, fL, fM, cs, fN, ba, fO, on, oo, op, fP int32
	var fQ, bb, fR, oq, or, os, fS, fT, fU, fV, fW, ot, ou, aD, fX, ov int32
	var fY, bc, fZ, ow, ox, oy, f0, f1, f2, f3, oz, oA, ap, oB, f4, oC int32
	var f5, oD, oE, aE, f6, f7, oF, oG, bA, bd, f8, f9, ga, gb, gc, gd int32
	var oH, oI, oJ, ge, gf, J, gg, dn, gh, oK, oL, oM, do, gi, oN, oO int32
	var oP, bB, oQ, oR, oS, oT, aq, oU, bC, gj, gk, oV, oW, oX, gl, gm int32
	var oY, oZ, aF, N, gn, gp, o0, o1, o2, gq, gr, o3, o4, o5, dp, gs int32
	var o6, o7, o8, bD, o9, pa, pb, pc, aG, pd, bE, be, gt, gu, gv, gw int32
	var gx, gy, pe, pf, pg, gz, gA, ph, pi, O, C, gB, ct, gC, pj, pk int32
	var pl, gD, gE, pm, pn, po, dq, gF, pp, pq, pr, bF, ps, pt, pu, pv int32
	var aH, pw, bG, bf, gG, gH, gI, gJ, gK, gL, px, py, pz, gM, gN, H int32
	var gO, dr, gP, pA, pB, pC, gQ, gR, pD, pE, pF, gS, gT, pG, pH, pI int32
	var bH, pJ, pK, pL, pM, ar, pN, bI, ds, gU, pO, pP, pQ, gV, gW, pR int32
	var pS, R, pT, pU, as, pV, gX, pW, gY, pX, pY, aI, gZ, g0, pZ, bg int32
	var g1, g2, bh, g3, g4, g5, g6, g7, g8, t, dt, g9, ha, hb, f, hc int32
	var hd, he, g, cu, du, hf, p0, p1, b, hg, hh, p2, p3, hi, hj, hk int32
	var p4, p5, I, hl, u, hm, hn, p6, p7, p8, ho, hp, p9, qa, qb, hq int32
	var hr, qc, qd, qe, hs, ht, qf, qg, qh, dv, hu, qi, qj, qk, bJ, ql int32
	var qm, qn, qo, at, qp, qq, dw, hv, bK, aJ, hw, hx, hy, hz, dx, qr int32
	var qs, qt, hA, qu, qv, hB, hC, hD, hE, hF, qw, qx, au, qy, qz, bL int32
	var dy, qA, qB, aK, hG, hH, D, hI, hJ, hK, qC, qD, qE, hL, hM, qF int32
	var qG, qH, hN, hO, qI, qJ, qK, hP, hQ, qL, qM, qN, hR, hS, qO, qP int32
	var qQ, dz, hT, qR, qS, qT, bM, qU, qV, qW, qX, av, qY, qZ, dA, hU int32
	var bN, bO, hV, hW, hX, hY, aL, hZ, h0, h1, h2, h3, q0, q1, q2, h4 int32
	var q3, q4, h5, h6, dB, dC, dD, h7, h8, i, h9, ia, ib, q5, q6, q7 int32
	var ic, id, q8, q9, ra, ie, ig, rb, rc, rd, ih, ii, re, rf, rg, ij int32
	var ik, rh, ri, rj, dE, il, rk, rl, rm, bP, rn, ro, rp, rq, P, rr int32
	var rs, dF, im, bQ, rt, ru, rv, in, rw, rx, io, ip, iq, ir, is, aw int32
	var it, iu, iv, ry, rz, rA, bR, rB, rC, rD, rE, S, rF, bS, rG, rH int32
	var rI, iw, rJ, rK, ix, iy, iz, iA, iB, iC, iD, K, iE, iF, iG, rL int32
	var rM, rN, dG, iH, rO, rP, rQ, bT, rR, rS, rT, rU, T, rV, bU, rW int32
	var rX, rY, iI, rZ, r0, iJ, iK, iL, iM, iN, ax, iO, iP, iQ, r1, r2 int32
	var r3, bV, r4, r5, r6, r7, U, r8, bW, r9, sa, sb, iR, sc, sd, iS int32
	var iT, iU, iV, iW, iX, iY, E, iZ, i0, i1, se, sf, sg, i2, i3, sh int32
	var si, sj, dH, i4, sk, sl, sm, bX, sn, so, sp, sq, V, sr, bY, ss int32
	var st, su, i5, sv, sw, i6, i7, i8, i9, ja, W, jb, jc, jd, sx, sy int32
	var sz, dI, je, sA, sB, sC, bZ, sD, sE, sF, sG, X, sH, b0, sI, sJ int32
	var sK, jf, sL, sM, jg, jh, ji, jj, jk, jl, jm, F, jn, jo, jp, sN int32
	var sO, sP, jq, jr, sQ, sR, sS, dJ, js, sT, sU, sV, b1, sW, sX, sY int32
	var sZ, Y, s0, b2, s1, s2, s3, jt, s4, s5, ju, jv, jw, jx, jy, Z int32
	var jz, jA, jB, s6, s7, s8, dK, jC, s9, ta, tb, b3, tc, td, te, tf int32
	var aa, tg, b4, th, ti, tj, jD, tk, tl, jE, jF, jG, jH, jI, jJ, jK int32
	var b5, tm, tn, to, tp, ay, jL, tq, tr, ts, tt, jM, tu, tv, jN, jO int32
	var jP, jQ, cv, jR, jS, ab, jT, dL, jU, tw, tx, ty, b6, tz, tA, tB int32
	var tC, ac, tD, b7, tE, tF, tG, jV, tH, tI, jW, jX, jY, jZ, j0, ad int32
	var j1, j2, j3, tJ, tK, tL, dM, j4, tM, tN, tO, b8, tP, tQ, tR, tS int32
	var ae, tT, b9, tU, tV, tW, j5, tX, tY, j6, j7, j8, j9, ka, kb, kc int32
	var af, kd, dN, ke, tZ, t0, t1, ca, t2, t3, t4, t5, ag, t6, cb, t7 int32
	var t8, t9, kf, ua, ub, kg, kh, ki, kj, kk, uc, ud, aM, kl, km, kn int32
	var ko, kp, ue, kq, kr, uf, ug, uh, ks, kt, ku, kv, kw, kx, ky, kz int32
	var kA, bi, kB, kC, ui, uj, uk, kD, kE, dO, dP, kF, kG, kH, kI, kJ int32
	var kK, dQ, kL, kM, kN, kO, kP, kQ, dR, dS, kR, kS, kT, kU, kV, kW int32
	var dT, kX, kY, kZ, k0, k1, k2, cc, cd, k3, k4, k5, k6, k7, k8, dU int32
	var k9, la, lb, lc, ld, le, ce, cf, lf, lg, lh, li, lj, lk, ll, lm int32
	var ln, lo, lp, lq, cw, cx, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA int32
	var lB, lC, az, aA, lD, lE, lF, lG, lH, lI, aN, lJ, lK, lL, lM, lN int32
	var lO, dV, cy, lP, lQ, ah, ai, aj, dW, dX, dY, cz, cA, cB, cC, aO int32
	var aP, aQ, lR, lS, lT, lU, cD, cE, lV, bj, bk, bl, bm, bn, bo, lW int32
	var lX, lY, lZ, l1, l2, l3, l4, l5, l6, l7, l8, l9, bp, ak, al, am int32
	var an, ao, w, v, x, y, ma, mb, G, j, k, h, l, n, o, p int32
	var q, r, s, mc, md, me, mf, cF, mg, mh, mi, mj, mk, ml, mm, mn int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var mo, mp, bq, br, bs, bt, bu, bv, bw, cO, cP, cQ, cR, cS, cT, cU int32
	var mq, mr, aR, aS, aT, aU, aV, aW, ms, mt, mu, mv, mw, mx, my, mz int32
	var mA, mB, mC, ul, um, un, d7, d8, mD, mE, d, e, uo, mF, up, uq int32
	var d9, mG, cV, ur, mH, mI, us, ut, uu, uv, uw, ux, mJ, ea int32
	var uy int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mT, oU, pd, pw, pN, qp, qY, rr, rF, rV, r8, sr, sH, s0, tg, tq
	_, _, _, _ = tD, tT, t6, ue
	mK = m.G0
	c = mK - 256
	m.G0 = c
	mL = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[245])))
	if eb == 0 {
		goto bF
	}
	if eb != l0 {
		goto bG
	}
	ea = 0
V:
	m.G0 = c + 256
	return ea
bF:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ec {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ec + 1
bH:
	ed = m.G1
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[245]))) = l0
	cg = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[246]))) = cg
	cW = 0
	if cg != 0 {
		goto bI
	}
	d = cW
	e = 1
a:
	uo = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[245])))
	if mF == 0 {
		goto bJ
	}
	up = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[246])))
	if d^1|base.B2i32(uq == 0) != 0 {
		cV = mF
		goto bK
	}
	d9 = m.G1
	Fn9351(m, d9+20906, e, d9+3646)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[245])))
	if mG == 0 {
		goto h
	}
	cV = mG
bK:
	ur = m.G1
	*(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[245]))) = 0
	mH = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < mH {
		goto h
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = mI
	if mI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
h:
	uw = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[245])))
	if ux != 0 {
		goto bL
	}
	mJ = -1
bM:
	ea = mJ
	goto V
bG:
	mM = m.G1
	mN = m.G6
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	m.Env.PyErr_SetString(m, mO, mM+90218)
	a = m.M
	ea = -1
	goto V
bI:
	ee = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ee {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ee + 1
bN:
	ef = m.G1
	eg = m.Env.PyImport_AddModuleRef(m, ef+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[247]))) = eg
	if eg == 0 {
		d = cW
		e = 1
		goto a
	}
	eh = m.G1
	ei = m.Env.PyImport_AddModuleRef(m, eh+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[248]))) = ei
	if ei == 0 {
		d = cW
		e = 1
		goto a
	}
	ej = 0
	cX = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[245])))
	mQ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[247])))
	mR = m.Env.PyObject_SetAttrString(m, mP, cX+76223, mQ)
	a = m.M
	if !(ej <= mR) {
		d = ej
		e = 1
		goto a
	}
	mS = m.G7
	cY = *(*int32)(unsafe.Add(a, uint32(mS)))
	if cY&-65536 == 51314688 {
		goto bO
	}
	ek = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(cY) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(cY)>>(uint(ek)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	cZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cZ + 20911
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cZ + 49329
	el = c + 48
	mT = m.Env.PyOS_snprintf(m, el, int32(200), cZ+66380, c+ek)
	a = m.M
	em = 1
	c0 = 0
	mU = m.Env.PyErr_WarnEx(m, c0, el, em)
	a = m.M
	if mU < c0 {
		d = c0
		e = em
		goto a
	}
bO:
	en = 0
	mV = m.G1
	eo = m.Env.PyTuple_New(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[249]))) = eo
	if eo == 0 {
		d = en
		e = 1
		goto a
	}
	ep = 0
	eq = m.G1
	er = m.Env.PyBytes_FromStringAndSize(m, eq+95378, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[250]))) = er
	if er == 0 {
		d = ep
		e = 1
		goto a
	}
	es = 0
	et = m.G1
	eu = m.Env.PyUnicode_FromStringAndSize(m, et+95378, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[251]))) = eu
	if eu == 0 {
		d = es
		e = 1
		goto a
	}
	c1 = 0
	z = m.Env.PyBytes_FromStringAndSize(m, c1, int32(4637))
	a = m.M
	if z == c1 {
		d = c1
		e = 1
		goto a
	}
	bx = z + 16
	ev = 0
	ew = ev
	c2 = ev
bP:
	mW = m.G1
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(mW+526352+c2))))
	aX = ew
	ch = mX | 65280
	aB = c2 + 1
bQ:
	if ch&1 == 0 {
		goto bR
	}
	mY = m.G1
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(mY+526352+aB))))
	*(*uint8)(unsafe.Add(a, uint32(bx+aX))) = uint8(mZ)
	ex = 1
	cj = aX + ex
	ck = aB + ex
bS:
	if 4637 <= uint32(cj) {
		goto bT
	}
	if ch&512 == 0 {
		ew = cj
		c2 = ck
		goto bP
	}
	aX = cj
	ch = int32(uint32(ch) >> 1)
	aB = ck
	goto bQ
bT:
	if ck != 2867 {
		goto bU
	}
	c7 = 0
	c8 = c7
	cl = c7
	c9 = c7
bV:
	m3 = m.G1
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(m3+525728+cl))))
	eB = m4 & 1023
	eC = 0
	cm = m.Env.PyUnicode_DecodeUTF8(m, bx+c8, eB, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cm
	if cm == eC {
		cn = cm
		goto W
	}
	if uint32(c9) < 26 {
		cn = cm
		goto W
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cn = m5
W:
	if cn != 0 {
		goto bW
	}
	eD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eD {
		goto X
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eE
	if eE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	d = 0
	e = 1
	goto a
bR:
	ey = aB + 2
	m0 = m.G1
	ez = m0 + 526352 + aB
	eA = int32(*(*int8)(unsafe.Add(a, uint32(ez))))
	c3 = eA & 255
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ez+1))))
	if eA <= -1 {
		goto bX
	}
	c4 = ey
	ci = by
	c5 = c3
Y:
	c6 = ci + 3
	if c6 == 0 {
		goto bY
	}
	base.MemoryCopy(m, bx+aX, bx+(aX-(c5+ci))+-3, c6)
bY:
	cj = c6 + aX
	ck = c4
	goto bS
bX:
	if !(base.I32_extend8_s(by) < 0) {
		c4 = ey
		ci = by & 31
		c5 = by<<2&384 + c3
		goto Y
	}
	m1 = m.G1
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(m1+526352+aB+2))))
	c4 = aB + 3
	ci = m2
	c5 = by<<7&16256 + c3
	goto Y
bU:
	ul = m.G1
	um = m.G6
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	m.Env.PyErr_SetString(m, un, ul+64509)
	a = m.M
	d7 = 0
	d8 = 1
	mD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mD {
		d = d7
		e = d8
		goto a
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mE
	if mE != 0 {
		d = d7
		e = d8
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = d7
	e = d8
	goto a
bZ:
	da = eF
	co = -72
b0:
	eH = m.G1
	m7 = int32(*(*uint16)(unsafe.Add(a, uint32(eH+526272+co+72))))
	eI = m7 & 511
	eJ = m.Env.PyBytes_FromStringAndSize(m, bx+da, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH+917684+co+800))) = eJ
	if eJ != 0 {
		goto b1
	}
	db = 0
	dc = 1
	eK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eK {
		d = db
		e = dc
		goto a
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eL
	if eL != 0 {
		d = db
		e = dc
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = db
	e = dc
	goto a
bW:
	m6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(m6+917684+cl+192))) = cn
	eF = c8 + eB
	eG = c9 + 1
	if eG != 134 {
		c8 = eF
		cl = cl + 4
		c9 = eG
		goto bV
	}
	goto bZ
b2:
	eN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eN {
		goto Z
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eO
	if eO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Z:
	dd = 192
b3:
	eP = 1
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8+917684+dd)))
	na = m.Env.PyObject_Hash(m, m9)
	a = m.M
	if na == -1 {
		goto b4
	}
	eQ = dd + 4
	if eQ != 800 {
		dd = eQ
		goto b3
	}
	cp = 0
	nb = m.G1
	eR = m.Env.PyLong_FromLong(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[252]))) = eR
	if eR == cp {
		d = cp
		e = eP
		goto a
	}
	eS = 1
	nc = m.G1
	eT = m.Env.PyLong_FromLong(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[253]))) = eT
	if eT == 0 {
		d = cp
		e = eS
		goto a
	}
	nd = m.Env.PyErr_Occurred(m)
	a = m.M
	if nd != 0 {
		goto d
	}
	ne = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = ne
	eU = 1
	bz = m.Env.PyTuple_Pack(m, eU, c)
	a = m.M
	if bz == 0 {
		goto b5
	}
	eV = m.G1
	eW = Fn9334(m, 0, eV+775488, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[254]))) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eX {
		eZ = eW
		goto b6
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eY
	if eY != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
b7:
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[254])))
	eZ = ng
b6:
	if eZ != 0 {
		goto aa
	}
b5:
	nh = m.Env.PyErr_Occurred(m)
	a = m.M
	if nh == 0 {
		goto aa
	}
	d = 1
	e = eU
	goto a
b1:
	eM = co + 4
	if eM != 0 {
		da = da + eI
		co = eM
		goto b0
	}
	goto b2
d:
	mC = 1
	d = mC
	e = mC
	goto a
p:
	if aS == 0 {
		goto t
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ms {
		goto t
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mt
	if mt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	if aV == 0 {
		goto u
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < mu {
		goto u
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mv
	if mv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
u:
	if aW == 0 {
		goto v
	}
	mw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < mw {
		goto v
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = mx
	if mx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
v:
	if aU == 0 {
		goto w
	}
	my = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < my {
		goto w
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mz
	if mz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
w:
	if aT == 0 {
		d = Q
		e = aR
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mA {
		d = Q
		e = aR
		goto a
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mB
	if mB != 0 {
		d = Q
		e = aR
		goto a
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	d = Q
	e = aR
	goto a
ab:
	mq = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < mq {
		aR = cO
		aS = cP
		aT = cQ
		aU = cS
		aV = cT
		aW = cU
		goto p
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = mr
	if mr != 0 {
		aR = cO
		aS = cP
		aT = cQ
		aU = cS
		aV = cT
		aW = cU
		goto p
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	aR = cO
	aS = cP
	aT = cQ
	aU = cS
	aV = cT
	aW = cU
	goto p
m:
	if bt == 0 {
		aR = bq
		aS = br
		aT = bs
		aU = bu
		aV = bv
		aW = bw
		goto p
	}
	cO = bq
	cP = br
	cQ = bs
	cR = bt
	cS = bu
	cT = bv
	cU = bw
	goto ab
ac:
	mo = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < mo {
		bq = cG
		br = cH
		bs = cI
		bt = cJ
		bu = cK
		bv = cL
		bw = cM
		goto m
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = mp
	if mp != 0 {
		bq = cG
		br = cH
		bs = cI
		bt = cJ
		bu = cK
		bv = cL
		bw = cM
		goto m
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	bq = cG
	br = cH
	bs = cI
	bt = cJ
	bu = cK
	bv = cL
	bw = cM
	goto m
ad:
	if d6 == 0 {
		bq = dZ
		br = d0
		bs = d1
		bt = d2
		bu = d3
		bv = d4
		bw = d5
		goto m
	}
	cG = dZ
	cH = d0
	cI = d1
	cJ = d2
	cK = d3
	cL = d4
	cM = d5
	cN = d6
	goto ac
ae:
	mm = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < mm {
		goto af
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = mn
	if mn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
af:
	dZ = me
	d0 = mi
	d1 = mh
	d2 = mf
	d3 = ml
	d4 = mj
	d5 = mk
	d6 = mg
	goto ad
b:
	mc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mc {
		goto ag
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = md
	if md != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	if l == 0 {
		dZ = j
		d0 = p
		d1 = o
		d2 = k
		d3 = s
		d4 = q
		d5 = r
		d6 = n
		goto ad
	}
	me = j
	mf = k
	cF = l
	mg = n
	mh = o
	mi = p
	mj = q
	mk = r
	ml = s
	goto ae
c:
	ma = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ma {
		goto ah
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = mb
	if mb != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	G = 0
	if y == G {
		bq = w
		br = G
		bs = G
		bt = x
		bu = G
		bv = G
		bw = G
		goto m
	}
	j = w
	k = x
	h = y
	l = G
	n = G
	o = G
	p = G
	q = G
	r = G
	s = G
	goto b
e:
	w = am
	v = an
	x = ao
	y = 0
	goto c
f:
	am = ak
	an = al
	ao = 0
	goto e
ai:
	d = 1
	e = 17
	goto a
aj:
	bp = 0
	me = l7
	mf = bp
	cF = l8
	mg = bp
	mh = l9
	mi = bp
	mj = bp
	mk = bp
	ml = bp
	goto ae
ak:
	d = 1
	e = 27
	goto a
al:
	l6 = 0
	j = lX
	k = lY
	h = lZ
	l = l1
	n = l2
	o = l6
	p = l3
	q = l4
	r = l5
	s = l6
	goto b
l:
	lW = 0
	lX = bj
	lY = bk
	lZ = bl
	l1 = bm
	l2 = bn
	l3 = bo
	l4 = lW
	l5 = lW
	goto al
q:
	lV = 0
	bj = 27
	bk = lV
	bl = N
	bm = aF
	bn = cE
	bo = lV
	goto l
am:
	d = 1
	e = 34
	goto a
an:
	cD = 0
	cG = lR
	cH = lS
	cI = cD
	cJ = lT
	cK = cD
	cL = cD
	cM = cD
	cN = lU
	goto ac
j:
	lR = aO
	lS = 0
	lT = aP
	lU = aQ
	goto an
ao:
	lR = dr
	lS = gS
	lT = 0
	lU = H
	goto an
r:
	cC = 0
	cO = cz
	cP = cC
	cQ = cA
	cR = cB
	cS = cC
	cT = cC
	cU = cC
	goto ab
x:
	aO = 102
	aP = dX
	aQ = dY
	goto j
g:
	dW = 0
	j = 116
	k = f
	h = g
	l = b
	n = ah
	o = dW
	p = ai
	q = aj
	r = dW
	s = dW
	goto b
ap:
	ah = lP
	ai = lQ
	aj = 0
	goto g
y:
	cy = 0
	j = 126
	k = f
	h = g
	l = b
	n = dV
	o = cy
	p = cy
	q = cy
	r = au
	s = cy
	goto b
aq:
	j = 125
	k = f
	h = g
	l = b
	n = lK
	o = 0
	p = lL
	q = lM
	r = lN
	s = lO
	goto b
k:
	lJ = 0
	j = 125
	k = f
	h = g
	l = b
	n = aN
	o = D
	p = lJ
	q = lJ
	r = au
	s = aK
	goto b
ar:
	lI = 0
	j = 140
	k = f
	h = g
	l = b
	n = lE
	o = lI
	p = lF
	q = lG
	r = lH
	s = lI
	goto b
i:
	lD = 0
	lE = az
	lF = aA
	lG = lD
	lH = lD
	goto ar
as:
	lC = 0
	j = 166
	k = f
	h = g
	l = b
	n = ly
	o = lC
	p = lz
	q = lA
	r = lB
	s = lC
	goto b
at:
	lx = 0
	ly = iu
	lz = lx
	lA = lx
	lB = aw
	goto as
au:
	lw = 0
	j = 169
	k = f
	h = g
	l = b
	n = ls
	o = lw
	p = lt
	q = lu
	r = lv
	s = lw
	goto b
s:
	lr = 0
	ls = cw
	lt = cx
	lu = lr
	lv = lr
	goto au
av:
	lq = 0
	j = 172
	k = f
	h = g
	l = b
	n = lm
	o = lq
	p = ln
	q = lo
	r = lp
	s = lq
	goto b
aw:
	ll = 0
	lm = iP
	ln = ll
	lo = ll
	lp = ax
	goto av
ax:
	lk = 0
	j = 176
	k = f
	h = g
	l = b
	n = lg
	o = lk
	p = lh
	q = li
	r = lj
	s = lk
	goto b
n:
	lf = 0
	lg = ce
	lh = cf
	li = lf
	lj = lf
	goto ax
ay:
	le = 0
	j = 194
	k = f
	h = g
	l = b
	n = la
	o = le
	p = lb
	q = lc
	r = ld
	s = le
	goto b
z:
	k9 = 0
	la = dU
	lb = k9
	lc = k9
	ld = W
	goto ay
az:
	k8 = 0
	j = 206
	k = f
	h = g
	l = b
	n = k4
	o = k8
	p = k5
	q = k6
	r = k7
	s = k8
	goto b
o:
	k3 = 0
	k4 = cc
	k5 = cd
	k6 = k3
	k7 = k3
	goto az
aA:
	k2 = 0
	j = 220
	k = f
	h = g
	l = b
	n = kY
	o = k2
	p = kZ
	q = k0
	r = k1
	s = k2
	goto b
A:
	kX = 0
	kY = dT
	kZ = kX
	k0 = kX
	k1 = Z
	goto aA
aB:
	kW = 0
	j = 230
	k = f
	h = g
	l = b
	n = kS
	o = kW
	p = kT
	q = kU
	r = kV
	s = kW
	goto b
B:
	kR = 0
	kS = dR
	kT = dS
	kU = kR
	kV = kR
	goto aB
aC:
	kQ = 0
	j = 233
	k = f
	h = g
	l = b
	n = kM
	o = kQ
	p = kN
	q = kO
	r = kP
	s = kQ
	goto b
C:
	kL = 0
	kM = dQ
	kN = kL
	kO = kL
	kP = ad
	goto aC
aD:
	kK = 0
	j = 247
	k = f
	h = g
	l = b
	n = kG
	o = kK
	p = kH
	q = kI
	r = kJ
	s = kK
	goto b
D:
	kF = 0
	kG = dO
	kH = dP
	kI = kF
	kJ = kF
	goto aD
b4:
	d = 0
	e = eP
	goto a
aa:
	ni = m.Env.PyErr_Occurred(m)
	a = m.M
	if ni != 0 {
		goto d
	}
	de = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[254])))
	e0 = Fn9334(m, nj, de+775576, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[255]))) = e0
	if e0 != 0 {
		goto b8
	}
	nk = m.Env.PyErr_Occurred(m)
	a = m.M
	if nk != 0 {
		goto d
	}
b8:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[256])))
	if nm == 0 {
		goto b9
	}
	df = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[245])))
	no = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[257])))
	np = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[258])))
	nq = m.Env.PyObject_SetAttr(m, nn, no, np)
	a = m.M
	if nq < 0 {
		goto d
	}
b9:
	dg = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dg == 0 {
		goto d
	}
	nr = m.G1
	ns = m.Env.PyDict_GetItemString(m, dg, nr+20911)
	a = m.M
	if ns != 0 {
		goto ca
	}
	e1 = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[245])))
	nu = m.Env.PyDict_SetItemString(m, dg, e1+20911, nt)
	a = m.M
	if nu < 0 {
		goto d
	}
ca:
	nv = Fn9335(m)
	a = m.M
	if nv < 0 {
		goto d
	}
	nw = Fn9336(m)
	a = m.M
	if nw < 0 {
		goto d
	}
	nx = Fn9337(m)
	a = m.M
	if nx < 0 {
		goto d
	}
	ny = Fn9338(m)
	a = m.M
	if ny < 0 {
		goto d
	}
	nz = Fn9339(m)
	a = m.M
	if nz < 0 {
		goto d
	}
	Q = 1
	nA = Fn9340(m)
	a = m.M
	if !(0 <= nA) {
		d = Q
		e = 1
		goto a
	}
	dh = 0
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[259])))
	aY = Fn9341(m, nC, dh, dh)
	a = m.M
	if aY == 0 {
		d = Q
		e = 6
		goto a
	}
	e2 = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[246])))
	nE = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[259])))
	nF = m.Env.PyDict_SetItem(m, nD, nE, aY)
	a = m.M
	if !(0 <= nF) {
		am = 6
		an = aY
		ao = dh
		goto e
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e3 {
		goto aE
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e4
	if e4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aE:
	di = 0
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[260])))
	aZ = Fn9341(m, nH, di, di)
	a = m.M
	if aZ == 0 {
		d = Q
		e = 7
		goto a
	}
	e5 = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[246])))
	nJ = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[260])))
	nK = m.Env.PyDict_SetItem(m, nI, nJ, aZ)
	a = m.M
	if !(0 <= nK) {
		am = 7
		an = aZ
		ao = di
		goto e
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e6 {
		goto aF
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e7
	if e7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aF:
	cq = 0
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[261])))
	a0 = Fn9341(m, nM, cq, cq)
	a = m.M
	if a0 == 0 {
		d = Q
		e = 8
		goto a
	}
	e8 = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[246])))
	nO = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[261])))
	nP = m.Env.PyDict_SetItem(m, nN, nO, a0)
	a = m.M
	if !(0 <= nP) {
		am = 8
		an = a0
		ao = cq
		goto e
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e9 {
		goto aG
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fa
	if fa != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aG:
	dj = m.G1
	uy = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = uy
	nQ = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[264])))
	A = Fn9341(m, nR, c+48, 3)
	a = m.M
	if A == 0 {
		d = Q
		e = 9
		goto a
	}
	dk = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[263])))
	fc = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[265])))
	a1 = 9
	fd = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[262])))
	a2 = Fn9342(m, A, fd)
	a = m.M
	if a2 == 0 {
		am = a1
		an = A
		ao = cq
		goto e
	}
	fe = 0
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[246])))
	nU = m.Env.PyDict_SetItem(m, nT, fd, a2)
	a = m.M
	if nU < fe {
		w = a1
		v = A
		x = fe
		y = a2
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ff {
		goto aH
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fg
	if fg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aH:
	a3 = Fn9342(m, A, fc)
	a = m.M
	if a3 == 0 {
		ak = a1
		al = A
		goto f
	}
	fh = 0
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[246])))
	nX = m.Env.PyDict_SetItem(m, nW, fc, a3)
	a = m.M
	if nX < fh {
		w = a1
		v = A
		x = fh
		y = a3
		goto c
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fi {
		goto aI
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fj
	if fj != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aI:
	a4 = Fn9342(m, A, fb)
	a = m.M
	if a4 == 0 {
		ak = a1
		al = A
		goto f
	}
	fk = 0
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[246])))
	n0 = m.Env.PyDict_SetItem(m, nZ, fb, a4)
	a = m.M
	if n0 < fk {
		w = a1
		v = A
		x = fk
		y = a4
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fl {
		goto aJ
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fm
	if fm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aJ:
	fn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fn {
		goto aK
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fo
	if fo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aK:
	fp = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[267])))
	aC = Fn9341(m, n2, c+48, 1)
	a = m.M
	if aC == 0 {
		d = 1
		e = 10
		goto a
	}
	fq = 10
	n3 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[266])))
	a5 = Fn9342(m, aC, fr)
	a = m.M
	if a5 == 0 {
		ak = fq
		al = aC
		goto f
	}
	fs = 0
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[246])))
	n6 = m.Env.PyDict_SetItem(m, n5, fr, a5)
	a = m.M
	if n6 < fs {
		w = fq
		v = aC
		x = fs
		y = a5
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ft {
		goto aL
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fu
	if fu != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aL:
	fv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fv {
		goto aM
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fw
	if fw != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aM:
	cr = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n8
	n9 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n9
	oa = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[271])))
	B = Fn9341(m, oa, c+48, 3)
	a = m.M
	if B == 0 {
		d = 1
		e = 11
		goto a
	}
	dl = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[270])))
	fy = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[269])))
	a6 = 11
	fz = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[268])))
	a7 = Fn9342(m, B, fz)
	a = m.M
	if a7 == 0 {
		ak = a6
		al = B
		goto f
	}
	fA = 0
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[246])))
	od = m.Env.PyDict_SetItem(m, oc, fz, a7)
	a = m.M
	if od < fA {
		w = a6
		v = B
		x = fA
		y = a7
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fB {
		goto aN
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fC
	if fC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aN:
	a8 = Fn9342(m, B, fy)
	a = m.M
	if a8 == 0 {
		ak = a6
		al = B
		goto f
	}
	fD = 0
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[246])))
	og = m.Env.PyDict_SetItem(m, of, fy, a8)
	a = m.M
	if og < fD {
		w = a6
		v = B
		x = fD
		y = a8
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fE {
		goto aO
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fF
	if fF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aO:
	a9 = Fn9342(m, B, fx)
	a = m.M
	if a9 == 0 {
		ak = a6
		al = B
		goto f
	}
	fG = 0
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[246])))
	oj = m.Env.PyDict_SetItem(m, oi, fx, a9)
	a = m.M
	if oj < fG {
		w = a6
		v = B
		x = fG
		y = a9
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fH {
		goto aP
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fI
	if fI != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aP:
	fJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fJ {
		goto aQ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fK
	if fK != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aQ:
	dm = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ol
	om = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[274])))
	L = Fn9341(m, om, c+48, 2)
	a = m.M
	if L == 0 {
		d = 1
		e = 13
		goto a
	}
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[273])))
	cs = 13
	fN = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[272])))
	ba = Fn9342(m, L, fN)
	a = m.M
	if ba == 0 {
		ak = cs
		al = L
		goto f
	}
	fO = 0
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[246])))
	op = m.Env.PyDict_SetItem(m, oo, fN, ba)
	a = m.M
	if op < fO {
		w = cs
		v = L
		x = fO
		y = ba
		goto c
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fP {
		goto aR
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fQ
	if fQ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aR:
	bb = Fn9342(m, L, fM)
	a = m.M
	if bb == 0 {
		ak = cs
		al = L
		goto f
	}
	fR = 0
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[246])))
	os = m.Env.PyDict_SetItem(m, or, fM, bb)
	a = m.M
	if os < fR {
		w = cs
		v = L
		x = fR
		y = bb
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fS {
		goto aS
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fT
	if fT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aS:
	fU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fU {
		goto aT
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fV
	if fV != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aT:
	fW = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[275])))
	aD = Fn9341(m, ou, c+48, 1)
	a = m.M
	if aD == 0 {
		d = 1
		e = 15
		goto a
	}
	fX = 15
	ov = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[267])))
	bc = Fn9342(m, aD, fY)
	a = m.M
	if bc == 0 {
		ak = fX
		al = aD
		goto f
	}
	fZ = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[246])))
	oy = m.Env.PyDict_SetItem(m, ox, fY, bc)
	a = m.M
	if oy < fZ {
		w = fX
		v = aD
		x = fZ
		y = bc
		goto c
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f0 {
		goto aU
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f1
	if f1 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aU:
	f2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f2 {
		goto aV
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f3
	if f3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aV:
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[260])))
	ap = Fn9343(m, oA)
	a = m.M
	if ap == 0 {
		goto ai
	}
	oB = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[276])))
	oC = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if f5 == 0 {
		goto cb
	}
	oD = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, ap, f4)
	a = m.M
	aE = oD
cc:
	if aE != 0 {
		goto cd
	}
	l7 = 17
	l8 = ap
	l9 = 0
	goto aj
cb:
	oE = m.Env.PyObject_GetAttr(m, ap, f4)
	a = m.M
	aE = oE
	goto cc
cd:
	f6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f6 {
		goto aW
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f7
	if f7 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aW:
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[257])))
	bA = Fn9343(m, oG)
	a = m.M
	if bA == 0 {
		aO = 17
		aP = 0
		aQ = aE
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bA
	bd = Fn9344(m, aE, c+52, -2147483647)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f8 {
		goto aX
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = f9
	if f9 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aX:
	ga = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ga {
		goto aY
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gb
	if gb != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aY:
	if bd == 0 {
		goto ai
	}
	gc = 0
	gd = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[246])))
	oI = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[277])))
	oJ = m.Env.PyDict_SetItem(m, oH, oI, bd)
	a = m.M
	if !(gc <= oJ) {
		am = 17
		an = bd
		ao = gc
		goto e
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ge {
		goto aZ
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gf
	if gf != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aZ:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		d = 1
		e = 23
		goto a
	}
	gg = 0
	dn = 23
	gh = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[278])))
	oL = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[269])))
	oM = m.Env.PyDict_SetItem(m, J, oK, oL)
	a = m.M
	if oM < gg {
		am = dn
		an = J
		ao = gg
		goto e
	}
	do = 0
	gi = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[279])))
	oO = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[280])))
	oP = m.Env.PyDict_SetItem(m, J, oN, oO)
	a = m.M
	if oP < do {
		am = dn
		an = J
		ao = do
		goto e
	}
	bB = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[281])))
	oR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[282])))
	oS = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[246])))
	oT = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[283])))
	aq = Fn9345(m, bB+775200, oQ, oR, oS, oT)
	a = m.M
	if aq == 0 {
		am = dn
		an = J
		ao = do
		goto e
	}
	oU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = J
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bC + 1
	if bC == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	gj = 0
	gk = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[246])))
	oW = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[281])))
	oX = m.Env.PyDict_SetItem(m, oV, oW, aq)
	a = m.M
	if !(gj <= oX) {
		aO = 23
		aP = gj
		aQ = aq
		goto j
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gl {
		goto a0
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gm
	if gm != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a0:
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[270])))
	aF = Fn9343(m, oZ)
	a = m.M
	if aF == 0 {
		goto ak
	}
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		l7 = 27
		l8 = aF
		l9 = 0
		goto aj
	}
	gn = 0
	gp = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[284])))
	o1 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[285])))
	o2 = m.Env.PyDict_SetItem(m, N, o0, o1)
	a = m.M
	if o2 < gn {
		cE = gn
		goto q
	}
	gq = 0
	gr = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[286])))
	o4 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[287])))
	o5 = m.Env.PyDict_SetItem(m, N, o3, o4)
	a = m.M
	if o5 < gq {
		cE = gq
		goto q
	}
	dp = 0
	gs = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[279])))
	o7 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[285])))
	o8 = m.Env.PyDict_SetItem(m, N, o6, o7)
	a = m.M
	if o8 < dp {
		cE = dp
		goto q
	}
	bD = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[288])))
	pa = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[282])))
	pb = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[246])))
	pc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[289])))
	aG = Fn9345(m, bD+775216, o9, pa, pb, pc)
	a = m.M
	if aG == 0 {
		cE = dp
		goto q
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = N
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bE + 1
	if bE == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bE
	if bE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aG
	be = Fn9344(m, aF, c+52, -2147483647)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gt {
		goto a1
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gu
	if gu != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a1:
	gv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gv {
		goto a2
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gw
	if gw != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a2:
	if be == 0 {
		goto ak
	}
	gx = 0
	gy = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[246])))
	pf = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[288])))
	pg = m.Env.PyDict_SetItem(m, pe, pf, be)
	a = m.M
	if !(gx <= pg) {
		aO = 27
		aP = gx
		aQ = be
		goto j
	}
	gz = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gz {
		goto a3
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gA
	if gA != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a3:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[270])))
	O = Fn9343(m, pi)
	a = m.M
	if O == 0 {
		goto am
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		cz = 34
		cA = 0
		cB = O
		goto r
	}
	gB = 0
	ct = 34
	gC = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[284])))
	pk = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[290])))
	pl = m.Env.PyDict_SetItem(m, C, pj, pk)
	a = m.M
	if pl < gB {
		w = ct
		v = C
		x = O
		y = gB
		goto c
	}
	gD = 0
	gE = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[286])))
	pn = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[287])))
	po = m.Env.PyDict_SetItem(m, C, pm, pn)
	a = m.M
	if po < gD {
		w = ct
		v = C
		x = O
		y = gD
		goto c
	}
	dq = 0
	gF = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[279])))
	pq = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[290])))
	pr = m.Env.PyDict_SetItem(m, C, pp, pq)
	a = m.M
	if pr < dq {
		w = ct
		v = C
		x = O
		y = dq
		goto c
	}
	bF = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[288])))
	pt = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[282])))
	pu = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[246])))
	pv = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[291])))
	aH = Fn9345(m, bF+775232, ps, pt, pu, pv)
	a = m.M
	if aH == 0 {
		w = ct
		v = C
		x = O
		y = dq
		goto c
	}
	pw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+76)) = C
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bG {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bG + 1
	if bG == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aH
	bf = Fn9344(m, O, c+52, -2147483647)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gG {
		goto a4
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gH
	if gH != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a4:
	gI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gI {
		goto a5
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gJ
	if gJ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a5:
	if bf == 0 {
		goto am
	}
	gK = 0
	gL = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[246])))
	py = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[288])))
	pz = m.Env.PyDict_SetItem(m, px, py, bf)
	a = m.M
	if !(gK <= pz) {
		aO = 34
		aP = gK
		aQ = bf
		goto j
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gM {
		goto a6
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gN
	if gN != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a6:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		d = 1
		e = 41
		goto a
	}
	gO = 0
	dr = 41
	gP = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[284])))
	pB = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[290])))
	pC = m.Env.PyDict_SetItem(m, H, pA, pB)
	a = m.M
	if pC < gO {
		aO = dr
		aP = gO
		aQ = H
		goto j
	}
	gQ = 0
	gR = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[286])))
	pE = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[287])))
	pF = m.Env.PyDict_SetItem(m, H, pD, pE)
	a = m.M
	if pF < gQ {
		aO = dr
		aP = gQ
		aQ = H
		goto j
	}
	gS = 0
	gT = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[279])))
	pH = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[290])))
	pI = m.Env.PyDict_SetItem(m, H, pG, pH)
	a = m.M
	if pI < gS {
		goto ao
	}
	bH = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[288])))
	pK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[282])))
	pL = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[246])))
	pM = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[292])))
	ar = Fn9345(m, bH+775248, pJ, pK, pL, pM)
	a = m.M
	if ar == 0 {
		goto ao
	}
	pN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = H
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bI + 1
	if bI == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	ds = 0
	gU = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[246])))
	pP = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[288])))
	pQ = m.Env.PyDict_SetItem(m, pO, pP, ar)
	a = m.M
	if !(ds <= pQ) {
		cz = 41
		cA = ds
		cB = ar
		goto r
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gV {
		goto a7
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gW
	if gW != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a7:
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[265])))
	R = Fn9343(m, pS)
	a = m.M
	if R == 0 {
		d = 1
		e = 102
		goto a
	}
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[267])))
	as = Fn9343(m, pU)
	a = m.M
	if as == 0 {
		cz = 102
		cA = ds
		cB = R
		goto r
	}
	pV = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[293])))
	pW = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(pW)+72))
	if gY == 0 {
		goto ce
	}
	pX = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, as, gX)
	a = m.M
	aI = pX
cf:
	if aI == 0 {
		dX = R
		dY = as
		goto x
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gZ {
		goto a8
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = g0
	if g0 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aI
	pZ = m.G20
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pZ
	bg = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if bg != 0 {
		goto cg
	}
	kl = 102
	km = R
	kn = aI
	ko = 0
ch:
	kp = 0
	bj = kl
	bk = km
	bl = kn
	bm = ko
	bn = kp
	bo = kp
	goto l
ce:
	pY = m.Env.PyObject_GetAttr(m, as, gX)
	a = m.M
	aI = pY
	goto cf
ci:
	ue = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	kq = 0
	kr = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[246])))
	ug = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[294])))
	uh = m.Env.PyDict_SetItem(m, uf, ug, aM)
	a = m.M
	if kq <= uh {
		goto cj
	}
	ks = 0
	lX = cu
	lY = f
	lZ = g
	l1 = b
	l2 = kq
	l3 = ks
	l4 = ks
	l5 = aM
	goto al
cg:
	g1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g1 {
		goto a9
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g2
	if g2 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a9:
	bh = Fn9346(m, R, bg)
	a = m.M
	if bh == 0 {
		dX = R
		dY = bg
		goto x
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g3 {
		goto ba
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g4
	if g4 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ba:
	g5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < g5 {
		goto bb
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = g6
	if g6 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bh
	g7 = 102
	g8 = 0
	t = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if t == 0 {
		dt = 0
		bj = g7
		bk = dt
		bl = bh
		bm = g8
		bn = dt
		bo = dt
		goto l
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < g9 {
		goto bc
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ha
	if ha != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bc:
	hb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hb {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hb + 1
ck:
	f = Fn9347(m, t)
	a = m.M
	if f == 0 {
		hc = 0
		bj = g7
		bk = hc
		bl = t
		bm = g8
		bn = t
		bo = hc
		goto l
	}
	hd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hd {
		goto bd
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = he
	if he != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bd:
	g = Fn9348(m, f)
	a = m.M
	if g == 0 {
		dX = f
		dY = t
		goto x
	}
	cu = 102
	du = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[294])))
	p0 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[282])))
	p1 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[295])))
	b = Fn9349(m, g, f, hf, hf, p0, p1)
	a = m.M
	if b == 0 {
		hg = 0
		bj = cu
		bk = f
		bl = g
		bm = hg
		bn = t
		bo = hg
		goto l
	}
	if f == t {
		goto cl
	}
	hh = 0
	p2 = m.G1
	p3 = m.Env.PyDict_SetItemString(m, b, p2+76538, t)
	a = m.M
	if p3 < hh {
		bj = cu
		bk = f
		bl = g
		bm = b
		bn = t
		bo = hh
		goto l
	}
cl:
	hi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hi {
		goto be
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hj
	if hj != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
be:
	hk = 0
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[270])))
	I = Fn9343(m, p5)
	a = m.M
	if I == 0 {
		hl = 0
		ah = hk
		ai = hl
		aj = hl
		goto g
	}
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		lP = hk
		lQ = I
		goto ap
	}
	hm = 0
	hn = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[296])))
	p7 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[287])))
	p8 = m.Env.PyDict_SetItem(m, u, p6, p7)
	a = m.M
	if p8 < hm {
		ah = hm
		ai = I
		aj = u
		goto g
	}
	ho = 0
	hp = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[297])))
	qa = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[298])))
	qb = m.Env.PyDict_SetItem(m, u, p9, qa)
	a = m.M
	if qb < ho {
		ah = ho
		ai = I
		aj = u
		goto g
	}
	hq = 0
	hr = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[299])))
	qd = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[280])))
	qe = m.Env.PyDict_SetItem(m, u, qc, qd)
	a = m.M
	if qe < hq {
		ah = hq
		ai = I
		aj = u
		goto g
	}
	hs = 0
	ht = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[300])))
	qg = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[287])))
	qh = m.Env.PyDict_SetItem(m, u, qf, qg)
	a = m.M
	if qh < hs {
		ah = hs
		ai = I
		aj = u
		goto g
	}
	dv = 0
	hu = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[279])))
	qj = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[301])))
	qk = m.Env.PyDict_SetItem(m, u, qi, qj)
	a = m.M
	if qk < dv {
		ah = dv
		ai = I
		aj = u
		goto g
	}
	bJ = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[302])))
	qm = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[282])))
	qn = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[246])))
	qo = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[303])))
	at = Fn9345(m, bJ+775264, ql, qm, qn, qo)
	a = m.M
	if at == 0 {
		ah = dv
		ai = I
		aj = u
		goto g
	}
	qp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	qq = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = dw
	hv = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hv {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hv + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = u
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bK {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bK + 1
	if bK == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = at
	aJ = Fn9344(m, I, c+52, -2147483647)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hw {
		goto bf
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hx
	if hx != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bf:
	hy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hy {
		goto bg
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hz
	if hz != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bg:
	if aJ == 0 {
		dx = 0
		ah = dx
		ai = dx
		aj = dx
		goto g
	}
	qr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qs = m.G9
	qt = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[305])))
	if qr != qs {
		goto cn
	}
	qu = m.Env.PyDict_SetItem(m, b, hA, aJ)
	a = m.M
	hB = qu
co:
	hC = 0
	if hB < hC {
		lP = aJ
		lQ = hC
		goto ap
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hD {
		goto bh
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hE
	if hE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bh:
	hF = 0
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[270])))
	au = Fn9343(m, qx)
	a = m.M
	if au != 0 {
		goto cp
	}
	dB = hF
	dC = 0
bi:
	dD = 0
	lK = dB
	lL = dC
	lM = dD
	lN = dD
	lO = dD
	goto aq
cn:
	qv = m.Env.PyObject_SetItem(m, b, hA, aJ)
	a = m.M
	hB = qv
	goto co
cq:
	h7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < h7 {
		goto bj
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h8
	if h8 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bj:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto cr
	}
	h9 = 0
	az = h9
	aA = h9
	goto i
cp:
	qy = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[273])))
	bL = Fn9343(m, qz)
	a = m.M
	if bL == 0 {
		dV = hF
		goto y
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dy
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = qB
	aK = Fn9344(m, bL, c+52, -2147483647)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hG {
		goto bk
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hH
	if hH != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bk:
	if aK == 0 {
		dV = dy
		goto y
	}
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		hI = 0
		lK = dy
		lL = hI
		lM = hI
		lN = au
		lO = aK
		goto aq
	}
	hJ = 0
	hK = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[296])))
	qD = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[287])))
	qE = m.Env.PyDict_SetItem(m, D, qC, qD)
	a = m.M
	if qE < hJ {
		aN = hJ
		goto k
	}
	hL = 0
	hM = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[297])))
	qG = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[298])))
	qH = m.Env.PyDict_SetItem(m, D, qF, qG)
	a = m.M
	if qH < hL {
		aN = hL
		goto k
	}
	hN = 0
	hO = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[299])))
	qJ = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[280])))
	qK = m.Env.PyDict_SetItem(m, D, qI, qJ)
	a = m.M
	if qK < hN {
		aN = hN
		goto k
	}
	hP = 0
	hQ = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[300])))
	qM = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[287])))
	qN = m.Env.PyDict_SetItem(m, D, qL, qM)
	a = m.M
	if qN < hP {
		aN = hP
		goto k
	}
	hR = 0
	hS = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[307])))
	qP = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[280])))
	qQ = m.Env.PyDict_SetItem(m, D, qO, qP)
	a = m.M
	if qQ < hR {
		aN = hR
		goto k
	}
	dz = 0
	hT = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[279])))
	qS = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[301])))
	qT = m.Env.PyDict_SetItem(m, D, qR, qS)
	a = m.M
	if qT < dz {
		aN = dz
		goto k
	}
	bM = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[302])))
	qV = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[282])))
	qW = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[246])))
	qX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[308])))
	av = Fn9345(m, bM+775280, qU, qV, qW, qX)
	a = m.M
	if av == 0 {
		aN = dz
		goto k
	}
	qY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	qZ = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(av)+64)) = dA
	hU = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < hU {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = hU + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = D
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bN + 1
	if bN == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bN
	if bN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	bO = Fn9344(m, aK, c+52, -2147483647)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hV {
		goto bl
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hW
	if hW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bl:
	hX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hX {
		goto bm
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hY
	if hY != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bm:
	if bO == 0 {
		dV = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bO
	aL = Fn9344(m, au, c+52, -2147483647)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hZ {
		goto bn
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = h0
	if h0 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bn:
	h1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h1 {
		goto bo
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h2
	if h2 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bo:
	if aL == 0 {
		h3 = 0
		dB = h3
		dC = h3
		goto bi
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q1 = m.G9
	q2 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[305])))
	if q0 != q1 {
		goto ct
	}
	q3 = m.Env.PyDict_SetItem(m, b, h4, aL)
	a = m.M
	h5 = q3
cu:
	h6 = 0
	if h6 <= h5 {
		goto cq
	}
	dB = aL
	dC = h6
	goto bi
ct:
	q4 = m.Env.PyObject_SetItem(m, b, h4, aL)
	a = m.M
	h5 = q4
	goto cu
cr:
	ia = 0
	ib = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[296])))
	q6 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[287])))
	q7 = m.Env.PyDict_SetItem(m, i, q5, q6)
	a = m.M
	if q7 < ia {
		az = i
		aA = ia
		goto i
	}
	ic = 0
	id = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[297])))
	q9 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[298])))
	ra = m.Env.PyDict_SetItem(m, i, q8, q9)
	a = m.M
	if ra < ic {
		az = i
		aA = ic
		goto i
	}
	ie = 0
	ig = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[299])))
	rc = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[280])))
	rd = m.Env.PyDict_SetItem(m, i, rb, rc)
	a = m.M
	if rd < ie {
		az = i
		aA = ie
		goto i
	}
	ih = 0
	ii = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[300])))
	rf = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[287])))
	rg = m.Env.PyDict_SetItem(m, i, re, rf)
	a = m.M
	if rg < ih {
		az = i
		aA = ih
		goto i
	}
	ij = 0
	ik = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[307])))
	ri = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[280])))
	rj = m.Env.PyDict_SetItem(m, i, rh, ri)
	a = m.M
	if rj < ij {
		az = i
		aA = ij
		goto i
	}
	dE = 0
	il = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[279])))
	rl = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[301])))
	rm = m.Env.PyDict_SetItem(m, i, rk, rl)
	a = m.M
	if rm < dE {
		az = i
		aA = dE
		goto i
	}
	bP = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[302])))
	ro = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[282])))
	rp = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[246])))
	rq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[310])))
	P = Fn9345(m, bP+775296, rn, ro, rp, rq)
	a = m.M
	if P == 0 {
		az = i
		aA = dE
		goto i
	}
	rr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	rs = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = dF
	im = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < im {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = im + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = i
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ + 1
	if bQ == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	rt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ru = m.G9
	rv = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[305])))
	if rt != ru {
		goto cw
	}
	rw = m.Env.PyDict_SetItem(m, b, in, P)
	a = m.M
	io = rw
cx:
	ip = 0
	if ip <= io {
		goto cy
	}
	iq = 0
	lE = ip
	lF = iq
	lG = iq
	lH = P
	goto ar
cw:
	rx = m.Env.PyObject_SetItem(m, b, in, P)
	a = m.M
	io = rx
	goto cx
cy:
	ir = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ir {
		goto bp
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = is
	if is != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bp:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw != 0 {
		goto cz
	}
	it = 0
	iz = it
	iA = it
cA:
	iB = 0
	ly = iz
	lz = iA
	lA = iB
	lB = iB
	goto as
cB:
	iC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iC {
		goto bq
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iD
	if iD != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bq:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K != 0 {
		goto cC
	}
	iE = 0
	cw = iE
	cx = iE
	goto s
cz:
	iu = 0
	iv = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[279])))
	rz = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[311])))
	rA = m.Env.PyDict_SetItem(m, aw, ry, rz)
	a = m.M
	if rA < iu {
		goto at
	}
	bR = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[312])))
	rC = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[282])))
	rD = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[246])))
	rE = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[313])))
	S = Fn9345(m, bR+775312, rB, rC, rD, rE)
	a = m.M
	if S == 0 {
		goto at
	}
	rF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = aw
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bS {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bS + 1
	if bS == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
L:
	rG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rH = m.G9
	rI = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[314])))
	if rG != rH {
		goto cD
	}
	rJ = m.Env.PyDict_SetItem(m, b, iw, S)
	a = m.M
	ix = rJ
cE:
	iy = 0
	if iy <= ix {
		goto cB
	}
	iz = S
	iA = iy
	goto cA
cD:
	rK = m.Env.PyObject_SetItem(m, b, iw, S)
	a = m.M
	ix = rK
	goto cE
cC:
	iF = 0
	iG = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[278])))
	rM = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[311])))
	rN = m.Env.PyDict_SetItem(m, K, rL, rM)
	a = m.M
	if rN < iF {
		cw = K
		cx = iF
		goto s
	}
	dG = 0
	iH = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[279])))
	rP = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[290])))
	rQ = m.Env.PyDict_SetItem(m, K, rO, rP)
	a = m.M
	if rQ < dG {
		cw = K
		cx = dG
		goto s
	}
	bT = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[315])))
	rS = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[282])))
	rT = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[246])))
	rU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[316])))
	T = Fn9345(m, bT+775328, rR, rS, rT, rU)
	a = m.M
	if T == 0 {
		cw = K
		cx = dG
		goto s
	}
	rV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = K
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bU + 1
	if bU == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	rW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rX = m.G9
	rY = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[317])))
	if rW != rX {
		goto cF
	}
	rZ = m.Env.PyDict_SetItem(m, b, iI, T)
	a = m.M
	iJ = rZ
cG:
	iK = 0
	if iK <= iJ {
		goto cH
	}
	iL = 0
	ls = iK
	lt = iL
	lu = iL
	lv = T
	goto au
cF:
	r0 = m.Env.PyObject_SetItem(m, b, iI, T)
	a = m.M
	iJ = r0
	goto cG
cH:
	iM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iM {
		goto br
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iN
	if iN != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
br:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax != 0 {
		goto cI
	}
	iO = 0
	iU = iO
	iV = iO
cJ:
	iW = 0
	lm = iU
	ln = iV
	lo = iW
	lp = iW
	goto av
cK:
	iX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iX {
		goto bs
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iY
	if iY != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bs:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto cL
	}
	iZ = 0
	ce = iZ
	cf = iZ
	goto n
cI:
	iP = 0
	iQ = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[279])))
	r2 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[301])))
	r3 = m.Env.PyDict_SetItem(m, ax, r1, r2)
	a = m.M
	if r3 < iP {
		goto aw
	}
	bV = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[318])))
	r5 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[282])))
	r6 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[246])))
	r7 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[319])))
	U = Fn9345(m, bV+775344, r4, r5, r6, r7)
	a = m.M
	if U == 0 {
		goto aw
	}
	r8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = ax
	bW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bW {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bW + 1
	if bW == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
N:
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sa = m.G9
	sb = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[320])))
	if r9 != sa {
		goto cM
	}
	sc = m.Env.PyDict_SetItem(m, b, iR, U)
	a = m.M
	iS = sc
cN:
	iT = 0
	if iT <= iS {
		goto cK
	}
	iU = U
	iV = iT
	goto cJ
cM:
	sd = m.Env.PyObject_SetItem(m, b, iR, U)
	a = m.M
	iS = sd
	goto cN
cL:
	i0 = 0
	i1 = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[278])))
	sf = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[311])))
	sg = m.Env.PyDict_SetItem(m, E, se, sf)
	a = m.M
	if sg < i0 {
		ce = E
		cf = i0
		goto n
	}
	i2 = 0
	i3 = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[284])))
	si = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[290])))
	sj = m.Env.PyDict_SetItem(m, E, sh, si)
	a = m.M
	if sj < i2 {
		ce = E
		cf = i2
		goto n
	}
	dH = 0
	i4 = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[279])))
	sl = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[301])))
	sm = m.Env.PyDict_SetItem(m, E, sk, sl)
	a = m.M
	if sm < dH {
		ce = E
		cf = dH
		goto n
	}
	bX = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[321])))
	so = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[282])))
	sp = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[246])))
	sq = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[322])))
	V = Fn9345(m, bX+775360, sn, so, sp, sq)
	a = m.M
	if V == 0 {
		ce = E
		cf = dH
		goto n
	}
	sr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = E
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bY + 1
	if bY == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	ss = *(*int32)(unsafe.Add(a, uint32(b)+4))
	st = m.G9
	su = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[323])))
	if ss != st {
		goto cO
	}
	sv = m.Env.PyDict_SetItem(m, b, i5, V)
	a = m.M
	i6 = sv
cP:
	i7 = 0
	if i7 <= i6 {
		goto cQ
	}
	i8 = 0
	lg = i7
	lh = i8
	li = i8
	lj = V
	goto ax
cO:
	sw = m.Env.PyObject_SetItem(m, b, i5, V)
	a = m.M
	i6 = sw
	goto cP
cQ:
	i9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < i9 {
		goto bt
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ja
	if ja != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bt:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W != 0 {
		goto cR
	}
	jb = 0
	ji = jb
	jj = jb
cS:
	jk = 0
	la = ji
	lb = jj
	lc = jk
	ld = jk
	goto ay
cT:
	jl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jl {
		goto bu
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jm
	if jm != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bu:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F != 0 {
		goto cU
	}
	jn = 0
	cc = jn
	cd = jn
	goto o
cR:
	jc = 0
	jd = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[297])))
	sy = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[285])))
	sz = m.Env.PyDict_SetItem(m, W, sx, sy)
	a = m.M
	if sz < jc {
		dU = jc
		goto z
	}
	dI = 0
	je = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[279])))
	sB = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[301])))
	sC = m.Env.PyDict_SetItem(m, W, sA, sB)
	a = m.M
	if sC < dI {
		dU = dI
		goto z
	}
	bZ = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[324])))
	sE = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[282])))
	sF = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[246])))
	sG = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[325])))
	X = Fn9345(m, bZ+775376, sD, sE, sF, sG)
	a = m.M
	if X == 0 {
		dU = dI
		goto z
	}
	sH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = W
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b0 + 1
	if b0 == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
P:
	sI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sJ = m.G9
	sK = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[326])))
	if sI != sJ {
		goto cV
	}
	sL = m.Env.PyDict_SetItem(m, b, jf, X)
	a = m.M
	jg = sL
cW:
	jh = 0
	if jh <= jg {
		goto cT
	}
	ji = X
	jj = jh
	goto cS
cV:
	sM = m.Env.PyObject_SetItem(m, b, jf, X)
	a = m.M
	jg = sM
	goto cW
cU:
	jo = 0
	jp = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[278])))
	sO = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[311])))
	sP = m.Env.PyDict_SetItem(m, F, sN, sO)
	a = m.M
	if sP < jo {
		cc = F
		cd = jo
		goto o
	}
	jq = 0
	jr = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[284])))
	sR = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[290])))
	sS = m.Env.PyDict_SetItem(m, F, sQ, sR)
	a = m.M
	if sS < jq {
		cc = F
		cd = jq
		goto o
	}
	dJ = 0
	js = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[279])))
	sU = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[301])))
	sV = m.Env.PyDict_SetItem(m, F, sT, sU)
	a = m.M
	if sV < dJ {
		cc = F
		cd = dJ
		goto o
	}
	b1 = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[327])))
	sX = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[282])))
	sY = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[246])))
	sZ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[328])))
	Y = Fn9345(m, b1+775392, sW, sX, sY, sZ)
	a = m.M
	if Y == 0 {
		cc = F
		cd = dJ
		goto o
	}
	s0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = F
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = b2 + 1
	if b2 == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s2 = m.G9
	s3 = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[329])))
	if s1 != s2 {
		goto cX
	}
	s4 = m.Env.PyDict_SetItem(m, b, jt, Y)
	a = m.M
	ju = s4
cY:
	jv = 0
	if jv <= ju {
		goto cZ
	}
	jw = 0
	k4 = jv
	k5 = jw
	k6 = jw
	k7 = Y
	goto az
cX:
	s5 = m.Env.PyObject_SetItem(m, b, jt, Y)
	a = m.M
	ju = s5
	goto cY
cZ:
	jx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jx {
		goto bv
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jy
	if jy != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bv:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z != 0 {
		goto c0
	}
	jz = 0
	jG = jz
	jH = jz
c1:
	jI = 0
	kY = jG
	kZ = jH
	k0 = jI
	k1 = jI
	goto aA
c2:
	jJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jJ {
		goto bw
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jK
	if jK != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bw:
	b5 = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[330])))
	tn = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[282])))
	to = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[246])))
	tp = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[331])))
	ay = Fn9345(m, b5+775424, tm, tn, to, tp)
	a = m.M
	if ay != 0 {
		goto c3
	}
	jL = 0
	jP = jL
	jQ = jL
c4:
	cv = 0
	j = 224
	k = f
	h = g
	l = b
	n = jP
	o = cv
	p = jQ
	q = cv
	r = cv
	s = cv
	goto b
c0:
	jA = 0
	jB = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[278])))
	s7 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[311])))
	s8 = m.Env.PyDict_SetItem(m, Z, s6, s7)
	a = m.M
	if s8 < jA {
		dT = jA
		goto A
	}
	dK = 0
	jC = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[279])))
	ta = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[301])))
	tb = m.Env.PyDict_SetItem(m, Z, s9, ta)
	a = m.M
	if tb < dK {
		dT = dK
		goto A
	}
	b3 = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[332])))
	td = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[282])))
	te = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[246])))
	tf = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[333])))
	aa = Fn9345(m, b3+775408, tc, td, te, tf)
	a = m.M
	if aa == 0 {
		dT = dK
		goto A
	}
	tg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = Z
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b4 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b4 + 1
	if b4 == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	th = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ti = m.G9
	tj = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[334])))
	if th != ti {
		goto c5
	}
	tk = m.Env.PyDict_SetItem(m, b, jD, aa)
	a = m.M
	jE = tk
c6:
	jF = 0
	if jF <= jE {
		goto c2
	}
	jG = aa
	jH = jF
	goto c1
c5:
	tl = m.Env.PyObject_SetItem(m, b, jD, aa)
	a = m.M
	jE = tl
	goto c6
c7:
	jR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jR {
		goto bx
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jS
	if jS != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bx:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab != 0 {
		goto c8
	}
	jT = 0
	dR = jT
	dS = jT
	goto B
c3:
	tq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	tr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ts = m.G9
	tt = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[335])))
	if tr != ts {
		goto c9
	}
	tu = m.Env.PyDict_SetItem(m, b, jM, ay)
	a = m.M
	jN = tu
da:
	jO = 0
	if jO <= jN {
		goto c7
	}
	jP = ay
	jQ = jO
	goto c4
c9:
	tv = m.Env.PyObject_SetItem(m, b, jM, ay)
	a = m.M
	jN = tv
	goto da
c8:
	dL = 0
	jU = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[279])))
	tx = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[336])))
	ty = m.Env.PyDict_SetItem(m, ab, tw, tx)
	a = m.M
	if ty < dL {
		dR = ab
		dS = dL
		goto B
	}
	b6 = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[337])))
	tA = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[282])))
	tB = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[246])))
	tC = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[338])))
	ac = Fn9345(m, b6+775440, tz, tA, tB, tC)
	a = m.M
	if ac == 0 {
		dR = ab
		dS = dL
		goto B
	}
	tD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = ab
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b7 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b7 + 1
	if b7 == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b7
	if b7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	tE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tF = m.G9
	tG = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[339])))
	if tE != tF {
		goto db
	}
	tH = m.Env.PyDict_SetItem(m, b, jV, ac)
	a = m.M
	jW = tH
dc:
	jX = 0
	if jX <= jW {
		goto dd
	}
	jY = 0
	kS = jX
	kT = jY
	kU = jY
	kV = ac
	goto aB
db:
	tI = m.Env.PyObject_SetItem(m, b, jV, ac)
	a = m.M
	jW = tI
	goto dc
dd:
	jZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jZ {
		goto by
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = j0
	if j0 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
by:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad != 0 {
		goto de
	}
	j1 = 0
	j8 = j1
	j9 = j1
df:
	ka = 0
	kM = j8
	kN = j9
	kO = ka
	kP = ka
	goto aC
dg:
	kb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kb {
		goto bz
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kc
	if kc != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bz:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af != 0 {
		goto dh
	}
	kd = 0
	dO = kd
	dP = kd
	goto D
de:
	j2 = 0
	j3 = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[340])))
	tK = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[341])))
	tL = m.Env.PyDict_SetItem(m, ad, tJ, tK)
	a = m.M
	if tL < j2 {
		dQ = j2
		goto C
	}
	dM = 0
	j4 = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[279])))
	tN = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[342])))
	tO = m.Env.PyDict_SetItem(m, ad, tM, tN)
	a = m.M
	if tO < dM {
		dQ = dM
		goto C
	}
	b8 = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[343])))
	tQ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[282])))
	tR = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[246])))
	tS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[344])))
	ae = Fn9345(m, b8+775456, tP, tQ, tR, tS)
	a = m.M
	if ae == 0 {
		dQ = dM
		goto C
	}
	tT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = ad
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b9 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b9 + 1
	if b9 == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b9
	if b9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	tU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tV = m.G9
	tW = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[345])))
	if tU != tV {
		goto di
	}
	tX = m.Env.PyDict_SetItem(m, b, j5, ae)
	a = m.M
	j6 = tX
dj:
	j7 = 0
	if j7 <= j6 {
		goto dg
	}
	j8 = ae
	j9 = j7
	goto df
di:
	tY = m.Env.PyObject_SetItem(m, b, j5, ae)
	a = m.M
	j6 = tY
	goto dj
dh:
	dN = 0
	ke = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[279])))
	t0 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[346])))
	t1 = m.Env.PyDict_SetItem(m, af, tZ, t0)
	a = m.M
	if t1 < dN {
		dO = af
		dP = dN
		goto D
	}
	ca = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[347])))
	t3 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[282])))
	t4 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[246])))
	t5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[348])))
	ag = Fn9345(m, ca+775472, t2, t3, t4, t5)
	a = m.M
	if ag == 0 {
		dO = af
		dP = dN
		goto D
	}
	t6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = af
	cb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cb {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cb + 1
	if cb == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cb
	if cb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t8 = m.G9
	t9 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[259])))
	if t7 != t8 {
		goto dk
	}
	ua = m.Env.PyDict_SetItem(m, b, kf, ag)
	a = m.M
	kg = ua
dl:
	kh = 0
	if kh <= kg {
		goto dm
	}
	ki = 0
	kG = kh
	kH = ki
	kI = ki
	kJ = ag
	goto aD
dk:
	ub = m.Env.PyObject_SetItem(m, b, kf, ag)
	a = m.M
	kg = ub
	goto dl
dm:
	kj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kj {
		goto bA
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kk
	if kk != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bA:
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[294])))
	aM = Fn9350(m, g, ud, f, b)
	a = m.M
	if aM != 0 {
		goto ci
	}
	kl = cu
	km = f
	kn = g
	ko = b
	goto ch
cj:
	kt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kt {
		goto bB
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ku
	if ku != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bB:
	kv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kv {
		goto bC
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kw
	if kw != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bC:
	kx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kx {
		goto bD
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ky
	if ky != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bD:
	kz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kz {
		goto bE
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kA
	if kA != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bE:
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		goto d
	}
	kB = 0
	kC = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[246])))
	uj = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[349])))
	uk = m.Env.PyDict_SetItem(m, ui, uj, bi)
	a = m.M
	if !(kB <= uk) {
		cz = 1
		cA = kB
		cB = bi
		goto r
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kD {
		goto h
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kE
	if kE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto h
bJ:
	us = m.Env.PyErr_Occurred(m)
	a = m.M
	if us != 0 {
		goto h
	}
	ut = m.G1
	uu = m.G3
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	m.Env.PyErr_SetString(m, uv, ut+20906)
	a = m.M
	goto h
bL:
	mJ = 0
	goto bM
}
func Fn10795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, cq, b, T, z, U, aB, V, aC, W, aD, X, aE, Y, aF, cr int32
	var cs, Z, aG, aa, ab, ac, aH, aI, aJ, ad, ae, ct, aK, aL, cu, cv int32
	var af, aM, ag, aN, cw, aO, cx, cy, aP, cz, aQ, cA, aR, A, aS, cB int32
	var aT, cC, aU, B, aV, cD, aW, cE, aX, C, aY, ah, ai, aZ, cF, a0 int32
	var a1, aj, h, i, cG, cH, cI, cJ, a2, ak, D, a3, a4, E, a5, a6 int32
	var a7, F, a8, al, am, an, ao, a9, ap, ba, cK, bb, cL, bc, aq, cM int32
	var bd, cN, be, ar, cO, bf, cP, bg, j, k, l, bh, bi, cQ, as, cR int32
	var r, bj, s, cS, bk, bl, cT, cU, cV, bm, cW, cX, cY, bn, c, cZ int32
	var c0, c1, c2, c3, bo, at, au, bp, bq, c4, br, c5, av, c6, t, bs int32
	var bt, c7, c8, c9, bu, da, aw, db, u, bv, bw, dc, dd, de, bx, by int32
	var bz, f, df, dg, ax, ay, bA, bB, bC, bD, bE, v, n, bF, bG, bH int32
	var bI, bJ, bK, e, dh, bL, di, bM, dj, dk, g, G, bN, dl, dm, az int32
	var aA, bO, bP, bQ, bR, bS, w, o, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, d, b3, p, H, b4, b5, I, b6, b7, J, b8, b9, K, ca int32
	var cb, L, cc, cd, x, N, dn, do, dp, O, ce, cf, P, cg, ch, Q int32
	var ci, cj, R, ck, cl, S, cm, cn, co, y int32
	var cp, dq, dr, ds int64
	_, _, _ = cS, cV, dp
	q = 0
	cq = m.G0
	b = cq - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	T = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ds
	if l3 == q {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 39257
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24961
	cS = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto R
	}
	bk = s + 7248
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk
	if l2 < 2 {
		goto T
	}
	bl = 5
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	cT = m.G10
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, s+94797, b)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if P == 0 {
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cg {
		goto g
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ch
	if ch != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q == 0 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		goto h
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj
	if cj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		goto i
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cl
	if cl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if S == 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		goto j
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cn
	if cn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	co = m.G1
	Fn10677(m, co+39090, 248, co+4210)
	a = m.M
	y = 0
f:
	m.G0 = b + 128
	return y
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 39257
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 24961
	dn = m.G10
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, N+94797, b+32)
	a = m.M
	goto d
V:
	x = i + 2
	goto b
W:
	x = i + 3
	goto b
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		goto l
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	if b5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b6 {
		goto m
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	if b7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto o
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		y = p
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		y = p
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		y = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	y = p
	goto f
a:
	b3 = m.G1
	Fn10677(m, b3+39090, d, b3+4210)
	a = m.M
	p = 0
	goto k
p:
	cZ = m.G12
	if c == cZ {
		goto z
	}
	c0 = m.G11
	if c == c0 {
		goto z
	}
	c1 = m.G5
	if c != c1 {
		goto X
	}
z:
	c2 = m.G12
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	au = c3
	bp = base.B2i32(c == c2)
Y:
	if 1073741823 < au {
		goto A
	}
	bq = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	c4 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[353])))
	if bp == 0 {
		goto Z
	}
	c5 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[354])))
	c6 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, br, av, c6)
	a = m.M
	if t == 0 {
		goto aa
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		e = t
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bs + 1
	e = t
B:
	dh = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[355])))
	di = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bM == 0 {
		goto ab
	}
	dj = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, e, bL)
	a = m.M
	g = dj
ac:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto ad
	}
	if 1073741823 < G {
		goto C
	}
	bN = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dm = m.G21
	if dl == dm {
		goto ae
	}
	bS = b + 64 | 4
	w = g
	o = 0
	bT = -2147483644
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bU = Fn10663(m, w, bS, bT)
	a = m.M
	if o == 0 {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bX {
		goto D
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bY
	if bY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if bU != 0 {
		p = bU
		goto k
	}
	d = 257
	goto a
ag:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto E
	}
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bm, cX)
	a = m.M
	if cY != 0 {
		goto ah
	}
	d = 256
	goto a
c:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[353])))
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[354])))
	cR = *(*int32)(unsafe.Add(a, uint32(as)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, as, cR)
	a = m.M
	if r == 0 {
		goto ag
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		c = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bj + 1
	c = r
	goto p
t:
	ak = 0
	switch l2 + -2 {
	case 0:
		al = q
		am = ak
		an = ak
		goto F
	case 1:
		a6 = ak
		a7 = q
		goto G
	case 2:
		a4 = q
		goto H
	case 3:
		goto ai
	default:
		goto Q
	}
u:
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+87)))
	if cs&4 == 0 {
		goto aj
	}
	Z = l2 << 2
	aG = l1 + Z
	aa = b + 64 + Z
	ab = 0
ak:
	ac = ab << 2
	aH = *(*int32)(unsafe.Add(a, uint32(l3+16+ac)))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aI == 0 {
		goto al
	}
	aJ = aI
	ad = aa + 4
	ae = b + 96 + Z
am:
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ct == aH {
		goto an
	}
	aK = 4
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aL != 0 {
		aJ = aL
		ad = ad + aK
		ae = ae + aK
		goto am
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cu = m.G1
	cv = Fn10780(m, aH, b+64, aa, b+124, cu+39257)
	a = m.M
	switch cv + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ao
	}
I:
	aO = ab + 1
	if aO != z {
		ab = aO
		goto ak
	}
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aP != 0 {
		A = aP
		goto aq
	}
	cz = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aQ {
		goto ar
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aQ + 1
ar:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	A = aR
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aS != 0 {
		B = aS
		goto as
	}
	cB = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aT {
		goto at
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aT + 1
at:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	B = aU
as:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV != 0 {
		C = aV
		goto au
	}
	cD = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aW {
		goto av
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aW + 1
av:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aX
	C = aX
au:
	if 1 < l2 {
		j = C
		k = A
		l = B
		goto c
	}
	aY = (2 - l2) & 3
	if aY == 0 {
		aj = l2
		goto aw
	}
	ah = b + 96 + l2<<2
	ai = l2
	aZ = aY
ax:
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cF == 0 {
		x = ai
		goto b
	}
	a0 = ai + 1
	a1 = aZ + -1
	if a1 != 0 {
		ah = ah + 4
		ai = a0
		aZ = a1
		goto ax
	}
	aj = a0
aw:
	if uint32(l2+1) < 3 {
		j = C
		k = A
		l = B
		goto c
	}
	h = b + 96 + aj<<2
	i = aj
ay:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if cG == 0 {
		x = i
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if cH != 0 {
		goto az
	}
	x = i + 1
	goto b
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aE + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	goto v
x:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	goto w
y:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto x
P:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	goto y
aj:
	cx = m.G1
	cy = Fn10782(m, l3, b+64, b+96, l2, z, cx+39257, 1)
	a = m.M
	if cy < 0 {
		goto d
	}
	goto ap
ao:
	ag = *(*int32)(unsafe.Add(a, uint32(aG+ac)))
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aN {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aN + 1
aF:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+cw<<2))) = ag
	goto I
an:
	af = *(*int32)(unsafe.Add(a, uint32(aG+ac)))
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aM {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	goto I
az:
	cI = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if cI == 0 {
		goto V
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if cJ == 0 {
		goto W
	}
	a2 = i + 4
	if a2 != 2 {
		h = h + 16
		i = a2
		goto ay
	}
	j = C
	k = A
	l = B
	goto c
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a9 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ba {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ba + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	if am != 0 {
		aq = am
		goto aJ
	}
	cK = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < bb {
		goto aK
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = bb + 1
aK:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	aq = bc
aJ:
	if an != 0 {
		ar = an
		goto aL
	}
	cM = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < bd {
		goto aM
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = bd + 1
aM:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	ar = be
aL:
	if al != 0 {
		j = al
		k = aq
		l = ar
		goto c
	}
	cO = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < bf {
		goto aN
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = bf + 1
aN:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	j = bg
	k = aq
	l = ar
	goto c
G:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a8 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	al = a7
	am = F
	an = a6
	goto F
H:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a5 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	a6 = E
	a7 = a4
	goto G
ai:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a3 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	a4 = D
	goto H
R:
	bk = s + 7675
	goto S
T:
	bl = 2
	goto U
E:
	bn = Fn10680(m, as)
	a = m.M
	if bn != 0 {
		c = bn
		goto p
	}
	d = 256
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
J:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	d = b2
	goto a
r:
	df = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dg = m.G21
	if df == dg {
		goto aR
	}
	bE = b + 64 | 4
	v = f
	n = 0
	bF = -2147483644
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bG = Fn10663(m, v, bE, bF)
	a = m.M
	if n == 0 {
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto K
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	if bG != 0 {
		p = bG
		goto k
	}
	d = 263
	goto a
aT:
	if at <= 1073741823 {
		goto aU
	}
	d = 256
	goto a
X:
	bo = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo < 0 {
		goto aT
	}
	au = at
	bp = bo
	goto Y
Z:
	da = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[356])))
	db = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, br, aw, db)
	a = m.M
	if u == 0 {
		goto aV
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		f = u
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bv + 1
	f = u
	goto r
aa:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto L
	}
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, bt, c8)
	a = m.M
	if c9 != 0 {
		goto aW
	}
	d = 257
	goto a
L:
	bu = Fn10680(m, av)
	a = m.M
	if bu != 0 {
		e = bu
		goto B
	}
	d = 257
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aV:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto M
	}
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, bw, dd)
	a = m.M
	if de != 0 {
		goto aX
	}
	d = 263
	goto a
M:
	bx = Fn10680(m, aw)
	a = m.M
	if bx != 0 {
		f = bx
		goto r
	}
	d = 263
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aU:
	by = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	bz = 256
	if by == 0 {
		b1 = c
		b2 = bz
		goto J
	}
	d = bz
	goto a
aR:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bA {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bA + 1
aY:
	bB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bB + 1
aZ:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bE = b + 64
	v = ax
	n = ay
	bF = 5
	goto aS
ab:
	dk = m.Env.PyObject_GetAttr(m, e, bL)
	a = m.M
	g = dk
	goto ac
ad:
	if G <= 1073741823 {
		goto a0
	}
	d = 257
	goto a
ae:
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bO + 1
a1:
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bP {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bP + 1
a2:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	bS = b + 64
	w = az
	o = aA
	bT = 5
	goto af
a0:
	bZ = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	b0 = 257
	if bZ != 0 {
		d = b0
		goto a
	}
	b1 = e
	b2 = b0
	goto J
}
