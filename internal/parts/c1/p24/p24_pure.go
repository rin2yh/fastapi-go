//go:build !arm64 && !amd64

package p24

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p23"
	"unsafe"
)

func Fn1961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn5044(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4659(m, p5+80823, bR, p5+1823)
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
	qF = m.Env.Py_EnterRecursiveCall(m, qE+14034)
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
	qI = m.G24
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	m.Env.PyErr_SetString(m, qJ, qH+53068)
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
	qN = m.G11
	if iq == qN {
		goto cJ
	}
	qO = m.G13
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
	qR = m.G11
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
	q7 = m.G27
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
	ri = m.G33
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
	qT = m.G15
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	qV = Fn4694(m, iA, qU)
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
	re = m.G25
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
	ra = m.G27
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
	rj = m.G27
	if fO != rj {
		goto c6
	}
	rk = m.G27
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
	rn = m.G25
	if fO == rn {
		ro = m.G25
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
	rx = m.G10
	if i2 != rx {
		goto c8
	}
c7:
	ry = Fn4993(m, i, bm)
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
	h = Fn4655(m, de, jg, jf, jh)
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
	rC = m.G20
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = m.Env.PyErr_GivenExceptionMatches(m, i9, rD)
	a = m.M
	if rE == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	ja = Fn4666(m, fP)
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
	rH = m.G26
	if h == rH {
		goto bb
	}
	rI = m.G14
	if h == rI {
		goto bb
	}
	rJ = m.G5
	if h != rJ {
		goto di
	}
bb:
	rK = m.G26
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
	b6 = Fn4655(m, dg, jA, jz, jB)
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
	b7 = Fn4965(m, b6, d9, d9)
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
	w = Fn4965(m, b7, fW, fW)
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
	u1 = m.G26
	if aB == u1 {
		goto bh
	}
	u2 = m.G14
	if aB == u2 {
		goto bh
	}
	u3 = m.G5
	if aB != u3 {
		goto dt
	}
bh:
	u4 = m.G26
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
	r6 = m.Env.Py_EnterRecursiveCall(m, r5+14034)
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
	r9 = m.G24
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	m.Env.PyErr_SetString(m, sa, r8+53068)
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
	rN = m.G20
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = m.Env.PyErr_GivenExceptionMatches(m, jt, rO)
	a = m.M
	if rP == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	ju = Fn4666(m, fS)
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
	sd = m.G20
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	sf = m.Env.PyErr_GivenExceptionMatches(m, ka, se)
	a = m.M
	if sf == 0 {
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	kb = Fn4666(m, fY)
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
	ca = Fn4655(m, dj, kn, km, ko)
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
	su = m.G10
	if kA != su {
		goto dU
	}
dT:
	sv = Fn4993(m, e, kB)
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
	sx = m.G11
	if kC == sx {
		goto dW
	}
	sy = m.G13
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
	sC = m.G11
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
	dm = *(*int32)(unsafe.Add(a, uint32(kZ+944628+k0<<2)+uint32(_consts[23])))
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
	ao = Fn4943(m, sO, sN+2568, sP, bo, sQ, sR, sS)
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
	Fn4676(m, ao)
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
	sE = m.G15
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = Fn4694(m, kN, sF)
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
	sW = Fn4679(m, ao, sV, b+40, ek)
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
	sX = m.G26
	if aw == sX {
		goto bN
	}
	sY = m.G14
	if aw == sY {
		goto bN
	}
	sZ = m.G5
	if aw != sZ {
		goto ed
	}
bN:
	s0 = m.G26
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
	ul = m.G26
	if aA == ul {
		goto bP
	}
	um = m.G14
	if aA == um {
		goto bP
	}
	un = m.G5
	if aA != un {
		goto el
	}
bP:
	uo = m.G26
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
	Fn4659(m, k9+36791, f8, k9+1823)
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
	uy = Fn4931(m)
	a = m.M
	if uy != 0 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n6
	n9 = m.G1
	if bs != 0 {
		goto er
	}
	oa = 29060
es:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n9 + oa
	uz = m.G34
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	uB = m.Env.PyErr_Format(m, uA, n9+55638, b+32)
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
	s4 = m.G11
	if lq == s4 {
		goto et
	}
	s5 = m.G13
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
	s8 = m.G11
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
	ac = Fn4655(m, dv, mk, mj, ml)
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
	tA = m.G11
	if mq == tA {
		goto eB
	}
	tB = m.G13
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
	tF = m.G11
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
	ad = Fn4655(m, dy, mR, mQ, mS)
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
	Fn4616(m, aL)
	a = m.M
	Fn4616(m, aJ)
	a = m.M
	Fn4616(m, aK)
	a = m.M
	Fn4616(m, aN)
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
	ta = m.G15
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = Fn4694(m, lC, tb)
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
	Fn4616(m, p)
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
	Fn4616(m, ds)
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
	Fn4616(m, n)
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
	Fn4616(m, cc)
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
	tv = m.G20
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = m.Env.PyErr_GivenExceptionMatches(m, md, tw)
	a = m.M
	if tx == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eZ:
	me = Fn4666(m, gk)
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
	tH = m.G15
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	tJ = Fn4694(m, mC, tI)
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
	tM = m.G20
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	tO = m.Env.PyErr_GivenExceptionMatches(m, mK, tN)
	a = m.M
	if tO == 0 {
		goto b1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e4:
	mL = Fn4666(m, gu)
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
	tR = m.G11
	if mX == tR {
		goto e7
	}
	tS = m.G13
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
	tW = m.G11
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
	t1 = m.G13
	if nd == t1 {
		goto fe
	}
	t2 = m.G11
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
	tY = m.G15
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	t0 = Fn4694(m, m9, tZ)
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
	t5 = m.G34
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	t7 = m.Env.PyErr_Format(m, t6, t4+106600, b)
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
	nl = 29060
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nk + nl
	t8 = m.G34
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = m.Env.PyErr_Format(m, t9, nk+55638, b+16)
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
	nl = 107136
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
	ud = Fn4934(m, uc, 2)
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
	oa = 107136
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
	uH = m.G25
	if hb == uH {
		goto q
	}
	uI = m.G27
	if hb != uI {
		goto fu
	}
	if af != dF {
		goto q
	}
	dG = 0
	goto r
fu:
	uJ = m.G33
	if hb != uJ {
		goto q
	}
	if af != dF {
		goto fs
	}
	dG = 0
	goto r
ft:
	uK = m.G26
	if aT == uK {
		goto cx
	}
	uL = m.G14
	if aT == uL {
		goto cx
	}
	uM = m.G5
	if aT != uM {
		goto fv
	}
cx:
	uN = m.G26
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
func Fn10286(m *base.Module, l0 int32) int32 {
	a := m.M
	var r4, b, r5, fX, r6, r7, r8, fY, fZ, d8, eB, f0, f1, f2, f3, f4 int32
	var f5, eC, r9, sa, sb, sc, eD, f6, eE, f7, sd, f8, eF, se, f9, sf int32
	var ga, gb, gc, gd, ge, gf, gg, eG, T, c1, gh, gi, eH, sg, sh, b9 int32
	var d9, bw, si, sj, gj, gk, sk, gl, gm, eI, c2, sl, sm, eJ, ea, eK int32
	var eL, eb, ec, eM, eN, ed, eO, sn, so, gn, gp, ee, sp, ef, gq, gr int32
	var sq, gs, gt, eP, eg, gu, sr, gv, gw, eQ, eR, gx, gy, gz, gA, gB int32
	var eS, eT, ss, st, su, gC, aj, sv, gD, sw, gE, aJ, sx, gF, sy, gG int32
	var sz, gH, sA, gI, sB, gJ, sC, gK, sD, gL, sE, gM, sF, c3, c4, gN int32
	var gO, gP, gQ, gR, sG, gS, sH, sI, sJ, gT, c5, gU, gV, gW, gX, sK int32
	var sL, gY, sM, sN, eU, sO, gZ, sP, sQ, sR, eV, sS, sT, sU, sV, eW int32
	var sW, sX, g0, sY, sZ, s0, s1, s2, s3, g1, g2, s4, s5, s6, s7, s8 int32
	var r, eX, s9, ta, ca, g3, tb, tc, td, g4, g5, eY, te, tf, cb, g6 int32
	var tg, th, ti, g7, g8, eZ, tj, tk, cc, g9, tl, tm, tn, ha, hb, e0 int32
	var to, tp, cd, hc, tq, tr, ts, hd, he, e1, tt, tu, tv, ce, hf, hg int32
	var tw, tx, ty, hh, hi, hj, hk, e2, tz, hl, tA, tB, bx, hm, hn, tC int32
	var tD, tE, ho, hp, hq, hr, e3, tF, hs, tG, tH, by, ht, hu, tI, tJ int32
	var tK, hv, hw, hx, hy, e4, tL, hz, tM, tN, bz, eh, hA, tO, tP, tQ int32
	var hB, hC, tR, tS, H, hD, ei, ag, e5, hE, hF, au, hG, hH, hI, tT int32
	var aK, hJ, hK, tU, tV, hL, hM, tW, tX, bA, tY, hN, hO, tZ, t0, t1 int32
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, t2, t3, aL, t4, h0 int32
	var t5, h1, t6, t7, av, h2, h3, e6, ej, t8, t9, aM, ua, h4, ub, h5 int32
	var uc, ud, bB, h6, h7, cf, h8, h9, ia, ib, ue, uf, cg, ic, id, e7 int32
	var ie, ug, uh, ui, ig, ih, uj, uk, ch, ul, um, ci, ii, ij, ik, il int32
	var un, uo, up, im, in, am, cj, uq, ur, an, us, ck, ao, io, ip, ut int32
	var uu, cl, iq, uv, uw, c6, ux, uy, cm, ir, is, it, iu, e8, iv, cn int32
	var iw, ix, ah, iy, iz, iA, iB, iC, uz, uA, iD, iE, iF, iG, ek, uB int32
	var iH, uC, e9, el, em, en, iI, U, eo, c7, aw, uD, uE, iJ, uF, fa int32
	var iK, fb, iL, fc, iM, fd, iN, iO, uG, uH, uI, iP, iQ, iR, fe, uJ int32
	var iS, iT, iU, iV, uK, uL, uM, iW, iX, uN, uO, aN, uP, iY, uQ, iZ int32
	var uR, uS, ax, i0, i1, ff, ay, i2, i3, uT, uU, uV, i4, i5, uW, uX int32
	var uY, ep, i6, i7, i8, i9, ja, jb, uZ, u0, aO, u1, jc, u2, jd, u3 int32
	var u4, ak, je, jf, u5, u6, aP, u7, jg, u8, jh, u9, va, bC, ji, jj int32
	var jk, vb, vc, c8, aQ, jl, jm, jn, jo, vd, fg, ve, jp, vf, vg, vh int32
	var vi, co, jq, jr, aR, js, jt, ju, jv, vj, jw, vk, jx, vl, vm, bD int32
	var jy, jz, jA, jB, vn, vo, vp, jC, jD, vq, vr, aS, vs, jE, vt, jF int32
	var vu, vv, cp, jG, jH, vw, vx, cq, jI, jJ, jK, jL, vy, vz, vA, jM int32
	var jN, c9, vB, vC, vD, vE, bE, vF, jO, jP, vG, vH, vI, jQ, jR, da int32
	var vJ, vK, vL, vM, bF, vN, jS, jT, vO, vP, vQ, jU, jV, vR, vS, aT int32
	var vT, jW, vU, jX, vV, vW, cr, jY, jZ, vX, vY, aU, j0, j1, vZ, j2 int32
	var v0, j3, v1, v2, bG, j4, j5, j6, v3, v4, v5, j7, j8, db, v6, v7 int32
	var v8, v9, bH, wa, j9, wb, wc, wd, ka, kb, dc, we, wf, wg, wh, bI int32
	var wi, kc, wj, wk, wl, kd, ke, bJ, wm, wn, wo, wp, wq, wr, ws, cs int32
	var kf, wt, wu, wv, kg, kh, ww, ai, wx, wy, wz, wA, wB, wC, wD, wE int32
	var wF, wG, wH, wI, ct, ki, wJ, wK, wL, kj, kk, dd, wM, wN, wO, wP int32
	var V, wQ, wR, wS, kl, km, eq, wT, wU, kn, wV, wW, wX, ko, wY, wZ int32
	var kp, w0, w1, w2, kq, kr, w3, K, ks, d, kt, ku, e, fh, kv, w4 int32
	var w5, c, kw, kx, w6, w7, ky, kz, al, u, kA, w8, kB, w9, kC, kD int32
	var xa, xb, xc, kE, kF, xd, xe, xf, kG, kH, xg, xh, xi, kI, kJ, xj int32
	var xk, xl, kK, kL, xm, xn, xo, kM, kN, xp, xq, xr, kO, kP, xs, xt int32
	var xu, kQ, kR, xv, xw, xx, kS, kT, xy, xz, xA, xB, xC, xD, kU, xE int32
	var xF, kV, kW, kX, kY, xG, kZ, xH, xI, xJ, k0, xK, xL, xM, k1, de int32
	var k2, xN, xO, k3, bK, k4, xP, k5, xQ, k6, k7, k8, xR, xS, xT, k9 int32
	var xU, xV, la, lb, lc, ld, le, fi, ap, lf, xW, xX, xY, lg, xZ, x0 int32
	var x1, lh, x2, x3, x4, x5, x6, x7, li, x8, x9, lj, lk, ll, lm, ln int32
	var df, ya, yb, yc, yd, aV, ye, yf, yg, yh, lo, yi, yj, lp, lq, lr int32
	var ls, fj, dg, yk, yl, ym, yn, cu, yo, lt, yp, yq, bL, lu, lv, yr int32
	var ys, yt, lw, yu, yv, lx, ly, lz, lA, fk, dh, yw, yx, yy, yz, cv int32
	var yA, lB, yB, yC, bM, lC, lD, yD, yE, yF, lE, yG, yH, lF, lG, lH int32
	var lI, fl, di, yI, yJ, yK, yL, cw, yM, lJ, yN, yO, bN, lK, lL, yP int32
	var yQ, yR, lM, yS, yT, lN, lO, lP, lQ, lR, dj, yU, yV, yW, yX, aW int32
	var yY, yZ, y0, y1, lS, y2, y3, lT, lU, lV, lW, lX, dk, y4, y5, y6 int32
	var y7, az, y8, y9, fm, lY, za, zb, zc, lZ, zd, ze, l1, l2, l3, l4 int32
	var l5, dl, zf, zg, zh, zi, aX, zj, zk, zl, zm, l6, zn, zo, l7, l8 int32
	var l9, ma, mb, mc, fn, zp, md, zq, zr, aY, me, zs, zt, zu, mf, zv int32
	var zw, mg, mh, mi, mj, mk, dm, zx, zy, zz, zA, aZ, zB, zC, zD, zE int32
	var ml, zF, zG, mm, mn, mo, mp, mq, dn, zH, zI, zJ, zK, a0, zL, zM int32
	var zN, zO, mr, zP, zQ, ms, mt, mu, mv, mw, do, zR, zS, zT, zU, a1 int32
	var zV, zW, zX, zY, mx, zZ, z0, my, mz, mA, mB, mC, dp, z1, z2, z3 int32
	var z4, a2, z5, z6, z7, z8, mD, z9, Aa, mE, mF, mG, mH, mI, dq, Ab int32
	var Ac, Ad, Ae, a3, Af, Ag, Ah, Ai, mJ, Aj, Ak, mK, mL, mM, mN, mO int32
	var dr, Al, Am, An, Ao, a4, Ap, Aq, Ar, As, mP, At, Au, mQ, mR, mS int32
	var mT, mU, ds, Av, Aw, Ax, Ay, a5, Az, AA, AB, AC, mV, AD, AE, mW int32
	var mX, mY, mZ, m0, dt, AF, AG, AH, AI, aA, AJ, AK, fo, m1, AL, AM int32
	var AN, m2, AO, AP, m3, m4, m5, m6, AQ, AR, m7, AS, AT, m8, bO, AU int32
	var AV, AW, m9, AX, AY, na, nb, nc, nd, ne, du, AZ, A0, A1, A2, a6 int32
	var A3, A4, A5, A6, nf, A7, A8, ng, nh, ni, nj, nk, dv, A9, Ba, Bb int32
	var Bc, aB, Bd, Be, fp, nl, Bf, Bg, Bh, nm, Bi, Bj, nn, no, np, nq int32
	var nr, dw, Bk, Bl, Bm, Bn, aC, Bo, Bp, fq, ns, Bq, Br, Bs, nt, Bt int32
	var Bu, nu, nv, nw, nx, ny, dx, Bv, Bw, Bx, By, aD, Bz, BA, fr, nz int32
	var BB, BC, BD, nA, BE, BF, nB, nC, nD, nE, er, fs, BG, BH, a7, nF int32
	var BI, nG, BJ, nH, BK, BL, bP, nI, nJ, bQ, nK, nL, BM, BN, BO, nM int32
	var BP, BQ, nN, nO, nP, nQ, BR, BS, bR, BT, nR, nS, BU, BV, BW, nT int32
	var nU, nV, nW, nX, nY, nZ, n0, ft, BX, BY, BZ, B0, B1, B2, cx, B3 int32
	var B4, cy, n1, n2, n3, n4, B5, B6, B7, n5, n6, B8, B9, a8, Ca, n7 int32
	var Cb, n8, Cc, Cd, L, n9, oa, ob, Ce, Cf, cz, Cg, Ch, cA, oc, od int32
	var Ci, Cj, bS, oe, of, og, oh, oi, Ck, Cl, cB, oj, cC, ok, ol, om int32
	var on, Cm, Cn, aq, oo, op, oq, Co, Cp, a9, Cq, or, Cr, os, Cs, Ct int32
	var aE, ot, ou, Cu, Cv, ba, Cw, ov, Cx, ow, Cy, Cz, bT, ox, oy, oz int32
	var dy, oA, oB, oC, oD, cD, oE, oF, oG, oH, oI, oJ, oK, oL, CA, CB int32
	var CC, oM, oN, CD, N, oO, s, oP, oQ, t, fu, oR, CE, CF, f, oS int32
	var oT, CG, CH, oU, oV, oW, dz, CI, CJ, CK, CL, bb, CM, CN, CO, CP int32
	var oX, CQ, CR, oY, oZ, o0, o1, o2, dA, CS, CT, CU, CV, bc, CW, CX int32
	var CY, CZ, o3, C0, C1, o4, o5, o6, o7, o8, dB, C2, C3, C4, C5, aF int32
	var C6, C7, fv, o9, C8, C9, Da, pa, Db, Dc, pb, pc, pd, pe, pf, dC int32
	var Dd, De, Df, Dg, bd, Dh, Di, Dj, Dk, pg, Dl, Dm, ph, pi, pj, pk int32
	var pl, dD, Dn, Do, Dp, Dq, be, Dr, Ds, Dt, Du, pm, Dv, Dw, pn, po int32
	var pp, pq, pr, dE, Dx, Dy, Dz, DA, aG, DB, DC, fw, ps, DD, DE, DF int32
	var pt, DG, DH, pu, pv, pw, px, DI, DJ, py, DK, DL, pz, bU, DM, DN int32
	var DO, pA, DP, DQ, pB, pC, pD, pE, pF, dF, DR, DS, DT, DU, bf, DV int32
	var DW, DX, DY, pG, DZ, D0, pH, pI, pJ, pK, pL, dG, D1, D2, D3, D4 int32
	var aH, D5, D6, fx, pM, D7, D8, D9, pN, Ea, Eb, pO, pP, pQ, pR, pS int32
	var dH, Ec, Ed, Ee, Ef, bg, Eg, Eh, Ei, Ej, pT, Ek, El, pU, pV, pW int32
	var pX, es, dI, Em, En, Eo, Ep, ab, Eq, fy, Er, Es, pY, Et, Eu, pZ int32
	var Ev, Ew, Ex, Ey, Ez, p0, EA, EB, p1, p2, p3, p4, EC, ED, bV, EE int32
	var p5, p6, EF, EG, EH, p7, p8, p9, qa, qb, qc, qd, qe, EI, EJ, cE int32
	var qf, fz, I, qg, qh, qi, J, fA, qj, qk, W, et, fB, ql, EK, EL int32
	var G, qm, EM, EN, qn, qo, dJ, EO, EP, EQ, ER, bh, ES, ET, EU, EV int32
	var qp, EW, EX, qq, qr, qs, qt, dK, EY, EZ, E0, E1, bi, E2, E3, E4 int32
	var E5, qu, E6, E7, qv, qw, qx, qy, E8, E9, bW, Fa, qz, qA, Fb, Fc int32
	var Fd, qB, qC, qD, qE, qF, qG, qH, qI, cF, qJ, qK, Fe, Ff, Fg, qL int32
	var qM, ac, ad, ae, af, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, eu int32
	var qX, qY, ev, ew, qZ, fC, q0, q1, Fh, Fi, dL, Fj, fD, Fk, q2, Fl int32
	var Fm, Fn, Fo, bX, q3, Fp, Fq, Fr, q4, q5, ar, as, at, q6, bY, bZ int32
	var b0, b1, b2, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj int32
	var C, D, E, F, b3, b4, b5, b6, b7, rk, fE, fF, fG, fH, fI, fJ int32
	var fK, rl, cG, cH, cI, cJ, bj, bk, bl, bm, bn, rm, fL, Fs, rn, ro int32
	var rp, cK, cL, cM, rq, fM, fN, fO, rr, rs, rt, ru, rv, rw, rx, ry int32
	var fP, fQ, ex, ey, ez, fR, v, w, x, y, z, A, B, rz, rA, rB int32
	var rC, rD, rE, rF, rG, rH, rI, rJ, cN, cO, cP, cQ, cR, cS, cT, j int32
	var k, l, n, o, p, q, rK, rL, dM, dN, dO, dP, dQ, dR, bo, bp int32
	var bq, br, bs, bt, bu, bv, rM, rN, dS, dT, dU, dV, dW, dX, dY, cU int32
	var cV, cW, cX, cY, cZ, c0, rO, rP, dZ, d0, d1, d2, d3, b8, rQ, rR int32
	var O, P, Q, R, S, rS, rT, d4, d5, d6, d7, X, Y, Z, aa, rU int32
	var rV, rW, Ft, Fu, Fv, fS, fT, rX, rY, h, g, i, Fw, rZ, Fx, Fy int32
	var fU, r0, eA, Fz, r1, r2, FA, FB, FC, FD, aI, FE, FF, r3, fV, fW int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sd, tY, vF, vN, wa, wi, wQ, ye, yo, yA, yM, yY, y8, zj, zB, zL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zV, z5, Af, Ap, Az, AJ, A3, Bd, Bo, Bz, BT, CM, CW, C6, Dh, Dr
	_, _, _, _, _, _, _, _, _ = DB, DV, D5, Eg, Eq, EE, ES, E2, Fa
	r4 = m.G0
	b = r4 - 256
	m.G0 = b
	r5 = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[32])))
	if fX == 0 {
		goto cy
	}
	if fX != l0 {
		goto cz
	}
	fV = 0
	fW = b
H:
	m.G0 = fW + 256
	return fV
cy:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fY {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fY + 1
cA:
	fZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[32]))) = l0
	d8 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[33]))) = d8
	eB = 0
	if d8 != 0 {
		goto cB
	}
	h = eB
	g = b
	i = 1
a:
	Fw = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[32])))
	if rZ == 0 {
		goto cC
	}
	Fx = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[33])))
	if h^1|base.B2i32(Fy == 0) != 0 {
		eA = rZ
		goto cD
	}
	fU = m.G1
	Fn10311(m, fU+26521, i, fU+2132)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[32])))
	if r0 == 0 {
		aI = g
		goto j
	}
	eA = r0
cD:
	Fz = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[32]))) = 0
	r1 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < r1 {
		aI = g
		goto j
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = r2
	if r2 != 0 {
		aI = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	aI = g
j:
	FE = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[32])))
	if FF != 0 {
		goto cE
	}
	r3 = -1
cF:
	fV = r3
	fW = aI
	goto H
cz:
	r6 = m.G1
	r7 = m.G6
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	m.Env.PyErr_SetString(m, r8, r6+102816)
	a = m.M
	fV = -1
	fW = b
	goto H
cB:
	f0 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < f0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = f0 + 1
cG:
	f1 = m.G1
	f2 = m.Env.PyImport_AddModuleRef(m, f1+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[34]))) = f2
	if f2 == 0 {
		h = eB
		g = b
		i = 1
		goto a
	}
	f3 = m.G1
	f4 = m.Env.PyImport_AddModuleRef(m, f3+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[35]))) = f4
	if f4 == 0 {
		h = eB
		g = b
		i = 1
		goto a
	}
	f5 = 0
	eC = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[32])))
	sa = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[34])))
	sb = m.Env.PyObject_SetAttrString(m, r9, eC+88284, sa)
	a = m.M
	if !(f5 <= sb) {
		h = f5
		g = b
		i = 1
		goto a
	}
	sc = m.G7
	eD = *(*int32)(unsafe.Add(a, uint32(sc)))
	if eD&-65536 == 51314688 {
		goto cH
	}
	f6 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(eD) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(eD)>>(uint(f6)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	eE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eE + 26526
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eE + 57881
	f7 = b + 48
	sd = m.Env.PyOS_snprintf(m, f7, int32(200), eE+79303, b+f6)
	a = m.M
	f8 = 1
	eF = 0
	se = m.Env.PyErr_WarnEx(m, eF, f7, f8)
	a = m.M
	if se < eF {
		h = eF
		g = b
		i = f8
		goto a
	}
cH:
	f9 = 0
	sf = m.G1
	ga = m.Env.PyTuple_New(m, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[36]))) = ga
	if ga == 0 {
		h = f9
		g = b
		i = 1
		goto a
	}
	gb = 0
	gc = m.G1
	gd = m.Env.PyBytes_FromStringAndSize(m, gc+107136, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[37]))) = gd
	if gd == 0 {
		h = gb
		g = b
		i = 1
		goto a
	}
	ge = 0
	gf = m.G1
	gg = m.Env.PyUnicode_FromStringAndSize(m, gf+107136, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[38]))) = gg
	if gg == 0 {
		h = ge
		g = b
		i = 1
		goto a
	}
	eG = 0
	T = m.Env.PyBytes_FromStringAndSize(m, eG, int32(6648))
	a = m.M
	if T == eG {
		h = eG
		g = b
		i = 1
		goto a
	}
	c1 = T + 16
	gh = 0
	gi = gh
	eH = gh
cI:
	sg = m.G1
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(sg+587168+eH))))
	b9 = gi
	d9 = sh | 65280
	bw = eH + 1
cJ:
	if d9&1 == 0 {
		goto cK
	}
	si = m.G1
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(si+587168+bw))))
	*(*uint8)(unsafe.Add(a, uint32(c1+b9))) = uint8(sj)
	gj = 1
	eb = b9 + gj
	ec = bw + gj
cL:
	if 6648 <= uint32(eb) {
		goto cM
	}
	if d9&512 == 0 {
		gi = eb
		eH = ec
		goto cI
	}
	b9 = eb
	d9 = int32(uint32(d9) >> 1)
	bw = ec
	goto cJ
cM:
	if ec != 4578 {
		goto cN
	}
	eM = 0
	eN = eM
	ed = eM
	eO = eM
cO:
	sn = m.G1
	so = int32(*(*uint16)(unsafe.Add(a, uint32(sn+585840+ed))))
	gn = so & 1023
	gp = 0
	ee = m.Env.PyUnicode_DecodeUTF8(m, c1+eN, gn, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ee
	if ee == gp {
		ef = ee
		goto I
	}
	if uint32(eO) < 54 {
		ef = ee
		goto I
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	sp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ef = sp
I:
	if ef != 0 {
		goto cP
	}
	gq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gq {
		goto J
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gr
	if gr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	h = 0
	g = b
	i = 1
	goto a
cK:
	gk = bw + 2
	sk = m.G1
	gl = sk + 587168 + bw
	gm = int32(*(*int8)(unsafe.Add(a, uint32(gl))))
	eI = gm & 255
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(gl+1))))
	if gm <= -1 {
		goto cQ
	}
	eJ = gk
	ea = c2
	eK = eI
K:
	eL = ea + 3
	if eL == 0 {
		goto cR
	}
	base.MemoryCopy(m, c1+b9, c1+(b9-(eK+ea))+-3, eL)
cR:
	eb = eL + b9
	ec = eJ
	goto cL
cQ:
	if !(base.I32_extend8_s(c2) < 0) {
		eJ = gk
		ea = c2 & 31
		eK = c2<<2&384 + eI
		goto K
	}
	sl = m.G1
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(sl+587168+bw+2))))
	eJ = bw + 3
	ea = sm
	eK = c2<<7&16256 + eI
	goto K
cN:
	Ft = m.G1
	Fu = m.G6
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)))
	m.Env.PyErr_SetString(m, Fv, Ft+77807)
	a = m.M
	fS = 1
	fT = 0
	rX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < rX {
		h = fT
		g = b
		i = fS
		goto a
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = rY
	if rY != 0 {
		h = fT
		g = b
		i = fS
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	h = fT
	g = b
	i = fS
	goto a
cS:
	eP = gs
	eg = -140
cT:
	gu = m.G1
	sr = int32(*(*uint16)(unsafe.Add(a, uint32(gu+587024+eg+140))))
	gv = sr & 511
	gw = m.Env.PyBytes_FromStringAndSize(m, c1+eP, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu+1014356+eg+1608))) = gw
	if gw != 0 {
		goto cU
	}
	eQ = 1
	eR = 0
	gx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gx {
		h = eR
		g = b
		i = eQ
		goto a
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gy
	if gy != 0 {
		h = eR
		g = b
		i = eQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	h = eR
	g = b
	i = eQ
	goto a
cP:
	sq = m.G1
	*(*int32)(unsafe.Add(a, uint32(sq+1014356+ed+288))) = ef
	gs = eN + gn
	gt = eO + 1
	if gt != 295 {
		eN = gs
		ed = ed + 4
		eO = gt
		goto cO
	}
	goto cS
cV:
	gA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gA {
		goto L
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gB
	if gB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	eS = 288
cW:
	eT = 1
	ss = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(ss+1014356+eS)))
	su = m.Env.PyObject_Hash(m, st)
	a = m.M
	if su == -1 {
		goto cX
	}
	gC = eS + 4
	if gC == 1608 {
		goto cY
	}
	eS = gC
	goto cW
cU:
	gz = eg + 4
	if gz != 0 {
		eP = eP + gv
		eg = gz
		goto cT
	}
	goto cV
cY:
	aj = 0
	sv = m.G1
	gD = m.Env.PyLong_FromLong(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[39]))) = gD
	if gD == aj {
		h = aj
		g = b
		i = eT
		goto a
	}
	sw = m.G1
	gE = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[40]))) = gE
	if gE == 0 {
		h = aj
		g = b
		i = eT
		goto a
	}
	aJ = 1
	sx = m.G1
	gF = m.Env.PyLong_FromLong(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[41]))) = gF
	if gF == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sy = m.G1
	gG = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[42]))) = gG
	if gG == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sz = m.G1
	gH = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[43]))) = gH
	if gH == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sA = m.G1
	gI = m.Env.PyLong_FromLong(m, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[44]))) = gI
	if gI == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sB = m.G1
	gJ = m.Env.PyLong_FromLong(m, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[45]))) = gJ
	if gJ == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sC = m.G1
	gK = m.Env.PyLong_FromLong(m, int32(92))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[46]))) = gK
	if gK == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sD = m.G1
	gL = m.Env.PyLong_FromLong(m, int32(256))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[47]))) = gL
	if gL == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sE = m.Env.PyErr_Occurred(m)
	a = m.M
	if sE != 0 {
		goto e
	}
	gM = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if gM == 0 {
		goto q
	}
	sF = m.G1
	c3 = m.Env.PyUnicode_FromStringAndSize(m, sF+95085, int32(9))
	a = m.M
	if c3 == 0 {
		goto q
	}
	c4 = m.Env.PyObject_GetItem(m, gM, c3)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gN {
		goto M
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = gO
	if gO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
M:
	if c4 == 0 {
		goto q
	}
	gP = m.Env.PyObject_IsTrue(m, c4)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < gQ {
		goto N
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = gR
	if gR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
N:
	if gP == -1 {
		goto q
	}
	sG = m.G1
	*(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[48]))) = gP
