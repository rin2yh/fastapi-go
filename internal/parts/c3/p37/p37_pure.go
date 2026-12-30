//go:build !arm64 && !amd64

package p37

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p36"
	"unsafe"
)

func Fn1142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var eW, rb, b, g2, rc, eX, rd, cc, g3, g4, re, rf, rg, g5, U, g6 int32
	var rh, eY, ri, cd, g7, g8, rj, rk, rl, g9, aa, ha, rm, eZ, rn, ce int32
	var hb, hc, ro, rp, rq, hd, e0, a8, he, hf, hg, hh, rr, rs, rt, ru int32
	var aG, e1, hi, hj, hk, F, hl, hm, hn, ho, rv, hp, rw, hq, rx, ry int32
	var c4, e2, rz, rA, c5, e3, hr, hs, ht, hu, cf, hv, hw, hx, c, c6 int32
	var hy, hz, hA, hB, e4, hC, hD, hE, hF, hG, d, hH, hI, bP, e, hJ int32
	var hK, z, hL, rB, e5, rC, cg, hM, hN, rD, rE, rF, hO, e6, v, rG int32
	var hP, rH, hQ, rI, rJ, aH, hR, hS, rK, rL, rM, ab, hT, aw, rN, rO int32
	var rP, rQ, hU, rR, hV, rS, rT, bQ, hW, rU, hX, hY, rV, e7, rW, rX int32
	var rY, rZ, f, hZ, r0, h0, r1, h1, r2, r3, H, c7, e8, r4, r5, h2 int32
	var r6, r7, r8, r9, h3, sa, sb, h4, sc, h5, h6, h7, h8, a9, h9, sd int32
	var ia, se, sf, e9, fa, ib, ic, sg, c8, c9, ch, fb, fc, sh, L, id int32
	var ie, ig, ih, fd, ii, ba, x, y, i, l, j, g, Y, si, ac, ij int32
	var ik, il, w, im, in, io, sj, fe, sk, ci, ip, iq, sl, sm, sn, ir int32
	var ff, cj, da, is, it, iu, iv, so, iw, sp, ix, sq, sr, V, iy, ss int32
	var st, fg, iz, fh, su, db, fi, iA, iB, iC, N, iD, iE, sv, fj, sw int32
	var ck, iF, iG, sx, sy, sz, iH, W, iI, sA, fk, sB, cl, iJ, iK, sC int32
	var sD, sE, iL, ad, sF, iM, sG, iN, sH, sI, bR, dc, sJ, sK, fl, fm int32
	var iO, iP, iQ, iR, iS, iT, bS, cm, cn, iU, iV, iW, iX, iY, iZ, i0 int32
	var sL, sM, sN, dd, fn, i1, i2, i3, i4, i5, co, i6, i7, sO, de, i8 int32
	var i9, ja, jb, jc, jd, cp, ax, sP, sQ, sR, sS, je, jf, jg, jh, ji int32
	var jj, jk, sT, fo, sU, cq, jl, jm, jn, sV, sW, sX, jo, ae, sY, jp int32
	var sZ, jq, s0, s1, df, jr, js, s2, s3, fp, fq, jt, ju, jv, jw, cr int32
	var bT, jx, jy, s4, jz, jA, fr, jB, jC, jD, jE, cs, Z, jF, jG, fs int32
	var jH, s5, s6, jI, jJ, jK, jL, dg, s7, jM, J, dh, ft, O, ay, bb int32
	var s8, s9, jN, ta, fu, jO, fv, jP, jQ, fw, di, fx, jR, tb, tc, td int32
	var jS, jT, jU, jV, jW, te, jX, jY, fy, jZ, j0, P, dj, j1, j2, j3 int32
	var j4, j5, j6, j7, tf, tg, th, ti, dk, fz, fA, j8, tj, fB, tk, ct int32
	var j9, ka, tl, tm, tn, kb, af, kc, kd, ke, kf, to, tp, tq, tr, bc int32
	var ts, tt, fC, fD, kg, kh, ki, kj, kk, cu, bU, kl, tu, bV, km, kn int32
	var ko, kp, kq, kr, ks, dl, dm, tv, kt, ku, kv, kw, kx, ky, X, tw int32
	var tx, ty, tz, kz, kA, kB, tA, dn, tB, kC, tC, tD, fE, tE, kD, tF int32
	var tG, fF, fG, kE, kF, tH, tI, tJ, fH, kG, kH, fI, tK, tL, tM, kI int32
	var tN, tO, tP, kJ, kK, tQ, kL, tR, kM, tS, tT, Q, kN, kO, R, tU int32
	var tV, tW, tX, kP, tY, kQ, tZ, t0, do, kR, kS, az, kT, kU, kV, kW int32
	var t1, t2, t3, t4, aA, kX, kY, kZ, k0, t5, fJ, t6, cv, k1, k2, t7 int32
	var t8, t9, k3, aB, ua, ub, fK, fL, k4, k5, k6, k7, cw, bW, k8, k9 int32
	var uc, ud, la, lb, lc, ld, fM, aI, le, lf, lg, ue, uf, lh, ug, uh int32
	var ui, bd, li, uj, lj, lk, ll, lm, ln, lo, lp, n, o, p, q, r int32
	var s, t, h, lq, uk, ul, lr, ls, lt, dp, um, lu, fN, k, dq, un int32
	var uo, up, lv, dr, be, A, aC, B, C, uq, ur, lw, us, fO, lx, fP int32
	var ly, lz, fQ, ds, fR, lA, ut, uu, uv, lB, lC, lD, uw, lE, lF, lG int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, fS, lP, cx, ux, fT, lQ, lR, cy int32
	var lS, lT, lU, lV, G, lW, lX, lY, lZ, uy, fU, uz, cz, l7, l8, uA int32
	var uB, uC, l9, aD, uD, uE, fV, fW, ma, mb, mc, md, bX, bf, me, mf int32
	var uF, cA, mg, uG, mh, mi, fX, mj, mk, ml, mm, D, mn, mo, mp, mq int32
	var uH, uI, mr, ms, dt, mt, uJ, fY, fZ, mu, uK, mv, f0, mw, mx, cB int32
	var uL, uM, uN, uO, f1, my, mz, mA, uP, uQ, uR, du, mB, f2, mC, f3 int32
	var mD, mE, mF, f4, f5, f6, mG, mH, dv, S, mI, mJ, mK, uS, uT, dw int32
	var bg, mL, uU, uV, cC, mM, uW, uX, mN, mO, T, aE, mP, mQ, bY, mR int32
	var mS, mT, mU, mV, uY, cD, mW, mX, mY, mZ, m0, f7, uZ, u0, m1, m2 int32
	var u1, u2, m3, u3, u4, u5, bh, m4, dx, dy, m5, m6, m7, m8, u, m9 int32
	var u6, bZ, f8, u7, u8, bi, na, nb, nc, nd, f9, aJ, ne, u9, va, vb int32
	var ga, vc, vd, ve, aF, vf, vg, vh, vi, vj, gb, nf, ng, nh, ni, nj int32
	var nk, nl, nm, nn, no, vk, vl, np, nq, nr, vm, cE, ns, nt, nu, dz int32
	var nv, vn, vo, vp, cF, nw, nx, gc, gd, ny, nz, nA, nB, nC, nD, nE int32
	var nF, nG, nH, nI, nJ, nK, nL, nM, dA, nN, dB, dC, ge, gf, nO, nP int32
	var nQ, vq, vr, vs, vt, vu, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, nR int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var nS, nT, aK, gg, aL, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4 int32
	var n5, n6, aM, n7, n8, n9, b0, b1, b2, b3, gh, oa, ob, oc, od, oe int32
	var of, gi, b4, b5, b6, b7, b8, cG, cH, cI, og, cJ, cK, cL, cM, oh int32
	var oi, oj, ok, ol, cN, gj, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, b9, d7, d8, om, on, a6, gk, ca int32
	var vv, vw, d9, gl, oo, op, oq, or, bt, os, cO, ot, vx, a7, ou, ov int32
	var ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL int32
	var oM, oN, I, K, E, gm, oO, oP, oQ, oR, gn, gp, gq, gr, gs, cP int32
	var cQ, cR, cS, cT, cU, ea, eb, ec, ed, ee, ef, eg, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2 int32
	var o3, o4, o5, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi int32
	var pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px, py int32
	var pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO int32
	var pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4 int32
	var p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk int32
	var ql, qm, qn, cb, bu, bv, bw, eh, ei, ej, bx, ek, el, em, en, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, by, ez, qo, qp, qq, qr int32
	var qs, qt, eA, qu, qv, qw, qx, qy, qz, qA, qB, qC, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, qD, qE, eU, eV, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO int32
	var qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4 int32
	var q5, q6, q7, q8, q9, ra int32
	_, _, _, _ = r8, uO, uR, vu
	eW = 0
	rb = m.G0
	b = rb - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eW
	g2 = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[0])))
	eX = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[1])))
	rd = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, rc, eX, rd)
	a = m.M
	if cc == eW {
		goto cq
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < g3 {
		U = cc
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = g3 + 1
	U = cc
aw:
	g6 = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[0])))
	eY = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[2])))
	ri = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, rh, eY, ri)
	a = m.M
	if cd == 0 {
		goto cr
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < g7 {
		aa = cd
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = g7 + 1
	aa = cd
ax:
	ha = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[0])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[3])))
	rn = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, rm, eZ, rn)
	a = m.M
	if ce == 0 {
		goto cs
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hb {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = hb + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ce
	a8 = ce
cu:
	he = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+52))
	hg = *(*int32)(unsafe.Add(a, uint32(he)+56))
	if hg == 0 {
		goto ay
	}
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	if hh == 0 {
		goto ay
	}
	rr = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, aa, a8)
	a = m.M
	aG = rr
az:
	e1 = 697
	if aG != 0 {
		goto cv
	}
	hi = e1
cw:
	hj = 0
	hk = hi
cx:
	F = 0
	pH = U
	pI = aa
	pJ = F
	pK = hj
	pL = hk
	pM = F
	pN = F
	pO = F
	pP = F
	pQ = F
	pR = F
	pS = F
	pT = F
	pU = F
	pV = F
	pW = F
	pX = F
	pY = F
	pZ = F
	p0 = F
cy:
	p1 = b
	p2 = pH
	p3 = 0
	p4 = pI
	p5 = pJ
	p6 = pK
	p7 = pL
	p8 = pM
	p9 = pN
	qa = pO
	qb = pP
	qc = pQ
	qd = pR
	qe = pS
	qf = pT
	qg = pU
	qh = pV
	qi = pW
	qj = pX
	qk = pY
	ql = pZ
	qm = p0
cz:
	qn = 0
	cb = p1
	bu = p2
	bv = p3
	bw = p4
	eh = p5
	ei = p6
	ej = p7
	bx = qn
	ek = p8
	el = p9
	em = qa
	en = qb
	eo = qc
	ep = qd
	eq = qe
	er = qf
	es = qg
	et = qh
	eu = qi
	ev = qj
	ew = qk
	ex = ql
	ey = qm
	by = qn
u:
	ez = *(*int32)(unsafe.Add(a, uint32(cb)+108))
	if ez == 0 {
		goto v
	}
	qo = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < qo {
		goto v
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = qp
	if qp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
v:
	if bu == 0 {
		goto w
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < qq {
		goto w
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = qr
	if qr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
w:
	if bw == 0 {
		goto x
	}
	qs = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < qs {
		goto x
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = qt
	if qt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
x:
	eA = *(*int32)(unsafe.Add(a, uint32(cb)+104))
	if eA == 0 {
		goto y
	}
	qu = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < qu {
		goto y
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = qv
	if qv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
y:
	if bv == 0 {
		goto z
	}
	qw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < qw {
		goto z
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = qx
	if qx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
z:
	if by == 0 {
		goto A
	}
	qy = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < qy {
		goto A
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = qz
	if qz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
A:
	if bx == 0 {
		goto B
	}
	qA = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < qA {
		goto B
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = qB
	if qB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
B:
	qC = m.G1
	Fn956(m, qC+69268, ej, qC+2608)
	a = m.M
	gJ = cb
	gK = 0
	gL = eh
	gM = ei
	gN = ek
	gO = el
	gP = em
	gQ = en
	gR = eo
	gS = ep
	gT = eq
	gU = er
	gV = es
	gW = et
	gX = eu
	gY = ev
	gZ = ew
	g0 = ex
	g1 = ey
cA:
	if gM == 0 {
		eU = gJ
		eV = gK
		bz = gL
		bA = gN
		bB = gO
		bC = gP
		bD = gQ
		bE = gR
		bF = gS
		bG = gT
		bH = gU
		bI = gV
		bJ = gW
		bK = gX
		bL = gY
		bM = gZ
		bN = g0
		bO = g1
		goto C
	}
	eB = gJ
	eC = gK
	eD = gL
	eE = gM
	eF = gN
	eG = gO
	eH = gP
	eI = gQ
	eJ = gR
	eK = gS
	eL = gT
	eM = gU
	eN = gV
	eO = gW
	eP = gX
	eQ = gY
	eR = gZ
	eS = g0
	eT = g1
cB:
	qD = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < qD {
		eU = eB
		eV = eC
		bz = eD
		bA = eF
		bB = eG
		bC = eH
		bD = eI
		bE = eJ
		bF = eK
		bG = eL
		bH = eM
		bI = eN
		bJ = eO
		bK = eP
		bL = eQ
		bM = eR
		bN = eS
		bO = eT
		goto C
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = qE
	if qE != 0 {
		eU = eB
		eV = eC
		bz = eD
		bA = eF
		bB = eG
		bC = eH
		bD = eI
		bE = eJ
		bF = eK
		bG = eL
		bH = eM
		bI = eN
		bJ = eO
		bK = eP
		bL = eQ
		bM = eR
		bN = eS
		bO = eT
		goto C
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	eU = eB
	eV = eC
	bz = eD
	bA = eF
	bB = eG
	bC = eH
	bD = eI
	bE = eJ
	bF = eK
	bG = eL
	bH = eM
	bI = eN
	bJ = eO
	bK = eP
	bL = eQ
	bM = eR
	bN = eS
	bO = eT
C:
	if bA == 0 {
		goto D
	}
	qF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qF {
		goto D
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qG
	if qG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
D:
	if bB == 0 {
		goto E
	}
	qH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < qH {
		goto E
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = qI
	if qI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
E:
	if bC == 0 {
		goto F
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qJ {
		goto F
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = qK
	if qK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
F:
	if bD == 0 {
		goto G
	}
	qL = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < qL {
		goto G
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qM
	if qM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
G:
	if bE == 0 {
		goto H
	}
	qN = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < qN {
		goto H
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = qO
	if qO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
H:
	if bF == 0 {
		goto I
	}
	qP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < qP {
		goto I
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = qQ
	if qQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
I:
	if bG == 0 {
		goto J
	}
	qR = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qR {
		goto J
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qS
	if qS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
J:
	if bH == 0 {
		goto K
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qT {
		goto K
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = qU
	if qU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	if bI == 0 {
		goto L
	}
	qV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qV {
		goto L
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = qW
	if qW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
L:
	if bJ == 0 {
		goto M
	}
	qX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < qX {
		goto M
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = qY
	if qY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
M:
	if bK == 0 {
		goto N
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < qZ {
		goto N
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = q0
	if q0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
N:
	if bL == 0 {
		goto O
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < q1 {
		goto O
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = q2
	if q2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
O:
	if bM == 0 {
		goto P
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < q3 {
		goto P
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = q4
	if q4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
P:
	if bz == 0 {
		goto Q
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < q5 {
		goto Q
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = q6
	if q6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
Q:
	if bN == 0 {
		goto R
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < q7 {
		goto R
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = q8
	if q8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
R:
	if bO == 0 {
		goto S
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < q9 {
		goto S
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ra
	if ra != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
S:
	m.G0 = eU + 112
	return eV
aA:
	pH = po
	pI = 0
	pJ = pp
	pK = pq
	pL = pr
	pM = ps
	pN = pt
	pO = pu
	pP = pv
	pQ = pw
	pR = px
	pS = py
	pT = pz
	pU = pA
	pV = pB
	pW = pC
	pX = pD
	pY = pE
	pZ = pF
	p0 = pG
	goto cy
aB:
	po = 0
	pp = o6
	pq = o7
	pr = o8
	ps = o9
	pt = pa
	pu = pb
	pv = pc
	pw = pd
	px = pe
	py = pf
	pz = pg
	pA = ph
	pB = pi
	pC = pj
	pD = pk
	pE = pl
	pF = pm
	pG = pn
	goto aA
T:
	gI = 0
	o6 = gI
	o7 = gt
	o8 = gu
	o9 = gv
	pa = gw
	pb = gx
	pc = gy
	pd = gz
	pe = gA
	pf = gB
	pg = gC
	ph = gD
	pi = gE
	pj = gF
	pk = gG
	pl = gH
	pm = gI
	pn = gI
	goto aB
aC:
	o5 = 0
	gt = oS
	gu = oT
	gv = oU
	gw = oV
	gx = oW
	gy = oX
	gz = oY
	gA = oZ
	gB = o0
	gC = o1
	gD = o2
	gE = o3
	gF = o4
	gG = o5
	gH = o5
	goto T
e:
	c3 = 0
	oS = cV
	oT = cW
	oU = cX
	oV = cY
	oW = cZ
	oX = c0
	oY = c1
	oZ = c2
	o0 = c3
	o1 = c3
	o2 = c3
	o3 = c3
	o4 = c3
	goto aC
j:
	cV = ea
	cW = eb
	cX = ec
	cY = ed
	cZ = ee
	c0 = ef
	c1 = eg
	c2 = 0
	goto e
f:
	ea = cP
	eb = cQ
	ec = cR
	ed = cS
	ee = cT
	ef = cU
	eg = 0
	goto j
U:
	cP = gn
	cQ = gp
	cR = gq
	cS = gr
	cT = gs
	cU = 0
	goto f
aD:
	gn = oO
	gp = oP
	gq = oQ
	gr = oR
	gs = 0
	goto U
aE:
	gm = 0
	oO = gm
	oP = 697
	oQ = gm
	oR = gm
	goto aD
cq:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto cC
	}
	re = m.G17
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = m.Env.PyErr_GivenExceptionMatches(m, g4, rf)
	a = m.M
	if rg == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	g5 = Fn959(m, eX)
	a = m.M
	if g5 == 0 {
		goto aE
	}
	U = g5
	goto aw
aF:
	E = 0
	po = U
	pp = E
	pq = E
	pr = 697
	ps = E
	pt = E
	pu = E
	pv = E
	pw = E
	px = E
	py = E
	pz = E
	pA = E
	pB = E
	pC = E
	pD = E
	pE = E
	pF = E
	pG = E
	goto aA
cr:
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto cD
	}
	rj = m.G17
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	rl = m.Env.PyErr_GivenExceptionMatches(m, g8, rk)
	a = m.M
	if rl == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	g9 = Fn959(m, eY)
	a = m.M
	if g9 == 0 {
		goto aF
	}
	aa = g9
	goto ax
cv:
	hl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hl {
		goto aG
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hm
	if hm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	hn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hn {
		goto aH
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ho
	if ho != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aH:
	rv = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[4])))
	rw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(rw)+72))
	if hq == 0 {
		goto cE
	}
	rx = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, l0, hp)
	a = m.M
	c4 = rx
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c4
	if c4 != 0 {
		goto cG
	}
	e2 = 0
	oI = U
	oJ = aG
	oK = e2
	oL = e1
	oM = e2
	oN = e2
cH:
	I = 0
	p1 = b
	p2 = oI
	p3 = oJ
	p4 = I
	p5 = I
	p6 = oK
	p7 = oL
	p8 = oM
	p9 = oN
	qa = I
	qb = I
	qc = I
	qd = I
	qe = I
	qf = I
	qg = I
	qh = I
	qi = I
	qj = I
	qk = I
	ql = I
	qm = I
	goto cz
cs:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto aI
	}
	ro = m.G17
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	rq = m.Env.PyErr_GivenExceptionMatches(m, hc, rp)
	a = m.M
	if rq != 0 {
		goto cI
	}
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hd
	hj = hd
	hk = 697
	goto cx
aI:
	e0 = Fn959(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e0
	if e0 != 0 {
		a8 = e0
		goto cu
	}
	hi = 697
	goto cw
cI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
ay:
	if hf == 0 {
		goto cJ
	}
	rs = *(*int32)(unsafe.Add(a, uint32(hf)+12))
	if rs != 0 {
		rt = Fn960(m, aa, a8)
		a = m.M
		aG = rt
		goto az
	}
cJ:
	ru = Fn961(m, aa, a8)
	a = m.M
	aG = ru
	goto az
cE:
	ry = m.Env.PyObject_GetAttr(m, l0, hp)
	a = m.M
	c4 = ry
	goto cF
cK:
	K = 0
	eB = b
	eC = ov
	eD = K
	eE = c
	eF = d
	eG = e
	eH = K
	eI = K
	eJ = K
	eK = K
	eL = K
	eM = K
	eN = K
	eO = K
	eP = K
	eQ = K
	eR = K
	eS = K
	eT = K
	goto cB
cG:
	rz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	rA = m.G28
	if rz == rA {
		goto cL
	}
	cf = U
	hv = b + 68
	hw = 0
	hx = -2147483646
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hw
	c = Fn966(m, cf, hv, hx)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c6 == 0 {
		goto V
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hy {
		goto V
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = hz
	if hz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hA {
		goto aJ
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hB
	if hB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aJ:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hC = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < hC {
		goto aK
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = hD
	if hD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
aK:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hF {
		goto aL
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hG
	if hG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aL:
	if c != 0 {
		goto cN
	}
	hH = 0
	hI = e1
cO:
	oO = hH
	oP = hI
	oQ = 0
	oR = hE
	goto aD
cL:
	c5 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c5
	e3 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hr {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hr + 1
cP:
	hs = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < hs {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = hs + 1
cQ:
	ht = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ht {
		goto aM
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hu
	if hu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	cf = e3
	hv = b + 64
	hw = c5
	hx = 3
	goto cM
cR:
	bP = 0
	e = m.Env.PySet_New(m, bP)
	a = m.M
	if e != 0 {
		goto cS
	}
	hJ = 0
	cP = c
	cQ = 699
	cR = d
	cS = hJ
	cT = hJ
	cU = bP
	goto f
cN:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto cR
	}
	hH = c
	hI = 698
	goto cO
cS:
	hK = m.Env.PyObject_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hK
	z = 0
	switch hK + 1 {
	case 0:
		cb = b
		bu = z
		bv = z
		bw = z
		eh = z
		ei = c
		ej = 700
		bx = z
		ek = d
		el = e
		em = z
		en = bP
		eo = z
		ep = z
		eq = z
		er = z
		es = z
		et = z
		eu = z
		ev = z
		ew = z
		ex = z
		ey = z
		by = z
		goto u
	default:
	case 2:
		goto cT
	}
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto cU
	}
	cP = c
	cQ = 711
	cR = d
	cS = e
	cT = 0
	cU = bP
	goto f
aN:
	gk = 0
	ca = Fn1091(m, c, gk, gk)
	a = m.M
	if ca != 0 {
		goto cV
	}
	gn = c
	gp = 702
	gq = d
	gr = e
	gs = gk
	goto U
cT:
	hL = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[0])))
	e5 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[5])))
	rC = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, rB, e5, rC)
	a = m.M
	if cg == 0 {
		goto cW
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hM {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hM + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	a6 = cg
	goto aN
cW:
	hN = m.Env.PyErr_Occurred(m)
	a = m.M
	if hN == 0 {
		goto aO
	}
	rD = m.G17
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	rF = m.Env.PyErr_GivenExceptionMatches(m, hN, rE)
	a = m.M
	if rF != 0 {
		goto cY
	}
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hO
	gn = c
	gp = 701
	gq = d
	gr = e
	gs = hO
	goto U
aO:
	e6 = Fn959(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e6
	if e6 != 0 {
		a6 = e6
		goto aN
	}
	cP = c
	cQ = 701
	cR = d
	cS = e
	cT = 0
	cU = bP
	goto f
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cU:
	rG = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[6])))
	rH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(rH)+72))
	if hQ == 0 {
		goto cZ
	}
	rI = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, l0, hP)
	a = m.M
	aH = rI
c0:
	if aH != 0 {
		goto c1
	}
	cP = c
	cQ = 713
	cR = d
	cS = e
	cT = v
	cU = bP
	goto f
cZ:
	rJ = m.Env.PyObject_GetAttr(m, l0, hP)
	a = m.M
	aH = rJ
	goto c0
c1:
	hR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hR {
		goto aP
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hS
	if hS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aP:
	rK = m.G5
	rL = m.G23
	rM = m.G24
	if aH == rK {
		goto c2
	}
	ab = rL
c3:
	hT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hT {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = hT + 1
c4:
	aw = 0
	rN = m.G5
	if aH == rN {
		n = aw
		o = aw
		p = aw
		q = aw
		r = aw
		s = aw
		t = aw
		goto k
	}
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[7])))
	if rP == 0 {
		goto aQ
	}
	rQ = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[8])))
	rR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(rR)+72))
	if hV == 0 {
		goto c5
	}
	rS = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, l0, hU)
	a = m.M
	bQ = rS
c6:
	hW = 715
	rU = m.G23
	if bQ != 0 {
		goto c7
	}
	ea = c
	eb = hW
	ec = d
	ed = e
	ee = v
	ef = rU
	eg = 0
	goto j
c2:
	ab = rM
	goto c3
c8:
	cb = b
	bu = aO
	bv = aP
	bw = 0
	eh = aQ
	ei = c
	ej = aR
	bx = aS
	ek = d
	el = e
	em = v
	en = ab
	eo = aT
	ep = aU
	eq = a3
	er = aV
	es = aZ
	et = aW
	eu = aX
	ev = aY
	ew = a2
	ex = a5
	ey = a4
	by = a1
	goto u
l:
	om = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < om {
		goto aR
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = on
	if on != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aR:
	cb = b
	bu = dS
	bv = dT
	bw = 0
	eh = dU
	ei = c
	ej = dV
	bx = dW
	ek = d
	el = e
	em = v
	en = ab
	eo = dX
	ep = dY
	eq = dZ
	er = d0
	es = d1
	et = d2
	eu = d3
	ev = d4
	ew = d8
	ex = d5
	ey = d6
	by = d7
	goto u
b:
	if a0 == 0 {
		goto c8
	}
	dS = aO
	dT = aP
	dU = aQ
	dV = aR
	dW = aS
	dX = aT
	dY = aU
	dZ = a3
	d0 = aV
	d1 = aZ
	d2 = aW
	d3 = aX
	d4 = aY
	d5 = a5
	d6 = a4
	b9 = a0
	d7 = a1
	d8 = a2
	goto l
W:
	aN = 0
	aO = aN
	aP = aN
	aQ = aN
	aR = gj
	aS = da
	aT = f
	aU = ac
	aV = i
	aW = j
	aX = g
	aY = aN
	aZ = l
	a0 = L
	a1 = aN
	a2 = aN
	a3 = w
	a4 = aN
	a5 = aN
	goto b
aS:
	cN = 0
	aO = oh
	aP = oi
	aQ = cN
	aR = oj
	aS = ok
	aT = f
	aU = N
	aV = i
	aW = j
	aX = g
	aY = cN
	aZ = l
	a0 = L
	a1 = ol
	a2 = cN
	a3 = w
	a4 = cN
	a5 = cN
	goto b
g:
	oh = 0
	oi = cJ
	oj = cK
	ok = cL
	ol = cM
	goto aS
h:
	og = 0
	cJ = og
	cK = cH
	cL = cI
	cM = og
	goto g
aT:
	cH = 723
	cI = da
	goto h
aU:
	cJ = W
	cK = 723
	cL = da
	cM = 0
	goto g
aV:
	cH = 724
	cI = cp
	goto h
d:
	cG = 0
	aO = b4
	aP = b5
	aQ = cG
	aR = b6
	aS = b7
	aT = f
	aU = N
	aV = Z
	aW = j
	aX = g
	aY = cG
	aZ = l
	a0 = L
	a1 = b8
	a2 = cG
	a3 = w
	a4 = cG
	a5 = cG
	goto b
aW:
	gi = 0
	b4 = gi
	b5 = gi
	b6 = oe
	b7 = of
	b8 = gi
	goto d
aX:
	oe = 725
	of = od
	goto aW
c9:
	oc = 0
	b4 = dg
	b5 = oc
	b6 = jL
	b7 = cs
	b8 = oc
	goto d
m:
	gh = 0
	oa = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oa {
		b4 = J
		b5 = b0
		b6 = b2
		b7 = b3
		b8 = gh
		goto d
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ob
	if ob != 0 {
		b4 = J
		b5 = b0
		b6 = b2
		b7 = b3
		b8 = gh
		goto d
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	b4 = J
	b5 = b0
	b6 = b2
	b7 = b3
	b8 = gh
	goto d
X:
	b0 = fA
	b1 = P
	b2 = fz
	b3 = 0
	goto m
aY:
	b0 = n7
	b1 = P
	b2 = n8
	b3 = n9
	goto m
aZ:
	aM = 0
	aO = aM
	aP = aM
	aQ = aM
	aR = n5
	aS = R
	aT = f
	aU = N
	aV = i
	aW = j
	aX = g
	aY = aM
	aZ = n6
	a0 = L
	a1 = aM
	a2 = aM
	a3 = w
	a4 = aM
	a5 = aM
	goto b
a0:
	aO = nU
	aP = nV
	aQ = nW
	aR = nX
	aS = nY
	aT = f
	aU = N
	aV = i
	aW = aA
	aX = nZ
	aY = n0
	aZ = az
	a0 = L
	a1 = n1
	a2 = n2
	a3 = w
	a4 = n3
	a5 = n4
	goto b
Y:
	aL = 0
	nU = aL
	nV = aL
	nW = aL
	nX = 737
	nY = gg
	nZ = g
	n0 = aL
	n1 = aL
	n2 = aL
	n3 = aL
	n4 = aL
	goto a0
a1:
	aK = 0
	nU = aK
	nV = aK
	nW = aK
	nX = 738
	nY = nT
	nZ = aI
	n0 = aK
	n1 = aK
	n2 = aK
	n3 = aK
	n4 = aK
	goto a0
a:
	nS = 0
	dS = ag
	dT = ah
	dU = ai
	dV = aj
	dW = nS
	dX = ak
	dY = al
	dZ = am
	d0 = an
	d1 = ao
	d2 = ap
	d3 = aq
	d4 = ar
	d5 = as
	d6 = at
	b9 = au
	d7 = nS
	d8 = av
	goto l
n:
	nR = 0
	ag = nR
	ah = nR
	ai = dE
	aj = dF
	ak = dG
	al = dH
	am = dI
	an = dJ
	ao = dK
	ap = dL
	aq = dM
	ar = dN
	as = dO
	at = dP
	au = dQ
	av = dR
	goto a
c:
	dD = 0
	dE = dD
	dF = bj
	dG = bk
	dH = bl
	dI = bm
	dJ = bn
	dK = bo
	dL = bp
	dM = bq
	dN = br
	dO = dD
	dP = dD
	dQ = bs
	dR = dD
	goto n
k:
	h = m.Env.PyList_New(m, int32(0))
	a = m.M
	if h != 0 {
		goto da
	}
	gt = c
	gu = 745
	gv = d
	gw = e
	gx = v
	gy = ab
	gz = n
	gA = o
	gB = p
	gC = q
	gD = r
	gE = s
	gF = t
	gG = 0
	gH = aw
	goto T
aQ:
	rZ = m.G23
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto db
	}
	ea = c
	eb = 717
	ec = d
	ed = e
	ee = v
	ef = rZ
	eg = 0
	goto j
c5:
	rT = m.Env.PyObject_GetAttr(m, l0, hU)
	a = m.M
	bQ = rT
	goto c6
c7:
	hX = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hX {
		goto a2
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hY
	if hY != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
a2:
	rV = m.G5
	if bQ != rV {
		goto aQ
	}
	e7 = 0
	rW = m.G44
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	Fn993(m, rX, e7, e7)
	a = m.M
	rY = m.G23
	ea = c
	eb = hW
	ec = d
	ed = e
	ee = v
	ef = rY
	eg = e7
	goto j
db:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hZ
	r0 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[8])))
	r1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(r1)+72))
	if h1 == hZ {
		goto dc
	}
	r2 = m.T0[h1].(func(*base.Module, int32, int32) int32)(m, l0, h0)
	a = m.M
	H = r2
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	c7 = 719
	e8 = 0
	r4 = m.G23
	if H != 0 {
		goto de
	}
	cV = c
	cW = c7
	cX = d
	cY = e
	cZ = v
	c0 = r4
	c1 = f
	c2 = e8
	goto e
dc:
	r3 = m.Env.PyObject_GetAttr(m, l0, h0)
	a = m.M
	H = r3
	goto dd
de:
	r5 = m.G5
	if H == r5 {
		h2 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = h2 + 16104
		r6 = m.G4
		r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
		r8 = m.Env.PyErr_Format(m, r7, h2+102649, b+48)
		a = m.M
		r9 = m.G23
		cV = c
		cW = c7
		cX = d
		cY = e
		cZ = v
		c0 = r9
		c1 = f
		c2 = e8
		goto e
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	sa = m.G9
	sb = m.G1
	if h3 == sa {
		goto df
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[9])))
	sc = m.G33
	if h3 != sc {
		goto dg
	}
df:
	h5 = m.Env.PyDict_Size(m, H)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if h6 <= 1073741823 {
		goto dh
	}
	ch = H
	fb = h5
	fc = 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	sh = m.G23
	if ch != 0 {
		L = ch
		id = fb
		ie = fc
		goto a4
	}
	cV = c
	cW = c7
	cX = d
	cY = e
	cZ = v
	c0 = sh
	c1 = f
	c2 = e8
	goto e
a4:
	ig = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ig {
		goto a5
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ih
	if ih != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a5:
	fd = b + 68
	ii = b + 64 | 4
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	x = ba
	y = ba
	i = ba
	l = ba
	j = ba
	g = ba
i:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	si = Fn1114(m, L, id, b+100, b+108, b+104, ie)
	a = m.M
	switch si + 1 {
	case 0:
		dS = Y
		dT = Y
		dU = Y
		dV = 719
		dW = Y
		dX = f
		dY = x
		dZ = y
		d0 = i
		d1 = l
		d2 = j
		d3 = g
		d4 = Y
		d5 = Y
		d6 = Y
		b9 = L
		d7 = Y
		d8 = Y
		goto l
	case 1:
		goto di
	default:
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto Z
	}
	ij = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ij {
		goto Z
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ik
	if ik != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = il
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == il {
		goto aa
	}
	im = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < im {
		goto aa
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = in
	if in != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	io = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[0])))
	fe = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[10])))
	sk = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, sj, fe, sk)
	a = m.M
	if ci == 0 {
		goto dj
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ip {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ip + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = ci
dl:
	da = 0
	is = m.Env.PyObject_IsInstance(m, ac, cj)
	a = m.M
	if is != -1 {
		goto dm
	}
	gj = 720
	goto W
a6:
	L = a9
	id = 0
	ie = h8
	goto a4
dg:
	if h4 == 0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	h8 = 0
	a9 = m.Env.PyObject_VectorcallMethod(m, h4, b+64, int32(-2147483647), h8)
	a = m.M
	if a9 != 0 {
		goto do
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h9
	sd = m.G23
	cV = c
	cW = c7
	cX = d
	cY = e
	cZ = v
	c0 = sd
	c1 = f
	c2 = h9
	goto e
dh:
	h7 = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = h6 + h7
	ch = H
	fb = h5
	fc = h7
	goto a3
o:
	ch = c8
	fb = c9
	fc = 0
	goto a3
dn:
	sg = m.Env.PyObject_GetIter(m, H)
	a = m.M
	c8 = sg
	c9 = 0
	goto o
do:
	ia = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	se = m.G29
	if ia == se {
		goto a6
	}
	sf = m.G12
	if ia == sf {
		goto a6
	}
	e9 = m.Env.PyObject_GetIter(m, a9)
	a = m.M
	fa = 0
	ib = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ib {
		c8 = e9
		c9 = fa
		goto o
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ic
	if ic != 0 {
		c8 = e9
		c9 = fa
		goto o
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	c8 = e9
	c9 = fa
	goto o
a7:
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
	x = N
	y = w
	i = lm
	l = lo
	j = ll
	g = lp
	goto i
dp:
	tQ = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[11])))
	tR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(tR)+72))
	if kM == 0 {
		goto dq
	}
	tS = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, w, kL)
	a = m.M
	Q = tS
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	if Q != 0 {
		goto ds
	}
	cH = 732
	cI = cp
	goto h
di:
	kx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kx {
		goto a8
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ky
	if ky != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a8:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X != 0 {
		goto dt
	}
	oS = c
	oT = 741
	oU = d
	oV = e
	oW = v
	oX = ab
	oY = f
	oZ = x
	o0 = y
	o1 = i
	o2 = l
	o3 = j
	o4 = g
	goto aC
dm:
	iu = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iu {
		goto a9
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iv
	if iv != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a9:
	if is != 0 {
		goto du
	}
	N = ac
dv:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iD
	iE = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[0])))
	fj = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[12])))
	sw = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, sv, fj, sw)
	a = m.M
	if ck == iD {
		goto dw
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iF {
		W = ck
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = iF + 1
	W = ck
ba:
	iI = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[0])))
	fk = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[13])))
	sB = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, sA, fk, sB)
	a = m.M
	if cl == 0 {
		goto dx
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iJ {
		ad = cl
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = iJ + 1
	ad = cl
bb:
	sF = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[11])))
	sG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(sG)+72))
	if iN == 0 {
		goto dy
	}
	sH = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, w, iM)
	a = m.M
	bR = sH