cZ:
	sJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = sJ
	gT = 1
	c5 = m.Env.PyTuple_Pack(m, gT, b)
	a = m.M
	if c5 == 0 {
		goto c0
	}
	gU = m.G1
	gV = Fn10287(m, 0, gU+871552, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[49]))) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < gW {
		gY = gV
		goto c1
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = gX
	if gX != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
c2:
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[49])))
	gY = sL
c1:
	if gY != 0 {
		goto O
	}
c0:
	sM = m.Env.PyErr_Occurred(m)
	a = m.M
	if sM == 0 {
		goto O
	}
	h = gT
	g = b
	i = 1
	goto a
cX:
	h = 0
	g = b
	i = eT
	goto a
e:
	rW = 1
	h = rW
	g = b
	i = rW
	goto a
q:
	gS = 1
	sH = m.G1
	*(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[48]))) = gS
	sI = m.Env.PyErr_Occurred(m)
	a = m.M
	if sI == 0 {
		goto cZ
	}
	h = gS
	g = b
	i = 1
	goto a
O:
	sN = m.Env.PyErr_Occurred(m)
	a = m.M
	if sN != 0 {
		goto e
	}
	eU = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[49])))
	gZ = Fn10287(m, sO, eU+871640, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[50]))) = gZ
	if gZ != 0 {
		goto c3
	}
	sP = m.Env.PyErr_Occurred(m)
	a = m.M
	if sP != 0 {
		goto e
	}
c3:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[51])))
	if sR == 0 {
		goto c4
	}
	eV = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[32])))
	sT = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[52])))
	sU = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[53])))
	sV = m.Env.PyObject_SetAttr(m, sS, sT, sU)
	a = m.M
	if sV < 0 {
		goto e
	}
c4:
	eW = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eW == 0 {
		goto e
	}
	sW = m.G1
	sX = m.Env.PyDict_GetItemString(m, eW, sW+26526)
	a = m.M
	if sX != 0 {
		goto c5
	}
	g0 = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[32])))
	sZ = m.Env.PyDict_SetItemString(m, eW, g0+26526, sY)
	a = m.M
	if sZ < 0 {
		goto e
	}
c5:
	s0 = Fn10288(m)
	a = m.M
	if s0 < 0 {
		goto e
	}
	s1 = Fn10289(m)
	a = m.M
	if s1 < 0 {
		goto e
	}
	s2 = Fn10290(m)
	a = m.M
	if s2 < 0 {
		goto e
	}
	s3 = m.G1
	g1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[54]))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < g2 {
		goto c6
	}
	s4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(s4))) = g2 + 1
c6:
	s5 = Fn10291(m)
	a = m.M
	if s5 < 0 {
		goto e
	}
	s6 = Fn10292(m)
	a = m.M
	if s6 < 0 {
		goto e
	}
	s7 = Fn10293(m)
	a = m.M
	if s7 < 0 {
		goto e
	}
	s8 = Fn10294(m)
	a = m.M
	if s8 < 0 {
		goto e
	}
	r = 1
	eX = 0
	s9 = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[55])))
	ca = Fn10295(m, ta, eX, eX)
	a = m.M
	if ca == 0 {
		h = r
		g = b
		i = 132
		goto a
	}
	g3 = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[33])))
	tc = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[55])))
	td = m.Env.PyDict_SetItem(m, tb, tc, ca)
	a = m.M
	if 0 <= td {
		goto c7
	}
	ar = 132
	as = ca
	at = eX
i:
	q6 = 0
	bY = ar
	bZ = as
	b0 = q6
	b1 = at
	b2 = q6
l:
	q7 = 0
	v = bY
	w = bZ
	x = b0
	y = b1
	z = q7
	A = b2
	B = q7
c:
	rz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < rz {
		cN = v
		cO = x
		cP = y
		cQ = z
		cR = 0
		cS = A
		cT = B
		goto r
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = rA
	rB = 0
	if rA != 0 {
		cN = v
		cO = x
		cP = y
		cQ = z
		cR = rB
		cS = A
		cT = B
		goto r
	}
	rC = v
	rD = w
	rE = x
	rF = y
	rG = z
	rH = rB
	rI = A
	rJ = B
c8:
	m.Env.X_Py_Dealloc(m, rD)
	a = m.M
	cN = rC
	cO = rE
	cP = rF
	cQ = rG
	cR = rH
	cS = rI
	cT = rJ
r:
	if cQ == 0 {
		dM = cN
		dN = cO
		dO = cP
		dP = cR
		dQ = cS
		dR = cT
		goto v
	}
	j = cN
	k = cO
	l = cP
	n = cQ
	o = cR
	p = cS
	q = cT
b:
	rK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < rK {
		dM = j
		dN = k
		dO = l
		dP = o
		dQ = p
		dR = q
		goto v
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = rL
	if rL != 0 {
		dM = j
		dN = k
		dO = l
		dP = o
		dQ = p
		dR = q
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dM = j
	dN = k
	dO = l
	dP = o
	dQ = p
	dR = q
v:
	if dR == 0 {
		dS = r
		dT = b
		dU = dM
		dV = dN
		dW = dO
		dX = dP
		dY = dQ
		goto w
	}
	bo = r
	bp = b
	bq = dM
	br = dN
	bs = dO
	bt = dP
	bu = dQ
	bv = dR
p:
	rM = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < rM {
		dS = bo
		dT = bp
		dU = bq
		dV = br
		dW = bs
		dX = bt
		dY = bu
		goto w
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = rN
	if rN != 0 {
		dS = bo
		dT = bp
		dU = bq
		dV = br
		dW = bs
		dX = bt
		dY = bu
		goto w
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	dS = bo
	dT = bp
	dU = bq
	dV = br
	dW = bs
	dX = bt
	dY = bu
w:
	if dY == 0 {
		dZ = dS
		d0 = dT
		d1 = dU
		d2 = dV
		d3 = dW
		b8 = dX
		goto x
	}
	cU = dS
	cV = dT
	cW = dU
	cX = dV
	cY = dW
	cZ = dX
	c0 = dY
y:
	rO = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < rO {
		dZ = cU
		d0 = cV
		d1 = cW
		d2 = cX
		d3 = cY
		b8 = cZ
		goto x
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = rP
	if rP != 0 {
		dZ = cU
		d0 = cV
		d1 = cW
		d2 = cX
		d3 = cY
		b8 = cZ
		goto x
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	dZ = cU
	d0 = cV
	d1 = cW
	d2 = cX
	d3 = cY
	b8 = cZ
x:
	if b8 == 0 {
		goto z
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < rQ {
		goto z
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = rR
	if rR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
z:
	if d3 == 0 {
		d4 = dZ
		d5 = d0
		d6 = d1
		d7 = d2
		goto A
	}
	O = dZ
	P = d0
	Q = d1
	R = d2
	S = d3
f:
	rS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < rS {
		d4 = O
		d5 = P
		d6 = Q
		d7 = R
		goto A
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = rT
	if rT != 0 {
		d4 = O
		d5 = P
		d6 = Q
		d7 = R
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d4 = O
	d5 = P
	d6 = Q
	d7 = R
A:
	if d7 == 0 {
		h = d4
		g = d5
		i = d6
		goto a
	}
	X = d4
	Y = d5
	Z = d6
	aa = d7
h:
	rU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < rU {
		h = X
		g = Y
		i = Z
		goto a
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = rV
	if rV != 0 {
		h = X
		g = Y
		i = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	h = X
	g = Y
	i = Z
	goto a
s:
	fR = 0
	bo = r
	bp = b
	bq = ex
	br = fR
	bs = fR
	bt = fR
	bu = ey
	bv = ez
	goto p
B:
	ex = fP
	ey = 0
	ez = fQ
	goto s
P:
	fP = 163
	fQ = ry
	goto B
Q:
	rx = 0
	j = rs
	k = rt
	l = ru
	n = rv
	o = rw
	p = rx
	q = rx
	goto b
C:
	rr = 0
	rs = fM
	rt = rr
	ru = fN
	rv = fO
	rw = rr
	goto Q
m:
	rq = 0
	cU = r
	cV = b
	cW = cK
	cX = rq
	cY = cL
	cZ = rq
	c0 = cM
	goto y
n:
	rm = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[54])))
	Fs = m.G5
	*(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[54]))) = Fs
	rn = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < rn {
		cN = bj
		cO = 0
		cP = bk
		cQ = bl
		cR = bm
		cS = bn
		cT = am
		goto r
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = ro
	rp = 0
	if ro != 0 {
		cN = bj
		cO = rp
		cP = bk
		cQ = bl
		cR = bm
		cS = bn
		cT = am
		goto r
	}
	rC = bj
	rD = fL
	rE = rp
	rF = bk
	rG = bl
	rH = bm
	rI = bn
	rJ = am
	goto c8
o:
	bj = cG
	bk = cH
	bl = 0
	bm = cI
	bn = cJ
	goto n
D:
	rl = 0
	cG = fJ
	cH = fK
	cI = rl
	cJ = rl
	goto o
E:
	fI = 0
	j = fE
	k = fI
	l = fF
	n = fG
	o = fI
	p = fH
	q = fI
	goto b
k:
	rk = 0
	j = b3
	k = b4
	l = b5
	n = b6
	o = rk
	p = rk
	q = b7
	goto b
d:
	b3 = C
	b4 = 0
	b5 = D
	b6 = E
	b7 = F
	goto k
R:
	rj = 0
	j = re
	k = rj
	l = rf
	n = rg
	o = rj
	p = rh
	q = ri
	goto b
S:
	rd = 0
	v = q8
	w = q9
	x = ra
	y = rb
	z = rd
	A = rd
	B = rc
	goto c
c7:
	g4 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < g4 {
		goto T
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = g5
	if g5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
T:
	eY = 0
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[56])))
	cb = Fn10295(m, tf, eY, eY)
	a = m.M
	if cb == 0 {
		h = r
		g = b
		i = 133
		goto a
	}
	g6 = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[33])))
	th = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[56])))
	ti = m.Env.PyDict_SetItem(m, tg, th, cb)
	a = m.M
	if !(0 <= ti) {
		ar = 133
		as = cb
		at = eY
		goto i
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < g7 {
		goto U
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = g8
	if g8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
U:
	eZ = 0
	tj = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[57])))
	cc = Fn10295(m, tk, eZ, eZ)
	a = m.M
	if cc == 0 {
		h = r
		g = b
		i = 134
		goto a
	}
	g9 = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[33])))
	tm = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[57])))
	tn = m.Env.PyDict_SetItem(m, tl, tm, cc)
	a = m.M
	if !(0 <= tn) {
		ar = 134
		as = cc
		at = eZ
		goto i
	}
	ha = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ha {
		goto V
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hb
	if hb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
V:
	e0 = 0
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[58])))
	cd = Fn10295(m, tp, e0, e0)
	a = m.M
	if cd == 0 {
		h = r
		g = b
		i = 135
		goto a
	}
	hc = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[33])))
	tr = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[58])))
	ts = m.Env.PyDict_SetItem(m, tq, tr, cd)
	a = m.M
	if !(0 <= ts) {
		ar = 135
		as = cd
		at = e0
		goto i
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hd {
		goto W
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = he
	if he != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
W:
	e1 = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tt
	tu = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tu
	tv = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tv
	ce = Fn10296(m, b+48, 3)
	a = m.M
	if ce == 0 {
		h = r
		g = b
		i = 137
		goto a
	}
	hf = 0
	hg = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[33])))
	tx = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[62])))
	ty = m.Env.PyDict_SetItem(m, tw, tx, ce)
	a = m.M
	if !(hf <= ty) {
		ar = 137
		as = ce
		at = hf
		goto i
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hh {
		goto X
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hi
	if hi != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
X:
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[63])))
	e2 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[64])))
	tz = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(tz)+72))
	if hl == 0 {
		goto c9
	}
	tA = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, e2, hk)
	a = m.M
	bx = tA
da:
	if bx != 0 {
		goto db
	}
	h = r
	g = b
	i = 139
	goto a
c9:
	tB = m.Env.PyObject_GetAttr(m, e2, hk)
	a = m.M
	bx = tB
	goto da
db:
	hm = 0
	hn = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[33])))
	tD = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[65])))
	tE = m.Env.PyDict_SetItem(m, tC, tD, bx)
	a = m.M
	if !(hm <= tE) {
		ar = 139
		as = bx
		at = hm
		goto i
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ho {
		goto Y
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hp
	if hp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
Y:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[63])))
	e3 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[66])))
	tF = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(tF)+72))
	if hs == 0 {
		goto dc
	}
	tG = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, e3, hr)
	a = m.M
	by = tG
dd:
	if by != 0 {
		goto de
	}
	h = r
	g = b
	i = 140
	goto a
dc:
	tH = m.Env.PyObject_GetAttr(m, e3, hr)
	a = m.M
	by = tH
	goto dd
de:
	ht = 0
	hu = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[33])))
	tJ = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[67])))
	tK = m.Env.PyDict_SetItem(m, tI, tJ, by)
	a = m.M
	if !(ht <= tK) {
		ar = 140
		as = by
		at = ht
		goto i
	}
	hv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hv {
		goto Z
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hw
	if hw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
Z:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[63])))
	e4 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[68])))
	tL = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(tL)+72))
	if hz == 0 {
		goto df
	}
	tM = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, e4, hy)
	a = m.M
	bz = tM
dg:
	if bz != 0 {
		goto dh
	}
	h = r
	g = b
	i = 141
	goto a
df:
	tN = m.Env.PyObject_GetAttr(m, e4, hy)
	a = m.M
	bz = tN
	goto dg
dh:
	eh = 0
	hA = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[33])))
	tP = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[69])))
	tQ = m.Env.PyDict_SetItem(m, tO, tP, bz)
	a = m.M
	if !(eh <= tQ) {
		ar = 141
		as = bz
		at = eh
		goto i
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hB {
		goto aa
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hC
	if hC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aa:
	tR = m.G20
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tS
	H = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if H == 0 {
		h = 1
		g = b
		i = 146
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hD {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = hD + 1
di:
	ei = 146
	ag = Fn10297(m, H)
	a = m.M
	if ag == 0 {
		e5 = 0
		v = ei
		w = H
		x = e5
		y = eh
		z = H
		A = e5
		B = e5
		goto c
	}
	hE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hE {
		goto ab
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hF
	if hF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	au = Fn10298(m, ag)
	a = m.M
	if au == 0 {
		q8 = ei
		q9 = H
		ra = 0
		rb = eh
		rc = ag
		goto S
	}
	hG = 0
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[59])))
	tT = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[70])))
	aK = Fn10299(m, au, ag, hI, hI, tT, hG)
	a = m.M
	if aK == 0 {
		hJ = 0
		v = ei
		w = H
		x = hJ
		y = hG
		z = au
		A = hJ
		B = ag
		goto c
	}
	if ag == H {
		goto dj
	}
	hK = 0
	tU = m.G1
	tV = m.Env.PyDict_SetItemString(m, aK, tU+88616, H)
	a = m.M
	if tV < hK {
		hP = ei
		hQ = H
		hR = hK
		goto ac
	}
dj:
	hL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hL {
		goto ad
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hM
	if hM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[59])))
	bA = Fn10300(m, au, tX, ag, aK)
	a = m.M
	if bA != 0 {
		goto dk
	}
	re = 146
	rf = 0
	rg = au
	rh = aK
	ri = ag
	goto R
dl:
	hS = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hS {
		goto ae
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hT
	if hT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ae:
	hU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hU {
		goto af
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hV
	if hV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
af:
	hW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hW {
		goto ag
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hX
	if hX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ag:
	hY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hY {
		goto ah
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hZ
	if hZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[56])))
	aL = Fn10301(m, t3)
	a = m.M
	if aL != 0 {
		goto dm
	}
	h = 1
	g = b
	i = 163
	goto a
ac:
	v = hP
	w = hQ
	x = 0
	y = hR
	z = au
	A = aK
	B = ag
	goto c
dk:
	tY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	hN = 0
	hO = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[33])))
	t0 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[59])))
	t1 = m.Env.PyDict_SetItem(m, tZ, t0, bA)
	a = m.M
	if hN <= t1 {
		goto dl
	}
	hP = 146
	hQ = bA
	hR = hN
	goto ac
dm:
	t4 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[71])))
	t5 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(t5)+72))
	if h1 == 0 {
		goto dn
	}
	t6 = m.T0[h1].(func(*base.Module, int32, int32) int32)(m, aL, h0)
	a = m.M
	av = t6
do:
	if av == 0 {
		ry = aL
		goto P
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < h2 {
		goto ai
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h3
	if h3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ai:
	e6 = 163
	ej = 0
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[56])))
	aM = Fn10301(m, t9)
	a = m.M
	if aM == ej {
		fM = e6
		fN = ej
		fO = av
		goto C
	}
	ua = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[72])))
	ub = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(ub)+72))
	if h5 == 0 {
		goto dp
	}
	uc = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, aM, h4)
	a = m.M
	bB = uc
dq:
	if bB == 0 {
		C = e6
		D = ej
		E = av
		F = aM
		goto d
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < h6 {
		goto aj
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = h7
	if h7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aj:
	cf = Fn10302(m, av, bB)
	a = m.M
	if cf == 0 {
		fE = e6
		fF = ej
		fG = av
		fH = bB
		goto E
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < h8 {
		goto ak
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = h9
	if h9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ak:
	ia = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ia {
		goto al
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ib
	if ib != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
al:
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[73])))
	cg = m.Env.PyNumber_Add(m, cf, uf)
	a = m.M
	if cg == 0 {
		ry = cf
		goto P
	}
	ic = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ic {
		goto am
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = id
	if id != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
am:
	e7 = 0
	ie = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[33])))
	uh = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[74])))
	ui = m.Env.PyDict_SetItem(m, ug, uh, cg)
	a = m.M
	if e7 <= ui {
		goto dr
	}
	cK = 163
	cL = e7
	cM = cg
	goto m
dn:
	t7 = m.Env.PyObject_GetAttr(m, aL, h0)
	a = m.M
	av = t7
	goto do
dp:
	ud = m.Env.PyObject_GetAttr(m, aM, h4)
	a = m.M
	bB = ud
	goto dq
dr:
	ig = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ig {
		goto an
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ih
	if ih != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
an:
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[74])))
	ch = Fn10301(m, uk)
	a = m.M
	if ch == 0 {
		h = 1
		g = b
		i = 164
		goto a
	}
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[75])))
	ci = m.Env.PyNumber_Add(m, ch, um)
	a = m.M
	if ci == 0 {
		cK = 164
		cL = e7
		cM = ch
		goto m
	}
	ii = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ii {
		goto ao
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ij
	if ij != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ao:
	ik = 0
	il = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[33])))
	uo = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[76])))
	up = m.Env.PyDict_SetItem(m, un, uo, ci)
	a = m.M
	if !(ik <= up) {
		ex = 164
		ey = ik
		ez = ci
		goto s
	}
	im = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < im {
		goto ap
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = in
	if in != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ap:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		fJ = 166
		fK = 0
		goto D
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ur
	an = 167
	us = m.G41
	ck = Fn10303(m, us, b+52, -2147483647)
	a = m.M
	if ck == cj {
		fJ = an
		fK = cj
		goto D
	}
	ao = m.Env.PySet_New(m, ck)
	a = m.M
	if ao == 0 {
		cG = an
		cH = cj
		cI = 0
		cJ = ck
		goto o
	}
	io = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < io {
		goto aq
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ip
	if ip != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aq:
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[77])))
	cl = Fn10304(m, uu)
	a = m.M
	if cl == 0 {
		iq = 0
		bj = an
		bk = cj
		bl = ao
		bm = iq
		bn = iq
		goto n
	}
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[76])))
	c6 = Fn10301(m, uw)
	a = m.M
	if c6 == 0 {
		bj = an
		bk = cj
		bl = ao
		bm = cl
		bn = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cl
	cm = Fn10303(m, uy, b+52, -2147483646)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ir {
		goto ar
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = is
	if is != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ar:
	it = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < it {
		goto as
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = iu
	if iu != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
as:
	e8 = 0
	if cm == 0 {
		iv = 0
		bj = an
		bk = iv
		bl = ao
		bm = e8
		bn = iv
		goto n
	}
	cn = m.Env.PySet_New(m, cm)
	a = m.M
	if cn == 0 {
		bj = an
		bk = 0
		bl = ao
		bm = e8
		bn = cm
		goto n
	}
	iw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iw {
		goto at
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ix
	if ix != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
at:
	ah = m.Env.PyNumber_Subtract(m, ao, cn)
	a = m.M
	if ah == 0 {
		bj = an
		bk = cn
		bl = ao
		bm = e8
		bn = 0
		goto n
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iy {
		goto au
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iz
	if iz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
au:
	iA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iA {
		goto av
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iB
	if iB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
av:
	iC = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	uz = m.G11
	if iC == uz {
		goto ds
	}
	uA = m.G13
	if iC != uA {
		goto dt
	}
ds:
	iD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if iD <= 1073741823 {
		goto du
	}
	U = ah
	eo = 0
	c7 = 0
F:
	aw = eo
G:
	if c7 != 0 {
		goto dv
	}
	uD = *(*int32)(unsafe.Add(a, uint32(U)+4))
	uE = m.G11
	iJ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uD != uE {
		goto dw
	}
	if iJ <= aw {
		goto t
	}
	uF = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(uF+aw<<2)))
	iK = *(*int32)(unsafe.Add(a, uint32(fa)))
	if iK < 1073741824 {
		fc = fa
		iM = iK
		goto aw
	}
	fd = fa
ax:
	ev = fd
	ew = aw + 1
dx:
	qZ = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[54]))) = ev
	q0 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < q0 {
		dL = ev
		goto ay
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = q1
	if q1 != 0 {
		dL = ev
		goto ay
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[54])))
	dL = Fi
ay:
	Fj = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[79])))
	Fk = m.G5
	if fD == Fk {
		goto dy
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	Fl = *(*int32)(unsafe.Add(a, uint32(q2)+84))
	Fm = m.G33
	if q2 == Fm {
		goto az
	}
	if Fl&268435456 == 0 {
		goto az
	}
dy:
	Fn = m.Env.PyNumber_Remainder(m, fD, dL)
	a = m.M
	bX = Fn
dz:
	q3 = 0
	if bX != 0 {
		goto dA
	}
	cG = 166
	cH = U
	cI = q3
	cJ = 0
	goto o
aA:
	if 1073741823 < e9 {
		U = el
		eo = em
		c7 = en
		goto F
	}
	iI = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iI
	if iI != 0 {
		U = el
		eo = em
		c7 = en
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	U = el
	eo = em
	c7 = en
	goto F
dt:
	iG = 0
	ek = m.Env.PyObject_GetIter(m, ah)
	a = m.M
	if ek != 0 {
		goto dB
	}
	cG = an
	cH = 0
	cI = iG
	cJ = ah
	goto o
du:
	iE = iD + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iE
	iF = 0
	e9 = iE
	el = ah
	em = iF
	en = iF
	goto aA
dB:
	uB = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(uB)+112))
	if iH == 0 {
		cG = an
		cH = ek
		cI = iG
		cJ = ah
		goto o
	}
	uC = *(*int32)(unsafe.Add(a, uint32(ah)))
	e9 = uC
	el = ek
	em = -1
	en = iH
	goto aA
t:
	iP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iP {
		goto aB
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iQ
	if iQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	iR = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[54])))
	uJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[54]))) = uJ
	iS = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < iS {
		goto aC
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = iT
	if iT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
aC:
	iU = 0
	iV = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[33])))
	uL = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[80])))
	uM = m.Env.PyDict_SetItem(m, uK, uL, am)
	a = m.M
	if iU <= uM {
		goto dC
	}
	ex = 166
	ey = iU
	ez = am
	goto s
dv:
	iN = m.T0[c7].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	if iN != 0 {
		ev = iN
		ew = aw
		goto dx
	}
	iO = m.Env.PyErr_Occurred(m)
	a = m.M
	if iO == 0 {
		goto t
	}
	uG = m.G15
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = Fn10305(m, iO, uH)
	a = m.M
	if uI == 0 {
		fJ = an
		fK = U
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
aw:
	*(*int32)(unsafe.Add(a, uint32(fc))) = iM + 1
	fd = fc
	goto ax
dw:
	if iJ <= aw {
		goto t
	}
	fb = *(*int32)(unsafe.Add(a, uint32(U+16+aw<<2)))
	iL = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < iL {
		fd = fb
		goto ax
	}
	fc = fb
	iM = iL
	goto aw
dC:
	iW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iW {
		goto aD
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iX
	if iX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aD:
	uN = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[80])))
	aN = Fn10301(m, uO)
	a = m.M
	if aN == 0 {
		goto aE
	}
	uP = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[81])))
	uQ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(uQ)+72))
	if iZ == 0 {
		goto dD
	}
	uR = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, aN, iY)
	a = m.M
	ax = uR
dE:
	if ax != 0 {
		goto dF
	}
	cK = 168
	cL = 0
	cM = aN
	goto m
aE:
	h = 1
	g = b
	i = 168
	goto a
dD:
	uS = m.Env.PyObject_GetAttr(m, aN, iY)
	a = m.M
	ax = uS
	goto dE
dF:
	i0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < i0 {
		goto aF
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = i1
	if i1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aF:
	ff = 169
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		fM = ff
		fN = 0
		fO = ax
		goto C
	}
	i2 = 0
	i3 = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[45])))
	uU = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[82])))
	uV = m.Env.PyDict_SetItem(m, ay, uT, uU)
	a = m.M
	if uV < i2 {
		fE = ff
		fF = i2
		fG = ax
		fH = ay
		goto E
	}
	i4 = 0
	i5 = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[46])))
	uX = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[83])))
	uY = m.Env.PyDict_SetItem(m, ay, uW, uX)
	a = m.M
	if uY < i4 {
		fE = ff
		fF = i4
		fG = ax
		fH = ay
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	ep = Fn10303(m, ax, b+52, -2147483647)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i6 {
		goto aG
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i7
	if i7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	i8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < i8 {
		goto aH
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = i9
	if i9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aH:
	if ep == 0 {
		goto aE
	}
	ja = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ja {
		goto aI
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = jb
	if jb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
aI:
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[55])))
	aO = Fn10301(m, u0)
	a = m.M
	if aO == 0 {
		goto aJ
	}
	u1 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[84])))
	u2 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(u2)+72))
	if jd == 0 {
		goto dG
	}
	u3 = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, aO, jc)
	a = m.M
	ak = u3
dH:
	if ak != 0 {
		goto dI
	}
	cK = 173
	cL = 0
	cM = aO
	goto m
aJ:
	h = 1
	g = b
	i = 173
	goto a
dG:
	u4 = m.Env.PyObject_GetAttr(m, aO, jc)
	a = m.M
	ak = u4
	goto dH
dI:
	je = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < je {
		goto aK
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jf
	if jf != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aK:
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[55])))
	aP = Fn10301(m, u6)
	a = m.M
	if aP == 0 {
		O = r
		P = b
		Q = 173
		R = 0
		S = ak
		goto f
	}
	u7 = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[85])))
	u8 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(u8)+72))
	if jh == 0 {
		goto dJ
	}
	u9 = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, aP, jg)
	a = m.M
	bC = u9
dK:
	if bC != 0 {
		goto dL
	}
	ar = 173
	as = aP
	at = ak
	goto i
dJ:
	va = m.Env.PyObject_GetAttr(m, aP, jg)
	a = m.M
	bC = va
	goto dK
dL:
	ji = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ji {
		goto aL
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jj
	if jj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aL:
	jk = 173
	vb = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[74])))
	c8 = Fn10301(m, vc)
	a = m.M
	if c8 == 0 {
		O = r
		P = b
		Q = jk
		R = bC
		S = ak
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c8
	aQ = Fn10303(m, bC, b+52, -2147483647)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < jl {
		goto aM
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = jm
	if jm != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aM:
	jn = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jn {
		goto aN
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jo
	if jo != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aN:
	if aQ == 0 {
		O = r
		P = b
		Q = jk
		R = 0
		S = ak
		goto f
	}
	vd = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[86])))
	ve = m.G5
	if fg == ve {
		goto dM
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	vf = *(*int32)(unsafe.Add(a, uint32(jp)+84))
	vg = m.G33
	if jp == vg {
		goto aO
	}
	if vf&268435456 == 0 {
		goto aO
	}
dM:
	vh = m.Env.PyNumber_Remainder(m, fg, aQ)
	a = m.M
	co = vh
dN:
	if co != 0 {
		goto dO
	}
	cK = 173
	cL = ak
	cM = aQ
	goto m
aO:
	vi = m.Env.PyUnicode_Format(m, fg, aQ)
	a = m.M
	co = vi
	goto dN
dO:
	jq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jq {
		goto aP
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jr
	if jr != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
	aR = Fn10303(m, ak, b+52, -2147483647)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < js {
		goto aQ
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jt
	if jt != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aQ:
	ju = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ju {
		goto aR
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jv
	if jv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aR:
	if aR == 0 {
		goto aJ
	}
	vj = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[87])))
	vk = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(vk)+72))
	if jx == 0 {
		goto dP
	}
	vl = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, aR, jw)
	a = m.M
	bD = vl
dQ:
	if bD != 0 {
		goto dR
	}
	fP = 173
	fQ = aR
	goto B
dP:
	vm = m.Env.PyObject_GetAttr(m, aR, jw)
	a = m.M
	bD = vm
	goto dQ
dR:
	jy = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jy {
		goto aS
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jz
	if jz != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aS:
	jA = 0
	jB = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[33])))
	vo = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[88])))
	vp = m.Env.PyDict_SetItem(m, vn, vo, bD)
	a = m.M
	if !(jA <= vp) {
		O = r
		P = b
		Q = 173
		R = jA
		S = bD
		goto f
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jC {
		goto aT
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jD
	if jD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aT:
	vq = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[55])))
	aS = Fn10301(m, vr)
	a = m.M
	if aS == 0 {
		goto aU
	}
	vs = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[84])))
	vt = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(vt)+72))
	if jF == 0 {
		goto dS
	}
	vu = m.T0[jF].(func(*base.Module, int32, int32) int32)(m, aS, jE)
	a = m.M
	cp = vu
dT:
	if cp != 0 {
		goto dU
	}
	X = r
	Y = b
	Z = 174
	aa = aS
	goto h
aU:
	h = 1
	g = b
	i = 174
	goto a
dS:
	vv = m.Env.PyObject_GetAttr(m, aS, jE)
	a = m.M
	cp = vv
	goto dT
dU:
	jG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jG {
		goto aV
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jH
	if jH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vx
	cq = Fn10303(m, cp, b+52, -2147483647)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jI {
		goto aW
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jJ
	if jJ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aW:
	if cq == 0 {
		goto aU
	}
	jK = 0
	jL = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[33])))
	vz = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[90])))
	vA = m.Env.PyDict_SetItem(m, vy, vz, cq)
	a = m.M
	if !(jK <= vA) {
		O = r
		P = b
		Q = 174
		R = jK
		S = cq
		goto f
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jM {
		goto aX
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jN
	if jN != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aX:
	c9 = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[91])))
	vC = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[70])))
	vD = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[33])))
	vE = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[92])))
	bE = Fn10306(m, c9+870976, vB, vC, vD, vE)
	a = m.M
	if bE == 0 {
		h = 1
		g = b
		i = 177
		goto a
	}
	vF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	jO = 0
	jP = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[33])))
	vH = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[91])))
	vI = m.Env.PyDict_SetItem(m, vG, vH, bE)
	a = m.M
	if !(jO <= vI) {
		O = r
		P = b
		Q = 177
		R = jO
		S = bE
		goto f
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jQ {
		goto aY
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jR
	if jR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aY:
	da = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[93])))
	vK = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[70])))
	vL = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[33])))
	vM = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[94])))
	bF = Fn10306(m, da+870992, vJ, vK, vL, vM)
	a = m.M
	if bF == 0 {
		h = 1
		g = b
		i = 184
		goto a
	}
	vN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	jS = 0
	jT = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[33])))
	vP = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[93])))
	vQ = m.Env.PyDict_SetItem(m, vO, vP, bF)
	a = m.M
	if !(jS <= vQ) {
		O = r
		P = b
		Q = 184
		R = jS
		S = bF
		goto f
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jU {
		goto aZ
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jV
	if jV != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aZ:
	vR = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[55])))
	aT = Fn10301(m, vS)
	a = m.M
	if aT == 0 {
		goto a0
	}
	vT = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[84])))
	vU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(vU)+72))
	if jX == 0 {
		goto dV
	}
	vV = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, aT, jW)
	a = m.M
	cr = vV
dW:
	if cr != 0 {
		goto dX
	}
	fP = 197
	fQ = aT
	goto B
a0:
	h = 1
	g = b
	i = 197
	goto a
dV:
	vW = m.Env.PyObject_GetAttr(m, aT, jW)
	a = m.M
	cr = vW
	goto dW
dX:
	jY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jY {
		goto a1
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jZ
	if jZ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	vX = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vY
	aU = Fn10303(m, cr, b+52, -2147483647)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < j0 {
		goto a2
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = j1
	if j1 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a2:
	if aU == 0 {
		goto a0
	}
	vZ = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[96])))
	v0 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(v0)+72))
	if j3 == 0 {
		goto dY
	}
	v1 = m.T0[j3].(func(*base.Module, int32, int32) int32)(m, aU, j2)
	a = m.M
	bG = v1
dZ:
	if bG != 0 {
		goto d0
	}
	O = r
	P = b
	Q = 197
	R = 0
	S = aU
	goto f
dY:
	v2 = m.Env.PyObject_GetAttr(m, aU, j2)
	a = m.M
	bG = v2
	goto dZ
d0:
	j4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < j4 {
		goto a3
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = j5
	if j5 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a3:
	j6 = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[33])))
	v4 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[97])))
	v5 = m.Env.PyDict_SetItem(m, v3, v4, bG)
	a = m.M
	if !(0 <= v5) {
		X = r
		Y = b
		Z = 197
		aa = bG
		goto h
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < j7 {
		goto a4
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = j8
	if j8 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
a4:
	db = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[98])))
	v7 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[70])))
	v8 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[33])))
	v9 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[99])))
	bH = Fn10306(m, db+871008, v6, v7, v8, v9)
	a = m.M
	if bH == 0 {
		h = 1
		g = b
		i = 199
		goto a
	}
	wa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	j9 = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[33])))
	wc = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[98])))
	wd = m.Env.PyDict_SetItem(m, wb, wc, bH)
	a = m.M
	if !(0 <= wd) {
		X = r
		Y = b
		Z = 199
		aa = bH
		goto h
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ka {
		goto a5
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = kb
	if kb != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
a5:
	dc = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[100])))
	wf = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[70])))
	wg = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[33])))
	wh = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[101])))
	bI = Fn10306(m, dc+871024, we, wf, wg, wh)
	a = m.M
	if bI == 0 {
		h = 1
		g = b
		i = 205
		goto a
	}
	wi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	kc = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[33])))
	wk = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[100])))
	wl = m.Env.PyDict_SetItem(m, wj, wk, bI)
	a = m.M
	if !(0 <= wl) {
		X = r
		Y = b
		Z = 205
		aa = bI
		goto h
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kd {
		goto a6
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ke
	if ke != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
a6:
	bJ = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wm
	wn = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wn
	wo = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wo
	wp = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = wp
	wq = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wq
	wr = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wr
	ws = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ws
	cs = Fn10296(m, b+48, 7)
	a = m.M
	if cs == 0 {
		h = 1
		g = b
		i = 232
		goto a
	}
	kf = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[33])))
	wu = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[109])))
	wv = m.Env.PyDict_SetItem(m, wt, wu, cs)
	a = m.M
	if !(0 <= wv) {
		X = r
		Y = b
		Z = 232
		aa = cs
		goto h
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kg {
		goto a7
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kh
	if kh != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
a7:
	ww = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ww
	ai = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wx
	wy = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wy
	wz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = wz
	wA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wA
	wB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wB
	wC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wC
	wD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = wD
	wE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = wE
	wF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wF
	wG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = wG
	wH = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wH
	wI = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = wI
	ct = Fn10296(m, b+48, 13)
	a = m.M
	if ct == 0 {
		h = 1
		g = b
		i = 234
		goto a
	}
	ki = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[33])))
	wK = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[122])))
	wL = m.Env.PyDict_SetItem(m, wJ, wK, ct)
	a = m.M
	if !(0 <= wL) {
		X = r
		Y = b
		Z = 234
		aa = ct
		goto h
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kj {
		goto a8
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kk
	if kk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
a8:
	dd = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[123])))
	wN = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[70])))
	wO = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[33])))
	wP = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[124])))
	V = Fn10306(m, dd+871040, wM, wN, wO, wP)
	a = m.M
	if V == 0 {
		h = 1
		g = b
		i = 238
		goto a
	}
	wQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	wR = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[125])))
	kl = 0
	km = m.Env.PyObject_CallObject(m, wS, kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = km
	eq = 238
	if km == kl {
		X = r
		Y = b
		Z = eq
		aa = V
		goto h
	}
	wT = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[109])))
	kn = Fn10301(m, wU)
	a = m.M
	if kn == 0 {
		X = r
		Y = b
		Z = eq
		aa = V
		goto h
	}
	wV = *(*int32)(unsafe.Add(a, uint32(V)+56))
	*(*int32)(unsafe.Add(a, uint32(wV)+8)) = kn
	wW = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[122])))
	ko = Fn10301(m, wX)
	a = m.M
	if ko == 0 {
		X = r
		Y = b
		Z = eq
		aa = V
		goto h
	}
	wY = *(*int32)(unsafe.Add(a, uint32(V)+56))
	*(*int32)(unsafe.Add(a, uint32(wY)+12)) = ko
	wZ = m.G2
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = wZ + 5825
	kp = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[33])))
	w1 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[123])))
	w2 = m.Env.PyDict_SetItem(m, w0, w1, V)
	a = m.M
	if w2 < 0 {
		X = r
		Y = b
		Z = eq
		aa = V
		goto h
	}
	kq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kq {
		goto a9
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kr
	if kr != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a9:
	w3 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w3
	K = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if K == 0 {
		h = 1
		g = b
		i = 246
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ks {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ks + 1
d1:
	d = Fn10297(m, K)
	a = m.M
	if d == 0 {
		O = r
		P = b
		Q = 246
		R = K
		S = K
		goto f
	}
	kt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kt {
		goto ba
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ku
	if ku != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ba:
	e = Fn10298(m, d)
	a = m.M
	if e != 0 {
		goto d2
	}
	kw = 0
d3:
	rs = 246
	rt = K
	ru = kw
	rv = d
	rw = 0
	goto Q
d4:
	if d == K {
		goto d5
	}
	kx = 0
	w6 = m.G1
	w7 = m.Env.PyDict_SetItemString(m, c, w6+88616, K)
	a = m.M
	if w7 < kx {
		qX = K
		qY = kx
		goto bb
	}
d5:
	ky = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ky {
		goto bc
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kz
	if kz != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bc:
	al = 268
	u = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if u == 0 {
		C = al
		D = e
		E = d
		F = c
		goto d
	}
	kA = 0
	w8 = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[126])))
	w9 = m.Env.PyDict_SetItem(m, u, kB, kB)
	a = m.M
	if kA <= w9 {
		goto d6
	}
	j = al
	k = u
	l = e
	n = d
	o = kA
	p = 0
	q = c
	goto b
d2:
	fh = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[127])))
	w4 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[70])))
	w5 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[128])))
	c = Fn10299(m, e, d, kv, kv, w4, w5)
	a = m.M
	if c != 0 {
		goto d4
	}
	kw = e
	goto d3
bb:
	j = 246
	k = qX
	l = e
	n = d
	o = qY
	p = 0
	q = c
	goto b
d6:
	kC = 0
	kD = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[129])))
	xb = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[130])))
	xc = m.Env.PyDict_SetItem(m, u, xa, xb)
	a = m.M
	if !(kC <= xc) {
		j = al
		k = u
		l = e
		n = d
		o = kC
		p = 0
		q = c
		goto b
	}
	kE = 0
	kF = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[131])))
	xe = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[132])))
	xf = m.Env.PyDict_SetItem(m, u, xd, xe)
	a = m.M
	if !(kE <= xf) {
		j = al
		k = u
		l = e
		n = d
		o = kE
		p = 0
		q = c
		goto b
	}
	kG = 0
	kH = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[133])))
	xh = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[134])))
	xi = m.Env.PyDict_SetItem(m, u, xg, xh)
	a = m.M
	if !(kG <= xi) {
		j = al
		k = u
		l = e
		n = d
		o = kG
		p = 0
		q = c
		goto b
	}
	kI = 0
	kJ = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[135])))
	xk = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[136])))
	xl = m.Env.PyDict_SetItem(m, u, xj, xk)
	a = m.M
	if !(kI <= xl) {
		j = al
		k = u
		l = e
		n = d
		o = kI
		p = 0
		q = c
		goto b
	}
	kK = 0
	kL = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[137])))
	xn = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[138])))
	xo = m.Env.PyDict_SetItem(m, u, xm, xn)
	a = m.M
	if !(kK <= xo) {
		j = al
		k = u
		l = e
		n = d
		o = kK
		p = 0
		q = c
		goto b
	}
	kM = 0
	kN = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[139])))
	xq = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[140])))
	xr = m.Env.PyDict_SetItem(m, u, xp, xq)
	a = m.M
	if !(kM <= xr) {
		j = al
		k = u
		l = e
		n = d
		o = kM
		p = 0
		q = c
		goto b
	}
	kO = 0
	kP = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[141])))
	xt = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[142])))
	xu = m.Env.PyDict_SetItem(m, u, xs, xt)
	a = m.M
	if !(kO <= xu) {
		j = al
		k = u
		l = e
		n = d
		o = kO
		p = 0
		q = c
		goto b
	}
	kQ = 0
	kR = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[143])))
	xw = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[144])))
	xx = m.Env.PyDict_SetItem(m, u, xv, xw)
	a = m.M
	if !(kQ <= xx) {
		j = al
		k = u
		l = e
		n = d
		o = kQ
		p = 0
		q = c
		goto b
	}
	kS = 0
	kT = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[145])))
	xz = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[146])))
	xA = m.Env.PyDict_SetItem(m, u, xy, xz)
	a = m.M
	if !(kS <= xA) {
		j = al
		k = u
		l = e
		n = d
		o = kS
		p = 0
		q = c
		goto b
	}
	xB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xC = m.G9
	xD = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[147])))
	if xB != xC {
		goto d7
	}
	xE = m.Env.PyDict_SetItem(m, c, kU, u)
	a = m.M
	kV = xE
d8:
	kW = 0
	if kW <= kV {
		goto d9
	}
	j = 267
	k = u
	l = e
	n = d
	o = kW
	p = 0
	q = c
	goto b
d7:
	xF = m.Env.PyObject_SetItem(m, c, kU, u)
	a = m.M
	kV = xF
	goto d8
d9:
	kX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kX {
		goto bd
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kY
	if kY != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bd:
	xG = m.G9
	kZ = *(*int32)(unsafe.Add(a, uint32(xG)))
	if 1073741823 < kZ {
		goto ea
	}
	xH = m.G9
	*(*int32)(unsafe.Add(a, uint32(xH))) = kZ + 1
ea:
	xI = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[147])))
	k0 = m.Env.PyObject_GetItem(m, c, xJ)
	a = m.M
	if k0 != 0 {
		de = k0
		goto be
	}
	xK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[147])))
	xM = m.G9
	k1 = Fn10301(m, xL)
	a = m.M
	if k1 != 0 {
		de = k1
		goto be
	}
	re = 280
	rf = e
	rg = d
	rh = xM
	ri = c
	goto R
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = de
	k2 = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xN
	xO = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[148])))
	k3 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k3
	bK = m.Env.PyObject_VectorcallMethod(m, xO, b+48, int32(-2147483645), int32(0))
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < k4 {
		goto bf
	}
	xP = m.G9
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(xP))) = k5
	if k5 != 0 {
		goto bf
	}
	xQ = m.G9
	m.Env.X_Py_Dealloc(m, xQ)
	a = m.M
bf:
	k6 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < k6 {
		goto bg
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = k7
	if k7 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bg:
	k8 = 280
	if bK == 0 {
		C = k8
		D = e
		E = d
		F = c
		goto d
	}
	xR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xS = m.G9
	xT = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[149])))
	if xR != xS {
		goto eb
	}
	xU = m.Env.PyDict_SetItem(m, c, k9, bK)
	a = m.M
	la = xU
ec:
	lb = 0
	if lb <= la {
		goto ed
	}
	j = k8
	k = bK
	l = e
	n = d
	o = lb
	p = 0
	q = c
	goto b
eb:
	xV = m.Env.PyObject_SetItem(m, c, k9, bK)
	a = m.M
	la = xV
	goto ec
ed:
	lc = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < lc {
		goto bh
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ld
	if ld != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bh:
	le = 282
	fi = 0
	ap = m.Env.PySet_New(m, fi)
	a = m.M
	if ap == fi {
		b3 = le
		b4 = fi
		b5 = e
		b6 = d
		b7 = c
		goto k
	}
	lf = 0
	xW = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[137])))
	xY = m.Env.PySet_Add(m, ap, xX)
	a = m.M
	if xY < lf {
		eu = lf
		goto u
	}
	lg = 0
	xZ = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[139])))
	x1 = m.Env.PySet_Add(m, ap, x0)
	a = m.M
	if x1 < lg {
		eu = lg
		goto u
	}
	lh = 0
	x2 = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[145])))
	x4 = m.Env.PySet_Add(m, ap, x3)
	a = m.M
	if x4 < lh {
		eu = lh
		goto u
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x6 = m.G9
	x7 = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[150])))
	if x5 != x6 {
		goto ee
	}
	x8 = m.Env.PyDict_SetItem(m, c, li, ap)
	a = m.M
	lj = x8
ef:
	lk = 0
	if lj < lk {
		eu = lk
		goto u
	}
	ll = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ll {
		goto bi
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lm
	if lm != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bi:
	ln = 284
	df = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[151])))
	yb = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[70])))
	yc = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[33])))
	yd = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[152])))
	aV = Fn10306(m, df+871056, ya, yb, yc, yd)
	a = m.M
	if aV == 0 {
		C = ln
		D = e
		E = d
		F = c
		goto d
	}
	ye = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	yf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yg = m.G9
	yh = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[153])))
	if yf != yg {
		goto eg
	}
	yi = m.Env.PyDict_SetItem(m, c, lo, aV)
	a = m.M
	lp = yi
eh:
	lq = 0
	if lq <= lp {
		goto ei
	}
	j = ln
	k = aV
	l = e
	n = d
	o = lq
	p = 0
	q = c
	goto b
u:
	j = le
	k = ap
	l = e
	n = d
	o = eu
	p = 0
	q = c
	goto b
ee:
	x9 = m.Env.PyObject_SetItem(m, c, li, ap)
	a = m.M
	lj = x9
	goto ef
eg:
	yj = m.Env.PyObject_SetItem(m, c, lo, aV)
	a = m.M
	lp = yj
	goto eh
ei:
	lr = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lr {
		goto bj
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ls
	if ls != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bj:
	fj = 291
	dg = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[154])))
	yl = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[70])))
	ym = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[33])))
	yn = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[155])))
	cu = Fn10306(m, dg+871072, yk, yl, ym, yn)
	a = m.M
	if cu == 0 {
		C = fj
		D = e
		E = d
		F = c
		goto d
	}
	yo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cu
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lt
	yp = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[156])))
	bL = Fn10303(m, yq, b+52, -2147483647)
	a = m.M
	lu = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lu {
		goto bk
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lv
	if lv != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bk:
	if bL == 0 {
		b3 = fj
		b4 = lt
		b5 = e
		b6 = d
		b7 = c
		goto k
	}
	yr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ys = m.G9
	yt = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[157])))
	if yr != ys {
		goto ej
	}
	yu = m.Env.PyDict_SetItem(m, c, lw, bL)
	a = m.M
	lx = yu
ek:
	ly = 0
	if ly <= lx {
		goto el
	}
	j = fj
	k = bL
	l = e
	n = d
	o = ly
	p = 0
	q = c
	goto b
ej:
	yv = m.Env.PyObject_SetItem(m, c, lw, bL)
	a = m.M
	lx = yv
	goto ek
el:
	lz = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lz {
		goto bl
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = lA
	if lA != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bl:
	fk = 295
	dh = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[158])))
	yx = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[70])))
	yy = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[33])))
	yz = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[159])))
	cv = Fn10306(m, dh+871088, yw, yx, yy, yz)
	a = m.M
	if cv == 0 {
		C = fk
		D = e
		E = d
		F = c
		goto d
	}
	yA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	lB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lB
	yB = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[156])))
	bM = Fn10303(m, yC, b+52, -2147483647)
	a = m.M
	lC = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lC {
		goto bm
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = lD
	if lD != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bm:
	if bM == 0 {
		b3 = fk
		b4 = lB
		b5 = e
		b6 = d
		b7 = c
		goto k
	}
	yD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yE = m.G9
	yF = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[160])))
	if yD != yE {
		goto em
	}
	yG = m.Env.PyDict_SetItem(m, c, lE, bM)
	a = m.M
	lF = yG
en:
	lG = 0
	if lG <= lF {
		goto eo
	}
	j = fk
	k = bM
	l = e
	n = d
	o = lG
	p = 0
	q = c
	goto b
em:
	yH = m.Env.PyObject_SetItem(m, c, lE, bM)
	a = m.M
	lF = yH
	goto en
eo:
	lH = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lH {
		goto bn
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lI
	if lI != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bn:
	fl = 299
	di = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[161])))
	yJ = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[70])))
	yK = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[33])))
	yL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[162])))
	cw = Fn10306(m, di+871104, yI, yJ, yK, yL)
	a = m.M
	if cw == 0 {
		C = fl
		D = e
		E = d
		F = c
		goto d
	}
	yM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	lJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lJ
	yN = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[156])))
	bN = Fn10303(m, yO, b+52, -2147483647)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lK {
		goto bo
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lL
	if lL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bo:
	if bN == 0 {
		b3 = fl
		b4 = lJ
		b5 = e
		b6 = d
		b7 = c
		goto k
	}
	yP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yQ = m.G9
	yR = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[163])))
	if yP != yQ {
		goto ep
	}
	yS = m.Env.PyDict_SetItem(m, c, lM, bN)
	a = m.M
	lN = yS
eq:
	lO = 0
	if lO <= lN {
		goto er
	}
	j = fl
	k = bN
	l = e
	n = d
	o = lO
	p = 0
	q = c
	goto b
ep:
	yT = m.Env.PyObject_SetItem(m, c, lM, bN)
	a = m.M
	lN = yT
	goto eq
er:
	lP = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < lP {
		goto bp
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lQ
	if lQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bp:
	lR = 303
	dj = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[164])))
	yV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[70])))
	yW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[33])))
	yX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[165])))
	aW = Fn10306(m, dj+871120, yU, yV, yW, yX)
	a = m.M
	if aW == 0 {
		C = lR
		D = e
		E = d
		F = c
		goto d
	}
	yY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	yZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y0 = m.G9
	y1 = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[166])))
	if yZ != y0 {
		goto es
	}
	y2 = m.Env.PyDict_SetItem(m, c, lS, aW)
	a = m.M
	lT = y2
et:
	lU = 0
	if lU <= lT {
		goto eu
	}
	j = lR
	k = aW
	l = e
	n = d
	o = lU
	p = 0
	q = c
	goto b
es:
	y3 = m.Env.PyObject_SetItem(m, c, lS, aW)
	a = m.M
	lT = y3
	goto et
eu:
	lV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lV {
		goto bq
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lW
	if lW != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bq:
	lX = 311
	dk = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[167])))
	y5 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[70])))
	y6 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[33])))
	y7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[168])))
	az = Fn10306(m, dk+871136, y4, y5, y6, y7)
	a = m.M
	if az == 0 {
		C = lX
		D = e
		E = d
		F = c
		goto d
	}
	y8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	y9 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = fm
	lY = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lY {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = lY + 1
ev:
	za = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zb = m.G9
	zc = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[170])))
	if za != zb {
		goto ew
	}
	zd = m.Env.PyDict_SetItem(m, c, lZ, az)
	a = m.M
	l1 = zd
ex:
	l2 = 0
	if l2 <= l1 {
		goto ey
	}
	j = lX
	k = az
	l = e
	n = d
	o = l2
	p = 0
	q = c
	goto b
ew:
	ze = m.Env.PyObject_SetItem(m, c, lZ, az)
	a = m.M
	l1 = ze
	goto ex
ey:
	l3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < l3 {
		goto br
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = l4
	if l4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
br:
	l5 = 319
	dl = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[171])))
	zg = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[70])))
	zh = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[33])))
	zi = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[172])))
	aX = Fn10306(m, dl+871152, zf, zg, zh, zi)
	a = m.M
	if aX == 0 {
		C = l5
		D = e
		E = d
		F = c
		goto d
	}
	zj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	zk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zl = m.G9
	zm = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[173])))
	if zk != zl {
		goto ez
	}
	zn = m.Env.PyDict_SetItem(m, c, l6, aX)
	a = m.M
	l7 = zn
eA:
	l8 = 0
	if l8 <= l7 {
		goto eB
	}
	j = l5
	k = aX
	l = e
	n = d
	o = l8
	p = 0
	q = c
	goto b
ez:
	zo = m.Env.PyObject_SetItem(m, c, l6, aX)
	a = m.M
	l7 = zo
	goto eA
eB:
	l9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < l9 {
		goto bs
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ma
	if ma != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bs:
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[174])))
	fn = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[175])))
	zp = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	md = *(*int32)(unsafe.Add(a, uint32(zp)+72))
	if md == 0 {
		goto eC
	}
	zq = m.T0[md].(func(*base.Module, int32, int32) int32)(m, fn, mc)
	a = m.M
	aY = zq
eD:
	me = 327
	if aY == 0 {
		C = me
		D = e
		E = d
		F = c
		goto d
	}
	zs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zt = m.G9
	zu = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[174])))
	if zs != zt {
		goto eE
	}
	zv = m.Env.PyDict_SetItem(m, c, mf, aY)
	a = m.M
	mg = zv
eF:
	mh = 0
	if mh <= mg {
		goto eG
	}
	j = me
	k = aY
	l = e
	n = d
	o = mh
	p = 0
	q = c
	goto b
eC:
	zr = m.Env.PyObject_GetAttr(m, fn, mc)
	a = m.M
	aY = zr
	goto eD
eE:
	zw = m.Env.PyObject_SetItem(m, c, mf, aY)
	a = m.M
	mg = zw
	goto eF
eG:
	mi = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mi {
		goto bt
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mj
	if mj != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bt:
	mk = 329
	dm = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[176])))
	zy = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[70])))
	zz = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[33])))
	zA = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[177])))
	aZ = Fn10306(m, dm+871168, zx, zy, zz, zA)
	a = m.M
	if aZ == 0 {
		C = mk
		D = e
		E = d
		F = c
		goto d
	}
	zB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	zC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zD = m.G9
	zE = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[178])))
	if zC != zD {
		goto eH
	}
	zF = m.Env.PyDict_SetItem(m, c, ml, aZ)
	a = m.M
	mm = zF
eI:
	mn = 0
	if mn <= mm {
		goto eJ
	}
	j = mk
	k = aZ
	l = e
	n = d
	o = mn
	p = 0
	q = c
	goto b
eH:
	zG = m.Env.PyObject_SetItem(m, c, ml, aZ)
	a = m.M
	mm = zG
	goto eI
eJ:
	mo = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mo {
		goto bu
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mp
	if mp != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bu:
	mq = 335
	dn = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[179])))
	zI = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[70])))
	zJ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[33])))
	zK = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[180])))
	a0 = Fn10306(m, dn+871184, zH, zI, zJ, zK)
	a = m.M
	if a0 == 0 {
		C = mq
		D = e
		E = d
		F = c
		goto d
	}
	zL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	zM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zN = m.G9
	zO = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[81])))
	if zM != zN {
		goto eK
	}
	zP = m.Env.PyDict_SetItem(m, c, mr, a0)
	a = m.M
	ms = zP
eL:
	mt = 0
	if mt <= ms {
		goto eM
	}
	j = mq
	k = a0
	l = e
	n = d
	o = mt
	p = 0
	q = c
	goto b
eK:
	zQ = m.Env.PyObject_SetItem(m, c, mr, a0)
	a = m.M
	ms = zQ
	goto eL
eM:
	mu = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mu {
		goto bv
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mv
	if mv != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bv:
	mw = 347
	do = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[181])))
	zS = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[70])))
	zT = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[33])))
	zU = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[182])))
	a1 = Fn10306(m, do+871200, zR, zS, zT, zU)
	a = m.M
	if a1 == 0 {
		C = mw
		D = e
		E = d
		F = c
		goto d
	}
	zV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	zW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zX = m.G9
	zY = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[183])))
	if zW != zX {
		goto eN
	}
	zZ = m.Env.PyDict_SetItem(m, c, mx, a1)
	a = m.M
	my = zZ
eO:
	mz = 0
	if mz <= my {
		goto eP
	}
	j = mw
	k = a1
	l = e
	n = d
	o = mz
	p = 0
	q = c
	goto b
eN:
	z0 = m.Env.PyObject_SetItem(m, c, mx, a1)
	a = m.M
	my = z0
	goto eO
eP:
	mA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mA {
		goto bw
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = mB
	if mB != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bw:
	mC = 351
	dp = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[184])))
	z2 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[70])))
	z3 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[33])))
	z4 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[185])))
	a2 = Fn10306(m, dp+871216, z1, z2, z3, z4)
	a = m.M
	if a2 == 0 {
		C = mC
		D = e
		E = d
		F = c
		goto d
	}
	z5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	z6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z7 = m.G9
	z8 = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[186])))
	if z6 != z7 {
		goto eQ
	}
	z9 = m.Env.PyDict_SetItem(m, c, mD, a2)
	a = m.M
	mE = z9
eR:
	mF = 0
	if mF <= mE {
		goto eS
	}
	j = mC
	k = a2
	l = e
	n = d
	o = mF
	p = 0
	q = c
	goto b
eQ:
	Aa = m.Env.PyObject_SetItem(m, c, mD, a2)
	a = m.M
	mE = Aa
	goto eR
eS:
	mG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < mG {
		goto bx
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = mH
	if mH != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bx:
	mI = 354
	dq = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[187])))
	Ac = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[70])))
	Ad = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[33])))
	Ae = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[188])))
	a3 = Fn10306(m, dq+871232, Ab, Ac, Ad, Ae)
	a = m.M
	if a3 == 0 {
		C = mI
		D = e
		E = d
		F = c
		goto d
	}
	Af = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	Ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ah = m.G9
	Ai = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[189])))
	if Ag != Ah {
		goto eT
	}
	Aj = m.Env.PyDict_SetItem(m, c, mJ, a3)
	a = m.M
	mK = Aj
eU:
	mL = 0
	if mL <= mK {
		goto eV
	}
	j = mI
	k = a3
	l = e
	n = d
	o = mL
	p = 0
	q = c
	goto b
eT:
	Ak = m.Env.PyObject_SetItem(m, c, mJ, a3)
	a = m.M
	mK = Ak
	goto eU
eV:
	mM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mM {
		goto by
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mN
	if mN != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
by:
	mO = 368
	dr = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[190])))
	Am = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[70])))
	An = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[33])))
	Ao = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[191])))
	a4 = Fn10306(m, dr+871248, Al, Am, An, Ao)
	a = m.M
	if a4 == 0 {
		C = mO
		D = e
		E = d
		F = c
		goto d
	}
	Ap = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	Aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ar = m.G9
	As = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[192])))
	if Aq != Ar {
		goto eW
	}
	At = m.Env.PyDict_SetItem(m, c, mP, a4)
	a = m.M
	mQ = At
eX:
	mR = 0
	if mR <= mQ {
		goto eY
	}
	j = mO
	k = a4
	l = e
	n = d
	o = mR
	p = 0
	q = c
	goto b
eW:
	Au = m.Env.PyObject_SetItem(m, c, mP, a4)
	a = m.M
	mQ = Au
	goto eX