dz:
	dc = 723
	if bR == 0 {
		cJ = W
		cK = dc
		cL = da
		cM = ad
		goto g
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	sK = m.G28
	if sJ == sK {
		goto dA
	}
	iS = fd
	iT = -2147483647
	bS = 0
	cm = ad
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	cn = Fn966(m, cm, iS, iT)
	a = m.M
	if bS == 0 {
		goto ab
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iU {
		goto ab
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iV
	if iV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ab:
	iW = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iW {
		goto bc
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iX
	if iX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bc:
	iY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iY {
		goto bd
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iZ
	if iZ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bd:
	if cn != 0 {
		goto dC
	}
	i0 = 0
	cJ = W
	cK = dc
	cL = i0
	cM = i0
	goto g
be:
	bj = 720
	bk = f
	bl = ac
	bm = w
	bn = i
	bo = l
	bp = j
	bq = g
	br = it
	bs = L
	goto c
dj:
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq == 0 {
		goto bf
	}
	sl = m.G17
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = m.Env.PyErr_GivenExceptionMatches(m, iq, sm)
	a = m.M
	if sn != 0 {
		goto dD
	}
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ir
	it = ir
	goto be
bf:
	ff = Fn959(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ff
	if ff == 0 {
		it = Y
		goto be
	}
	cj = ff
	goto dl
dD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bf
du:
	so = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[14])))
	sp = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(sp)+72))
	if ix == 0 {
		goto dE
	}
	sq = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, ac, iw)
	a = m.M
	V = sq
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	iy = 721
	if V == 0 {
		gj = iy
		goto W
	}
	ss = *(*int32)(unsafe.Add(a, uint32(V)+4))
	st = m.G11
	if ss != st {
		goto dG
	}
	fg = *(*int32)(unsafe.Add(a, uint32(V)))
	if fg <= 1073741823 {
		goto dH
	}
	db = fg
	fi = V
bg:
	if 1073741823 < db {
		goto bh
	}
	iA = db + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iA
	if iA != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bh:
	iB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iB {
		goto bi
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iC
	if iC != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	N = fi
	goto dv
dE:
	sr = m.Env.PyObject_GetAttr(m, ac, iw)
	a = m.M
	V = sr
	goto dF
dG:
	fh = m.Env.PyObject_Str(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fh
	if fh == 0 {
		gj = iy
		goto W
	}
	su = *(*int32)(unsafe.Add(a, uint32(V)))
	db = su
	fi = fh
	goto bg
dH:
	iz = fg + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = iz
	db = iz
	fi = V
	goto bg
dw:
	iG = m.Env.PyErr_Occurred(m)
	a = m.M
	if iG == 0 {
		goto dI
	}
	sx = m.G17
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	sz = m.Env.PyErr_GivenExceptionMatches(m, iG, sy)
	a = m.M
	if sz == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	iH = Fn959(m, fj)
	a = m.M
	if iH == 0 {
		goto aT
	}
	W = iH
	goto ba
dx:
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == 0 {
		goto dJ
	}
	sC = m.G17
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = m.Env.PyErr_GivenExceptionMatches(m, iK, sD)
	a = m.M
	if sE == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	iL = Fn959(m, fk)
	a = m.M
	if iL == 0 {
		goto aU
	}
	ad = iL
	goto bb
dy:
	sI = m.Env.PyObject_GetAttr(m, w, iM)
	a = m.M
	bR = sI
	goto dz
dA:
	fl = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	iO = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < iO {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = iO + 1
dK:
	iP = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < iP {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = iP + 1
dL:
	iQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iQ {
		goto bj
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iR
	if iR != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bj:
	iS = b + 64
	iT = 2
	bS = fm
	cm = fl
	goto dB
dC:
	sL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	sM = m.G28
	if sL == sM {
		goto dM
	}
	sN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i5 = sN
	co = W
	i6 = fd
	i7 = -2147483647
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i5
	sO = Fn966(m, co, i6, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = sO
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de == 0 {
		goto ac
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < i8 {
		goto ac
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = i9
	if i9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ja = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ja {
		goto bk
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jb
	if jb != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bk:
	jc = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jc {
		goto bl
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jd
	if jd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bl:
	cp = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax == cp {
		cH = dc
		cI = cp
		goto h
	}
	sP = m.G23
	if ax == sP {
		goto bm
	}
	sQ = m.G24
	if ax == sQ {
		goto bm
	}
	sR = m.G5
	if ax != sR {
		goto dO
	}
bm:
	sS = m.G23
	jg = base.B2i32(ax == sS)
dP:
	jh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jh {
		goto bn
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ji
	if ji != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bn:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jj
	if jg == jj {
		goto dp
	}
	jk = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[0])))
	fo = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[15])))
	sU = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, sT, fo, sU)
	a = m.M
	if cq == 0 {
		goto dQ
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jl {
		ae = cq
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = jl + 1
	ae = cq
bo:
	sY = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[11])))
	sZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(sZ)+72))
	if jq == 0 {
		goto dR
	}
	s0 = m.T0[jq].(func(*base.Module, int32, int32) int32)(m, w, jp)
	a = m.M
	df = s0
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	jr = 724
	if df != 0 {
		goto dT
	}
	js = 0
	oh = ae
	oi = js
	oj = jr
	ok = cp
	ol = js
	goto aS
dM:
	dd = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	fn = *(*int32)(unsafe.Add(a, uint32(W)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < i1 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = i1 + 1
dU:
	i2 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < i2 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = i2 + 1
dV:
	i3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < i3 {
		goto bp
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = i4
	if i4 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bp:
	i5 = dd
	co = fn
	i6 = b + 64
	i7 = 2
	goto dN
dQ:
	jn = m.Env.PyErr_Occurred(m)
	a = m.M
	if jn == 0 {
		goto dW
	}
	sV = m.G17
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = m.Env.PyErr_GivenExceptionMatches(m, jn, sW)
	a = m.M
	if sX == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	jo = Fn959(m, fo)
	a = m.M
	if jo == 0 {
		goto aV
	}
	ae = jo
	goto bo
dX:
	jm = 0
	cJ = jm
	cK = dc
	cL = jm
	cM = je
	goto g
dO:
	je = 0
	jf = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	if jf < je {
		goto dX
	}
	jg = jf
	goto dP
dR:
	s1 = m.Env.PyObject_GetAttr(m, w, jp)
	a = m.M
	df = s1
	goto dS
dT:
	s2 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	s3 = m.G28
	if s2 == s3 {
		goto dY
	}
	cr = ae
	bT = 0
	jx = fd
	jy = -2147483647
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	s4 = Fn966(m, cr, jx, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s4
	if bT == 0 {
		goto ad
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jz {
		goto ad
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jA
	if jA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ad:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jB = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < jB {
		goto bq
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = jC
	if jC != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jD {
		goto br
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jE
	if jE != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
br:
	cs = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == cs {
		cH = jr
		cI = cs
		goto h
	}
	if i == 0 {
		goto ae
	}
	jF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jF {
		goto ae
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jG
	if jG != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	fs = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fs
	if fs == 0 {
		od = cs
		goto aX
	}
	jH = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	s5 = m.G12
	if jH == s5 {
		goto d0
	}
	s6 = m.G29
	if jH != s6 {
		goto d1
	}
d0:
	jI = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jJ {
		J = Z
		dh = jI
		ft = jI
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = jJ + 1
	jK = 0
	J = Z
	dh = jK
	ft = jK
bs:
	O = 0
	ay = ft
	bb = fs
af:
	if dh != 0 {
		goto d2
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	s9 = m.G12
	jN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if s8 != s9 {
		goto d3
	}
	if jN <= ay {
		goto p
	}
	ta = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(ta+ay<<2)))
	jO = *(*int32)(unsafe.Add(a, uint32(fu)))
	if jO < 1073741824 {
		jQ = jO
		fw = fu
		goto bt
	}
	di = fu
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = di
	P = di
	dj = ay + 1
d4:
	if O == 0 {
		goto ag
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < j1 {
		goto ag
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = j2
	if j2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ag:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+52))
	j6 = *(*int32)(unsafe.Add(a, uint32(j4)+56))
	if j6 == j3 {
		goto bv
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	if j7 == 0 {
		goto bv
	}
	tf = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, l2, P)
	a = m.M
	dk = tf
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dk
	fz = 726
	fA = 0
	if dk == fA {
		goto X
	}
	j8 = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[0])))
	fB = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[16])))
	tk = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, tj, fB, tk)
	a = m.M
	if ct == 0 {
		goto d5
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < j9 {
		af = ct
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = j9 + 1
	af = ct
bx:
	kc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+52))
	ke = *(*int32)(unsafe.Add(a, uint32(kc)+56))
	if ke == 0 {
		goto by
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+4))
	if kf == 0 {
		goto by
	}
	to = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, l2, P)
	a = m.M
	bc = to
bz:
	if bc != 0 {
		goto d6
	}
	n7 = fA
	n8 = 727
	n9 = af
	goto aY
dY:
	fp = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	jt = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < jt {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = jt + 1
d7:
	ju = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < ju {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = ju + 1
d8:
	jv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jv {
		goto bA
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jw
	if jw != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bA:
	cr = fp
	bT = fq
	jx = b + 64
	jy = 2
	goto dZ
d1:
	jL = 729
	dg = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	if dg == 0 {
		oe = jL
		of = cs
		goto aW
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(s7)+112))
	if jM == 0 {
		goto c9
	}
	J = dg
	dh = jM
	ft = -1
	goto bs
d9:
	fy = 0
	jZ = 729
	if O != 0 {
		b0 = fy
		b1 = O
		b2 = jZ
		b3 = fy
		goto m
	}
	j0 = 0
	b4 = J
	b5 = fy
	b6 = jZ
	b7 = j0
	b8 = j0
	goto d
p:
	jS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jS {
		goto bB
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jT
	if jT != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bB:
	if O == 0 {
		goto ah
	}
	jU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jU {
		goto ah
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jV
	if jV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ah:
	jW = 0
	te = m.Env.PyDict_SetItem(m, f, N, bb)
	a = m.M
	if te < jW {
		od = jW
		goto aX
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jX {
		x = N
		y = w
		i = Z
		goto i
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jY
	if jY != 0 {
		x = N
		y = w
		i = Z
		goto i
	}
	ll = j
	lm = Z
	ln = bb
	lo = l
	lp = g
	goto a7
d2:
	fx = m.T0[dh].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fx
	if fx != 0 {
		P = fx
		dj = ay
		goto d4
	}
	jR = m.Env.PyErr_Occurred(m)
	a = m.M
	if jR == 0 {
		goto p
	}
	tb = m.G30
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	td = Fn981(m, jR, tc)
	a = m.M
	if td == 0 {
		goto d9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bt:
	*(*int32)(unsafe.Add(a, uint32(fw))) = jQ + 1
	di = fw
	goto bu
d3:
	if jN <= ay {
		goto p
	}
	fv = *(*int32)(unsafe.Add(a, uint32(J+16+ay<<2)))
	jP = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < jP {
		di = fv
		goto bu
	}
	jQ = jP
	fw = fv
	goto bt
bv:
	if j5 == 0 {
		goto ea
	}
	tg = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	if tg != 0 {
		th = Fn960(m, l2, P)
		a = m.M
		dk = th
		goto bw
	}
ea:
	ti = Fn961(m, l2, P)
	a = m.M
	dk = ti
	goto bw
d5:
	ka = m.Env.PyErr_Occurred(m)
	a = m.M
	if ka == 0 {
		goto eb
	}
	tl = m.G17
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	tn = m.Env.PyErr_GivenExceptionMatches(m, ka, tm)
	a = m.M
	if tn == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eb:
	kb = Fn959(m, fB)
	a = m.M
	if kb == 0 {
		goto X
	}
	af = kb
	goto bx
by:
	if kd == 0 {
		goto ec
	}
	tp = *(*int32)(unsafe.Add(a, uint32(kd)+12))
	if tp != 0 {
		tq = Fn960(m, l2, P)
		a = m.M
		bc = tq
		goto bz
	}
ec:
	tr = Fn961(m, l2, P)
	a = m.M
	bc = tr
	goto bz
d6:
	ts = *(*int32)(unsafe.Add(a, uint32(af)+4))
	tt = m.G28
	if ts == tt {
		goto ed
	}
	kk = -2147483644
	cu = af
	bU = 0
	kl = ii
ee:
	tu = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tu
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = Fn966(m, cu, kl, kk)
	a = m.M
	if bU == 0 {
		goto ai
	}
	km = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < km {
		goto ai
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kn
	if kn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ai:
	ko = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ko {
		goto bC
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kp
	if kp != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bC:
	kq = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kq {
		goto bD
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kr
	if kr != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bD:
	ks = 0
	if bV != 0 {
		goto ef
	}
	b0 = 0
	b1 = P
	b2 = fz
	b3 = ks
	goto m
ed:
	fC = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < kg {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = kg + 1
eg:
	kh = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < kh {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = kh + 1
eh:
	ki = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ki {
		goto bE
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kj
	if kj != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bE:
	kk = 5
	cu = fC
	bU = fD
	kl = b + 64
	goto ee
ef:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	tv = m.Env.PyDict_SetItem(m, dl, dm, bV)
	a = m.M
	if tv != 0 {
		n7 = bV
		n8 = fz
		n9 = ks
		goto aY
	}
	kt = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < kt {
		goto bF
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ku
	if ku != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	kv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kv {
		O = P
		ay = dj
		bb = dl
		goto af
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kw
	if kw != 0 {
		O = P
		ay = dj
		bb = dl
		goto af
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	O = P
	ay = dj
	bb = dl
	goto af
dt:
	tw = m.G23
	if l1 == tw {
		goto bG
	}
	tx = m.G24
	if l1 == tx {
		goto bG
	}
	ty = m.G5
	if l1 != ty {
		goto ei
	}
bG:
	tz = m.G23
	kB = base.B2i32(l1 == tz)
ej:
	tA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(tA)+72))
	if kB == 0 {
		goto ek
	}
	tB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[17])))
	if dn == 0 {
		goto el
	}
	tC = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, l0, kC)
	a = m.M
	fE = tC
em:
	if fE != 0 {
		fG = fE
		goto bH
	}
en:
	bj = 741
	bk = f
	bl = x
	bm = y
	bn = i
	bo = l
	bp = j
	bq = g
	br = 0
	bs = X
	goto c
ei:
	kz = 0
	kA = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if kz <= kA {
		kB = kA
		goto ej
	}
	bj = 741
	bk = f
	bl = x
	bm = y
	bn = i
	bo = l
	bp = j
	bq = g
	br = kz
	bs = X
	goto c
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fG
	kE = 0
	kF = 741
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[18])))
	tJ = m.Env.PyDict_SetItem(m, X, tI, fG)
	a = m.M
	if tJ < kE {
		bj = kF
		bk = f
		bl = x
		bm = y
		bn = i
		bo = l
		bp = j
		bq = g
		br = kE
		bs = X
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kG = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < kG {
		goto bI
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = kH
	if kH != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
bI:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fI
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[19])))
	tM = m.Env.PyDict_SetItem(m, X, tL, f)
	a = m.M
	if tM < fI {
		bj = kF
		bk = f
		bl = x
		bm = y
		bn = i
		bo = l
		bp = j
		bq = g
		br = fI
		bs = X
		goto c
	}
	kI = 0
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[20])))
	tP = m.Env.PyDict_SetItem(m, v, tO, X)
	a = m.M
	if kI <= tP {
		goto eo
	}
	bj = 740
	bk = f
	bl = x
	bm = y
	bn = i
	bo = l
	bp = j
	bq = g
	br = kI
	bs = X
	goto c
ek:
	tE = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[6])))
	if dn == 0 {
		goto ep
	}
	tF = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, l0, kD)
	a = m.M
	fF = tF
eq:
	if fF == 0 {
		goto en
	}
	fG = fF
	goto bH
el:
	tD = m.Env.PyObject_GetAttr(m, l0, kC)
	a = m.M
	fE = tD
	goto em
ep:
	tG = m.Env.PyObject_GetAttr(m, l0, kD)
	a = m.M
	fF = tG
	goto eq
eo:
	kJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kJ {
		n = f
		o = x
		p = y
		q = i
		r = l
		s = j
		t = g
		goto k
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kK
	if kK != 0 {
		n = f
		o = x
		p = y
		q = i
		r = l
		s = j
		t = g
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	n = f
	o = x
	p = y
	q = i
	r = l
	s = j
	t = g
	goto k
dq:
	tT = m.Env.PyObject_GetAttr(m, w, kL)
	a = m.M
	Q = tT
	goto dr
ds:
	if l == 0 {
		goto aj
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kN {
		goto aj
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kO
	if kO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	tU = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[21])))
	tW = m.Env.PyObject_HasAttrWithError(m, Q, tV)
	a = m.M
	switch tW + 1 {
	case 0:
		aO = R
		aP = R
		aQ = R
		aR = 733
		aS = R
		aT = f
		aU = N
		aV = i
		aW = j
		aX = g
		aY = R
		aZ = Q
		a0 = L
		a1 = R
		a2 = R
		a3 = w
		a4 = R
		a5 = R
		goto b
	case 1:
		az = Q
		goto bJ
	default:
	}
	tX = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[21])))
	tY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(tY)+72))
	if kQ == 0 {
		goto er
	}
	tZ = m.T0[kQ].(func(*base.Module, int32, int32) int32)(m, Q, kP)
	a = m.M
	do = tZ
es:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = do
	if do != 0 {
		goto et
	}
	n5 = 734
	n6 = Q
	goto aZ
bJ:
	kT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+52))
	kV = *(*int32)(unsafe.Add(a, uint32(kT)+56))
	if kV == 0 {
		goto bK
	}
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	if kW == 0 {
		goto bK
	}
	t1 = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, l2, az)
	a = m.M
	aA = t1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	if aA != 0 {
		goto eu
	}
	n5 = 736
	n6 = az
	goto aZ
er:
	t0 = m.Env.PyObject_GetAttr(m, Q, kP)
	a = m.M
	do = t0
	goto es
et:
	kR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kR {
		goto bM
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kS
	if kS != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	az = do
	goto bJ
bK:
	if kU == 0 {
		goto ev
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(kU)+12))
	if t2 != 0 {
		t3 = Fn960(m, l2, az)
		a = m.M
		aA = t3
		goto bL
	}
ev:
	t4 = Fn961(m, l2, az)
	a = m.M
	aA = t4
	goto bL
eu:
	if j == 0 {
		goto ak
	}
	kX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kX {
		goto ak
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kY
	if kY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kZ
	k0 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[0])))
	fJ = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[16])))
	t6 = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, t5, fJ, t6)
	a = m.M
	if cv == kZ {
		goto ew
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < k1 {
		aB = cv
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = k1 + 1
	aB = cv
bN:
	ua = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ub = m.G28
	if ua == ub {
		goto ex
	}
	cw = aB
	bW = 0
	k8 = -2147483644
	k9 = ii
ey:
	uc = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uc
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bW
	ud = Fn966(m, cw, k9, k8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ud
	if bW == 0 {
		goto al
	}
	la = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < la {
		goto al
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lb
	if lb != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
al:
	lc = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lc {
		goto bO
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = ld
	if ld != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bO:
	fM = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aI == fM {
		gg = fM
		goto Y
	}
	if g == 0 {
		goto am
	}
	le = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < le {
		goto am
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lf
	if lf != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	lg = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ue = m.G9
	uf = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[22])))
	if lg == ue {
		goto ez
	}
	ug = m.G33
	if lg != ug {
		goto eA
	}
ez:
	uh = Fn945(m, aI, lh)
	a = m.M
	bd = uh
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	if bd == 0 {
		nT = fM
		goto a1
	}
	li = 0
	uj = m.Env.PyDict_SetItem(m, f, N, bd)
	a = m.M
	if uj < li {
		nT = li
		goto a1
	}
	lj = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lj {
		x = N
		y = w
		l = az
		j = aA
		g = aI
		goto i
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lk
	if lk != 0 {
		x = N
		y = w
		l = az
		j = aA
		g = aI
		goto i
	}
	ll = aA
	lm = i
	ln = bd
	lo = az
	lp = aI
	goto a7
ew:
	k2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k2 == 0 {
		goto eC
	}
	t7 = m.G17
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	t9 = m.Env.PyErr_GivenExceptionMatches(m, k2, t8)
	a = m.M
	if t9 == 0 {
		gg = R
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eC:
	k3 = Fn959(m, fJ)
	a = m.M
	if k3 == 0 {
		gg = R
		goto Y
	}
	aB = k3
	goto bN
ex:
	fK = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	k4 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < k4 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = k4 + 1
eD:
	k5 = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < k5 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = k5 + 1
eE:
	k6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < k6 {
		goto bP
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = k7
	if k7 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bP:
	cw = fK
	bW = fL
	k8 = 5
	k9 = b + 64
	goto ey
eA:
	ui = m.Env.PyObject_GetItem(m, aI, lh)
	a = m.M
	bd = ui
	goto eB
da:
	lq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uk = m.G12
	if lq == uk {
		goto eF
	}
	ul = m.G29
	if lq != ul {
		goto eG
	}
eF:
	lr = 0
	ls = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ls {
		fN = lr
		k = c
		dq = lr
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ls + 1
	lt = 0
	fN = lt
	k = c
	dq = lt
bQ:
	un = m.G5
	uo = m.G24
	up = m.G23
	lv = base.B2i32(l4 == up)
	dr = 0
	be = fN
	A = dr
	aC = dr
	B = dr
	C = dr
eH:
	if dq != 0 {
		goto eI
	}
	uq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ur = m.G12
	lw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uq != ur {
		goto eJ
	}
	if lw <= be {
		goto q
	}
	us = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(us+be<<2)))
	lx = *(*int32)(unsafe.Add(a, uint32(fO)))
	if lx < 1073741824 {
		lz = lx
		fQ = fO
		goto bR
	}
	ds = fO
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	lV = be + 1
	G = ds
eK:
	if aC == 0 {
		goto an
	}
	lW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lW {
		goto an
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lX
	if lX != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lY
	lZ = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[0])))
	fU = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[5])))
	uz = *(*int32)(unsafe.Add(a, uint32(fU)+12))
	cz = m.Env.X_PyDict_GetItem_KnownHash(m, uy, fU, uz)
	a = m.M
	if cz == lY {
		goto eL
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < l7 {
		aD = cz
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = l7 + 1
	aD = cz
bT:
	uD = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	uE = m.G28
	if uD == uE {
		goto eM
	}
	bX = aD
	bf = 0
	me = -2147483647
	mf = b + 64 | 4
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	uF = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	if cA == 0 {
		mo = bX
		mp = bf
		goto eO
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mg {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = mg + 1
eP:
	uG = m.Env.PyObject_Vectorcall(m, bX, mf, me, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = uG
	if bf == 0 {
		goto ao
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mh {
		goto ao
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mi
	if mi != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ao:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mj = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < mj {
		goto bU
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = mk
	if mk != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ml = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ml {
		goto bV
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = mm
	if mm != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bV:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D != 0 {
		goto eQ
	}
	mn = 0
	mo = mn
	mp = mn
eO:
	ag = mo
	ah = mp
	ai = A
	aj = 747
	ak = n
	al = o
	am = p
	an = q
	ao = r
	ap = s
	aq = t
	ar = h
	as = B
	at = C
	au = k
	av = G
	goto a
eG:
	dp = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if dp == 0 {
		gt = c
		gu = 746
		gv = d
		gw = e
		gx = v
		gy = ab
		gz = n
		gA = o
		gB = p
		gC = q
		gD = r
		gE = s
		gF = t
		gG = h
		gH = aw
		goto T
	}
	um = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(um)+112))
	if lu != 0 {
		fN = -1
		k = dp
		dq = lu
		goto bQ
	}
	bj = 746
	bk = n
	bl = o
	bm = p
	bn = q
	bo = r
	bp = s
	bq = t
	br = h
	bs = dp
	goto c
bW:
	dE = A
	dF = 747
	dG = n
	dH = o
	dI = p
	dJ = q
	dK = r
	dL = s
	dM = t
	dN = h
	dO = B
	dP = C
	dQ = k
	dR = G
	goto n
ap:
	nO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < nO {
		goto bX
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = nP
	if nP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bX:
	nQ = 0
	vq = Fn1105(m)
	a = m.M
	if vq != 0 {
		ag = bg
		ah = nQ
		ai = A
		aj = dv
		ak = n
		al = o
		am = p
		an = q
		ao = r
		ap = s
		aq = t
		ar = h
		as = B
		at = C
		au = k
		av = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ge
	vr = m.G1
	vs = m.G35
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	vu = m.Env.PyErr_Format(m, vt, vr+44210, b+32)
	a = m.M
	ag = bg
	ah = nQ
	ai = A
	aj = dv
	ak = n
	al = o
	am = p
	an = q
	ao = r
	ap = s
	aq = t
	ar = h
	as = B
	at = C
	au = k
	av = G
	goto a
r:
	ag = 0
	ah = dB
	ai = T
	aj = dC
	ak = n
	al = o
	am = p
	an = q
	ao = r
	ap = s
	aq = t
	ar = h
	as = bY
	at = aE
	au = k
	av = G
	goto a
bY:
	dB = nN
	dC = 757
	goto r
s:
	ag = dA
	ah = bi
	ai = u
	aj = nd
	ak = n
	al = o
	am = p
	an = q
	ao = r
	ap = s
	aq = t
	ar = h
	as = bY
	at = aE
	au = k
	av = G
	goto a
bZ:
	aO = nD
	aP = nE
	aQ = nF
	aR = nG
	aS = nH
	aT = n
	aU = o
	aV = q
	aW = s
	aX = t
	aY = h
	aZ = r
	a0 = nI
	a1 = nJ
	a2 = nK
	a3 = p
	a4 = nL
	a5 = nM
	goto b
b0:
	nD = 0
	nE = nz
	nF = u
	nG = nA
	nH = nB
	nI = k
	nJ = nC
	nK = G
	nL = aE
	nM = bY
	goto bZ
eR:
	ny = 0
	nz = ny
	nA = gc
	nB = gd
	nC = ny
	goto b0
q:
	lC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lC {
		goto b1
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lD
	if lD != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b1:
	uw = m.G5
	if aH == uw {
		goto eS
	}
	lE = m.G1
	lF = lE + 868656
	lG = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[24])))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	if lH < 1073741824 {
		lM = lF
		lN = lG
		lO = lH
		goto b2
	}
	fS = lF
b3:
	lP = 0
	cx = *(*int32)(unsafe.Add(a, uint32(fS)))
	ux = m.Env.PyDict_SetItem(m, v, cx, h)
	a = m.M
	if lP <= ux {
		goto eT
	}
	fT = 0
	nD = fT
	nE = fT
	nF = A
	nG = 768
	nH = lP
	nI = cx
	nJ = fT
	nK = aC
	nL = C
	nM = B
	goto bZ
eI:
	fR = m.T0[dq].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fR
	if fR != 0 {
		lV = be
		G = fR
		goto eK
	}
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA == 0 {
		goto q
	}
	ut = m.G30
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	uv = Fn981(m, lA, uu)
	a = m.M
	if uv != 0 {
		goto eU
	}
	lB = 0
	ag = lB
	ah = lB
	ai = A
	aj = 746
	ak = n
	al = o
	am = p
	an = q
	ao = r
	ap = s
	aq = t
	ar = h
	as = B
	at = C
	au = k
	av = aC
	goto a
bR:
	*(*int32)(unsafe.Add(a, uint32(fQ))) = lz + 1
	ds = fQ
	goto bS
eJ:
	if lw <= be {
		goto q
	}
	fP = *(*int32)(unsafe.Add(a, uint32(k+16+be<<2)))
	ly = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < ly {
		ds = fP
		goto bS
	}
	lz = ly
	fQ = fP
	goto bR
eU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
b2:
	*(*int32)(unsafe.Add(a, uint32(lN))) = lO + 1
	fS = lM
	goto b3
eS:
	lI = m.G1
	lJ = lI + 867960
	lK = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[25])))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < lL {
		fS = lJ
		goto b3
	}
	lM = lJ
	lN = lK
	lO = lL
	goto b2
eT:
	lQ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lQ {
		goto b4
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = lR
	if lR != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
b4:
	cy = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if cy == 0 {
		o6 = A
		o7 = c
		o8 = 769
		o9 = d
		pa = e
		pb = v
		pc = ab
		pd = n
		pe = o
		pf = p
		pg = q
		ph = r
		pi = s
		pj = t
		pk = h
		pl = aC
		pm = B
		pn = C
		goto aB
	}
	lS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lS {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = lS + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(cy)+16)) = v
	lT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lT {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lT + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(cy)+20)) = d
	lU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lU {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lU + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(cy)+24)) = e
	gJ = b
	gK = cy
	gL = A
	gM = c
	gN = d
	gO = e
	gP = v
	gQ = ab
	gR = n
	gS = o
	gT = p
	gU = q
	gV = r
	gW = s
	gX = t
	gY = h
	gZ = aC
	g0 = B
	g1 = C
	goto cA
eL:
	l8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l8 == 0 {
		goto eY
	}
	uA = m.G17
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = m.Env.PyErr_GivenExceptionMatches(m, l8, uB)
	a = m.M
	if uC == 0 {
		goto bW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	l9 = Fn959(m, fU)
	a = m.M
	if l9 == 0 {
		goto bW
	}
	aD = l9
	goto bT
eM:
	fV = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	ma = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < ma {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = ma + 1
eZ:
	mb = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < mb {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = mb + 1
e0:
	mc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < mc {
		goto b5
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = md
	if md != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b5:
	bX = fV
	bf = fW
	me = 2
	mf = b + 64
	goto eN
eQ:
	mq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	uH = m.G29
	if mq == uH {
		goto e1
	}
	uI = m.G12
	if mq != uI {
		goto e2
	}
	mr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if mr != 3 {
		cB = mr
		goto b6
	}
	ms = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mt = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < mt {
		fY = ms
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = mt + 1
	uJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fY = uJ
e3:
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	mu = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < mu {
		mv = fY
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = mu + 1
	uK = *(*int32)(unsafe.Add(a, uint32(D)+12))
	mv = uK
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(mv)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(f0)))
	if mw <= 1073741823 {
		mE = dt
		mF = mw
		f4 = f0
		goto b7
	}
	f5 = dt
	f6 = f0
b8:
	mG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < mG {
		goto b9
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = mH
	if mH != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	T = f5
	aE = f6
aq:
	if A == 0 {
		goto ar
	}
	mP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < mP {
		goto ar
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = mQ
	if mQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto as
	}
	mR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mR {
		goto as
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mS
	if mS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mT
	if C == mT {
		goto at
	}
	mU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mU {
		goto at
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mV
	if mV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	uY = m.G1
	cD = Fn1104(m, uY+867120, d, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	if cD != 0 {
		goto e5
	}
	dB = 0
	dC = 756
	goto r
e2:
	dv = 747
	S = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if S == 0 {
		dE = A
		dF = dv
		dG = n
		dH = o
		dI = p
		dJ = q
		dK = r
		dL = s
		dM = t
		dN = h
		dO = B
		dP = C
		dQ = k
		dR = G
		goto n
	}
	mI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < mI {
		goto ca
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = mJ
	if mJ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ca:
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mK
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(uT)+112))
	bg = m.T0[dw].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if bg != 0 {
		goto e6
	}
	ge = uS + 21592
	gf = mK
	goto ap
b7:
	*(*int32)(unsafe.Add(a, uint32(f4))) = mF + 1
	f5 = mE
	f6 = f4
	goto b8
e7:
	du = *(*int32)(unsafe.Add(a, uint32(D)+16))
	mB = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < mB {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = mB + 1
e8:
	f2 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f2
	mC = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < mC {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = mC + 1
e9:
	f3 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	mD = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741824 <= mD {
		f5 = du
		f6 = f3
		goto b8
	}
	mE = du
	mF = mD
	f4 = f3
	goto b7
b6:
	if cB < 4 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	uL = m.G1
	uM = m.G35
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	uO = m.Env.PyErr_Format(m, uN, uL+102482, b)
	a = m.M
	dE = A
	dF = 747
	dG = n
	dH = o
	dI = p
	dJ = q
	dK = r
	dL = s
	dM = t
	dN = h
	dO = B
	dP = C
	dQ = k
	dR = G
	goto n
e1:
	mx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if mx == 3 {
		goto e7
	}
	cB = mx
	goto b6
fa:
	f1 = 0
	my = 747
	if !(f1 <= cB) {
		ag = f1
		ah = 0
		ai = A
		aj = my
		ak = n
		al = o
		am = p
		an = q
		ao = r
		ap = s
		aq = t
		ar = h
		as = B
		at = C
		au = k
		av = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB
	mz = m.G1
	if cB == 1 {
		goto fb
	}
	mA = 21592
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mz + mA
	uP = m.G35
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	uR = m.Env.PyErr_Format(m, uQ, mz+44210, b+16)
	a = m.M
	ag = f1
	ah = 0
	ai = A
	aj = my
	ak = n
	al = o
	am = p
	an = q
	ao = r
	ap = s
	aq = t
	ar = h
	as = B
	at = C
	au = k
	av = G
	goto a
fb:
	mA = 102944
	goto fc
e6:
	mL = m.T0[dw].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mL
	uU = m.G1
	if mL == 0 {
		ge = uU + 102944
		gf = 1
		goto ap
	}
	uV = m.G1
	cC = m.T0[dw].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if cC == 0 {
		ge = uV + 21592
		gf = 2
		goto ap
	}
	mM = 0
	uW = m.T0[dw].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	uX = Fn1103(m, uW, 3)
	a = m.M
	if !(mM <= uX) {
		dS = bg
		dT = cC
		dU = A
		dV = dv
		dW = S
		dX = n
		dY = o
		dZ = p
		d0 = q
		d1 = r
		d2 = s
		d3 = t
		d4 = h
		d5 = B
		d6 = C
		b9 = k
		d7 = mM
		d8 = G
		goto l
	}
	mN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mN {
		T = bg
		aE = cC
		goto aq
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mO
	if mO != 0 {
		T = bg
		aE = cC
		goto aq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	T = bg
	aE = cC
	goto aq
e5:
	mW = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mW {
		goto cb
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = mX
	if mX != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if lv|(base.B2i32(l4 == uo)|base.B2i32(l4 == un)) != 0 {
		m0 = lv
		goto fd
	}
	mY = 0
	mZ = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if mZ < mY {
		nN = mY
		goto bY
	}
	m0 = mZ
fd:
	if m0 != 0 {
		goto fe
	}
	u = T
t:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	m9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < m9 {
		bZ = u
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = m9 + 1
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bZ = u6
ff:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	u7 = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[26])))
	bi = m.Env.PyObject_VectorcallMethod(m, u8, b+64, int32(-2147483647), f8)
	a = m.M
	if bZ == f8 {
		goto au
	}
	na = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < na {
		goto au
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = nb
	if nb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
au:
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nc
	nd = 763
	if bi != 0 {
		goto fg
	}
	ag = nc
	ah = 0
	ai = u
	aj = nd
	ak = n
	al = o
	am = p
	an = q
	ao = r
	ap = s
	aq = t
	ar = h
	as = bY
	at = aE
	au = k
	av = G
	goto a
fe:
	f7 = 0
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[27])))
	m1 = m.Env.PySequence_Contains(m, T, u0)
	a = m.M
	if m1 < f7 {
		nN = f7
		goto bY
	}
	if m1 != 1 {
		u = T
		goto t
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	u1 = m.G9
	u2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[27])))
	if m2 == u1 {
		goto fh
	}
	u3 = m.G33
	if m2 != u3 {
		goto fi
	}
fh:
	u4 = Fn945(m, T, m3)
	a = m.M
	bh = u4
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	m4 = 761
	if bh == 0 {
		dB = f7
		dC = m4
		goto r
	}
	dx = 0
	dy = Fn1091(m, bh, dx, dx)
	a = m.M
	if dy == dx {
		dB = dx
		dC = m4
		goto r
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < m5 {
		goto cc
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = m6
	if m6 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	m7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < m7 {
		u = dy
		goto t
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = m8
	if m8 != 0 {
		u = dy
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	u = dy
	goto t
fi:
	u5 = m.Env.PyObject_GetItem(m, T, m3)
	a = m.M
	bh = u5
	goto fj
fg:
	f9 = 0
	aJ = m.Env.PySet_New(m, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	if aJ == f9 {
		dA = f9
		goto s
	}
	ne = 0
	u9 = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[20])))
	vb = m.Env.PySet_Add(m, aJ, va)
	a = m.M
	if vb < ne {
		dA = ne
		goto s
	}
	ga = 0
	vc = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[24])))
	ve = m.Env.PySet_Add(m, aJ, vd)
	a = m.M
	if ve < ga {
		dA = ga
		goto s
	}
	aF = m.Env.PyObject_RichCompare(m, bi, aJ, int32(2))
	a = m.M
	if aF == 0 {
		dA = ga
		goto s
	}
	vf = m.G23
	if aF == vf {
		goto cd
	}
	vg = m.G24
	if aF == vg {
		goto cd
	}
	vh = m.G5
	if aF != vh {
		goto fk
	}
cd:
	vi = m.G23
	gb = base.B2i32(aF == vi)
fl:
	nf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < nf {
		goto ce
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ng
	if ng != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ce:
	nh = 0
	if nh <= gb {
		goto fm
	}
	nz = bi
	nA = 763
	nB = nh
	nC = 0
	goto b0
fk:
	vj = m.Env.PyObject_IsTrue(m, aF)
	a = m.M
	gb = vj
	goto fl
fm:
	ni = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ni {
		goto cf
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = nj
	if nj != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cf:
	nk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < nk {
		goto cg
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = nl
	if nl != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cg:
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nm
	if gb == nm {
		goto ch
	}
	nn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nn {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = nn + 1
fn:
	no = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vk
	vl = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	np = m.Env.PyObject_VectorcallMethod(m, vl, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nq {
		cE = np
		goto fo
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = nr
	if nr != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
fp:
	vm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cE = vm
fo:
	if cE != 0 {
		goto fq
	}
	gc = 765
	gd = 0
ci:
	goto eR
ch:
	nu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if nu <= dz {
		goto cj
	}
	if dz <= nu>>1 {
		goto cj
	}
	nv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nv {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = nv + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dz + 1
	vn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(vn+dz<<2))) = u
fs:
	vp = m.G1
	cF = Fn1104(m, vp+867140, e, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cF
	if cF != 0 {
		goto ft
	}
	gc = 767
	gd = 0
	goto ci
fq:
	ns = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ns {
		goto ck
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = nt
	if nt != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto ch
cj:
	vo = m.Env.PyList_Append(m, h, u)
	a = m.M
	if vo != -1 {
		goto fs
	}
	gc = 766
	gd = 0
	goto ci
ft:
	nw = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < nw {
		goto cl
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = nx
	if nx != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	be = lV
	A = u
	aC = G
	B = bY
	C = aE
	goto eH
cV:
	vv = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	vw = m.G28
	if vv == vw {
		goto fu
	}
	bt = 0
	os = b + 64 | 4
	cO = a6
	ot = -2147483647
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	vx = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	if a7 == 0 {
		oG = bt
		oH = ca
		goto fw
	}
	ou = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ou {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ou + 1
fx:
	ov = m.Env.PyObject_Vectorcall(m, cO, os, ot, a7)
	a = m.M
	if bt == 0 {
		goto av
	}
	ow = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ow {
		goto av
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ox
	if ox != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
av:
	oy = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < oy {
		goto cm
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = oz
	if oz != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cm:
	oA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < oA {
		goto cn
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = oB
	if oB != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cn:
	oC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = oC
	oD = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < oD {
		goto co
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = oE
	if oE != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
co:
	oF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oF
	if ov != 0 {
		goto cK
	}
	oG = oF
	oH = oC
fw:
	oI = oG
	oJ = oH
	oK = c
	oL = 701
	oM = d
	oN = e
	goto cH
fu:
	d9 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	oo = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < oo {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = oo + 1
fy:
	op = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < op {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = op + 1
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d9
	oq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < oq {
		goto cp
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = or
	if or != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cp:
	bt = gl
	os = b + 64
	cO = d9
	ot = 2
	goto fv
}
func Fn1256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, b, r, co, aC, ap, aq, aD, ar, aE, as, cp, cq, aF, cr, aG int32
	var cs, aH, y, aI, ct, z, aJ, A, aK, cu, aL, cv, aM, B, aN, cw int32
	var aO, cx, aP, C, aQ, D, aR, E, aS, cy, aT, cz, aU, F, cA, at int32
	var cB, au, aV, av, aW, cC, aX, cD, cE, cF, G, aY, cG, aZ, cH, cI int32
	var cJ, a0, cK, cL, H, a1, cM, a2, cN, I, cO, J, cP, cQ, cR, K int32
	var L, N, O, P, Q, a3, cS, cT, cU, aw, cV, s, a4, a5, cW, cX int32
	var cY, a6, d, cZ, c0, ax, ay, a7, a8, a9, ba, c, e, bb, bc, c1 int32
	var i, bd, n, be, bf, bg, bh, bi, bj, bk, c2, az, c3, t, bl, bm int32
	var c4, c5, c6, bn, f, c7, c8, aA, aB, bo, bp, bq, br, j, g, bs int32
	var bt, c9, k, bu, bv, bw, bx, by, bz, bA, bB, bC, R, S, bD, bE int32
	var bF, o, p, q, l, bG, bH, T, U, V, bI, bJ, W, u, bK, bL int32
	var bM, v, w, bN, bO, h, X, bP, bQ, Y, bR, bS, Z, bT, bU, aa int32
	var bV, bW, ab, bX, bY, ac, bZ, b0, ad, b1, b2, ae, b3, b4, b5, af int32
	var da, db, dc, ag, b6, b7, ah, b8, b9, ai, ca, cb, aj, cc, cd, ak int32
	var ce, cf, al, cg, ch, am, ci, cj, an, ck, cl, cm, x int32
	var ao, dd, de, df, dg int64
	_, _ = cR, dc
	cn = m.G0
	b = cn - 144
	m.G0 = b
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	r = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = co
	dd = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = de
	df = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto g
	}
	if ap == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 21127
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21592
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, J+102398, b)
	a = m.M
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah == 0 {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b8 {
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b9
	if b9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ai == 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cb
	if cb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aj == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ak == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if al == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cg {
		goto l
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ch
	if ch != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if am == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if an == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	cm = m.G1
	Fn1196(m, cm+21109, 63, cm+1522)
	a = m.M
	x = 0
c:
	m.G0 = b + 144
	return x
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ag == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b6 {
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b7
	if b7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 21127
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 21592
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, af+102398, b+32)
	a = m.M
	goto g
d:
	a3 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cU = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[35])))
	aw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[36])))
	cV = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cU, aw, cV)
	a = m.M
	if s == 0 {
		goto Q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		d = s
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + 1
	d = s
C:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c0 = m.G28
	if cZ == c0 {
		goto R
	}
	c = 0
	e = d
	bb = b + 64 | 4
	bc = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	c1 = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[37])))
	if i == 0 {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bd + 1
U:
	n = m.Env.PyObject_Vectorcall(m, e, bb, bc, i)
	a = m.M
	if c == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if n == 0 {
		goto p
	}
	bk = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[35])))
	az = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[38])))
	c3 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, c2, az, c3)
	a = m.M
	if t == 0 {
		goto V
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		f = t
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bl + 1
	f = t
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c8 = m.G28
	if c7 == c8 {
		goto W
	}
	j = f
	g = 0
	bs = b + 64 | 4
	bt = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	c9 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[39])))
	if k == 0 {
		goto Y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bu + 1
Z:
	bv = m.Env.PyObject_Vectorcall(m, j, bs, bt, k)
	a = m.M
	if g == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if bv != 0 {
		v = bv
		w = n
		goto I
	}
J:
	bC = m.G1
	Fn1196(m, bC+21109, 82, bC+1522)
	a = m.M
	v = 0
	w = n
I:
	bN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bN {
		h = v
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bO
	if bO != 0 {
		h = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = v
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if X == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bP {
		goto r
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bQ
	if bQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Y == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bR {
		goto s
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bS
	if bS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Z == 0 {
		goto t
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bT {
		goto t
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bU
	if bU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aa == 0 {
		goto u
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bV {
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bW
	if bW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ab == 0 {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ac == 0 {
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0
	if b0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ad == 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b1 {
		goto x
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ae == 0 {
		x = h
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b3 {
		x = h
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b4
	if b4 != 0 {
		x = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	x = h
	goto c
y:
	if l2 != 2 {
		goto P
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aV {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aV + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aW + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	cC = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aX {
		goto ac
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aX + 1
ac:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cE
	cF = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[34])))
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aY + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	cG = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aZ {
		goto ae
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aZ + 1
ae:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = m.G24
	a0 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < a0 {
		goto af
	}
	cK = m.G24
	*(*int32)(unsafe.Add(a, uint32(cK))) = a0 + 1
af:
	cL = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cL
	H = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a1 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	cM = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < a2 {
		goto ah
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = a2 + 1
ah:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	cO = m.G24
	K = I
	L = G
	N = H
	O = I
	P = I
	Q = cO
	goto d
z:
	as = 0
	cp = m.G1
	cq = Fn1247(m, l3, l1+l2<<2, b+64, as, b+112, l2, ap, cp+21127, as)
	a = m.M
	if cq < as {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aF != 0 {
		y = aF
		goto ai
	}
	cr = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aG {
		goto aj
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aG + 1
aj:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	y = aH
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aI != 0 {
		A = aI
		goto ak
	}
	ct = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[34])))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	A = z
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aK != 0 {
		B = aK
		goto am
	}
	cu = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aL {
		goto an
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aL + 1
an:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	B = aM
am:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aN != 0 {
		C = aN
		goto ao
	}
	cw = m.G24
	aO = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aO {
		goto ap
	}
	cx = m.G24
	*(*int32)(unsafe.Add(a, uint32(cx))) = aO + 1
ap:
	aP = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	C = aP
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aQ != 0 {
		E = aQ
		goto aq
	}
	D = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aR + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	E = D
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aS != 0 {
		F = aS
		goto as
	}
	cy = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aT {
		goto at
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aT + 1
at:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	F = aU
as:
	if 1 < uint32(l2) {
		K = F
		L = A
		N = E
		O = y
		P = B
		Q = C
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if cA == 0 {
		b5 = l2
		goto B
	}
	at = l2 + 1
	if at == 2 {
		K = F
		L = A
		N = E
		O = y
		P = B
		Q = C
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+112+at<<2)))
	if cB == 0 {
		b5 = at
		goto B
	}
	K = F
	L = A
	N = E
	O = y
	P = B
	Q = C
	goto d
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aE + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	goto z
O:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	goto A
p:
	bM = m.G1
	Fn1196(m, bM+21109, 74, bM+1522)
	a = m.M
	h = 0
	goto e
Q:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aw
	}
	cW = m.G17
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a5, cX)
	a = m.M
	if cY == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a6 = Fn1198(m, aw)
	a = m.M
	if a6 == 0 {
		goto p
	}
	d = a6
	goto C
R:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a8 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a8 + 1
ay:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	c = ay
	e = ax
	bb = b + 64
	bc = 2
	goto S
f:
	bK = m.G1
	Fn1196(m, bK+21109, W, bK+1522)
	a = m.M
	bL = 0
	if u != 0 {
		v = bL
		w = u
		goto I
	}
	h = bL
	goto e
L:
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bI {
		W = T
		u = U
		goto f
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bJ
	if bJ != 0 {
		W = T
		u = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	W = T
	u = U
	goto f
a:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	if q == 0 {
		W = o
		u = p
		goto f
	}
	T = o
	U = p
	V = q
	goto L
Y:
	bF = 82
	if g == 0 {
		T = bF
		U = n
		V = j
		goto L
	}
	o = bF
	p = n
	q = j
	l = g
	goto a
T:
	R = 74
	S = 0
	if c != 0 {
		goto az
	}
	o = R
	p = 0
	q = S
	l = e
	goto a
V:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aA
	}
	c4 = m.G17
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, bm, c5)
	a = m.M
	if c6 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bn = Fn1198(m, az)
	a = m.M
	if bn == 0 {
		goto J
	}
	f = bn
	goto F
W:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bo + 1
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bp {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bp + 1
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	j = aA
	g = aB
	bs = b + 64
	bt = 3
	goto X
az:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bD <= 1073741823) {
		o = R
		p = 0
		q = S
		l = e
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		o = R
		p = 0
		q = S
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = R
	p = 0
	q = S
	l = e
	goto a
}
func Fn5017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, mG, b, mH, mI, mJ, ev, mK, ew, ex, ey, mL, cJ, mM, aS, ez int32
	var eA, mN, mO, mP, cK, cL, eB, aT, mQ, mR, eC, eD, eE, eF, cM, mS int32
	var mT, mU, mV, au, eG, eH, eI, eJ, mW, mX, mY, eK, mZ, eL, eM, eN int32
	var eO, eP, m0, cN, m1, aU, eQ, eR, m2, m3, m4, eS, C, m5, m6, bX int32
	var cO, eT, eU, eV, eW, aV, eX, eY, eZ, e0, m7, bY, e1, e2, cP, e3 int32
	var e4, D, m8, m9, na, nb, e5, e6, e7, e8, e9, cQ, nc, nd, ne, nf int32
	var av, bZ, b0, fa, fb, fc, ng, cR, nh, aW, fd, fe, ni, nj, nk, ff int32
	var cS, fg, aX, fh, fi, fj, fk, cT, fl, nl, nm, nn, no, aw, b1, b2 int32
	var fm, fn, fo, np, cU, nq, aY, fp, fq, nr, ns, nt, fr, cV, U, fs int32
	var nu, cW, nv, aZ, ft, fu, nw, nx, ny, fv, cX, a0, nz, nA, b3, cY int32
	var fw, fx, fy, fz, ax, a1, fA, fB, c, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, V, nB, cZ, af, nC, fK, c0, fL, c1, fM, nD, c2, E, F, fN int32
	var nE, c3, nF, a2, fO, fP, nG, nH, nI, c4, ag, nJ, fQ, nK, fR, nL int32
	var nM, d, a3, fS, fT, nN, a4, nO, nP, c5, nQ, nR, nS, nT, G, nU int32
	var nV, nW, nX, nY, c6, fU, fV, fW, fX, nZ, a5, n0, n1, c7, n2, n3 int32
	var n4, n5, H, n6, n7, n8, n9, oa, c8, fY, fZ, c9, a6, f0, f1, f2 int32
	var f3, ob, da, oc, a7, f4, f5, od, oe, of, f6, db, a8, og, oh, f7 int32
	var f8, f9, ga, u, oi, dc, ah, oj, gb, dd, gc, de, gd, ok, W, s int32
	var v, ge, gf, ol, df, om, a9, gg, gh, on, oo, op, gi, dg, gj, ai int32
	var gk, oq, dh, or, ba, gl, gm, os, ot, ou, gn, ay, gp, ov, ow, bb int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, aj int32
	var gF, gG, di, gH, gI, X, dj, gJ, az, gK, aA, gL, I, g, gM, ox int32
	var dk, oy, bc, gN, gO, oz, oA, oB, dl, j, oC, oD, oE, oF, gP, oG int32
	var gQ, dm, gR, dn, do, gS, gT, dp, gU, oH, bd, gV, dq, dr, gW, oI int32
	var gX, ds, aB, oJ, oK, oL, b4, dt, gY, du, gZ, oM, g0, dv, g1, oN int32
	var g2, be, dw, oO, b5, g3, g4, g5, oP, oQ, b6, g6, g7, g8, g9, ha int32
	var hb, dx, b7, hc, hd, he, hf, b8, hg, hh, hi, hj, hk, hl, hm, hn int32
	var oR, ho, hp, hq, hr, hs, oS, dy, oT, bf, ht, hu, oU, oV, oW, hv int32
	var ak, dz, b9, hw, hx, hy, hz, oX, dA, oY, bg, hA, hB, oZ, o0, o1 int32
	var hC, al, hD, hE, hF, hG, hH, hI, hJ, hK, hL, o2, dB, o3, bh, hM int32
	var hN, o4, o5, o6, hO, dC, hP, bi, hQ, o7, dD, o8, bj, hR, hS, o9 int32
	var pa, pb, hT, bk, hU, pc, pd, bl, hV, hW, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, pe, dE, pf, bm, h5, h6, pg, ph, pi, dF, J, pj, pk, pl int32
	var pm, h7, h8, h9, ia, ib, ic, id, pn, dG, po, bn, ie, ig, pp, pq int32
	var pr, dH, bo, ih, ii, ij, ik, il, ps, im, in, io, ip, iq, pt, dI int32
	var pu, bp, ir, is, pv, pw, px, it, dJ, iu, py, dK, pz, bq, iv, iw int32
	var pA, pB, pC, ix, dL, br, pD, pE, iy, iz, iA, iB, iC, pF, dM, pG int32
	var bs, iD, iE, pH, pI, pJ, iF, dN, bt, pK, pL, iG, iH, iI, iJ, iK int32
	var pM, pN, aC, iL, pO, pP, bu, iM, pQ, pR, bv, iN, iO, iP, iQ, iR int32
	var iS, bw, iT, pS, dO, pT, bx, iU, iV, pU, pV, pW, iW, aD, iX, pX int32
	var pY, by, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, am, pZ, dP, an int32
	var p0, i8, dQ, i9, dR, ja, p1, K, aE, L, jb, p2, p3, ca, jc, jd int32
	var je, jf, jg, jh, ji, jj, jk, jl, jm, p4, cb, dS, p5, p6, bz, jn int32
	var jo, Y, dT, jp, aF, jq, aG, jr, N, h, js, p7, dU, p8, bA, jt int32
	var ju, p9, qa, qb, jv, k, qc, qd, qe, qf, jw, qg, jx, dV, jy, dW int32
	var dX, jz, jA, dY, jB, qh, bB, jC, dZ, d0, jD, qi, jE, d1, aH, qj int32
	var qk, ql, cc, d2, jF, d3, jG, qm, jH, d4, jI, qn, jJ, bC, d5, qo int32
	var cd, jK, jL, qp, qq, ce, jM, jN, jO, jP, jQ, jR, cf, jS, t, jT int32
	var qr, jU, qs, jV, qt, qu, Z, jW, qv, cg, qw, qx, qy, jX, O, jY int32
	var jZ, qz, ch, qA, qB, qC, j0, aa, j1, qD, qE, j2, qF, qG, j3, j4 int32
	var j5, j6, j7, ci, j8, j9, ka, kb, kc, qH, d6, qI, bD, kd, ke, qJ int32
	var qK, qL, kf, w, qM, kg, qN, kh, qO, qP, aI, bE, qQ, qR, d7, d8 int32
	var ki, kj, kk, kl, aJ, bF, km, kn, bG, ko, kp, kq, kr, ks, kt, bH int32
	var qS, ku, kv, kw, kx, qT, qU, ky, bI, kz, kA, kB, kC, kD, kE, kF int32
	var cj, kG, kH, kI, kJ, ck, kK, kL, bJ, bK, kM, d9, kN, ab, bL, ac int32
	var bM, bN, cl, kO, kP, kQ, kR, kS, P, ea, qV, kT, kU, eb, kV, bO int32
	var kW, ec, kX, bP, bQ, kY, kZ, k0, k1, cm, k2, k3, k4, k5, k6, k7 int32
	var aK, cn, co, qW, qX, cp, k8, k9, la, lb, lc, ld, ed, aL, aM, le int32
	var cq, lf, lg, lh, li, bR, lj, lk, ll, lm, ln, bS, e, f, n, o int32
	var p, cr, lo, lp, lq, lr, q, r, x, ls, cs, lt, lu, lv, lw, lx int32
	var ct, ly, lz, ad, ee, lA, aN, lB, aO, lC, i, Q, lD, qY, ef, qZ int32
	var bT, lE, lF, q0, q1, q2, lG, l, q3, q4, q5, q6, lH, q7, lI, eg int32
	var lJ, eh, ei, lK, lL, ej, lM, q8, bU, lN, ek, el, lO, q9, lP, em int32
	var aP, ra, rb, rc, cu, en, lQ, eo, lR, rd, lS, ep, lT, re, lU, bV int32
	var eq, rf, cv, lV, lW, rg, rh, cw, lX, lY, lZ, l5, l6, l7, cx, l8 int32
	var l9, ma, ri, rj, cy, mb, mc, md, me, mf, aQ, cz, cA, rk, rl, cB int32
	var mg, mh, mi, mj, mk, ml, er, ae, mm, cC, mn, mo, mp, mq, mr, ms int32
	var bW, ao, aR, mt, y, z, A, cD, mu, mv, R, S, T, cE, mw, mx int32
	var cF, es, my, et, cG, mz, mA, mB, eu, ap, aq, ar, as, mC, mD, cH int32
	var at, cI, mE, mF int32
	_, _, _, _, _ = oQ, qq, qX, rh, rl
	B = 0
	mG = m.G0
	b = mG - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	mH = m.G5
	mI = m.G24
	mJ = m.G23
	ev = base.B2i32(l3 == mJ) | (base.B2i32(l3 == mI) | base.B2i32(l3 == mH))
	if ev != 1 {
		goto cB
	}
	mK = m.G23
	ex = base.B2i32(l3 == mK)
cC:
	if ex == 0 {
		goto aM
	}
	ey = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[40])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[41])))
	mM = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, mL, cJ, mM)
	a = m.M
	if aS == 0 {
		goto cD
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ez {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ez + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	aT = aS
cF:
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[42])))
	eC = m.Env.PyObject_HasAttrWithError(m, aT, mR)
	a = m.M
	if eC == -1 {
		goto aN
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eD {
		goto aO
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eE
	if eE != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aO:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eF
	if eC != 0 {
		goto aM
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cM
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mT
	mU = m.G35
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	au = Fn4847(m, mV, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	Fn4827(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cM
	if au != 0 {
		goto cG
	}
	cF = b
	es = eF
	my = 930
	et = 0
cH:
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+52))
	if cG == 0 {
		goto F
	}
	mz = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mz {
		goto F
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mA
	if mA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
F:
	mB = m.G1
	Fn4841(m, mB+30675, my, mB+890)
	a = m.M
	eu = 0
	if et == eu {
		cH = cF
		at = es
		cI = eu
		goto G
	}
	ap = cF
	aq = es
	ar = eu
	as = et
x:
	mC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < mC {
		cH = ap
		at = aq
		cI = ar
		goto G
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = mD
	if mD != 0 {
		cH = ap
		at = aq
		cI = ar
		goto G
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	cH = ap
	at = aq
	cI = ar
G:
	if at == 0 {
		goto H
	}
	mE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mE {
		goto H
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mF
	if mF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
H:
	m.G0 = cH + 64
	return cI
c:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cE == 0 {
		goto I
	}
	mw = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < mw {
		goto I
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = mx
	if mx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
I:
	cF = b
	es = R
	my = T
	et = S
	goto cH
b:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cD == 0 {
		goto J
	}
	mu = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mu {
		goto J
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = mv
	if mv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
J:
	R = y
	S = A
	T = z
	goto c
aM:
	mW = m.G5
	mX = m.G24
	mY = m.G23
	eK = base.B2i32(l4 == mY) | (base.B2i32(l4 == mX) | base.B2i32(l4 == mW))
	if eK != 1 {
		goto cI
	}
	mZ = m.G23
	eN = base.B2i32(l4 == mZ)
cJ:
	if eN == 0 {
		goto aP
	}
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eO
	eP = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[40])))
	cN = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[44])))
	m1 = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, m0, cN, m1)
	a = m.M
	if aU == eO {
		goto cK
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eQ {
		C = aU
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eQ + 1
	C = aU
aQ:
	m5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m6 = m.G28
	if m5 == m6 {
		goto cL
	}
	aV = C
	eX = 0
	eY = b + 36
	eZ = -2147483648
cM:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eX
	m7 = Fn4847(m, aV, eY, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m7
	bY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bY == e0 {
		goto K
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e1 {
		goto K
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = e2
	if e2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
K:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	e3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e3 {
		goto aR
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e4
	if e4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aR:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D != 0 {
		goto cN
	}
	R = 0
	S = cP
	T = 932
	goto c
cG:
	eG = 0
	Fn4940(m, au, eG)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eH {
		goto aS
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eI
	if eI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aS:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eJ
	R = eJ
	S = eG
	T = 930
	goto c
aN:
	y = B
	z = 929
	A = 0
	goto b
cB:
	ew = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if ew < 0 {
		goto aN
	}
	ex = ew
	goto cC
cD:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto aT
	}
	mN = m.G17
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, eA, mO)
	a = m.M
	if mP != 0 {
		goto cO
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	R = cK
	S = cK
	T = 929
	goto c
aT:
	cL = Fn4865(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	if cL != 0 {
		aT = cL
		goto cF
	}
	eB = 0
	R = eB
	S = eB
	T = 929
	goto c
cO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
cI:
	eL = 0
	eM = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if eL <= eM {
		eN = eM
		goto cJ
	}
	y = 0
	z = 931
	A = eL
	goto b
aU:
	mt = 0
	y = mt
	z = 932
	A = mt
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	R = 0
	S = ao
	T = aR
	goto c
aP:
	fo = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[40])))
	cU = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[45])))
	nq = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, np, cU, nq)
	a = m.M
	if aY == 0 {
		goto cP
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fp {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fp + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	U = aY
cR:
	fs = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[40])))
	cW = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[46])))
	nv = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, nu, cW, nv)
	a = m.M
	if aZ == 0 {
		goto cS
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ft {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ft + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	a0 = aZ
cU:
	nz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	nA = m.G28
	if nz == nA {
		goto cV
	}
	ax = 0
	a1 = U
	fA = b + 36
	fB = -2147483646
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	c = Fn4847(m, a1, fA, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	if ax == 0 {
		goto L
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fC {
		goto L
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fD
	if fD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
L:
	fE = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fE {
		goto aV
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fF
	if fF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aV:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fH {
		goto aW
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fI
	if fI != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aW:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fJ
	if c == fJ {
		bW = fG
		goto h
	}
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nB = *(*int32)(unsafe.Add(a, uint32(V)+92))
	cZ = nB
cX:
	af = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if af == 0 {
		goto cY
	}
	nC = m.G5
	if af != nC {
		goto cZ
	}
cY:
	fK = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if fK != 0 {
		cZ = fK
		goto cX
	}
	c0 = 0
	c2 = c0
	E = c0
	F = c0
c0:
	fN = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[40])))
	c3 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[47])))
	nF = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, nE, c3, nF)
	a = m.M
	if a2 == 0 {
		goto c1
	}
	fO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fO {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fO + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	ag = a2
c3:
	nJ = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[48])))
	nK = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if fR == 0 {
		goto c4
	}
	nL = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, ag, fQ)
	a = m.M
	d = nL
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	a3 = 947
	if d == 0 {
		bS = a3
		goto i
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fS {
		goto aX
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fT
	if fT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	nN = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[49])))
	nO = m.G5
	if a4 != nO {
		goto c6
	}
	nP = m.G5
	if d != nP {
		goto y
	}
M:
	hm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hm {
		goto aY
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hn
	if hn != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
d:
	if ev == 0 {
		goto c7
	}
	oR = m.G23
	hq = base.B2i32(l3 == oR)
c8:
	if hq == 0 {
		goto z
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hr {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hr + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	hs = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[40])))
	dy = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[50])))
	oT = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, oS, dy, oT)
	a = m.M
	if bf == 0 {
		goto da
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ht {
		ak = bf
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ht + 1
	ak = bf
aZ:
	dz = 0
	b9 = 957
	hw = Fn4983(m, l1, ak)
	a = m.M
	if hw < dz {
		n = dz
		o = ak
		p = b9
		goto e
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hx {
		goto a0
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hy
	if hy != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a0:
	if hw != 0 {
		goto db
	}
	hz = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[40])))
	dA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[51])))
	oY = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, oX, dA, oY)
	a = m.M
	if bg == 0 {
		goto dc
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hA {
		al = bg
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hA + 1
	al = bg
a1:
	hD = Fn4983(m, l1, al)
	a = m.M
	if hD < 0 {
		e = al
		f = b9
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hE {
		goto a2
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hF
	if hF != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a2:
	hG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hG {
		goto a3
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hH
	if hH != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if hD != 0 {
		goto a4
	}
z:
	h4 = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[40])))
	dE = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[52])))
	pf = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, pe, dE, pf)
	a = m.M
	if bm == 0 {
		goto dd
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < h5 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = h5 + 1
de:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	J = bm
df:
	pj = m.G23
	if J == pj {
		goto a5
	}
	pk = m.G24
	if J == pk {
		goto a5
	}
	pl = m.G5
	if J != pl {
		goto dg
	}
a5:
	pm = m.G23
	h9 = base.B2i32(J == pm)
dh:
	ia = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ia {
		goto a6
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ib
	if ib != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a6:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ic
	if h9 == ic {
		goto j
	}
	id = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[40])))
	dG = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[51])))
	po = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, pn, dG, po)
	a = m.M
	if bn == 0 {
		goto di
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ie {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ie + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	bo = bn
dk:
	ih = 0
	ii = Fn4983(m, l1, bo)
	a = m.M
	if ii < ih {
		ll = ih
		goto a7
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ij {
		goto a8
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ik
	if ik != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
a8:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = il
	if ii == il {
		goto j
	}
	if eK == 0 {
		goto dl
	}
	ps = m.G23
	io = base.B2i32(l4 == ps)
dm:
	if io == 0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	ip = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ip {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ip + 1
do:
	iq = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[40])))
	dI = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[53])))
	pu = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, pt, dI, pu)
	a = m.M
	if bp == 0 {
		goto dp
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ir {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ir + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bp
	bw = bp
dr:
	iT = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[40])))
	dO = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[54])))
	pT = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, pS, dO, pT)
	a = m.M
	if bx == 0 {
		goto ds
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iU {
		aD = bx
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = iU + 1
	aD = bx
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	iX = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pX
	pY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	by = m.Env.PyObject_VectorcallMethod(m, pY, b+32, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	iY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iY {
		goto ba
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iZ
	if iZ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	i0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < i0 {
		goto bb
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = i1
	if i1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bb:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < i3 {
		goto bc
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = i4
	if i4 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bc:
	if by != 0 {
		goto dt
	}
	e = i2
	f = 961
a:
	n = 0
	o = e
	p = f
e:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cr == 0 {
		q = n
		r = o
		x = p
		goto f
	}
	lo = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lo {
		q = n
		r = o
		x = p
		goto f
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lp
	if lp != 0 {
		q = n
		r = o
		x = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	q = n
	r = o
	x = p
f:
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ls
	cs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cs == ls {
		goto N
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < lt {
		goto N
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = lu
	if lu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
N:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lv
	if r == lv {
		goto O
	}
	lw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lw {
		goto O
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lx
	if lx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ct == 0 {
		goto P
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ly {
		goto P
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lz
	if lz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
P:
	ad = *(*int32)(unsafe.Add(a, uint32(V)+88))
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(V)+88)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	if ad != 0 {
		goto du
	}
	lA = 0
	i = lA
	Q = lA
Q:
	lD = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[40])))
	ef = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[57])))
	qZ = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, qY, ef, qZ)
	a = m.M
	if bT == 0 {
		goto dv
	}
	lE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < lE {
		l = bT
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = lE + 1
	l = bT
bd:
	if i == l {
		cv = 1
		goto R
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+84))
	if -1 < q4 {
		goto S
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if q5&64 == 0 {
		goto S
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(q6)+84))
	if -1 < lH {
		goto be
	}
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if q7&64 == 0 {
		goto be
	}
	lI = 1
	if i == l {
		bU = lI
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if eg == 0 {
		goto dw
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	if 1 <= lJ {
		goto dx
	}
	lN = 0
dy:
	cv = lN
R:
	lV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lV {
		goto bf
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lW
	if lW != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bf:
	if ad == 0 {
		goto bg
	}
	rg = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if rg == Q {
		goto bg
	}
	rh = m.Env.PyException_SetTraceback(m, ad, Q)
	a = m.M
bg:
	cw = *(*int32)(unsafe.Add(a, uint32(V)+88))
	*(*int32)(unsafe.Add(a, uint32(V)+88)) = ad
	if cw == 0 {
		goto T
	}
	lX = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lX {
		goto T
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lY
	if lY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
T:
	if i == 0 {
		goto U
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lZ {
		goto U
	}
	l5 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = l5
	if l5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	if Q == 0 {
		goto V
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < l6 {
		goto V
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = l7
	if l7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cx
	if cv == cx {
		ae = x
		goto A
	}
	l8 = m.G1
	Fn4841(m, l8+30675, x, l8+890)
	a = m.M
	Fn4842(m, V, b+56, b+60, b+52)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l9 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l9 + 1
dz:
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ma
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	cy = m.Env.PyObject_VectorcallMethod(m, rj, b+8, int32(-2147483647), ma)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mb {
		goto bh
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mc
	if mc != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bh:
	if cy != 0 {
		goto dA
	}
	ae = 977
A:
	mm = *(*int32)(unsafe.Add(a, uint32(V)+92))
	cC = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = c2
	if cC == 0 {
		goto W
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mn {
		goto W
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = mo
	if mo != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
W:
	if E == 0 {
		goto X
	}
	mp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mp {
		goto X
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mq
	if mq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	if F == 0 {
		y = q
		z = ae
		A = c
		goto b
	}
	mr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mr {
		y = q
		z = ae
		A = c
		goto b
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ms
	if ms != 0 {
		y = q
		z = ae
		A = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = q
	z = ae
	A = c
	goto b
cK:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto dB
	}
	m2 = m.G17
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = m.Env.PyErr_GivenExceptionMatches(m, eR, m3)
	a = m.M
	if m4 == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	eS = Fn4865(m, cN)
	a = m.M
	if eS == 0 {
		goto aU
	}
	C = eS
	goto aQ
cL:
	bX = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bX
	cO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eT {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eT + 1
dC:
	eU = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < eU {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = eU + 1
dD:
	eV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eV {
		goto bi
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eW
	if eW != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bi:
	aV = cO
	eX = bX
	eY = b + 32
	eZ = 1
	goto cM
cN:
	m8 = m.G23
	if D == m8 {
		goto bj
	}
	m9 = m.G24
	if D == m9 {
		goto bj
	}
	na = m.G5
	if D != na {
		goto dE
	}
bj:
	nb = m.G23
	e7 = base.B2i32(D == nb)
dF:
	e8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e8 {
		goto bk
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e9
	if e9 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bk:
	if e7 != 0 {
		goto dG
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cQ
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nd
	ne = m.G35
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	av = Fn4847(m, nf, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	Fn4827(m, cQ)
	a = m.M
	bZ = 933
	if av != 0 {
		goto dH
	}
	R = 0
	S = cQ
	T = bZ
	goto c
dE:
	e5 = 0
	e6 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if e5 <= e6 {
		e7 = e6
		goto dF
	}
	y = 0
	z = 932
	A = e5
	goto b
dG:
	fc = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[40])))
	cR = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[51])))
	nh = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, ng, cR, nh)
	a = m.M
	if aW == 0 {
		goto dI
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fd {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fd + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	aX = aW
dK:
	fh = 0
	fi = Fn4991(m, l1, aX)
	a = m.M
	if fh <= fi {
		goto dL
	}
	y = 0
	z = 934
	A = fh
	goto b
dH:
	b0 = 0
	Fn4940(m, av, b0)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fa {
		ao = b0
		aR = bZ
		goto g
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fb
	if fb != 0 {
		ao = b0
		aR = bZ
		goto g
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	ao = b0
	aR = bZ
	goto g
dI:
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == 0 {
		goto bl
	}
	ni = m.G17
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_GivenExceptionMatches(m, fe, nj)
	a = m.M
	if nk != 0 {
		goto dM
	}
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ff
	fg = ff
dN:
	R = 0
	S = fg
	T = 934
	goto c
bl:
	cS = Fn4865(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cS
	if cS != 0 {
		aX = cS
		goto dK
	}
	fg = cP
	goto dN
dM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bl
dL:
	fj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fj {
		goto bm
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fk
	if fk != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bm:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cT
	if fi == cT {
		goto aP
	}
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fl
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nm
	nn = m.G35
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	aw = Fn4847(m, no, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	Fn4827(m, fl)
	a = m.M
	b1 = 935
	if aw == 0 {
		R = 0
		S = cT
		T = b1
		goto c
	}
	b2 = 0
	Fn4940(m, aw, b2)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fm {
		ao = b2
		aR = b1
		goto g
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fn
	if fn != 0 {
		ao = b2
		aR = b1
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ao = b2
	aR = b1
	goto g
h:
	y = bW
	z = 936
	A = 0
	goto b
cP:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto bn
	}
	nr = m.G17
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	nt = m.Env.PyErr_GivenExceptionMatches(m, fq, ns)
	a = m.M
	if nt != 0 {
		goto dO
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fr
	bW = fr
	goto h
bn:
	cV = Fn4865(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	if cV == 0 {
		bW = B
		goto h
	}
	U = cV
	goto cR
dO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
cS:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto bo
	}
	nw = m.G17
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = m.Env.PyErr_GivenExceptionMatches(m, fu, nx)
	a = m.M
	if ny != 0 {
		goto dP
	}
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fv
	bW = fv
	goto h
bo:
	cX = Fn4865(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cX
	if cX == 0 {
		bW = B
		goto h
	}
	a0 = cX
	goto cU
dP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
cV:
	b3 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fw {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fw + 1
dQ:
	fx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fx {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fx + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	fy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fy {
		goto bp
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fz
	if fz != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bp:
	ax = cY
	a1 = b3
	fA = b + 32
	fB = 3
	goto cW
cZ:
	fL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fL {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fL + 1
dS:
	c1 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fM {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fM + 1
dT:
	nD = m.Env.PyException_GetTraceback(m, af)
	a = m.M
	c2 = af
	E = c1
	F = nD
	goto c0
bq:
	lr = 0
	q = lr
	r = lr
	x = lq
	goto f
br:
	lq = 947
	goto bq
c1:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto dU
	}
	nG = m.G17
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = m.Env.PyErr_GivenExceptionMatches(m, fP, nH)
	a = m.M
	if nI == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	c4 = Fn4865(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c4
	if c4 == 0 {
		goto br
	}
	ag = c4
	goto c3
c4:
	nM = m.Env.PyObject_GetAttr(m, ag, fQ)
	a = m.M
	d = nM
	goto c5
i:
	e = 0
	f = bS
	goto a
bs:
	if fX == 0 {
		goto M
	}
	nZ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[61])))
	n0 = m.G5
	if a5 != n0 {
		goto dV
	}
	n1 = m.G5
	if d != n1 {
		goto B
	}
	a6 = 0
C:
	f0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f0 {
		goto bt
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f1
	if f1 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bt:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f2
	if a6 == f2 {
		goto d
	}
	f3 = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[40])))
	da = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[41])))
	oc = *(*int32)(unsafe.Add(a, uint32(da)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, ob, da, oc)
	a = m.M
	if a7 == 0 {
		goto dW
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f4 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = f4 + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = a7
dY:
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[62])))
	f7 = m.Env.PyObject_HasAttrWithError(m, a8, oh)
	a = m.M
	if f7 == -1 {
		goto bu
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f8 {
		goto bv
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f9
	if f9 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bv:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ga
	if f7 == ga {
		goto d
	}
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oi = *(*int32)(unsafe.Add(a, uint32(u)+92))
	dc = oi
dZ:
	ah = *(*int32)(unsafe.Add(a, uint32(dc)))
	if ah == 0 {
		goto d0
	}
	oj = m.G5
	if ah != oj {
		goto d1
	}
d0:
	gb = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if gb != 0 {
		dc = gb
		goto dZ
	}
	dd = 0
	W = dd
	s = dd
	v = dd
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ge {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ge + 1
d3:
	gf = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[40])))
	df = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[63])))
	om = *(*int32)(unsafe.Add(a, uint32(df)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, ol, df, om)
	a = m.M
	if a9 == 0 {
		goto d4
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gg {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gg + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	ai = a9
d6:
	gk = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[40])))
	dh = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[62])))
	or = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, oq, dh, or)
	a = m.M
	if ba == 0 {
		goto d7
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gl {
		ay = ba
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gl + 1
	ay = ba
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	gp = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	bb = m.Env.PyObject_VectorcallMethod(m, ow, b+32, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bb
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gq {
		goto bx
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gr
	if gr != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gs {
		goto by
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gt
	if gt != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gu {
		goto bz
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gv
	if gv != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bz:
	if bb != 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
D:
	X = *(*int32)(unsafe.Add(a, uint32(u)+88))
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dj
	if X != 0 {
		goto d9
	}
	gJ = 0
	I = gJ
	g = gJ
Y:
	gM = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[40])))
	dk = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[57])))
	oy = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, ox, dk, oy)
	a = m.M
	if bc == 0 {
		goto ea
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gN {
		j = bc
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gN + 1
	j = bc
bA:
	if g == j {
		b5 = 1
		goto Z
	}
	oC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+84))
	if -1 < oD {
		goto aa
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if oE&64 == 0 {
		goto aa
	}
	oF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(oF)+84))
	if -1 < gP {
		goto bB
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if oG&64 == 0 {
		goto bB
	}
	gQ = 1
	if g == j {
		bd = gQ
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if dm == 0 {
		goto eb
	}
	gR = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	if 1 <= gR {
		goto ec
	}
	gV = 0
ed:
	b5 = gV
Z:
	g3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g3 {
		goto bC
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g4
	if g4 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bC:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g5
	if X == g5 {
		goto bD
	}
	oP = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if oP == I {
		goto bD
	}
	oQ = m.Env.PyException_SetTraceback(m, X, I)
	a = m.M
bD:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = X
	if b6 == 0 {
		goto ab
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g6 {
		goto ab
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = g7
	if g7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ab:
	if g == 0 {
		goto ac
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g8 {
		goto ac
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g9
	if g9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	if I == 0 {
		goto ad
	}
	ha = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ha {
		goto ad
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hb
	if hb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dx
	if b5 != 0 {
		goto ee
	}
	Fn4843(m, u, s, W, v)
	a = m.M
	e = dx
	f = 950
	goto a
y:
	G = m.Env.PyObject_RichCompare(m, d, a4, int32(3))
	a = m.M
	if G == 0 {
		bS = a3
		goto i
	}
	nU = m.G23
	if G == nU {
		goto bE
	}
	nV = m.G24
	if G == nV {
		goto bE
	}
	nW = m.G5
	if G != nW {
		goto ef
	}
bE:
	nX = m.G23
	c6 = base.B2i32(G == nX)
eg:
	fU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fU {
		goto bF
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fV
	if fV != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bF:
	fW = 0
	if c6 < fW {
		e = fW
		f = a3
		goto a
	}
	fX = c6
	goto bs
c6:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nQ = m.G22
	if c5 == nQ {
		goto y
	}
	nR = m.G25
	if c5 != nR {
		goto eh
	}
	if d == a4 {
		goto M
	}
	goto y
eh:
	nS = m.G11
	if c5 != nS {
		goto y
	}
	if d == a4 {
		goto M
	}
	nT = m.Env.PyUnicode_Equal(m, d, a4)
	a = m.M
	fX = base.B2i32(nT == 0)
	goto bs
ef:
	nY = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	c6 = nY
	goto eg
B:
	H = m.Env.PyObject_RichCompare(m, d, a5, int32(3))
	a = m.M
	if H == 0 {
		bS = a3
		goto i
	}
	n6 = m.G23
	if H == n6 {
		goto bG
	}
	n7 = m.G24
	if H == n7 {
		goto bG
	}
	n8 = m.G5
	if H != n8 {
		goto ei
	}
bG:
	n9 = m.G23
	c8 = base.B2i32(H == n9)
ej:
	fY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fY {
		goto bH
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fZ
	if fZ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bH:
	c9 = 0
	if c8 < c9 {
		n = c9
		o = c9
		p = a3
		goto e
	}
	a6 = c8
	goto C
dV:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n2 = m.G22
	if c7 == n2 {
		goto B
	}
	n3 = m.G25
	if c7 != n3 {
		goto ek
	}
	if d != a5 {
		goto B
	}
	a6 = 0
	goto C
ek:
	n4 = m.G11
	if c7 != n4 {
		goto B
	}
	if d == a5 {
		a6 = 0
		goto C
	}
	n5 = m.Env.PyUnicode_Equal(m, d, a5)
	a = m.M
	a6 = base.B2i32(n5 == 0)
	goto C
ei:
	oa = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	c8 = oa
	goto ej
d1:
	gc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gc {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gc + 1
el:
	de = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gd {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gd + 1
em:
	ok = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	W = ah
	s = de
	v = ok
	goto d2
bu:
	e = 0
	f = 948
	goto a
dW:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto bI
	}
	od = m.G17
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_GivenExceptionMatches(m, f5, oe)
	a = m.M
	if of != 0 {
		goto en
	}
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f6
	e = f6
	f = 948
	goto a
bI:
	db = Fn4865(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = db
	if db == 0 {
		goto bu
	}
	a8 = db
	goto dY
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bI
bJ:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
E:
	gF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gF {
		goto bK
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gG
	if gG != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bK:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = di
	if aj == di {
		goto D
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gH {
		goto D
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gI
	if gI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto D
d4:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto bL
	}
	on = m.G17
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_GivenExceptionMatches(m, gh, oo)
	a = m.M
	if op != 0 {
		goto eo
	}
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gi
	aj = gi
	goto E
bL:
	dg = Fn4865(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	gj = 0
	if dg == gj {
		aj = gj
		goto E
	}
	ai = dg
	goto d6
eo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bL
d7:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto bM
	}
	os = m.G17
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_GivenExceptionMatches(m, gm, ot)
	a = m.M
	if ou != 0 {
		goto ep
	}
	aj = ai
	goto E
bM:
	gn = Fn4865(m, dh)
	a = m.M
	if gn != 0 {
		ay = gn
		goto bw
	}
	aj = ai
	goto E
ep:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bM
d8:
	gw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gw {
		goto bN
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gx
	if gx != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bN:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gy
	if s == gy {
		goto ae
	}
	gz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gz {
		goto ae
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gA
	if gA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	if W == 0 {
		goto af
	}
	gB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gB {
		goto af
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gC
	if gC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	if v == 0 {
		goto d
	}
	gD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gD {
		goto d
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gE
	if gE == 0 {
		goto bJ
	}
	goto d
d9:
	az = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	gK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gK {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gK + 1
eq:
	aA = *(*int32)(unsafe.Add(a, uint32(X)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	if aA == 0 {
		I = 0
		g = az
		goto Y
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gL {
		I = aA
		g = az
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gL + 1
	I = aA
	g = az
	goto Y
ea:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto bO
	}
	oz = m.G17
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_GivenExceptionMatches(m, gO, oA)
	a = m.M
	if oB != 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
es:
	Fn4843(m, u, s, W, v)
	a = m.M
	e = X
	f = 951
	goto a
bO:
	dl = Fn4865(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dl
	if dl != 0 {
		j = dl
		goto bA
	}
	goto es
er:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bO
aa:
	oO = m.Env.PyErr_GivenExceptionMatches(m, g, j)
	a = m.M
	b5 = oO
	goto Z
bB:
	if gP&67108864 == 0 {
		goto aa
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= dq {
		goto et
	}
	dw = 0
bP:
	b5 = dw
	goto Z
l:
	gV = bd
	goto ed
eb:
	dp = g
eu:
	if dp == 0 {
		goto ev
	}
	gU = *(*int32)(unsafe.Add(a, uint32(dp)+128))
	if gU != j {
		dp = gU
		goto eu
	}
	bd = gQ
	goto l
ec:
	dn = dm + 16
	do = gR + -1
ew:
	gS = *(*int32)(unsafe.Add(a, uint32(dn)))
	gT = base.B2i32(gS == j)
	if gS == j {
		bd = gT
		goto l
	}
	if do != 0 {
		dn = dn + 4
		do = do + -1
		goto ew
	}
	bd = gT
	goto l
ev:
	oH = m.G20
	bd = base.B2i32(j == oH)
	goto l
et:
	dr = j + 16
	gW = dq
ex:
	oI = *(*int32)(unsafe.Add(a, uint32(dr)))
	if g == oI {
		goto ey
	}
	gX = gW + -1
	if gX != 0 {
		dr = dr + 4
		gW = gX
		goto ex
	}
	ds = 0
ez:
	aB = *(*int32)(unsafe.Add(a, uint32(j+16+ds<<2)))
	oJ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+84))
	if -1 < oK {
		goto m
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if oL&64 == 0 {
		goto m
	}
	b4 = 1
	if g == aB {
		be = b4
		goto n
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if dt == 0 {
		goto eA
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if gY < 1 {
		goto m
	}
	du = dt + 16
	gZ = gY
eB:
	oM = *(*int32)(unsafe.Add(a, uint32(du)))
	if oM == aB {
		be = b4
		goto n
	}
	g0 = gZ + -1
	if g0 == 0 {
		goto m
	}
	du = du + 4
	gZ = g0
	goto eB
ey:
	dw = 1
	goto bP
n:
	dw = be
	goto bP
eC:
	be = 0
	goto n
m:
	g2 = ds + 1
	if g2 != dq {
		ds = g2
		goto ez
	}
	goto eC
eA:
	dv = g
eD:
	if dv == 0 {
		goto eE
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(dv)+128))
	if g1 != aB {
		dv = g1
		goto eD
	}
	be = b4
	goto n
eE:
	oN = m.G20
	if aB == oN {
		be = b4
		goto n
	}
	goto m
ee:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+88))
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = hc
	if b7 == hc {
		goto ag
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hd {
		goto ag
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = he
	if he != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ag:
	hf = *(*int32)(unsafe.Add(a, uint32(u)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = W
	if b8 == 0 {
		goto ah
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hg {
		goto ah
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hh
	if hh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ah:
	if s == 0 {
		goto ai
	}
	hi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hi {
		goto ai
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hj
	if hj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	if v == 0 {
		goto d
	}
	hk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hk {
		goto d
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hl
	if hl != 0 {
		goto d
	}
	goto bJ
c7:
	ho = 0
	hp = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if ho <= hp {
		hq = hp
		goto c8
	}
	e = ho
	f = 957
	goto a
bQ:
	e = 0
	f = 957
	goto a
bR:
	q = 0
	r = c
	x = ln
	goto f
bS:
	ln = 958
	goto bR
da:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto eF
	}
	oU = m.G17
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, hu, oV)
	a = m.M
	if oW == 0 {
		goto bQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eF:
	hv = Fn4865(m, dy)
	a = m.M
	if hv == 0 {
		goto bQ
	}
	ak = hv
	goto aZ
a4:
	hK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hK {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hK + 1
eG:
	hL = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[40])))
	dB = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[63])))
	o3 = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, o2, dB, o3)
	a = m.M
	if bh == 0 {
		goto eH
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hM {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hM + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = bh
eJ:
	hQ = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[40])))
	dD = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[42])))
	o8 = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, o7, dD, o8)
	a = m.M
	if bj == 0 {
		goto eK
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hR {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = hR + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	bk = bj
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	hU = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	bl = m.Env.PyObject_VectorcallMethod(m, pd, b+32, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl
	hV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hV {
		goto bT
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hW
	if hW != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bT:
	hX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hX {
		goto bU
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hY
	if hY != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bU:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < h0 {
		goto bV
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = h1
	if h1 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if bl != 0 {
		goto eN
	}
	q = hZ
	r = 0
	x = 958
	goto f
db:
	hI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hI {
		goto bW
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hJ
	if hJ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto a4
dc:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto eO
	}
	oZ = m.G17
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.Env.PyErr_GivenExceptionMatches(m, hB, o0)
	a = m.M
	if o1 == 0 {
		bS = b9
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eO:
	hC = Fn4865(m, dA)
	a = m.M
	if hC == 0 {
		bS = b9
		goto i
	}
	al = hC
	goto a1
eH:
	hN = m.Env.PyErr_Occurred(m)
	a = m.M
	if hN == 0 {
		goto bX
	}
	o4 = m.G17
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = m.Env.PyErr_GivenExceptionMatches(m, hN, o5)
	a = m.M
	if o6 != 0 {
		goto eP
	}
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hO
	hP = hO
eQ:
	n = hP
	o = c
	p = 958
	goto e
bX:
	dC = Fn4865(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dC
	if dC != 0 {
		bi = dC
		goto eJ
	}
	hP = dz
	goto eQ
eP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bX
eK:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS == 0 {
		goto eR
	}
	o9 = m.G17
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_GivenExceptionMatches(m, hS, pa)
	a = m.M
	if pb == 0 {
		goto bS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eR:
	hT = Fn4865(m, dD)
	a = m.M
	if hT == 0 {
		goto bS
	}
	bk = hT
	goto eM
eN:
	h2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < h2 {
		goto z
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = h3
	if h3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto z
bY:
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lm
	e = lm
	f = 959
	goto a
bZ:
	e = 0
	f = 959
	goto a
dd:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 == 0 {
		goto eS
	}
	pg = m.G17
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = m.Env.PyErr_GivenExceptionMatches(m, h6, ph)
	a = m.M
	if pi == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eS:
	dF = Fn4865(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dF
	if dF == 0 {
		goto bZ
	}
	J = dF
	goto df
a7:
	e = ll
	f = 959
	goto a
dg:
	h7 = 0
	h8 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if h8 < h7 {
		ll = h7
		goto a7
	}
	h9 = h8
	goto dh
aj:
	e = 0
	f = 961
	goto a
j:
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pZ = *(*int32)(unsafe.Add(a, uint32(am)+92))
	dP = pZ
eT:
	an = *(*int32)(unsafe.Add(a, uint32(dP)))
	if an == 0 {
		goto eU
	}
	p0 = m.G5
	if an != p0 {
		goto eV
	}
eU:
	i8 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if i8 != 0 {
		dP = i8
		goto eT
	}
	dQ = 0
	K = dQ
	aE = dQ
	L = dQ
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	jb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jb {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jb + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	ca = m.Env.PyObject_VectorcallMethod(m, p3, b+32, int32(-2147483646), int32(0))
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jc {
		goto b0
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jd
	if jd != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b0:
	if ca == 0 {
		goto eY
	}
	je = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < je {
		goto b1
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jf
	if jf != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
b1:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jg
	if K == jg {
		goto ak
	}
	jh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jh {
		goto ak
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ji
	if ji != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	if aE == 0 {
		goto al
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jj {
		goto al
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jk
	if jk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
al:
	if L == 0 {
		goto am
	}
	jl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jl {
		goto am
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jm
	if jm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	p4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if l2 != p4 {
		goto eZ
	}
	if 1073741823 < cb {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
e0:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	bz = m.Env.PyObject_VectorcallMethod(m, p6, b+32, int32(-2147483647), dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	jn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jn {
		goto b2
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jo
	if jo != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if bz != 0 {
		goto e1
	}
	q = dS
	r = 0
	x = 972
	goto f
di:
	ig = m.Env.PyErr_Occurred(m)
	a = m.M
	if ig == 0 {
		goto e2
	}
	pp = m.G17
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_GivenExceptionMatches(m, ig, pq)
	a = m.M
	if pr == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e2:
	dH = Fn4865(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dH
	if dH == 0 {
		goto bZ
	}
	bo = dH
	goto dk
dl:
	im = 0
	in = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if im <= in {
		io = in
		goto dm
	}
	e = im
	f = 960
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto j
b3:
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
	goto o
dn:
	iu = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[40])))
	dK = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[41])))
	pz = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, py, dK, pz)
	a = m.M
	if bq == 0 {
		goto e3
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iv {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = iv + 1
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	br = bq
e5:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[54])))
	iy = m.Env.PyObject_HasAttrWithError(m, br, pE)
	a = m.M
	if iy == -1 {
		goto b4
	}
	iz = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iz {
		goto b5
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = iA
	if iA != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
b5:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iB
	if iy == iB {
		goto j
	}
	iC = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[40])))
	dM = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[41])))
	pG = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, pF, dM, pG)
	a = m.M
	if bs == 0 {
		goto e6
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iD {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = iD + 1
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	bt = bs
e8:
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[53])))
	iG = m.Env.PyObject_HasAttrWithError(m, bt, pL)
	a = m.M
	if iG == -1 {
		goto b6
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iH {
		goto b7
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iI
	if iI != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
b7:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iJ
	if iG == iJ {
		goto j
	}
	iK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iK {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iK + 1
e9:
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[53])))
	aC = Fn4844(m, pN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	if aC != 0 {
		goto fa
	}
	n = 0
	o = c
	p = 964
	goto e
dp:
	is = m.Env.PyErr_Occurred(m)
	a = m.M
	if is == 0 {
		goto b8
	}
	pv = m.G17
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = m.Env.PyErr_GivenExceptionMatches(m, is, pw)
	a = m.M
	if px != 0 {
		goto fb
	}
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = it
	e = it
	f = 961
	goto a
b8:
	dJ = Fn4865(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dJ
	if dJ != 0 {
		bw = dJ
		goto dr
	}
	goto aj
fb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b8
fa:
	iL = 964
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[54])))
	bu = Fn4844(m, pP)
	a = m.M
	if bu == 0 {
		ln = iL
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	iM = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pQ
	pR = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	bv = m.Env.PyObject_VectorcallMethod(m, pR, b+32, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	Fn4827(m, c)
	a = m.M
	iN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iN {
		goto b9
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iO
	if iO != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	iP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iP {
		goto ca
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iQ
	if iQ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ca:
	if bv == 0 {
		lq = iL
		goto bq
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iR {
		goto o
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iS
	if iS != 0 {
		goto o
	}
	i7 = bv
	goto b3
b6:
	e = 0
	f = 963
	goto a
e6:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE == 0 {
		goto cb
	}
	pH = m.G17
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	pJ = m.Env.PyErr_GivenExceptionMatches(m, iE, pI)
	a = m.M
	if pJ != 0 {
		goto fc
	}
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iF
	e = iF
	f = 963
	goto a
b4:
	e = 0
	f = 962
	goto a
e3:
	iw = m.Env.PyErr_Occurred(m)
	a = m.M
	if iw == 0 {
		goto cc
	}
	pA = m.G17
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = m.Env.PyErr_GivenExceptionMatches(m, iw, pB)
	a = m.M
	if pC != 0 {
		goto fd
	}
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ix
	e = ix
	f = 962
	goto a
cc:
	dL = Fn4865(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dL
	if dL == 0 {
		goto b4
	}
	br = dL
	goto e5
fd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cc
cb:
	dN = Fn4865(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dN
	if dN == 0 {
		goto b6
	}
	bt = dN
	goto e8
fc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cb
ds:
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto fe
	}
	pU = m.G17
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = m.Env.PyErr_GivenExceptionMatches(m, iV, pV)
	a = m.M
	if pW == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fe:
	iW = Fn4865(m, dO)
	a = m.M
	if iW == 0 {
		goto aj
	}
	aD = iW
	goto a9
dt:
	i5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < i5 {
		goto o
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = i6
	if i6 != 0 {
		goto o
	}
	i7 = by
	goto b3
eV:
	i9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < i9 {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = i9 + 1
ff:
	dR = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < ja {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = ja + 1
fg:
	p1 = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	K = dR
	aE = an
	L = p1
	goto eW
an:
	le = *(*int32)(unsafe.Add(a, uint32(am)+92))
	cq = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(le))) = aE
	if cq == 0 {
		goto ao
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < lf {
		goto ao
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = lg
	if lg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ao:
	if K == 0 {
		goto ap
	}
	lh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lh {
		goto ap
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = li
	if li != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	bR = 0
	if L == bR {
		n = aL
		o = bR
		p = aM
		goto e
	}
	lj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lj {
		n = aL
		o = bR
		p = aM
		goto e
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lk
	if lk != 0 {
		n = aL
		o = bR
		p = aM
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = aL
	o = bR
	p = aM
	goto e
cd:
	aL = 0
	aM = 967
	goto an
p:
	bN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cl
	if ac == cl {
		goto aq
	}
	kO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kO {
		goto aq
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kP
	if kP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aq:
	if ab == 0 {
		goto ar
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kQ {
		goto ar
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kR
	if kR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ar:
	kS = *(*int32)(unsafe.Add(a, uint32(bN)+92))
	P = *(*int32)(unsafe.Add(a, uint32(kS)))
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(kS))) = ea
	if P == ea {
		goto fh
	}
	qV = m.G5
	if P != qV {
		goto fi
	}
fh:
	if P == 0 {
		goto as
	}
	kT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kT {
		goto as
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kU
	if kU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	kX = 0
	bP = kX
	bQ = kX
	kY = ea
fj:
	Fn4842(m, bN, b+28, b+24, b+20)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kZ {
		goto ce
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = k0
	if k0 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ce:
	k1 = *(*int32)(unsafe.Add(a, uint32(bN)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = kY
	if cm == 0 {
		goto at
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < k2 {
		goto at
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = k3
	if k3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
at:
	if bQ == 0 {
		goto au
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < k4 {
		goto au
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = k5
	if k5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
au:
	if bP == 0 {
		goto av
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < k6 {
		goto av
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = k7
	if k7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
av:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	co = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if co == 0 {
		goto cf
	}
	qW = *(*int32)(unsafe.Add(a, uint32(co)+20))
	if qW == aK {
		goto cf
	}
	qX = m.Env.PyException_SetTraceback(m, co, aK)
	a = m.M
cf:
	cp = *(*int32)(unsafe.Add(a, uint32(bN)+88))
	*(*int32)(unsafe.Add(a, uint32(bN)+88)) = co
	if cp == 0 {
		goto aw
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < k8 {
		goto aw
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = k9
	if k9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aw:
	if cn == 0 {
		goto ax
	}
	la = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < la {
		goto ax
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = lb
	if lb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ax:
	if aK == 0 {
		goto ay
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lc {
		goto ay
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ld
	if ld != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ay:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed
	aL = bL
	aM = bM
	goto an
az:
	kN = 0
	ab = d9
	bL = kN
	ac = kN
	bM = jW
	goto p
cg:
	kM = 0
	ab = kM
	bL = kM
	ac = O
	bM = jW
	goto p
q:
	ab = bJ
	bL = ci
	ac = 0
	bM = bK
	goto p
ch:
	bJ = 0
	bK = 970
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	kE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kE {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kE + 1
fk:
	kF = *(*int32)(unsafe.Add(a, uint32(V)+92))
	cj = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = c2
	if cj == 0 {
		goto aA
	}
	kG = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kG {
		goto aA
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kH
	if kH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aA:
	if E == 0 {
		goto aB
	}
	kI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kI {
		goto aB
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kJ
	if kJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aB:
	ck = 0
	if F != 0 {
		goto fl
	}
	ap = b
	aq = ck
	ar = c
	as = c
	goto x
ci:
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
	goto r
eZ:
	if 1073741823 < cb {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	ky = 0
	bI = m.Env.PyObject_VectorcallMethod(m, qU, b+32, int32(-2147483646), ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	kz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kz {
		goto cj
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kA
	if kA != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if bI != 0 {
		goto fn
	}
	q = ky
	r = 0
	x = 974
	goto f
e1:
	kw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kw {
		goto r
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = kx
	if kx == 0 {
		kD = bz
		goto ci
	}
	goto r
eY:
	Y = *(*int32)(unsafe.Add(a, uint32(am)+88))
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	if Y != 0 {
		goto fo
	}
	jp = 0
	N = jp
	h = jp
aC:
	js = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[40])))
	dU = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[57])))
	p8 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, p7, dU, p8)
	a = m.M
	if bA == 0 {
		goto fp
	}
	jt = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < jt {
		k = bA
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = jt + 1
	k = bA
ck:
	if h == k {
		cd = 1
		goto aD
	}
	qc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+84))
	if -1 < qd {
		goto aE
	}
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if qe&64 == 0 {
		goto aE
	}
	qf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(qf)+84))
	if -1 < jw {
		goto cl
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if qg&64 == 0 {
		goto cl
	}
	jx = 1
	if h == k {
		bB = jx
		goto s
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if dV == 0 {
		goto fq
	}
	jy = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	if 1 <= jy {
		goto fr
	}
	jC = 0
fs:
	cd = jC
aD:
	jK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jK {
		goto cm
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jL
	if jL != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cm:
	if Y == 0 {
		goto cn
	}
	qp = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if qp == N {
		goto cn
	}
	qq = m.Env.PyException_SetTraceback(m, Y, N)
	a = m.M
cn:
	ce = *(*int32)(unsafe.Add(a, uint32(am)+88))
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = Y
	if ce == 0 {
		goto aF
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jM {
		goto aF
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jN
	if jN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aF:
	if h == 0 {
		goto aG
	}
	jO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jO {
		goto aG
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jP
	if jP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aG:
	if N == 0 {
		goto aH
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jQ {
		goto aH
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jR
	if jR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cf
	if cd != 0 {
		goto ft
	}
	aL = cf
	aM = 966
	goto an
fo:
	aF = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	jq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jq {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = jq + 1
fu:
	aG = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	if aG == 0 {
		N = 0
		h = aF
		goto aC
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jr {
		N = aG
		h = aF
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = jr + 1
	N = aG
	h = aF
	goto aC
fp:
	ju = m.Env.PyErr_Occurred(m)
	a = m.M
	if ju == 0 {
		goto fv
	}
	p9 = m.G17
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	qb = m.Env.PyErr_GivenExceptionMatches(m, ju, qa)
	a = m.M
	if qb == 0 {
		goto cd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fv:
	jv = Fn4865(m, dU)
	a = m.M
	if jv == 0 {
		goto cd
	}
	k = jv
	goto ck
aE:
	qo = m.Env.PyErr_GivenExceptionMatches(m, h, k)
	a = m.M
	cd = qo
	goto aD
cl:
	if jw&67108864 == 0 {
		goto aE
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 <= dZ {
		goto fw
	}
	d5 = 0
co:
	cd = d5
	goto aD
s:
	jC = bB
	goto fs
fq:
	dY = h
fx:
	if dY == 0 {
		goto fy
	}
	jB = *(*int32)(unsafe.Add(a, uint32(dY)+128))
	if jB != k {
		dY = jB
		goto fx
	}
	bB = jx
	goto s
fr:
	dW = dV + 16
	dX = jy + -1
fz:
	jz = *(*int32)(unsafe.Add(a, uint32(dW)))
	jA = base.B2i32(jz == k)
	if jz == k {
		bB = jA
		goto s
	}
	if dX != 0 {
		dW = dW + 4
		dX = dX + -1
		goto fz
	}
	bB = jA
	goto s
fy:
	qh = m.G20
	bB = base.B2i32(k == qh)
	goto s
fw:
	d0 = k + 16
	jD = dZ
fA:
	qi = *(*int32)(unsafe.Add(a, uint32(d0)))
	if h == qi {
		goto fB
	}
	jE = jD + -1
	if jE != 0 {
		d0 = d0 + 4
		jD = jE
		goto fA
	}
	d1 = 0
fC:
	aH = *(*int32)(unsafe.Add(a, uint32(k+16+d1<<2)))
	qj = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+84))
	if -1 < qk {
		goto t
	}
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+87)))
	if ql&64 == 0 {
		goto t
	}
	cc = 1
	if h == aH {
		bC = cc
		goto u
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if d2 == 0 {
		goto fD
	}
	jF = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	if jF < 1 {
		goto t
	}
	d3 = d2 + 16
	jG = jF
fE:
	qm = *(*int32)(unsafe.Add(a, uint32(d3)))
	if qm == aH {
		bC = cc
		goto u
	}
	jH = jG + -1
	if jH == 0 {
		goto t
	}
	d3 = d3 + 4
	jG = jH
	goto fE
fB:
	d5 = 1
	goto co
u:
	d5 = bC
	goto co
fF:
	bC = 0
	goto u
t:
	jJ = d1 + 1
	if jJ != dZ {
		d1 = jJ
		goto fC
	}
	goto fF
fD:
	d4 = h
fG:
	if d4 == 0 {
		goto fH
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d4)+128))
	if jI != aH {
		d4 = jI
		goto fG
	}
	bC = cc
	goto u
fH:
	qn = m.G20
	if aH == qn {
		bC = cc
		goto u
	}
	goto t
ft:
	jS = m.G1
	Fn4841(m, jS+30675, 966, jS+890)
	a = m.M
	Fn4842(m, am, b+56, b+60, b+52)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jT {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = jT + 1
fI:
	qr = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[67])))
	qs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(qs)+72))
	if jV == 0 {
		goto fJ
	}
	qt = m.T0[jV].(func(*base.Module, int32, int32) int32)(m, t, jU)
	a = m.M
	Z = qt
fK:
	jW = 969
	if Z != 0 {
		goto fL
	}
	d9 = 0
	goto az
fJ:
	qu = m.Env.PyObject_GetAttr(m, t, jU)
	a = m.M
	Z = qu
	goto fK
fL:
	qv = m.G1
	cg = m.Env.PyObject_Str(m, Z)
	a = m.M
	if cg == 0 {
		d9 = Z
		goto az
	}
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[68])))
	qx = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	qy = m.G11
	if qx == qy {
		O = cg
		goto fM
	}
	jX = Fn4938(m, cg, qw)
	a = m.M
	if jX == 0 {
		d9 = Z
		goto az
	}
	O = jX
fM:
	jY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jY {
		goto cp
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jZ
	if jZ != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cp:
	qz = m.G1
	ch = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if ch == 0 {
		goto cg
	}
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[68])))
	qB = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	qC = m.G11
	if qB == qC {
		aa = ch
		goto fN
	}
	j0 = Fn4938(m, ch, qA)
	a = m.M
	if j0 == 0 {
		goto cg
	}
	aa = j0
fN:
	j1 = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qD
	qE = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qE
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	j2 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	qF = *(*int32)(unsafe.Add(a, uint32(O)+8))
	qG = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	j4 = 25
	j5 = 31
	j6 = 2
	j7 = 7
	ci = Fn4939(m, b+32, 4, qF+qG+39, j3<<(uint(j4)%32)>>(uint(j5)%32)+int32(uint32(j3)>>(uint(j6)%32))&j7|(j2<<(uint(j4)%32)>>(uint(j5)%32)+int32(uint32(j2)>>(uint(j6)%32))&j7))
	a = m.M
	if ci == 0 {
		ab = aa
		bL = 0
		ac = O
		bM = 968
		goto p
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < j8 {
		goto cq
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = j9
	if j9 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cq:
	ka = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ka {
		goto cr
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kb
	if kb != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cr:
	kc = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[40])))
	d6 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[57])))
	qI = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, qH, d6, qI)
	a = m.M
	if bD == 0 {
		goto fO
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kd {
		w = bD
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = kd + 1
	w = bD
cs:
	qM = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[71])))
	qN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(qN)+72))
	if kh == 0 {
		goto fP
	}
	qO = m.T0[kh].(func(*base.Module, int32, int32) int32)(m, t, kg)
	a = m.M
	aI = qO
fQ:
	bE = 970
	if aI != 0 {
		goto fR
	}
	ab = 0
	bL = ci
	ac = w
	bM = bE
	goto p
fO:
	ke = m.Env.PyErr_Occurred(m)
	a = m.M
	if ke == 0 {
		goto fS
	}
	qJ = m.G17
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = m.Env.PyErr_GivenExceptionMatches(m, ke, qK)
	a = m.M
	if qL == 0 {
		goto ch
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fS:
	kf = Fn4865(m, d6)
	a = m.M
	if kf == 0 {
		goto ch
	}
	w = kf
	goto cs
fP:
	qP = m.Env.PyObject_GetAttr(m, t, kg)
	a = m.M
	aI = qP
	goto fQ
fR:
	qQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	qR = m.G28
	if qQ == qR {
		goto fT
	}
	aJ = 0
	bF = w
	km = -2147483646
	kn = b + 12
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	bG = Fn4847(m, bF, kn, km)
	a = m.M
	if aJ == 0 {
		goto aI
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ko {
		goto aI
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kp
	if kp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aI:
	kq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kq {
		goto ct
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kr
	if kr != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ct:
	ks = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ks {
		goto cu
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = kt
	if kt != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cu:
	bH = 0
	if bG == bH {
		bJ = bH
		bK = bE
		goto q
	}
	qS = m.G5
	Fn4940(m, bG, qS)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ku {
		bJ = bH
		bK = bE
		goto q
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = kv
	if kv != 0 {
		bJ = bH
		bK = bE
		goto q
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	bJ = bH
	bK = bE
	goto q
fT:
	d7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < ki {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = ki + 1
fV:
	kj = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < kj {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = kj + 1
fW:
	kk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kk {
		goto cv
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kl
	if kl != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cv:
	aJ = d8
	bF = d7
	km = 3
	kn = b + 8
	goto fU
fn:
	kB = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kB {
		goto r
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = kC
	if kC != 0 {
		goto r
	}
	kD = bI
	goto ci
fl:
	kK = *(*int32)(unsafe.Add(a, uint32(F)))
	if !(kK <= 1073741823) {
		ap = b
		aq = ck
		ar = c
		as = c
		goto x
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kL
	if kL != 0 {
		ap = b
		aq = ck
		ar = c
		as = c
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ap = b
	aq = ck
	ar = c
	as = c
	goto x
fi:
	eb = *(*int32)(unsafe.Add(a, uint32(P)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < kV {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = kV + 1
fX:
	bO = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if bO != 0 {
		goto fY
	}
	ec = 0
cw:
	bP = ec
	bQ = eb
	kY = P
	goto fj
fY:
	kW = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kW {
		ec = bO
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = kW + 1
	ec = bO
	goto cw
du:
	aN = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	lB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lB {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = lB + 1
fZ:
	aO = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	if aO == 0 {
		i = aN
		Q = 0
		goto Q
	}
	lC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lC {
		i = aN
		Q = aO
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = lC + 1
	i = aN
	Q = aO
	goto Q
dv:
	lF = m.Env.PyErr_Occurred(m)
	a = m.M
	if lF == 0 {
		goto cx
	}
	q0 = m.G17
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = m.Env.PyErr_GivenExceptionMatches(m, lF, q1)
	a = m.M
	if q2 != 0 {
		goto f0
	}
	ae = 976
	goto A
cx:
	lG = Fn4865(m, ef)
	a = m.M
	if lG != 0 {
		l = lG
		goto bd
	}
	ae = 976
	goto A
f0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cx
S:
	rf = m.Env.PyErr_GivenExceptionMatches(m, i, l)
	a = m.M
	cv = rf
	goto R
be:
	if lH&67108864 == 0 {
		goto S
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= ek {
		goto f1
	}
	eq = 0
cy:
	cv = eq
	goto R
k:
	lN = bU
	goto dy
dw:
	ej = i
f2:
	if ej == 0 {
		goto f3
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ej)+128))
	if lM != l {
		ej = lM
		goto f2
	}
	bU = lI
	goto k
dx:
	eh = eg + 16
	ei = lJ + -1
f4:
	lK = *(*int32)(unsafe.Add(a, uint32(eh)))
	lL = base.B2i32(lK == l)
	if lK == l {
		bU = lL
		goto k
	}
	if ei != 0 {
		eh = eh + 4
		ei = ei + -1
		goto f4
	}
	bU = lL
	goto k
f3:
	q8 = m.G20
	bU = base.B2i32(l == q8)
	goto k
f1:
	el = l + 16
	lO = ek
f5:
	q9 = *(*int32)(unsafe.Add(a, uint32(el)))
	if i == q9 {
		goto f6
	}
	lP = lO + -1
	if lP != 0 {
		el = el + 4
		lO = lP
		goto f5
	}
	em = 0
f7:
	aP = *(*int32)(unsafe.Add(a, uint32(l+16+em<<2)))
	ra = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+84))
	if -1 < rb {
		goto v
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+87)))
	if rc&64 == 0 {
		goto v
	}
	cu = 1
	if i == aP {
		bV = cu
		goto w
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if en == 0 {
		goto f8
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(en)+8))
	if lQ < 1 {
		goto v
	}
	eo = en + 16
	lR = lQ
f9:
	rd = *(*int32)(unsafe.Add(a, uint32(eo)))
	if rd == aP {
		bV = cu
		goto w
	}
	lS = lR + -1
	if lS == 0 {
		goto v
	}
	eo = eo + 4
	lR = lS
	goto f9
f6:
	eq = 1
	goto cy
w:
	eq = bV
	goto cy
ga:
	bV = 0
	goto w
v:
	lU = em + 1
	if lU != ek {
		em = lU
		goto f7
	}
	goto ga
f8:
	ep = i
gb:
	if ep == 0 {
		goto gc
	}
	lT = *(*int32)(unsafe.Add(a, uint32(ep)+128))
	if lT != aP {
		ep = lT
		goto gb
	}
	bV = cu
	goto w
gc:
	re = m.G20
	if aP == re {
		bV = cu
		goto w
	}
	goto v
dA:
	md = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < md {
		goto cz
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = me
	if me != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cz:
	mf = m.Env.PyThreadState_Get(m)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cA == 0 {
		goto cA
	}
	rk = *(*int32)(unsafe.Add(a, uint32(cA)+20))
	if rk == aQ {
		goto cA
	}
	rl = m.Env.PyException_SetTraceback(m, cA, aQ)
	a = m.M
cA:
	cB = *(*int32)(unsafe.Add(a, uint32(mf)+88))
	*(*int32)(unsafe.Add(a, uint32(mf)+88)) = cA
	if cB == 0 {
		goto aJ
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < mg {
		goto aJ
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = mh
	if mh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aJ:
	if cz == 0 {
		goto aK
	}
	mi = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mi {
		goto aK
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mj
	if mj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aK:
	if aQ == 0 {
		goto aL
	}
	mk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mk {
		goto aL
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ml
	if ml != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aL:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er
	ae = 978
	goto A
}
func Fn6301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, lP, b, c, lQ, lR, cP, ez, lS, lT, lU, eA, eB, lV, cQ, lW int32
	var aZ, eC, eD, lX, lY, lZ, eE, cR, l3, bC, l4, l5, aw, a0, eF, a1 int32
	var l6, eG, l7, l8, l9, ma, eH, mb, eI, mc, cS, md, eJ, me, mf, mg int32
	var mh, mi, cT, mj, eK, mk, ml, mm, mn, P, mo, eL, cU, mp, eM, mq int32
	var mr, I, D, eN, ms, mt, a2, mu, mv, mw, mx, a3, my, mz, eO, eP int32
	var mA, mB, mC, mD, mE, Q, eQ, eR, mF, mG, bD, bE, eS, eT, eU, eV int32
	var ax, eW, eX, eY, n, eZ, e0, e1, e2, cV, e3, e4, a4, e5, mH, mI int32
	var e6, e7, bF, e8, mJ, e9, bG, fa, fb, a5, mK, mL, mM, mN, cW, fc int32
	var fd, mO, mP, mQ, a6, fe, a7, ff, a8, a9, fg, t, fh, fi, cX, mR int32
	var cY, ay, ba, fj, fk, fl, cZ, mS, fm, fn, mT, mU, mV, fo, mW, mX int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, bb, bc, az, fy, c0, mY, c1 int32
	var aa, mZ, fz, c2, fA, c3, fB, m0, m1, ab, bd, m2, c4, fC, fD, fE int32
	var fF, m3, m4, m5, m6, bH, ac, m7, m8, m9, na, nb, fG, bI, fH, fI int32
	var fJ, bJ, fK, fL, bK, fM, fN, fO, x, E, nc, fP, c5, nd, fQ, ne int32
	var c6, c7, nf, R, ng, nh, c8, c9, fR, fS, fT, fU, be, fV, da, fW int32
	var ni, nj, aA, fX, fY, db, fZ, f0, bL, nk, nl, nm, ad, dc, nn, no int32
	var np, f1, f2, nq, f3, dd, nr, f4, ns, nt, ae, de, nu, nv, nw, f5 int32
	var f6, nx, f7, df, ny, f8, nz, nA, af, dg, nB, nC, nD, f9, ga, nE int32
	var gb, dh, nF, gc, nG, nH, ag, di, nI, nJ, nK, gd, ge, nL, gf, dj int32
	var nM, gg, nN, nO, ah, dk, nP, nQ, nR, gh, gi, nS, gj, dl, nT, gk int32
	var nU, nV, ai, dm, nW, nX, nY, gl, gm, nZ, gn, dn, n0, gp, n1, n2 int32
	var aj, do, n3, n4, n5, gq, gr, n6, gs, dp, n7, gt, n8, n9, ak, gu int32
	var oa, ob, oc, gv, gw, gx, od, oe, S, of, gy, og, gz, oh, oi, F int32
	var gA, gB, gC, oj, ok, aB, aC, gD, gE, dq, dr, gF, gG, al, bf, bM int32
	var bN, gH, gI, gJ, ol, ds, bg, om, gK, dt, on, gL, oo, op, am, gM int32
	var du, gN, gO, gP, bO, bP, bQ, bR, bS, bT, bU, bV, gQ, bh, aD, p int32
	var q, an, ao, ap, aq, gR, gS, gT, oq, or, os, ot, ou, dv, aE, aF int32
	var gU, gV, gW, ov, ow, ox, oy, bW, gX, gY, oz, ar, gZ, oA, oB, oC int32
	var bi, bj, g0, g1, aG, g2, bk, oD, g3, oE, oF, oG, oH, oI, g4, g5 int32
	var oJ, g6, dw, oK, g7, oL, oM, r, dx, g8, oN, oO, g9, ha, hb, hc int32
	var bX, hd, oP, he, oQ, dy, bY, bZ, b0, hf, hg, oR, oS, hh, oT, dz int32
	var hi, dA, hj, dB, hk, b1, dC, u, bl, hl, oU, oV, hm, hn, dD, ho int32
	var oW, hp, dE, hq, hr, oX, oY, oZ, hs, bm, o0, o1, o2, o3, dF, ht int32
	var hu, hv, o4, o5, o6, dG, hw, dH, hx, hy, dI, dJ, hz, hA, o7, b2 int32
	var v, dK, hB, hC, dL, o8, dM, aH, bn, hD, hE, hF, hG, o9, hH, hI int32
	var pa, pb, pc, pd, pe, hJ, hK, b3, b4, b5, hL, hM, b6, hN, hO, hP int32
	var pf, b7, pg, ph, hQ, pi, hR, pj, pk, y, dN, pl, pm, pn, po, hS int32
	var hT, hU, hV, hW, dO, pp, b8, pq, hX, pr, hY, ps, pt, z, hZ, pu int32
	var pv, pw, aI, h0, dP, h1, h2, h3, h4, h5, h6, h7, h8, px, py, pz int32
	var pA, b9, h9, ia, dQ, ib, ic, id, ie, ig, ih, ii, ij, aJ, aK, aL int32
	var aM, ik, il, pB, im, dR, pC, in, pD, pE, s, ca, dS, io, pF, pG int32
	var ip, iq, ir, cb, is, pH, it, pI, dT, cc, cd, ce, iu, iv, pJ, pK int32
	var iw, pL, dU, ix, dV, iy, iz, dW, dX, dY, iA, bo, cf, iB, iC, iD int32
	var pM, cg, pN, pO, iE, pP, iF, pQ, iG, pR, pS, pT, iH, pU, A, dZ int32
	var pV, pW, pX, pY, iI, iJ, iK, iL, iM, d0, pZ, ch, p0, iN, p1, iO int32
	var p2, p3, B, d1, iP, iQ, p4, p5, aN, iR, d2, iS, iT, iU, iV, iW int32
	var iX, iY, d3, iZ, i0, i1, i2, i3, i4, i5, i6, aO, aP, aQ, aR, p6 int32
	var p7, p8, p9, ci, i7, i8, i9, ja, jb, qa, jc, d4, qb, jd, qc, qd int32
	var C, je, jf, jg, qe, qf, bp, jh, d5, ji, jj, jk, jl, jm, jn, qg int32
	var jo, d6, qh, jp, qi, qj, w, jq, jr, d7, qk, ql, bq, js, d8, jt int32
	var ju, jv, d9, jw, jx, qm, qn, qo, cj, qp, qq, ck, jy, k, l, jz int32
	var aS, jA, jB, cl, jC, cm, qr, qs, br, jD, jE, qt, aT, qu, qv, qw int32
	var qx, J, qy, jF, ea, qz, jG, qA, qB, as, qC, qD, cn, co, jH, jI int32
	var jJ, jK, eb, bs, jL, jM, ec, jN, jO, jP, jQ, jR, jS, qE, G, jT int32
	var h, i, j, cp, jU, jV, jW, jX, jY, jZ, j0, H, K, cq, j1, j2 int32
	var j3, cr, j4, j5, j6, j7, j8, cs, j9, ka, kb, kc, qF, at, T, qG int32
	var kd, qH, qI, qJ, qK, qL, ed, ke, ee, kf, qM, kg, ef, kh, qN, qO int32
	var eg, ki, eh, kj, qP, kk, ei, qQ, kl, qR, qS, o, km, kn, qT, qU int32
	var ko, kp, kq, ct, qV, kr, qW, cu, ej, cv, cw, ks, cx, U, bt, L int32
	var qX, qY, kt, qZ, ek, ku, el, kv, kw, em, en, kx, ky, q0, q1, q2 int32
	var eo, kz, kA, q3, q4, aU, kB, q5, kC, kD, kE, ep, kF, q6, q7, V int32
	var q8, q9, eq, er, kG, kH, kI, kJ, kK, bu, es, kL, ra, rb, aV, kM int32
	var kN, et, rc, kO, kP, kQ, rd, re, rf, rg, cy, cz, kR, cA, kS, kT int32
	var aW, kU, kV, rh, ri, cB, kW, kX, kY, kZ, W, X, rj, au, cC, av int32
	var aX, cD, k0, k1, k2, k3, k4, k5, N, eu, rk, k6, k7, ev, k8, bv int32
	var k9, ew, la, bw, bx, lb, ex, lc, ld, le, lf, cE, lg, lh, li, lj int32
	var lk, ll, aY, cF, cG, rl, rm, cH, lm, ln, lo, lp, lq, lr, ey, O int32
	var Y, ls, cI, rn, cJ, cK, lt, lu, lv, lw, by, lx, ly, d, e, f int32
	var cL, lz, lA, bz, Z, bA, cM, lB, lC, cN, lD, lE, lF, lG, cO, lH int32
	var lI, ro, lJ, bB, rp, lK, lL int32
	var lM, lN, lO, rq int64
	_, _, _, _, _, _, _, _ = mN, mQ, mV, ou, o3, o6, pc, rm
	g = 0
	lP = m.G0
	b = lP - 176
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch lQ {
	case 0:
		goto bz
	case 1:
		goto bA
	case 2:
		goto bB
	case 3:
		goto bC
	default:
		lK = b
		lL = g
	}
bD:
	m.G0 = lK + 176
	return lL
k:
	rp = *(*int32)(unsafe.Add(a, uint32(bB)+172))
	lK = bB
	lL = rp
	goto bD
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6172(m, l0)
	a = m.M
	bB = b
	goto k
h:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cM == 0 {
		goto v
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lB {
		goto v
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = lC
	if lC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
v:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cN == 0 {
		goto w
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lD {
		goto w
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lE
	if lE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
w:
	if Z == 0 {
		goto x
	}
	lF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lF {
		goto x
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lG
	if lG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cO == 0 {
		goto y
	}
	lH = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lH {
		goto y
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lI
	if lI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
y:
	ro = *(*int32)(unsafe.Add(a, uint32(bz)+88))
	if ro == 0 {
		goto u
	}
	lJ = m.G1
	Fn6281(m)
	a = m.M
	Fn6151(m, lJ+51939, bA, lJ+1275)
	a = m.M
	goto u
a:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cL == 0 {
		bz = d
		Z = e
		bA = f
		goto h
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lz {
		bz = d
		Z = e
		bA = f
		goto h
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lA
	if lA != 0 {
		bz = d
		Z = e
		bA = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	bz = d
	Z = e
	bA = f
	goto h
f:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cq == 0 {
		goto z
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < j1 {
		goto z
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = j2
	if j2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
z:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j3
	cr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cr == j3 {
		goto A
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < j4 {
		goto A
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = j5
	if j5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
A:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j6
	if K == j6 {
		goto B
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < j7 {
		goto B
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = j8
	if j8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cs == 0 {
		goto C
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < j9 {
		goto C
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ka
	if ka != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
C:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	qF = m.G66
	if kc == kb {
		O = l1
		Y = H
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(kc)+4))
	T = *(*int32)(unsafe.Add(a, uint32(qF)))
	if at == T {
		goto D
	}
	qG = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(qG)+84))
	if kd&67108864 == 0 {
		goto bE
	}
	qH = Fn6163(m, at, T)
	a = m.M
	eg = qH
al:
	if eg == 0 {
		O = l1
		Y = H
		goto l
	}
D:
	ki = m.G1
	Fn6151(m, ki+51821, H, ki+1275)
	a = m.M
	Fn6152(m, l1, b+164, b+160, b+156)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	kj = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < kj {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = kj + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eh
	qP = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[72])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qQ = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if kl == 0 {
		goto bG
	}
	qR = m.T0[kl].(func(*base.Module, int32, int32) int32)(m, ei, kk)
	a = m.M
	o = qR
bH:
	km = 274
	if o != 0 {
		goto bI
	}
	W = 0
	X = km
e:
	rj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	au = W
	cC = X
	av = rj
E:
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	if av == cD {
		goto F
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < k0 {
		goto F
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = k1
	if k1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k2
	if au == k2 {
		goto G
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < k3 {
		goto G
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = k4
	if k4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
G:
	k5 = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	N = *(*int32)(unsafe.Add(a, uint32(k5)))
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(k5))) = eu
	if N == eu {
		goto bJ
	}
	rk = m.G5
	if N != rk {
		goto bK
	}
bJ:
	if N == 0 {
		goto H
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < k6 {
		goto H
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = k7
	if k7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	la = 0
	bw = la
	bx = la
	lb = eu
bL:
	Fn6152(m, aX, b+140, b+136, b+132)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lc = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < lc {
		goto am
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = ld
	if ld != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
am:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	cE = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lb
	if cE == le {
		goto I
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < lg {
		goto I
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = lh
	if lh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
I:
	if bx == 0 {
		goto J
	}
	li = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < li {
		goto J
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = lj
	if lj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
J:
	if bw == 0 {
		goto K
	}
	lk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lk {
		goto K
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ll
	if ll != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
K:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cG == 0 {
		goto an
	}
	rl = *(*int32)(unsafe.Add(a, uint32(cG)+20))
	if rl == aY {
		goto an
	}
	rm = m.Env.PyException_SetTraceback(m, cG, aY)
	a = m.M
an:
	cH = *(*int32)(unsafe.Add(a, uint32(aX)+88))
	*(*int32)(unsafe.Add(a, uint32(aX)+88)) = cG
	if cH == 0 {
		goto L
	}
	lm = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < lm {
		goto L
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ln
	if ln != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
L:
	if cF == 0 {
		goto M
	}
	lo = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < lo {
		goto M
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = lp
	if lp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
M:
	if aY == 0 {
		goto N
	}
	lq = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lq {
		goto N
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lr
	if lr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
N:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ey
	O = aX
	Y = cC
l:
	ls = *(*int32)(unsafe.Add(a, uint32(O)+92))
	cI = *(*int32)(unsafe.Add(a, uint32(ls)))
	rn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(ls))) = rn
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cI == 0 {
		goto O
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lt {
		goto O
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lu
	if lu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
O:
	if cK == 0 {
		goto P
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lv {
		goto P
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lw
	if lw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
P:
	by = 0
	if cJ == by {
		d = O
		e = by
		f = Y
		goto a
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lx {
		d = O
		e = by
		f = Y
		goto a
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ly
	if ly != 0 {
		d = O
		e = by
		f = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	d = O
	e = by
	f = Y
	goto a
ao:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j0
	H = jZ
	K = j0
	goto f
b:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cp == 0 {
		goto Q
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jU {
		goto Q
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jV
	if jV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
Q:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jW
	if i == jW {
		H = h
		K = j
		goto f
	}
	jX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jX {
		H = h
		K = j
		goto f
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jY
	if jY != 0 {
		H = h
		K = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	H = h
	K = j
	goto f
d:
	jT = 0
	h = G
	i = jT
	j = jT
	goto b
m:
	m.Env.PyErr_Clear(m)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jA {
		goto ap
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jB
	if jB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ap:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	jC = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jC {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = jC + 1
bM:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[73])))
	br = m.Env.PyObject_VectorcallMethod(m, qs, b+120, int32(-2147483647), cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	Fn6137(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cm
	if br != 0 {
		goto bN
	}
	h = 271
	i = cm
	j = 0
	goto b
aq:
	jz = 0
	h = 263
	i = jz
	j = jz
	goto b
c:
	h = k
	i = l
	j = 0
	goto b
ar:
	h = 265
	i = jy
	j = 0
	goto b
n:
	gQ = l2
	bh = bO
	aD = bP
	p = bQ
	q = bR
	an = bS
	ao = bT
	ap = bU
	aq = bV
o:
	switch bh {
	case 0:
		goto bO
	case 1:
		goto bP
	case 2:
		goto bQ
	default:
	}
	if aq != 0 {
		goto bR
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	pK = m.G12
	iw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if pJ != pK {
		goto bS
	}
	if iw <= ap {
		goto p
	}
	pL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(pL+ap<<2)))
	ix = *(*int32)(unsafe.Add(a, uint32(dU)))
	if ix < 1073741824 {
		iz = ix
		dW = dU
		goto as
	}
	dX = dU
at:
	iA = dX
	bo = ap + 1
bT:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = iA
	if cf == 0 {
		goto R
	}
	iB = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iB {
		goto R
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iC
	if iC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
R:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iD
	pM = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[74])))
	if pN == iD {
		ch = cg
		goto bU
	}
	pO = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[75])))
	pP = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(pP)+72))
	if iF == 0 {
		goto bV
	}
	pQ = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, cg, iE)
	a = m.M
	A = pQ
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	dZ = 267
	if A == 0 {
		G = dZ
		goto d
	}
	pV = m.G23
	if A == pV {
		goto au
	}
	pW = m.G24
	if A == pW {
		goto au
	}
	pX = m.G5
	if A != pX {
		goto bX
	}
au:
	pY = m.G23
	iK = base.B2i32(A == pY)
bY:
	iL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iL {
		goto av
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iM
	if iM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
av:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d0
	if iK == d0 {
		goto bZ
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ch = pZ
bU:
	p0 = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[75])))
	p1 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(p1)+72))
	if iO == 0 {
		goto b0
	}
	p2 = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, ch, iN)
	a = m.M
	B = p2
b1:
	d1 = 268
	if B == 0 {
		G = d1
		goto d
	}
	iP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iP {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iP + 1
b2:
	iQ = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p4
	p5 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	aN = m.Env.PyObject_VectorcallMethod(m, p5, b+120, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	iR = *(*int32)(unsafe.Add(a, uint32(B)))
	if iR < 1073741824 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
S:
	if aN == 0 {
		G = d1
		goto d
	}
	iV = Fn6280(m, l0, aN, b+172)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iW {
		goto aw
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iX
	if iX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aw:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iY
	if iV == 1 {
		goto b4
	}
	if iV != 0 {
		h = d1
		i = iY
		j = 0
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	iZ = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < iZ {
		aO = b + 172
		aP = q
		aQ = bo
		aR = aq
		goto i
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = i0
	i1 = b + 172
	if i0 != 0 {
		aO = i1
		aP = q
		aQ = bo
		aR = aq
		goto i
	}
	i2 = d3
	i3 = i1
	i4 = q
	i5 = bo
	i6 = aq
b5:
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
	aO = i3
	aP = i4
	aQ = i5
	aR = i6
i:
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	bh = 3
	q = aP
	ap = aQ
	aq = aR
	goto o
ax:
	mo = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[78])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	mp = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if eM == 0 {
		goto b6
	}
	mq = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, cU, eL)
	a = m.M
	I = mq
b7:
	D = 235
	if I != 0 {
		goto b8
	}
	d = l1
	e = 0
	f = D
	goto a
b9:
	bO = 3
	bP = g
	bQ = g
	bR = eK
	bS = g
	bT = g
	bU = mn
	bV = mm
	goto n
ca:
	bO = 2
	bP = g
	bQ = eJ
	bR = g
	bS = mh
	bT = mg
	bU = g
	bV = g
	goto n
bC:
	mi = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cT
	mj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = lO
	mk = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ml = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = lO
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mi
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mj
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ml
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mk
	if l2 == cT {
		goto cb
	}
	mm = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mn = *(*int32)(unsafe.Add(a, uint32(c)+72))
	goto b9
bB:
	mc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cS
	md = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = lN
	me = *(*int32)(unsafe.Add(a, uint32(c)+68))
	mf = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = md
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mf
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = me
	if l2 == cS {
		jy = cS
		goto ar
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mh = *(*int32)(unsafe.Add(a, uint32(c)+72))
	goto ca
bA:
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lM = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = lM
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = lM
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l4
	if l2 != 0 {
		goto cc
	}
	aw = 0
	a0 = 256
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eF == aw {
		k = a0
		l = aw
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	if a1 == 0 {
		k = a0
		l = aw
		goto c
	}
	l6 = m.G75
	eG = *(*int32)(unsafe.Add(a, uint32(l6)))
	if a1 == eG {
		aS = bC
		goto m
	}
	l7 = m.G30
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = m.G40
	if a1 == l8 {
		k = a0
		l = aw
		goto c
	}
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	if a1 == ma {
		k = a0
		l = aw
		goto c
	}
	eH = 0
	mb = Fn6193(m, a1, eG)
	a = m.M
	if mb == eH {
		h = a0
		i = aw
		j = eH
		goto b
	}
	aS = bC
	goto m
bz:
	lR = m.G5
	if l2 == lR {
		goto cd
	}
	cP = 0
	ez = 233
	if l2 == cP {
		d = l1
		e = cP
		f = ez
		goto a
	}
	lS = m.G1
	lT = m.G15
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	m.Env.PyErr_SetString(m, lU, lS+56199)
	a = m.M
	d = l1
	e = cP
	f = ez
	goto a
cd:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eA
	eB = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[79])))
	cQ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[80])))
	lW = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, lV, cQ, lW)
	a = m.M
	if aZ == eA {
		goto ce
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eC {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eC + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aZ
	P = aZ
	goto ax
ce:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto ay
	}
	lX = m.G17
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_GivenExceptionMatches(m, eD, lY)
	a = m.M
	if lZ != 0 {
		goto cg
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eE
	d = l1
	e = eE
	f = 235
	goto a
ay:
	cR = Fn6162(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cR
	if cR != 0 {
		P = cR
		goto ax
	}
	d = l1
	e = 0
	f = 235
	goto a
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
cc:
	eI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eI {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eI + 1
ch:
	bO = 1
	bP = bC
	bQ = g
	bR = g
	bS = g
	bT = g
	bU = g
	bV = g
	goto n
cb:
	h = 268
	i = cT
	j = 0
	goto b
b6:
	mr = m.Env.PyObject_GetAttr(m, cU, eL)
	a = m.M
	I = mr
	goto b7
b8:
	eN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ms = m.G9
	mt = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[81])))
	if eN == ms {
		goto ci
	}
	mu = m.G33
	if eN != mu {
		goto cj
	}
ci:
	mv = m.Env.PyDict_GetItemRef(m, I, a2, b+120)
	a = m.M
	if mv != 0 {
		goto j
	}
	mw = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(mw)+87)))
	if mx&4 == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = m.Env.PyTuple_Pack(m, int32(1), b+112)
	a = m.M
	if a3 == 0 {
		goto j
	}
	my = m.G31
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	m.Env.PyErr_SetObject(m, mz, a3)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eO {
		goto j
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eP
	if eP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Q = mA
az:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Q
	if Q == 0 {
		d = l1
		e = I
		f = D
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eQ {
		goto aA
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eR
	if eR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	mF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	mG = m.G28
	if mF == mG {
		goto cl
	}
	ax = 0
	eW = P
	eX = -2147483647
	eY = b + 124
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	n = Fn6158(m, eW, eY, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	if ax == 0 {
		goto T
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eZ {
		goto T
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e0
	if e0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e1 {
		goto aB
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e2
	if e2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(b)+160))
	e3 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < e3 {
		goto aC
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = e4
	if e4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aC:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a4
	if n == a4 {
		d = l1
		e = a4
		f = D
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mH = m.G29
	if e5 == mH {
		goto cn
	}
	mI = m.G12
	if e5 != mI {
		goto co
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e6 != 2 {
		a5 = e6
		goto aD
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < e8 {
		e9 = e7
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = e8 + 1
	mJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e9 = mJ
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fa {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fa + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bG
	a8 = bF
	a9 = bG
aE:
	fg = *(*int32)(unsafe.Add(a, uint32(n)))
	if fg <= 1073741823 {
		goto cr
	}
	bb = b + 168
	bc = a8
	az = a9
q:
	fy = b + 124
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(bb))) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c0
	mY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c1 = mY
cs:
	aa = *(*int32)(unsafe.Add(a, uint32(c1)))
	if aa == 0 {
		goto ct
	}
	mZ = m.G5
	if aa != mZ {
		goto cu
	}
ct:
	fz = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if fz != 0 {
		c1 = fz
		goto cs
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2
	ab = c2
	bd = az
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	m2 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[82])))
	fC = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+52))
	fE = *(*int32)(unsafe.Add(a, uint32(fC)+56))
	if fE == 0 {
		goto aF
	}
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	if fF == 0 {
		goto aF
	}
	m3 = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, bd, c4)
	a = m.M
	bH = m3
aG:
	if bH != 0 {
		goto cw
	}
	ac = 0
	Fn6137(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ac
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn6137(m, m7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ac
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn6137(m, m8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ac
	Fn6137(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	m9 = m.G31
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = Fn6150(m, l1, na)
	a = m.M
	if nb != 0 {
		goto cx
	}
	bL = 237
U:
	nk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	nl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn6153(m, l1, nk, nl, ab)
	a = m.M
	d = l1
	e = ac
	f = bL
	goto a
cj:
	mE = m.Env.PyObject_GetItem(m, I, a2)
	a = m.M
	Q = mE
	goto az
j:
	mD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Q = mD
	goto az
ck:
	mB = m.G31
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	m.Env.PyErr_SetObject(m, mC, a2)
	a = m.M
	goto j
cl:
	bD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eS {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eS + 1
cy:
	eT = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eT {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eT + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bE
	eU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eU {
		goto aH
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eV
	if eV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aH:
	ax = bD
	eW = bE
	eX = 2
	eY = b + 120
	goto cm
aI:
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	bb = fu
	bc = fw
	az = fx
	goto q
cr:
	fs = fg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	ft = b + 168
	if fs != 0 {
		bb = ft
		bc = a8
		az = a9
		goto q
	}
	fu = ft
	fv = n
	fw = a8
	fx = a9
	goto aI
co:
	t = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	if t == 0 {
		d = l1
		e = a4
		f = D
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fh {
		goto aJ
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fi
	if fi != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aJ:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cX
	mR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(mR)+112))
	ay = m.T0[cY].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ay
	if ay == cX {
		fj = cX
		goto cA
	}
	ba = m.T0[cY].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ba
	if ba != 0 {
		goto cB
	}
	fj = 1
cA:
	fk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fk {
		goto aK
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fl
	if fl != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cZ
	mS = Fn6292(m)
	a = m.M
	if mS != 0 {
		d = l1
		e = cZ
		f = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fj
	fm = m.G1
	if ay != 0 {
		goto cC
	}
	fn = 21592
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fm + fn
	mT = m.G35
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = m.Env.PyErr_Format(m, mU, fm+44210, b+96)
	a = m.M
	d = l1
	e = cZ
	f = D
	goto a
cE:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a6
	fe = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fe {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fe + 1
cF:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a7
	ff = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ff {
		a8 = a6
		a9 = a7
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ff + 1
	a8 = a6
	a9 = a7
	goto aE
aD:
	if a5 < 3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	mK = m.G1
	mL = m.G35
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_Format(m, mM, mK+102482, b+64)
	a = m.M
	d = l1
	e = a4
	f = D
	goto a
cn:
	fb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fb == 2 {
		goto cE
	}
	a5 = fb
	goto aD
cG:
	cW = 0
	if a5 < cW {
		d = l1
		e = cW
		f = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	fc = m.G1
	if a5 != 0 {
		goto cH
	}
	fd = 21592
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fc + fd
	mO = m.G35
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_Format(m, mP, fc+44210, b+80)
	a = m.M
	d = l1
	e = cW
	f = D
	goto a
cH:
	fd = 102944
	goto cI
cB:
	fo = 0
	mW = m.T0[cY].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	mX = Fn6293(m, mW)
	a = m.M
	if mX < fo {
		d = l1
		e = fo
		f = D
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(t)))
	if fp <= 1073741823 {
		goto cJ
	}
	bb = b + 164
	bc = ay
	az = ba
	goto q
cC:
	fn = 102944
	goto cD
cJ:
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fq
	fr = b + 164
	if fq == 0 {
		fu = fr
		fv = t
		fw = ay
		fx = ba
		goto aI
	}
	bb = fr
	bc = ay
	az = ba
	goto q
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	fA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fA {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fA + 1
cK:
	c3 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c3
	fB = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fB {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = fB + 1
cL:
	m0 = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ab = m0
	bd = m1
	goto cv
aF:
	if fD == 0 {
		goto cM
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	if m4 != 0 {
		m5 = Fn6294(m, bd, c4)
		a = m.M
		bH = m5
		goto aG
	}
cM:
	m6 = Fn6295(m, bd, c4)
	a = m.M
	bH = m6
	goto aG
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ad
	if ad == 0 {
		d = l1
		e = bK
		f = E
		goto a
	}
	dc = 0
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[83])))
	np = m.Env.PyDict_SetItem(m, x, no, ad)
	a = m.M
	if np < dc {
		d = l1
		e = dc
		f = E
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f1 {
		goto aM
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f2
	if f2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aM:
	nq = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[84])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nr = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if f4 == 0 {
		goto cN
	}
	ns = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, dd, f3)
	a = m.M
	ae = ns
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	if ae != 0 {
		goto cP
	}
	d = l1
	e = dc
	f = 244
	goto a
cQ:
	nm = m.Env.PyObject_GetAttr(m, c5, fP)
	a = m.M
	ad = nm
	goto aL
cx:
	c6 = m.G1
	Fn6151(m, c6+51821, 237, c6+1275)
	a = m.M
	Fn6152(m, l1, b+168, b+156, b+160)
	a = m.M
	c7 = 239
	nf = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[85])))
	R = Fn6147(m, nf)
	a = m.M
	if R == 0 {
		bL = c7
		goto U
	}
	ng = *(*int32)(unsafe.Add(a, uint32(R)+4))
	nh = m.G28
	if ng == nh {
		goto cR
	}
	be = R
	fV = -2147483647
	da = 0
	fW = fy
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = da
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = nj
	aA = Fn6158(m, be, fW, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA
	Fn6137(m, da)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fX {
		goto aN
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fY
	if fY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aN:
	if aA == 0 {
		bL = c7
		goto U
	}
	db = 0
	Fn6192(m, aA, db, db, db)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fZ {
		goto aO
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = f0
	if f0 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	bL = c7
	goto U
cw:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bH
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fG
	bI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bI == fG {
		goto V
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fH {
		goto V
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fI
	if fI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
V:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fJ
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bJ == fJ {
		goto W
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fK {
		goto W
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fL
	if fL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
W:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
	if ab == bK {
		goto X
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fM {
		goto X
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fN
	if fN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fO
	x = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	E = 243
	if x == fO {
		d = l1
		e = bK
		f = E
		goto a
	}
	nc = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[83])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nd = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if fQ == 0 {
		goto cQ
	}
	ne = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, c5, fP)
	a = m.M
	ad = ne
	goto aL
cR:
	c8 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fR {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fR + 1
cT:
	fS = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fS {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fS + 1
cU:
	fT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fT {
		goto aP
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fU
	if fU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aP:
	be = c8
	fV = 2
	da = c9
	fW = b + 120
	goto cS
cN:
	nt = m.Env.PyObject_GetAttr(m, dd, f3)
	a = m.M
	ae = nt
	goto cO
cP:
	de = 0
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[84])))
	nw = m.Env.PyDict_SetItem(m, x, nv, ae)
	a = m.M
	if nw < de {
		d = l1
		e = de
		f = E
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f5 {
		goto aQ
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f6
	if f6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aQ:
	nx = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[87])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ny = *(*int32)(unsafe.Add(a, uint32(df)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if f8 == 0 {
		goto cV
	}
	nz = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, df, f7)
	a = m.M
	af = nz
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = af
	if af != 0 {
		goto cX
	}
	d = l1
	e = de
	f = 245
	goto a
cV:
	nA = m.Env.PyObject_GetAttr(m, df, f7)
	a = m.M
	af = nA
	goto cW
cX:
	dg = 0
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[87])))
	nD = m.Env.PyDict_SetItem(m, x, nC, af)
	a = m.M
	if nD < dg {
		d = l1
		e = dg
		f = E
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f9 {
		goto aR
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ga
	if ga != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aR:
	nE = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[88])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nF = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if gc == 0 {
		goto cY
	}
	nG = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, dh, gb)
	a = m.M
	ag = nG
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	if ag != 0 {
		goto c0
	}
	d = l1
	e = dg
	f = 246
	goto a
cY:
	nH = m.Env.PyObject_GetAttr(m, dh, gb)
	a = m.M
	ag = nH
	goto cZ
c0:
	di = 0
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[88])))
	nK = m.Env.PyDict_SetItem(m, x, nJ, ag)
	a = m.M
	if nK < di {
		d = l1
		e = di
		f = E
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gd {
		goto aS
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ge
	if ge != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aS:
	nL = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[89])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nM = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if gg == 0 {
		goto c1
	}
	nN = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, dj, gf)
	a = m.M
	ah = nN
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ah
	if ah != 0 {
		goto c3
	}
	d = l1
	e = di
	f = 247
	goto a
c1:
	nO = m.Env.PyObject_GetAttr(m, dj, gf)
	a = m.M
	ah = nO
	goto c2
c3:
	dk = 0
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[89])))
	nR = m.Env.PyDict_SetItem(m, x, nQ, ah)
	a = m.M
	if nR < dk {
		d = l1
		e = dk
		f = E
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gh {
		goto aT
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gi
	if gi != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aT:
	nS = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[90])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nT = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(nT)+72))
	if gk == 0 {
		goto c4
	}
	nU = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, dl, gj)
	a = m.M
	ai = nU
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	if ai != 0 {
		goto c6
	}
	d = l1
	e = dk
	f = 248
	goto a
c4:
	nV = m.Env.PyObject_GetAttr(m, dl, gj)
	a = m.M
	ai = nV
	goto c5
c6:
	dm = 0
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[90])))
	nY = m.Env.PyDict_SetItem(m, x, nX, ai)
	a = m.M
	if nY < dm {
		d = l1
		e = dm
		f = E
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gl {
		goto aU
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gm
	if gm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aU:
	nZ = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[91])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	n0 = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if gp == 0 {
		goto c7
	}
	n1 = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, dn, gn)
	a = m.M
	aj = n1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	if aj != 0 {
		goto c9
	}
	d = l1
	e = dm
	f = 249
	goto a
c7:
	n2 = m.Env.PyObject_GetAttr(m, dn, gn)
	a = m.M
	aj = n2
	goto c8
c9:
	do = 0
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[91])))
	n5 = m.Env.PyDict_SetItem(m, x, n4, aj)
	a = m.M
	if n5 < do {
		d = l1
		e = do
		f = E
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gq {
		goto aV
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gr
	if gr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aV:
	n6 = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[92])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	n7 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if gt == 0 {
		goto da
	}
	n8 = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, dp, gs)
	a = m.M
	ak = n8
db:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	if ak != 0 {
		goto dc
	}
	d = l1
	e = do
	f = 250
	goto a
da:
	n9 = m.Env.PyObject_GetAttr(m, dp, gs)
	a = m.M
	ak = n9
	goto db
dc:
	gu = 0
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[92])))
	oc = m.Env.PyDict_SetItem(m, x, ob, ak)
	a = m.M
	if oc < gu {
		d = l1
		e = gu
		f = E
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gv {
		goto aW
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gw
	if gw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gx
	Fn6149(m, l1, b+144, b+148, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gx
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[93])))
	S = Fn6147(m, oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = S
	if S == 0 {
		jZ = 254
		goto ao
	}
	of = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[94])))
	og = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if gz == 0 {
		goto dd
	}
	oh = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, S, gy)
	a = m.M
	F = oh
de:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = F
	gA = 254
	if F == 0 {
		G = gA
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gB {
		goto aX
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gC
	if gC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	oj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ok = m.G28
	if oj == ok {
		goto df
	}
	al = F
	bf = 0
	bM = -2147483646
	bN = fy
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	rq = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = rq
	gH = Fn6158(m, al, bN, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gH
	Fn6137(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gI {
		ds = gH
		goto dg
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gJ
	if gJ != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
dh:
	ol = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ds = ol
dg:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bg
	if ds == bg {
		k = gA
		l = bg
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ds
	om = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[95])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	on = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(on)+72))
	if gL == 0 {
		goto di
	}
	oo = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, dt, gK)
	a = m.M
	am = oo
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am
	gM = 256
	if am == 0 {
		k = gM
		l = bg
		goto c
	}
	du = Fn6282(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	gN = 0
	if du == gN {
		h = gM
		i = bg
		j = gN
		goto b
	}
	gO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gO {
		goto aY
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gP
	if gP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aY:
	bO = 0
	bP = du
	bQ = g
	bR = g
	bS = g
	bT = g
	bU = g
	bV = g
	goto n
dd:
	oi = m.Env.PyObject_GetAttr(m, S, gy)
	a = m.M
	F = oi
	goto de
df:
	aB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gD {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gD + 1
dk:
	gE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gE {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gE + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aC
	dq = 3
	dr = b + 120
	gF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gF {
		al = aC
		bf = aB
		bM = dq
		bN = dr
		goto Y
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gG
	if gG != 0 {
		al = aC
		bf = aB
		bM = dq
		bN = dr
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	al = aC
	bf = aB
	bM = dq
	bN = dr
	goto Y
di:
	op = m.Env.PyObject_GetAttr(m, dt, gK)
	a = m.M
	am = op
	goto dj
dm:
	gQ = ov
	bh = 1
	goto o
dn:
	bh = 0
	aD = qm
	goto o
bZ:
	qp = m.G44
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	ck = 0
	Fn6192(m, qq, ck, ck, ck)
	a = m.M
	h = dZ
	i = d0
	j = ck
	goto b
do:
	qn = m.G44
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	cj = 0
	Fn6192(m, qo, cj, cj, cj)
	a = m.M
	h = dN
	i = dO
	j = cj
	goto b
p:
	i9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < i9 {
		goto aZ
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ja
	if ja != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aZ:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jb
	qa = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[96])))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qb = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(qb)+72))
	if jd == jb {
		goto dp
	}
	qc = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, d4, jc)
	a = m.M
	C = qc
dq:
	je = 269
	if C == 0 {
		G = je
		goto d
	}
	jf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jf {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = jf + 1
dr:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jg
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	bp = m.Env.PyObject_VectorcallMethod(m, qf, b+120, int32(-2147483647), jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bp
	jh = *(*int32)(unsafe.Add(a, uint32(C)))
	if jh < 1073741824 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
Z:
	if bp == 0 {
		G = je
		goto d
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jl {
		goto a0
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jm
	if jm != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a0:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jn
	qg = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[98])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qh = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(qh)+72))
	if jp == jn {
		goto dt
	}
	qi = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, d6, jo)
	a = m.M
	w = qi
du:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = w
	jq = 270
	if w == 0 {
		G = jq
		goto d
	}
	jr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jr {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = jr + 1
dv:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d7
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	bq = m.Env.PyObject_VectorcallMethod(m, ql, b+120, int32(-2147483647), d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	js = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < js {
		goto aa
	}
	d8 = js + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d8
	if d8 != 0 {
		ju = d8
		goto dw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jt {
		goto aa
	}
	ju = jt
dw:
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jv
	if jv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d9
	if bq == d9 {
		h = jq
		i = d7
		j = d9
		goto b
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jw {
		goto a1
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jx
	if jx != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a1:
	qm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	goto dn
dx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p6
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = p7
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = p8
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = p9
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bo
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ci == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < i7 {
		goto ab
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = i8
	if i8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	bB = b
	goto k
r:
	ik = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ik {
		goto a2
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = il
	if il != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	pB = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[98])))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pC = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	in = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if in == 0 {
		goto dy
	}
	pD = m.T0[in].(func(*base.Module, int32, int32) int32)(m, dR, im)
	a = m.M
	s = pD
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = s
	ca = 0
	dS = 266
	if s == ca {
		k = dS
		l = ca
		goto c
	}
	io = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pF = m.G12
	if io == pF {
		goto dA
	}
	pG = m.G29
	if io != pG {
		goto dB
	}
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = s
	ip = *(*int32)(unsafe.Add(a, uint32(s)))
	if ip <= 1073741823 {
		goto dC
	}
	aO = b + 156
	aP = s
	aQ = 0
	aR = 0
	goto i
dD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	bh = 2
	p = aK
	an = aL
	ao = aM
	goto o
a3:
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
	aJ = ig
	aK = ih
	aL = ii
	aM = ij
	goto g
bQ:
	if ao != 0 {
		goto dE
	}
	oR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	oS = m.G12
	hh = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if oR != oS {
		goto dF
	}
	if hh <= an {
		goto r
	}
	oT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(oT+an<<2)))
	hi = *(*int32)(unsafe.Add(a, uint32(dz)))
	if hi < 1073741824 {
		dB = dz
		hk = hi
		goto a4
	}
	b1 = dz
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b1
	u = b1
	bl = an + 1
dG:
	hl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oU = m.G29
	if hl == oU {
		goto dH
	}
	oV = m.G12
	if hl != oV {
		goto dI
	}
	hm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hm != 2 {
		bm = hm
		goto a6
	}
	hn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < ho {
		hp = hn
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = ho + 1
	oW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hp = oW
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(dE)))
	if hq <= 1073741823 {
		hy = hq
		dI = dE
		goto a7
	}
	dJ = dE
a8:
	hz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hz {
		goto a9
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hA
	if hA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	b3 = dJ
	b4 = o7
ac:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b4
	if b5 == 0 {
		goto ad
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hL {
		goto ad
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = hM
	if hM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b3
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hN
	if b6 == hN {
		goto ae
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hO {
		goto ae
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hP
	if hP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ae:
	pf = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[74])))
	if pg == 0 {
		b8 = b7
		goto dK
	}
	ph = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[75])))
	pi = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if hR == 0 {
		goto dL
	}
	pj = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, b7, hQ)
	a = m.M
	y = pj
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = y
	dN = 264
	if y == 0 {
		G = dN
		goto d
	}
	pl = m.G23
	if y == pl {
		goto ba
	}
	pm = m.G24
	if y == pm {
		goto ba
	}
	pn = m.G5
	if y != pn {
		goto dN
	}
ba:
	po = m.G23
	hU = base.B2i32(y == po)
dO:
	hV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hV {
		goto bb
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hW
	if hW != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bb:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dO
	if hU == dO {
		goto do
	}
	pp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b8 = pp
dK:
	pq = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[75])))
	pr = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(pr)+72))
	if hY == 0 {
		goto dP
	}
	ps = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, b8, hX)
	a = m.M
	z = ps
dQ:
	if z != 0 {
		goto dR
	}
	jZ = 265
	goto ao
dS:
	g4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < g4 {
		goto bc
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = g5
	if g5 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bc:
	oJ = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[96])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	oK = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(oK)+72))
	if g7 == 0 {
		goto dT
	}
	oL = m.T0[g7].(func(*base.Module, int32, int32) int32)(m, dw, g6)
	a = m.M
	r = oL
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r
	dx = 263
	if r == 0 {
		k = dx
		l = bi
		goto c
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	oN = m.G12
	if g8 == oN {
		goto dV
	}
	oO = m.G29
	if g8 != oO {
		goto dW
	}
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	g9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if g9 <= 1073741823 {
		goto dX
	}
	ha = 0
	aJ = b + 160
	aK = r
	aL = ha
	aM = ha
	goto g
dY:
	aG = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if g2 == aG {
		k = aF
		l = aG
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	if bk == 0 {
		k = aF
		l = aG
		goto c
	}
	oD = m.G75
	g3 = *(*int32)(unsafe.Add(a, uint32(oD)))
	if bk == g3 {
		aS = aD
		goto m
	}
	oE = m.G30
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = m.G40
	if bk == oF {
		k = aF
		l = aG
		goto c
	}
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	if bk == oH {
		k = aF
		l = aG
		goto c
	}
	oI = Fn6193(m, bk, g3)
	a = m.M
	if oI != 0 {
		aS = aD
		goto m
	}
	h = aF
	i = aG
	j = 0
	goto b
bP:
	oz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gQ
	Fn6137(m, oz)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	gZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gZ {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gZ + 1
dZ:
	oA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = oA
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	bi = 0
	bj = m.Env.PyObject_VectorcallMethod(m, oC, b+120, int32(-2147483646), bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bj
	g0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < g0 {
		goto bd
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = g1
	if g1 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if bj != 0 {
		goto dS
	}
	h = 257
	i = bi
	j = 0
	goto b
bO:
	gR = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+40))
	if gS == 0 {
		goto d0
	}
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	if gT != 0 {
		goto d1
	}
d0:
	oq = *(*int32)(unsafe.Add(a, uint32(gR)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = oq
	or = m.G1
	os = m.G15
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_Format(m, ot, or+21390, b)
	a = m.M
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dv
	h = 256
	i = dv
	j = dv
	goto b
d1:
	aE = m.T0[gT].(func(*base.Module, int32) int32)(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = 256
	if aE == 0 {
		G = aF
		goto d
	}
	gU = Fn6280(m, l0, aE, b+172)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gV {
		goto be
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gW
	if gW != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	if gU == 1 {
		goto d2
	}
	if gU != 0 {
		goto dY
	}
	ov = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto dm
d2:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aD
	ow = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ow
	ox = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ox
	oy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = oy
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bW == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gX {
		goto af
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gY
	if gY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bB = b
	goto k
dT:
	oM = m.Env.PyObject_GetAttr(m, dw, g6)
	a = m.M
	r = oM
	goto dU
bf:
	if dy <= 1073741823 {
		goto d3
	}
	aJ = b + 160
	aK = bY
	aL = bZ
	aM = b0
	goto g
dW:
	bX = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	if bX == 0 {
		k = dx
		l = bi
		goto c
	}
	hd = 0
	oP = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	he = *(*int32)(unsafe.Add(a, uint32(oP)+112))
	if he == hd {
		h = dx
		i = bi
		j = hd
		goto b
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(r)))
	dy = oQ
	bY = bX
	bZ = -1
	b0 = he
	goto bf
dX:
	hb = g9 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = hb
	hc = 0
	dy = hb
	bY = r
	bZ = hc
	b0 = hc
	goto bf
d3:
	hf = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hf
	hg = b + 160
	if hf != 0 {
		aJ = hg
		aK = bY
		aL = bZ
		aM = b0
		goto g
	}
	ie = r
	ig = hg
	ih = bY
	ii = bZ
	ij = b0
	goto a3
dI:
	b2 = 263
	v = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if v == 0 {
		G = b2
		goto d
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hB = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < hB {
		goto bg
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = hC
	if hC != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bg:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	o8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(o8)+112))
	aH = m.T0[dM].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aH
	if aH == dL {
		hD = dL
		goto d4
	}
	bn = m.T0[dM].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bn != 0 {
		goto d5
	}
	hD = 1
d4:
	hE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hE {
		goto bh
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hF
	if hF != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bh:
	hG = 0
	o9 = Fn6292(m)
	a = m.M
	if o9 != 0 {
		k = b2
		l = hG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hD
	hH = m.G1
	if aH != 0 {
		goto d6
	}
	hI = 21592
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hH + hI
	pa = m.G35
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = m.Env.PyErr_Format(m, pb, hH+44210, b+48)
	a = m.M
	h = b2
	i = hG
	j = 0
	goto b
a7:
	*(*int32)(unsafe.Add(a, uint32(dI))) = hy + 1
	dJ = dI
	goto a8
d8:
	dG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dG
	hw = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < hw {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = hw + 1
d9:
	dH = *(*int32)(unsafe.Add(a, uint32(u)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741824 <= hx {
		dJ = dH
		goto a8
	}
	hy = hx
	dI = dH
	goto a7
a6:
	if bm < 3 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o0 = m.G1
	o1 = m.G35
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = m.Env.PyErr_Format(m, o2, o0+102482, b+16)
	a = m.M
	goto aq
dH:
	hs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hs == 2 {
		goto d8
	}
	bm = hs
	goto a6
eb:
	hr = m.Env.PyErr_Occurred(m)
	a = m.M
	if hr == 0 {
		goto r
	}
	oX = m.G30
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = Fn6193(m, hr, oY)
	a = m.M
	if oZ != 0 {
		goto dD
	}
	goto aq
dE:
	dC = m.T0[ao].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dC
	if dC == 0 {
		goto eb
	}
	u = dC
	bl = an
	goto dG
a4:
	*(*int32)(unsafe.Add(a, uint32(dB))) = hk + 1
	b1 = dB
	goto a5
dF:
	if hh <= an {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p+an<<2+16)))
	hj = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < hj {
		b1 = dA
		goto a5
	}
	dB = dA
	hk = hj
	goto a4
ea:
	dF = 0
	ht = 263
	if bm < dF {
		k = ht
		l = dF
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm
	hu = m.G1
	if bm != 0 {
		goto ec
	}
	hv = 21592
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hu + hv
	o4 = m.G35
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = m.Env.PyErr_Format(m, o5, hu+44210, b+32)
	a = m.M
	k = ht
	l = dF
	goto c
ec:
	hv = 102944
	goto ed
d5:
	pd = m.T0[dM].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	pe = Fn6293(m, pd)
	a = m.M
	if pe < 0 {
		h = b2
		i = bn
		j = v
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hJ {
		b3 = bn
		b4 = aH
		goto ac
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hK
	if hK != 0 {
		b3 = bn
		b4 = aH
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b3 = bn
	b4 = aH
	goto ac
d6:
	hI = 102944
	goto d7
dL:
	pk = m.Env.PyObject_GetAttr(m, b7, hQ)
	a = m.M
	y = pk
	goto dM
dN:
	hS = 0
	hT = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if hT < hS {
		k = dN
		l = hS
		goto c
	}
	hU = hT
	goto dO
dP:
	pt = m.Env.PyObject_GetAttr(m, b8, hX)
	a = m.M
	z = pt
	goto dQ
dR:
	hZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hZ {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hZ + 1
ee:
	pu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = pu
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	aI = m.Env.PyObject_VectorcallMethod(m, pw, b+120, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aI
	h0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h0 {
		goto ag
	}
	dP = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dP
	if dP != 0 {
		h2 = dP
		goto ef
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h1 {
		goto ag
	}
	h2 = h1
ef:
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h3
	if h3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if aI == 0 {
		h4 = 0
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = h4
		H = 265
		K = h4
		goto f
	}
	h5 = Fn6280(m, l0, aI, b+172)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < h6 {
		goto bi
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = h7
	if h7 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bi:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h8
	if h5 == 1 {
		goto eg
	}
	if h5 != 0 {
		jy = h8
		goto ar
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ib = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ib {
		aJ = b + 172
		aK = p
		aL = bl
		aM = ao
		goto g
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ic
	id = b + 172
	if ic != 0 {
		aJ = id
		aK = p
		aL = bl
		aM = ao
		goto g
	}
	ie = dQ
	ig = id
	ih = p
	ii = bl
	ij = ao
	goto a3
eg:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	px = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = px
	py = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = pA
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bl
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b9 == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < h9 {
		goto ah
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ia
	if ia != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bB = b
	goto k
dy:
	pE = m.Env.PyObject_GetAttr(m, dR, im)
	a = m.M
	s = pE
	goto dz
bj:
	if 1073741823 < dT {
		aO = b + 156
		aP = cc
		aQ = cd
		aR = ce
		goto i
	}
	iu = dT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iu
	iv = b + 156
	if iu != 0 {
		aO = iv
		aP = cc
		aQ = cd
		aR = ce
		goto i
	}
	i2 = s
	i3 = iv
	i4 = cc
	i5 = cd
	i6 = ce
	goto b5
dB:
	cb = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cb
	if cb == 0 {
		k = dS
		l = ca
		goto c
	}
	is = 0
	pH = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	it = *(*int32)(unsafe.Add(a, uint32(pH)+112))
	if it == is {
		h = dS
		i = ca
		j = is
		goto b
	}
	pI = *(*int32)(unsafe.Add(a, uint32(s)))
	dT = pI
	cc = cb
	cd = -1
	ce = it
	goto bj
dC:
	iq = ip + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = iq
	ir = 0
	dT = iq
	cc = s
	cd = ir
	ce = ir
	goto bj
bV:
	pU = m.Env.PyObject_GetAttr(m, cg, iE)
	a = m.M
	A = pU
	goto bW
eh:
	iG = m.Env.PyErr_Occurred(m)
	a = m.M
	if iG == 0 {
		goto p
	}
	pR = m.G30
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = Fn6193(m, iG, pS)
	a = m.M
	if pT != 0 {
		goto dx
	}
	iH = 0
	h = 266
	i = iH
	j = iH
	goto b
bR:
	dY = m.T0[aq].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dY
	if dY == 0 {
		goto eh
	}
	iA = dY
	bo = ap
	goto bT
as:
	*(*int32)(unsafe.Add(a, uint32(dW))) = iz + 1
	dX = dW
	goto at
bS:
	if iw <= ap {
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(q+ap<<2+16)))
	iy = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < iy {
		dX = dV
		goto at
	}
	iz = iy
	dW = dV
	goto as
bX:
	iI = 0
	iJ = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if iJ < iI {
		k = dZ
		l = iI
		goto c
	}
	iK = iJ
	goto bY
b0:
	p3 = m.Env.PyObject_GetAttr(m, ch, iN)
	a = m.M
	B = p3
	goto b1
b3:
	d2 = iR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d2
	if d2 == 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	iT = d2
ej:
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iU
	if iU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto S
ei:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	iS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iS {
		goto S
	}
	iT = iS
	goto ej
dp:
	qd = m.Env.PyObject_GetAttr(m, d4, jc)
	a = m.M
	C = qd
	goto dq
ds:
	d5 = jh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d5
	if d5 == 0 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	jj = d5
el:
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jk
	if jk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto Z
ek:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ji = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ji {
		goto Z
	}
	jj = ji
	goto el
dt:
	qj = m.Env.PyObject_GetAttr(m, d6, jo)
	a = m.M
	w = qj
	goto du
bN:
	jD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jD {
		goto bk
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jE
	if jE != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bk:
	qt = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn6137(m, qt)
	a = m.M
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	qu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn6137(m, qu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aT
	qv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn6137(m, qv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aT
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[100])))
	J = Fn6147(m, qx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J
	if J == aT {
		jS = aT
		goto bl
	}
	qy = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[101])))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qz = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(qz)+72))
	if jG == 0 {
		goto em
	}
	qA = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, ea, jF)
	a = m.M
	as = qA
en:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = as
	if as != 0 {
		goto eo
	}
	bz = l1
	Z = 0
	bA = 280
	goto h
ep:
	qE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ec
	Fn6137(m, qE)
	a = m.M
	goto u
bl:
	d = l1
	e = jS
	f = 280
	goto a
em:
	qB = m.Env.PyObject_GetAttr(m, ea, jF)
	a = m.M
	as = qB
	goto en
eo:
	qC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qD = m.G28
	if qC == qD {
		goto eq
	}
	eb = 0
	bs = J
	jL = b + 124
	jM = -2147483647
er:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	ec = Fn6158(m, bs, jL, jM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ec
	Fn6137(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	jN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jN {
		goto bm
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jO
	if jO != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bm:
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jQ {
		goto bn
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jR
	if jR != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if ec != 0 {
		goto ep
	}
	jS = jP
	goto bl
eq:
	cn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(J)+8))
	jH = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jH {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = jH + 1
es:
	jI = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jI {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = jI + 1
et:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	jJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jJ {
		goto bo
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jK
	if jK != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bo:
	eb = cn
	bs = co
	jL = b + 120
	jM = 2
	goto er
bE:
	qI = *(*int32)(unsafe.Add(a, uint32(at)+4))
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+84))
	if -1 < qJ {
		goto s
	}
	if -1 < kd {
		goto s
	}
	qK = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if qK&1073741824 == 0 {
		goto s
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if qL&64 == 0 {
		goto s
	}
	ed = *(*int32)(unsafe.Add(a, uint32(at)+172))
	if ed == 0 {
		goto eu
	}
	ke = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	if ke < 1 {
		O = l1
		Y = H
		goto l
	}
	ee = ed + 16
	kf = ke
ev:
	qM = *(*int32)(unsafe.Add(a, uint32(ee)))
	if qM == T {
		goto D
	}
	kg = kf + -1
	if kg == 0 {
		O = l1
		Y = H
		goto l
	}
	ee = ee + 4
	kf = kg
	goto ev
s:
	qO = m.Env.PyErr_GivenExceptionMatches(m, at, T)
	a = m.M
	eg = qO
	goto al
eu:
	ef = at
ew:
	if ef == 0 {
		goto ex
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ef)+128))
	if kh != T {
		ef = kh
		goto ew
	}
	goto D
ex:
	qN = m.G20
	eg = base.B2i32(T == qN)
	goto al
bG:
	qS = m.Env.PyObject_GetAttr(m, ei, kk)
	a = m.M
	o = qS
	goto bH
bI:
	kn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	qT = m.G12
	if kn == qT {
		goto ey
	}
	qU = m.G29
	if kn != qU {
		goto ez
	}
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	ko = *(*int32)(unsafe.Add(a, uint32(o)))
	if ko <= 1073741823 {
		goto eA
	}
	cx = 0
	U = o
	bt = 0
ai:
	L = cx
aj:
	if bt != 0 {
		goto eB
	}
	qX = *(*int32)(unsafe.Add(a, uint32(U)+4))
	qY = m.G12
	kt = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if qX != qY {
		goto eC
	}
	if kt <= L {
		goto t
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(qZ+L<<2)))
	ku = *(*int32)(unsafe.Add(a, uint32(ek)))
	if ku < 1073741824 {
		kw = ku
		em = ek
		goto bp
	}
	en = ek
bq:
	cz = L + 1
	kR = en
eD:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kR
	if cA == 0 {
		goto ak
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kS {
		goto ak
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kT
	if kT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kU {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = kU + 1
eE:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kV
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	cB = m.Env.PyObject_VectorcallMethod(m, ri, b+120, int32(-2147483647), kV)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kW {
		goto br
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kX
	if kX != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
br:
	if cB != 0 {
		goto eF
	}
	W = 0
	X = 275
	goto e
bs:
	if 1073741823 < ej {
		cx = cu
		U = cv
		bt = cw
		goto ai
	}
	ks = ej + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ks
	if ks != 0 {
		cx = cu
		U = cv
		bt = cw
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	cx = cu
	U = cv
	bt = cw
	goto ai
ez:
	ct = m.Env.PyObject_GetIter(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ct
	if ct != 0 {
		goto eG
	}
	au = o
	cC = 274
	av = 0
	goto E
eA:
	kp = ko + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = kp
	kq = 0
	cu = kq
	ej = kp
	cv = o
	cw = kq
	goto bs
eG:
	qV = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(qV)+112))
	if kr == 0 {
		W = o
		X = 274
		goto e
	}
	qW = *(*int32)(unsafe.Add(a, uint32(o)))
	cu = -1
	ej = qW
	cv = ct
	cw = kr
	goto bs
t:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+168))
	kz = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < kz {
		goto bt
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = kA
	if kA != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bt:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[103])))
	aU = Fn6147(m, q4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aU
	if aU != 0 {
		goto eH
	}
	kB = 0
	au = kB
	cC = 276
	av = kB
	goto E
eB:
	kx = m.T0[bt].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	if kx != 0 {
		cz = L
		kR = kx
		goto eD
	}
	ky = m.Env.PyErr_Occurred(m)
	a = m.M
	if ky == 0 {
		goto t
	}
	q0 = m.G30
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = Fn6193(m, ky, q1)
	a = m.M
	if q2 != 0 {
		goto eI
	}
	W = 0
	X = km
	goto e
bp:
	*(*int32)(unsafe.Add(a, uint32(em))) = kw + 1
	en = em
	goto bq
eC:
	if kt <= L {
		goto t
	}
	el = *(*int32)(unsafe.Add(a, uint32(U+16+L<<2)))
	kv = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < kv {
		en = el
		goto bq
	}
	kw = kv
	em = el
	goto bp
eI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
eH:
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kC = m.Env.PyObject_IsInstance(m, q5, aU)
	a = m.M
	if kC == -1 {
		W = 0
		X = 276
		goto e
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kD {
		goto bu
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kE
	if kE != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bu:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ep
	if kC == ep {
		goto eJ
	}
	kF = 277
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[85])))
	V = Fn6147(m, q7)
	a = m.M
	if V == 0 {
		W = ep
		X = kF
		goto e
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	q9 = m.G28
	if q8 == q9 {
		goto eK
	}
	kK = -2147483647
	bu = V
	es = 0
	kL = b + 124
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = es
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = rb
	aV = Fn6158(m, bu, kL, kK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aV
	Fn6137(m, es)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kM {
		goto bv
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = kN
	if kN != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bv:
	if aV != 0 {
		goto eM
	}
	W = 0
	X = kF
	goto e
eJ:
	rd = m.Env.PyThreadState_Get(m)
	a = m.M
	re = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn6188(m, rd, re, rf, rg)
	a = m.M
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cy
	W = cy
	X = 278
	goto e
eK:
	eq = *(*int32)(unsafe.Add(a, uint32(V)+8))
	er = *(*int32)(unsafe.Add(a, uint32(V)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < kG {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = kG + 1
eN:
	kH = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < kH {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = kH + 1
eO:
	kI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kI {
		goto bw
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kJ
	if kJ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bw:
	kK = 2
	bu = eq
	es = er
	kL = b + 120
	goto eL
eM:
	et = 0
	rc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn6192(m, aV, et, et, rc)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kO {
		goto bx
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kP
	if kP != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bx:
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kQ
	au = kQ
	cC = 277
	av = et
	goto E
eF:
	kY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kY {
		L = cz
		goto aj
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kZ
	if kZ != 0 {
		L = cz
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	L = cz
	goto aj
bK:
	ev = *(*int32)(unsafe.Add(a, uint32(N)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < k8 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = k8 + 1
eP:
	bv = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if bv != 0 {
		goto eQ
	}
	ew = 0
by:
	bw = ew
	bx = ev
	lb = N
	goto bL
eQ:
	k9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < k9 {
		ew = bv
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = k9 + 1
	ew = bv
	goto by
}
func Fn11457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t3, b, kK, kL, t4, i4, t5, cD, kM, kN, t6, t7, t8, kO, a1, k int32
	var kP, kQ, kR, kS, t9, ua, kT, kU, kV, ub, uc, gF, kW, kX, kY, kZ int32
	var k0, k1, ud, i5, ue, cE, k2, k3, uf, ug, uh, k4, bV, ui, uj, l int32
	var k5, k6, k7, k8, k9, J, la, uk, i6, ul, cF, lb, lc, um, un, uo int32
	var ld, H, up, uq, le, ur, gG, i7, lf, lg, lh, li, lj, cG, lk, ll int32
	var i8, i9, ja, us, ut, jb, lm, uu, uv, uw, ux, jc, ln, af, uy, uz int32
	var jd, a2, lo, lp, lq, lr, gH, uA, uB, uC, uD, cH, ls, gI, lt, lu int32
	var i, lv, lw, uE, je, uF, cI, lx, ly, uG, uH, uI, lz, aD, uJ, lA int32
	var uK, lB, uL, uM, au, lC, lD, lE, lF, bW, lG, lH, lI, uN, jf, uO int32
	var cJ, lJ, lK, uP, uQ, uR, lL, bX, uS, uT, jg, jh, lM, lN, lO, lP int32
	var lQ, cK, bY, lR, s, lS, lT, lU, lV, lW, lX, lY, lZ, uU, uV, l3 int32
	var l4, gJ, l5, uW, ji, gK, l6, uX, jj, gL, l7, uY, l8, jk, l9, ma int32
	var cL, uZ, u0, u1, u2, jl, mb, mc, md, u3, u4, u5, gM, me, gN, mf int32
	var gO, mg, jm, mh, mi, mj, mk, ml, jn, cM, cN, cO, cP, mm, mn, I int32
	var mo, mp, u6, u7, cQ, bZ, jo, u8, mq, a3, u9, b0, va, cR, mr, vb int32
	var vc, ak, ms, mt, mu, mv, mw, mx, my, f, d, c, e, mz, vd, jp int32
	var ve, cS, mA, mB, vf, vg, vh, mC, a4, mD, mE, mF, mG, mH, mI, mJ int32
	var vi, vj, mK, jq, vk, vl, mL, jr, vm, vn, aK, vo, vp, js, jt, mM int32
	var mN, mO, mP, mQ, cT, mR, ju, vq, vr, cU, mS, mT, jv, jw, mU, mV int32
	var q, mW, vs, vt, b1, g, mX, mY, mZ, m0, jx, m1, jy, vu, vv, aL int32
	var vw, vx, jz, jA, m2, m3, m4, m5, m6, cV, m7, jB, vy, vz, cW, m8 int32
	var m9, jC, jD, na, nb, r, nc, nd, ne, vA, vB, gP, nf, ng, nh, ag int32
	var ni, vC, vD, cX, vE, vF, gQ, A, nj, nk, nl, nm, nn, no, b2, vG int32
	var vH, b3, np, nq, nr, ns, nt, a5, nu, nv, nw, nx, gR, vI, vJ, vK int32
	var vL, cY, ny, gS, nz, nA, u, nB, nC, vM, vN, cZ, aE, vO, vP, nD int32
	var av, nE, nF, nG, vQ, vR, vS, vT, nH, nI, B, nJ, nK, nL, nM, nN int32
	var nO, nP, vU, vV, gT, nQ, nR, vW, jE, nS, vX, vY, aF, nT, nU, nV int32
	var vZ, v0, c0, v1, v2, gU, aM, nW, nX, aN, nY, nZ, n0, n1, a6, v3 int32
	var v4, b4, n2, n3, C, n4, n5, n6, n7, gV, v5, v6, v7, v8, c1, n8 int32
	var gW, n9, oa, v, ob, gX, gY, aO, j, n, oc, v9, wa, c2, y, wb int32
	var wc, gZ, aw, od, oe, wd, we, wf, wg, of, og, aP, oh, oi, oj, ok int32
	var ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA int32
	var oB, jF, wh, wi, aQ, wj, wk, jG, jH, oC, oD, oE, oF, oG, c3, oH int32
	var jI, wl, wm, c4, oI, oJ, jJ, jK, oK, oL, w, oM, wn, wo, aR, wp int32
	var oN, wq, oO, wr, ws, ax, F, oP, oQ, wt, wu, c5, wv, ww, jL, jM int32
	var oR, oS, oT, oU, jN, c6, oV, oW, h, oX, oY, oZ, o0, o1, wx, wy int32
	var o2, o3, g0, o4, wz, jO, g1, o5, wA, jP, g2, o6, wB, jQ, g3, o7 int32
	var wC, jR, g4, o8, wD, jS, g5, o9, wE, jT, g6, pa, wF, jU, g7, pb int32
	var wG, jV, g8, pc, wH, pd, jW, pe, pf, c7, wI, wJ, wK, wL, jX, pg int32
	var ph, pi, wM, wN, wO, g9, pj, ha, pk, hb, pl, hc, pm, hd, pn, he int32
	var po, hf, pp, hg, pq, hh, pr, jY, ps, pt, pu, jZ, pv, pw, px, py int32
	var pz, pA, pB, pC, c8, c9, da, db, dc, dd, de, df, dg, dh, pD, pE int32
	var t, pF, pG, wP, wQ, al, b5, aG, wR, j0, K, wS, ah, pH, pI, pJ int32
	var wT, am, wU, ay, wV, aH, wW, aS, wX, a7, wY, b6, wZ, di, pK, w0 int32
	var w1, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, an, ai int32
	var aj, ao, ap, aq, ar, az, aA, as, pY, pZ, p0, b7, p1, p2, p3, p4 int32
	var w2, w3, aT, j1, w4, w5, b8, p5, p6, p7, a8, p8, b9, a9, p9, qa int32
	var qb, qc, ca, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp int32
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, j2, w6, w7, aU int32
	var w8, w9, j3, j4, qC, qD, qE, qF, qG, dj, j5, qH, xa, xb, dk, qI int32
	var qJ, j6, qK, qL, qM, xc, xd, cb, qN, xe, qO, qP, xf, xg, cc, qQ int32
	var xh, qR, qS, xi, xj, cd, qT, xk, qU, qV, xl, xm, ce, qW, xn, qX int32
	var qY, xo, xp, cf, qZ, xq, q0, q1, xr, xs, cg, q2, xt, q3, q4, xu int32
	var xv, ch, q5, xw, q6, q7, q8, ba, q9, xx, xy, ci, aV, aW, aX, ra int32
	var xz, rb, rc, rd, re, rf, rg, rh, ri, rj, L, rk, rl, rm, rn, ro int32
	var rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE int32
	var rF, rG, dl, dm, dn, do, dp, dq, dr, ds, dt, du, rH, rI, xA, xB int32
	var xC, xD, xE, j7, j8, z, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS int32
	var rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, bb, bc, bd int32
	var be, aY, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, aB, bf, bg int32
	var aZ, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv int32
	var G, cj, ck, aI, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk int32
	var kl, km, sw, aJ, sx, sy, sz, hi, hj, hk, a0, hl, hm, hn, ho, sA int32
	var sB, xF, xG, xH, xI, xJ, at, kn, ko, kp, kq, kr, ks, kt, ku, kv int32
	var kw, kx, ky, kz, kA, kB, kC, kD, kE, dv, kF, kG, hp, sC, sD, sE int32
	var sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, D, p int32
	var sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, aC, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, o, dw, dx int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, s3, E, dy, dz, bz, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, s4, s5, hq, hr, hs, ht, hu, hv int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, x, dR, dS int32
	var dT, dU, dV, dW, dX, dY, bA, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, s6, s7, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, h5, h6, h7, h8, h9, ia, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, s8, s9, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, ta, tb, fb, fc int32
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, tc, td, bB, f1, f2, f3, f4, bC, f5, f6, f7, f8, f9, ga int32
	var gb, gc, gd, bD, bE, ge, gf, gg, gh, gi, gj, gk, gl, te, tf, tg int32
	var th, ti, tj, tk, tl, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, tm, tn, gm, gn, iY, gp int32
	var gq, gr, gs, gt, gu, gv, bF, bG, gw, gx, gy, gz, gA, gB, gC, gD int32
	var to, tp, tq, tr, ts, kH, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, tt, tu, iZ, i0, i1, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, tv, tw, tx, ty, tz int32
	var tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP int32
	var tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, i2, i3, t0, gE, kI, kJ int32
	var t1, t2 int32
	_, _, _, _, _, _ = u2, u5, wL, wO, xE, xJ
	t3 = m.G0
	b = t3 - 112
	m.G0 = b
	kK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kK {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = kK + 1
bX:
	kL = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[105])))
	i4 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[106])))
	t5 = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, t4, i4, t5)
	a = m.M
	if cD == 0 {
		goto bY
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kM {
		a1 = cD
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = kM + 1
	a1 = cD
Y:
	k = Fn11450(m, l1, a1, 1)
	a = m.M
	if k != 0 {
		goto bZ
	}
	lC = a1
	lD = l1
	lE = 289
	lF = 0
b0:
	bW = 0
	sT = lC
	sU = lD
	sV = lE
	sW = lF
	sX = bW
	sY = bW
	sZ = bW
	s0 = bW
	s1 = bW
	s2 = bW
b1:
	aC = 0
	dy = aC
	dz = aC
	bz = sT
	dA = sU
	dB = sV
	dC = sW
	dD = aC
	dE = aC
	dF = aC
	dG = aC
	dH = sX
	dI = sY
	dJ = sZ
	dK = s0
	dL = s1
	dM = s2
	dN = aC
	dO = aC
	dP = aC
	dQ = aC
k:
	s4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < s4 {
		goto Z
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = s5
	if s5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
Z:
	hq = dy
	hr = dz
	hs = dA
	ht = dB
	hu = dC
	hv = dD
	hw = dE
	hx = dF
	hy = dH
	hz = dI
	hA = dJ
	hB = dK
	hC = dL
	hD = dM
	hE = dG
	hF = dN
	hG = dO
	hH = dP
	hI = dQ
aa:
	x = 0
	if hx == x {
		hJ = hq
		hK = hr
		hL = b
		hM = hs
		hN = ht
		hO = hu
		hP = hv
		hQ = hw
		hR = x
		hS = hy
		hT = hz
		hU = hA
		hV = hB
		hW = hC
		hX = hD
		hY = hE
		hZ = hF
		h0 = hG
		h1 = hH
		h2 = x
		h3 = x
		h4 = x
		h5 = x
		h6 = x
		h7 = x
		h8 = x
		h9 = x
		ia = hI
		goto ab
	}
	dR = x
	dS = hq
	dT = hr
	dU = hs
	dV = ht
	dW = hu
	dX = hv
	dY = hw
	bA = hx
	dZ = x
	d0 = hy
	d1 = hz
	d2 = hA
	d3 = hB
	d4 = hC
	d5 = hD
	d6 = hE
	d7 = hF
	d8 = hG
	d9 = hH
	ea = hI
	eb = x
	ec = x
	ed = x
	ee = x
	ef = x
	eg = x
	eh = x
l:
	s6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < s6 {
		goto ac
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = s7
	if s7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ac:
	hJ = dS
	hK = dT
	hL = b
	hM = dU
	hN = dV
	hO = dW
	hP = dX
	hQ = dY
	hR = dZ
	hS = d0
	hT = d1
	hU = d2
	hV = d3
	hW = d4
	hX = d5
	hY = d6
	hZ = d7
	h0 = d8
	h1 = d9
	h2 = dR
	h3 = eb
	h4 = ec
	h5 = ed
	h6 = ee
	h7 = ef
	h8 = eg
	h9 = eh
	ia = ea
ab:
	if hJ == 0 {
		eK = hK
		eL = hL
		eM = hM
		eN = hN
		eO = hO
		eP = hP
		eQ = hQ
		eR = hR
		eS = hS
		eT = hT
		eU = hU
		eV = hV
		eW = hW
		eX = hX
		eY = hY
		eZ = hZ
		e0 = h0
		e1 = h1
		e2 = h2
		e3 = h3
		e4 = h4
		e5 = h5
		e6 = h6
		e7 = h7
		e8 = h8
		e9 = h9
		fa = ia
		goto s
	}
	ei = hJ
	ej = hK
	ek = hL
	el = hM
	em = hN
	en = hO
	eo = hP
	ep = hQ
	eq = hR
	er = hS
	es = hT
	et = hU
	eu = hV
	ev = hW
	ew = hX
	ex = hY
	ey = hZ
	ez = h0
	eA = h1
	eB = h2
	eC = h3
	eD = h4
	eE = h5
	eF = h6
	eG = h7
	eH = h8
	eI = h9
	eJ = ia
ad:
	s8 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < s8 {
		eK = ej
		eL = ek
		eM = el
		eN = em
		eO = en
		eP = eo
		eQ = ep
		eR = eq
		eS = er
		eT = es
		eU = et
		eV = eu
		eW = ev
		eX = ew
		eY = ex
		eZ = ey
		e0 = ez
		e1 = eA
		e2 = eB
		e3 = eC
		e4 = eD
		e5 = eE
		e6 = eF
		e7 = eG
		e8 = eH
		e9 = eI
		fa = eJ
		goto s
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = s9
	if s9 != 0 {
		eK = ej
		eL = ek
		eM = el
		eN = em
		eO = en
		eP = eo
		eQ = ep
		eR = eq
		eS = er
		eT = es
		eU = et
		eV = eu
		eW = ev
		eX = ew
		eY = ex
		eZ = ey
		e0 = ez
		e1 = eA
		e2 = eB
		e3 = eC
		e4 = eD
		e5 = eE
		e6 = eF
		e7 = eG
		e8 = eH
		e9 = eI
		fa = eJ
		goto s
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	eK = ej
	eL = ek
	eM = el
	eN = em
	eO = en
	eP = eo
	eQ = ep
	eR = eq
	eS = er
	eT = es
	eU = et
	eV = eu
	eW = ev
	eX = ew
	eY = ex
	eZ = ey
	e0 = ez
	e1 = eA
	e2 = eB
	e3 = eC
	e4 = eD
	e5 = eE
	e6 = eF
	e7 = eG
	e8 = eH
	e9 = eI
	fa = eJ
s:
	if eP == 0 {
		fb = eK
		fc = eL
		fd = eM
		fe = eN
		ff = eO
		fg = eQ
		fh = eR
		fi = eS
		fj = eT
		fk = eU
		fl = eV
		fm = eW
		fn = eX
		fo = eY
		fp = eZ
		fq = e0
		fr = e1
		fs = e2
		ft = e3
		fu = e4
		fv = e5
		fw = e6
		fx = e7
		fy = e8
		fz = e9
		fA = fa
		goto t
	}
	ib = eK
	ic = eL
	id = eM
	ie = eN
	ig = eO
	ih = eP
	ii = eQ
	ij = eR
	ik = eS
	il = eT
	im = eU
	in = eV
	io = eW
	ip = eX
	iq = eY
	ir = eZ
	is = e0
	it = e1
	iu = e2
	iv = e3
	iw = e4
	ix = e5
	iy = e6
	iz = e7
	iA = e8
	iB = e9
	iC = fa
b2:
	ta = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < ta {
		fb = ib
		fc = ic
		fd = id
		fe = ie
		ff = ig
		fg = ii
		fh = ij
		fi = ik
		fj = il
		fk = im
		fl = in
		fm = io
		fn = ip
		fo = iq
		fp = ir
		fq = is
		fr = it
		fs = iu
		ft = iv
		fu = iw
		fv = ix
		fw = iy
		fx = iz
		fy = iA
		fz = iB
		fA = iC
		goto t
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = tb
	if tb != 0 {
		fb = ib
		fc = ic
		fd = id
		fe = ie
		ff = ig
		fg = ii
		fh = ij
		fi = ik
		fj = il
		fk = im
		fl = in
		fm = io
		fn = ip
		fo = iq
		fp = ir
		fq = is
		fr = it
		fs = iu
		ft = iv
		fu = iw
		fv = ix
		fw = iy
		fx = iz
		fy = iA
		fz = iB
		fA = iC
		goto t
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
	fb = ib
	fc = ic
	fd = id
	fe = ie
	ff = ig
	fg = ii
	fh = ij
	fi = ik
	fj = il
	fk = im
	fl = in
	fm = io
	fn = ip
	fo = iq
	fp = ir
	fq = is
	fr = it
	fs = iu
	ft = iv
	fu = iw
	fv = ix
	fw = iy
	fx = iz
	fy = iA
	fz = iB
	fA = iC
t:
	if fA == 0 {
		bB = fb
		f1 = fc
		f2 = fd
		f3 = fe
		f4 = ff
		bC = fg
		f5 = fh
		f6 = fi
		f7 = fj
		f8 = fk
		f9 = fl
		ga = fm
		gb = fn
		gc = fo
		gd = fp
		bD = fq
		bE = fr
		ge = fs
		gf = ft
		gg = fu
		gh = fv
		gi = fw
		gj = fx
		gk = fy
		gl = fz
		goto u
	}
	fB = fb
	fC = fc
	fD = fd
	fE = fe
	fF = ff
	fG = fg
	fH = fh
	fI = fi
	fJ = fj
	fK = fk
	fL = fl
	fM = fm
	fN = fn
	fO = fo
	fP = fp
	fQ = fq
	fR = fr
	fS = fs
	fT = ft
	fU = fu
	fV = fv
	fW = fw
	fX = fx
	fY = fy
	fZ = fz
	f0 = fA
ae:
	tc = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < tc {
		bB = fB
		f1 = fC
		f2 = fD
		f3 = fE
		f4 = fF
		bC = fG
		f5 = fH
		f6 = fI
		f7 = fJ
		f8 = fK
		f9 = fL
		ga = fM
		gb = fN
		gc = fO
		gd = fP
		bD = fQ
		bE = fR
		ge = fS
		gf = fT
		gg = fU
		gh = fV
		gi = fW
		gj = fX
		gk = fY
		gl = fZ
		goto u
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = td
	if td != 0 {
		bB = fB
		f1 = fC
		f2 = fD
		f3 = fE
		f4 = fF
		bC = fG
		f5 = fH
		f6 = fI
		f7 = fJ
		f8 = fK
		f9 = fL
		ga = fM
		gb = fN
		gc = fO
		gd = fP
		bD = fQ
		bE = fR
		ge = fS
		gf = fT
		gg = fU
		gh = fV
		gi = fW
		gj = fX
		gk = fY
		gl = fZ
		goto u
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
	bB = fB
	f1 = fC
	f2 = fD
	f3 = fE
	f4 = fF
	bC = fG
	f5 = fH
	f6 = fI
	f7 = fJ
	f8 = fK
	f9 = fL
	ga = fM
	gb = fN
	gc = fO
	gd = fP
	bD = fQ
	bE = fR
	ge = fS
	gf = fT
	gg = fU
	gh = fV
	gi = fW
	gj = fX
	gk = fY
	gl = fZ
u:
	if bE == 0 {
		goto v
	}
	te = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < te {
		goto v
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = tf
	if tf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
v:
	if bD == 0 {
		goto w
	}
	tg = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < tg {
		goto w
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = th
	if th != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
w:
	if bC == 0 {
		goto x
	}
	ti = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ti {
		goto x
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = tj
	if tj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
x:
	if bB == 0 {
		goto y
	}
	tk = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < tk {
		goto y
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = tl
	if tl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
y:
	if gd == 0 {
		gm = f1
		gn = f2
		iY = f3
		gp = f4
		gq = f5
		gr = f6
		gs = f7
		gt = f8
		gu = f9
		gv = ga
		bF = gb
		bG = gc
		gw = ge
		gx = gf
		gy = gg
		gz = gh
		gA = gi
		gB = gj
		gC = gk
		gD = gl
		goto z
	}
	iD = f1
	iE = f2
	iF = f3
	iG = f4
	iH = f5
	iI = f6
	iJ = f7
	iK = f8
	iL = f9
	iM = ga
	iN = gb
	iO = gc
	iP = gd
	iQ = ge
	iR = gf
	iS = gg
	iT = gh
	iU = gi
	iV = gj
	iW = gk
	iX = gl
b3:
	tm = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < tm {
		gm = iD
		gn = iE
		iY = iF
		gp = iG
		gq = iH
		gr = iI
		gs = iJ
		gt = iK
		gu = iL
		gv = iM
		bF = iN
		bG = iO
		gw = iQ
		gx = iR
		gy = iS
		gz = iT
		gA = iU
		gB = iV
		gC = iW
		gD = iX
		goto z
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = tn
	if tn != 0 {
		gm = iD
		gn = iE
		iY = iF
		gp = iG
		gq = iH
		gr = iI
		gs = iJ
		gt = iK
		gu = iL
		gv = iM
		bF = iN
		bG = iO
		gw = iQ
		gx = iR
		gy = iS
		gz = iT
		gA = iU
		gB = iV
		gC = iW
		gD = iX
		goto z
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
	gm = iD
	gn = iE
	iY = iF
	gp = iG
	gq = iH
	gr = iI
	gs = iJ
	gt = iK
	gu = iL
	gv = iM
	bF = iN
	bG = iO
	gw = iQ
	gx = iR
	gy = iS
	gz = iT
	gA = iU
	gB = iV
	gC = iW
	gD = iX
z:
	if bG == 0 {
		goto A
	}
	to = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < to {
		goto A
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = tp
	if tp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
A:
	if bF == 0 {
		goto B
	}
	tq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < tq {
		goto B
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = tr
	if tr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
B:
	ts = m.G1
	Fn11252(m, ts+94733, iY, ts+2891)
	a = m.M
	kH = 0
	if gp == kH {
		iZ = gm
		i0 = gn
		i1 = kH
		bH = gq
		bI = gr
		bJ = gs
		bK = gt
		bL = gu
		bM = gv
		bN = gw
		bO = gx
		bP = gy
		bQ = gz
		bR = gA
		bS = gB
		bT = gC
		bU = gD
		goto C
	}
	cl = gm
	cm = gn
	cn = gp
	co = kH
	cp = gq
	cq = gr
	cr = gs
	cs = gt
	ct = gu
	cu = gv
	cv = gw
	cw = gx
	cx = gy
	cy = gz
	cz = gA
	cA = gB
	cB = gC
	cC = gD
D:
	tt = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < tt {
		iZ = cl
		i0 = cm
		i1 = co
		bH = cp
		bI = cq
		bJ = cr
		bK = cs
		bL = ct
		bM = cu
		bN = cv
		bO = cw
		bP = cx
		bQ = cy
		bR = cz
		bS = cA
		bT = cB
		bU = cC
		goto C
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = tu
	if tu != 0 {
		iZ = cl
		i0 = cm
		i1 = co
		bH = cp
		bI = cq
		bJ = cr
		bK = cs
		bL = ct
		bM = cu
		bN = cv
		bO = cw
		bP = cx
		bQ = cy
		bR = cz
		bS = cA
		bT = cB
		bU = cC
		goto C
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	iZ = cl
	i0 = cm
	i1 = co
	bH = cp
	bI = cq
	bJ = cr
	bK = cs
	bL = ct
	bM = cu
	bN = cv
	bO = cw
	bP = cx
	bQ = cy
	bR = cz
	bS = cA
	bT = cB
	bU = cC
C:
	if bJ == 0 {
		goto E
	}
	tv = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < tv {
		goto E
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = tw
	if tw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
E:
	if bK == 0 {
		goto F
	}
	tx = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < tx {
		goto F
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ty
	if ty != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
F:
	if bL == 0 {
		goto G
	}
	tz = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < tz {
		goto G
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = tA
	if tA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
G:
	if bM == 0 {
		goto H
	}
	tB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < tB {
		goto H
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = tC
	if tC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
H:
	if bI == 0 {
		goto I
	}
	tD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < tD {
		goto I
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = tE
	if tE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
I:
	if bU == 0 {
		goto J
	}
	tF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < tF {
		goto J
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = tG
	if tG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
J:
	if bT == 0 {
		goto K
	}
	tH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < tH {
		goto K
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = tI
	if tI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
K:
	if bS == 0 {
		goto L
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tJ {
		goto L
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tK
	if tK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
L:
	if bR == 0 {
		goto M
	}
	tL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < tL {
		goto M
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = tM
	if tM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
M:
	if bQ == 0 {
		goto N
	}
	tN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < tN {
		goto N
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = tO
	if tO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
N:
	if bP == 0 {
		goto O
	}
	tP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < tP {
		goto O
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = tQ
	if tQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
O:
	if bO == 0 {
		goto P
	}
	tR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < tR {
		goto P
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = tS
	if tS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
P:
	if bN == 0 {
		goto Q
	}
	tT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < tT {
		goto Q
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = tU
	if tU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
Q:
	if bH == 0 {
		goto R
	}
	tV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < tV {
		goto R
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = tW
	if tW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
R:
	tX = i1
	tY = iZ
	tZ = i0
b4:
	gE = tZ
	kI = tX
	kJ = tY
af:
	t1 = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < t1 {
		goto ag
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = t2
	if t2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
ag:
	m.G0 = kJ + 112
	return kI
m:
	t0 = m.G1
	Fn11252(m, t0+94733, i3, t0+2891)
	a = m.M
	gE = i2
	kI = 0
	kJ = b
	goto af
bY:
	kN = m.Env.PyErr_Occurred(m)
	a = m.M
	if kN == 0 {
		goto b5
	}
	t6 = m.G17
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	t8 = m.Env.PyErr_GivenExceptionMatches(m, kN, t7)
	a = m.M
	if t8 == 0 {
		goto b6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	kO = Fn11271(m, i4)
	a = m.M
	if kO != 0 {
		a1 = kO
		goto Y
	}
b6:
	i2 = l1
	i3 = 289
	goto m
ah:
	E = 0
	dy = E
	dz = E
	bz = l0
	dA = k
	dB = 295
	dC = E
	dD = E
	dE = E
	dF = E
	dG = E
	dH = E
	dI = E
	dJ = E
	dK = E
	dL = E
	dM = E
	dN = E
	dO = E
	dP = E
	dQ = E
	goto k
a:
	s3 = m.G1
	Fn11252(m, s3+94733, Q, s3+2891)
	a = m.M
	cl = b
	cm = O
	cn = P
	co = 0
	cp = R
	cq = S
	cr = T
	cs = U
	ct = V
	cu = W
	cv = X
	cw = Y
	cx = Z
	cy = aa
	cz = ab
	cA = ac
	cB = ad
	cC = ae
	goto D
i:
	N = 0
	O = k
	P = l
	Q = dw
	R = dx
	S = N
	T = N
	U = N
	V = N
	W = N
	X = N
	Y = N
	Z = N
	aa = N
	ab = N
	ac = N
	ad = N
	ae = N
	goto a
ai:
	dw = 296
	dx = 0
	goto i
aj:
	o = 0
	dR = o
	dS = o
	dT = o
	dU = k
	dV = 296
	dW = l
	dX = o
	dY = o
	bA = J
	dZ = o
	d0 = o
	d1 = o
	d2 = o
	d3 = o
	d4 = o
	d5 = o
	d6 = o
	d7 = o
	d8 = o
	d9 = o
	ea = o
	eb = o
	ec = o
	ed = o
	ee = o
	ef = o
	eg = o
	eh = o
	goto l
c:
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	O = bi
	P = bj
	Q = bk
	R = bl
	S = bm
	T = bn
	U = bo
	V = bp
	W = bq
	X = br
	Y = bs
	Z = bt
	aa = bu
	ab = bv
	ac = bw
	ad = bx
	ae = by
	goto a
ak:
	dw = 298
	dx = 0
	goto i
al:
	p = 0
	ib = p
	ic = b
	id = k
	ie = 298
	ig = l
	ih = au
	ii = p
	ij = p
	ik = p
	il = p
	im = p
	in = p
	io = p
	ip = p
	iq = p
	ir = p
	is = p
	it = p
	iu = p
	iv = p
	iw = p
	ix = p
	iy = p
	iz = p
	iA = p
	iB = p
	iC = p
	goto b2
am:
	D = 0
	ei = sJ
	ej = D
	ek = b
	el = sK
	em = sL
	en = sM
	eo = D
	ep = D
	eq = D
	er = sN
	es = sO
	et = sP
	eu = sQ
	ev = sR
	ew = D
	ex = D
	ey = D
	ez = D
	eA = D
	eB = D
	eC = D
	eD = D
	eE = D
	eF = D
	eG = D
	eH = D
	eI = sS
	eJ = D
	goto ad
an:
	sJ = sC
	sK = k
	sL = sD
	sM = l
	sN = sE
	sO = sF
	sP = sG
	sQ = sH
	sR = sI
	sS = 0
	goto am
S:
	hp = 0
	sC = s
	sD = kF
	sE = hp
	sF = kG
	sG = hp
	sH = hp
	sI = hp
	goto an
ao:
	dv = 0
	if kp == dv {
		hq = kn
		hr = ko
		hs = kq
		ht = kr
		hu = ks
		hv = kt
		hw = ku
		hx = kv
		hy = kw
		hz = kx
		hA = ky
		hB = kz
		hC = kA
		hD = dv
		hE = dv
		hF = kB
		hG = kC
		hH = kD
		hI = kE
		goto aa
	}
	dy = kn
	dz = ko
	bz = kp
	dA = kq
	dB = kr
	dC = ks
	dD = kt
	dE = ku
	dF = kv
	dG = dv
	dH = kw
	dI = kx
	dJ = ky
	dK = kz
	dL = kA
	dM = dv
	dN = kB
	dO = kC
	dP = kD
	dQ = kE
	goto k
n:
	sA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < sA {
		goto ap
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = sB
	if sB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	xF = Fn11413(m)
	a = m.M
	if xF != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hm
	xG = m.G1
	xH = m.G35
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	xJ = m.Env.PyErr_Format(m, xI, xG+44210, b+80)
	a = m.M
b7:
	at = 0
	kn = at
	ko = at
	kp = ho
	kq = k
	kr = 298
	ks = l
	kt = bZ
	ku = at
	kv = hn
	kw = at
	kx = at
	ky = at
	kz = at
	kA = at
	kB = at
	kC = at
	kD = at
	kE = 0
	goto ao
o:
	a0 = 0
	O = k
	P = l
	Q = hi
	R = hj
	S = a0
	T = f
	U = d
	V = c
	W = e
	X = hk
	Y = a0
	Z = a0
	aa = a0
	ab = a0
	ac = a0
	ad = a0
	ae = a0
	goto a
aq:
	hi = 299
	hj = lY
	hk = 0
	goto o
ar:
	sC = sx
	sD = sy
	sE = sz
	sF = f
	sG = d
	sH = c
	sI = e
	goto an
as:
	aJ = 0
	cl = b
	cm = k
	cn = l
	co = l2
	cp = aJ
	cq = 0
	cr = f
	cs = d
	ct = c
	cu = e
	cv = aJ
	cw = aJ
	cx = aJ
	cy = aJ
	cz = aJ
	cA = aJ
	cB = aJ
	cC = aJ
	goto D
at:
	hi = sw
	hj = 0
	hk = mI
	goto o
T:
	hi = kl
	hj = km
	hk = 0
	goto o
U:
	O = g
	P = j9
	Q = ka
	R = kb
	S = kc
	T = f
	U = d
	V = c
	W = e
	X = kd
	Y = ke
	Z = kf
	aa = kg
	ab = kh
	ac = ki
	ad = kj
	ae = kk
	goto a
g:
	aI = 0
	j9 = l
	ka = cj
	kb = ck
	kc = aI
	kd = aI
	ke = aI
	kf = aI
	kg = aI
	kh = aI
	ki = aI
	kj = aI
	kk = aI
	goto U
au:
	G = 0
	fB = G
	fC = b
	fD = g
	fE = ss
	fF = st
	fG = G
	fH = G
	fI = su
	fJ = f
	fK = d
	fL = c
	fM = e
	fN = G
	fO = G
	fP = G
	fQ = G
	fR = G
	fS = G
	fT = G
	fU = G
	fV = G
	fW = G
	fX = G
	fY = G
	fZ = sv
	f0 = l0
	goto ae
av:
	O = g
	P = A
	Q = sh
	R = si
	S = sj
	T = f
	U = d
	V = c
	W = e
	X = sk
	Y = sl
	Z = sm
	aa = sn
	ab = so
	ac = sp
	ad = sq
	ae = sr
	goto a
d:
	aZ = 0
	sh = bf
	si = bg
	sj = ag
	sk = aZ
	sl = aZ
	sm = aZ
	sn = aZ
	so = aZ
	sp = aZ
	sq = aZ
	sr = aZ
	goto av
aw:
	aB = 0
	dR = aB
	dS = r6
	dT = r7
	dU = g
	dV = r8
	dW = A
	dX = r9
	dY = sa
	bA = sb
	dZ = aB
	d0 = ag
	d1 = f
	d2 = d
	d3 = c
	d4 = e
	d5 = aB
	d6 = sc
	d7 = sd
	d8 = se
	d9 = sf
	ea = sg
	eb = aB
	ec = aB
	ed = aB
	ee = aB
	ef = aB
	eg = aB
	eh = aB
	goto l
e:
	aY = 0
	j9 = bb
	ka = bc
	kb = bd
	kc = be
	kd = aY
	ke = aY
	kf = aY
	kg = aY
	kh = aY
	ki = aY
	kj = aY
	kk = aY
	goto U
ax:
	dR = rJ
	dS = rK
	dT = rL
	dU = g
	dV = rM
	dW = rN
	dX = rO
	dY = rP
	bA = rQ
	dZ = rR
	d0 = rS
	d1 = f
	d2 = d
	d3 = c
	d4 = e
	d5 = rT
	d6 = rU
	d7 = rV
	d8 = rW
	d9 = rX
	ea = rY
	eb = rZ
	ec = r0
	ed = r1
	ee = r2
	ef = r3
	eg = r4
	eh = r5
	goto l
ay:
	oA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < oA {
		goto az
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = oB
	if oB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
az:
	if oz != 0 {
		goto b8
	}
	jF = 324
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[107])))
	aQ = Fn11250(m, wi)
	a = m.M
	if aQ == 0 {
		bb = j
		bc = jF
		bd = gZ
		be = n
		goto e
	}
	wj = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	wk = m.G28
	if wj == wk {
		goto b9
	}
	oG = b + 104
	c3 = aQ
	oH = -2147483647
	jI = 0
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jI
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = wm
	c4 = Fn11261(m, c3, oG, oH)
	a = m.M
	Fn11230(m, jI)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < oI {
		goto aA
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = oJ
	if oJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aA:
	jJ = 0
	if c4 == jJ {
		bb = j
		bc = jF
		bd = jJ
		be = n
		goto e
	}
	jK = 0
	Fn11302(m, c4, jK, jK, jK)
	a = m.M
	oK = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < oK {
		bb = j
		bc = jF
		bd = jJ
		be = n
		goto e
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = oL
	w = 0
	oM = 324
	if oL == w {
		bh = c4
		bi = g
		bj = j
		bk = oM
		bl = w
		bm = n
		bn = f
		bo = d
		bp = c
		bq = e
		br = w
		bs = w
		bt = w
		bu = w
		bv = w
		bw = w
		bx = w
		by = w
		goto c
	}
	O = g
	P = j
	Q = oM
	R = w
	S = n
	T = f
	U = d
	V = c
	W = e
	X = w
	Y = w
	Z = w
	aa = w
	ab = w
	ac = w
	ad = w
	ae = w
	goto a
aB:
	hq = oh
	hr = oi
	hs = oj
	ht = ok
	hu = ol
	hv = om
	hw = on
	hx = oo
	hy = op
	hz = oq
	hA = or
	hB = os
	hC = ot
	hD = ou
	hE = ov
	hF = ow
	hG = ox
	hH = oy
	hI = 0
	goto aa
cb:
	lG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lG {
		goto aC
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lH
	if lH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	lI = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[105])))
	jf = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[109])))
	uO = *(*int32)(unsafe.Add(a, uint32(jf)+12))
	cJ = m.Env.X_PyDict_GetItem_KnownHash(m, uN, jf, uO)
	a = m.M
	if cJ == 0 {
		goto cc
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lJ {
		bX = cJ
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lJ + 1
	bX = cJ
aD:
	uS = *(*int32)(unsafe.Add(a, uint32(au)+4))
	uT = m.G28
	if uS == uT {
		goto cd
	}
	lQ = b + 104
	cK = au
	bY = 0
	lR = -2147483646
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bY
	s = Fn11261(m, cK, lQ, lR)
	a = m.M
	if bY == 0 {
		goto V
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < lS {
		goto V
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = lT
	if lT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
V:
	lU = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < lU {
		goto aE
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = lV
	if lV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aE:
	lW = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lW {
		goto aF
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lX
	if lX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aF:
	lY = 0
	if s != 0 {
		goto cf
	}
	dw = 298
	dx = lY
	goto i
bZ:
	kP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kP {
		goto aG
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kQ
	if kQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aG:
	kR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kR {
		goto aH
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = kS
	if kS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aH:
	t9 = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[110])))
	kT = Fn11458(m, k, ua)
	a = m.M
	if !(0 <= kT) {
		i2 = k
		i3 = 290
		goto m
	}
	if kT == 0 {
		goto cg
	}
	kU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kU {
		tX = l2
		tY = b
		tZ = k
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kU + 1
	gE = k
	kI = l2
	kJ = b
	goto af
cg:
	kV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kV {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kV + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	gF = m.Env.PyObject_VectorcallMethod(m, uc, b+100, int32(-2147483646), int32(0))
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kW {
		goto aI
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kX
	if kX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aI:
	if gF == 0 {
		i2 = k
		i3 = 294
		goto m
	}
	kY = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < kY {
		goto aJ
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = kZ
	if kZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
aJ:
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k0 + 1
ci:
	k1 = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[105])))
	i5 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[106])))
	ue = *(*int32)(unsafe.Add(a, uint32(i5)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, ud, i5, ue)
	a = m.M
	if cE == 0 {
		goto cj
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < k2 {
		bV = cE
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = k2 + 1
	bV = cE
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	l = m.Env.PyObject_VectorcallMethod(m, uj, b+100, int32(-2147483646), int32(0))
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k5 {
		goto aL
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k6
	if k6 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aL:
	k7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < k7 {
		goto aM
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = k8
	if k8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aM:
	if l != 0 {
		goto ck
	}
	i2 = k
	i3 = 295
	goto m
cj:
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 == 0 {
		goto cl
	}
	uf = m.G17
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	uh = m.Env.PyErr_GivenExceptionMatches(m, k3, ug)
	a = m.M
	if uh == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	k4 = Fn11271(m, i5)
	a = m.M
	if k4 == 0 {
		goto ah
	}
	bV = k4
	goto aK
ck:
	k9 = m.Env.PyObject_Size(m, l)
	a = m.M
	if k9 == -1 {
		goto ai
	}
	J = m.Env.PyLong_FromSsize_t(m, k9)
	a = m.M
	if J == 0 {
		goto ai
	}
	la = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[105])))
	i6 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[106])))
	ul = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, uk, i6, ul)
	a = m.M
	if cF == 0 {
		goto cm
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < lb {
		H = cF
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = lb + 1
	H = cF
aN:
	up = m.G5
	if J != up {
		goto cn
	}
	uq = m.G5
	if H != uq {
		goto aO
	}
	a2 = 0
h:
	lo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lo {
		goto aP
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lp
	if lp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	lq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lq {
		goto aQ
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = lr
	if lr != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aQ:
	if a2 == 0 {
		goto co
	}
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gH
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = uB
	uC = m.G55
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	cH = Fn11261(m, uD, b+104, -2147483647)
	a = m.M
	Fn11230(m, gH)
	a = m.M
	ls = 297
	if cH == gH {
		dw = ls
		dx = gH
		goto i
	}
	gI = 0
	Fn11302(m, cH, gI, gI, gI)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < lt {
		dw = ls
		dx = gI
		goto i
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = lu
	i = 0
	lv = 297
	if lu != 0 {
		O = k
		P = l
		Q = lv
		R = i
		S = i
		T = i
		U = i
		V = i
		W = i
		X = i
		Y = i
		Z = i
		aa = i
		ab = i
		ac = i
		ad = i
		ae = i
		goto a
	}
	bh = cH
	bi = k
	bj = l
	bk = lv
	bl = i
	bm = i
	bn = i
	bo = i
	bp = i
	bq = i
	br = i
	bs = i
	bt = i
	bu = i
	bv = i
	bw = i
	bx = i
	by = i
	goto c
cm:
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc == 0 {
		goto cp
	}
	um = m.G17
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	uo = m.Env.PyErr_GivenExceptionMatches(m, lc, un)
	a = m.M
	if uo == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	ld = Fn11271(m, i6)
	a = m.M
	if ld == 0 {
		goto aj
	}
	H = ld
	goto aN
W:
	a2 = base.B2i32(jd != 0)
	goto h
cq:
	uy = *(*int32)(unsafe.Add(a, uint32(J)+12))
	uz = *(*int32)(unsafe.Add(a, uint32(H)+12))
	jd = uy - uz
	goto W
aR:
	ln = 0
	if ln <= jc {
		a2 = jc
		goto h
	}
	af = 0
	oh = H
	oi = af
	oj = k
	ok = 296
	ol = l
	om = af
	on = af
	oo = J
	op = af
	oq = ln
	or = af
	os = af
	ot = af
	ou = af
	ov = af
	ow = af
	ox = af
	oy = af
	goto aB
aO:
	uw = m.Env.PyObject_RichCompare(m, J, H, int32(3))
	a = m.M
	ux = Fn11425(m, uw)
	a = m.M
	jc = ux
	goto aR
cn:
	if J == H {
		a2 = 0
		goto h
	}
	le = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ur = m.G25
	if le != ur {
		goto cr
	}
	gG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if gG != i7 {
		goto cs
	}
	cG = int32(uint32(gG) >> 3)
ct:
	lk = 0
	if cG == lk {
		a2 = lk
		goto h
	}
	if cG == 1 {
		goto cq
	}
	ll = cG<<2 + 8
	i8 = cG
	i9 = J + ll
	ja = H + ll
cu:
	us = *(*int32)(unsafe.Add(a, uint32(i9)))
	ut = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = us - ut
	if uint32(i8) < 2 {
		jd = jb
		goto W
	}
	lm = -4
	if jb == 0 {
		i8 = i8 + -1
		i9 = i9 + lm
		ja = ja + lm
		goto cu
	}
	jd = jb
	goto W
cr:
	uu = m.G22
	if le != uu {
		goto aO
	}
	uv = Fn11459(m, J, H)
	a = m.M
	jc = uv
	goto aR
cs:
	lf = 3
	lg = gG & lf
	if lg != i7&lf {
		a2 = 1
		goto h
	}
	lh = 1
	li = 3
	lj = int32(uint32(gG) >> (uint(li) % 32))
	if base.B2i32(lj-int32(uint32(i7)>>(uint(li)%32)) != 0)&base.B2i32(lg != lh) != 0 {
		a2 = lh
		goto h
	}
	cG = lj
	goto ct
co:
	lw = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[105])))
	je = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[114])))
	uF = *(*int32)(unsafe.Add(a, uint32(je)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, uE, je, uF)
	a = m.M
	if cI == 0 {
		goto cv
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lx {
		aD = cI
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = lx + 1
	aD = cI
aS:
	uJ = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[115])))
	uK = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(uK)+72))
	if lB == 0 {
		goto cw
	}
	uL = m.T0[lB].(func(*base.Module, int32, int32) int32)(m, aD, lA)
	a = m.M
	au = uL
cx:
	if au != 0 {
		goto cb
	}
	lC = aD
	lD = k
	lE = 298
	lF = l
	goto b0
cv:
	ly = m.Env.PyErr_Occurred(m)
	a = m.M
	if ly == 0 {
		goto cy
	}
	uG = m.G17
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = m.Env.PyErr_GivenExceptionMatches(m, ly, uH)
	a = m.M
	if uI == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	lz = Fn11271(m, je)
	a = m.M
	if lz == 0 {
		goto ak
	}
	aD = lz
	goto aS
cw:
	uM = m.Env.PyObject_GetAttr(m, aD, lA)
	a = m.M
	au = uM
	goto cx
cc:
	lK = m.Env.PyErr_Occurred(m)
	a = m.M
	if lK == 0 {
		goto cz
	}
	uP = m.G17
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	uR = m.Env.PyErr_GivenExceptionMatches(m, lK, uQ)
	a = m.M
	if uR == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	lL = Fn11271(m, jf)
	a = m.M
	if lL == 0 {
		goto al
	}
	bX = lL
	goto aD
cd:
	jg = *(*int32)(unsafe.Add(a, uint32(au)+8))
	jh = *(*int32)(unsafe.Add(a, uint32(au)+12))
	lM = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < lM {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = lM + 1
cA:
	lN = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < lN {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = lN + 1
cB:
	lO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lO {
		goto aT
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lP
	if lP != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aT:
	lQ = b + 100
	cK = jg
	bY = jh
	lR = 3
	goto ce
cf:
	lZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	uU = m.G29
	if lZ == uU {
		goto cC
	}
	uV = m.G12
	if lZ != uV {
		goto cD
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if l3 != 4 {
		cL = l3
		goto aU
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < l5 {
		ji = l4
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = l5 + 1
	uW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ji = uW
cE:
	gK = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	l6 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < l6 {
		jj = ji
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = l6 + 1
	uX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	jj = uX
cF:
	gL = *(*int32)(unsafe.Add(a, uint32(jj)+8))
	l7 = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < l7 {
		l8 = jj
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = l7 + 1
	uY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	l8 = uY
cG:
	jk = *(*int32)(unsafe.Add(a, uint32(l8)+12))
	l9 = *(*int32)(unsafe.Add(a, uint32(jk)))
	if l9 <= 1073741823 {
		mi = l9
		mj = gJ
		mk = gK
		ml = gL
		jn = jk
		goto aV
	}
	cM = gJ
	cN = gK
	cO = gL
	cP = jk
aW:
	mm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mm {
		f = cM
		d = cN
		c = cO
		e = cP
		goto p
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = mn
	if mn == 0 {
		mu = s
		mv = cM
		mw = cN
		mx = cO
		my = cP
		goto aX
	}
	f = cM
	d = cN
	c = cO
	e = cP
p:
	mz = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[105])))
	jp = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[116])))
	ve = *(*int32)(unsafe.Add(a, uint32(jp)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, vd, jp, ve)
	a = m.M
	if cS == 0 {
		goto cH
	}
	mA = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < mA {
		a4 = cS
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = mA + 1
	a4 = cS
aY:
	mD = 0
	mE = Fn11460(m, f, a4)
	a = m.M
	if mD <= mE {
		goto cI
	}
	sx = a4
	sy = 299
	sz = mD
	goto ar
aX:
	m.Env.X_Py_Dealloc(m, mu)
	a = m.M
	f = mv
	d = mw
	c = mx
	e = my
	goto p
cJ:
	mo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mo {
		goto aZ
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = mp
	if mp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aZ:
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(u7)+112))
	bZ = m.T0[cQ].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if bZ != 0 {
		goto cK
	}
	jo = 0
	hl = jo
	hm = u6 + 21592
	hn = jo
	ho = jo
	goto n
a0:
	kF = 298
	kG = 0
	goto S
cD:
	I = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if I != 0 {
		goto cJ
	}
	goto a0
aV:
	*(*int32)(unsafe.Add(a, uint32(jn))) = mi + 1
	cM = mj
	cN = mk
	cO = ml
	cP = jn
	goto aW
cL:
	gM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	me = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < me {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = me + 1
cM:
	gN = *(*int32)(unsafe.Add(a, uint32(s)+20))
	mf = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < mf {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = mf + 1
cN:
	gO = *(*int32)(unsafe.Add(a, uint32(s)+24))
	mg = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < mg {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = mg + 1
cO:
	jm = *(*int32)(unsafe.Add(a, uint32(s)+28))
	mh = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741824 <= mh {
		cM = gM
		cN = gN
		cO = gO
		cP = jm
		goto aW
	}
	mi = mh
	mj = gM
	mk = gN
	ml = gO
	jn = jm
	goto aV
aU:
	if cL < 5 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	uZ = m.G1
	u0 = m.G35
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	u2 = m.Env.PyErr_Format(m, u1, uZ+102482, b+48)
	a = m.M
	goto a0
cC:
	ma = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ma == 4 {
		goto cL
	}
	cL = ma
	goto aU
cP:
	jl = 0
	mb = 298
	if cL < jl {
		kF = mb
		kG = jl
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cL
	mc = m.G1
	if cL == 1 {
		goto cQ
	}
	md = 21592
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mc + md
	u3 = m.G35
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	u5 = m.Env.PyErr_Format(m, u4, mc+44210, b+64)
	a = m.M
	kF = mb
	kG = jl
	goto S
cQ:
	md = 102944
	goto cR
cK:
	u8 = m.G1
	mq = 0
	a3 = m.T0[cQ].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if a3 == 0 {
		hl = 1
		hm = u8 + 102944
		hn = mq
		ho = 0
		goto n
	}
	u9 = m.G1
	b0 = m.T0[cQ].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if b0 == 0 {
		hl = 2
		hm = u9 + 21592
		hn = mq
		ho = a3
		goto n
	}
	va = m.G1
	cR = m.T0[cQ].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if cR == 0 {
		hl = 3
		hm = va + 21592
		hn = b0
		ho = a3
		goto n
	}
	mr = 0
	vb = m.T0[cQ].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	vc = Fn11412(m, vb, 4)
	a = m.M
	if !(mr <= vc) {
		ak = 0
		dy = ak
		dz = ak
		bz = a3
		dA = k
		dB = 298
		dC = l
		dD = bZ
		dE = ak
		dF = b0
		dG = ak
		dH = ak
		dI = mr
		dJ = ak
		dK = ak
		dL = ak
		dM = ak
		dN = ak
		dO = ak
		dP = I
		dQ = cR
		goto k
	}
	ms = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ms {
		f = bZ
		d = a3
		c = b0
		e = cR
		goto p
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mt
	if mt != 0 {
		f = bZ
		d = a3
		c = b0
		e = cR
		goto p
	}
	mu = I
	mv = bZ
	mw = a3
	mx = b0
	my = cR
	goto aX
cH:
	mB = m.Env.PyErr_Occurred(m)
	a = m.M
	if mB == 0 {
		goto cS
	}
	vf = m.G17
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	vh = m.Env.PyErr_GivenExceptionMatches(m, mB, vg)
	a = m.M
	if vh == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	mC = Fn11271(m, jp)
	a = m.M
	if mC == 0 {
		goto aq
	}
	a4 = mC
	goto aY
cI:
	mF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < mF {
		goto a1
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = mG
	if mG != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a1:
	if mE == 0 {
		goto cT
	}
	mH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < mH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = mH + 1
	goto as
cT:
	mI = 0
	mJ = 302
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[110])))
	mK = Fn11461(m, d, vj)
	a = m.M
	if mK < mI {
		sw = mJ
		goto at
	}
	if mK != 0 {
		goto cU
	}
	jq = 0
	vk = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[117])))
	mL = Fn11451(m, e, vl)
	a = m.M
	if mL < jq {
		kl = mJ
		km = jq
		goto T
	}
	if mL == 0 {
		goto cV
	}
cU:
	jr = 303
	vm = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[107])))
	aK = Fn11250(m, vn)
	a = m.M
	if aK == 0 {
		sw = jr
		goto at
	}
	vo = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	vp = m.G28
	if vo == vp {
		goto cW
	}
	mQ = b + 104
	cT = aK
	mR = -2147483647
	ju = 0
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ju
	vq = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = vr
	cU = Fn11261(m, cT, mQ, mR)
	a = m.M
	Fn11230(m, ju)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < mS {
		goto a2
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = mT
	if mT != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
a2:
	jv = 0
	if cU == jv {
		kl = jr
		km = jv
		goto T
	}
	jw = 0
	Fn11302(m, cU, jw, jw, jw)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < mU {
		kl = jr
		km = jv
		goto T
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = mV
	q = 0
	mW = 303
	if mV == q {
		bh = cU
		bi = k
		bj = l
		bk = mW
		bl = q
		bm = q
		bn = f
		bo = d
		bp = c
		bq = e
		br = q
		bs = q
		bt = q
		bu = q
		bv = q
		bw = q
		bx = q
		by = q
		goto c
	}
	O = k
	P = l
	Q = mW
	R = q
	S = q
	T = f
	U = d
	V = c
	W = e
	X = q
	Y = q
	Z = q
	aa = q
	ab = q
	ac = q
	ad = q
	ae = q
	goto a
cV:
	vs = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[119])))
	b1 = Fn11250(m, vt)
	a = m.M
	if b1 != 0 {
		goto cY
	}
	hi = 305
	hj = jq
	hk = 0
	goto o
cW:
	js = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	mM = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < mM {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(jt))) = mM + 1
cZ:
	mN = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < mN {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(js))) = mN + 1
c0:
	mO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mO {
		goto a3
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mP
	if mP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a3:
	mQ = b + 100
	cT = js
	mR = 2
	ju = jt
	goto cX
cY:
	g = Fn11450(m, k, b1, 1)
	a = m.M
	if g == 0 {
		sx = b1
		sy = 305
		sz = 0
		goto ar
	}
	mX = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < mX {
		goto a4
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = mY
	if mY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
a4:
	mZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mZ {
		goto a5
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = m0
	if m0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a5:
	jx = 0
	m1 = Fn11462(m, c, g)
	a = m.M
	if !(jx <= m1) {
		cj = 306
		ck = jx
		goto g
	}
	if m1 == 0 {
		goto c1
	}
	jy = 307
	vu = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[107])))
	aL = Fn11250(m, vv)
	a = m.M
	if aL == 0 {
		cj = jy
		ck = jx
		goto g
	}
	vw = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	vx = m.G28
	if vw == vx {
		goto c2
	}
	m6 = b + 104
	cV = aL
	m7 = -2147483647
	jB = 0
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jB
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = vz
	cW = Fn11261(m, cV, m6, m7)
	a = m.M
	Fn11230(m, jB)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < m8 {
		goto a6
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = m9
	if m9 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
a6:
	jC = 0
	if cW == jC {
		cj = jy
		ck = jC
		goto g
	}
	jD = 0
	Fn11302(m, cW, jD, jD, jD)
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < na {
		cj = jy
		ck = jC
		goto g
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = nb
	r = 0
	nc = 307
	if nb == r {
		bh = cW
		bi = g
		bj = l
		bk = nc
		bl = r
		bm = r
		bn = f
		bo = d
		bp = c
		bq = e
		br = r
		bs = r
		bt = r
		bu = r
		bv = r
		bw = r
		bx = r
		by = r
		goto c
	}
	O = g
	P = l
	Q = nc
	R = r
	S = r
	T = f
	U = d
	V = c
	W = e
	X = r
	Y = r
	Z = r
	aa = r
	ab = r
	ac = r
	ad = r
	ae = r
	goto a
c1:
	nd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < nd {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = nd + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	ne = 0
	vA = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[111])))
	gP = m.Env.PyObject_VectorcallMethod(m, vB, b+100, int32(-2147483646), ne)
	a = m.M
	Fn11230(m, l0)
	a = m.M
	if gP != 0 {
		goto c5
	}
	cj = 309
	ck = ne
	goto g
c2:
	jz = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	m2 = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < m2 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(jA))) = m2 + 1
c6:
	m3 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < m3 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(jz))) = m3 + 1
c7:
	m4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < m4 {
		goto a7
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = m5
	if m5 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a7:
	m6 = b + 100
	cV = jz
	m7 = 2
	jB = jA
	goto c3
c5:
	nf = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < nf {
		goto a8
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = ng
	if ng != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
a8:
	nh = 0
	ag = Fn11450(m, g, c, nh)
	a = m.M
	if ag == 0 {
		cj = 310
		ck = nh
		goto g
	}
	ni = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ni {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ni + 1
c8:
	vC = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[119])))
	cX = Fn11250(m, vD)
	a = m.M
	if cX == 0 {
		ss = 311
		st = l
		su = ag
		sv = 0
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	vE = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cX
	gQ = 0
	A = m.Env.PyObject_VectorcallMethod(m, vF, b+100, int32(-2147483646), gQ)
	a = m.M
	Fn11230(m, l0)
	a = m.M
	nj = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < nj {
		goto a9
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = nk
	if nk != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
a9:
	if A == 0 {
		bb = l
		bc = 311
		bd = gQ
		be = ag
		goto e
	}
	nl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nl {
		goto ba
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nm
	if nm != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ba:
	nn = 312
	no = m.Env.PyObject_Size(m, A)
	a = m.M
	if no == -1 {
		bf = nn
		bg = gQ
		goto d
	}
	b2 = m.Env.PyLong_FromSsize_t(m, no)
	a = m.M
	if b2 == 0 {
		bf = nn
		bg = gQ
		goto d
	}
	vG = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[119])))
	b3 = Fn11250(m, vH)
	a = m.M
	if b3 != 0 {
		goto c9
	}
	np = 0
	ns = np
	nt = np
da:
	a5 = 0
	r6 = ns
	r7 = a5
	r8 = 312
	r9 = a5
	sa = a5
	sb = b2
	sc = a5
	sd = a5
	se = a5
	sf = a5
	sg = nt
	goto aw
db:
	nu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < nu {
		goto bb
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = nv
	if nv != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bb:
	nw = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < nw {
		goto bc
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = nx
	if nx != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bc:
	if nr == 0 {
		goto dc
	}
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gR
	vI = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = vJ
	vK = m.G55
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	cY = Fn11261(m, vL, b+104, -2147483647)
	a = m.M
	Fn11230(m, gR)
	a = m.M
	ny = 313
	if cY == gR {
		bf = ny
		bg = gR
		goto d
	}
	gS = 0
	Fn11302(m, cY, gS, gS, gS)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < nz {
		bf = ny
		bg = gS
		goto d
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = nA
	u = 0
	nB = 313
	if nA == u {
		bh = cY
		bi = g
		bj = A
		bk = nB
		bl = u
		bm = ag
		bn = f
		bo = d
		bp = c
		bq = e
		br = u
		bs = u
		bt = u
		bu = u
		bv = u
		bw = u
		bx = u
		by = u
		goto c
	}
	O = g
	P = A
	Q = nB
	R = u
	S = ag
	T = f
	U = d
	V = c
	W = e
	X = u
	Y = u
	Z = u
	aa = u
	ab = u
	ac = u
	ad = u
	ae = u
	goto a
c9:
	nq = 0
	nr = Fn11463(m, b2, b3)
	a = m.M
	if nq <= nr {
		goto db
	}
	ns = b3
	nt = nq
	goto da
dc:
	nC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nC {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = nC + 1
dd:
	vM = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[121])))
	cZ = Fn11250(m, vN)
	a = m.M
	if cZ == 0 {
		aE = 0
		r6 = aE
		r7 = aE
		r8 = 314
		r9 = aE
		sa = aE
		sb = A
		sc = aE
		sd = aE
		se = aE
		sf = aE
		sg = aE
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	nD = 0
	av = m.Env.PyObject_VectorcallMethod(m, vP, b+100, int32(-2147483646), nD)
	a = m.M
	Fn11230(m, A)
	a = m.M
	nE = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nE {
		goto bd
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nF
	if nF != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bd:
	nG = 314
	if av == 0 {
		bf = nG
		bg = nD
		goto d
	}
	vQ = m.G23
	if av == vQ {
		goto be
	}
	vR = m.G24
	if av == vR {
		goto be
	}
	vS = m.G5
	if av != vS {
		goto de
	}
be:
	vT = m.G23
	nJ = base.B2i32(av == vT)
df:
	nK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < nK {
		goto bf
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = nL
	if nL != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bf:
	if nJ != 0 {
		goto bg
	}
	nM = 0
	nN = Fn11460(m, c, g)
	a = m.M
	if nN < nM {
		bf = nG
		bg = nM
		goto d
	}
	if nN == 0 {
		goto bg
	}
	nO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < nO {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = nO + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	nP = 0
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[111])))
	gT = m.Env.PyObject_VectorcallMethod(m, vV, b+100, int32(-2147483646), nP)
	a = m.M
	Fn11230(m, l0)
	a = m.M
	if gT != 0 {
		goto dh
	}
	bf = 318
	bg = nP
	goto d
de:
	nH = 0
	nI = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if nH <= nI {
		nJ = nI
		goto df
	}
	B = 0
	hJ = av
	hK = B
	hL = b
	hM = g
	hN = 314
	hO = A
	hP = B
	hQ = B
	hR = B
	hS = ag
	hT = f
	hU = d
	hV = c
	hW = e
	hX = B
	hY = B
	hZ = B
	h0 = B
	h1 = B
	h2 = B
	h3 = B
	h4 = B
	h5 = B
	h6 = B
	h7 = B
	h8 = B
	h9 = B
	ia = nH
	goto ab
bh:
	oc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < oc {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = oc + 1
di:
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[121])))
	c2 = Fn11250(m, wa)
	a = m.M
	if c2 != 0 {
		goto dj
	}
	y = 0
	ei = j
	ej = y
	ek = b
	el = g
	em = 323
	en = j
	eo = y
	ep = y
	eq = y
	er = n
	es = f
	et = d
	eu = c
	ev = e
	ew = y
	ex = y
	ey = y
	ez = y
	eA = y
	eB = y
	eC = y
	eD = y
	eE = y
	eF = y
	eG = y
	eH = y
	eI = y
	eJ = y
	goto ad
bg:
	j = A
	n = ag
	goto bh
dh:
	nQ = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < nQ {
		goto bi
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = nR
	if nR != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
bi:
	vW = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[110])))
	nS = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < nS {
		aF = jE
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(jE))) = nS + 1
	vX = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[110])))
	aF = vY
dk:
	nT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < nT {
		goto bj
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = nU
	if nU != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bj:
	nV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < nV {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = nV + 1
dl:
	vZ = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[119])))
	c0 = Fn11250(m, v0)
	a = m.M
	if c0 == 0 {
		ss = 320
		st = A
		su = aF
		sv = 0
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	v1 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0
	gU = 0
	aM = m.Env.PyObject_VectorcallMethod(m, v2, b+100, int32(-2147483646), gU)
	a = m.M
	Fn11230(m, l0)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < nW {
		goto bk
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = nX
	if nX != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bk:
	if aM == 0 {
		aN = 0
		sh = 320
		si = gU
		sj = aF
		sk = aN
		sl = aN
		sm = aN
		sn = aN
		so = aN
		sp = aN
		sq = aN
		sr = aN
		goto av
	}
	nY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nY {
		goto bl
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nZ
	if nZ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bl:
	n0 = 321
	n1 = m.Env.PyObject_Size(m, aM)
	a = m.M
	if n1 == -1 {
		gX = n0
		gY = gU
		goto q
	}
	a6 = m.Env.PyLong_FromSsize_t(m, n1)
	a = m.M
	if a6 == 0 {
		gX = n0
		gY = gU
		goto q
	}
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[119])))
	b4 = Fn11250(m, v4)
	a = m.M
	if b4 != 0 {
		goto dm
	}
	sJ = a6
	sK = g
	sL = 321
	sM = aM
	sN = aF
	sO = f
	sP = d
	sQ = c
	sR = e
	sS = 0
	goto am
q:
	aO = 0
	j9 = aM
	ka = gX
	kb = gY
	kc = aF
	kd = aO
	ke = aO
	kf = aO
	kg = aO
	kh = aO
	ki = aO
	kj = aO
	kk = aO
	goto U
dm:
	n2 = 0
	n3 = Fn11463(m, a6, b4)
	a = m.M
	if !(n2 <= n3) {
		C = 0
		rJ = C
		rK = a6
		rL = C
		rM = 321
		rN = aM
		rO = C
		rP = C
		rQ = b4
		rR = C
		rS = aF
		rT = C
		rU = C
		rV = C
		rW = C
		rX = C
		rY = n2
		rZ = C
		r0 = C
		r1 = C
		r2 = C
		r3 = C
		r4 = C
		r5 = C
		goto ax
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < n4 {
		goto bm
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = n5
	if n5 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bm:
	n6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < n6 {
		goto bn
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = n7
	if n7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bn:
	if n3 == 0 {
		j = aM
		n = aF
		goto bh
	}
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gV
	v5 = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v6
	v7 = m.G55
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	c1 = Fn11261(m, v8, b+104, -2147483647)
	a = m.M
	Fn11230(m, gV)
	a = m.M
	n8 = 322
	if c1 == gV {
		gX = n8
		gY = gV
		goto q
	}
	gW = 0
	Fn11302(m, c1, gW, gW, gW)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < n9 {
		gX = n8
		gY = gW
		goto q
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = oa
	v = 0
	ob = 322
	if oa == v {
		bh = c1
		bi = g
		bj = aM
		bk = ob
		bl = v
		bm = aF
		bn = f
		bo = d
		bp = c
		bq = e
		br = v
		bs = v
		bt = v
		bu = v
		bv = v
		bw = v
		bx = v
		by = v
		goto c
	}
	O = g
	P = aM
	Q = ob
	R = v
	S = aF
	T = f
	U = d
	V = c
	W = e
	X = v
	Y = v
	Z = v
	aa = v
	ab = v
	ac = v
	ad = v
	ae = v
	goto a
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	wb = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c2
	gZ = 0
	aw = m.Env.PyObject_VectorcallMethod(m, wc, b+100, int32(-2147483646), gZ)
	a = m.M
	Fn11230(m, j)
	a = m.M
	od = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < od {
		goto bo
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = oe
	if oe != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bo:
	if aw == 0 {
		bb = j
		bc = 323
		bd = gZ
		be = n
		goto e
	}
	wd = m.G23
	if aw == wd {
		goto bp
	}
	we = m.G24
	if aw == we {
		goto bp
	}
	wf = m.G5
	if aw != wf {
		goto dn
	}
bp:
	wg = m.G23
	oz = base.B2i32(aw == wg)
	goto ay
dn:
	of = 0
	og = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	if of <= og {
		oz = og
		goto ay
	}
	aP = 0
	oh = aP
	oi = aP
	oj = g
	ok = 323
	ol = j
	om = aP
	on = aP
	oo = aw
	op = n
	oq = f
	or = d
	os = c
	ot = e
	ou = of
	ov = aP
	ow = aP
	ox = aP
	oy = aP
	goto aB
b8:
	wn = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[114])))
	aR = Fn11250(m, wo)
	a = m.M
	if aR != 0 {
		goto do
	}
	bb = j
	bc = 328
	bd = gZ
	be = n
	goto e
b9:
	jG = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	jH = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	oC = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < oC {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(jH))) = oC + 1
dp:
	oD = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < oD {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(jG))) = oD + 1
dq:
	oE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < oE {
		goto bq
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = oF
	if oF != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bq:
	oG = b + 100
	c3 = jG
	oH = 2
	jI = jH
	goto ca
do:
	wp = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[115])))
	wq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	oO = *(*int32)(unsafe.Add(a, uint32(wq)+72))
	if oO == 0 {
		goto dr
	}
	wr = m.T0[oO].(func(*base.Module, int32, int32) int32)(m, aR, oN)
	a = m.M
	ax = wr
ds:
	if ax != 0 {
		goto dt
	}
	F = 0
	fB = F
	fC = b
	fD = g
	fE = 328
	fF = j
	fG = F
	fH = F
	fI = n
	fJ = f
	fK = d
	fL = c
	fM = e
	fN = F
	fO = F
	fP = F
	fQ = F
	fR = F
	fS = F
	fT = F
	fU = F
	fV = F
	fW = F
	fX = F
	fY = F
	fZ = F
	f0 = aR
	goto ae
dr:
	ws = m.Env.PyObject_GetAttr(m, aR, oN)
	a = m.M
	ax = ws
	goto ds
dt:
	oP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < oP {
		goto br
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = oQ
	if oQ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
br:
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[123])))
	c5 = Fn11250(m, wu)
	a = m.M
	if c5 == 0 {
		sT = ax
		sU = g
		sV = 328
		sW = j
		sX = n
		sY = f
		sZ = d
		s0 = c
		s1 = e
		s2 = 0
		goto b1
	}
	wv = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ww = m.G28
	if wv == ww {
		goto du
	}
	jN = 0
	c6 = ax
	oV = b + 104
	oW = -2147483646
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c5
	h = Fn11261(m, c6, oV, oW)
	a = m.M
	Fn11230(m, jN)
	a = m.M
	oX = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < oX {
		goto bs
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = oY
	if oY != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
bs:
	oZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < oZ {
		goto bt
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = o0
	if o0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bt:
	if h != 0 {
		goto dw
	}
	bb = j
	bc = 328
	bd = 0
	be = n
	goto e
du:
	jL = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	oR = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < oR {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(jM))) = oR + 1
dx:
	oS = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < oS {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(jL))) = oS + 1
dy:
	oT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < oT {
		goto bu
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = oU
	if oU != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bu:
	jN = jM
	c6 = jL
	oV = b + 100
	oW = 3
	goto dv
dw:
	o1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wx = m.G29
	if o1 == wx {
		goto dz
	}
	wy = m.G12
	if o1 != wy {
		goto dA
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o2 != 10 {
		c7 = o2
		goto bv
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o4 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < o4 {
		jO = o3
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = o4 + 1
	wz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jO = wz
dB:
	g1 = *(*int32)(unsafe.Add(a, uint32(jO)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < o5 {
		jP = jO
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = o5 + 1
	wA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jP = wA
dC:
	g2 = *(*int32)(unsafe.Add(a, uint32(jP)+8))
	o6 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < o6 {
		jQ = jP
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(g2))) = o6 + 1
	wB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jQ = wB
dD:
	g3 = *(*int32)(unsafe.Add(a, uint32(jQ)+12))
	o7 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < o7 {
		jR = jQ
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(g3))) = o7 + 1
	wC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jR = wC
dE:
	g4 = *(*int32)(unsafe.Add(a, uint32(jR)+16))
	o8 = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < o8 {
		jS = jR
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(g4))) = o8 + 1
	wD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jS = wD
dF:
	g5 = *(*int32)(unsafe.Add(a, uint32(jS)+20))
	o9 = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < o9 {
		jT = jS
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = o9 + 1
	wE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jT = wE
dG:
	g6 = *(*int32)(unsafe.Add(a, uint32(jT)+24))
	pa = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < pa {
		jU = jT
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = pa + 1
	wF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jU = wF
dH:
	g7 = *(*int32)(unsafe.Add(a, uint32(jU)+28))
	pb = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < pb {
		jV = jU
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(g7))) = pb + 1
	wG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jV = wG
dI:
	g8 = *(*int32)(unsafe.Add(a, uint32(jV)+32))
	pc = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < pc {
		pd = jV
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = pc + 1
	wH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	pd = wH
dJ:
	jW = *(*int32)(unsafe.Add(a, uint32(pd)+36))
	pe = *(*int32)(unsafe.Add(a, uint32(jW)))
	if pe <= 1073741823 {
		pt = pe
		pu = g0
		jZ = jW
		pv = g8
		pw = g7
		px = g6
		py = g5
		pz = g4
		pA = g3
		pB = g2
		pC = g1
		goto bw
	}
	c8 = g0
	c9 = jW
	da = g8
	db = g7
	dc = g6
	dd = g5
	de = g4
	df = g3
	dg = g2
	dh = g1
bx:
	pD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pD {
		an = c8
		ai = c9
		aj = da
		ao = db
		ap = dc
		aq = dd
		ar = de
		az = df
		aA = dg
		as = dh
		goto r
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = pE
	if pE == 0 {
		pN = c8
		pO = h
		pP = c9
		pQ = da
		pR = db
		pS = dc
		pT = dd
		pU = de
		pV = df
		pW = dg
		pX = dh
		goto by
	}
	an = c8
	ai = c9
	aj = da
	ao = db
	ap = dc
	aq = dd
	ar = de
	az = df
	aA = dg
	as = dh
r:
	pY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < pY {
		goto bz
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = pZ
	if pZ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bz:
	p0 = 0
	b7 = Fn11452(m, ai, aj, p0)
	a = m.M
	if b7 != 0 {
		goto dK
	}
	L = 329
b:
	O = g
	P = j
	Q = L
	R = ai
	S = n
	T = an
	U = d
	V = c
	W = e
	X = aj
	Y = ao
	Z = ap
	aa = aq
	ab = ar
	ac = az
	ad = aA
	ae = as
	goto a
X:
	z = 0
	rJ = z
	rK = z
	rL = z
	rM = j7
	rN = j
	rO = z
	rP = z
	rQ = h
	rR = z
	rS = n
	rT = z
	rU = z
	rV = z
	rW = z
	rX = z
	rY = j8
	rZ = z
	r0 = z
	r1 = z
	r2 = z
	r3 = z
	r4 = z
	r5 = z
	goto ax
j:
	rH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < rH {
		goto bA
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = rI
	if rI != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bA:
	xA = Fn11413(m)
	a = m.M
	if xA != 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dl
	xB = m.G1
	xC = m.G35
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	xE = m.Env.PyErr_Format(m, xD, xB+44210, b+32)
	a = m.M
dL:
	kn = dt
	ko = do
	kp = b5
	kq = g
	kr = 326
	ks = j
	kt = ds
	ku = dp
	kv = 0
	kw = n
	kx = f
	ky = d
	kz = c
	kA = e
	kB = dn
	kC = dq
	kD = dr
	kE = du
	goto ao
bB:
	rG = 0
	dl = rz
	dm = rA
	dn = j0
	do = rG
	dp = rG
	dq = rB
	dr = rC
	ds = rD
	dt = rE
	du = rF
	goto j
bC:
	rz = rt
	rA = ru
	rB = 0
	rC = rv
	rD = rw
	rE = rx
	rF = ry
	goto bB
bD:
	rt = ro
	ru = rp
	rv = 0
	rw = rq
	rx = rr
	ry = rs
	goto bC
bE:
	ro = rk
	rp = rl
	rq = 0
	rr = rm
	rs = rn
	goto bD
by:
	m.Env.X_Py_Dealloc(m, pO)
	a = m.M
	an = pN
	ai = pP
	aj = pQ
	ao = pR
	ap = pS
	aq = pT
	ar = pU
	az = pV
	aA = pW
	as = pX
	goto r
dM:
	pF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pF {
		goto bF
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = pG
	if pG != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bF:
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	al = *(*int32)(unsafe.Add(a, uint32(wQ)+112))
	b5 = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if b5 != 0 {
		goto dN
	}
	aG = 0
	dl = wP + 21592
	dm = aG
	dn = aG
	do = aG
	dp = aG
	dq = aG
	dr = aG
	ds = aG
	dt = aG
	du = aG
	goto j
bG:
	j7 = 326
	j8 = 0
	goto X
dA:
	t = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if t != 0 {
		goto dM
	}
	goto bG
bw:
	*(*int32)(unsafe.Add(a, uint32(jZ))) = pt + 1
	c8 = pu
	c9 = jZ
	da = pv
	db = pw
	dc = px
	dd = py
	de = pz
	df = pA
	dg = pB
	dh = pC
	goto bx
dO:
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	pj = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < pj {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = pj + 1
dP:
	ha = *(*int32)(unsafe.Add(a, uint32(h)+20))
	pk = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < pk {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = pk + 1
dQ:
	hb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	pl = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < pl {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = pl + 1
dR:
	hc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	pm = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < pm {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = pm + 1
dS:
	hd = *(*int32)(unsafe.Add(a, uint32(h)+32))
	pn = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < pn {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = pn + 1
dT:
	he = *(*int32)(unsafe.Add(a, uint32(h)+36))
	po = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < po {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = po + 1
dU:
	hf = *(*int32)(unsafe.Add(a, uint32(h)+40))
	pp = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < pp {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = pp + 1
dV:
	hg = *(*int32)(unsafe.Add(a, uint32(h)+44))
	pq = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < pq {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = pq + 1
dW:
	hh = *(*int32)(unsafe.Add(a, uint32(h)+48))
	pr = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < pr {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = pr + 1
dX:
	jY = *(*int32)(unsafe.Add(a, uint32(h)+52))
	ps = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741824 <= ps {
		c8 = g9
		c9 = jY
		da = hh
		db = hg
		dc = hf
		dd = he
		de = hd
		df = hc
		dg = hb
		dh = ha
		goto bx
	}
	pt = ps
	pu = g9
	jZ = jY
	pv = hh
	pw = hg
	px = hf
	py = he
	pz = hd
	pA = hc
	pB = hb
	pC = ha
	goto bw
bv:
	if c7 < 11 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 10
	wI = m.G1
	wJ = m.G35
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wL = m.Env.PyErr_Format(m, wK, wI+102482, b)
	a = m.M
	goto bG
dz:
	pf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if pf == 10 {
		goto dO
	}
	c7 = pf
	goto bv
dY:
	jX = 0
	pg = 326
	if c7 < jX {
		j7 = pg
		j8 = jX
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c7
	ph = m.G1
	if c7 == 1 {
		goto dZ
	}
	pi = 21592
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ph + pi
	wM = m.G35
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	wO = m.Env.PyErr_Format(m, wN, ph+44210, b+16)
	a = m.M
	j7 = pg
	j8 = jX
	goto X
dZ:
	pi = 102944
	goto d0
dN:
	wR = m.G1
	j0 = 0
	K = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if K != 0 {
		goto d1
	}
	pH = wR + 102944
	pI = 1
	pJ = 0
d2:
	rk = pH
	rl = pI
	rm = 0
	rn = pJ
	goto bE
d3:
	wT = m.G1
	am = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if am != 0 {
		goto d4
	}
	rk = wT + 21592
	rl = 3
	rm = ah
	rn = K
	goto bE
d1:
	wS = m.G1
	ah = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if ah != 0 {
		goto d3
	}
	pH = wS + 21592
	pI = 2
	pJ = K
	goto d2
d4:
	wU = m.G1
	ay = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if ay == 0 {
		ro = wU + 21592
		rp = 4
		rq = am
		rr = ah
		rs = K
		goto bD
	}
	wV = m.G1
	aH = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aH == 0 {
		rt = wV + 21592
		ru = 5
		rv = ay
		rw = am
		rx = ah
		ry = K
		goto bC
	}
	wW = m.G1
	aS = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aS == 0 {
		rz = wW + 21592
		rA = 6
		rB = aH
		rC = ay
		rD = am
		rE = ah
		rF = K
		goto bB
	}
	wX = m.G1
	a7 = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if a7 == 0 {
		dl = wX + 21592
		dm = 7
		dn = j0
		do = 0
		dp = aS
		dq = aH
		dr = ay
		ds = am
		dt = ah
		du = K
		goto j
	}
	wY = m.G1
	b6 = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if b6 == 0 {
		dl = wY + 21592
		dm = 8
		dn = j0
		do = a7
		dp = aS
		dq = aH
		dr = ay
		ds = am
		dt = ah
		du = K
		goto j
	}
	wZ = m.G1
	di = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if di == 0 {
		dl = wZ + 21592
		dm = 9
		dn = b6
		do = a7
		dp = aS
		dq = aH
		dr = ay
		ds = am
		dt = ah
		du = K
		goto j
	}
	pK = 0
	w0 = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	w1 = Fn11412(m, w0, 10)
	a = m.M
	if !(pK <= w1) {
		dy = ah
		dz = a7
		bz = b5
		dA = g
		dB = 326
		dC = j
		dD = am
		dE = aS
		dF = pK
		dG = di
		dH = n
		dI = f
		dJ = d
		dK = c
		dL = e
		dM = t
		dN = b6
		dO = aH
		dP = ay
		dQ = K
		goto k
	}
	pL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < pL {
		an = b5
		ai = di
		aj = b6
		ao = a7
		ap = aS
		aq = aH
		ar = ay
		az = am
		aA = ah
		as = K
		goto r
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = pM
	if pM != 0 {
		an = b5
		ai = di
		aj = b6
		ao = a7
		ap = aS
		aq = aH
		ar = ay
		az = am
		aA = ah
		as = K
		goto r
	}
	pN = b5
	pO = t
	pP = di
	pQ = b6
	pR = a7
	pS = aS
	pT = aH
	pU = ay
	pV = am
	pW = ah
	pX = K
	goto by
dK:
	p1 = Fn11460(m, b7, c)
	a = m.M
	if 0 <= p1 {
		goto d5
	}
	p5 = 329
	p6 = b7
	p7 = p0
d6:
	a8 = 0
	qd = a8
	qe = a8
	qf = p5
	qg = a8
	qh = a8
	qi = p6
	qj = a8
	qk = a8
	ql = a8
	qm = p7
d7:
	qn = qd
	qo = qe
	qp = qf
	qq = qg
	qr = qh
	qs = qi
	qt = 0
	qu = qj
	qv = qk
	qw = ql
	qx = qm
d8:
	dR = aj
	dS = qn
	dT = qo
	dU = g
	dV = qp
	dW = j
	dX = qq
	dY = qr
	bA = qs
	dZ = ai
	d0 = n
	d1 = an
	d2 = d
	d3 = c
	d4 = e
	d5 = 0
	d6 = qt
	d7 = qu
	d8 = qv
	d9 = qw
	ea = qx
	eb = ao
	ec = ap
	ed = aq
	ee = ar
	ef = az
	eg = aA
	eh = as
	goto l
d9:
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[124])))
	cb = Fn11250(m, xd)
	a = m.M
	if cb != 0 {
		goto ea
	}
	L = 334
	goto b
bH:
	j2 = 331
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[107])))
	aU = Fn11250(m, w7)
	a = m.M
	if aU == 0 {
		L = j2
		goto b
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	w9 = m.G28
	if w8 == w9 {
		goto eb
	}
	qG = b + 104
	dj = aU
	j5 = 0
	qH = -2147483647
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j5
	xa = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = xb
	dk = Fn11261(m, dj, qG, qH)
	a = m.M
	Fn11230(m, j5)
	a = m.M
	qI = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < qI {
		goto bI
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = qJ
	if qJ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bI:
	if dk == 0 {
		L = j2
		goto b
	}
	j6 = 0
	Fn11302(m, dk, j6, j6, j6)
	a = m.M
	qK = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < qK {
		L = j2
		goto b
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = qL
	qM = 331
	if qL == 0 {
		bh = dk
		bi = g
		bj = j
		bk = qM
		bl = ai
		bm = n
		bn = an
		bo = d
		bp = c
		bq = e
		br = aj
		bs = ao
		bt = ap
		bu = aq
		bv = ar
		bw = az
		bx = aA
		by = as
		goto c
	}
	O = g
	P = j
	Q = qM
	R = ai
	S = n
	T = an
	U = d
	V = c
	W = e
	X = aj
	Y = ao
	Z = ap
	aa = aq
	ab = ar
	ac = az
	ad = aA
	ae = as
	goto a
ed:
	qy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < qy {
		goto bJ
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = qz
	if qz != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bJ:
	qA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < qA {
		goto bK
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = qB
	if qB != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bK:
	if qc == 0 {
		goto d9
	}
	goto bH
ee:
	p8 = 0
	b9 = Fn11452(m, b8, n, p8)
	a = m.M
	if b9 != 0 {
		goto ef
	}
	a9 = 0
	qn = a9
	qo = a9
	qp = j1
	qq = a9
	qr = a9
	qs = aT
	qt = b8
	qu = a9
	qv = a9
	qw = a9
	qx = p8
	goto d8
d5:
	p2 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < p2 {
		goto bL
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = p3
	if p3 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bL:
	if p1 != 0 {
		goto bH
	}
	p4 = 0
	w2 = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[126])))
	aT = Fn11464(m, as, w3, 12, p4)
	a = m.M
	if aT == 0 {
		L = 330
		goto b
	}
	j1 = 330
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[119])))
	b8 = Fn11250(m, w5)
	a = m.M
	if b8 != 0 {
		goto ee
	}
	p5 = j1
	p6 = aT
	p7 = p4
	goto d6
ef:
	p9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < p9 {
		goto bM
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = qa
	if qa != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bM:
	qb = 0
	qc = Fn11460(m, aT, b9)
	a = m.M
	if qb <= qc {
		goto ed
	}
	ca = 0
	qd = ca
	qe = ca
	qf = j1
	qg = ca
	qh = ca
	qi = aT
	qj = b9
	qk = ca
	ql = ca
	qm = qb
	goto d7
eb:
	j3 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	j4 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	qC = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < qC {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(j4))) = qC + 1
eg:
	qD = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < qD {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(j3))) = qD + 1
eh:
	qE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < qE {
		goto bN
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = qF
	if qF != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bN:
	qG = b + 100
	dj = j3
	j5 = j4
	qH = 2
	goto ec
ea:
	qN = 0
	xe = m.Env.PyObject_SetItem(m, l2, cb, an)
	a = m.M
	if qN <= xe {
		goto ei
	}
	aV = 334
	aW = qN
	aX = cb
f:
	rg = aV
	rh = 0
	ri = aW
	rj = aX
ej:
	iD = b
	iE = g
	iF = rg
	iG = j
	iH = ai
	iI = n
	iJ = an
	iK = d
	iL = c
	iM = e
	iN = rh
	iO = ri
	iP = rj
	iQ = aj
	iR = ao
	iS = ap
	iT = aq
	iU = ar
	iV = az
	iW = aA
	iX = as
	goto b3
ek:
	ra = 0
	xz = m.Env.PyObject_SetItem(m, l2, ci, ba)
	a = m.M
	if ra <= xz {
		goto el
	}
	rg = q9
	rh = ra
	ri = ci
	rj = ba
	goto ej
ei:
	qO = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < qO {
		goto bO
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = qP
	if qP != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bO:
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[127])))
	cc = Fn11250(m, xg)
	a = m.M
	if cc == 0 {
		L = 335
		goto b
	}
	qQ = 0
	xh = m.Env.PyObject_SetItem(m, l2, cc, ar)
	a = m.M
	if !(qQ <= xh) {
		aV = 335
		aW = qQ
		aX = cc
		goto f
	}
	qR = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < qR {
		goto bP
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = qS
	if qS != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bP:
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[128])))
	cd = Fn11250(m, xj)
	a = m.M
	if cd == 0 {
		L = 336
		goto b
	}
	qT = 0
	xk = m.Env.PyObject_SetItem(m, l2, cd, aq)
	a = m.M
	if !(qT <= xk) {
		aV = 336
		aW = qT
		aX = cd
		goto f
	}
	qU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < qU {
		goto bQ
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = qV
	if qV != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bQ:
	xl = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[129])))
	ce = Fn11250(m, xm)
	a = m.M
	if ce == 0 {
		L = 337
		goto b
	}
	qW = 0
	xn = m.Env.PyObject_SetItem(m, l2, ce, ap)
	a = m.M
	if !(qW <= xn) {
		aV = 337
		aW = qW
		aX = ce
		goto f
	}
	qX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < qX {
		goto bR
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = qY
	if qY != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bR:
	xo = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[130])))
	cf = Fn11250(m, xp)
	a = m.M
	if cf == 0 {
		L = 338
		goto b
	}
	qZ = 0
	xq = m.Env.PyObject_SetItem(m, l2, cf, ao)
	a = m.M
	if !(qZ <= xq) {
		aV = 338
		aW = qZ
		aX = cf
		goto f
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < q0 {
		goto bS
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = q1
	if q1 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bS:
	xr = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[131])))
	cg = Fn11250(m, xs)
	a = m.M
	if cg == 0 {
		L = 339
		goto b
	}
	q2 = 0
	xt = m.Env.PyObject_SetItem(m, l2, cg, aj)
	a = m.M
	if !(q2 <= xt) {
		aV = 339
		aW = q2
		aX = cg
		goto f
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < q3 {
		goto bT
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = q4
	if q4 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bT:
	xu = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[132])))
	ch = Fn11250(m, xv)
	a = m.M
	if ch == 0 {
		L = 340
		goto b
	}
	q5 = 0
	xw = m.Env.PyObject_SetItem(m, l2, ch, ai)
	a = m.M
	if !(q5 <= xw) {
		aV = 340
		aW = q5
		aX = ch
		goto f
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < q6 {
		goto bU
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = q7
	if q7 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bU:
	q8 = 0
	ba = Fn11450(m, g, n, q8)
	a = m.M
	if ba == 0 {
		L = 341
		goto b
	}
	q9 = 341
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[133])))
	ci = Fn11250(m, xy)
	a = m.M
	if ci != 0 {
		goto ek
	}
	aV = q9
	aW = q8
	aX = ba
	goto f
el:
	rb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < rb {
		goto bV
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = rc
	if rc != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bV:
	rd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < rd {
		goto bW
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = re
	if re != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bW:
	rf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < rf {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = rf + 1
em:
	cl = b
	cm = g
	cn = j
	co = l2
	cp = ai
	cq = n
	cr = an
	cs = d
	ct = c
	cu = e
	cv = aj
	cw = ao
	cx = ap
	cy = aq
	cz = ar
	cA = az
	cB = aA
	cC = as
	goto D
}