eY:
	mS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < mS {
		goto bz
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = mT
	if mT != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bz:
	mU = 375
	ds = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[193])))
	Aw = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[70])))
	Ax = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[33])))
	Ay = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[194])))
	a5 = Fn10306(m, ds+871264, Av, Aw, Ax, Ay)
	a = m.M
	if a5 == 0 {
		C = mU
		D = e
		E = d
		F = c
		goto d
	}
	Az = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	AA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AB = m.G9
	AC = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[195])))
	if AA != AB {
		goto eZ
	}
	AD = m.Env.PyDict_SetItem(m, c, mV, a5)
	a = m.M
	mW = AD
e0:
	mX = 0
	if mX <= mW {
		goto e1
	}
	j = mU
	k = a5
	l = e
	n = d
	o = mX
	p = 0
	q = c
	goto b
eZ:
	AE = m.Env.PyObject_SetItem(m, c, mV, a5)
	a = m.M
	mW = AE
	goto e0
e1:
	mY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < mY {
		goto bA
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mZ
	if mZ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bA:
	m0 = 386
	dt = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[196])))
	AG = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[70])))
	AH = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[33])))
	AI = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[197])))
	aA = Fn10306(m, dt+871280, AF, AG, AH, AI)
	a = m.M
	if aA == 0 {
		C = m0
		D = e
		E = d
		F = c
		goto d
	}
	AJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	AK = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = fo
	m1 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < m1 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = m1 + 1
e2:
	AL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AM = m.G9
	AN = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[199])))
	if AL != AM {
		goto e3
	}
	AO = m.Env.PyDict_SetItem(m, c, m2, aA)
	a = m.M
	m3 = AO
e4:
	m4 = 0
	if m4 <= m3 {
		goto e5
	}
	j = m0
	k = aA
	l = e
	n = d
	o = m4
	p = 0
	q = c
	goto b
e3:
	AP = m.Env.PyObject_SetItem(m, c, m2, aA)
	a = m.M
	m3 = AP
	goto e4
e5:
	m5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < m5 {
		goto bB
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = m6
	if m6 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bB:
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[199])))
	m7 = m.Env.PyObject_GetItem(m, c, AR)
	a = m.M
	if m7 != 0 {
		bO = m7
		goto bC
	}
	AS = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[199])))
	m8 = Fn10301(m, AT)
	a = m.M
	if m8 != 0 {
		bO = m8
		goto bC
	}
	b3 = 389
	b4 = 0
	b5 = e
	b6 = d
	b7 = c
	goto k
bC:
	AU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AV = m.G9
	AW = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[200])))
	if AU != AV {
		goto e6
	}
	AX = m.Env.PyDict_SetItem(m, c, m9, bO)
	a = m.M
	na = AX
e7:
	nb = 0
	if nb <= na {
		goto e8
	}
	j = 389
	k = bO
	l = e
	n = d
	o = nb
	p = 0
	q = c
	goto b
e6:
	AY = m.Env.PyObject_SetItem(m, c, m9, bO)
	a = m.M
	na = AY
	goto e7
e8:
	nc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < nc {
		goto bD
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = nd
	if nd != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bD:
	ne = 391
	du = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[201])))
	A0 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[70])))
	A1 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[33])))
	A2 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[202])))
	a6 = Fn10306(m, du+871296, AZ, A0, A1, A2)
	a = m.M
	if a6 == 0 {
		C = ne
		D = e
		E = d
		F = c
		goto d
	}
	A3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	A4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A5 = m.G9
	A6 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[203])))
	if A4 != A5 {
		goto e9
	}
	A7 = m.Env.PyDict_SetItem(m, c, nf, a6)
	a = m.M
	ng = A7
fa:
	nh = 0
	if nh <= ng {
		goto fb
	}
	j = ne
	k = a6
	l = e
	n = d
	o = nh
	p = 0
	q = c
	goto b
e9:
	A8 = m.Env.PyObject_SetItem(m, c, nf, a6)
	a = m.M
	ng = A8
	goto fa
fb:
	ni = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ni {
		goto bE
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = nj
	if nj != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bE:
	nk = 394
	dv = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[204])))
	Ba = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[70])))
	Bb = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[33])))
	Bc = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[205])))
	aB = Fn10306(m, dv+871312, A9, Ba, Bb, Bc)
	a = m.M
	if aB == 0 {
		C = nk
		D = e
		E = d
		F = c
		goto d
	}
	Bd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	Be = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = fp
	nl = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < nl {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = nl + 1
fc:
	Bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bg = m.G9
	Bh = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[206])))
	if Bf != Bg {
		goto fd
	}
	Bi = m.Env.PyDict_SetItem(m, c, nm, aB)
	a = m.M
	nn = Bi
fe:
	no = 0
	if no <= nn {
		goto ff
	}
	j = nk
	k = aB
	l = e
	n = d
	o = no
	p = 0
	q = c
	goto b
fd:
	Bj = m.Env.PyObject_SetItem(m, c, nm, aB)
	a = m.M
	nn = Bj
	goto fe
ff:
	np = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < np {
		goto bF
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = nq
	if nq != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bF:
	nr = 412
	dw = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[207])))
	Bl = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[70])))
	Bm = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[33])))
	Bn = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[208])))
	aC = Fn10306(m, dw+871328, Bk, Bl, Bm, Bn)
	a = m.M
	if aC == 0 {
		C = nr
		D = e
		E = d
		F = c
		goto d
	}
	Bo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	Bp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(aC)+64)) = fq
	ns = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < ns {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = ns + 1
fg:
	Bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Br = m.G9
	Bs = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[209])))
	if Bq != Br {
		goto fh
	}
	Bt = m.Env.PyDict_SetItem(m, c, nt, aC)
	a = m.M
	nu = Bt
fi:
	nv = 0
	if nv <= nu {
		goto fj
	}
	j = nr
	k = aC
	l = e
	n = d
	o = nv
	p = 0
	q = c
	goto b
fh:
	Bu = m.Env.PyObject_SetItem(m, c, nt, aC)
	a = m.M
	nu = Bu
	goto fi
fj:
	nw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nw {
		goto bG
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nx
	if nx != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bG:
	ny = 420
	dx = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[210])))
	Bw = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[70])))
	Bx = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[33])))
	By = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[211])))
	aD = Fn10306(m, dx+871344, Bv, Bw, Bx, By)
	a = m.M
	if aD == 0 {
		C = ny
		D = e
		E = d
		F = c
		goto d
	}
	Bz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	BA = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(aD)+64)) = fr
	nz = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < nz {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = nz + 1
fk:
	BB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BC = m.G9
	BD = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[212])))
	if BB != BC {
		goto fl
	}
	BE = m.Env.PyDict_SetItem(m, c, nA, aD)
	a = m.M
	nB = BE
fm:
	nC = 0
	if nC <= nB {
		goto fn
	}
	j = ny
	k = aD
	l = e
	n = d
	o = nC
	p = 0
	q = c
	goto b
fl:
	BF = m.Env.PyObject_SetItem(m, c, nA, aD)
	a = m.M
	nB = BF
	goto fm
fn:
	nD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nD {
		goto bH
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nE
	if nE != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bH:
	er = 453
	fs = 0
	BG = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[57])))
	a7 = Fn10301(m, BH)
	a = m.M
	if a7 == 0 {
		nF = 0
		j = er
		k = nF
		l = e
		n = d
		o = fs
		p = nF
		q = c
		goto b
	}
	BI = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[213])))
	BJ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(BJ)+72))
	if nH == 0 {
		goto fo
	}
	BK = m.T0[nH].(func(*base.Module, int32, int32) int32)(m, a7, nG)
	a = m.M
	bP = BK
fp:
	if bP != 0 {
		goto fq
	}
	j = er
	k = a7
	l = e
	n = d
	o = fs
	p = 0
	q = c
	goto b
fo:
	BL = m.Env.PyObject_GetAttr(m, a7, nG)
	a = m.M
	bP = BL
	goto fp
fq:
	nI = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < nI {
		goto bI
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = nJ
	if nJ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bI:
	bQ = Fn10308(m, bP)
	a = m.M
	if bQ == 0 {
		j = er
		k = 0
		l = e
		n = d
		o = fs
		p = bP
		q = c
		goto b
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < nK {
		goto bJ
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = nL
	if nL != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bJ:
	BM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BN = m.G9
	BO = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[214])))
	if BM != BN {
		goto fr
	}
	BP = m.Env.PyDict_SetItem(m, c, nM, bQ)
	a = m.M
	nN = BP
fs:
	nO = 0
	if nO <= nN {
		goto ft
	}
	j = er
	k = bQ
	l = e
	n = d
	o = nO
	p = 0
	q = c
	goto b
fr:
	BQ = m.Env.PyObject_SetItem(m, c, nM, bQ)
	a = m.M
	nN = BQ
	goto fs
ft:
	nP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < nP {
		goto bK
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = nQ
	if nQ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bK:
	BR = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[127])))
	bR = Fn10300(m, e, BS, d, c)
	a = m.M
	if bR == 0 {
		b3 = 246
		b4 = 0
		b5 = e
		b6 = d
		b7 = c
		goto k
	}
	BT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	nR = 0
	nS = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[33])))
	BV = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[127])))
	BW = m.Env.PyDict_SetItem(m, BU, BV, bR)
	a = m.M
	if BW < nR {
		qX = bR
		qY = nR
		goto bb
	}
	nT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nT {
		goto bL
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = nU
	if nU != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bL:
	nV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nV {
		goto bM
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nW
	if nW != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bM:
	nX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nX {
		goto bN
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nY
	if nY != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bN:
	nZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nZ {
		goto bO
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n0
	if n0 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bO:
	ft = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[33])))
	BY = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[215])))
	BZ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[216])))
	B0 = m.Env.PyDict_SetItem(m, BX, BY, BZ)
	a = m.M
	if !(0 <= B0) {
		h = 1
		g = b
		i = 465
		goto a
	}
	B1 = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[215])))
	cx = Fn10301(m, B2)
	a = m.M
	if cx == 0 {
		h = 1
		g = b
		i = 466
		goto a
	}
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[217])))
	cy = m.Env.PyNumber_Add(m, cx, B4)
	a = m.M
	if cy == 0 {
		fM = 466
		fN = 0
		fO = cx
		goto C
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < n1 {
		goto bP
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = n2
	if n2 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bP:
	n3 = 0
	n4 = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[33])))
	B6 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[218])))
	B7 = m.Env.PyDict_SetItem(m, B5, B6, cy)
	a = m.M
	if !(n3 <= B7) {
		O = r
		P = b
		Q = 466
		R = n3
		S = cy
		goto f
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < n5 {
		goto bQ
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = n6
	if n6 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bQ:
	B8 = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[55])))
	a8 = Fn10301(m, B9)
	a = m.M
	if a8 == 0 {
		goto bR
	}
	Ca = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[84])))
	Cb = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(Cb)+72))
	if n8 == 0 {
		goto fu
	}
	Cc = m.T0[n8].(func(*base.Module, int32, int32) int32)(m, a8, n7)
	a = m.M
	L = Cc
fv:
	n9 = 0
	if L != 0 {
		goto fw
	}
	ex = 467
	ey = n9
	ez = a8
	goto s
bR:
	h = 1
	g = b
	i = 467
	goto a
fu:
	Cd = m.Env.PyObject_GetAttr(m, a8, n7)
	a = m.M
	L = Cd
	goto fv
fw:
	oa = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < oa {
		goto bS
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ob
	if ob != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bS:
	Ce = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[215])))
	cz = Fn10301(m, Cf)
	a = m.M
	if cz == 0 {
		X = r
		Y = b
		Z = 470
		aa = L
		goto h
	}
	Cg = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[219])))
	cA = m.Env.PyNumber_Add(m, Ch, cz)
	a = m.M
	if cA != 0 {
		goto fx
	}
	qT = 470
	qU = n9
	qV = cz
fy:
	qW = 0
	bo = r
	bp = b
	bq = qT
	br = L
	bs = qW
	bt = qW
	bu = qU
	bv = qV
	goto p
fx:
	oc = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < oc {
		goto bT
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = od
	if od != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bT:
	Ci = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[220])))
	bS = m.Env.PyNumber_Add(m, cA, Cj)
	a = m.M
	if bS == 0 {
		oe = 0
		cU = r
		cV = b
		cW = 470
		cX = L
		cY = oe
		cZ = oe
		c0 = cA
		goto y
	}
	of = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < of {
		goto bU
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = og
	if og != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bU:
	oh = 481
	oi = 0
	Ck = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[218])))
	cB = Fn10301(m, Cl)
	a = m.M
	if cB == 0 {
		oj = 0
		bo = r
		bp = b
		bq = oh
		br = L
		bs = oj
		bt = oi
		bu = oj
		bv = bS
		goto p
	}
	cC = Fn10302(m, bS, cB)
	a = m.M
	if cC == 0 {
		bo = r
		bp = b
		bq = oh
		br = L
		bs = 0
		bt = oi
		bu = cB
		bv = bS
		goto p
	}
	ok = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ok {
		goto bV
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ol
	if ol != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bV:
	om = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < om {
		goto bW
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = on
	if on != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bW:
	Cm = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[221])))
	aq = m.Env.PyNumber_Add(m, cC, Cn)
	a = m.M
	if aq == 0 {
		oo = 0
		bY = 481
		bZ = cC
		b0 = L
		b1 = oo
		b2 = oo
		goto l
	}
	op = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < op {
		goto bX
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = oq
	if oq != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bX:
	Co = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[55])))
	a9 = Fn10301(m, Cp)
	a = m.M
	if a9 != 0 {
		goto fz
	}
	qP = 486
	qQ = L
	qR = aq
fA:
	qS = 0
	cU = r
	cV = b
	cW = qP
	cX = qQ
	cY = qS
	cZ = qS
	c0 = qR
	goto y
fz:
	Cq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[222])))
	Cr = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	os = *(*int32)(unsafe.Add(a, uint32(Cr)+72))
	if os == 0 {
		goto fB
	}
	Cs = m.T0[os].(func(*base.Module, int32, int32) int32)(m, a9, or)
	a = m.M
	aE = Cs
fC:
	if aE != 0 {
		goto fD
	}
	ac = 486
	ad = a9
	ae = L
	af = aq
g:
	bY = ac
	bZ = ad
	b0 = ae
	b1 = 0
	b2 = af
	goto l
fB:
	Ct = m.Env.PyObject_GetAttr(m, a9, or)
	a = m.M
	aE = Ct
	goto fC
bY:
	v = 492
	w = s
	x = t
	y = qN
	z = 0
	A = f
	B = qO
	goto c
fD:
	ot = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ot {
		goto bZ
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ou
	if ou != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bZ:
	Cu = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[55])))
	ba = Fn10301(m, Cv)
	a = m.M
	if ba == 0 {
		qT = 486
		qU = aq
		qV = aE
		goto fy
	}
	Cw = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[223])))
	Cx = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(Cx)+72))
	if ow == 0 {
		goto fE
	}
	Cy = m.T0[ow].(func(*base.Module, int32, int32) int32)(m, ba, ov)
	a = m.M
	bT = Cy
fF:
	if bT != 0 {
		goto fG
	}
	ox = 0
	v = 486
	w = ba
	x = L
	y = ox
	z = ox
	A = aq
	B = aE
	goto c
fE:
	Cz = m.Env.PyObject_GetAttr(m, ba, ov)
	a = m.M
	bT = Cz
	goto fF
fG:
	oy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < oy {
		goto b0
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = oz
	if oz != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
b0:
	dy = Fn10309(m, aE, bT)
	a = m.M
	if dy == 0 {
		bo = r
		bp = b
		bq = 486
		br = L
		bs = 0
		bt = bT
		bu = aq
		bv = aE
		goto p
	}
	oA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < oA {
		goto b1
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = oB
	if oB != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b1:
	oC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < oC {
		goto b2
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = oD
	if oD != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	cD = Fn10303(m, L, b+52, -2147483646)
	a = m.M
	oE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < oE {
		goto b3
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = oF
	if oF != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
b3:
	oG = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < oG {
		goto b4
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = oH
	if oH != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
b4:
	oI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < oI {
		goto b5
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = oJ
	if oJ != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
b5:
	if cD == 0 {
		goto bR
	}
	oK = 0
	oL = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[33])))
	CB = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[224])))
	CC = m.Env.PyDict_SetItem(m, CA, CB, cD)
	a = m.M
	if !(oK <= CC) {
		O = r
		P = b
		Q = 467
		R = oK
		S = cD
		goto f
	}
	oM = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < oM {
		goto b6
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = oN
	if oN != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
b6:
	CD = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CD
	N = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if N == 0 {
		h = 1
		g = b
		i = 492
		goto a
	}
	oO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < oO {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = oO + 1
fH:
	s = Fn10297(m, N)
	a = m.M
	if s == 0 {
		O = r
		P = b
		Q = 492
		R = N
		S = N
		goto f
	}
	oP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < oP {
		goto b7
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = oQ
	if oQ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
b7:
	t = Fn10298(m, s)
	a = m.M
	if t != 0 {
		goto fI
	}
	oS = 0
fJ:
	q8 = 492
	q9 = s
	ra = oS
	rb = N
	rc = 0
	goto S
fK:
	if s == N {
		goto fL
	}
	oT = 0
	CG = m.G1
	CH = m.Env.PyDict_SetItemString(m, f, CG+88616, N)
	a = m.M
	if CH < oT {
		qN = N
		qO = oT
		goto bY
	}
fL:
	oU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < oU {
		goto b8
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = oV
	if oV != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
b8:
	oW = 495
	dz = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[225])))
	CJ = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[70])))
	CK = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[33])))
	CL = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[226])))
	bb = Fn10306(m, dz+871360, CI, CJ, CK, CL)
	a = m.M
	if bb == 0 {
		ac = oW
		ad = s
		ae = t
		af = f
		goto g
	}
	CM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	CN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	CO = m.G9
	CP = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[227])))
	if CN != CO {
		goto fM
	}
	CQ = m.Env.PyDict_SetItem(m, f, oX, bb)
	a = m.M
	oY = CQ
fN:
	oZ = 0
	if oZ <= oY {
		goto fO
	}
	v = oW
	w = s
	x = t
	y = bb
	z = 0
	A = f
	B = oZ
	goto c
fI:
	fu = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[60])))
	CE = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[70])))
	CF = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[228])))
	f = Fn10299(m, t, s, oR, oR, CE, CF)
	a = m.M
	if f != 0 {
		goto fK
	}
	oS = t
	goto fJ
fM:
	CR = m.Env.PyObject_SetItem(m, f, oX, bb)
	a = m.M
	oY = CR
	goto fN
fO:
	o0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < o0 {
		goto b9
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = o1
	if o1 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
b9:
	o2 = 504
	dA = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[229])))
	CT = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[70])))
	CU = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[33])))
	CV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[230])))
	bc = Fn10306(m, dA+871376, CS, CT, CU, CV)
	a = m.M
	if bc == 0 {
		ac = o2
		ad = s
		ae = t
		af = f
		goto g
	}
	CW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	CX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	CY = m.G9
	CZ = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[231])))
	if CX != CY {
		goto fP
	}
	C0 = m.Env.PyDict_SetItem(m, f, o3, bc)
	a = m.M
	o4 = C0
fQ:
	o5 = 0
	if o5 <= o4 {
		goto fR
	}
	v = o2
	w = s
	x = t
	y = bc
	z = 0
	A = f
	B = o5
	goto c
fP:
	C1 = m.Env.PyObject_SetItem(m, f, o3, bc)
	a = m.M
	o4 = C1
	goto fQ
fR:
	o6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < o6 {
		goto ca
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = o7
	if o7 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ca:
	o8 = 513
	dB = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[232])))
	C3 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[70])))
	C4 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[33])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[233])))
	aF = Fn10306(m, dB+871392, C2, C3, C4, C5)
	a = m.M
	if aF == 0 {
		ac = o8
		ad = s
		ae = t
		af = f
		goto g
	}
	C6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	C7 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(aF)+64)) = fv
	o9 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < o9 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = o9 + 1
fS:
	C8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C9 = m.G9
	Da = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[153])))
	if C8 != C9 {
		goto fT
	}
	Db = m.Env.PyDict_SetItem(m, f, pa, aF)
	a = m.M
	pb = Db
fU:
	pc = 0
	if pc <= pb {
		goto fV
	}
	v = o8
	w = s
	x = t
	y = aF
	z = 0
	A = f
	B = pc
	goto c
fT:
	Dc = m.Env.PyObject_SetItem(m, f, pa, aF)
	a = m.M
	pb = Dc
	goto fU
fV:
	pd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < pd {
		goto cb
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = pe
	if pe != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cb:
	pf = 517
	dC = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[234])))
	De = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[70])))
	Df = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[33])))
	Dg = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[235])))
	bd = Fn10306(m, dC+871408, Dd, De, Df, Dg)
	a = m.M
	if bd == 0 {
		ac = pf
		ad = s
		ae = t
		af = f
		goto g
	}
	Dh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	Di = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Dj = m.G9
	Dk = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[236])))
	if Di != Dj {
		goto fW
	}
	Dl = m.Env.PyDict_SetItem(m, f, pg, bd)
	a = m.M
	ph = Dl
fX:
	pi = 0
	if pi <= ph {
		goto fY
	}
	v = pf
	w = s
	x = t
	y = bd
	z = 0
	A = f
	B = pi
	goto c
fW:
	Dm = m.Env.PyObject_SetItem(m, f, pg, bd)
	a = m.M
	ph = Dm
	goto fX
fY:
	pj = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < pj {
		goto cc
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = pk
	if pk != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cc:
	pl = 523
	dD = m.G1
	Dn = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[237])))
	Do = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[70])))
	Dp = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[33])))
	Dq = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[238])))
	be = Fn10306(m, dD+871424, Dn, Do, Dp, Dq)
	a = m.M
	if be == 0 {
		ac = pl
		ad = s
		ae = t
		af = f
		goto g
	}
	Dr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	Ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Dt = m.G9
	Du = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[166])))
	if Ds != Dt {
		goto fZ
	}
	Dv = m.Env.PyDict_SetItem(m, f, pm, be)
	a = m.M
	pn = Dv
f0:
	po = 0
	if po <= pn {
		goto f1
	}
	v = pl
	w = s
	x = t
	y = be
	z = 0
	A = f
	B = po
	goto c
fZ:
	Dw = m.Env.PyObject_SetItem(m, f, pm, be)
	a = m.M
	pn = Dw
	goto f0
f1:
	pp = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < pp {
		goto cd
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = pq
	if pq != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cd:
	pr = 532
	dE = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[239])))
	Dy = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[70])))
	Dz = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[33])))
	DA = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[240])))
	aG = Fn10306(m, dE+871440, Dx, Dy, Dz, DA)
	a = m.M
	if aG == 0 {
		ac = pr
		ad = s
		ae = t
		af = f
		goto g
	}
	DB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	DC = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(aG)+64)) = fw
	ps = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < ps {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = ps + 1
f2:
	DD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	DE = m.G9
	DF = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[199])))
	if DD != DE {
		goto f3
	}
	DG = m.Env.PyDict_SetItem(m, f, pt, aG)
	a = m.M
	pu = DG
f4:
	pv = 0
	if pv <= pu {
		goto f5
	}
	v = pr
	w = s
	x = t
	y = aG
	z = 0
	A = f
	B = pv
	goto c
f3:
	DH = m.Env.PyObject_SetItem(m, f, pt, aG)
	a = m.M
	pu = DH
	goto f4
f5:
	pw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < pw {
		goto ce
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = px
	if px != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ce:
	DI = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[199])))
	py = m.Env.PyObject_GetItem(m, f, DJ)
	a = m.M
	if py != 0 {
		bU = py
		goto cf
	}
	DK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	DL = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[199])))
	pz = Fn10301(m, DL)
	a = m.M
	if pz != 0 {
		bU = pz
		goto cf
	}
	ac = 543
	ad = s
	ae = t
	af = f
	goto g
cf:
	DM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	DN = m.G9
	DO = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[200])))
	if DM != DN {
		goto f6
	}
	DP = m.Env.PyDict_SetItem(m, f, pA, bU)
	a = m.M
	pB = DP
f7:
	pC = 0
	if pC <= pB {
		goto f8
	}
	v = 543
	w = s
	x = t
	y = bU
	z = 0
	A = f
	B = pC
	goto c
f6:
	DQ = m.Env.PyObject_SetItem(m, f, pA, bU)
	a = m.M
	pB = DQ
	goto f7
f8:
	pD = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < pD {
		goto cg
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = pE
	if pE != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cg:
	pF = 545
	dF = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[242])))
	DS = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[70])))
	DT = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[33])))
	DU = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[243])))
	bf = Fn10306(m, dF+871456, DR, DS, DT, DU)
	a = m.M
	if bf == 0 {
		ac = pF
		ad = s
		ae = t
		af = f
		goto g
	}
	DV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	DW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	DX = m.G9
	DY = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[203])))
	if DW != DX {
		goto f9
	}
	DZ = m.Env.PyDict_SetItem(m, f, pG, bf)
	a = m.M
	pH = DZ
ga:
	pI = 0
	if pI <= pH {
		goto gb
	}
	v = pF
	w = s
	x = t
	y = bf
	z = 0
	A = f
	B = pI
	goto c
f9:
	D0 = m.Env.PyObject_SetItem(m, f, pG, bf)
	a = m.M
	pH = D0
	goto ga
gb:
	pJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pJ {
		goto ch
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pK
	if pK != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ch:
	pL = 552
	dG = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[244])))
	D2 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[70])))
	D3 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[33])))
	D4 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[245])))
	aH = Fn10306(m, dG+871472, D1, D2, D3, D4)
	a = m.M
	if aH == 0 {
		ac = pL
		ad = s
		ae = t
		af = f
		goto g
	}
	D5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	D6 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(aH)+64)) = fx
	pM = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < pM {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = pM + 1
gc:
	D7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D8 = m.G9
	D9 = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[209])))
	if D7 != D8 {
		goto gd
	}
	Ea = m.Env.PyDict_SetItem(m, f, pN, aH)
	a = m.M
	pO = Ea
ge:
	pP = 0
	if pP <= pO {
		goto gf
	}
	v = pL
	w = s
	x = t
	y = aH
	z = 0
	A = f
	B = pP
	goto c
gd:
	Eb = m.Env.PyObject_SetItem(m, f, pN, aH)
	a = m.M
	pO = Eb
	goto ge
gf:
	pQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < pQ {
		goto ci
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pR
	if pR != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ci:
	pS = 565
	dH = m.G1
	Ec = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[246])))
	Ed = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[70])))
	Ee = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[33])))
	Ef = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[247])))
	bg = Fn10306(m, dH+871488, Ec, Ed, Ee, Ef)
	a = m.M
	if bg == 0 {
		ac = pS
		ad = s
		ae = t
		af = f
		goto g
	}
	Eg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	Eh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ei = m.G9
	Ej = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[248])))
	if Eh != Ei {
		goto gg
	}
	Ek = m.Env.PyDict_SetItem(m, f, pT, bg)
	a = m.M
	pU = Ek
gh:
	pV = 0
	if pV <= pU {
		goto gi
	}
	v = pS
	w = s
	x = t
	y = bg
	z = 0
	A = f
	B = pV
	goto c
gg:
	El = m.Env.PyObject_SetItem(m, f, pT, bg)
	a = m.M
	pU = El
	goto gh
gi:
	pW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pW {
		goto cj
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = pX
	if pX != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cj:
	es = 579
	dI = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[249])))
	En = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[70])))
	Eo = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[33])))
	Ep = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[250])))
	ab = Fn10306(m, dI+871504, Em, En, Eo, Ep)
	a = m.M
	if ab == 0 {
		ac = es
		ad = s
		ae = t
		af = f
		goto g
	}
	Eq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	fy = 0
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[251])))
	pY = m.Env.PyObject_CallObject(m, Es, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = pY
	if pY == 0 {
		v = es
		w = s
		x = t
		y = ab
		z = 0
		A = f
		B = fy
		goto c
	}
	Et = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[224])))
	pZ = Fn10301(m, Eu)
	a = m.M
	if pZ == 0 {
		v = es
		w = s
		x = t
		y = ab
		z = 0
		A = f
		B = fy
		goto c
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	*(*int32)(unsafe.Add(a, uint32(Ev)+8)) = pZ
	Ew = m.G2
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = Ew + 5826
	Ex = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ey = m.G9
	Ez = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[252])))
	if Ex != Ey {
		goto gj
	}
	EA = m.Env.PyDict_SetItem(m, f, p0, ab)
	a = m.M
	p1 = EA
gk:
	p2 = 0
	if p2 <= p1 {
		goto gl
	}
	v = es
	w = s
	x = t
	y = ab
	z = 0
	A = f
	B = p2
	goto c
gj:
	EB = m.Env.PyObject_SetItem(m, f, p0, ab)
	a = m.M
	p1 = EB
	goto gk
gl:
	p3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < p3 {
		goto ck
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = p4
	if p4 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ck:
	EC = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[60])))
	bV = Fn10300(m, t, ED, s, f)
	a = m.M
	if bV == 0 {
		bY = 492
		bZ = s
		b0 = t
		b1 = 0
		b2 = f
		goto l
	}
	EE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	p5 = 0
	p6 = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[33])))
	EG = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[60])))
	EH = m.Env.PyDict_SetItem(m, EF, EG, bV)
	a = m.M
	if EH < p5 {
		qN = bV
		qO = p5
		goto bY
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < p7 {
		goto cl
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = p8
	if p8 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cl:
	p9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p9 {
		goto cm
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = qa
	if qa != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
cm:
	qb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < qb {
		goto cn
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = qc
	if qc != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cn:
	qd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < qd {
		goto co
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = qe
	if qe != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
co:
	EI = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[60])))
	cE = Fn10301(m, EJ)
	a = m.M
	if cE == 0 {
		h = 1
		g = b
		i = 640
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cE
	qf = 640
	fz = 0
	I = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if I == fz {
		ar = qf
		as = cE
		at = fz
		goto i
	}
	qg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < qg {
		goto cp
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = qh
	if qh != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cp:
	qi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qi {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = qi + 1
gm:
	J = Fn10297(m, I)
	a = m.M
	if J == 0 {
		fA = 0
		v = qf
		w = I
		x = I
		y = fz
		z = fA
		A = fA
		B = fA
		goto c
	}
	qj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qj {
		goto cq
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = qk
	if qk != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cq:
	W = Fn10298(m, J)
	a = m.M
	if W == 0 {
		qP = 640
		qQ = I
		qR = J
		goto fA
	}
	et = 640
	fB = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[61])))
	EK = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[70])))
	EL = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[253])))
	G = Fn10299(m, W, J, ql, ql, EK, EL)
	a = m.M
	if G == 0 {
		ac = et
		ad = W
		ae = I
		af = J
		goto g
	}
	if J == I {
		goto gn
	}
	qm = 0
	EM = m.G1
	EN = m.Env.PyDict_SetItemString(m, G, EM+88616, I)
	a = m.M
	if !(qm <= EN) {
		v = et
		w = W
		x = I
		y = G
		z = 0
		A = J
		B = qm
		goto c
	}
gn:
	qn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qn {
		goto cr
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = qo
	if qo != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cr:
	dJ = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[254])))
	EP = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[70])))
	EQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[33])))
	ER = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[255])))
	bh = Fn10306(m, dJ+871520, EO, EP, EQ, ER)
	a = m.M
	if bh == 0 {
		bY = 647
		bZ = W
		b0 = 0
		b1 = G
		b2 = J
		goto l
	}
	ES = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	ET = *(*int32)(unsafe.Add(a, uint32(G)+4))
	EU = m.G9
	EV = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[227])))
	if ET != EU {
		goto gp
	}
	EW = m.Env.PyDict_SetItem(m, G, qp, bh)
	a = m.M
	qq = EW
gq:
	qr = 0
	if qr <= qq {
		goto gr
	}
	v = 647
	w = W
	x = bh
	y = G
	z = 0
	A = J
	B = qr
	goto c
gp:
	EX = m.Env.PyObject_SetItem(m, G, qp, bh)
	a = m.M
	qq = EX
	goto gq
gr:
	qs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < qs {
		goto cs
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = qt
	if qt != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cs:
	dK = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[256])))
	EZ = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[70])))
	E0 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[33])))
	E1 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[257])))
	bi = Fn10306(m, dK+871536, EY, EZ, E0, E1)
	a = m.M
	if bi == 0 {
		bY = 650
		bZ = W
		b0 = 0
		b1 = G
		b2 = J
		goto l
	}
	E2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	E3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	E4 = m.G9
	E5 = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[231])))
	if E3 != E4 {
		goto gs
	}
	E6 = m.Env.PyDict_SetItem(m, G, qu, bi)
	a = m.M
	qv = E6
gt:
	qw = 0
	if qw <= qv {
		goto gu
	}
	v = 650
	w = W
	x = bi
	y = G
	z = 0
	A = J
	B = qw
	goto c
gs:
	E7 = m.Env.PyObject_SetItem(m, G, qu, bi)
	a = m.M
	qv = E7
	goto gt
gu:
	qx = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < qx {
		goto ct
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = qy
	if qy != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ct:
	E8 = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[61])))
	bW = Fn10300(m, W, E9, J, G)
	a = m.M
	if bW == 0 {
		bY = et
		bZ = W
		b0 = 0
		b1 = G
		b2 = J
		goto l
	}
	Fa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	qz = 0
	qA = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[33])))
	Fc = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[61])))
	Fd = m.Env.PyDict_SetItem(m, Fb, Fc, bW)
	a = m.M
	if !(qz <= Fd) {
		v = et
		w = W
		x = bW
		y = G
		z = 0
		A = J
		B = qz
		goto c
	}
	qB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < qB {
		goto cu
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = qC
	if qC != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cu:
	qD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qD {
		goto cv
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qE
	if qE != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cv:
	qF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < qF {
		goto cw
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = qG
	if qG != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cw:
	qH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < qH {
		goto cx
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = qI
	if qI != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cx:
	cF = m.Env.PyDict_New(m)
	a = m.M
	if cF == 0 {
		goto e
	}
	qJ = 0
	qK = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[33])))
	Ff = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[258])))
	Fg = m.Env.PyDict_SetItem(m, Fe, Ff, cF)
	a = m.M
	if !(qJ <= Fg) {
		cK = 1
		cL = qJ
		cM = cF
		goto m
	}
	qL = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < qL {
		aI = b
		goto j
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = qM
	if qM != 0 {
		aI = b
		goto j
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	aI = b
	goto j
az:
	Fo = m.Env.PyUnicode_Format(m, fD, dL)
	a = m.M
	bX = Fo
	goto dz
dA:
	Fp = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[54])))
	Fr = m.Env.PyDict_SetItem(m, am, Fq, bX)
	a = m.M
	if Fr != 0 {
		cG = 166
		cH = U
		cI = q3
		cJ = bX
		goto o
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < q4 {
		aw = ew
		goto G
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = q5
	if q5 != 0 {
		aw = ew
		goto G
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	aw = ew
	goto G
cC:
	FA = m.Env.PyErr_Occurred(m)
	a = m.M
	if FA != 0 {
		aI = g
		goto j
	}
	FB = m.G1
	FC = m.G3
	FD = *(*int32)(unsafe.Add(a, uint32(FC)))
	m.Env.PyErr_SetString(m, FD, FB+26521)
	a = m.M
	aI = g
	goto j
cE:
	r3 = 0
	goto cF
}
func Fn12199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, vP, b, vQ, vR, vS, vT, jP, jQ, jR, jS, cP, vU, vV, aM, jT int32
	var vW, vX, fO, fP, jU, jV, jW, jX, cQ, jY, jZ, vY, vZ, v0, cR, v1 int32
	var j0, j1, j2, fQ, bX, j3, j4, fR, j5, j6, j7, j8, j9, ka, v2, v3 int32
	var v4, v5, v6, fS, v7, v8, A, fT, v9, kb, kc, wa, wb, wc, wd, we int32
	var wf, wg, wh, wi, wj, wk, dQ, kd, wl, dR, fU, ke, p, fV, dS, cS int32
	var wm, kf, kg, kh, ki, dT, wn, kj, kk, wo, fW, kl, fX, wp, dU, ab int32
	var fY, dV, br, ap, dW, km, kn, wq, dX, ko, dY, dZ, d0, wr, kp, ws int32
	var kq, wt, kr, wu, fZ, f0, f1, f2, ks, wv, kt, ku, ww, kv, E, kw int32
	var kx, ky, wx, wy, wz, wA, wB, kz, wC, wD, aq, f3, f4, f5, wE, kA int32
	var wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, cT, f6, kB, kC int32
	var f7, f8, kD, wR, wS, kE, kF, wT, wU, wV, kG, kH, kI, kJ, kK, kL int32
	var kM, kN, kO, f9, kP, kQ, wW, kR, kS, bY, kT, kU, wX, ga, wY, cU int32
	var kV, kW, wZ, w0, w1, kX, ac, w2, kY, d1, w3, w4, w5, kZ, bZ, w6 int32
	var w7, k0, k1, k2, w8, w9, gb, gc, k3, k4, k5, k6, k7, k8, cV, xa int32
	var xb, xc, d2, k9, la, gd, lb, lc, ld, le, lf, lg, d3, ge, lh, li int32
	var lj, xd, lk, xe, ll, xf, xg, B, lm, ln, xh, xi, b0, gf, lo, xj int32
	var lp, lq, xk, xl, xm, xn, xo, xp, xq, xr, lr, ls, xs, b1, cW, d int32
	var lt, lu, lv, lw, xt, cX, lx, xu, ly, xv, xw, c, d4, lz, lA, gg int32
	var lB, lC, gh, lD, aN, xx, cY, lE, xy, xz, xA, gi, gj, lF, lG, xB int32
	var xC, lH, lI, gk, lJ, lK, d5, bs, xD, gl, aO, xE, lL, cZ, lM, d6 int32
	var lN, xF, ar, aP, aQ, lO, xG, gm, xH, d7, lP, lQ, xI, xJ, xK, lR int32
	var xL, xM, lS, xN, lT, xO, xP, xQ, xR, xS, d8, bt, xT, xU, gn, c0 int32
	var lU, lV, gp, gq, gr, lW, lX, d9, aR, ea, xV, xW, xX, lY, lZ, gs int32
	var l2, l3, gt, l4, l5, eb, xY, l6, xZ, l7, x0, x1, gu, gv, l8, l9 int32
	var gw, h, ma, mb, mc, md, me, mf, mg, mh, x2, x3, x4, mi, gx, mj int32
	var mk, ml, mm, ec, mn, mo, mp, ed, mq, mr, ee, ef, gy, ms, eg, mt int32
	var mu, x5, gz, x6, c1, mv, mw, x7, x8, x9, mx, my, mz, ya, mA, gA int32
	var yb, yc, yd, ye, yf, yg, aS, yh, yi, b2, mB, mC, mD, mE, yj, yk int32
	var yl, ym, gB, gC, mF, mG, yn, gD, yo, gE, mH, yp, yq, yr, ys, gF int32
	var gG, gH, mI, mJ, mK, yt, yu, c2, mL, eh, mM, yv, mN, yw, yx, yy int32
	var mO, ei, mP, mQ, gI, mR, mS, yz, yA, mT, mU, mV, mW, yB, yC, yD int32
	var yE, ej, ek, yF, gJ, yG, mX, yH, yI, yJ, yK, gK, gL, gM, mY, mZ int32
	var m0, yL, yM, c3, m1, el, m2, yN, m3, yO, yP, yQ, m4, em, m5, m6 int32
	var gN, m7, m8, e, gO, m9, C, yR, na, nb, yS, c4, gP, nc, gQ, nd int32
	var ne, nf, ng, c5, nh, gR, gS, gT, yT, yU, gU, ni, yV, yW, yX, yY int32
	var gV, nj, yZ, y0, y1, c6, nk, en, c7, bu, nl, nm, gW, y2, y3, nn int32
	var gX, c8, y4, y5, y6, no, gY, np, nq, nr, y7, c9, y8, y9, za, gZ int32
	var eo, g0, ns, zb, zc, nt, zd, ze, nu, nv, nw, nx, ny, nz, g1, nA int32
	var nB, nC, g2, nD, nE, g3, ep, zf, zg, da, g4, zh, zi, g5, g6, nF int32
	var nG, g7, g8, g9, nH, nI, eq, er, zj, zk, zl, zm, nJ, ha, nK, nL int32
	var nM, nN, es, hb, nO, nP, zn, nQ, zo, hc, nR, b3, zp, hd, zq, zr int32
	var nS, zs, nT, zt, zu, he, zv, zw, nU, zx, nV, zy, zz, zA, zB, nW int32
	var et, nX, nY, eu, hf, nZ, n0, n1, n2, zC, hg, zD, zE, hh, zF, hi int32
	var n3, n4, hj, zG, hk, zH, zI, db, hl, o, hm, aT, hn, n5, n6, n7 int32
	var n8, n9, oa, ob, zJ, zK, zL, zM, ad, oc, zN, zO, zP, zQ, od, oe int32
	var zR, ev, of, og, oh, oi, zS, zT, ho, zU, oj, zV, zW, zX, zY, bv int32
	var ew, hp, zZ, z0, aU, z1, z2, hq, dc, ok, ol, hr, hs, om, on, bw int32
	var ex, ey, z3, z4, z5, oo, op, oq, or, ez, ht, os, ot, ou, z6, ov int32
	var z7, ow, z8, dd, z9, hu, ox, oy, de, f, g, oz, Aa, Ab, Ac, oA int32
	var oB, oC, oD, hv, oE, oF, eA, Ad, oG, hw, oH, hx, oI, hy, oJ, oK int32
	var eB, Ae, Af, Ag, oL, hz, oM, oN, b4, q, aV, Ah, Ai, Aj, Ak, oO int32
	var oP, Al, eC, oQ, oR, oS, eD, Am, An, D, oT, oU, Ao, Ap, Aq, Ar int32
	var oV, oW, oX, eE, As, oY, At, Au, oZ, Av, o0, Aw, Ax, eF, Ay, o1 int32
	var Az, o2, AA, hA, o3, o4, hB, o5, o6, o7, AB, hC, o8, AC, AD, ae int32
	var df, AE, AF, as, hD, AG, AH, o9, AI, pa, AJ, AK, hE, AL, AM, aW int32
	var AN, pb, pc, pd, AO, eG, pe, pf, AP, AQ, hF, eH, pg, ph, pi, pj int32
	var pk, dg, pl, AR, AS, AT, AU, hG, pm, pn, po, pp, hH, pq, eI, AV int32
	var b5, hI, pr, ps, hJ, aX, pt, AW, AX, AY, AZ, A0, pu, pv, A1, A2 int32
	var eJ, pw, px, py, hK, A3, hL, pz, A4, A5, af, eK, A6, A7, pA, b6 int32
	var A8, A9, pB, Ba, Bb, Bc, Bd, hM, Be, hN, Bf, Bg, b7, hO, pC, pD int32
	var hP, hQ, hR, pE, pF, dh, eL, eM, Bh, Bi, Bj, hS, pG, pH, pI, hT int32
	var pJ, pK, pL, pM, Bk, b8, hU, pN, pO, aY, pP, Bl, Bm, Bn, Bo, Bp int32
	var pQ, pR, Bq, Br, eN, pS, pT, pU, eO, Bs, hV, pV, Bt, Bu, ag, eP int32
	var Bv, Bw, pW, b9, Bx, By, pX, Bz, BA, BB, BC, bx, BD, hW, BE, BF int32
	var hX, hY, pY, pZ, hZ, h0, h1, p0, p1, eQ, eR, BG, BH, BI, BJ, p2 int32
	var p3, h2, p4, p5, h3, p6, BK, ca, h4, p7, p8, p9, qa, BL, di, BM int32
	var BN, eS, qb, BO, dj, qc, BP, BQ, ah, at, au, BR, F, G, H, I int32
	var J, qd, BS, h5, qe, BT, BU, aZ, qf, BV, BW, av, BX, qg, BY, BZ int32
	var B0, B1, h6, h7, B2, B3, h8, h9, qh, qi, qj, qk, ql, qm, dk, B4 int32
	var B5, B6, B7, ia, qn, qo, qp, qq, qr, qs, eT, ib, qt, qu, i, a0 int32
	var qv, B8, B9, Ca, Cb, qw, qx, Cc, eU, qy, qz, qA, ic, Cd, Ce, Y int32
	var qB, qC, Cf, Cg, Ch, Ci, qD, qE, qF, K, Cj, qG, Ck, qH, Cl, Cm int32
	var id, qI, Cn, Co, cb, Cp, Cq, qJ, qK, ie, Cr, qL, Cs, Ct, Cu, Cv int32
	var ig, ih, Cw, Cx, ii, dl, qM, qN, ij, ik, il, qO, qP, eV, dm, eW int32
	var Cy, Cz, CA, im, qQ, qR, qS, in, qT, qU, qV, qW, eX, io, qX, qY int32
	var CB, ip, iq, qZ, eY, ir, CC, q0, is, q1, q2, q3, it, q4, q5, iu int32
	var a1, CD, CE, q6, q7, CF, iv, q8, CG, CH, by, iw, CI, CJ, q9, CK int32
	var ra, CL, rb, CM, CN, bz, ix, CO, CP, iy, rc, rd, a2, re, rf, cc int32
	var rg, rh, iz, CQ, CR, iA, iB, ri, rj, iC, iD, iE, rk, rl, eZ, e0 int32
	var CS, CT, CU, CV, rm, rn, iF, ro, rp, rq, rr, rs, e1, iG, rt, ru int32
	var rv, cd, ce, cf, dn, CW, iH, rw, CX, CY, cg, e2, CZ, C0, C1, e3 int32
	var rx, iI, C2, iJ, iK, ry, rz, rA, C3, iL, do, iM, a3, iN, ch, iO int32
	var rB, rC, C4, C5, bA, rD, rE, rF, rG, rH, rI, rJ, C6, C7, C8, C9 int32
	var dp, Da, Db, Dc, rK, rL, iP, rM, rN, rO, rP, rQ, iQ, rR, rS, rT int32
	var rU, rV, Dd, iR, ai, a4, rW, De, Df, Dg, iS, rX, rY, rZ, Dh, Di int32
	var iT, r0, r1, iU, r2, r3, ci, r4, r5, r6, iV, dq, Dj, Dk, Dl, Dm int32
	var Dn, Do, iW, r7, r8, r9, iX, Dp, iY, iZ, sa, sb, sc, Dq, i0, cj int32
	var i1, sd, i2, a5, i3, Dr, Ds, aw, se, sf, sg, ck, Dt, Du, Dv, sh int32
	var Dw, Dx, si, sj, sk, e4, i4, sl, sm, sn, so, Dy, i5, cl, i6, sp int32
	var Dz, DA, DB, i7, sq, sr, ss, st, DC, DD, DE, j, k, l, DF, cm int32
	var DG, DH, DI, DJ, DK, DL, su, cn, sv, e5, DM, DN, Z, DO, e6, DP int32
	var DQ, DR, sw, ax, DS, e7, DT, DU, DV, sx, a6, DW, DX, sy, DY, DZ int32
	var sz, sA, sB, sC, sD, dr, sE, sF, sG, sH, D0, D1, i8, i9, sI, sJ int32
	var sK, sL, sM, ja, sN, ds, D2, sO, sP, sQ, sR, sS, jb, D3, jc, sT int32
	var sU, jd, sV, e8, e9, fa, fb, a7, D4, sW, sX, D5, D6, D7, D8, D9 int32
	var Ea, co, sY, Eb, Ec, Ed, sZ, s0, s1, s2, je, s3, fc, fd, fe, ff int32
	var s4, fg, bB, bC, bD, s5, fh, fi, ay, az, aA, aB, aC, n, aa, Ee int32
	var Ef, Eg, Eh, s6, Ei, s7, jf, s8, jg, jh, s9, ta, ji, tb, Ej, dt int32
	var tc, jj, jk, td, Ek, te, jl, cp, El, Em, En, fj, jm, tf, jn, tg int32
	var Eo, th, jo, ti, Ep, tj, du, jp, Eq, fk, tk, tl, cq, fl, fm, Er int32
	var Es, fn, tm, tn, to, tp, tq, tr, jq, ts, jr, tt, Et, dv, tu, Eu int32
	var js, Ev, dw, tv, tw, Ew, Ex, Ey, tx, jt, fo, L, Ez, fp, fq, EA int32
	var EB, EC, ty, aj, ED, fr, EE, EF, EG, tz, a8, EH, EI, tA, EJ, EK int32
	var tB, tC, tD, tE, tF, dx, tG, tH, tI, tJ, EL, EM, fs, ju, tK, tL int32
	var tM, tN, cr, dy, tO, tP, dz, tQ, tR, tS, tT, tU, tV, dA, dB, EN int32
	var tW, tX, ft, tY, tZ, aD, aE, aF, dC, bE, t0, t1, t2, t3, t4, t5 int32
	var t6, t7, aG, EO, EP, t8, t9, ua, jv, ub, dD, uc, jw, ud, cs, ct int32
	var jx, ue, uf, ug, fu, uh, ui, uj, uk, ul, um, cu, fv, fw, EQ, ER int32
	var fx, un, uo, up, uq, ur, us, cv, ES, ET, EU, bF, bG, fy, bH, ut int32
	var fz, uu, uv, uw, ux, dE, uy, uz, fA, uA, EV, EW, uB, EX, EY, uC int32
	var uD, uE, jy, uF, uG, fB, fC, jz, EZ, E0, a9, E1, E2, aH, jA, jB int32
	var uH, uI, uJ, uK, dF, uL, uM, E3, E4, E5, uN, uO, uP, uQ, fD, jC int32
	var uR, uS, uT, bI, bJ, bK, jD, fE, fF, uU, uV, uW, ba, uX, uY, bb int32
	var cw, cx, uZ, ak, al, am, an, u0, cy, cz, cA, cB, cC, cD, u1, r int32
	var s, t, u, v, w, x, y, jE, jF, jG, jH, jI, jJ, jK, jL, jM int32
	var jN, N, O, P, Q, R, S, T, U, V, W, X, u2, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, fG, fH, fI, fJ, bp, u3 int32
	var u4, u5, u6, u7, u8, u9, bq, bL, bM, bN, bO, bP, bQ, bR, aI, bS int32
	var bT, bU, bV, bW, va, vb, aJ, ao, aK, aL, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, fK, vc, vd, ve, vf, fL, vg, vh, fM, vi, vj int32
	var fN, vk, vl, vm, vn, vo, vp, vq, dG, dH, dI, dJ, dK, vr, dL, dM int32
	var dN, dO, dP, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE int32
	var vF, vG, vH, vI, vJ, vK, vL int32
	var E6, E7, vM, vN, E8, E9, vO, jO int64
	var Fa float64
	_, _, _, _, _ = v6, wo, wB, Es, ER
	z = 0
	vP = m.G0
	b = vP - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	vQ = m.G26
	if l1 == vQ {
		goto aT
	}
	vR = m.G14
	if l1 == vR {
		goto aT
	}
	vS = m.G5
	if l1 != vS {
		goto dI
	}
aT:
	vT = m.G26
	jR = base.B2i32(l1 == vT)
dJ:
	if jR != 0 {
		goto dK
	}
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jS
	cP = 1663
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[259])))
	aM = Fn11794(m, vV)
	a = m.M
	if aM != 0 {
		goto dL
	}
	jT = 0
	ak = jT
	al = cP
	am = jS
	an = jT
e:
	u0 = 0
	cy = ak
	cz = al
	cA = am
	cB = an
	cC = u0
	cD = u0
n:
	u1 = 0
	r = cy
	s = cz
	t = cA
	u = cB
	v = u1
	w = cC
	x = cD
	y = u1
b:
	jE = b
	jF = r
	jG = s
	jH = t
	jI = u
	jJ = v
	jK = w
	jL = x
	jM = y
	jN = 0
aU:
	N = jE
	O = jF
	P = jG
	Q = jH
	R = jI
	S = jJ
	T = jK
	U = jL
	V = jM
	W = jN
	X = 0
d:
	u2 = 0
	bc = N
	bd = O
	be = P
	bf = Q
	bg = R
	bh = S
	bi = T
	bj = U
	bk = u2
	bl = u2
	bm = V
	bn = W
	bo = X
h:
	ao = bc
	aK = 0
	aL = bd
	cE = be
	cF = bf
	cG = bg
	cH = bh
	cI = bi
	cJ = bj
	cK = bk
	cL = bl
	cM = bm
	cN = bn
	cO = bo
o:
	fK = *(*int32)(unsafe.Add(a, uint32(ao)+108))
	if fK == 0 {
		goto L
	}
	vc = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < vc {
		goto L
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = vd
	if vd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
L:
	if aK == 0 {
		goto M
	}
	ve = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ve {
		goto M
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = vf
	if vf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
M:
	fL = *(*int32)(unsafe.Add(a, uint32(ao)+104))
	if fL == 0 {
		goto N
	}
	vg = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < vg {
		goto N
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = vh
	if vh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
N:
	fM = *(*int32)(unsafe.Add(a, uint32(ao)+76))
	if fM == 0 {
		goto O
	}
	vi = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < vi {
		goto O
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = vj
	if vj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
O:
	fN = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	if fN == 0 {
		goto P
	}
	vk = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < vk {
		goto P
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = vl
	if vl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
P:
	vm = m.G1
	Fn11799(m, vm+58519, cE, vm+1278)
	a = m.M
	vn = 0
	if aL == vn {
		goto Q
	}
	vo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < vo {
		goto Q
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = vp
	if vp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
Q:
	vq = ao
	dG = cK
	dH = cF
	dI = cG
	dJ = cH
	dK = cI
	vr = vn
	dL = cJ
	dM = cL
	dN = cM
	dO = cN
	dP = cO
dM:
	if dH == 0 {
		goto R
	}
	vs = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < vs {
		goto R
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = vt
	if vt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
R:
	if dI == 0 {
		goto S
	}
	vu = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < vu {
		goto S
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = vv
	if vv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
S:
	if dK == 0 {
		goto T
	}
	vw = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < vw {
		goto T
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = vx
	if vx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
T:
	if dL == 0 {
		goto U
	}
	vy = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < vy {
		goto U
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = vz
	if vz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
U:
	if dN == 0 {
		goto V
	}
	vA = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < vA {
		goto V
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = vB
	if vB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
V:
	if dJ == 0 {
		goto W
	}
	vC = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < vC {
		goto W
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = vD
	if vD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
W:
	if dO == 0 {
		goto X
	}
	vE = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < vE {
		goto X
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = vF
	if vF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
X:
	if dP == 0 {
		goto Y
	}
	vG = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < vG {
		goto Y
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = vH
	if vH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
Y:
	if dM == 0 {
		goto Z
	}
	vI = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < vI {
		goto Z
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = vJ
	if vJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
Z:
	if dG == 0 {
		goto aa
	}
	vK = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < vK {
		goto aa
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = vL
	if vL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
aa:
	m.G0 = vq + 112
	return vr
aV:
	aJ = 0
	ao = b
	aK = p
	aL = l1
	cE = fS
	cF = aJ
	cG = aJ
	cH = aJ
	cI = aJ
	cJ = aJ
	cK = fR
	cL = aJ
	cM = aJ
	cN = aJ
	cO = aJ
	goto o
i:
	va = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < va {
		goto aW
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = vb
	if vb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aW:
	ao = b
	aK = bM
	aL = bL
	cE = bN
	cF = bO
	cG = bP
	cH = bQ
	cI = bR
	cJ = bS
	cK = fR
	cL = bT
	cM = bU
	cN = bV
	cO = bW
	goto o
aX:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(u8))) = bq
	bL = u3
	bM = u4
	bN = u5
	bO = u6
	bP = u7
	bQ = bq
	bR = bq
	aI = u9
	bS = bq
	bT = bq
	bU = bq
	bV = bq
	bW = bq
	goto i
u:
	bp = 0
	bL = l1
	bM = fG
	bN = fH
	bO = bp
	bP = bp
	bQ = bp
	bR = bp
	aI = fI
	bS = bp
	bT = fJ
	bU = bp
	bV = bp
	bW = bp
	goto i
m:
	uZ = 0
	ak = cw
	al = cx
	am = uZ
	an = uZ
	goto e
dI:
	jP = 0
	jQ = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if jP <= jQ {
		jR = jQ
		goto dJ
	}
	cw = jP
	cx = 1662
	goto m
aY:
	cw = bY
	cx = 1668
	goto m
aZ:
	bb = 0
	bL = bY
	bM = uX
	bN = uY
	bO = bb
	bP = bb
	bQ = bb
	bR = bb
	aI = ac
	bS = bb
	bT = kY
	bU = bb
	bV = bb
	bW = bb
	goto i
a0:
	uX = 0
	uY = 1669
	goto aZ
a1:
	ba = 0
	bc = b
	bd = uU
	be = uV
	bf = uW
	bg = ba
	bh = ba
	bi = ba
	bj = ba
	bk = fR
	bl = ba
	bm = ba
	bn = ba
	bo = ba
	goto h
v:
	uU = fE
	uV = fF
	uW = 0
	goto a1
ab:
	fE = 0
	fF = jD
	goto v
j:
	cy = 0
	cz = bI
	cA = d
	cB = c
	cC = bJ
	cD = bK
	goto n
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fC
	E3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E3
	E4 = Fn11792(m, dF, uL, uM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E4
	E5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11758(m, E5)
	a = m.M
	uN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = uN
	uO = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < uO {
		goto a3
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = uP
	if uP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
a3:
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uQ == 0 {
		bI = jz
		bJ = fC
		bK = uN
		goto j
	}
	fD = 0
	Fn11833(m, uQ, fD, fD, fD)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	uR = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < uR {
		goto a4
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = uS
	if uS != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
a4:
	uT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = uT
	cy = fD
	cz = jz
	cA = d
	cB = c
	cC = fC
	cD = uT
	goto n
dN:
	jA = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	uH = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < uH {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(jA))) = uH + 1
dO:
	uI = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < uI {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(jB))) = uI + 1
dP:
	uJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < uJ {
		goto a5
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = uK
	if uK != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a5:
	dF = jB
	uL = b + 28
	uM = 2
	goto a2
a6:
	aH = 0
	bL = aH
	bM = aH
	bN = 1680
	bO = d
	bP = c
	bQ = aH
	bR = aH
	aI = aN
	bS = aH
	bT = aH
	bU = aH
	bV = aH
	bW = aH
	goto i
a7:
	uA = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EV
	EW = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = EW
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fA
	uB = *(*int32)(unsafe.Add(a, uint32(fA)+16))
	EX = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	EY = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	uC = Fn12029(m, b+80, 4, EX+EY+28, uB<<25>>31+int32(uint32(uB)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = uC
	if uC == 0 {
		goto a6
	}
	uD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < uD {
		goto a8
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = uE
	if uE != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a8:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	uF = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < uF {
		goto a9
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = uG
	if uG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
a9:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fB
	jz = 1681
	EZ = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[259])))
	a9 = Fn11794(m, E0)
	a = m.M
	if a9 == fB {
		bI = jz
		bJ = fC
		bK = fB
		goto j
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	E2 = m.G32
	if E1 == E2 {
		goto dN
	}
	dF = a9
	uL = b + 32
	uM = -2147483647
	goto a2
w:
	ut = *(*int32)(unsafe.Add(a, uint32(bs)+92))
	fz = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = fy
	if fz == 0 {
		goto ac
	}
	uu = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < uu {
		goto ac
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = uv
	if uv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
ac:
	if bH == 0 {
		goto ad
	}
	uw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < uw {
		goto ad
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ux
	if ux != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ad:
	dE = 0
	if bF == dE {
		ak = dE
		al = bG
		am = d
		an = c
		goto e
	}
	uy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < uy {
		ak = dE
		al = bG
		am = d
		an = c
		goto e
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = uz
	if uz != 0 {
		ak = dE
		al = bG
		am = d
		an = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	ak = dE
	al = bG
	am = d
	an = c
	goto e
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == n {
		fk = 1
		goto af
	}
	Ee = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	Ef = *(*int32)(unsafe.Add(a, uint32(Ee)+84))
	if -1 < Ef {
		goto ag
	}
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if Eg&64 == 0 {
		goto ag
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(Eh)+84))
	if -1 < s6 {
		goto ba
	}
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if Ei&64 == 0 {
		goto ba
	}
	s7 = 1
	if aa == n {
		dt = s7
		goto p
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aa)+172))
	if jf == 0 {
		goto dQ
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(jf)+8))
	if 1 <= s8 {
		goto dR
	}
	tc = 0
dS:
	fk = tc
af:
	tk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < tk {
		goto bb
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = tl
	if tl != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bb:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fm == 0 {
		goto bc
	}
	Er = *(*int32)(unsafe.Add(a, uint32(fm)+20))
	if Er == cq {
		goto bc
	}
	Es = m.Env.PyException_SetTraceback(m, fm, cq)
	a = m.M
bc:
	fn = *(*int32)(unsafe.Add(a, uint32(bs)+88))
	*(*int32)(unsafe.Add(a, uint32(bs)+88)) = fm
	if fn == 0 {
		goto ah
	}
	tm = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < tm {
		goto ah
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = tn
	if tn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ah:
	if fl == 0 {
		goto ai
	}
	to = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < to {
		goto ai
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = tp
	if tp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
ai:
	if cq == 0 {
		goto aj
	}
	tq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < tq {
		goto aj
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = tr
	if tr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aj:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jq
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jq
	if fk != 0 {
		goto dT
	}
	bF = ar
	bG = 1686
	fy = aP
	bH = aQ
	goto w
f:
	cy = ay
	cz = az
	cA = aA
	cB = aB
	cC = 0
	cD = aC
	goto n
dK:
	fR = 0
	j5 = m.Env.PyObject_Size(m, l1)
	a = m.M
	if j5 != -1 {
		goto dU
	}
	jD = 1664
	goto ab
dL:
	vW = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	vX = m.G32
	if vW == vX {
		goto dV
	}
	cQ = aM
	jY = b + 84
	jZ = -2147483647
dW:
	vY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vY
	vZ = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v0
	cR = Fn11792(m, cQ, jY, jZ)
	a = m.M
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11758(m, v1)
	a = m.M
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < j1 {
		goto bd
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = j2
	if j2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bd:
	if cR != 0 {
		goto dX
	}
	fQ = 0
	ay = fQ
	az = cP
	aA = fQ
	aB = fQ
	aC = j0
	goto f
dV:
	fO = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	jU = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < jU {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = jU + 1
dY:
	jV = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < jV {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = jV + 1
dZ:
	jW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jW {
		goto be
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jX
	if jX != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
be:
	cQ = fP
	jY = b + 80
	jZ = 2
	goto dW
dX:
	bX = 0
	Fn11833(m, cR, bX, bX, bX)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < j3 {
		cw = bX
		cx = cP
		goto m
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = j4
	if j4 != 0 {
		cw = bX
		cx = cP
		goto m
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	cw = bX
	cx = cP
	goto m
dU:
	if j5 < 46 {
		goto d0
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j6 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j6 + 1
d1:
	j7 = m.Env.PyObject_Size(m, l1)
	a = m.M
	if j7 != -1 {
		goto d2
	}
	fE = l1
	fF = 1666
	goto v
d0:
	xd = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[263])))
	xe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(xe)+72))
	if ll == 0 {
		goto d3
	}
	xf = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, l0, lk)
	a = m.M
	B = xf
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	lm = 1674
	if B == 0 {
		jD = lm
		goto ab
	}
	ln = *(*int32)(unsafe.Add(a, uint32(B)+4))
	xh = m.G27
	xi = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[264])))
	if ln != xh {
		goto d5
	}
	gf = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if gf&1 == 0 {
		goto d6
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < lo {
		cW = B
		d = b0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = lo + 1
	xj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cW = xj
	d = b0
bf:
	lt = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < lt {
		goto bg
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lu
	if lu != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	lv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < lv {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = lv + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	lw = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xt
	cX = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cX
	if cX == 0 {
		goto d8
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lx {
		ly = cX
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = lx + 1
	xu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ly = xu
d9:
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[267])))
	c = m.Env.PyObject_VectorcallMethod(m, xw, b+80, int32(-2147483646), ly)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d4 == 0 {
		goto ak
	}
	lz = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < lz {
		goto ak
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = lA
	if lA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lB = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < lB {
		goto bh
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = lC
	if lC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if c != 0 {
		goto ea
	}
d8:
	uU = 0
	uV = 1675
	uW = d
	goto a1
d2:
	if 101 <= j7 {
		goto eb
	}
	bY = l1
ec:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kT
	kU = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[268])))
	ga = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[259])))
	wY = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, wX, ga, wY)
	a = m.M
	if cU == kT {
		goto ed
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < kV {
		ac = cU
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = kV + 1
	ac = cU
bi:
	w2 = m.G1
	kY = 0
	d1 = m.Env.PyObject_Repr(m, bY)
	a = m.M
	if d1 == kY {
		goto a0
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[269])))
	w4 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	w5 = m.G33
	if w4 == w5 {
		bZ = d1
		goto ee
	}
	kZ = Fn11986(m, d1, w3)
	a = m.M
	if kZ == 0 {
		goto a0
	}
	bZ = kZ
ee:
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[270])))
	k0 = m.Env.PyUnicode_Concat(m, w7, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k0
	if k0 != 0 {
		goto ef
	}
	uX = bZ
	uY = 1668
	goto aZ
eb:
	j8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+56))
	if j9 == 0 {
		goto eg
	}
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	if ka != 0 {
		goto eh
	}
eg:
	v2 = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v2
	v3 = m.G1
	v4 = m.G16
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	v6 = m.Env.PyErr_Format(m, v5, v3+71579, b)
	a = m.M
	fE = l1
	fF = 1667
	goto v
eh:
	fS = 1667
	v7 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[271])))
	A = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, l1, v8)
	a = m.M
	if A == 0 {
		fE = l1
		fF = fS
		goto v
	}
	fT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	v9 = m.G33
	if fT != v9 {
		goto ei
	}
	kb = *(*int32)(unsafe.Add(a, uint32(A)))
	if kb <= 1073741823 {
		goto ej
	}
	p = A
al:
	fV = m.Env.PyObject_Size(m, l1)
	a = m.M
	if fV == -1 {
		goto aV
	}
	dS = fV + -90
	cS = b + 95
ek:
	wm = m.G1
	kf = 100
	kg = base.I32_div_s(dS, kf)
	kh = dS - kg*kf
	ki = kh >> 31
	dT = kh ^ ki - ki
	wn = int32(*(*uint16)(unsafe.Add(a, uint32(wm+676016+dT<<1))))
	*(*uint16)(unsafe.Add(a, uint32(cS+-3))) = uint16(wn)
	kj = cS + -2
	if 198 < uint32(dS+99) {
		dS = kg
		cS = kj
		goto ek
	}
	kk = cS + -3
	wo = base.B2i32(uint32(dT) < 10)
	if uint32(dT) < 10 {
		goto el
	}
	fW = kk
em:
	kl = b + 94 - fW
	if 89 < fV {
		dU = fW
		ab = kl
		goto en
	}
	if uint32(dT) < 10 {
		goto eo
	}
	fX = cS + -4
ep:
	wp = 45
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(wp)
	dU = fX
	ab = kl + 1
en:
	if ab == 1 {
		goto eq
	}
	fY = 0
	if fY < ab {
		goto er
	}
	dV = fY
es:
	br = m.Env.PyUnicode_New(m, dV, int32(127))
	a = m.M
	if br != 0 {
		goto et
	}
	ap = 0
	ao = b
	aK = p
	aL = l1
	cE = fS
	cF = fY
	cG = ap
	cH = ap
	cI = ap
	cJ = ap
	cK = ap
	cL = ap
	cM = ap
	cN = ap
	cO = ap
	goto o
bj:
	if 1073741823 < fU {
		p = dR
		goto al
	}
	ke = fU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ke
	if ke != 0 {
		p = dR
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = dR
	goto al
ei:
	wa = m.G27
	if fT != wa {
		goto eu
	}
	wb = m.G27
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+44))
	wd = m.T0[wc].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	dQ = wd
bk:
	if dQ != 0 {
		goto ev
	}
	kd = 0
	fG = kd
	fH = 1667
	fI = A
	fJ = kd
	goto u
ej:
	kc = kb + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = kc
	dR = A
	fU = kc
	goto bj
eu:
	we = m.G25
	if fT == we {
		wf = m.G25
		wg = *(*int32)(unsafe.Add(a, uint32(wf)+44))
		wh = m.T0[wg].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		dQ = wh
		goto bk
	}
	wi = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[269])))
	wk = m.Env.PyObject_Format(m, A, wj)
	a = m.M
	dQ = wk
	goto bk
ev:
	wl = *(*int32)(unsafe.Add(a, uint32(A)))
	dR = dQ
	fU = wl
	goto bj
el:
	fW = kj
	goto em
eo:
	fX = kk
	goto ep
x:
	kw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+56))
	if kx == 0 {
		goto ew
	}
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+4))
	if ky != 0 {
		goto ex
	}
ew:
	wx = *(*int32)(unsafe.Add(a, uint32(kw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = wx
	wy = m.G1
	wz = m.G16
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	wB = m.Env.PyErr_Format(m, wA, wy+71579, b+16)
	a = m.M
	kz = 0
	u3 = l1
	u4 = p
	u5 = 1667
	u6 = kz
	u7 = kz
	u8 = b + 108
	u9 = E
	goto aX
eq:
	ww = int32(*(*int8)(unsafe.Add(a, uint32(dU))))
	kv = m.Env.PyUnicode_FromOrdinal(m, ww)
	a = m.M
	if kv == 0 {
		goto aV
	}
	E = kv
	goto x
et:
	dW = dV - ab
	km = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if km&32 == 0 {
		goto ey
	}
	if km&64 != 0 {
		goto ez
	}
	kn = 28
eA:
	dX = br + kn
eB:
	if dW < 1 {
		goto bl
	}
	if dW == 0 {
		goto bl
	}
	base.MemoryFill(m, dX, int32(32), dW)
bl:
	if ab < 1 {
		E = br
		goto x
	}
	ko = ab & 3
	if uint32(ab) < 4 {
		f0 = 0
		goto eC
	}
	dY = 0
eD:
	dZ = dX + dW + dY
	d0 = dU + dY
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(wr)
	kp = 1
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(d0+kp))))
	*(*uint8)(unsafe.Add(a, uint32(dZ+kp))) = uint8(ws)
	kq = 2
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(d0+kq))))
	*(*uint8)(unsafe.Add(a, uint32(dZ+kq))) = uint8(wt)
	kr = 3
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(d0+kr))))
	*(*uint8)(unsafe.Add(a, uint32(dZ+kr))) = uint8(wu)
	fZ = dY + 4
	if ab&2147483644 != fZ {
		dY = fZ
		goto eD
	}
	if ko == 0 {
		E = br
		goto x
	}
	f0 = fZ
eC:
	f1 = dU + f0
	f2 = dX + (f0 + dV - ab)
	ks = ko
eE:
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	*(*uint8)(unsafe.Add(a, uint32(f2))) = uint8(wv)
	kt = 1
	ku = ks + -1
	if ku != 0 {
		f1 = f1 + kt
		f2 = f2 + kt
		ks = ku
		goto eE
	}
	E = br
	goto x
er:
	dV = ab
	goto es
ey:
	wq = *(*int32)(unsafe.Add(a, uint32(br)+28))
	dX = wq
	goto eB
ez:
	kn = 20
	goto eA
ex:
	wC = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[272])))
	aq = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, l1, wD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	f3 = 0
	f4 = 1667
	if aq == f3 {
		fG = p
		fH = f4
		fI = E
		fJ = f3
		goto u
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	wE = m.G33
	if f5 != wE {
		goto eF
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if kA < 1073741824 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
eH:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kB = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < kB {
		goto bm
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = kC
	if kC != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
bm:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f7
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f8
	kD = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wR
	wS = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wS
	kE = *(*int32)(unsafe.Add(a, uint32(f7)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	kF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	wT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	wU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	wV = *(*int32)(unsafe.Add(a, uint32(f7)+8))
	kG = 25
	kH = 31
	kI = 2
	kJ = 7
	kK = Fn12029(m, b+80, 5, wT+wU+wV+15, kE<<(uint(kG)%32)>>(uint(kH)%32)+int32(uint32(kE)>>(uint(kI)%32))&kJ|(kF<<(uint(kG)%32)>>(uint(kH)%32)+int32(uint32(kF)>>(uint(kI)%32))&kJ))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kK
	if kK == f8 {
		fG = p
		fH = f4
		fI = E
		fJ = f8
		goto u
	}
	kL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kL {
		goto bn
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kM
	if kM != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bn:
	kN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kN {
		goto bo
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kO
	if kO != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bo:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kP = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < kP {
		goto bp
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = kQ
	if kQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	wW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kR {
		goto bq
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = kS
	if kS != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bY = wW
	goto ec
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cT
	if cT == 0 {
		fG = p
		fH = f4
		fI = E
		fJ = f3
		goto u
	}
	goto eH
eF:
	wG = m.G27
	if f5 != wG {
		goto eI
	}
	wH = m.G27
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+44))
	wJ = m.T0[wI].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	cT = wJ
	goto y
eG:
	*(*int32)(unsafe.Add(a, uint32(aq))) = kA + 1
	wF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cT = wF
	goto y
eI:
	wK = m.G25
	if f5 == wK {
		wL = m.G25
		wM = *(*int32)(unsafe.Add(a, uint32(wL)+44))
		wN = m.T0[wM].(func(*base.Module, int32) int32)(m, aq)
		a = m.M
		cT = wN
		goto y
	}
	wO = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[269])))
	wQ = m.Env.PyObject_Format(m, aq, wP)
	a = m.M
	cT = wQ
	goto y
ed:
	kW = m.Env.PyErr_Occurred(m)
	a = m.M
	if kW == 0 {
		goto eJ
	}
	wZ = m.G20
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w1 = m.Env.PyErr_GivenExceptionMatches(m, kW, w0)
	a = m.M
	if w1 == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eJ:
	kX = Fn11806(m, ga)
	a = m.M
	if kX == 0 {
		goto aY
	}
	ac = kX
	goto bi
ef:
	k1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < k1 {
		goto br
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = k2
	if k2 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
br:
	w8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	w9 = m.G32
	if w8 == w9 {
		goto eK
	}
	k7 = b + 32
	k8 = -2147483647
	cV = ac
eL:
	xa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = xa
	xb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = xb
	xc = Fn11792(m, cV, k7, k8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = xc
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d2 == 0 {
		goto am
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < k9 {
		goto am
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = la
	if la != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lb = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < lb {
		goto bs
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = lc
	if lc != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ld = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ld {
		goto bt
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = le
	if le != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bt:
	lf = 1668
	lg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if lg == 0 {
		cw = bY
		cx = lf
		goto m
	}
	d3 = 0
	Fn11833(m, lg, d3, d3, d3)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lh = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < lh {
		goto bu
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = li
	if li != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
bu:
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lj
	ak = bY
	al = lf
	am = d3
	an = lj
	goto e
eK:
	gb = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	k3 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < k3 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = k3 + 1
eM:
	k4 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < k4 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = k4 + 1
eN:
	k5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < k5 {
		goto bv
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = k6
	if k6 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bv:
	k7 = b + 28
	k8 = 2
	cV = gc
	goto eL
d3:
	xg = m.Env.PyObject_GetAttr(m, l0, lk)
	a = m.M
	B = xg
	goto d4
q:
	if b1 == 0 {
		jD = lm
		goto ab
	}
	cW = B
	d = b1
	goto bf
eO:
	lr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if lp != 0 {
		goto eP
	}
	ls = lr
eQ:
	xs = m.Env.PyLong_FromLong(m, ls+1)
	a = m.M
	b1 = xs
	goto q
d5:
	xp = m.G25
	if ln != xp {
		goto eR
	}
	Fa = *(*float64)(unsafe.Add(a, uint32(B)+8))
	xq = m.Env.PyFloat_FromDouble(m, base.F64_add(Fa, float64(1)))
	a = m.M
	b1 = xq
	goto q
d6:
	lp = gf & 2
	lq = int32(uint32(gf) >> 3)
	if lq == 1 {
		goto eO
	}
	if lq != 2 {
		goto eS
	}
	E6 = int64(*(*uint32)(unsafe.Add(a, uint32(B)+16)))
	E7 = int64(*(*uint32)(unsafe.Add(a, uint32(B)+12)))
	vM = E6<<30 | E7
	if lp != 0 {
		goto eT
	}
	vN = vM
eU:
	xk = m.Env.PyLong_FromLongLong(m, vN+1)
	a = m.M
	b1 = xk
	goto q
eS:
	xl = m.G27
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+48))
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	xo = m.T0[xn].(func(*base.Module, int32, int32) int32)(m, B, b0)
	a = m.M
	b1 = xo
	goto q
eT:
	vN = 0 - vM
	goto eU
eR:
	xr = m.Env.PyNumber_Add(m, B, b0)
	a = m.M
	b1 = xr
	goto q
eP:
	ls = 0 - lr
	goto eQ
ea:
	gh = 0
	lD = m.Env.PyObject_Size(m, c)
	a = m.M
	if lD == -1 {
		ak = gh
		al = 1679
		am = d
		an = c
		goto e
	}
	if 2 < lD {
		goto eV
	}
	aN = m.Env.PyUnicode_FromOrdinal(m, int32(51))
	a = m.M
	if aN != 0 {
		goto eW
	}
	ak = gh
	al = 1680
	am = d
	an = c
	goto e
eV:
	gj = Fn12081(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gj
	lF = 1684
	if gj == 0 {
		ak = gh
		al = lF
		am = d
		an = c
		goto e
	}
	lG = 0
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[275])))
	lH = m.Env.PySequence_Contains(m, gj, xC)
	a = m.M
	if lG <= lH {
		goto eX
	}
	lI = 0
	cy = lI
	cz = lF
	cA = d
	cB = c
	cC = lG
	cD = lI
	goto n
eW:
	xx = m.G1
	cY = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if cY == 0 {
		lE = 0
		u3 = lE
		u4 = lE
		u5 = 1680
		u6 = d
		u7 = c
		u8 = b + 76
		u9 = aN
		goto aX
	}
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[269])))
	xz = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	xA = m.G33
	if xz == xA {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
		fA = cY
		goto a7
	}
	gi = Fn11986(m, cY, xy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gi
	if gi != 0 {
		fA = gi
		goto a7
	}
	goto a6
eX:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lJ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < lJ {
		goto bw
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = lK
	if lK != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
bw:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d5
	if lH != 1 {
		e = d5
		goto bx
	}
	bs = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	xD = *(*int32)(unsafe.Add(a, uint32(bs)+92))
	gl = xD
eY:
	aO = *(*int32)(unsafe.Add(a, uint32(gl)))
	if aO == 0 {
		goto eZ
	}
	xE = m.G5
	if aO != xE {
		goto e0
	}
eZ:
	lL = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	if lL != 0 {
		gl = lL
		goto eY
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	ar = cZ
	aP = cZ
	aQ = cZ
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	lO = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[268])))
	gm = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[276])))
	xH = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	d7 = m.Env.X_PyDict_GetItem_KnownHash(m, xG, gm, xH)
	a = m.M
	if d7 == 0 {
		goto e2
	}
	lP = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < lP {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = lP + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d7
e4:
	xL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xM = m.G11
	if xL != xM {
		goto e5
	}
	lS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	xN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if lS <= xN>>1 {
		goto e6
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = lT
	xO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xP = *(*int32)(unsafe.Add(a, uint32(xO+lT<<2)))
	d8 = xP
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d8
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d8 == 0 {
		goto e7
	}
	xT = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	xU = m.G32
	if xT == xU {
		goto e8
	}
	d9 = b + 84
	aR = 0
	ea = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	xV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xV
	xW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	xX = Fn11792(m, xW, d9, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = xX
	if aR == 0 {
		goto ao
	}
	lY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lY {
		goto ao
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lZ
	if lZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ao:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l2 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < l2 {
		goto bz
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = l3
	if l3 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l4 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < l4 {
		goto bA
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = l5
	if l5 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eb != 0 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
z:
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mp
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ed == mp {
		goto ap
	}
	mq = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < mq {
		goto ap
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = mr
	if mr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
ap:
	ee = *(*int32)(unsafe.Add(a, uint32(bs)+88))
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+88)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ee
	if ee == ef {
		goto aq
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gy
	ms = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < ms {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = ms + 1
fa:
	eg = *(*int32)(unsafe.Add(a, uint32(ee)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eg
	if eg == 0 {
		goto aq
	}
	mt = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < mt {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = mt + 1
aq:
	mu = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[268])))
	gz = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[259])))
	x6 = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	c1 = m.Env.X_PyDict_GetItem_KnownHash(m, x5, gz, x6)
	a = m.M
	if c1 == 0 {
		goto fb
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < mv {
		n = c1
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = mv + 1
	n = c1
	goto ae
bB:
	ay = 0
	az = 1689
	aA = d
	aB = c
	aC = h
	goto f
A:
	ay = 0
	az = fh
	aA = d
	aB = c
	aC = fi
	goto f
bx:
	gO = 1695
	m9 = m.Env.PyObject_Size(m, c)
	a = m.M
	if m9 == -1 {
		ay = d5
		az = gO
		aA = d
		aB = c
		aC = e
		goto f
	}
	C = m.Env.PyLong_FromSsize_t(m, m9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	if C == 0 {
		ay = d5
		az = gO
		aA = d
		aB = c
		aC = e
		goto f
	}
	yR = m.G5
	if C == yR {
		goto bC
	}
	na = 1
	if C == d {
		c7 = na
		bu = C
		goto B
	}
	nb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	yS = m.G27
	if nb != yS {
		goto fc
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c4 != gP {
		goto fd
	}
	c5 = int32(uint32(c4) >> 3)
fe:
	if c5 == 0 {
		c7 = na
		bu = C
		goto B
	}
	if c5 == 1 {
		goto ff
	}
	nh = c5<<2 + 8
	gR = c5
	gS = C + nh
	gT = d + nh
fg:
	yT = *(*int32)(unsafe.Add(a, uint32(gS)))
	yU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = yT - yU
	if uint32(gR) < 2 {
		c6 = gU
		goto bD
	}
	ni = -4
	if gU == 0 {
		gR = gR + -1
		gS = gS + ni
		gT = gT + ni
		goto fg
	}
	c6 = gU
bD:
	if c6 != 0 {
		goto fh
	}
	c7 = 1
	bu = C
B:
	nl = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < nl {
		goto bE
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = nm
	if nm != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bE:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gW
	if c7 != 0 {
		goto fi
	}
	y2 = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[264])))
	nn = 0
	gX = Fn11797(m, d, y3, nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gX
	c8 = 1696
	if gX == nn {
		ay = gW
		az = c8
		aA = d
		aB = c
		aC = e
		goto f
	}
	y4 = m.G1
	y5 = Fn12112(m, gX)
	a = m.M
	y6 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[277])))
	no = Fn11986(m, y5, y6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = no
	if no == 0 {
		ay = gW
		az = c8
		aA = d
		aB = c
		aC = e
		goto f
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	np = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < np {
		goto bF
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = nq
	if nq != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
bF:
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nr
	y7 = m.G1
	c9 = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if c9 != 0 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ay = nr
	az = c8
	aA = d
	aB = c
	aC = e
	goto f
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	lM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lM {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = lM + 1
fk:
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d6
	lN = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < lN {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = lN + 1
fl:
	xF = m.Env.PyException_GetTraceback(m, aO)
	a = m.M
	ar = xF
	aP = aO
	aQ = d6
	goto e1
bG:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mF = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < mF {
		goto bH
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = mG
	if mG != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	yn = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[278])))
	yo = m.G5
	gE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if gD == yo {
		goto fm
	}
	mH = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	yp = *(*int32)(unsafe.Add(a, uint32(mH)+84))
	yq = m.G33
	if mH == yq {
		goto bI
	}
	if yp&268435456 == 0 {
		goto bI
	}
fm:
	yr = m.Env.PyNumber_Remainder(m, gD, gE)
	a = m.M
	gF = yr
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gF
	gG = 1689
	if gF == 0 {
		fh = gG
		fi = h
		goto A
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mI = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < mI {
		goto bJ
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = mJ
	if mJ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
bJ:
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mK
	yt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yu = m.G11
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if yt != yu {
		goto fo
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mL <= eh {
		goto bK
	}
	if eh <= mL>>1 {
		goto bK
	}
	mM = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < mM {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = mM + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eh + 1
	yv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(yv+eh<<2))) = c2
C:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mR = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < mR {
		goto bL
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = mS
	if mS != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	yz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yA = m.G27
	if yz != yA {
		goto fq
	}
	mT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if mT&1 == 0 {
		goto fr
	}
	mU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mU {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = mU + 1
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	ek = h
ft:
	yF = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[278])))
	yG = m.G5
	if gJ == yG {
		goto fu
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	yH = *(*int32)(unsafe.Add(a, uint32(mX)+84))
	yI = m.G33
	if mX == yI {
		goto bM
	}
	if yH&268435456 == 0 {
		goto bM
	}
fu:
	yJ = m.Env.PyNumber_Remainder(m, gJ, ek)
	a = m.M
	gK = yJ
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gK
	gL = 1690
	if gK == 0 {
		fh = gL
		fi = h
		goto A
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mY = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < mY {
		goto bN
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = mZ
	if mZ != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
bN:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = m0
	yL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yM = m.G11
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if yL != yM {
		goto fw
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	el = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if m1 <= el {
		goto bO
	}
	if el <= m1>>1 {
		goto bO
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < m2 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = m2 + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = el + 1
	yN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(yN+el<<2))) = c3
D:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m7 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < m7 {
		goto bP
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = m8
	if m8 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e = h
	goto bx
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gB
	if gB == 0 {
		goto bB
	}
	goto bG
fy:
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[279])))
	ym = m.Env.PyNumber_And(m, aS, yl)
	a = m.M
	gB = ym
	goto bQ
bR:
	mB = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if mB&1 == 0 {
		goto fz
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < mC {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = mC + 1
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	goto bG
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	if aS == 0 {
		goto bB
	}
	yh = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	yi = m.G27
	if yh != yi {
		goto fy
	}
	b2 = aS
	goto bR
fB:
	yg = m.Env.PyLong_FromLong(m, int32(uint32(gA)>>16))
	a = m.M
	aS = yg
	goto E
fC:
	yc = m.G27
	yd = *(*int32)(unsafe.Add(a, uint32(yc)+48))
	ye = *(*int32)(unsafe.Add(a, uint32(yd)+48))
	yf = m.T0[ye].(func(*base.Module, int32, int32) int32)(m, h, mi)
	a = m.M
	aS = yf
	goto E
ar:
	yb = m.Env.PyNumber_Rshift(m, h, mi)
	a = m.M
	aS = yb
	goto E
fD:
	my = gx & 2
	mz = int32(uint32(gx) >> 3)
	if mz == 1 {
		goto fE
	}
	if mz != 2 {
		goto fC
	}
	E8 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	E9 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	vO = E8<<30 | E9
	if my != 0 {
		goto fF
	}
	jO = vO
fG:
	if jO < 0 {
		goto ar
	}
	ya = m.Env.PyLong_FromLongLong(m, int64(uint64(jO)>>16))
	a = m.M
	aS = ya
	goto E
k:
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mm
	ec = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ec == mm {
		goto z
	}
	mn = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < mn {
		goto z
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = mo
	if mo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	goto z
e2:
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ == 0 {
		goto fH
	}
	xI = m.G20
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	xK = m.Env.PyErr_GivenExceptionMatches(m, lQ, xJ)
	a = m.M
	if xK == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fH:
	lR = Fn11806(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lR
	if lR == 0 {
		goto k
	}
	goto e4
e5:
	xS = Fn12200(m, c)
	a = m.M
	d8 = xS
	goto by
e6:
	xQ = m.G1
	xR = Fn12053(m, xQ+1026212, c)
	a = m.M
	d8 = xR
	goto by
e7:
	if bt == 0 {
		goto k
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mk {
		goto k
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ml
	if ml != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto k
e8:
	gn = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < lU {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = lU + 1
fI:
	lV = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < lV {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = lV + 1
fJ:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gn
	gq = 2
	gr = b + 80
	lW = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < lW {
		d9 = gr
		aR = c0
		ea = gq
		goto an
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = lX
	if lX != 0 {
		d9 = gr
		aR = c0
		ea = gq
		goto an
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
	d9 = gr
	aR = c0
	ea = gq
	goto an
e9:
	xY = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[280])))
	xZ = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(xZ)+72))
	if l7 == 0 {
		goto fK
	}
	x0 = m.T0[l7].(func(*base.Module, int32, int32) int32)(m, eb, l6)
	a = m.M
	gu = x0
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gu
	if gu == 0 {
		goto k
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l8 = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < l8 {
		goto bS
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = l9
	if l9 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
bS:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gw
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gw
	if aQ == gw {
		goto as
	}
	ma = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ma {
		goto as
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mb
	if mb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
as:
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mc
	if aP == mc {
		goto at
	}
	md = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < md {
		goto at
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = me
	if me != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
at:
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mf
	if ar == mf {
		goto au
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mg {
		goto au
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mh
	if mh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	x2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x3 = m.G27
	x4 = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[281])))
	if x2 != x3 {
		goto ar
	}
	gx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gx&1 == 0 {
		goto fD
	}
	mj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mj {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = mj + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	b2 = h
	goto bR
fK:
	x1 = m.Env.PyObject_GetAttr(m, eb, l6)
	a = m.M
	gu = x1
	goto fL
fb:
	mw = m.Env.PyErr_Occurred(m)
	a = m.M
	if mw == 0 {
		goto bT
	}
	x7 = m.G20
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = m.Env.PyErr_GivenExceptionMatches(m, mw, x8)
	a = m.M
	if x9 != 0 {
		goto fN
	}
	bF = ar
	bG = 1687
	fy = aP
	bH = aQ
	goto w
bT:
	mx = Fn11806(m, gz)
	a = m.M
	if mx != 0 {
		n = mx
		goto ae
	}
	bF = ar
	bG = 1687
	fy = aP
	bH = aQ
	goto w
fN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bT
fE:
	mA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if my != 0 {
		goto fO
	}
	gA = mA
fP:
	if 0 <= gA {
		goto fB
	}
	goto ar
fF:
	jO = 0 - vO
	goto fG
fO:
	gA = 0 - mA
	goto fP
fz:
	mD = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if mB&2 == 0 {
		mE = mD
		goto fQ
	}
	mE = 1073741824 - mD
fQ:
	yj = m.Env.PyLong_FromLong(m, mE&65535)
	a = m.M
	gB = yj
	goto bQ
bI:
	ys = m.Env.PyUnicode_Format(m, gD, gE)
	a = m.M
	gF = ys
	goto fn
fo:
	yx = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	mO = 0
	ei = m.Env.PyObject_VectorcallMethod(m, yy, b+80, int32(-2147483646), mO)
	a = m.M
	if ei == mO {
		bI = gG
		bJ = mK
		bK = h
		goto j
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < mP {
		goto C
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = mQ
	if mQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	goto C
bK:
	mN = 0
	yw = m.Env.PyList_Append(m, c, c2)
	a = m.M
	if yw < mN {
		bI = gG
		bJ = mN
		bK = h
		goto j
	}
	goto C
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ej
	if ej != 0 {
		ek = ej
		goto ft
	}
	ay = 0
	az = 1690
	aA = d
	aB = c
	aC = h
	goto f
fq:
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[279])))
	yE = m.Env.PyNumber_And(m, h, yD)
	a = m.M
	ej = yE
	goto bU
fr:
	mV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if mT&2 == 0 {
		mW = mV
		goto fR
	}
	mW = 1073741824 - mV
fR:
	yB = m.Env.PyLong_FromLong(m, mW&65535)
	a = m.M
	ej = yB
	goto bU
bM:
	yK = m.Env.PyUnicode_Format(m, gJ, ek)
	a = m.M
	gK = yK
	goto fv
fw:
	yP = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	m4 = 0
	em = m.Env.PyObject_VectorcallMethod(m, yQ, b+80, int32(-2147483646), m4)
	a = m.M
	if em == m4 {
		bI = gL
		bJ = m0
		bK = h
		goto j
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < m5 {
		goto D
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = m6
	if m6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	goto D
bO:
	m3 = 0
	yO = m.Env.PyList_Append(m, c, c3)
	a = m.M
	if yO < m3 {
		bI = gL
		bJ = m3
		bK = h
		goto j
	}
	goto D
F:
	c7 = base.B2i32(en < 1)
	bu = C
	goto B
ff:
	y0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	y1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c6 = y0 - y1
	goto bD
bV:
	nj = 0
	if gV < nj {
		bI = gO
		bJ = nj
		bK = e
		goto j
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c7 = base.B2i32(gV == 0)
	bu = yZ
	goto B
bC:
	yX = m.Env.PyObject_RichCompare(m, C, d, int32(4))
	a = m.M
	yY = Fn12014(m, yX)
	a = m.M
	gV = yY
	goto bV
fc:
	yV = m.G25
	if nb != yV {
		goto bC
	}
	yW = Fn12034(m, C, d)
	a = m.M
	gV = yW
	goto bV
fd:
	nc = 3
	gQ = c4 & nc
	nd = gP & nc
	if !(uint32(gQ) <= uint32(nd)) {
		en = -1
		goto F
	}
	if !(uint32(nd) <= uint32(gQ)) {
		en = 1
		goto F
	}
	ne = 3
	nf = int32(uint32(c4) >> (uint(ne) % 32))
	ng = (nf - int32(uint32(gP)>>(uint(ne)%32))) * (1 - gQ)
	if ng != 0 {
		en = ng
		goto F
	}
	c5 = nf
	goto fe
fh:
	if c4&2 != 0 {
		goto fS
	}
	nk = c6
fT:
	en = nk
	goto F
fS:
	nk = 0 - c6
	goto fT
l:
	s5 = 0
	r = s5
	s = bB
	t = d
	u = c
	v = s5
	w = bC
	x = e
	y = bD
	goto b
fi:
	zn = m.G5
	nQ = *(*int32)(unsafe.Add(a, uint32(zn)))
	if 1073741823 < nQ {
		goto fU
	}
	zo = m.G5
	*(*int32)(unsafe.Add(a, uint32(zo))) = nQ + 1
fU:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hc
	nR = m.Env.PyObject_Size(m, c)
	a = m.M
	b3 = 1702
	zp = m.G5
	if nR == -1 {
		bB = b3
		bC = hc
		bD = zp
		goto l
	}
	hd = m.Env.PyLong_FromSsize_t(m, nR+-1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hd
	zq = m.G5
	if hd == 0 {
		bB = b3
		bC = hc
		bD = zq
		goto l
	}
	zr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = zr
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hd
	nS = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zs
	nT = b + 84
	zt = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[283])))
	zu = m.G41
	he = *(*int32)(unsafe.Add(a, uint32(zu)+4))
	if zt != he {
		goto fV
	}
	nU = 24
fW:
	zx = m.G41
	nV = *(*int32)(unsafe.Add(a, uint32(zx+nU)))
	if nV == 0 {
		goto bW
	}
	zy = m.G41
	zz = m.T0[nV].(func(*base.Module, int32, int32, int32, int32) int32)(m, zy, nT, -2147483646, 0)
	a = m.M
	nW = zz
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nW
	et = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if et == 0 {
		goto av
	}
	nX = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < nX {
		goto av
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = nY
	if nY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
av:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eu
	hf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nZ = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < nZ {
		goto bX
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = n0
	if n0 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
bX:
	n1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	zC = m.G5
	if n2 == n1 {
		bB = b3
		bC = eu
		bD = zC
		goto l
	}
	hg = m.Env.PyObject_GetIter(m, n2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hg
	zD = m.G5
	if hg == 0 {
		bB = b3
		bC = eu
		bD = zD
		goto l
	}
	zE = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(zE)+112))
	zF = m.G5
	if hh == 0 {
		bB = b3
		bC = eu
		bD = zF
		goto l
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n3 = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < n3 {
		goto bY
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = n4
	if n4 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
bY:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hj
	zG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hk = m.T0[hh].(func(*base.Module, int32) int32)(m, zG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hk
	zH = m.G5
	if hk == hj {
		f = hj
		g = zH
		goto bZ
	}
	zI = m.G5
	hl = 0
	hm = hk
	hn = zI
	db = hl
	o = hm
	aT = hn
fY:
	if db == 0 {
		goto aw
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < n5 {
		goto aw
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = n6
	if n6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aw:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+52))
	oa = *(*int32)(unsafe.Add(a, uint32(n8)+56))
	if oa == n7 {
		goto b0
	}
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+4))
	if ob == 0 {
		goto b0
	}
	zJ = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, c, o)
	a = m.M
	ad = zJ
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	oc = 0
	if ad != 0 {
		goto fZ
	}
	ox = oc
	oy = 0
f0:
	de = 0
	ao = b
	aK = de
	aL = ox
	cE = 1703
	cF = d
	cG = c
	cH = o
	cI = oy
	cJ = e
	cK = de
	cL = de
	cM = aT
	cN = de
	cO = de
	goto o
fj:
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[269])))
	y9 = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	za = m.G33
	if y9 != za {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c9
	eo = c9
f2:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g0
	ns = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = zb
	zc = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = zc
	nt = *(*int32)(unsafe.Add(a, uint32(g0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eo
	zd = *(*int32)(unsafe.Add(a, uint32(g0)+8))
	ze = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	nv = 25
	nw = 31
	nx = 2
	ny = 7
	nz = Fn12029(m, b+80, 4, zd+ze+29, nu<<(uint(nv)%32)>>(uint(nw)%32)+int32(uint32(nu)>>(uint(nx)%32))&ny|(nt<<(uint(nv)%32)>>(uint(nw)%32)+int32(uint32(nt)>>(uint(nx)%32))&ny))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nz
	if nz == 0 {
		fh = c8
		fi = e
		goto A
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nA = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < nA {
		goto b2
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = nB
	if nB != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
b2:
	nC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nC
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nD = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < nD {
		goto b3
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = nE
	if nE != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
b3:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g3
	ep = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g3
	zf = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[259])))
	da = Fn11794(m, zg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = da
	g4 = 1697
	if da == g3 {
		bB = g4
		bC = ep
		bD = nC
		goto l
	}
	zh = *(*int32)(unsafe.Add(a, uint32(da)+4))
	zi = m.G32
	if zh == zi {
		goto f3
	}
	eq = b + 32
	er = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ep
	zj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = zj
	zk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	zl = Fn11792(m, zk, eq, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = zl
	zm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11758(m, zm)
	a = m.M
	nJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nJ
	ha = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nK = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < nK {
		goto b4
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = nL
	if nL != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
b4:
	nM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if nN == nM {
		bB = g4
		bC = ep
		bD = nJ
		goto l
	}
	es = 0
	Fn11833(m, nN, es, es, es)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nO = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < nO {
		goto b5
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = nP
	if nP != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cy = es
	cz = g4
	cA = d
	cB = c
	cC = ep
	cD = e
	goto n
f1:
	gZ = Fn11986(m, c9, y8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gZ
	if gZ == 0 {
		fh = c8
		fi = e
		goto A
	}
	eo = gZ
	goto f2
f3:
	g5 = *(*int32)(unsafe.Add(a, uint32(da)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(da)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < nF {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = nF + 1
f4:
	nG = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < nG {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = nG + 1
f5:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g6
	g8 = 2
	g9 = b + 28
	nH = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < nH {
		eq = g9
		er = g8
		goto ax
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = nI
	if nI != 0 {
		eq = g9
		er = g8
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
	eq = g9
	er = g8
	goto ax
bW:
	zA = m.G41
	zB = m.Env.PyObject_VectorcallDict(m, zA, nT, int32(-2147483646), int32(0))
	a = m.M
	nW = zB
	goto fX
fV:
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(he)+85)))
	if zv&8 == 0 {
		goto bW
	}
	zw = *(*int32)(unsafe.Add(a, uint32(he)+28))
	nU = zw
	goto fW
G:
	jE = b
	jF = 0
	jG = 1715
	jH = d
	jI = c
	jJ = f
	jK = fg
	jL = e
	jM = g
	jN = g
	goto aU
b6:
	N = b
	O = 0
	P = 1716
	Q = d
	R = c
	S = f
	T = s4
	U = e
	V = g
	W = g
	X = q
	goto d
H:
	N = b
	O = 0
	P = fc
	Q = d
	R = c
	S = f
	T = fd
	U = e
	V = g
	W = fe
	X = ff
	goto d
ay:
	s3 = 0
	bc = b
	bd = s3
	be = qK
	bf = d
	bg = c
	bh = f
	bi = cb
	bj = e
	bk = s3
	bl = je
	bm = g
	bn = i
	bo = Y
	goto h
b7:
	s2 = 0
	ao = b
	aK = iw
	aL = s2
	cE = 1729
	cF = d
	cG = c
	cH = f
	cI = by
	cJ = e
	cK = s2
	cL = a1
	cM = g
	cN = i
	cO = K
	goto o
b8:
	bL = 0
	bM = s0
	bN = 1729
	bO = d
	bP = c
	bQ = f
	bR = by
	aI = s1
	bS = e
	bT = a1
	bU = g
	bV = i
	bW = K
	goto i
I:
	dn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11992(m, dn, b+64, b+68, b+72)
	a = m.M
	CW = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[286])))
	rw = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < rw {
		cg = iH
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = rw + 1
	CX = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[286])))
	cg = CY
f6:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e2
	CZ = m.G41
	C0 = Fn11792(m, CZ, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C0
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11758(m, C1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	e3 = 1750
	rx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if rx == e2 {
		j = e3
		k = f
		l = cg
		goto a
	}
	iI = m.Env.PyObject_GetIter(m, rx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iI
	if iI == 0 {
		j = e3
		k = f
		l = cg
		goto a
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(C2)+112))
	if iJ == 0 {
		j = e3
		k = f
		l = cg
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ry = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < ry {
		goto b9
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = rz
	if rz != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
b9:
	rA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = rA
	C3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iL = m.T0[iJ].(func(*base.Module, int32) int32)(m, C3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iL
	if iL == rA {
		ai = f
		a4 = cg
		goto ca
	}
	iM = f
	iN = iL
	iO = cg
	do = iM
	a3 = iN
	ch = iO
f7:
	if do == 0 {
		goto az
	}
	rB = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < rB {
		goto az
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = rC
	if rC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	C4 = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[281])))
	bA = Fn12201(m, ch, C5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	if bA != 0 {
		goto f8
	}
	j = 1751
	k = a3
	l = ch
a:
	DF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11758(m, DF)
	a = m.M
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cm
	DG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11758(m, DG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cm
	Fn11758(m, cm)
	a = m.M
	DH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11758(m, DH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cm
	DI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11758(m, DI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	DJ = m.G34
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)))
	DL = Fn11999(m, dn, DK)
	a = m.M
	if DL == cm {
		sY = j
		goto f9
	}
	su = m.G1
	Fn11799(m, su+58519, j, su+1278)
	a = m.M
	Fn11998(m, dn, b+108, b+60, b+76)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	sv = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < sv {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = sv + 1
ga:
	e5 = 0
	DM = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[259])))
	Z = Fn11794(m, DN)
	a = m.M
	if Z == e5 {
		e8 = e5
		e9 = e5
		fa = e5
		goto aA
	}
	DO = m.G1
	e6 = m.Env.PyObject_Str(m, cn)
	a = m.M
	if e6 == 0 {
		goto cb
	}
	DP = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[269])))
	DQ = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	DR = m.G33
	if DQ == DR {
		ax = e6
		goto gb
	}
	sw = Fn11986(m, e6, DP)
	a = m.M
	if sw == 0 {
		goto cb
	}
	ax = sw
gb:
	DS = m.G1
	e7 = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if e7 == 0 {
		goto cc
	}
	DT = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[269])))
	DU = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	DV = m.G33
	if DU == DV {
		a6 = e7
		goto gc
	}
	sx = Fn11986(m, e7, DT)
	a = m.M
	if sx == 0 {
		goto cc
	}
	a6 = sx
gc:
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = DX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	sy = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	DY = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	DZ = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	sz = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	sA = 25
	sB = 31
	sC = 2
	sD = 7
	dr = Fn12029(m, b+80, 3, DY+DZ+4, sz<<(uint(sA)%32)>>(uint(sB)%32)+int32(uint32(sz)>>(uint(sC)%32))&sD|(sy<<(uint(sA)%32)>>(uint(sB)%32)+int32(uint32(sy)>>(uint(sC)%32))&sD))
	a = m.M
	if dr != 0 {
		goto gd
	}
	e8 = Z
	e9 = ax
	fa = a6
aA:
	fb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	Fn11758(m, a7)
	a = m.M
	Fn11758(m, fa)
	a = m.M
	Fn11758(m, e8)
	a = m.M
	Fn11758(m, e9)
	a = m.M
	D4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11758(m, D4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	Fn12165(m, fb, b+48, b+52, b+56)
	a = m.M
	Fn11998(m, fb, b+36, b+40, b+44)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < sW {
		goto cd
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = sX
	if sX != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cd:
	D5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	D6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11993(m, fb, D5, D6, D7)
	a = m.M
	D8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	D9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ea = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11823(m, fb, D8, D9, Ea)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	sY = 1759
f9:
	Eb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Ec = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ed = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn11993(m, dn, Eb, Ec, Ed)
	a = m.M
	sZ = 0
	bc = b
	bd = sZ
	be = sY
	bf = d
	bg = c
	bh = k
	bi = sZ
	bj = e
	bk = l
	bl = cd
	bm = g
	bn = ce
	bo = cf
	goto h
ce:
	a0 = Fn12081(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	qv = 1721
	if a0 != 0 {
		goto ge
	}
	N = b
	O = eD
	P = qv
	Q = d
	R = c
	S = f
	T = 0
	U = e
	V = g
	W = i
	X = q
	goto d
cf:
	if qd == 0 {
		i = D
		goto ce
	}
	BS = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[288])))
	qe = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < qe {
		aZ = h5
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(h5))) = qe + 1
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[288])))
	aZ = BU
gf:
	qf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = qf
	BV = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[259])))
	av = Fn11794(m, BW)
	a = m.M
	if av != 0 {
		goto gg
	}
	N = b
	O = qf
	P = 1720
	Q = d
	R = c
	S = f
	T = aZ
	U = e
	V = g
	W = D
	X = q
	goto d
c:
	jE = b
	jF = 0
	jG = F
	jH = d
	jI = c
	jJ = G
	jK = H
	jL = e
	jM = I
	jN = J
	goto aU
cg:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oE = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < oE {
		goto ch
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = oF
	if oF != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
ch:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eA
	Ad = m.G5
	if g == Ad {
		goto gh
	}
	oG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < oG {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = oG + 1
gi:
	hw = 0
	oH = m.Env.PyObject_Size(m, c)
	a = m.M
	if oH == -1 {
		fg = hw
		goto G
	}
	hx = m.Env.PyLong_FromSsize_t(m, oH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hx
	if hx == 0 {
		fg = hw
		goto G
	}
	oI = Fn12101(m, hx, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oI
	if oI == 0 {
		fg = hw
		goto G
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oJ = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < oJ {
		goto ci
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = oK
	if oK != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
ci:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eB
	Ae = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Ag = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[264])))
	oL = Fn11797(m, Af, Ag, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = oL
	if oL == eB {
		fg = eB
		goto G
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oM = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < oM {
		goto cj
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = oN
	if oN != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
cj:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	aV = Fn12081(m, c, b4, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	if aV == b4 {
		s4 = b4
		goto b6
	}
	Ah = m.G26
	if aV == Ah {
		goto ck
	}
	Ai = m.G14
	if aV == Ai {
		goto ck
	}
	Aj = m.G5
	if aV != Aj {
		goto gj
	}
ck:
	Ak = m.G26
	eC = aV
	oQ = base.B2i32(aV != Ak)
gk:
	oR = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < oR {
		goto cl
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = oS
	if oS != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
cl:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eD
	if oQ == eD {
		i = g
		goto ce
	}
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[264])))
	D = Fn11797(m, g, An, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	if D != 0 {
		goto gl
	}
	N = b
	O = eD
	P = 1717
	Q = d
	R = c
	S = f
	T = 0
	U = e
	V = g
	W = g
	X = q
	goto d
gm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cg
cm:
	r = oA
	s = oB
	t = d
	u = c
	v = oC
	w = 0
	x = e
	y = oD
	goto b
bZ:
	oz = m.Env.PyErr_Occurred(m)
	a = m.M
	if oz == 0 {
		goto cg
	}
	Aa = m.G15
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)))
	Ac = Fn11822(m, oz, Ab)
	a = m.M
	if Ac != 0 {
		goto gm
	}
	oA = 0
	oB = b3
	oC = f
	oD = g
	goto cm
b0:
	if n9 == 0 {
		goto gn
	}
	zK = *(*int32)(unsafe.Add(a, uint32(n9)+12))
	if zK != 0 {
		zL = Fn12160(m, c, o)
		a = m.M
		ad = zL
		goto b1
	}
gn:
	zM = Fn12161(m, c, o)
	a = m.M
	ad = zM
	goto b1
fZ:
	zN = m.G26
	if ad == zN {
		goto cn
	}
	zO = m.G14
	if ad == zO {
		goto cn
	}
	zP = m.G5
	if ad != zP {
		goto gp
	}
cn:
	zQ = m.G26
	ev = ad
	of = base.B2i32(ad != zQ)
gq:
	og = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < og {
		goto co
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = oh
	if oh != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
co:
	oi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oi
	if of == oi {
		dd = aT
		goto J
	}
	zS = m.G5
	if aT == zS {
		goto gr
	}
	zT = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[289])))
	zU = m.G5
	if ho == zU {
		goto gs
	}
	oj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	zV = *(*int32)(unsafe.Add(a, uint32(oj)+84))
	zW = m.G33
	if oj == zW {
		goto cp
	}
	if zV&268435456 == 0 {
		goto cp
	}
gs:
	zX = m.Env.PyNumber_Remainder(m, ho, l1)
	a = m.M
	bv = zX
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	if bv != 0 {
		goto gu
	}
	oA = oc
	oB = 1706
	oC = o
	oD = aT
	goto cm
gp:
	od = 0
	oe = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if !(od <= oe) {
		ox = 0
		oy = od
		goto f0
	}
	zR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ev = zR
	of = base.B2i32(oe == 0)
	goto gq
J:
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hu = m.T0[hh].(func(*base.Module, int32) int32)(m, z9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hu
	if hu != 0 {
		hl = o
		hm = hu
		hn = dd
		db = hl
		o = hm
		aT = hn
		goto fY
	}
	f = o
	g = dd
	goto bZ
gr:
	ou = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ou {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ou + 1
gv:
	z6 = m.G5
	ov = *(*int32)(unsafe.Add(a, uint32(z6)))
	if 1073741823 < ov {
		dd = o
		goto J
	}
	z7 = m.G5
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(z7))) = ow
	if ow != 0 {
		dd = o
		goto J
	}
	z8 = m.G5
	m.Env.X_Py_Dealloc(m, z8)
	a = m.M
	dd = o
	goto J
cp:
	zY = m.Env.PyUnicode_Format(m, ho, l1)
	a = m.M
	bv = zY
	goto gt
gu:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ew
	hp = 1707
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[259])))
	aU = Fn11794(m, z0)
	a = m.M
	if aU == ew {
		F = hp
		G = o
		H = bv
		I = aT
		J = ew
		goto c
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	z2 = m.G32
	if z1 == z2 {
		goto gw
	}
	bw = aU
	ex = -2147483647
	ey = b + 84
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bv
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z3
	z4 = Fn11792(m, bw, ey, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z4
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11758(m, z5)
	a = m.M
	oo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < op {
		goto cq
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = oq
	if oq != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cq:
	or = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if or == 0 {
		F = hp
		G = o
		H = bv
		I = aT
		J = oo
		goto c
	}
	ez = 0
	Fn11833(m, or, ez, ez, ez)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(b)+104))
	os = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < os {
		goto cr
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = ot
	if ot != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	r = ez
	s = hp
	t = d
	u = c
	v = o
	w = bv
	x = e
	y = aT
	goto b
gw:
	hq = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hq
	dc = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < ok {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(hq))) = ok + 1
gx:
	ol = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ol {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = ol + 1
gy:
	hr = 2
	hs = b + 80
	om = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < om {
		bw = dc
		ex = hr
		ey = hs
		goto aB
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = on
	if on != 0 {
		bw = dc
		ex = hr
		ey = hs
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	bw = dc
	ex = hr
	ey = hs
	goto aB
gh:
	oX = m.Env.PyObject_Size(m, c)
	a = m.M
	eE = 1734
	As = m.G5
	if oX != -1 {
		goto gz
	}
	r = 0
	s = eE
	t = d
	u = c
	v = f
	w = eA
	x = e
	y = As
	goto b
gj:
	oO = 0
	oP = m.Env.PyObject_IsTrue(m, aV)
	a = m.M
	if oP < oO {
		s4 = oO
		goto b6
	}
	Al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eC = Al
	oQ = base.B2i32(oP == 0)
	goto gk
gl:
	oT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < oT {
		goto cs
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = oU
	if oU != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Ao = m.G26
	if D == Ao {
		goto ct
	}
	Ap = m.G14
	if D == Ap {
		goto ct
	}
	Aq = m.G5
	if D != Aq {
		goto gA
	}
ct:
	Ar = m.G26
	qd = base.B2i32(D == Ar)
	goto cf
gA:
	oV = 0
	oW = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if oV <= oW {
		qd = oW
		goto cf
	}
	N = b
	O = 0
	P = 1718
	Q = d
	R = c
	S = f
	T = oV
	U = e
	V = g
	W = D
	X = q
	goto d
gz:
	oY = m.Env.PyLong_FromSsize_t(m, oX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oY
	At = m.G5
	if oY == 0 {
		r = 0
		s = eE
		t = d
		u = c
		v = f
		w = eA
		x = e
		y = At
		goto b
	}
	Au = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[263])))
	Av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(Av)+72))
	if o0 == 0 {
		goto gB
	}
	Aw = m.T0[o0].(func(*base.Module, int32, int32) int32)(m, l0, oZ)
	a = m.M
	eF = Aw
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eF
	Ay = m.G5
	if eF != 0 {
		goto gD
	}
	r = 0
	s = eE
	t = d
	u = c
	v = f
	w = eA
	x = e
	y = Ay
	goto b
gB:
	Ax = m.Env.PyObject_GetAttr(m, l0, oZ)
	a = m.M
	eF = Ax
	goto gC
gD:
	o1 = 0
	Az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o2 = Fn12071(m, Az, eF)
	a = m.M
	AA = m.G5
	if !(o1 <= o2) {
		r = 0
		s = eE
		t = d
		u = c
		v = f
		w = o1
		x = e
		y = AA
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o3 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < o3 {
		goto cu
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = o4
	if o4 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	o5 = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < o5 {
		goto cv
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = o6
	if o6 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
cv:
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o7
	if o2 == o7 {
		goto gE
	}
	AB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[290])))
	o8 = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < o8 {
		ae = hC
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = o8 + 1
	AC = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[290])))
	ae = AD
gF:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	AE = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[259])))
	as = Fn11794(m, AF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	hD = 1736
	AG = m.G5
	if as == df {
		F = hD
		G = f
		H = ae
		I = AG
		J = df
		goto c
	}
	AH = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[263])))
	AI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pa = *(*int32)(unsafe.Add(a, uint32(AI)+72))
	if pa == 0 {
		goto gG
	}
	AJ = m.T0[pa].(func(*base.Module, int32, int32) int32)(m, l0, o9)
	a = m.M
	hE = AJ
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hE
	AL = m.G5
	if hE == 0 {
		F = hD
		G = f
		H = ae
		I = AL
		J = df
		goto c
	}
	AM = m.G5
	aW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aW == 0 {
		F = hD
		G = f
		H = ae
		I = AM
		J = df
		goto c
	}
	AN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = AN
	pb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < pb {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = pb + 1
gI:
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = l1
	pc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pc
	pd = m.Env.PyUnicode_Format(m, ae, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pd
	AO = m.G5
	if pd != 0 {
		goto gJ
	}
	eG = 0
	bL = eG
	bM = pc
	bN = 1736
	bO = d
	bP = c
	bQ = f
	bR = ae
	aI = aW
	bS = e
	bT = eG
	bU = AO
	bV = eG
	bW = eG
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	BR = m.G5
	r = ah
	s = at
	t = d
	u = c
	v = f
	w = au
	x = e
	y = BR
	goto b
gE:
	hJ = 0
	aX = Fn12081(m, c, hJ, hJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	pt = 1737
	AW = m.G5
	if aX != 0 {
		goto gK
	}
	r = 0
	s = pt
	t = d
	u = c
	v = f
	w = hJ
	x = e
	y = AW
	goto b
gG:
	AK = m.Env.PyObject_GetAttr(m, l0, o9)
	a = m.M
	hE = AK
	goto gH
gJ:
	pe = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < pe {
		goto cw
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = pf
	if pf != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cw:
	AP = *(*int32)(unsafe.Add(a, uint32(as)+4))
	AQ = m.G32
	if AP == AQ {
		goto gL
	}
	pk = b + 84
	dg = as
	pl = -2147483647
gM:
	AR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = AR
	AS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AS
	AT = Fn11792(m, dg, pk, pl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = AT
	AU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11758(m, AU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pm = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < pm {
		goto cx
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = pn
	if pn != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	po = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < po {
		goto cy
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = pp
	if pp != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cy:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hH
	pq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eI = 1736
	AV = m.G5
	if pq == hH {
		F = eI
		G = f
		H = ae
		I = AV
		J = hH
		goto c
	}
	b5 = 0
	Fn11833(m, pq, b5, b5, b5)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	pr = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < pr {
		ah = b5
		at = eI
		au = ae
		goto g
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = ps
	if ps != 0 {
		ah = b5
		at = eI
		au = ae
		goto g
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
	ah = b5
	at = eI
	au = ae
	goto g
gL:
	hF = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hF
	eH = *(*int32)(unsafe.Add(a, uint32(as)+8))
	pg = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < pg {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = pg + 1
gN:
	ph = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ph {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = ph + 1
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eH
	pi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < pi {
		goto cz
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = pj
	if pj != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cz:
	pk = b + 80
	dg = eH
	pl = 2
	goto gM
gK:
	AX = m.G26
	if aX == AX {
		goto cA
	}
	AY = m.G14
	if aX == AY {
		goto cA
	}
	AZ = m.G5
	if aX != AZ {
		goto gP
	}
cA:
	A0 = m.G26
	eJ = aX
	pw = base.B2i32(aX != A0)
gQ:
	px = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < px {
		goto cB
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = py
	if py != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
cB:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hK
	if pw == hK {
		goto gR
	}
	A3 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[288])))
	pz = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < pz {
		af = hL
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = pz + 1
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[288])))
	af = A5
gS:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eK
	A6 = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[259])))
	pA = Fn11794(m, A7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pA
	b6 = 1739
	A8 = m.G5
	if pA == eK {
		F = b6
		G = f
		H = af
		I = A8
		J = eK
		goto c
	}
	A9 = m.G5
	if af == A9 {
		goto gT
	}
	pB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Ba = *(*int32)(unsafe.Add(a, uint32(pB)+84))
	Bb = m.G33
	if pB == Bb {
		goto cC
	}
	if Ba&268435456 == 0 {
		goto cC
	}
gT:
	Bc = m.Env.PyNumber_Remainder(m, af, l1)
	a = m.M
	hM = Bc
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hM
	Be = m.G5
	if hM == 0 {
		F = b6
		G = f
		H = af
		I = Be
		J = eK
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Bf = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	Bg = m.G32
	if Bf == Bg {
		goto gV
	}
	dh = 0
	eL = b + 84
	eM = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dh
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Bh
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Bj = Fn11792(m, Bi, eL, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Bj
	Fn11758(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	pG = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < pG {
		goto cD
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = pH
	if pH != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
cD:
	pI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pI
	hT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pJ = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < pJ {
		goto cE
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = pK
	if pK != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
cE:
	pL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Bk = m.G5
	if pM == pL {
		F = b6
		G = f
		H = af
		I = Bk
		J = pI
		goto c
	}
	b8 = 0
	Fn11833(m, pM, b8, b8, b8)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	pN = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < pN {
		ah = b8
		at = b6
		au = af
		goto g
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = pO
	if pO != 0 {
		ah = b8
		at = b6
		au = af
		goto g
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
	ah = b8
	at = b6
	au = af
	goto g
gP:
	pu = 0
	pv = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	A1 = m.G5
	if !(pu <= pv) {
		r = 0
		s = pt
		t = d
		u = c
		v = f
		w = pu
		x = e
		y = A1
		goto b
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eJ = A2
	pw = base.B2i32(pv == 0)
	goto gQ
gR:
	aY = Fn12081(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	pP = 1740
	Bl = m.G5
	if aY != 0 {
		goto gW
	}
	r = 0
	s = pP
	t = d
	u = c
	v = f
	w = hK
	x = e
	y = Bl
	goto b
cC:
	Bd = m.Env.PyUnicode_Format(m, af, l1)
	a = m.M
	hM = Bd
	goto gU
gV:
	b7 = *(*int32)(unsafe.Add(a, uint32(hN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b7
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+8))
	pC = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < pC {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = pC + 1
gX:
	pD = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < pD {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = pD + 1
gY:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hO
	hQ = 2
	hR = b + 80
	pE = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < pE {
		dh = b7
		eL = hR
		eM = hQ
		goto aC
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = pF
	if pF != 0 {
		dh = b7
		eL = hR
		eM = hQ
		goto aC
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
	dh = b7
	eL = hR
	eM = hQ
	goto aC
gW:
	Bm = m.G26
	if aY == Bm {
		goto cF
	}
	Bn = m.G14
	if aY == Bn {
		goto cF
	}
	Bo = m.G5
	if aY != Bo {
		goto gZ
	}
cF:
	Bp = m.G26
	eN = aY
	pS = base.B2i32(aY != Bp)
g0:
	pT = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < pT {
		goto cG
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = pU
	if pU != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
cG:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eO
	if pS == eO {
		goto g1
	}
	Bs = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[291])))
	pV = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < pV {
		ag = hV
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = pV + 1
	Bt = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[291])))
	ag = Bu
g2:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eP
	Bv = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[259])))
	pW = Fn11794(m, Bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pW
	b9 = 1742
	Bx = m.G5
	if pW == eP {
		F = b9
		G = f
		H = ag
		I = Bx
		J = eP
		goto c
	}
	By = m.G5
	if ag == By {
		goto g3
	}
	pX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Bz = *(*int32)(unsafe.Add(a, uint32(pX)+84))
	BA = m.G33
	if pX == BA {
		goto cH
	}
	if Bz&268435456 == 0 {
		goto cH
	}
g3:
	BB = m.Env.PyNumber_Remainder(m, ag, l1)
	a = m.M
	bx = BB
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	BD = m.G5
	if bx == 0 {
		F = b9
		G = f
		H = ag
		I = BD
		J = eP
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	BE = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	BF = m.G32
	if BE == BF {
		goto g5
	}
	eQ = b + 84
	eR = -2147483647
aD:
	BG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = BG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	BH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	BI = Fn11792(m, BH, eQ, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = BI
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11758(m, BJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	p2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < p2 {
		goto cI
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = p3
	if p3 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p4 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < p4 {
		goto cJ
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = p5
	if p5 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
cJ:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h3
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	BK = m.G5
	if p6 == h3 {
		F = b9
		G = f
		H = ag
		I = BK
		J = h3
		goto c
	}
	ca = 0
	Fn11833(m, p6, ca, ca, ca)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p7 = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < p7 {
		ah = ca
		at = b9
		au = ag
		goto g
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = p8
	if p8 != 0 {
		ah = ca
		at = b9
		au = ag
		goto g
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
	ah = ca
	at = b9
	au = ag
	goto g
gZ:
	pQ = 0
	pR = m.Env.PyObject_IsTrue(m, aY)
	a = m.M
	Bq = m.G5
	if !(pQ <= pR) {
		r = 0
		s = pP
		t = d
		u = c
		v = f
		w = pQ
		x = e
		y = Bq
		goto b
	}
	Br = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eN = Br
	pS = base.B2i32(pR == 0)
	goto g0
g1:
	p9 = m.Env.PyObject_Size(m, c)
	a = m.M
	qa = 1743
	BL = m.G5
	if p9 != -1 {
		goto g6
	}
	r = 0
	s = qa
	t = d
	u = c
	v = f
	w = eO
	x = e
	y = BL
	goto b
cH:
	BC = m.Env.PyUnicode_Format(m, ag, l1)
	a = m.M
	bx = BC
	goto g4
g5:
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(hW)+8))
	pY = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < pY {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(hX))) = pY + 1
g7:
	pZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < pZ {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = pZ + 1
g8:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hY
	h0 = 2
	h1 = b + 80
	p0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < p0 {
		eQ = h1
		eR = h0
		goto aD
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = p1
	if p1 != 0 {
		eQ = h1
		eR = h0
		goto aD
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
	eQ = h1
	eR = h0
	goto aD
g6:
	di = m.Env.PyLong_FromSsize_t(m, p9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	BM = m.G5
	if di == 0 {
		r = 0
		s = qa
		t = d
		u = c
		v = f
		w = eO
		x = e
		y = BM
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	BN = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[286])))
	qb = *(*int32)(unsafe.Add(a, uint32(eS)))
	if !(qb <= 1073741823) {
		cd = eS
		ce = di
		cf = eS
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = qb + 1
	BO = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[286])))
	qc = *(*int32)(unsafe.Add(a, uint32(dj)))
	if !(qc <= 1073741823) {
		cd = dj
		ce = di
		cf = dj
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = qc + 1
	BP = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[286])))
	cd = BQ
	ce = di
	cf = dj
	goto I
gg:
	BX = m.G5
	if aZ == BX {
		goto g9
	}
	qg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	BY = *(*int32)(unsafe.Add(a, uint32(qg)+84))
	BZ = m.G33
	if qg == BZ {
		goto cK
	}
	if BY&268435456 == 0 {
		goto cK
	}
g9:
	B0 = m.Env.PyNumber_Remainder(m, aZ, l1)
	a = m.M
	h6 = B0
ha:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h6
	if h6 != 0 {
		goto hb
	}
	h7 = 0
	bL = h7
	bM = h7
	bN = 1720
	bO = d
	bP = c
	bQ = f
	bR = aZ
	aI = av
	bS = e
	bT = h7
	bU = g
	bV = D
	bW = q
	goto i
cK:
	B1 = m.Env.PyUnicode_Format(m, aZ, l1)
	a = m.M
	h6 = B1
	goto ha
hb:
	B2 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	B3 = m.G32
	if B2 == B3 {
		goto hc
	}
	ql = b + 84
	qm = -2147483647
	dk = av
hd:
	B4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B4
	B5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B5
	B6 = Fn11792(m, dk, ql, qm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B6
	B7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11758(m, B7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ia = *(*int32)(unsafe.Add(a, uint32(b)+76))
	qn = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < qn {
		goto cL
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = qo
	if qo != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	qp = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < qp {
		goto cM
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = qq
	if qq != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cM:
	qr = 1720
	qs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if qs == 0 {
		fc = qr
		fd = aZ
		fe = D
		ff = q
		goto H
	}
	eT = 0
	Fn11833(m, qs, eT, eT, eT)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(b)+108))
	qt = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < qt {
		goto cN
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = qu
	if qu != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	N = b
	O = eT
	P = qr
	Q = d
	R = c
	S = f
	T = aZ
	U = e
	V = g
	W = D
	X = q
	goto d
hc:
	h8 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	qh = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < qh {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(h8))) = qh + 1
he:
	qi = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < qi {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = qi + 1
hf:
	qj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < qj {
		goto cO
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = qk
	if qk != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cO:
	ql = b + 80
	qm = 2
	dk = h9
	goto hd
ge:
	B8 = m.G26
	if a0 == B8 {
		goto cP
	}
	B9 = m.G14
	if a0 == B9 {
		goto cP
	}
	Ca = m.G5
	if a0 != Ca {
		goto hg
	}
cP:
	Cb = m.G26
	eU = a0
	qy = base.B2i32(a0 != Cb)
hh:
	qz = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < qz {
		goto cQ
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = qA
	if qA != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cQ:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ic
	if qy == ic {
		K = q
		goto cR
	}
	Cd = m.G1
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[264])))
	Y = Fn11797(m, q, Ce, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	if Y != 0 {
		goto hi
	}
	N = b
	O = ic
	P = 1722
	Q = d
	R = c
	S = f
	T = 0
	U = e
	V = g
	W = i
	X = q
	goto d
hg:
	qw = 0
	qx = m.Env.PyObject_IsTrue(m, a0)
	a = m.M
	if qx < qw {
		fc = qv
		fd = qw
		fe = i
		ff = q
		goto H
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eU = Cc
	qy = base.B2i32(qx == 0)
	goto hh
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ip
	iq = 1726
	if ip != 0 {
		goto hj
	}
	qZ = 0
	N = b
	O = qZ
	P = iq
	Q = d
	R = c
	S = f
	T = qZ
	U = e
	V = g
	W = i
	X = K
	goto d
hk:
	CB = m.Env.PyObject_GetAttr(m, l0, qG)
	a = m.M
	ip = CB
	goto cS
hl:
	Cm = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[291])))
	qI = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < qI {
		cb = id
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = qI + 1
	Cn = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[291])))
	cb = Co
hm:
	Cp = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[259])))
	qJ = Fn11794(m, Cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qJ
	qK = 1725
	ie = 0
	if qJ == ie {
		je = ie
		goto ay
	}
	Cr = m.G5
	if cb == Cr {
		goto hn
	}
	qL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Cs = *(*int32)(unsafe.Add(a, uint32(qL)+84))
	Ct = m.G33
	if qL == Ct {
		goto cT
	}
	if Cs&268435456 == 0 {
		goto cT
	}
hn:
	Cu = m.Env.PyNumber_Remainder(m, cb, l1)
	a = m.M
	ig = Cu
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ig
	if ig == 0 {
		je = ie
		goto ay
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Cw = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	Cx = m.G32
	if Cw == Cx {
		goto hp
	}
	eV = b + 84
	dm = 0
	eW = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dm
	Cy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Cy
	Cz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	CA = Fn11792(m, Cz, eV, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = CA
	Fn11758(m, dm)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(b)+104))
	qQ = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < qQ {
		goto cU
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = qR
	if qR != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
cU:
	qS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = qS
	in = *(*int32)(unsafe.Add(a, uint32(b)+76))
	qT = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < qT {
		goto cV
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = qU
	if qU != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
cV:
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qV
	qW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if qW == qV {
		je = qS
		goto ay
	}
	eX = 0
	Fn11833(m, qW, eX, eX, eX)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(b)+108))
	qX = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < qX {
		goto cW
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = qY
	if qY != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	N = b
	O = eX
	P = qK
	Q = d
	R = c
	S = f
	T = cb
	U = e
	V = g
	W = i
	X = Y
	goto d
cR:
	Cj = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[263])))
	Ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qH = *(*int32)(unsafe.Add(a, uint32(Ck)+72))
	if qH == 0 {
		goto hk
	}
	Cl = m.T0[qH].(func(*base.Module, int32, int32) int32)(m, l0, qG)
	a = m.M
	ip = Cl
	goto cS
hi:
	qB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < qB {
		goto cX
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = qC
	if qC != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Cf = m.G26
	if Y == Cf {
		goto cY
	}
	Cg = m.G14
	if Y == Cg {
		goto cY
	}
	Ch = m.G5
	if Y != Ch {
		goto hq
	}
cY:
	Ci = m.G26
	qF = base.B2i32(Y == Ci)
hr:
	if qF != 0 {
		goto hl
	}
	K = Y
	goto cR
hq:
	qD = 0
	qE = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if qD <= qE {
		qF = qE
		goto hr
	}
	N = b
	O = qD
	P = 1723
	Q = d
	R = c
	S = f
	T = 0
	U = e
	V = g
	W = i
	X = Y
	goto d
cT:
	Cv = m.Env.PyUnicode_Format(m, cb, l1)
	a = m.M
	ig = Cv
	goto ho
hp:
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ih)+12))
	qM = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < qM {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = qM + 1
hs:
	qN = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < qN {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = qN + 1
ht:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ii
	ik = 2
	il = b + 80
	qO = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < qO {
		eV = il
		dm = dl
		eW = ik
		goto aE
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = qP
	if qP != 0 {
		eV = il
		dm = dl
		eW = ik
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
	eV = il
	dm = dl
	eW = ik
	goto aE
hj:
	eY = 0
	ir = Fn12027(m, i, K, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ir
	if ir == eY {
		fc = iq
		fd = eY
		fe = i
		ff = K
		goto H
	}
	CC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q0 = Fn12032(m, CC, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q0
	if q0 == 0 {
		fc = iq
		fd = eY
		fe = i
		ff = K
		goto H
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q1 = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < q1 {
		goto cZ
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = q2
	if q2 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
cZ:
	q3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q3
	it = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q4 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < q4 {
		goto c0
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = q5
	if q5 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
c0:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iu
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iu
	CD = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[264])))
	q6 = Fn12069(m, a1, CE)
	a = m.M
	if !(iu <= q6) {
		q7 = 0
		bc = b
		bd = q3
		be = 1727
		bf = d
		bg = c
		bh = f
		bi = q7
		bj = e
		bk = q7
		bl = a1
		bm = g
		bn = i
		bo = K
		goto h
	}
	if q6 == 0 {
		cd = a1
		ce = i
		cf = K
		goto I
	}
	CF = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[292])))
	q8 = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < q8 {
		by = iv
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = q8 + 1
	CG = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[292])))
	by = CH
hu:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iw
	CI = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[259])))
	q9 = Fn11794(m, CJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q9
	if q9 == iw {
		goto b7
	}
	CK = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[263])))
	CL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(CL)+72))
	if rb == 0 {
		goto hv
	}
	CM = m.T0[rb].(func(*base.Module, int32, int32) int32)(m, l0, ra)
	a = m.M
	bz = CM
hw:
	if bz == 0 {
		goto b7
	}
	ix = 0
	CO = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[264])))
	iy = Fn11797(m, bz, CP, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iy
	if iy == ix {
		s0 = ix
		s1 = bz
		goto b8
	}
	rc = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < rc {
		goto c1
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = rd
	if rd != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
c1:
	a2 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a2 != 0 {
		goto hx
	}
	re = 0
	bc = b
	bd = re
	be = 1729
	bf = d
	bg = c
	bh = f
	bi = by
	bj = e
	bk = re
	bl = a1
	bm = g
	bn = i
	bo = K
	goto h
hv:
	CN = m.Env.PyObject_GetAttr(m, l0, ra)
	a = m.M
	bz = CN
	goto hw
hx:
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = iy
	rf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < rf {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = rf + 1
hy:
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = l1
	cc = m.Env.PyUnicode_Format(m, by, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	if cc == 0 {
		s0 = 0
		s1 = a2
		goto b8
	}
	rg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < rg {
		goto c2
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = rh
	if rh != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
c2:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	CQ = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	CR = m.G32
	if CQ == CR {
		goto hz
	}
	eZ = -2147483647
	e0 = b + 84
aF:
	CS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = CS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	CT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	CU = Fn11792(m, CT, e0, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = CU
	CV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11758(m, CV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	rm = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < rm {
		goto c3
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = rn
	if rn != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	iF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ro = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < ro {
		goto c4
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = rp
	if rp != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
c4:
	rq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = rq
	rr = 1729
	rs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if rs != 0 {
		goto hA
	}
	bc = b
	bd = 0
	be = rr
	bf = d
	bg = c
	bh = f
	bi = by
	bj = e
	bk = rq
	bl = a1
	bm = g
	bn = i
	bo = K
	goto h
hz:
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(iz)+8))
	ri = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < ri {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = ri + 1
hB:
	rj = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < rj {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = rj + 1
hC:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iB
	iD = 2
	iE = b + 80
	rk = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < rk {
		eZ = iD
		e0 = iE
		goto aF
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = rl
	if rl != 0 {
		eZ = iD
		e0 = iE
		goto aF
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
	eZ = iD
	e0 = iE
	goto aF
hA:
	e1 = 0
	Fn11833(m, rs, e1, e1, e1)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	rt = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < rt {
		goto c5
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = ru
	if ru != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
c5:
	rv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rv
	bc = b
	bd = e1
	be = rr
	bf = d
	bg = c
	bh = f
	bi = by
	bj = e
	bk = rv
	bl = a1
	bm = g
	bn = i
	bo = K
	goto h
ca:
	rW = m.Env.PyErr_Occurred(m)
	a = m.M
	if rW == 0 {
		goto hD
	}
	De = m.G15
	Df = *(*int32)(unsafe.Add(a, uint32(De)))
	Dg = Fn11822(m, rW, Df)
	a = m.M
	if Dg == 0 {
		j = e3
		k = ai
		l = a4
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hD:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	rX = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < rX {
		goto c6
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = rY
	if rY != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
c6:
	rZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rZ
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[281])))
	iT = Fn12203(m, Di, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iT
	r0 = 1753
	if iT == rZ {
		j = r0
		k = ai
		l = a4
		goto a
	}
	r1 = m.Env.PyNumber_InPlaceLshift(m, a4, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r1
	if r1 == 0 {
		j = r0
		k = ai
		l = a4
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r2 = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < r2 {
		goto c7
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = r3
	if r3 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(b)+76))
	r4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < r4 {
		goto c8
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = r5
	if r5 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c8:
	r6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r6
	iV = m.Env.PyNumber_Negative(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iV
	dq = 1754
	if iV != 0 {
		goto hE
	}
	j = dq
	k = ai
	l = ci
	goto a
hF:
	j = 1752
	k = a3
	l = bA
	goto a
f8:
	rD = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < rD {
		goto c9
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = rE
	if rE != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	rF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < rF {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = rF + 1
hG:
	rG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+52))
	rI = *(*int32)(unsafe.Add(a, uint32(rG)+56))
	if rI == 0 {
		goto da
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+4))
	if rJ == 0 {
		goto da
	}
	C6 = m.T0[rJ].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	dp = C6
db:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dp
	if dp == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dp
	Da = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	Dc = m.Env.PyObject_VectorcallMethod(m, Db, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Dc
	rK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < rK {
		goto dc
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = rL
	if rL != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	iP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	rM = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < rM {
		goto dd
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = rN
	if rN != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
dd:
	rO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rO
	rP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if rP == rO {
		goto aG
	}
	rQ = Fn12202(m, bA, rP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rQ
	if rQ == 0 {
		goto aG
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < rR {
		goto de
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = rS
	if rS != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	rT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	rU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rU {
		goto df
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rV
	if rV != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iR = m.T0[iJ].(func(*base.Module, int32) int32)(m, Dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iR
	if iR != 0 {
		iM = a3
		iN = iR
		iO = rT
		do = iM
		a3 = iN
		ch = iO
		goto f7
	}
	ai = a3
	a4 = rT
	goto ca
da:
	if rH == 0 {
		goto hH
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(rH)+12))
	if C7 != 0 {
		C8 = Fn12160(m, c, a3)
		a = m.M
		dp = C8
		goto db
	}
hH:
	C9 = Fn12161(m, c, a3)
	a = m.M
	dp = C9
	goto db
aG:
	goto hF
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iV
	Dj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Dj
	Dk = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Dl
	Dm = m.G41
	Dn = Fn11792(m, Dm, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Dn
	Do = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11758(m, Do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	iW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	r7 = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < r7 {
		goto dg
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = r8
	if r8 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r9 == 0 {
		j = dq
		k = ai
		l = ci
		goto a
	}
	iX = m.Env.PyObject_GetIter(m, r9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iX
	if iX == 0 {
		j = dq
		k = ai
		l = ci
		goto a
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(Dp)+112))
	if iY == 0 {
		j = dq
		k = ai
		l = ci
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	sa = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < sa {
		goto dh
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = sb
	if sb != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
dh:
	sc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sc
	Dq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i0 = m.T0[iY].(func(*base.Module, int32) int32)(m, Dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i0
	if i0 == sc {
		cl = ci
		i6 = ai
		goto di
	}
	i1 = ci
	i2 = ai
	i3 = i0
	cj = i1
	sd = i2
	a5 = i3
hI:
	Fn11758(m, sd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Dr = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[281])))
	aw = Fn12201(m, cj, Ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	if aw != 0 {
		goto hJ
	}
	j = 1755
	k = a5
	l = cj
	goto a
di:
	sp = m.Env.PyErr_Occurred(m)
	a = m.M
	if sp == 0 {
		goto dj
	}
	Dz = m.G15
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)))
	DB = Fn11822(m, sp, DA)
	a = m.M
	if DB != 0 {
		goto hK
	}
	j = dq
	k = i6
	l = cl
	goto a
hL:
	cl = e4
	i6 = a5
	goto di
hJ:
	se = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < se {
		goto dk
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = sf
	if sf != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	sg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < sg {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = sg + 1
hM:
	ck = Fn12162(m, c, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ck
	if ck == 0 {
		j = 1756
		k = a5
		l = aw
		goto a
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Dt
	Du = m.G1
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ck
	sh = 0
	Dw = m.Env.PyObject_VectorcallMethod(m, Dv, b+80, int32(-2147483646), sh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Dw
	Dx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11758(m, Dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = sh
	si = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < si {
		goto dl
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = sj
	if sj != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	sk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if sk == 0 {
		j = 1756
		k = a5
		l = aw
		goto a
	}
	e4 = Fn12202(m, aw, sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e4
	if e4 == 0 {
		j = 1756
		k = a5
		l = aw
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	sl = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < sl {
		goto dm
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = sm
	if sm != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	sn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < sn {
		goto dn
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = so
	if so != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Dy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i5 = m.T0[iY].(func(*base.Module, int32) int32)(m, Dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i5
	if i5 != 0 {
		i1 = e4
		i2 = a5
		i3 = i5
		cj = i1
		sd = i2
		a5 = i3
		goto hI
	}
	goto hL
dj:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	sq = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < sq {
		goto do
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = sr
	if sr != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
do:
	ss = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < st {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = st + 1
hN:
	DC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	DD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	DE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn11993(m, dn, DC, DD, DE)
	a = m.M
	vq = b
	dG = cl
	dH = d
	dI = c
	dJ = i6
	dK = ss
	vr = cl
	dL = e
	dM = cd
	dN = g
	dO = ce
	dP = cf
	goto dM
hK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dj
aH:
	sV = 0
	e8 = jd
	e9 = sV
	fa = sV
	goto aA
cb:
	jd = Z
	goto aH
cc:
	e8 = Z
	e9 = ax
	fa = 0
	goto aA
gd:
	sE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < sE {
		goto dp
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = sF
	if sF != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
dp:
	sG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < sG {
		goto dq
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = sH
	if sH != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dq:
	D0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	D1 = m.G32
	if D0 == D1 {
		goto hO
	}
	sM = -2147483647
	ja = 0
	sN = b + 32
	ds = Z
hP:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ja
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	D2 = Fn11792(m, ds, sN, sM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D2
	Fn11758(m, ja)
	a = m.M
	sO = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < sO {
		goto dr
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = sP
	if sP != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
dr:
	sQ = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < sQ {
		goto ds
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = sR
	if sR != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ds:
	sS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if sS != 0 {
		goto hQ
	}
	jd = 0
	goto aH
hO:
	i8 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	sI = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < sI {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = sI + 1
hR:
	sJ = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < sJ {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = sJ + 1
hS:
	sK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < sK {
		goto dt
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = sL
	if sL != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
dt:
	sM = 2
	ja = i9
	sN = b + 28
	ds = i8
	goto hP
hQ:
	jb = 0
	D3 = m.G5
	Fn11833(m, sS, jb, jb, D3)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	sT = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < sT {
		goto du
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = sU
	if sU != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
du:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	jd = jb
	goto aH
ag:
	Eq = m.Env.PyErr_GivenExceptionMatches(m, aa, n)
	a = m.M
	fk = Eq
	goto af
ba:
	if s6&67108864 == 0 {
		goto ag
	}
	jj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= jj {
		goto hT
	}
	jp = 0
dv:
	fk = jp
	goto af
p:
	tc = dt
	goto dS
dQ:
	ji = aa
hU:
	if ji == 0 {
		goto hV
	}
	tb = *(*int32)(unsafe.Add(a, uint32(ji)+128))
	if tb != n {
		ji = tb
		goto hU
	}
	dt = s7
	goto p
dR:
	jg = jf + 16
	jh = s8 + -1
hW:
	s9 = *(*int32)(unsafe.Add(a, uint32(jg)))
	ta = base.B2i32(s9 == n)
	if s9 == n {
		dt = ta
		goto p
	}
	if jh != 0 {
		jg = jg + 4
		jh = jh + -1
		goto hW
	}
	dt = ta
	goto p
hV:
	Ej = m.G23
	dt = base.B2i32(n == Ej)
	goto p
hT:
	jk = n + 16
	td = jj
hX:
	Ek = *(*int32)(unsafe.Add(a, uint32(jk)))
	if aa == Ek {
		goto hY
	}
	te = td + -1
	if te != 0 {
		jk = jk + 4
		td = te
		goto hX
	}
	jl = 0
hZ:
	cp = *(*int32)(unsafe.Add(a, uint32(n+16+jl<<2)))
	El = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	Em = *(*int32)(unsafe.Add(a, uint32(El)+84))
	if -1 < Em {
		goto r
	}
	En = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+87)))
	if En&64 == 0 {
		goto r
	}
	fj = 1
	if aa == cp {
		du = fj
		goto s
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aa)+172))
	if jm == 0 {
		goto h0
	}
	tf = *(*int32)(unsafe.Add(a, uint32(jm)+8))
	if tf < 1 {
		goto r
	}
	jn = jm + 16
	tg = tf
h1:
	Eo = *(*int32)(unsafe.Add(a, uint32(jn)))
	if Eo == cp {
		du = fj
		goto s
	}
	th = tg + -1
	if th == 0 {
		goto r
	}
	jn = jn + 4
	tg = th
	goto h1
hY:
	jp = 1
	goto dv
s:
	jp = du
	goto dv
h2:
	du = 0
	goto s
r:
	tj = jl + 1
	if tj != jj {
		jl = tj
		goto hZ
	}
	goto h2
h0:
	jo = aa
h3:
	if jo == 0 {
		goto h4
	}
	ti = *(*int32)(unsafe.Add(a, uint32(jo)+128))
	if ti != cp {
		jo = ti
		goto h3
	}
	du = fj
	goto s
h4:
	Ep = m.G23
	if cp == Ep {
		du = fj
		goto s
	}
	goto r
dT:
	ts = m.G1
	Fn11799(m, ts+58519, 1686, ts+1278)
	a = m.M
	Fn11998(m, bs, b+104, b+108, b+76)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	tt = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < tt {
		dv = jr
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = tt + 1
	Et = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dv = Et
h5:
	tu = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[268])))
	js = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[259])))
	Ev = *(*int32)(unsafe.Add(a, uint32(js)+12))
	dw = m.Env.X_PyDict_GetItem_KnownHash(m, Eu, js, Ev)
	a = m.M
	if dw == 0 {
		goto h6
	}
	tv = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < tv {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = tv + 1
h7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dw
	L = dw
h8:
	Ez = m.G1
	fp = 0
	fq = m.Env.PyObject_Str(m, dv)
	a = m.M
	if fq == fp {
		goto dw
	}
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[269])))
	EB = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	EC = m.G33
	if EB == EC {
		aj = fq
		goto h9
	}
	ty = Fn11986(m, fq, EA)
	a = m.M
	if ty == 0 {
		goto dw
	}
	aj = ty
h9:
	ED = m.G1
	fr = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if fr != 0 {
		goto ia
	}
	aD = aj
	aE = fp
	aF = L
t:
	dC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bE
	if aF == bE {
		goto aI
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < t0 {
		goto aI
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = t1
	if t1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aI:
	t2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t2
	if aD == t2 {
		goto aJ
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < t3 {
		goto aJ
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = t4
	if t4 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	if aE == 0 {
		goto aK
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < t5 {
		goto aK
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = t6
	if t6 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	t7 = *(*int32)(unsafe.Add(a, uint32(dC)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(t7)))
	EO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(t7))) = EO
	if aG == 0 {
		goto ib
	}
	EP = m.G5
	if aG != EP {
		goto ic
	}
ib:
	t8 = 0
	if aG == t8 {
		goto aL
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < t9 {
		goto aL
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ua
	if ua != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aL:
	ud = 0
	cs = ud
	ct = ud
	jx = t8
id:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jx
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ct
	Fn11998(m, dC, b+56, b+52, b+48)
	a = m.M
	ue = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ue {
		goto dx
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = uf
	if uf != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
dx:
	ug = *(*int32)(unsafe.Add(a, uint32(dC)+92))
	fu = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = jx
	if fu == 0 {
		goto aM
	}
	uh = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < uh {
		goto aM
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = ui
	if ui != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
aM:
	if cs == 0 {
		goto aN
	}
	uj = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < uj {
		goto aN
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = uk
	if uk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aN:
	if ct == 0 {
		goto aO
	}
	ul = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ul {
		goto aO
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = um
	if um != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aO:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fw == 0 {
		goto dy
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(fw)+20))
	if EQ == cu {
		goto dy
	}
	ER = m.Env.PyException_SetTraceback(m, fw, cu)
	a = m.M
dy:
	fx = *(*int32)(unsafe.Add(a, uint32(dC)+88))
	*(*int32)(unsafe.Add(a, uint32(dC)+88)) = fw
	if fx == 0 {
		goto aP
	}
	un = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < un {
		goto aP
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = uo
	if uo != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
aP:
	if fv == 0 {
		goto aQ
	}
	up = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < up {
		goto aQ
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = uq
	if uq != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
aQ:
	if cu == 0 {
		goto aR
	}
	ur = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ur {
		goto aR
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = us
	if us != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aR:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cv
	ES = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ET = *(*int32)(unsafe.Add(a, uint32(b)+68))
	EU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bF = ES
	bG = 1688
	fy = ET
	bH = EU
	goto w
dz:
	aD = 0
	aE = tY
	aF = tZ
	goto t
dw:
	tY = fp
	tZ = L
	goto dz
K:
	tY = 0
	tZ = ft
	goto dz
h6:
	tw = m.Env.PyErr_Occurred(m)
	a = m.M
	if tw == 0 {
		goto dA
	}
	Ew = m.G20
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)))
	Ey = m.Env.PyErr_GivenExceptionMatches(m, tw, Ex)
	a = m.M
	if Ey != 0 {
		goto ie
	}
	tx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = tx
	ft = tx
	goto K
dA:
	jt = Fn11806(m, js)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jt
	fo = 0
	if jt == fo {
		aD = fo
		aE = fo
		aF = fo
		goto t
	}
	L = jt
	goto h8
ie:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dA
ia:
	EE = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[269])))
	EF = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	EG = m.G33
	if EF == EG {
		a8 = fr
		goto dB
	}
	tz = Fn11986(m, fr, EE)
	a = m.M
	if tz != 0 {
		a8 = tz
		goto dB
	}
	aD = aj
	aE = fp
	aF = L
	goto t
dB:
	EH = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = EI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	tA = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	EJ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	EK = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	tB = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	tC = 25
	tD = 31
	tE = 2
	tF = 7
	dx = Fn12029(m, b+80, 3, EJ+EK+4, tB<<(uint(tC)%32)>>(uint(tD)%32)+int32(uint32(tB)>>(uint(tE)%32))&tF|(tA<<(uint(tC)%32)>>(uint(tD)%32)+int32(uint32(tA)>>(uint(tE)%32))&tF))
	a = m.M
	if dx == 0 {
		aD = aj
		aE = a8
		aF = L
		goto t
	}
	tG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < tG {
		goto dC
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = tH
	if tH != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
dC:
	tI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < tI {
		goto dD
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = tJ
	if tJ != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
dD:
	EL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	EM = m.G32
	if EL == EM {
		goto ig
	}
	cr = 0
	dy = L
	tO = -2147483647
	tP = b + 32
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cr
	dz = Fn11792(m, dy, tP, tO)
	a = m.M
	if cr == 0 {
		goto aS
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < tQ {
		goto aS
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = tR
	if tR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aS:
	tS = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < tS {
		goto dE
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = tT
	if tT != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
dE:
	tU = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < tU {
		goto dF
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = tV
	if tV != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
dF:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dA
	if dz == dA {
		aD = dA
		aE = dA
		aF = dA
		goto t
	}
	dB = 0
	EN = m.G5
	Fn11833(m, dz, dB, dB, EN)
	a = m.M
	tW = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < tW {
		ft = dB
		goto K
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = tX
	if tX != 0 {
		ft = dB
		goto K
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	ft = dB
	goto K
ig:
	fs = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(L)+12))
	tK = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < tK {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = tK + 1
ii:
	tL = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < tL {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = tL + 1
ij:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fs
	tM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < tM {
		goto dG
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = tN
	if tN != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
dG:
	cr = ju
	dy = fs
	tO = 2
	tP = b + 28
	goto ih
ic:
	jv = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ub = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < ub {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = ub + 1
ik:
	dD = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if dD != 0 {
		goto il
	}
	jw = 0
dH:
	cs = jv
	ct = jw
	jx = aG
	goto id
il:
	uc = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < uc {
		jw = dD
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = uc + 1
	jw = dD
	goto dH
}
