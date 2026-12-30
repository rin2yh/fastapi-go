//go:build !arm64 && !amd64

package p35

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p34"
	"unsafe"
)

func Fn775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn589(m, qC+67554, ej, qC+2522)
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
	re = m.G18
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = m.Env.PyErr_GivenExceptionMatches(m, g4, rf)
	a = m.M
	if rg == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	g5 = Fn592(m, eX)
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
	rj = m.G18
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	rl = m.Env.PyErr_GivenExceptionMatches(m, g8, rk)
	a = m.M
	if rl == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	g9 = Fn592(m, eY)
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
	ro = m.G18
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
	e0 = Fn592(m, eZ)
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
		rt = Fn593(m, aa, a8)
		a = m.M
		aG = rt
		goto az
	}
cJ:
	ru = Fn594(m, aa, a8)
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
	rA = m.G23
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
	c = Fn599(m, cf, hv, hx)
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
	ca = Fn724(m, c, gk, gk)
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
	rD = m.G18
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
	e6 = Fn592(m, e5)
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
	rL = m.G9
	rM = m.G10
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
	rU = m.G9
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
	rZ = m.G9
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
	rW = m.G37
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	Fn626(m, rX, e7, e7)
	a = m.M
	rY = m.G9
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
	r4 = m.G9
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
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = h2 + 15672
		r6 = m.G4
		r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
		r8 = m.Env.PyErr_Format(m, r7, h2+99830, b+48)
		a = m.M
		r9 = m.G9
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
	sa = m.G11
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
	sh = m.G9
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
	si = Fn747(m, L, id, b+100, b+108, b+104, ie)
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
	sd = m.G9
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
	se = m.G32
	if ia == se {
		goto a6
	}
	sf = m.G31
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
	sK = m.G23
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
	cn = Fn599(m, cm, iS, iT)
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
	sl = m.G18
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
	ff = Fn592(m, fe)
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
	st = m.G14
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
	sx = m.G18
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	sz = m.Env.PyErr_GivenExceptionMatches(m, iG, sy)
	a = m.M
	if sz == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	iH = Fn592(m, fj)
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
	sC = m.G18
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = m.Env.PyErr_GivenExceptionMatches(m, iK, sD)
	a = m.M
	if sE == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	iL = Fn592(m, fk)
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
	sM = m.G23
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
	sO = Fn599(m, co, i6, i7)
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
	sP = m.G9
	if ax == sP {
		goto bm
	}
	sQ = m.G10
	if ax == sQ {
		goto bm
	}
	sR = m.G5
	if ax != sR {
		goto dO
	}
bm:
	sS = m.G9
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
	sV = m.G18
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = m.Env.PyErr_GivenExceptionMatches(m, jn, sW)
	a = m.M
	if sX == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	jo = Fn592(m, fo)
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
	s3 = m.G23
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
	s4 = Fn599(m, cr, jx, jy)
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
	s5 = m.G31
	if jH == s5 {
		goto d0
	}
	s6 = m.G32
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
	s9 = m.G31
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
	tb = m.G27
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	td = Fn614(m, jR, tc)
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
		th = Fn593(m, l2, P)
		a = m.M
		dk = th
		goto bw
	}
ea:
	ti = Fn594(m, l2, P)
	a = m.M
	dk = ti
	goto bw
d5:
	ka = m.Env.PyErr_Occurred(m)
	a = m.M
	if ka == 0 {
		goto eb
	}
	tl = m.G18
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	tn = m.Env.PyErr_GivenExceptionMatches(m, ka, tm)
	a = m.M
	if tn == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eb:
	kb = Fn592(m, fB)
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
		tq = Fn593(m, l2, P)
		a = m.M
		bc = tq
		goto bz
	}
ec:
	tr = Fn594(m, l2, P)
	a = m.M
	bc = tr
	goto bz
d6:
	ts = *(*int32)(unsafe.Add(a, uint32(af)+4))
	tt = m.G23
	if ts == tt {
		goto ed
	}
	kk = -2147483644
	cu = af
	bU = 0
	kl = ii
ee:
	tu = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tu
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = Fn599(m, cu, kl, kk)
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
	tw = m.G9
	if l1 == tw {
		goto bG
	}
	tx = m.G10
	if l1 == tx {
		goto bG
	}
	ty = m.G5
	if l1 != ty {
		goto ei
	}
bG:
	tz = m.G9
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
		t3 = Fn593(m, l2, az)
		a = m.M
		aA = t3
		goto bL
	}
ev:
	t4 = Fn594(m, l2, az)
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
	ub = m.G23
	if ua == ub {
		goto ex
	}
	cw = aB
	bW = 0
	k8 = -2147483644
	k9 = ii
ey:
	uc = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uc
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bW
	ud = Fn599(m, cw, k9, k8)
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
	ue = m.G11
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
	uh = Fn578(m, aI, lh)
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
	t7 = m.G18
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
	k3 = Fn592(m, fJ)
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
	uk = m.G31
	if lq == uk {
		goto eF
	}
	ul = m.G32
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
	uo = m.G10
	up = m.G9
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
	ur = m.G31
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
	uE = m.G23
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
	vq = Fn738(m)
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
	vs = m.G26
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	vu = m.Env.PyErr_Format(m, vt, vr+42843, b+32)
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
	lF = lE + 839040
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
	ut = m.G27
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	uv = Fn614(m, lA, uu)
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
	lJ = lI + 838344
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
	uA = m.G18
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = m.Env.PyErr_GivenExceptionMatches(m, l8, uB)
	a = m.M
	if uC == 0 {
		goto bW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	l9 = Fn592(m, fU)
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
	uH = m.G32
	if mq == uH {
		goto e1
	}
	uI = m.G31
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
	cD = Fn737(m, uY+837504, d, bY)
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
	ge = uS + 20997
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
	uM = m.G26
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	uO = m.Env.PyErr_Format(m, uN, uL+99663, b)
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
	mA = 20997
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mz + mA
	uP = m.G26
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	uR = m.Env.PyErr_Format(m, uQ, mz+42843, b+16)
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
	mA = 100125
	goto fc
e6:
	mL = m.T0[dw].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mL
	uU = m.G1
	if mL == 0 {
		ge = uU + 100125
		gf = 1
		goto ap
	}
	uV = m.G1
	cC = m.T0[dw].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if cC == 0 {
		ge = uV + 20997
		gf = 2
		goto ap
	}
	mM = 0
	uW = m.T0[dw].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	uX = Fn736(m, uW, 3)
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
	u1 = m.G11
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
	u4 = Fn578(m, T, m3)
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
	dy = Fn724(m, bh, dx, dx)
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
	vf = m.G9
	if aF == vf {
		goto cd
	}
	vg = m.G10
	if aF == vg {
		goto cd
	}
	vh = m.G5
	if aF != vh {
		goto fk
	}
cd:
	vi = m.G9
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
	cF = Fn737(m, vp+837524, e, aE)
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
	vw = m.G23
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
func Fn4650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	mI = m.G10
	mJ = m.G9
	ev = base.B2i32(l3 == mJ) | (base.B2i32(l3 == mI) | base.B2i32(l3 == mH))
	if ev != 1 {
		goto cB
	}
	mK = m.G9
	ex = base.B2i32(l3 == mK)
cC:
	if ex == 0 {
		goto aM
	}
	ey = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[29])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[30])))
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
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[31])))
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
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mT
	mU = m.G26
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	au = Fn4480(m, mV, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	Fn4460(m, cM)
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
	Fn4474(m, mB+29800, my, mB+858)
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
	mX = m.G10
	mY = m.G9
	eK = base.B2i32(l4 == mY) | (base.B2i32(l4 == mX) | base.B2i32(l4 == mW))
	if eK != 1 {
		goto cI
	}
	mZ = m.G9
	eN = base.B2i32(l4 == mZ)
cJ:
	if eN == 0 {
		goto aP
	}
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eO
	eP = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[29])))
	cN = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[33])))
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
	m6 = m.G23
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
	m7 = Fn4480(m, aV, eY, eZ)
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
	Fn4573(m, au, eG)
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
	mN = m.G18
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
	cL = Fn4498(m, cJ)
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
	np = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[29])))
	cU = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[34])))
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
	nu = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[29])))
	cW = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[35])))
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
	nA = m.G23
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
	c = Fn4480(m, a1, fA, fB)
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
	nE = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[29])))
	c3 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[36])))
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
	fQ = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[37])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[38])))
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
	oR = m.G9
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
	oS = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[29])))
	dy = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[39])))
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
	hw = Fn4616(m, l1, ak)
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
	oX = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[29])))
	dA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[40])))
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
	hD = Fn4616(m, l1, al)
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
	pe = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[29])))
	dE = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[41])))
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
	pj = m.G9
	if J == pj {
		goto a5
	}
	pk = m.G10
	if J == pk {
		goto a5
	}
	pl = m.G5
	if J != pl {
		goto dg
	}
a5:
	pm = m.G9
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
	pn = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[29])))
	dG = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[40])))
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
	ii = Fn4616(m, l1, bo)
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
	ps = m.G9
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
	pt = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[29])))
	dI = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[42])))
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
	pS = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[29])))
	dO = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[43])))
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
	pX = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pX
	pY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[45])))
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
	qY = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[29])))
	ef = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[46])))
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
	Fn4474(m, l8+29800, x, l8+858)
	a = m.M
	Fn4475(m, V, b+56, b+60, b+52)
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
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[47])))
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
	m2 = m.G18
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = m.Env.PyErr_GivenExceptionMatches(m, eR, m3)
	a = m.M
	if m4 == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	eS = Fn4498(m, cN)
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
	m8 = m.G9
	if D == m8 {
		goto bj
	}
	m9 = m.G10
	if D == m9 {
		goto bj
	}
	na = m.G5
	if D != na {
		goto dE
	}
bj:
	nb = m.G9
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
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nd
	ne = m.G26
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	av = Fn4480(m, nf, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	Fn4460(m, cQ)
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
	ng = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[29])))
	cR = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[40])))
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
	fi = Fn4624(m, l1, aX)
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
	Fn4573(m, av, b0)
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
	ni = m.G18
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
	cS = Fn4498(m, cR)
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
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nm
	nn = m.G26
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	aw = Fn4480(m, no, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	Fn4460(m, fl)
	a = m.M
	b1 = 935
	if aw == 0 {
		R = 0
		S = cT
		T = b1
		goto c
	}
	b2 = 0
	Fn4573(m, aw, b2)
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
	nr = m.G18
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
	cV = Fn4498(m, cU)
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
	nw = m.G18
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
	cX = Fn4498(m, cW)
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
	nG = m.G18
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = m.Env.PyErr_GivenExceptionMatches(m, fP, nH)
	a = m.M
	if nI == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	c4 = Fn4498(m, c3)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[50])))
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
	ob = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[29])))
	da = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[30])))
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
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[51])))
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
	ol = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[29])))
	df = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[52])))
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
	oq = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[29])))
	dh = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[51])))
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
	ov = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[45])))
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
	ox = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[29])))
	dk = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[46])))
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
	Fn4476(m, u, s, W, v)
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
	nU = m.G9
	if G == nU {
		goto bE
	}
	nV = m.G10
	if G == nV {
		goto bE
	}
	nW = m.G5
	if G != nW {
		goto ef
	}
bE:
	nX = m.G9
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
	nQ = m.G34
	if c5 == nQ {
		goto y
	}
	nR = m.G12
	if c5 != nR {
		goto eh
	}
	if d == a4 {
		goto M
	}
	goto y
eh:
	nS = m.G14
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
	n6 = m.G9
	if H == n6 {
		goto bG
	}
	n7 = m.G10
	if H == n7 {
		goto bG
	}
	n8 = m.G5
	if H != n8 {
		goto ei
	}
bG:
	n9 = m.G9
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
	n2 = m.G34
	if c7 == n2 {
		goto B
	}
	n3 = m.G12
	if c7 != n3 {
		goto ek
	}
	if d != a5 {
		goto B
	}
	a6 = 0
	goto C
ek:
	n4 = m.G14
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
	od = m.G18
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
	db = Fn4498(m, da)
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
	on = m.G18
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
	dg = Fn4498(m, df)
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
	os = m.G18
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_GivenExceptionMatches(m, gm, ot)
	a = m.M
	if ou != 0 {
		goto ep
	}
	aj = ai
	goto E
bM:
	gn = Fn4498(m, dh)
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
	oz = m.G18
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_GivenExceptionMatches(m, gO, oA)
	a = m.M
	if oB != 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
es:
	Fn4476(m, u, s, W, v)
	a = m.M
	e = X
	f = 951
	goto a
bO:
	dl = Fn4498(m, dk)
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
	oH = m.G21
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
	oN = m.G21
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
	oU = m.G18
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, hu, oV)
	a = m.M
	if oW == 0 {
		goto bQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eF:
	hv = Fn4498(m, dy)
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
	o2 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[29])))
	dB = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[52])))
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
	o7 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[29])))
	dD = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[31])))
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
	pc = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[45])))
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
	oZ = m.G18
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
	hC = Fn4498(m, dA)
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
	o4 = m.G18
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
	dC = Fn4498(m, dB)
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
	o9 = m.G18
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_GivenExceptionMatches(m, hS, pa)
	a = m.M
	if pb == 0 {
		goto bS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eR:
	hT = Fn4498(m, dD)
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
	pg = m.G18
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = m.Env.PyErr_GivenExceptionMatches(m, h6, ph)
	a = m.M
	if pi == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eS:
	dF = Fn4498(m, dE)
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
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[54])))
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
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[55])))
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
	pp = m.G18
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_GivenExceptionMatches(m, ig, pq)
	a = m.M
	if pr == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e2:
	dH = Fn4498(m, dG)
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
	py = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[29])))
	dK = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[30])))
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
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[43])))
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
	pF = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[29])))
	dM = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[30])))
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
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[42])))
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
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[42])))
	aC = Fn4477(m, pN)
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
	pv = m.G18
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
	dJ = Fn4498(m, dI)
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
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[43])))
	bu = Fn4477(m, pP)
	a = m.M
	if bu == 0 {
		ln = iL
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	iM = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pQ
	pR = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	bv = m.Env.PyObject_VectorcallMethod(m, pR, b+32, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	Fn4460(m, c)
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
	pH = m.G18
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
	pA = m.G18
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
	dL = Fn4498(m, dK)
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
	dN = Fn4498(m, dM)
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
	pU = m.G18
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = m.Env.PyErr_GivenExceptionMatches(m, iV, pV)
	a = m.M
	if pW == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fe:
	iW = Fn4498(m, dO)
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
	Fn4475(m, bN, b+28, b+24, b+20)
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
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[55])))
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
	p7 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[29])))
	dU = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[46])))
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
	p9 = m.G18
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	qb = m.Env.PyErr_GivenExceptionMatches(m, ju, qa)
	a = m.M
	if qb == 0 {
		goto cd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fv:
	jv = Fn4498(m, dU)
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
	qh = m.G21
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
	qn = m.G21
	if aH == qn {
		bC = cc
		goto u
	}
	goto t
ft:
	jS = m.G1
	Fn4474(m, jS+29800, 966, jS+858)
	a = m.M
	Fn4475(m, am, b+56, b+60, b+52)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jT {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = jT + 1
fI:
	qr = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[56])))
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
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[57])))
	qx = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	qy = m.G14
	if qx == qy {
		O = cg
		goto fM
	}
	jX = Fn4571(m, cg, qw)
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
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[57])))
	qB = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	qC = m.G14
	if qB == qC {
		aa = ch
		goto fN
	}
	j0 = Fn4571(m, ch, qA)
	a = m.M
	if j0 == 0 {
		goto cg
	}
	aa = j0
fN:
	j1 = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qD
	qE = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[59])))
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
	ci = Fn4572(m, b+32, 4, qF+qG+39, j3<<(uint(j4)%32)>>(uint(j5)%32)+int32(uint32(j3)>>(uint(j6)%32))&j7|(j2<<(uint(j4)%32)>>(uint(j5)%32)+int32(uint32(j2)>>(uint(j6)%32))&j7))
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
	qH = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[29])))
	d6 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[46])))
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
	kg = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[60])))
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
	qJ = m.G18
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = m.Env.PyErr_GivenExceptionMatches(m, ke, qK)
	a = m.M
	if qL == 0 {
		goto ch
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fS:
	kf = Fn4498(m, d6)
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
	qR = m.G23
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
	bG = Fn4480(m, bF, kn, km)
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
	Fn4573(m, bG, qS)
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
	q0 = m.G18
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = m.Env.PyErr_GivenExceptionMatches(m, lF, q1)
	a = m.M
	if q2 != 0 {
		goto f0
	}
	ae = 976
	goto A
cx:
	lG = Fn4498(m, ef)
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
	q8 = m.G21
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
	re = m.G21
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
func Fn7700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, dv, b, aJ, ai, be, aK, bf, aL, bg, aM, bh, aN, bi, aO, bj int32
	var dw, dx, aP, bk, aQ, bl, aR, bm, aS, bn, aT, bo, aj, dy, dz, dA int32
	var dB, dC, bp, aU, bq, aV, dD, br, bs, aW, E, F, dE, dF, dG, dH int32
	var bt, aX, aY, aZ, a0, bu, ak, bv, dI, bw, bx, G, dJ, dK, by, bz int32
	var bA, bB, bC, bD, c, bE, bF, bG, q, bH, bI, al, bJ, bK, bL, Q int32
	var bM, a1, a2, a3, dL, dM, dN, dO, bN, dP, r, a4, bO, dQ, dR, bP int32
	var e, H, R, a5, bQ, bR, bS, dS, dT, dU, dV, dW, dX, dY, dZ, bT int32
	var bU, d0, I, s, S, bV, bW, d, T, bX, t, bY, U, bZ, b0, b1 int32
	var J, f, b2, b3, b4, b5, K, d1, d2, b6, b7, u, b8, b9, ca, L int32
	var a6, cb, cc, cd, ce, cf, am, cg, d3, ch, ci, g, d4, d5, cj, ck int32
	var cl, cm, h, cn, co, d6, V, d7, d8, d9, ea, eb, W, cp, cq, a7 int32
	var ec, ed, N, cr, cs, X, an, ct, a8, cu, cv, cw, ee, ef, O, a9 int32
	var cx, cy, cz, eg, eh, ei, ej, ek, el, em, en, cA, cB, eo, P, v int32
	var cC, w, cD, cE, cF, cG, Y, ep, eq, er, es, ba, ao, cH, cI, cJ int32
	var cK, cL, x, y, cM, cN, cO, cP, cQ, cR, i, j, k, l, n, o int32
	var ap, cS, cT, aq, ar, as, at, au, av, cU, cV, z, Z, aa, ab, aw int32
	var cW, cX, cY, bb, ac, ad, ae, af, cZ, c0, A, B, C, c1, c2, p int32
	var D, c3, c4, ax, c5, c6, ay, c7, c8, az, c9, da, aA, db, dc, aB int32
	var dd, de, ag, aC, et, eu, ev, aD, df, dg, aE, dh, di, aF, dj, dk int32
	var aG, dl, dm, aH, dn, do, dp, ah int32
	var dq, ew, ex, ey, bc, ez, eA, dr, ds, aI, eB, eC, dt, du int64
	var eD, eE float64
	_, _, _, _ = dA, dJ, d4, ev
	bd = 0
	dq = 0
	dv = m.G0
	b = dv - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dq
	aJ = m.G1
	ew = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ey
	if l3 == bd {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto f
	}
	if ai == 0 {
		goto z
	}
	be = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 6503
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 20997
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, aj+99579, b)
	a = m.M
g:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aE == 0 {
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dh {
		goto m
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = di
	if di != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF == 0 {
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dj {
		goto n
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dk
	if dk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
n:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aG == 0 {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dl {
		goto o
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dm
	if dm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
o:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aH == 0 {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dn {
		goto p
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = do
	if do != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
p:
	dp = m.G1
	Fn7374(m, dp+6470, 612, dp+1651)
	a = m.M
	ah = 0
h:
	m.G0 = b + 128
	return ah
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aD == 0 {
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < df {
		goto g
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dg
	if dg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 6503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 20997
	et = m.G15
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, aC+99579, b+32)
	a = m.M
	goto f
ac:
	ag = F + 2
	goto c
ad:
	ag = F + 3
	goto c
i:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bu = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[64])))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[65])))
	if bv < 1 {
		goto E
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if dI != 24 {
		goto E
	}
	bw = m.G1
	bx = bv + -1
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[65]))) = bx
	G = *(*int32)(unsafe.Add(a, uint32(bw+897476+bx<<2)+2872))
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(G))) = bc
	dJ = m.Env.PyObject_Init(m, G, ak)
	a = m.M
	m.Env.PyObject_GC_Track(m, G)
	a = m.M
	c = G
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	bE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bE + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aY
	bF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	bG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bG + 1
ah:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bH + 1
ai:
	bI = 636
	al = 0
	bJ = m.Env.PyObject_Size(m, q)
	a = m.M
	if bJ == -1 {
		a1 = c
		a2 = al
		a3 = bI
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bL
	if bL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	Q = m.Env.PyLong_FromSsize_t(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	if Q != 0 {
		goto aj
	}
	bM = m.G1
	Fn7374(m, bM+6470, 636, bM+1651)
	a = m.M
	p = 0
	D = c
j:
	c3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c3 {
		goto G
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c4
	if c4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ax == 0 {
		goto r
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c5 {
		goto r
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c6
	if c6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ay == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c7 {
		goto s
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c8
	if c8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = da
	if da != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < db {
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dc
	if dc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == 0 {
		ah = p
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dd {
		ah = p
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = de
	if de != 0 {
		ah = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ah = p
	goto h
H:
	bp = (1 - l2) & 3
	if bp == 0 {
		aW = l2
		goto ak
	}
	aU = b + 96 + l2<<2
	bq = bp
	aV = l2
al:
	dD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if dD == 0 {
		ag = aV
		goto c
	}
	br = aV + 1
	bs = bq + -1
	if bs != 0 {
		aU = aU + 4
		bq = bs
		aV = br
		goto al
	}
	aW = br
ak:
	if uint32(l2+-2) < 3 {
		goto i
	}
	E = b + 96 + aW<<2
	F = aW
am:
	dE = *(*int32)(unsafe.Add(a, uint32(E)))
	if dE == 0 {
		ag = F
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if dF != 0 {
		goto an
	}
	ag = F + 1
	goto c
Z:
	dB = m.G1
	dC = Fn7584(m, l3, be, b+64, b+96, l2, ai, dB+6503)
	a = m.M
	if dC < 0 {
		goto f
	}
	goto H
z:
	if l2 != 5 {
		goto ab
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bk {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bk + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bl {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bl + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bm {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bm + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bn {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bn + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bo {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bo + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	goto i
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bj {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bj + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	dw = m.G1
	dx = Fn7584(m, l3, be, b+64, b+96, l2, ai, dw+6503)
	a = m.M
	if dx < 0 {
		goto f
	}
	if 4 < uint32(l2) {
		goto i
	}
	goto H
B:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bi {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bi + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	goto A
C:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bh {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bh + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	goto B
D:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bg + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	goto C
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bf + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	goto D
an:
	dG = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if dG == 0 {
		goto ac
	}
	dH = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if dH == 0 {
		goto ad
	}
	bt = F + 4
	if bt != 5 {
		E = E + 16
		F = bt
		goto am
	}
	goto i
k:
	if C == 0 {
		p = A
		D = B
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c1 {
		p = A
		D = B
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c2
	if c2 != 0 {
		p = A
		D = B
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = A
	D = B
	goto j
v:
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		A = ac
		B = ae
		C = af
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0
	if c0 != 0 {
		A = ac
		B = ae
		C = af
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	A = ac
	B = ae
	C = af
	goto k
l:
	if z == 0 {
		goto w
	}
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cW {
		goto w
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cX
	if cX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	cY = m.G1
	Fn7374(m, cY+6470, aw, cY+1651)
	a = m.M
	bb = 0
	if Z == bb {
		A = bb
		B = aa
		C = ab
		goto k
	}
	ac = bb
	ad = Z
	ae = aa
	af = ab
	goto v
I:
	cU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cU {
		z = ar
		Z = as
		aa = at
		ab = au
		aw = av
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cV
	if cV != 0 {
		z = ar
		Z = as
		aa = at
		ab = au
		aw = av
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	z = ar
	Z = as
	aa = at
	ab = au
	aw = av
	goto l
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap == 0 {
		goto x
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto x
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
x:
	if i == 0 {
		z = j
		Z = k
		aa = l
		ab = n
		aw = o
		goto l
	}
	aq = i
	ar = j
	as = k
	at = l
	au = n
	av = o
	goto I
J:
	cR = 0
	i = cN
	j = cR
	k = cR
	l = cO
	n = cP
	o = cQ
	goto a
aj:
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dM = m.G12
	if dL != dM {
		goto ay
	}
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[66])))
	e = Q
	H = dO
	R = Q + 4
az:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5&1 == 0 {
		goto aA
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	d = e
	T = H
	bX = R
aC:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bY + 1
aD:
	U = 637
	bZ = m.Env.PyObject_Size(m, t)
	a = m.M
	if bZ != -1 {
		goto aE
	}
	i = t
	j = 0
	k = d
	l = c
	n = al
	o = U
	goto a
q:
	cN = 0
	cO = a1
	cP = a2
	cQ = a3
	goto J
E:
	dK = *(*int32)(unsafe.Add(a, uint32(ak)+152))
	by = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, ak, 0)
	a = m.M
	if by != 0 {
		c = by
		goto ae
	}
	bz = 612
	bA = 0
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		a1 = bB
		a2 = bA
		a3 = bz
		goto q
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	a1 = bD
	a2 = bA
	a3 = bz
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	if s != 0 {
		d = I
		T = s
		bX = S
		goto aC
	}
	bV = m.G1
	Fn7374(m, bV+6470, 637, bV+1651)
	a = m.M
	bW = 0
	ac = bW
	ad = I
	ae = c
	af = bW
	goto v
aF:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bR != 0 {
		goto aG
	}
	bU = bT
aH:
	d0 = m.Env.PyLong_FromLong(m, bU+49)
	a = m.M
	I = e
	s = d0
	S = R
	goto d
aI:
	dX = m.G34
	if bO != dX {
		goto aJ
	}
	eD = *(*float64)(unsafe.Add(a, uint32(r)+8))
	dY = m.Env.PyFloat_FromDouble(m, base.F64_add(eD, float64(49)))
	a = m.M
	I = r
	s = dY
	S = a4
	goto d
ay:
	bN = 0
	dP = Fn7701(m, b+124)
	a = m.M
	if !(bN <= dP) {
		cN = bN
		cO = c
		cP = 0
		cQ = bI
		goto J
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a4 = r + 4
	bO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dQ = m.G12
	dR = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[66])))
	if bO != dQ {
		goto aI
	}
	e = r
	H = bP
	R = a4
	goto az
aA:
	bR = a5 & 2
	bS = int32(uint32(a5) >> 3)
	if bS == 1 {
		goto aF
	}
	if bS != 2 {
		goto aK
	}
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eA = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	dr = ez<<30 | eA
	if bR != 0 {
		goto aL
	}
	ds = dr
aM:
	dS = m.Env.PyLong_FromLongLong(m, ds+49)
	a = m.M
	I = e
	s = dS
	S = R
	goto d
aK:
	dT = m.G12
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+48))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, H, e)
	a = m.M
	I = e
	s = dW
	S = R
	goto d
aL:
	ds = 0 - dr
	goto aM
aJ:
	dZ = m.Env.PyNumber_Add(m, bP, r)
	a = m.M
	I = r
	s = dZ
	S = a4
	goto d
aG:
	bU = 0 - bT
	goto aH
aE:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	J = m.Env.PyLong_FromSsize_t(m, bZ)
	a = m.M
	if J == 0 {
		x = al
		y = U
		goto b
	}
	f = Fn7702(m, T, J)
	a = m.M
	if f != 0 {
		goto aN
	}
	i = J
	j = 0
	k = d
	l = c
	n = al
	o = U
	goto a
b:
	cM = 0
	i = cM
	j = cM
	k = d
	l = c
	n = x
	o = y
	goto a
aN:
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		goto L
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	if b3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b4 {
		goto M
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b5
	if b5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d2 = m.G14
	if d1 != d2 {
		goto aO
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b6 {
		u = K
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b6 + 1
	u = K
N:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if b8 == -1 {
		cJ = u
		cK = f
		cL = U
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	L = m.Env.PyLong_FromSsize_t(m, b8)
	a = m.M
	if L == 0 {
		goto Q
	}
	a6 = Fn7702(m, f, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	if a6 != 0 {
		goto aP
	}
	aq = L
	ar = f
	as = d
	at = c
	au = 0
	av = 637
	goto I
O:
	i = cJ
	j = cK
	k = d
	l = c
	n = 0
	o = cL
	goto a
Q:
	cI = 0
	i = cI
	j = f
	k = d
	l = c
	n = cI
	o = U
	goto a
aO:
	b7 = m.Env.PyObject_Str(m, K)
	a = m.M
	if b7 == 0 {
		goto Q
	}
	u = b7
	goto N
aP:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto R
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	cd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cf = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[67])))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[68])))
	if cg < 1 {
		goto T
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if d3 != 36 {
		goto T
	}
	ch = m.G1
	ci = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[68]))) = ci
	g = *(*int32)(unsafe.Add(a, uint32(ch+897476+ci<<2)+2908))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(g))) = aI
	d4 = m.Env.PyObject_Init(m, g, am)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	h = g
aQ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a0
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < co {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = co + 1
aS:
	d6 = m.G2
	V = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[69])))
	d8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[70])))
	d9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[71])))
	ea = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[72])))
	eb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[73])))
	W = Fn7611(m, d7, d6+4077, d8, h, d9, ea, eb)
	a = m.M
	if W == 0 {
		X = h
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	N = Fn7365(m, ed, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
V:
	if N == 0 {
		x = a7
		y = 638
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bX)))
	ee = m.G12
	ef = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[75])))
	if cw != ee {
		goto aT
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9&1 == 0 {
		goto aU
	}
	cx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cx {
		v = O
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cx + 1
	v = O
W:
	cC = 0
	w = Fn7665(m, N, v, cC)
	a = m.M
	if w != 0 {
		goto aV
	}
	cJ = cC
	cK = v
	cL = 642
	goto O
y:
	an = 640
	ct = m.G1
	Fn7374(m, ct+23528, an, ct+1651)
	a = m.M
	a8 = 0
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cu {
		x = a8
		y = an
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cv
	if cv != 0 {
		x = a8
		y = an
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	x = a8
	y = an
	goto b
T:
	d5 = *(*int32)(unsafe.Add(a, uint32(am)+152))
	cj = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, am, 0)
	a = m.M
	if cj != 0 {
		h = cj
		goto aQ
	}
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		X = ck
		goto y
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	X = cm
	goto y
e:
	if P != 0 {
		v = P
		goto W
	}
	x = a7
	y = 643
	goto b
aW:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cy != 0 {
		goto aX
	}
	cB = cA
aY:
	eo = m.Env.PyLong_FromLong(m, cB+4)
	a = m.M
	P = eo
	goto e
aT:
	el = m.G34
	if cw != el {
		goto aZ
	}
	eE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	em = m.Env.PyFloat_FromDouble(m, base.F64_add(eE, float64(4)))
	a = m.M
	P = em
	goto e
aU:
	cy = a9 & 2
	cz = int32(uint32(a9) >> 3)
	if cz == 1 {
		goto aW
	}
	if cz != 2 {
		goto a0
	}
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	eC = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	dt = eB<<30 | eC
	if cy != 0 {
		goto a1
	}
	du = dt
a2:
	eg = m.Env.PyLong_FromLongLong(m, du+4)
	a = m.M
	P = eg
	goto e
a0:
	eh = m.G12
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+48))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, O, d)
	a = m.M
	P = ek
	goto e
a1:
	du = 0 - dt
	goto a2
aZ:
	en = m.Env.PyNumber_Add(m, O, d)
	a = m.M
	P = en
	goto e
aX:
	cB = 0 - cA
	goto aY
aV:
	cD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cD {
		goto X
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cE
	if cE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto Y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	Y = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[76])))
	eq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[73])))
	er = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[77])))
	es = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[78])))
	ba = Fn7364(m, Y+769128, 0, ep, c, eq, er, es)
	a = m.M
	if ba == 0 {
		x = w
		y = 647
		goto b
	}
	ao = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ao == 0 {
		i = ba
		j = 0
		k = d
		l = c
		n = w
		o = 646
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cH {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cH + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = w
	ac = ao
	ad = d
	ae = c
	af = w
	goto v
}
func Fn9814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, lA, b, c, lB, lC, cD, eb, lD, lE, lF, lG, aH, lH, ap, lI int32
	var cE, lJ, lK, lL, lM, ec, ed, lN, lO, ee, ef, lP, lQ, lR, eg, lS int32
	var lT, eh, ei, lU, lV, lW, lX, ej, z, lY, lZ, l3, l4, l5, cF, ek int32
	var el, em, en, eo, l6, ep, cG, l7, eq, l8, l9, p, er, ma, mb, es int32
	var et, eu, ev, bs, mc, ew, md, bt, bu, bv, cH, ex, bw, bx, by, ey int32
	var ez, eA, me, eB, cI, mf, eC, mg, mh, n, bz, eD, mi, mj, eE, eF int32
	var eG, bA, mk, eH, ml, cJ, bB, bC, bD, eI, bE, J, aI, eJ, aq, X int32
	var mm, mn, eK, mo, cK, eL, cL, eM, eN, cM, cN, eO, aJ, eP, mp, mq int32
	var mr, cO, cP, eQ, eR, aK, ms, mt, mu, mv, eS, eT, eU, mw, eV, cQ int32
	var mx, eW, my, mz, q, cR, eX, eY, mA, mB, eZ, e0, e1, e2, cS, mC int32
	var e3, mD, cT, bF, bG, e4, bH, aL, A, K, mE, mF, e5, mG, cU, e6 int32
	var cV, e7, cW, e8, cX, cY, e9, mH, mI, mJ, fa, fb, fc, bI, bJ, fd int32
	var fe, cZ, ff, mK, c0, mL, aM, fg, fh, mM, mN, mO, fi, B, mP, mQ int32
	var bK, c1, fj, fk, fl, fm, fn, aN, fo, fp, mR, mS, bL, fq, fr, fs int32
	var ft, bM, fu, fv, mT, fw, c2, mU, fx, mV, mW, ar, fy, fz, fA, fB int32
	var c3, fC, fD, fE, fF, bN, fG, fH, fI, mX, c4, mY, aO, fJ, fK, mZ int32
	var m0, m1, fL, C, m2, fM, m3, fN, m4, m5, as, fO, fP, m6, fQ, fR int32
	var fS, m7, c5, m8, aP, fT, fU, m9, na, nb, fV, D, nc, fW, nd, fX int32
	var ne, nf, E, fY, fZ, ng, nh, c6, c7, f0, f1, f2, f3, aQ, f4, at int32
	var f5, ni, v, f6, f7, f8, f9, nj, nk, nl, nm, ga, gb, gc, gd, ge int32
	var gf, c8, gg, gh, gi, gj, nn, gk, c9, no, gl, np, nq, r, gm, nr int32
	var ns, gn, gp, gq, gr, da, db, gs, nt, gt, nu, bO, dc, bP, gu, bQ int32
	var aR, o, L, nv, nw, gv, nx, dd, gw, de, gx, gy, df, dg, dh, gz int32
	var ny, nz, nA, gA, gB, nB, gC, nC, gD, nD, nE, nF, di, bR, au, gE int32
	var gF, gG, gH, dj, gI, gJ, nG, nH, nI, nJ, N, nK, nL, nM, nN, gK int32
	var nO, av, gL, gM, gN, gO, dk, gP, gQ, nP, nQ, nR, nS, nT, nU, nV int32
	var O, gR, dl, gS, gT, gU, gV, nW, dm, nX, aS, gW, gX, nY, nZ, n0 int32
	var gY, dn, Y, n1, gZ, n2, g0, n3, n4, w, g1, g2, g3, n5, n6, aw int32
	var aT, g4, g5, do, g6, g7, P, Z, bS, bT, n7, n8, g8, g9, ha, hb int32
	var F, n9, oa, ob, oc, hc, hd, he, hf, hg, hh, od, dp, aa, oe, hi int32
	var dq, hj, dr, hk, of, hl, hm, hn, og, ds, oh, aU, ho, hp, oi, oj int32
	var ok, hq, G, ol, om, bU, dt, hr, hs, ht, hu, aV, hv, hw, hx, on int32
	var oo, bV, hy, hz, hA, hB, hC, bW, hD, hE, hF, hG, op, du, oq, aW int32
	var hH, hI, or, os, ot, hJ, dv, bX, hK, hL, dw, bY, hM, hN, hO, hP int32
	var ou, bZ, ab, Q, ov, hQ, ow, ox, oy, oz, oA, dx, hR, dy, hS, oB int32
	var hT, dz, hU, oC, oD, dA, dB, aX, oE, ax, oF, dC, oG, oH, oI, oJ int32
	var aY, oK, oL, oM, oN, hV, hW, hX, hY, hZ, oO, dD, oP, aZ, h0, h1 int32
	var oQ, oR, oS, dE, R, oT, oU, b0, b1, h2, h3, h4, h5, h6, ay, h7 int32
	var h8, oV, a0, h9, ia, dF, ib, ic, id, ie, ig, oW, dG, oX, a1, ih int32
	var ii, oY, oZ, o0, ij, dH, ac, o1, ik, o2, il, o3, o4, az, im, in int32
	var o5, io, ip, iq, o6, dI, o7, a2, ir, is, o8, o9, pa, dJ, s, dK int32
	var it, pb, iu, pc, dL, iv, pd, pe, iw, a3, ix, b2, iy, pf, pg, iz int32
	var iA, ad, ph, iB, pi, iC, pj, pk, b3, iD, iE, iF, t, pl, iG, pm int32
	var pn, a4, iH, b4, iI, po, pp, iJ, iK, iL, H, pq, pr, ps, pt, pu int32
	var dM, iM, iN, iO, iP, pv, pw, px, py, b5, a5, pz, pA, pB, pC, iQ int32
	var iR, iS, iT, pD, dN, pE, a6, iU, iV, pF, pG, pH, iW, I, pI, pJ int32
	var dO, dP, iX, iY, iZ, i0, a7, aA, i1, i2, pK, b6, i3, i4, i5, i6 int32
	var i7, i8, i9, u, dQ, ja, pL, jb, pM, dR, jc, pN, pO, jd, a8, je int32
	var b7, jf, pP, pQ, jg, jh, b8, ji, jj, jk, b9, jl, jm, jn, ca, jo int32
	var jp, jq, cb, pR, jr, cc, cd, js, jt, ju, jv, jw, jx, S, pS, pT int32
	var ce, dS, jy, jz, jA, jB, a9, ae, jC, jD, pU, pV, T, jE, pW, jF int32
	var jG, jH, jI, jJ, jK, dT, jL, cf, jM, jN, jO, cg, dU, jP, pX, jQ int32
	var jR, af, pY, pZ, jS, jT, jU, jV, ag, jW, p0, ba, p1, p2, p3, p4 int32
	var p5, aB, jX, jY, p6, p7, bb, jZ, j0, j1, j2, j3, j4, j5, j6, ch int32
	var j7, j8, j9, ci, ka, kb, kc, cj, kd, ke, kf, kg, j, bc, ah, dV int32
	var p8, p9, kh, qa, dW, ki, dX, kj, kk, dY, dZ, d0, ck, kl, cl, km int32
	var kn, bd, qb, qc, qd, qe, ko, qf, qg, qh, kp, kq, kr, ks, qi, d1 int32
	var qj, be, kt, ku, qk, ql, qm, d2, U, qn, qo, aC, aD, kv, kw, d3 int32
	var kx, ky, V, ai, cm, cn, qp, bf, kz, kA, kB, kC, kD, kE, qq, qr int32
	var kF, qs, d4, qt, bg, kG, kH, qu, qv, qw, kI, d5, aj, qx, kJ, qy int32
	var kK, qz, qA, ak, kL, kM, qB, kN, kO, qC, qD, kP, qE, co, kQ, kR int32
	var qF, d6, kS, qG, kT, cp, kU, kV, kW, kX, d7, al, qH, qI, qJ, bh int32
	var kY, kZ, cq, k0, k1, cr, k2, k3, k4, cs, qK, ct, cu, k5, k6, k7 int32
	var k8, k9, la, bi, lb, lc, cv, ld, le, cw, lf, lg, d8, lh, li, qL int32
	var cx, k, l, qM, qN, qO, d, e, qP, lj, lk, qQ, ll, d9, lm, ln int32
	var bj, bk, bl, lo, lp, aE, aF, bm, bn, bo, bp, bq, lq, lr, g, h int32
	var f, i, cy, ls, lt, W, am, x, an, cz, lu, lv, cA, lw, lx, qR int32
	var ly, ao, aG, br, qS, cB, cC int32
	var lz, qT, ea int64
	_ = pY
	y = 0
	lA = m.G0
	b = lA - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch lB {
	case 0:
		goto b2
	case 1:
		goto b3
	case 2:
		goto b4
	case 3:
		goto b5
	case 4:
		goto b6
	case 5:
		goto b7
	default:
		cB = b
		cC = y
	}
x:
	m.G0 = cB + 48
	return cC
j:
	qS = *(*int32)(unsafe.Add(a, uint32(br)+44))
	cB = br
	cC = qS
	goto x
h:
	*(*int32)(unsafe.Add(a, uint32(ao)+56)) = -1
	Fn9724(m, ao)
	a = m.M
	br = aG
	goto j
e:
	cz = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if cz == 0 {
		goto y
	}
	lu = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lu {
		goto y
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lv
	if lv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
y:
	cA = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if cA == 0 {
		goto z
	}
	lw = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < lw {
		goto z
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = lx
	if lx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
z:
	qR = *(*int32)(unsafe.Add(a, uint32(am)+88))
	if qR == 0 {
		ao = W
		aG = x
		goto h
	}
	ly = m.G1
	Fn9829(m)
	a = m.M
	Fn9711(m, ly+17643, an, ly+1923)
	a = m.M
	ao = W
	aG = x
	goto h
b:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if cy == 0 {
		W = g
		am = h
		x = f
		an = i
		goto e
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ls {
		W = g
		am = h
		x = f
		an = i
		goto e
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lt
	if lt != 0 {
		W = g
		am = h
		x = f
		an = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	W = g
	am = h
	x = f
	an = i
	goto e
A:
	lq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lq {
		g = bm
		h = bn
		f = bo
		i = bq
		goto b
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = lr
	if lr != 0 {
		g = bm
		h = bn
		f = bo
		i = bq
		goto b
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	g = bm
	h = bn
	f = bo
	i = bq
	goto b
i:
	if aE == 0 {
		g = l0
		h = l1
		f = b
		i = aF
		goto b
	}
	bm = l0
	bn = l1
	bo = b
	bp = aE
	bq = aF
	goto A
aw:
	if bj == 0 {
		aE = bk
		aF = bl
		goto i
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lo {
		aE = bk
		aF = bl
		goto i
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lp
	if lp != 0 {
		aE = bk
		aF = bl
		goto i
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aE = bk
	aF = bl
	goto i
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d9
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ln
	bj = d9
	bk = ln
	bl = 181
	goto aw
ay:
	d9 = 0
	lm = ll
	goto ax
B:
	ll = 0
	goto ay
k:
	lj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < lk {
		ao = l0
		aG = b
		goto h
	}
	qQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(qQ))) = lk + 1
	ao = l0
	aG = b
	goto h
a:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bj = qP
	bk = d
	bl = e
	goto aw
az:
	d = 0
	e = 200
	goto a
c:
	qM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	qN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9828(m, l1, qM, qN, qO)
	a = m.M
	d = k
	e = l
	goto a
l:
	k = cx
	l = 211
	goto c
d:
	lh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < li {
		ao = l0
		aG = b
		goto h
	}
	qL = m.G5
	*(*int32)(unsafe.Add(a, uint32(qL))) = li + 1
	ao = l0
	aG = b
	goto h
C:
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	goto d
aA:
	if bi == 0 {
		goto D
	}
	lb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lb {
		goto D
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lc
	if lc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
D:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cv == 0 {
		goto E
	}
	ld = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ld {
		goto E
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = le
	if le != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
E:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cw == 0 {
		goto d
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lf {
		goto d
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lg
	if lg != 0 {
		goto d
	}
	d8 = cw
	goto C
aB:
	if bh == 0 {
		goto F
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kY {
		goto F
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kZ
	if kZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
F:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cq == 0 {
		goto G
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < k0 {
		goto G
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = k1
	if k1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
G:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cr == 0 {
		goto H
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k2 {
		goto H
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = k3
	if k3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
H:
	k4 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cs = *(*int32)(unsafe.Add(a, uint32(k4)))
	qK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(k4))) = qK
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cs == 0 {
		goto I
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < k5 {
		goto I
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = k6
	if k6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
I:
	if cu == 0 {
		goto J
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < k7 {
		goto J
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = k8
	if k8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
J:
	if ct == 0 {
		goto d
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < k9 {
		goto d
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = la
	if la == 0 {
		d8 = ct
		goto C
	}
	goto d
f:
	qH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9828(m, l1, qH, qI, qJ)
	a = m.M
	d = 0
	e = al
	goto a
b8:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d7
	bm = l0
	bn = l1
	bo = b
	bp = C
	bq = 181
	goto A
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	W = l0
	am = l1
	x = b
	an = 181
	goto e
aC:
	ah = kf
	dV = kg
aD:
	switch dV {
	case 0:
		goto ca
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	dV = 0
	goto aD
cb:
	me = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[79])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mf = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if eC == 0 {
		goto cc
	}
	mg = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, cI, eB)
	a = m.M
	n = mg
cd:
	bz = 180
	if n != 0 {
		goto ce
	}
	d = 0
	e = bz
	goto a
aE:
	kf = ey
	kg = 0
	j = ez
	bc = eA
	goto aC
m:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eo
	l6 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[79])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l7 = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if eq == eo {
		goto cf
	}
	l8 = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, cG, ep)
	a = m.M
	p = l8
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if p != 0 {
		goto ch
	}
	g = l0
	h = l1
	f = b
	i = 170
	goto b
aF:
	if en == 0 {
		goto cb
	}
	goto m
n:
	ej = 166
	z = m.Env.PyObject_RichCompare(m, ap, aH, int32(2))
	a = m.M
	if z != 0 {
		goto ci
	}
	d = 0
	e = ej
	goto a
cj:
	d = ec
	e = 175
	goto a
b7:
	lT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eh
	lU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	lV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	lz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = lz
	lW = *(*int32)(unsafe.Add(a, uint32(c)+76))
	lX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = lz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lT
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lU
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lW
	if l2 != 0 {
		bh = ei
		goto aB
	}
	al = 227
	goto f
b6:
	lR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lR
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lS
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eg
	if l2 != 0 {
		bi = eg
		goto aA
	}
	al = 229
	goto f
b5:
	if l2 != 0 {
		goto k
	}
	d = 0
	e = 189
	goto a
b4:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ef
	if l2 == ef {
		goto ck
	}
	lP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ey = lQ
	ez = ee
	eA = lP
	goto aE
b3:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ed
	if l2 == ed {
		goto cj
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kf = lO
	kg = 1
	j = ec
	bc = lN
	goto aC
b2:
	lC = m.G5
	if l2 == lC {
		goto cl
	}
	cD = 0
	eb = 108
	if l2 == cD {
		d = cD
		e = eb
		goto a
	}
	lD = m.G1
	lE = m.G15
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	m.Env.PyErr_SetString(m, lF, lD+25810)
	a = m.M
	d = cD
	e = eb
	goto a
cl:
	lG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[80])))
	lH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aH != lH {
		goto cm
	}
	lI = m.G5
	if ap != lI {
		goto n
	}
	goto m
cm:
	cE = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	lJ = m.G34
	if cE == lJ {
		goto n
	}
	lK = m.G12
	if cE != lK {
		goto cn
	}
	if ap == aH {
		goto m
	}
	goto n
cn:
	lL = m.G14
	if cE != lL {
		goto n
	}
	if ap == aH {
		goto m
	}
	lM = m.Env.PyUnicode_Equal(m, ap, aH)
	a = m.M
	en = base.B2i32(lM != 0)
	goto aF
ck:
	d = ee
	e = 178
	goto a
ci:
	lY = m.G9
	if z == lY {
		goto aG
	}
	lZ = m.G10
	if z == lZ {
		goto aG
	}
	l3 = m.G5
	if z != l3 {
		goto co
	}
aG:
	l4 = m.G9
	cF = base.B2i32(z == l4)
cp:
	ek = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ek {
		goto aH
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = el
	if el != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aH:
	em = 0
	if cF < em {
		d = em
		e = ej
		goto a
	}
	en = cF
	goto aF
co:
	l5 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	cF = l5
	goto cp
cf:
	l9 = m.Env.PyObject_GetAttr(m, cG, ep)
	a = m.M
	p = l9
	goto cg
ch:
	er = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ma = m.G31
	if er == ma {
		goto cq
	}
	mb = m.G32
	if er != mb {
		goto cr
	}
cq:
	es = *(*int32)(unsafe.Add(a, uint32(p)))
	if es <= 1073741823 {
		goto cs
	}
	bw = 0
	bx = p
	by = 0
K:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ey = bw
	ez = bx
	eA = by
	goto aE
aI:
	if 1073741823 < cH {
		bw = bt
		bx = bu
		by = bv
		goto K
	}
	ex = cH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	if ex != 0 {
		bw = bt
		bx = bu
		by = bv
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bw = bt
	bx = bu
	by = bv
	goto K
cr:
	ev = 170
	bs = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bs != 0 {
		goto ct
	}
	d = 0
	e = ev
	goto a
cs:
	et = es + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = et
	eu = 0
	bt = eu
	bu = p
	bv = eu
	cH = et
	goto aI
ct:
	mc = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(mc)+112))
	if ew == 0 {
		d = bs
		e = ev
		goto a
	}
	md = *(*int32)(unsafe.Add(a, uint32(p)))
	bt = -1
	bu = bs
	bv = ew
	cH = md
	goto aI
cc:
	mh = m.Env.PyObject_GetAttr(m, cI, eB)
	a = m.M
	n = mh
	goto cd
ce:
	eD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mi = m.G31
	if eD == mi {
		goto cu
	}
	mj = m.G32
	if eD != mj {
		goto cv
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	eE = *(*int32)(unsafe.Add(a, uint32(n)))
	if eE <= 1073741823 {
		goto cw
	}
	bE = 0
	J = n
	aI = 0
L:
	eJ = 4
	aq = b + eJ
	X = bE
cx:
	if aI != 0 {
		goto cy
	}
	mm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mn = m.G31
	eK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if mm != mn {
		goto cz
	}
	if eK <= X {
		goto aJ
	}
	mo = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(mo+X<<2)))
	eL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if eL < 1073741824 {
		eN = eL
		cM = cK
		goto aK
	}
	cN = cK
aL:
	fE = cN
	fF = X + 1
cA:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fE
	if bN == 0 {
		goto M
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fG {
		goto M
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fH
	if fH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
M:
	fI = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[81])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[82])))
	mY = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, mX, c4, mY)
	a = m.M
	if aO == 0 {
		goto cB
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fJ {
		C = aO
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fJ + 1
	C = aO
aM:
	m2 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[83])))
	m3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if fN == 0 {
		goto cC
	}
	m4 = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, C, fM)
	a = m.M
	as = m4
cD:
	if as == 0 {
		goto b8
	}
	fO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fO {
		goto aN
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fP
	if fP != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aN:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fQ {
		goto aO
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fR
	if fR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aO:
	if m6 == as {
		goto cE
	}
	fS = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[81])))
	c5 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[82])))
	m8 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, m7, c5, m8)
	a = m.M
	if aP == 0 {
		goto cF
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fT {
		D = aP
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fT + 1
	D = aP
aP:
	nc = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[84])))
	nd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if fX == 0 {
		goto cG
	}
	ne = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, D, fW)
	a = m.M
	E = ne
cH:
	if E == 0 {
		ll = D
		goto ay
	}
	fY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fY {
		goto aQ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fZ
	if fZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	ng = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nh = m.G23
	if ng == nh {
		goto cI
	}
	aQ = E
	f4 = -2147483647
	at = 0
	f5 = aq
cJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	ni = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ni
	v = Fn9706(m, aQ, f5, f4)
	a = m.M
	if at == 0 {
		goto N
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f6 {
		goto N
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f7
	if f7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
N:
	f8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f8 {
		goto aR
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f9
	if f9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aR:
	if v == 0 {
		goto b9
	}
	nj = m.G9
	if v == nj {
		goto aS
	}
	nk = m.G10
	if v == nk {
		goto aS
	}
	nl = m.G5
	if v != nl {
		goto cK
	}
aS:
	nm = m.G9
	gc = base.B2i32(v == nm)
cL:
	gd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gd {
		goto aT
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ge
	if ge != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aT:
	if gc == 0 {
		X = fF
		goto cx
	}
cE:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gf
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gg = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gg {
		goto aU
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = gh
	if gh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aU:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gi
	gj = m.Env.PyList_New(m, gi)
	a = m.M
	if gj != 0 {
		goto cM
	}
	g = l0
	h = l1
	f = b
	i = 193
	goto b
aV:
	if 1073741823 < cJ {
		bE = bB
		J = bC
		aI = bD
		goto L
	}
	eI = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eI
	if eI != 0 {
		bE = bB
		J = bC
		aI = bD
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bE = bB
	J = bC
	aI = bD
	goto L
cv:
	bA = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA
	if bA == 0 {
		d = n
		e = bz
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(mk)+112))
	if eH == 0 {
		d = n
		e = bz
		goto a
	}
	ml = *(*int32)(unsafe.Add(a, uint32(n)))
	cJ = ml
	bB = -1
	bC = bA
	bD = eH
	goto aV
cw:
	eF = eE + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eF
	eG = 0
	cJ = eF
	bB = eG
	bC = n
	bD = eG
	goto aV
O:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < eQ {
		goto aW
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = eR
	if eR != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ms = m.G9
	if aK == ms {
		goto aX
	}
	mt = m.G10
	if aK == mt {
		goto aX
	}
	mu = m.G5
	if aK != mu {
		goto cN
	}
aX:
	mv = m.G9
	eU = base.B2i32(aK == mv)
cO:
	if eU == 0 {
		goto o
	}
	mw = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[79])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mx = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if eW == 0 {
		goto cP
	}
	my = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, cQ, eV)
	a = m.M
	q = my
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	cR = 0
	eX = 187
	if q == cR {
		d = cR
		e = eX
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mA = m.G31
	if eY == mA {
		goto cR
	}
	mB = m.G32
	if eY != mB {
		goto cS
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e0 {
		bH = eZ
		aL = eZ
		goto P
	}
	e1 = e0 + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = e1
	e2 = 0
	cT = e1
	bF = e2
	bG = e2
cT:
	if 1073741823 < cT {
		bH = bF
		aL = bG
		goto P
	}
	e4 = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e4
	if e4 != 0 {
		bH = bF
		aL = bG
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bH = bF
	aL = bG
P:
	A = bH
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aL != 0 {
		goto cU
	}
	mE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mF = m.G31
	e5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if mE != mF {
		goto cV
	}
	if e5 <= A {
		goto p
	}
	mG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(mG+A<<2)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if e6 < 1073741824 {
		cW = cU
		e8 = e6
		goto aY
	}
	cX = cU
aZ:
	fc = cX
	bI = A + 1
cW:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fc
	if bJ == 0 {
		goto R
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fd {
		goto R
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fe
	if fe != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
R:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cZ
	ff = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[81])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[85])))
	mL = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, mK, c0, mL)
	a = m.M
	if aM == cZ {
		goto cX
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fg {
		B = aM
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fg + 1
	B = aM
a0:
	mP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mQ = m.G23
	if mP == mQ {
		goto cY
	}
	fn = 0
	aN = B
	fo = -2147483647
	fp = aq
cZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	mR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mR
	mS = Fn9706(m, aN, fp, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mS
	bL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bL == 0 {
		goto S
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fq {
		goto S
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fr
	if fr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fs {
		goto a1
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ft
	if ft != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a1:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bM == 0 {
		goto T
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fu {
		A = bI
		goto Q
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fv
	if fv != 0 {
		A = bI
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	A = bI
	goto Q
aJ:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cO
	goto O
cy:
	eO = m.T0[aI].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if eO != 0 {
		fE = eO
		fF = X
		goto cA
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == aJ {
		goto O
	}
	mp = m.G27
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = Fn9737(m, eP, mq)
	a = m.M
	if mr == 0 {
		d = aJ
		e = bz
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aK:
	*(*int32)(unsafe.Add(a, uint32(cM))) = eN + 1
	cN = cM
	goto aL
cz:
	if eK <= X {
		goto aJ
	}
	cL = *(*int32)(unsafe.Add(a, uint32(J+16+X<<2)))
	eM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < eM {
		cN = cL
		goto aL
	}
	eN = eM
	cM = cL
	goto aK
cN:
	eS = 0
	eT = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if eS <= eT {
		eU = eT
		goto cO
	}
	d = eS
	e = 186
	goto a
T:
	d = 0
	e = 188
	goto a
o:
	mT = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[79])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mU = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if fx == 0 {
		goto c0
	}
	mV = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, c2, fw)
	a = m.M
	ar = mV
c1:
	fy = 189
	if ar == 0 {
		g = l0
		h = l1
		f = b
		i = fy
		goto b
	}
	fz = Fn9820(m, l0, ar, b+44)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fA {
		goto a2
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fB
	if fB != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a2:
	if fz == 1 {
		goto c2
	}
	if fz != 0 {
		g = l0
		h = l1
		f = b
		i = fy
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fC = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fC {
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = fD
	if fD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto k
cP:
	mz = m.Env.PyObject_GetAttr(m, cQ, eV)
	a = m.M
	q = mz
	goto cQ
cS:
	cS = m.Env.PyObject_GetIter(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cS
	if cS == 0 {
		g = l0
		h = l1
		f = b
		i = 187
		goto b
	}
	mC = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(mC)+112))
	if e3 == 0 {
		d = cR
		e = 187
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(q)))
	cT = mD
	bF = -1
	bG = e3
	goto cT
p:
	fa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fa {
		goto o
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fb
	if fb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto o
cU:
	cY = m.T0[aL].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cY
	if cY != 0 {
		fc = cY
		bI = A
		goto cW
	}
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto p
	}
	mH = m.G27
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = Fn9737(m, e9, mI)
	a = m.M
	if mJ != 0 {
		goto c3
	}
	d = 0
	e = eX
	goto a
aY:
	*(*int32)(unsafe.Add(a, uint32(cW))) = e8 + 1
	cX = cW
	goto aZ
cV:
	if e5 <= A {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(K+A<<2+16)))
	e7 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < e7 {
		cX = cV
		goto aZ
	}
	cW = cV
	e8 = e7
	goto aY
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
cX:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto c4
	}
	mM = m.G18
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_GivenExceptionMatches(m, fh, mN)
	a = m.M
	if mO == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	fi = Fn9714(m, c0)
	a = m.M
	if fi == 0 {
		goto T
	}
	B = fi
	goto a0
cY:
	bK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bK
	c1 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fj {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fj + 1
c5:
	fk = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fk {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fk + 1
c6:
	fl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fl {
		goto a3
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fm
	if fm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a3:
	fn = bK
	aN = c1
	fo = 2
	fp = b
	goto cZ
c0:
	mW = m.Env.PyObject_GetAttr(m, c2, fw)
	a = m.M
	ar = mW
	goto c1
c2:
	Fn9735(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	br = b
	goto j
cB:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto c7
	}
	mZ = m.G18
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = m.Env.PyErr_GivenExceptionMatches(m, fK, m0)
	a = m.M
	if m1 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c7:
	fL = Fn9714(m, c4)
	a = m.M
	if fL == 0 {
		goto B
	}
	C = fL
	goto aM
cC:
	m5 = m.Env.PyObject_GetAttr(m, C, fM)
	a = m.M
	as = m5
	goto cD
cF:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto a4
	}
	m9 = m.G18
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_GivenExceptionMatches(m, fU, na)
	a = m.M
	if nb != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	W = l0
	am = l1
	x = b
	an = 181
	goto e
a4:
	fV = Fn9714(m, c5)
	a = m.M
	if fV == 0 {
		goto B
	}
	D = fV
	goto aP
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
cG:
	nf = m.Env.PyObject_GetAttr(m, D, fW)
	a = m.M
	E = nf
	goto cH
cI:
	c6 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < f0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = f0 + 1
c9:
	f1 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < f1 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = f1 + 1
da:
	f2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f2 {
		goto a5
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f3
	if f3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a5:
	aQ = c6
	f4 = 2
	at = c7
	f5 = b
	goto cJ
cK:
	ga = 0
	gb = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if gb < ga {
		d9 = v
		lm = ga
		goto ax
	}
	gc = gb
	goto cL
cM:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gj
	nn = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[79])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	no = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(no)+72))
	if gl == 0 {
		goto db
	}
	np = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, c9, gk)
	a = m.M
	r = np
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if r != 0 {
		goto dd
	}
	g = l0
	h = l1
	f = b
	i = 195
	goto b
db:
	nq = m.Env.PyObject_GetAttr(m, c9, gk)
	a = m.M
	r = nq
	goto dc
dd:
	gm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nr = m.G31
	if gm == nr {
		goto de
	}
	ns = m.G32
	if gm != ns {
		goto df
	}
de:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	gn = 0
	gp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gp {
		bQ = gn
		aR = gn
		goto U
	}
	gq = gp + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = gq
	gr = 0
	bO = gr
	dc = gq
	bP = gr
dg:
	if 1073741823 < dc {
		bQ = bO
		aR = bP
		goto U
	}
	gu = dc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gu
	if gu != 0 {
		bQ = bO
		aR = bP
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bQ = bO
	aR = bP
U:
	o = bQ
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aR != 0 {
		goto dh
	}
	nv = *(*int32)(unsafe.Add(a, uint32(L)+4))
	nw = m.G31
	gv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if nv != nw {
		goto di
	}
	if gv <= o {
		goto q
	}
	nx = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(nx+o<<2)))
	gw = *(*int32)(unsafe.Add(a, uint32(dd)))
	if gw < 1073741824 {
		gy = gw
		df = dd
		goto a6
	}
	dg = dd
a7:
	O = o + 1
	gR = dg
dj:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gS {
		goto a8
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = gT
	if gT != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
a8:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gU
	gV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[81])))
	dm = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[82])))
	nX = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, nW, dm, nX)
	a = m.M
	if aS == gU {
		goto dk
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gW {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gW + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aS
	Y = aS
dm:
	n1 = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[84])))
	n2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(n2)+72))
	if g0 == 0 {
		goto dn
	}
	n3 = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, Y, gZ)
	a = m.M
	w = n3
do:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	if w == 0 {
		goto az
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g1 {
		goto a9
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g2
	if g2 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a9:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g3
	n5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	n6 = m.G23
	if n5 == n6 {
		goto dp
	}
	P = g3
	Z = w
	bS = -2147483647
	bT = aq
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n7
	n8 = Fn9706(m, Z, bT, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n8
	if P == 0 {
		goto W
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g8 {
		goto W
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g9
	if g9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	ha = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ha {
		goto ba
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hb
	if hb != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if F != 0 {
		goto dq
	}
	W = l0
	am = l1
	x = b
	an = 200
	goto e
df:
	da = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = da
	db = 0
	gs = 195
	if da == db {
		d = db
		e = gs
		goto a
	}
	nt = *(*int32)(unsafe.Add(a, uint32(da)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(nt)+112))
	if gt == 0 {
		d = db
		e = gs
		goto a
	}
	nu = *(*int32)(unsafe.Add(a, uint32(r)))
	bO = -1
	dc = nu
	bP = gt
	goto dg
q:
	gA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gA {
		goto bb
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gB
	if gB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bb:
	Fn9821(m, l1, b+16, b+20, b+24)
	a = m.M
	nB = m.G11
	gC = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < gC {
		goto dr
	}
	nC = m.G11
	*(*int32)(unsafe.Add(a, uint32(nC))) = gC + 1
dr:
	gD = m.G11
	*(*int32)(unsafe.Add(a, uint32(b))) = gD
	nD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nD
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[86])))
	di = 0
	bR = m.Env.PyObject_VectorcallMethod(m, nF, b, int32(-2147483646), di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR
	Fn9688(m, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = di
	if bR == di {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bR
	au = Fn9822(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	gE = 229
	if au == 0 {
		al = gE
		goto f
	}
	gF = Fn9820(m, l0, au, b+44)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gG {
		goto bc
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gH
	if gH != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if gF == 1 {
		goto dt
	}
	if gF != 0 {
		al = gE
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gI = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gI {
		goto bd
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = gJ
	if gJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	nG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bi = nG
	goto aA
dh:
	dh = m.T0[aR].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dh
	if dh != 0 {
		O = o
		gR = dh
		goto dj
	}
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto q
	}
	ny = m.G27
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = Fn9737(m, gz, nz)
	a = m.M
	if nA != 0 {
		goto du
	}
	d = 0
	e = 195
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(df))) = gy + 1
	dg = df
	goto a7
di:
	if gv <= o {
		goto q
	}
	de = *(*int32)(unsafe.Add(a, uint32(L+o<<2+16)))
	gx = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gx {
		dg = de
		goto a7
	}
	gy = gx
	df = de
	goto a6
du:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
ds:
	N = 0
	Fn9688(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	Fn9688(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	Fn9688(m, N)
	a = m.M
	Fn9688(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	nK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9688(m, nK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	nL = m.G15
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = Fn9823(m, l1, nM)
	a = m.M
	if nN != 0 {
		goto dv
	}
	al = 224
	goto f
dt:
	nH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nJ
	Fn9735(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	br = b
	goto j
dv:
	gK = m.G1
	Fn9711(m, gK+17611, 224, gK+1923)
	a = m.M
	Fn9824(m, l1, b+32, b+40, b+28)
	a = m.M
	nO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	av = Fn9825(m, nO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	gL = 227
	if av == 0 {
		al = gL
		goto f
	}
	gM = Fn9820(m, l0, av, b+44)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gN {
		goto be
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gO
	if gO != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if gM == 1 {
		goto dw
	}
	if gM != 0 {
		al = gL
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gP = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < gP {
		goto bf
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = gQ
	if gQ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	nP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bh = nP
	goto aB
dw:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = nV
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	br = b
	goto j
dk:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto bg
	}
	nY = m.G18
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = m.Env.PyErr_GivenExceptionMatches(m, gX, nZ)
	a = m.M
	if n0 != 0 {
		goto dx
	}
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gY
	d = gY
	e = 200
	goto a
bg:
	dn = Fn9714(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dn
	if dn == 0 {
		goto az
	}
	Y = dn
	goto dm
dx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
dn:
	n4 = m.Env.PyObject_GetAttr(m, Y, gZ)
	a = m.M
	w = n4
	goto do
dp:
	aw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g4 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = g4 + 1
dy:
	g5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g5 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = g5 + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	do = 2
	g6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g6 {
		P = aT
		Z = aw
		bS = do
		bT = b
		goto V
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g7
	if g7 != 0 {
		P = aT
		Z = aw
		bS = do
		bT = b
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	P = aT
	Z = aw
	bS = do
	bT = b
	goto V
dq:
	n9 = m.G9
	if F == n9 {
		goto bh
	}
	oa = m.G10
	if F == oa {
		goto bh
	}
	ob = m.G5
	if F != ob {
		goto dA
	}
bh:
	oc = m.G9
	he = base.B2i32(F == oc)
dB:
	hf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hf {
		goto bi
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hg
	if hg != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bi:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hh
	if he == hh {
		goto dC
	}
	od = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dp = od
dD:
	aa = *(*int32)(unsafe.Add(a, uint32(dp)))
	if aa == 0 {
		goto dE
	}
	oe = m.G5
	if aa != oe {
		goto dF
	}
dE:
	hi = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if hi != 0 {
		dp = hi
		goto dD
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dq
	hl = dq
dG:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hl
	hn = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[81])))
	ds = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[87])))
	oh = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, og, ds, oh)
	a = m.M
	if aU == hm {
		goto dH
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ho {
		G = aU
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ho + 1
	G = aU
bj:
	ol = *(*int32)(unsafe.Add(a, uint32(G)+4))
	om = m.G23
	if ol == om {
		goto dI
	}
	aV = G
	hv = 0
	hw = -2147483647
	hx = aq
dJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = hv
	on = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = on
	oo = Fn9706(m, aV, hx, hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oo
	bV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bV == 0 {
		goto X
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hy {
		goto X
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hz
	if hz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hA {
		goto bk
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hB
	if hB != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bk:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if hC == 0 {
		goto Y
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hC
	if bW == 0 {
		goto Z
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hD {
		goto Z
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hE
	if hE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
Z:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hF
	hG = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[81])))
	du = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[88])))
	oq = *(*int32)(unsafe.Add(a, uint32(du)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, op, du, oq)
	a = m.M
	if aW == hF {
		goto dK
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hH {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = hH + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW
	S = aW
dM:
	pS = *(*int32)(unsafe.Add(a, uint32(S)+4))
	pT = m.G23
	if pS == pT {
		goto dN
	}
	a9 = S
	ae = 0
	jC = -2147483647
	jD = b | eJ
dO:
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	pU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pU
	qT = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = qT
	pV = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	if T == 0 {
		cx = ae
		goto l
	}
	jE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jE {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = jE + 1
dP:
	pW = m.Env.PyObject_Vectorcall(m, a9, jD, jC, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pW
	if ae == 0 {
		goto aa
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jF {
		goto aa
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jG
	if jG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	jH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jH {
		goto bl
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jI
	if jI != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jJ {
		goto bm
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jK
	if jK != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bm:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT
	jL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jL == dT {
		cx = dT
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jL
	if cf == 0 {
		goto ab
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jM {
		goto ab
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jN
	if jN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	jO = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[90])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[91])))
	if jP < 1 {
		goto bn
	}
	pX = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	if pX != 28 {
		goto bn
	}
	jQ = m.G1
	jR = jP + -1
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[91]))) = jR
	af = *(*int32)(unsafe.Add(a, uint32(jQ+920356+jR<<2)+972))
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 0
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = ea
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = ea
	*(*int64)(unsafe.Add(a, uint32(af))) = ea
	pY = m.Env.PyObject_Init(m, af, cg)
	a = m.M
	m.Env.PyObject_GC_Track(m, af)
	a = m.M
	ag = af
dQ:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = dU
	jW = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < jW {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = jW + 1
dR:
	p0 = m.G2
	ba = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[92])))
	p2 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[93])))
	p3 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[94])))
	p4 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[95])))
	p5 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[96])))
	aB = Fn9815(m, p1, p0+5414, p2, ag, p3, p4, p5)
	a = m.M
	if aB == 0 {
		bb = ag
		goto ac
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jX {
		goto bo
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jY
	if jY != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	p7 = m.Env.PyList_Extend(m, p6, aB)
	a = m.M
	if p7 != -1 {
		goto dS
	}
	k = 0
	l = 214
	goto c
dA:
	hc = 0
	hd = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if hc <= hd {
		he = hd
		goto dB
	}
	d = hc
	e = 200
	goto a
dT:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	pz = m.G9
	if a5 == pz {
		goto bp
	}
	pA = m.G10
	if a5 == pA {
		goto bp
	}
	pB = m.G5
	if a5 != pB {
		goto dU
	}
bp:
	pC = m.G9
	iS = base.B2i32(a5 == pC)
dV:
	if iS == 0 {
		goto r
	}
	iT = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[81])))
	dN = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[85])))
	pE = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, pD, dN, pE)
	a = m.M
	if a6 == 0 {
		goto dW
	}
	iU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iU {
		I = a6
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = iU + 1
	I = a6
bq:
	pI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	pJ = m.G23
	if pI == pJ {
		goto dX
	}
	a7 = I
	aA = 0
	i1 = -2147483647
	i2 = aq
dY:
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	pK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pK
	b6 = Fn9706(m, a7, i2, i1)
	a = m.M
	if aA == 0 {
		goto ad
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i3 {
		goto ad
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i4
	if i4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ad:
	i5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < i5 {
		goto br
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = i6
	if i6 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
br:
	if b6 != 0 {
		goto dZ
	}
	k = 0
	l = 208
	goto c
s:
	pv = m.Env.PyThreadState_Get(m)
	a = m.M
	pw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	px = *(*int32)(unsafe.Add(a, uint32(b)+36))
	py = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9738(m, pv, pw, px, py)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b5
	k = b5
	l = 205
	goto c
bs:
	if iP == 0 {
		goto dT
	}
	goto s
t:
	iL = 204
	H = m.Env.PyObject_RichCompare(m, ax, aX, int32(2))
	a = m.M
	if H != 0 {
		goto d0
	}
	k = 0
	l = iL
	goto c
dC:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	oK = m.G9
	if aY == oK {
		goto bt
	}
	oL = m.G10
	if aY == oL {
		goto bt
	}
	oM = m.G5
	if aY != oM {
		goto d1
	}
bt:
	oN = m.G9
	hX = base.B2i32(aY == oN)
d2:
	if hX == 0 {
		goto u
	}
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hY
	hZ = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[81])))
	dD = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[85])))
	oP = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, oO, dD, oP)
	a = m.M
	if aZ == hY {
		goto d3
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h0 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h0 + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	R = aZ
d5:
	oT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oU = m.G23
	if oT == oU {
		goto d6
	}
	h6 = R
	ay = 0
	h7 = -2147483647
	h8 = aq
d7:
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	oV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oV
	a0 = Fn9706(m, h6, h8, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	if ay == 0 {
		goto ae
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < h9 {
		goto ae
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ia
	if ia != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ib = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ib {
		goto bu
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = ic
	if ic != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if a0 != 0 {
		goto d8
	}
	g = l0
	h = l1
	f = b
	i = 217
	goto b
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	hj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hj {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = hj + 1
d9:
	dr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dr
	hk = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hk {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = hk + 1
ea:
	of = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	hl = of
	goto dG
Y:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bX == 0 {
		goto af
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hK {
		goto af
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hL
	if hL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
af:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dw
	bY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bY == dw {
		goto ag
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hM {
		goto ag
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hN
	if hN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ag:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ou = m.G16
	bZ = 202
	if hP != 0 {
		goto eb
	}
	k = 0
	l = bZ
	goto c
dH:
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto ec
	}
	oi = m.G18
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	ok = m.Env.PyErr_GivenExceptionMatches(m, hp, oj)
	a = m.M
	if ok == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	hq = Fn9714(m, ds)
	a = m.M
	if hq == 0 {
		goto Y
	}
	G = hq
	goto bj
dI:
	bU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bU
	dt = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hr {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = hr + 1
ed:
	hs = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hs {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = hs + 1
ee:
	ht = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ht {
		goto bv
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hu
	if hu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bv:
	aV = dt
	hv = bU
	hw = 2
	hx = b
	goto dJ
dK:
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto bw
	}
	or = m.G18
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = m.Env.PyErr_GivenExceptionMatches(m, hI, os)
	a = m.M
	if ot != 0 {
		goto ef
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hJ
	cx = hJ
	goto l
bw:
	dv = Fn9714(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dv
	if dv != 0 {
		S = dv
		goto dM
	}
	cx = 0
	goto l
ef:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bw
eb:
	ab = *(*int32)(unsafe.Add(a, uint32(hP)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ou)))
	if ab == Q {
		goto ah
	}
	ov = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(ov)+84))
	if hQ&67108864 == 0 {
		goto eg
	}
	ow = Fn9826(m, ab, Q)
	a = m.M
	dA = ow
bx:
	if dA == 0 {
		k = hO
		l = bZ
		goto c
	}
ah:
	dB = m.G1
	Fn9711(m, dB+17611, 202, dB+1923)
	a = m.M
	Fn9824(m, l1, b+40, b+36, b+28)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[97])))
	oE = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aX != oE {
		goto eh
	}
	oF = m.G5
	if ax != oF {
		goto t
	}
	goto s
eg:
	ox = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+84))
	if -1 < oy {
		goto v
	}
	if -1 < hQ {
		goto v
	}
	oz = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if oz&1073741824 == 0 {
		goto v
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if oA&64 == 0 {
		goto v
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ab)+172))
	if dx == 0 {
		goto ei
	}
	hR = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	if 1 <= hR {
		goto ej
	}
	k = 0
	l = bZ
	goto c
v:
	oD = m.Env.PyErr_GivenExceptionMatches(m, ab, Q)
	a = m.M
	dA = oD
	goto bx
ei:
	dz = ab
ek:
	if dz == 0 {
		goto el
	}
	hU = *(*int32)(unsafe.Add(a, uint32(dz)+128))
	if hU != Q {
		dz = hU
		goto ek
	}
	goto ah
ej:
	dy = dx + 16
	hS = hR
em:
	oB = *(*int32)(unsafe.Add(a, uint32(dy)))
	if oB == Q {
		goto ah
	}
	hT = hS + -1
	if hT != 0 {
		dy = dy + 4
		hS = hT
		goto em
	}
	k = 0
	l = bZ
	goto c
el:
	oC = m.G21
	dA = base.B2i32(Q == oC)
	goto bx
eh:
	dC = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	oG = m.G34
	if dC == oG {
		goto t
	}
	oH = m.G12
	if dC != oH {
		goto en
	}
	if ax == aX {
		goto s
	}
	goto t
en:
	oI = m.G14
	if dC != oI {
		goto t
	}
	if ax == aX {
		goto s
	}
	oJ = m.Env.PyUnicode_Equal(m, ax, aX)
	a = m.M
	iP = base.B2i32(oJ != 0)
	goto bs
d1:
	hV = 0
	hW = m.Env.PyObject_IsTrue(m, aY)
	a = m.M
	if hV <= hW {
		hX = hW
		goto d2
	}
	d = hV
	e = 216
	goto a
u:
	ig = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[81])))
	dG = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[82])))
	oX = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, oW, dG, oX)
	a = m.M
	if a1 == 0 {
		goto eo
	}
	ih = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ih {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ih + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1
	ac = a1
eq:
	o1 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[83])))
	o2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	il = *(*int32)(unsafe.Add(a, uint32(o2)+72))
	if il == 0 {
		goto er
	}
	o3 = m.T0[il].(func(*base.Module, int32, int32) int32)(m, ac, ik)
	a = m.M
	az = o3
es:
	if az != 0 {
		goto et
	}
	g = l0
	h = l1
	f = b
	i = 218
	goto b
d3:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto by
	}
	oQ = m.G18
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = m.Env.PyErr_GivenExceptionMatches(m, h1, oR)
	a = m.M
	if oS != 0 {
		goto eu
	}
	g = l0
	h = l1
	f = b
	i = 217
	goto b
by:
	dE = Fn9714(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dE
	if dE != 0 {
		R = dE
		goto d5
	}
	g = l0
	h = l1
	f = b
	i = 217
	goto b
eu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto by
d6:
	b0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h2 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = h2 + 1
ev:
	h3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < h3 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = h3 + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
	h4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h4 {
		goto bz
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h5
	if h5 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bz:
	h6 = b1
	ay = b0
	h7 = 2
	h8 = b
	goto d7
d8:
	id = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < id {
		goto u
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ie
	if ie != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto u
eo:
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii == 0 {
		goto bA
	}
	oY = m.G18
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = m.Env.PyErr_GivenExceptionMatches(m, ii, oZ)
	a = m.M
	if o0 != 0 {
		goto ex
	}
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ij
	d = ij
	e = 218
	goto a
bA:
	dH = Fn9714(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dH
	if dH != 0 {
		ac = dH
		goto eq
	}
	d = 0
	e = 218
	goto a
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bA
er:
	o4 = m.Env.PyObject_GetAttr(m, ac, ik)
	a = m.M
	az = o4
	goto es
et:
	im = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < im {
		goto bB
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = in
	if in != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	io = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < io {
		goto bC
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ip
	if ip != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bC:
	if o5 != az {
		goto ey
	}
	iq = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[81])))
	dI = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[82])))
	o7 = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, o6, dI, o7)
	a = m.M
	if a2 == 0 {
		goto ez
	}
	ir = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ir {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ir + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	ad = a2
eB:
	ph = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[83])))
	pi = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if iC == 0 {
		goto eC
	}
	pj = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, ad, iB)
	a = m.M
	b3 = pj
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b3
	iD = 0
	if b3 != 0 {
		goto eE
	}
	d = iD
	e = 219
	goto a
ey:
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	if s != 0 {
		goto eF
	}
	g = l0
	h = l1
	f = b
	i = 221
	goto b
ez:
	is = m.Env.PyErr_Occurred(m)
	a = m.M
	if is == 0 {
		goto bD
	}
	o8 = m.G18
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = m.Env.PyErr_GivenExceptionMatches(m, is, o9)
	a = m.M
	if pa != 0 {
		goto eG
	}
	g = l0
	h = l1
	f = b
	i = 219
	goto b
bD:
	dJ = Fn9714(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dJ
	if dJ != 0 {
		ad = dJ
		goto eB
	}
	g = l0
	h = l1
	f = b
	i = 219
	goto b
eG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bD
eF:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	it = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < it {
		iu = dK
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = it + 1
	pb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iu = pb
eH:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = iu
	pc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(pc)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < iv {
		iw = dL
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = iv + 1
	pd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+4))
	iw = pe
eI:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = iw
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ix = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if ix <= b2 {
		goto bE
	}
	if b2 <= ix>>1 {
		goto bE
	}
	iy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iy {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = iy + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = b2 + 1
	pf = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(pf+b2<<2))) = s
eK:
	iz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iz {
		goto bF
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iA
	if iA != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = O
	goto g
bE:
	pg = m.Env.PyList_Append(m, a3, s)
	a = m.M
	if pg != -1 {
		goto eK
	}
	d = 0
	e = 221
	goto a
eC:
	pk = m.Env.PyObject_GetAttr(m, ad, iB)
	a = m.M
	b3 = pk
	goto eD
eE:
	iE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iE {
		goto bG
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iF
	if iF != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bG:
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if t == 0 {
		g = l0
		h = l1
		f = b
		i = 219
		goto b
	}
	pl = m.G5
	iG = *(*int32)(unsafe.Add(a, uint32(pl)))
	if 1073741823 < iG {
		goto eL
	}
	pm = m.G5
	*(*int32)(unsafe.Add(a, uint32(pm))) = iG + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = b3
	pn = m.G5
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = pn
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iH = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if iH <= b4 {
		goto bH
	}
	if b4 <= iH>>1 {
		goto bH
	}
	iI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iI {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = iI + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = b4 + 1
	po = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	*(*int32)(unsafe.Add(a, uint32(po+b4<<2))) = t
eN:
	iJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iJ {
		goto bI
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iK
	if iK != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = O
	goto g
bH:
	pp = m.Env.PyList_Append(m, a4, t)
	a = m.M
	if pp != -1 {
		goto eN
	}
	d = iD
	e = 219
	goto a
d0:
	pq = m.G9
	if H == pq {
		goto bJ
	}
	pr = m.G10
	if H == pr {
		goto bJ
	}
	ps = m.G5
	if H != ps {
		goto eO
	}
bJ:
	pt = m.G9
	dM = base.B2i32(H == pt)
eP:
	iM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iM {
		goto bK
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iN
	if iN != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bK:
	iO = 0
	if dM < iO {
		k = iO
		l = iL
		goto c
	}
	iP = dM
	goto bs
eO:
	pu = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	dM = pu
	goto eP
dU:
	iQ = 0
	iR = m.Env.PyObject_IsTrue(m, a5)
	a = m.M
	if iQ <= iR {
		iS = iR
		goto dV
	}
	k = iQ
	l = 207
	goto c
bL:
	k = 0
	l = 208
	goto c
r:
	i9 = 209
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u != 0 {
		goto eQ
	}
	k = 0
	l = i9
	goto c
dW:
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto eR
	}
	pF = m.G18
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = m.Env.PyErr_GivenExceptionMatches(m, iV, pG)
	a = m.M
	if pH == 0 {
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eR:
	iW = Fn9714(m, dN)
	a = m.M
	if iW == 0 {
		goto bL
	}
	I = iW
	goto bq
dX:
	dO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < iX {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = iX + 1
eS:
	iY = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < iY {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = iY + 1
eT:
	iZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iZ {
		goto bM
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i0
	if i0 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bM:
	a7 = dO
	aA = dP
	i1 = 2
	i2 = b
	goto dY
dZ:
	i7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < i7 {
		goto r
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = i8
	if i8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	goto r
eQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ja = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ja {
		jb = dQ
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ja + 1
	pL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jb = pL
eU:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = jb
	pM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(pM)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jc {
		jd = dR
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = jc + 1
	pN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+4))
	jd = pO
eV:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = jd
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	je = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if je <= b7 {
		goto bN
	}
	if b7 <= je>>1 {
		goto bN
	}
	jf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jf {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = jf + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = b7 + 1
	pP = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(pP+b7<<2))) = u
eX:
	jg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jg {
		goto bO
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jh
	if jh != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bO:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b8 == 0 {
		goto ai
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ji {
		goto ai
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jj
	if jj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ai:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jk
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b9 == jk {
		goto aj
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jl {
		goto aj
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jm
	if jm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aj:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jn
	ca = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ca == jn {
		goto ak
	}
	jo = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jo {
		goto ak
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jp
	if jp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ak:
	jq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cb = *(*int32)(unsafe.Add(a, uint32(jq)))
	pR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(jq))) = pR
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jr
	cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cb == jr {
		goto al
	}
	js = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < js {
		goto al
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jt
	if jt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
al:
	if cd == 0 {
		goto am
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ju {
		goto am
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jv
	if jv != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
am:
	if cc == 0 {
		o = O
		goto g
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jw {
		o = O
		goto g
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jx
	if jx != 0 {
		o = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	o = O
	goto g
bN:
	pQ = m.Env.PyList_Append(m, a8, u)
	a = m.M
	if pQ == -1 {
		k = u
		l = i9
		goto c
	}
	goto eX
dN:
	ce = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < jy {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = jy + 1
eY:
	jz = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jz {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = jz + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ce
	jA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jA {
		goto bP
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jB
	if jB != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bP:
	a9 = ce
	ae = dS
	jC = 2
	jD = b
	goto dO
dS:
	j4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j4 {
		goto bQ
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j5
	if j5 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bQ:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j6
	ch = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ch == j6 {
		goto an
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j7 {
		goto an
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j8
	if j8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
an:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j9
	ci = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ci == j9 {
		goto ao
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ka {
		goto ao
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kb
	if kb != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ao:
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kc
	cj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cj == kc {
		goto ap
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kd {
		goto ap
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ke
	if ke != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	o = O
	goto g
ac:
	jZ = 214
	j0 = m.G1
	Fn9711(m, j0+23713, jZ, j0+1923)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < j1 {
		goto bR
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = j2
	if j2 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bR:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j3
	k = j3
	l = jZ
	goto c
bn:
	pZ = *(*int32)(unsafe.Add(a, uint32(cg)+152))
	jS = m.T0[pZ].(func(*base.Module, int32, int32) int32)(m, cg, 0)
	a = m.M
	if jS != 0 {
		ag = jS
		goto dQ
	}
	jT = m.G5
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < jU {
		bb = jT
		goto ac
	}
	jV = m.G5
	*(*int32)(unsafe.Add(a, uint32(jV))) = jU + 1
	bb = jV
	goto ac
e0:
	ah = ck
	dV = 1
	goto aD
w:
	kW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kW {
		goto d
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kX
	if kX == 0 {
		d8 = j
		goto C
	}
	goto d
e1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
e2:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kS = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < kS {
		kT = d6
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = kS + 1
	qG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kT = qG
e3:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ck
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cp == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	kU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kU {
		goto aq
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kV
	if kV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	cB = b
	cC = kT
	goto x
ca:
	if bc != 0 {
		goto e4
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p9 = m.G31
	kh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if p8 != p9 {
		goto e5
	}
	if kh <= ah {
		goto w
	}
	qa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(qa+ah<<2)))
	ki = *(*int32)(unsafe.Add(a, uint32(dW)))
	if ki < 1073741824 {
		kk = ki
		dY = dW
		goto bS
	}
	dZ = dW
bT:
	ck = ah + 1
	kl = dZ
e6:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kl
	if cl == 0 {
		goto ar
	}
	km = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < km {
		goto ar
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kn
	if kn != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qb = m.G9
	if bd == qb {
		goto bU
	}
	qc = m.G10
	if bd == qc {
		goto bU
	}
	qd = m.G5
	if bd != qd {
		goto e7
	}
bU:
	qe = m.G9
	kq = base.B2i32(bd == qe)
e8:
	if kq == 0 {
		goto bV
	}
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kr
	ks = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[81])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[85])))
	qj = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, qi, d1, qj)
	a = m.M
	if be == kr {
		goto e9
	}
	kt = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kt {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = kt + 1
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be
	U = be
fb:
	qn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	qo = m.G23
	if qn == qo {
		goto fc
	}
	V = 0
	ai = U
	cm = -2147483647
	cn = b + 4
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	qp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qp
	bf = Fn9706(m, ai, cn, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bf
	if V == 0 {
		goto at
	}
	kz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kz {
		goto at
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kA
	if kA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	kB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kB {
		goto bW
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kC
	if kC != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if bf != 0 {
		goto fd
	}
	d = j
	e = 172
	goto a
bV:
	qq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qr = m.G5
	if qq == qr {
		goto au
	}
	kF = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[81])))
	d4 = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[82])))
	qt = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, qs, d4, qt)
	a = m.M
	if bg == 0 {
		goto fe
	}
	kG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kG {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = kG + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bg
	aj = bg
fg:
	qx = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[83])))
	qy = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(qy)+72))
	if kK == 0 {
		goto fh
	}
	qz = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, aj, kJ)
	a = m.M
	ak = qz
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	if ak != 0 {
		goto fj
	}
	d = j
	e = 173
	goto a
fc:
	aC = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(U)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kv {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = kv + 1
fk:
	kw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kw {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = kw + 1
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	d3 = 2
	kx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kx {
		V = aC
		ai = aD
		cm = d3
		cn = b
		goto as
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ky
	if ky != 0 {
		V = aC
		ai = aD
		cm = d3
		cn = b
		goto as
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	V = aC
	ai = aD
	cm = d3
	cn = b
	goto as
fm:
	d = j
	e = 172
	goto a
e9:
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku == 0 {
		goto bX
	}
	qk = m.G18
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = m.Env.PyErr_GivenExceptionMatches(m, ku, ql)
	a = m.M
	if qm != 0 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	d = j
	e = 172
	goto a
fo:
	d = j
	e = 171
	goto a
e7:
	kp = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	if kp < 0 {
		goto fo
	}
	kq = kp
	goto e8
fp:
	ko = m.Env.PyErr_Occurred(m)
	a = m.M
	if ko == 0 {
		goto w
	}
	qf = m.G27
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = Fn9737(m, ko, qg)
	a = m.M
	if qh != 0 {
		goto e1
	}
	d = j
	e = 170
	goto a
e4:
	d0 = m.T0[bc].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d0
	if d0 == 0 {
		goto fp
	}
	ck = ah
	kl = d0
	goto e6
bS:
	*(*int32)(unsafe.Add(a, uint32(dY))) = kk + 1
	dZ = dY
	goto bT
e5:
	if kh <= ah {
		goto w
	}
	dX = *(*int32)(unsafe.Add(a, uint32(j+ah<<2+16)))
	kj = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < kj {
		dZ = dX
		goto bT
	}
	kk = kj
	dY = dX
	goto bS
bX:
	d2 = Fn9714(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d2
	if d2 == 0 {
		goto fm
	}
	U = d2
	goto fb
fn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bX
fd:
	kD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kD {
		goto bY
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kE
	if kE != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto bV
au:
	qC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qC != 0 {
		goto e0
	}
	qD = m.G5
	kP = *(*int32)(unsafe.Add(a, uint32(qD)))
	if 1073741823 < kP {
		goto fq
	}
	qE = m.G5
	*(*int32)(unsafe.Add(a, uint32(qE))) = kP + 1
fq:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ck
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if co == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	kQ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kQ {
		goto av
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kR
	if kR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	qF = m.G5
	cB = b
	cC = qF
	goto x
fe:
	kH = m.Env.PyErr_Occurred(m)
	a = m.M
	if kH == 0 {
		goto bZ
	}
	qu = m.G18
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	qw = m.Env.PyErr_GivenExceptionMatches(m, kH, qv)
	a = m.M
	if qw != 0 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	kI = 173
	if j != 0 {
		bm = l0
		bn = l1
		bo = b
		bp = j
		bq = kI
		goto A
	}
	g = l0
	h = l1
	f = b
	i = kI
	goto b
bZ:
	d5 = Fn9714(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d5
	if d5 == 0 {
		aE = j
		aF = 173
		goto i
	}
	aj = d5
	goto fg
fr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bZ
fh:
	qA = m.Env.PyObject_GetAttr(m, aj, kJ)
	a = m.M
	ak = qA
	goto fi
fj:
	kL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kL {
		goto b0
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kM
	if kM != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	qB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kN {
		goto b1
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kO
	if kO != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if qB != ak {
		goto e2
	}
	goto au
	goto au
}
func Fn11209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var i, kF, b, c5, c6, kG, c7, kH, kI, kJ, kK, ao, bU, c8, c9, kL int32
	var da, kM, kN, kO, kP, kQ, db, kR, dc, kS, ap, dd, kT, de, kU, df int32
	var kV, kW, kX, aq, bV, dg, dh, kY, di, kZ, k0, k1, dj, k2, k3, k4 int32
	var k5, k6, dk, k7, dl, k8, ar, dm, k9, dn, la, do, lb, lc, ld, as int32
	var bW, dp, dq, le, dr, lf, lg, lh, li, lj, ds, lk, dt, ll, at, du int32
	var lm, dv, dw, ln, dx, lo, lp, lq, lr, au, bX, dy, dz, ls, dA, lt int32
	var lu, lv, lw, lx, dB, ly, dC, lz, av, dD, lA, dE, aw, dF, dG, bY int32
	var bZ, lB, lC, lD, lE, b0, bh, b1, dH, dI, dJ, bi, dK, dL, dM, dN int32
	var lF, b2, lG, ax, dO, dP, lH, lI, lJ, dQ, b3, E, lK, lL, bj, bk int32
	var dR, dS, dT, dU, ay, Z, dV, dW, lM, dX, dY, dZ, d0, d1, bl, d2 int32
	var d3, d4, lN, d5, lO, d6, lP, lQ, d7, d8, lR, d9, lS, ea, lT, lU int32
	var lV, lW, eb, ec, ed, ee, ef, lX, eg, lY, lZ, eh, ei, bm, l8, ej int32
	var l9, ek, ma, mb, el, em, b4, en, eo, ep, bn, mc, eq, md, er, me int32
	var mf, es, et, b5, eu, ev, ew, mg, ex, mh, ey, mi, mj, ez, eA, mk int32
	var eB, ml, eC, mm, mn, eD, eE, mo, eF, mp, eG, mq, mr, eH, eI, ms int32
	var eJ, mt, eK, mu, mv, mw, mx, eL, eM, eN, eO, eP, my, eQ, mz, mA int32
	var eR, eS, mB, eT, mC, eU, mD, mE, eV, eW, mF, eX, mG, eY, mH, mI int32
	var eZ, e0, mJ, e1, mK, e2, mL, mM, w, mN, mO, mP, mQ, e3, e4, mR int32
	var e5, bo, e6, e7, e8, mS, e9, mT, mU, mV, mW, az, b6, fa, fb, mX int32
	var fc, mY, mZ, m0, m1, m2, fd, m3, fe, m4, aA, ff, fg, m5, fh, fi int32
	var bp, m6, m7, m8, m9, b7, fj, bq, b8, fk, fl, fm, na, nb, aB, nc int32
	var fn, nd, fo, ne, nf, N, b9, fp, fq, fr, fs, ft, fu, fv, ng, nh int32
	var F, ni, fw, nj, fx, nk, nl, q, fy, fz, fA, nm, nn, ca, br, fB int32
	var fC, fD, fE, fF, aC, fG, no, cb, np, fH, fI, cc, fJ, fK, c, nq int32
	var nr, ns, bs, nt, bt, nu, fL, nv, nw, fM, fN, nx, fO, ny, fP, nz int32
	var nA, fQ, cd, f, G, fR, fS, nB, nC, nD, fT, fU, nE, nF, nG, fV int32
	var fW, nH, nI, nJ, fX, fY, nK, nL, nM, fZ, f0, nN, nO, nP, f1, f2 int32
	var nQ, nR, nS, ce, f3, nT, nU, nV, cf, x, aD, nW, nX, aE, nY, nZ int32
	var f4, n0, f5, n1, n2, r, cg, f6, f7, f8, n3, n4, aa, ab, f9, ga int32
	var ch, gb, gc, aF, bu, bv, O, P, gd, ge, ci, n5, gf, n6, gg, n7 int32
	var n8, gh, gi, gj, gk, cj, n9, oa, ob, bw, oc, bx, od, oe, of, og int32
	var oh, gl, gm, ck, gn, gp, cl, gq, gr, cm, gs, gt, gu, oi, oj, ok int32
	var ol, om, on, oo, op, cn, by, oq, or, os, ot, gv, ou, ov, gw, gx int32
	var ow, gy, ox, gz, oy, oz, gA, co, oA, oB, oC, bz, gB, oD, gC, oE int32
	var gD, oF, oG, gE, gF, cp, gG, gH, s, gI, t, gJ, gK, gL, gM, oH int32
	var gN, oI, oJ, gO, gP, gQ, oK, oL, H, oM, gR, oN, gS, oO, oP, cq int32
	var gT, gU, gV, cr, oQ, oR, ac, cs, gW, gX, ct, cu, gY, gZ, bA, bB int32
	var aG, g0, bC, Q, g1, g2, cv, oS, g3, oT, g4, oU, oV, g5, g6, g7 int32
	var g8, g9, oW, ha, oX, hb, oY, oZ, o0, o1, hc, hd, o2, he, o3, hf int32
	var o4, o5, o6, o7, hg, hh, cw, o8, hi, o9, pa, pb, pc, aH, cx, hj int32
	var hk, pd, hl, pe, pf, pg, ph, pi, hm, pj, hn, pk, aI, ho, hp, pl int32
	var hq, hr, hs, bD, pm, pn, aJ, po, ht, hu, cy, hv, hw, pp, hx, pq int32
	var pr, ps, pt, aK, cz, hy, hz, pu, hA, pv, pw, px, py, pz, hB, pA int32
	var hC, pB, aL, hD, hE, pC, hF, pD, pE, pF, hG, pG, cA, hH, pH, hI int32
	var pI, pJ, pK, aM, cB, hJ, hK, pL, hL, pM, pN, pO, pP, pQ, hM, pR int32
	var hN, pS, aN, hO, hP, pT, hQ, bE, hR, hS, hT, pU, hU, pV, hV, pW int32
	var pX, pY, pZ, hW, hX, aO, p0, hY, p1, hZ, p2, p3, y, h0, p4, h1 int32
	var cC, p5, p6, R, p7, h2, h3, h4, p8, h5, p9, h6, qa, qb, h7, h8 int32
	var h9, ia, aP, qc, ib, qd, ic, qe, qf, I, cD, id, qg, ie, qh, ig int32
	var qi, qj, S, qk, ql, qm, ih, aQ, ii, ij, cE, ik, il, cF, im, in int32
	var bF, qn, qo, qp, qq, z, qr, qs, io, qt, ip, qu, qv, qw, qx, qy int32
	var cG, bG, qz, A, qA, iq, qB, ir, qC, qD, ad, qE, qF, cH, cI, is int32
	var it, iu, iv, aR, iw, cJ, ix, T, iy, iz, iA, iB, qG, iC, qH, iD int32
	var qI, qJ, iE, iF, iG, iH, iI, iJ, iK, iL, qK, iM, qL, qM, iN, iO int32
	var qN, iP, qO, iQ, qP, qQ, qR, qS, iR, iS, qT, iT, qU, qV, qW, qX int32
	var aS, cK, iU, iV, qY, iW, qZ, q0, q1, q2, q3, iX, q4, iY, q5, aT int32
	var iZ, i0, q6, i1, q7, cL, q8, q9, ra, rb, rc, i2, U, i3, cM, rd int32
	var re, aU, rf, i4, i5, i6, rg, i7, rh, i8, ri, rj, B, cN, i9, rk int32
	var ja, rl, jb, rm, rn, ae, ro, rp, rq, jc, aV, rr, jd, je, jf, jg int32
	var jh, ji, jj, bH, rs, rt, ru, aW, rv, rw, rx, ry, af, jk, bI, jl int32
	var jm, aX, rz, bJ, rA, rB, aY, jn, ag, jo, ah, jp, aZ, bK, rC, rD int32
	var cO, rE, cP, jq, jr, J, cQ, js, rF, jt, rG, rH, ai, cR, rI, ju int32
	var rJ, jv, rK, rL, V, cS, jw, jx, rM, rN, jy, jz, jA, cT, jB, jC int32
	var jD, rO, jE, rP, jF, rQ, rR, rS, rT, jG, cU, rU, jH, rV, jI, rW int32
	var rX, p, cV, jJ, cW, rY, rZ, jK, jL, cX, jM, jN, jO, r0, bL, r1 int32
	var jP, r2, jQ, r3, r4, jR, jS, cY, jT, jU, bM, r5, r6, r7, r8, r9 int32
	var sa, C, D, sb, sc, sd, cZ, a0, se, sf, sg, jV, sh, jW, si, sj int32
	var sk, sl, sm, c0, jX, sn, jY, so, sp, sq, sr, jZ, j0, ss, st, su int32
	var sv, c1, sw, sx, sy, sz, sA, sB, c2, sC, sD, K, L, sE, sF, sG int32
	var u, v, sH, c3, sI, sJ, sK, c4, j1, sL, j2, sM, sN, a1, j3, sO int32
	var j4, sP, j5, sQ, sR, sS, sT, j6, j7, sU, sV, a2, j8, j9, bN, sW int32
	var sX, sY, sZ, bO, s0, s1, s2, s3, bP, s4, s5, ka, kb, kc, kd, g int32
	var h, ke, kf, kg, d, e, kh, j, k, l, n, o, bQ, ki, kj, a3 int32
	var a4, a5, a6, a7, kk, kl, W, X, Y, aj, ak, al, am, an, bR, km int32
	var kn, ko, kp, kq, a8, a9, ba, bb, bc, bS, kr, ks, bT, kt, ku, kv int32
	var bd, kw, be, bf, bg, kx, ky, kz, kA, kB, kC, kD, kE int32
	i = 0
	kF = m.G0
	b = kF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c5 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c5 + 1
a2:
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c6 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c6 + 1
a3:
	kG = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	if l2 == c7 {
		goto c
	}
	kH = m.G5
	if l2 == kH {
		goto a4
	}
	kI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kJ = m.G14
	if kI != kJ {
		goto a5
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if kK != 1 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bU = ao & 32
	c8 = int32(uint32(ao)>>2) & 7
	if c8 == 1 {
		goto a6
	}
	if c8 != 2 {
		goto a7
	}
	if bU == 0 {
		goto a8
	}
	if ao&64 != 0 {
		goto a9
	}
	c9 = 28
ba:
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(l2+c9))))
	ap = kL
l:
	if ap != 114 {
		goto z
	}
c:
	dK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dK {
		goto R
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dL
	if dL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
bb:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dM
	dN = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[99])))
	b2 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[100])))
	lG = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, lF, b2, lG)
	a = m.M
	if ax == dM {
		goto bc
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dO {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dO + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	E = ax
be:
	lK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lL = m.G23
	if lK == lL {
		goto bf
	}
	ay = E
	Z = 0
	dV = b + 4
	dW = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	lM = Fn10894(m, ay, dV, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lM
	if Z == 0 {
		goto A
	}
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dX {
		goto A
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dY
	if dY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d0 {
		goto S
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d1
	if d1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bl != 0 {
		goto bh
	}
	W = 0
	X = dZ
	Y = 1455
h:
	aj = l1
	ak = W
	al = 0
	am = X
	an = Y
T:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bR == 0 {
		a8 = aj
		a9 = ak
		ba = al
		bb = am
		bc = an
		goto m
	}
	km = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < km {
		a8 = aj
		a9 = ak
		ba = al
		bb = am
		bc = an
		goto m
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kn
	if kn != 0 {
		a8 = aj
		a9 = ak
		ba = al
		bb = am
		bc = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	a8 = aj
	a9 = ak
	ba = al
	bb = am
	bc = an
m:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS == 0 {
		goto B
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kr {
		goto B
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ks
	if ks != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
B:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bT == 0 {
		goto C
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kt {
		goto C
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ku
	if ku != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
C:
	kv = m.G1
	Fn10885(m, kv+75747, bc, kv+2805)
	a = m.M
	bd = a8
	kw = 0
	be = a9
	bf = ba
	bg = bb
bi:
	if bg == 0 {
		goto D
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kx {
		goto D
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ky
	if ky != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
D:
	if be == 0 {
		goto E
	}
	kz = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kz {
		goto E
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kA
	if kA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
E:
	if bf == 0 {
		goto F
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kB {
		goto F
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kC
	if kC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
F:
	if bd == 0 {
		goto G
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kD {
		goto G
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kE
	if kE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
G:
	m.G0 = b + 64
	return kw
U:
	kq = 0
	a8 = l1
	a9 = kq
	ba = ko
	bb = kq
	bc = kp
	goto m
V:
	kl = 0
	W = kl
	X = kl
	Y = kk
	goto h
i:
	aj = a7
	ak = a3
	al = a4
	am = a5
	an = a6
	goto T
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bQ == 0 {
		a3 = j
		a4 = k
		a5 = l
		a6 = n
		a7 = o
		goto i
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ki {
		a3 = j
		a4 = k
		a5 = l
		a6 = n
		a7 = o
		goto i
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kj
	if kj != 0 {
		a3 = j
		a4 = k
		a5 = l
		a6 = n
		a7 = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	a3 = j
	a4 = k
	a5 = l
	a6 = n
	a7 = o
	goto i
a:
	kh = 0
	j = kh
	k = d
	l = kh
	n = e
	o = l1
	goto d
n:
	d = bi
	e = 1452
	goto a
o:
	dw = 0
	ln = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[101])))
	if l2 == dx {
		aw = dw
		goto p
	}
	lo = m.G5
	if l2 != lo {
		goto bj
	}
	aw = 1
p:
	dF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dF {
		goto W
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dG
	if dG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
W:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bY
	if aw == bY {
		goto bb
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lC
	lD = m.G26
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	b0 = Fn10894(m, lE, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b0
	Fn10863(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bZ
	if b0 != 0 {
		goto bk
	}
	ko = bY
	kp = 1453
	goto U
H:
	la = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[103])))
	if l2 == do {
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lc = m.G14
	if lb != lc {
		goto bl
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ld != 1 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bW = as & 32
	dp = int32(uint32(as)>>2) & 7
	if dp == 1 {
		goto bm
	}
	if dp != 2 {
		goto bn
	}
	if bW == 0 {
		goto bo
	}
	if as&64 != 0 {
		goto bp
	}
	dq = 28
bq:
	le = int32(*(*uint16)(unsafe.Add(a, uint32(l2+dq))))
	at = le
q:
	if at == 120 {
		goto c
	}
	goto o
br:
	dm = 0
	k9 = m.Env.PyObject_RichCompare(m, l2, df, int32(3))
	a = m.M
	dn = Fn11058(m, k9)
	a = m.M
	if dn < dm {
		bi = dm
		goto n
	}
	if dn == 0 {
		goto c
	}
	goto H
j:
	if ar == 119 {
		goto c
	}
	goto H
bs:
	if bV == 0 {
		goto bt
	}
	if aq&64 != 0 {
		goto bu
	}
	dk = 28
bv:
	dl = l2 + dk
bw:
	k8 = *(*int32)(unsafe.Add(a, uint32(dl)))
	ar = k8
	goto j
bx:
	k5 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(k5))))
	ar = k6
	goto j
by:
	if bV == 0 {
		goto bz
	}
	if aq&64 != 0 {
		goto bA
	}
	dj = 28
bB:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+dj))))
	ar = k2
	goto j
a4:
	di = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[104])))
	k0 = m.G5
	if kZ == k0 {
		goto c
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[103])))
	if l2 == k1 {
		goto c
	}
	goto o
z:
	kU = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[104])))
	if l2 == df {
		goto c
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kW = m.G14
	if kV != kW {
		goto br
	}
	kX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if kX != 1 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bV = aq & 32
	dg = int32(uint32(aq)>>2) & 7
	if dg == 1 {
		goto by
	}
	if dg != 2 {
		goto bs
	}
	if bV == 0 {
		goto bx
	}
	if aq&64 != 0 {
		goto bC
	}
	dh = 28
bD:
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(l2+dh))))
	ar = kY
	goto j
a5:
	dd = 0
	kT = m.Env.PyObject_RichCompare(m, l2, c7, int32(3))
	a = m.M
	de = Fn11058(m, kT)
	a = m.M
	if de < dd {
		bi = dd
		goto n
	}
	if de == 0 {
		goto c
	}
	goto z
a7:
	if bU == 0 {
		goto bE
	}
	if ao&64 != 0 {
		goto bF
	}
	db = 28
bG:
	dc = l2 + db
bH:
	kS = *(*int32)(unsafe.Add(a, uint32(dc)))
	ap = kS
	goto l
a8:
	kP = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(kP))))
	ap = kQ
	goto l
a6:
	if bU == 0 {
		goto bI
	}
	if ao&64 != 0 {
		goto bJ
	}
	da = 28
bK:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(l2+da))))
	ap = kM
	goto l
a9:
	c9 = 20
	goto ba
bI:
	kN = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(kN))))
	ap = kO
	goto l
bJ:
	da = 20
	goto bK
bE:
	kR = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dc = kR
	goto bH
bF:
	db = 20
	goto bG
bC:
	dh = 20
	goto bD
bz:
	k3 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	ar = k4
	goto j
bA:
	dj = 20
	goto bB
bt:
	k7 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dl = k7
	goto bw
bu:
	dk = 20
	goto bv
bl:
	du = 0
	lm = m.Env.PyObject_RichCompare(m, l2, do, int32(3))
	a = m.M
	dv = Fn11058(m, lm)
	a = m.M
	if dv < du {
		bi = du
		goto n
	}
	if dv == 0 {
		goto c
	}
	goto o
bn:
	if bW == 0 {
		goto bL
	}
	if as&64 != 0 {
		goto bM
	}
	ds = 28
bN:
	dt = l2 + ds
bO:
	ll = *(*int32)(unsafe.Add(a, uint32(dt)))
	at = ll
	goto q
bo:
	li = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(li))))
	at = lj
	goto q
bm:
	if bW == 0 {
		goto bP
	}
	if as&64 != 0 {
		goto bQ
	}
	dr = 28
bR:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(l2+dr))))
	at = lf
	goto q
bp:
	dq = 20
	goto bq
bP:
	lg = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(lg))))
	at = lh
	goto q
bQ:
	dr = 20
	goto bR
bL:
	lk = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dt = lk
	goto bO
bM:
	ds = 20
	goto bN
bj:
	lp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lq = m.G14
	if lp != lq {
		goto bS
	}
	lr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if lr != 1 {
		goto bT
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bX = au & 32
	dy = int32(uint32(au)>>2) & 7
	if dy == 1 {
		goto bU
	}
	if dy != 2 {
		goto bV
	}
	if bX == 0 {
		goto bW
	}
	if au&64 != 0 {
		goto bX
	}
	dz = 28
bY:
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(l2+dz))))
	av = ls
r:
	if av == 97 {
		aw = dw
		goto p
	}
bT:
	aw = 1
	goto p
bS:
	dD = 0
	lA = m.Env.PyObject_RichCompare(m, l2, dx, int32(3))
	a = m.M
	dE = Fn11058(m, lA)
	a = m.M
	if dE < dD {
		bi = dD
		goto n
	}
	aw = dE
	goto p
bV:
	if bX == 0 {
		goto bZ
	}
	if au&64 != 0 {
		goto b0
	}
	dB = 28
b1:
	dC = l2 + dB
b2:
	lz = *(*int32)(unsafe.Add(a, uint32(dC)))
	av = lz
	goto r
bW:
	lw = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(lw))))
	av = lx
	goto r
bU:
	if bX == 0 {
		goto b3
	}
	if au&64 != 0 {
		goto b4
	}
	dA = 28
b5:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(l2+dA))))
	av = lt
	goto r
bX:
	dz = 20
	goto bY
b3:
	lu = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	av = lv
	goto r
b4:
	dA = 20
	goto b5
bZ:
	ly = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dC = ly
	goto b2
b0:
	dB = 20
	goto b1
bk:
	bh = 0
	Fn10935(m, b0, bh, bh, bh)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dH {
		goto X
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = dI
	if dI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
X:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dJ
	W = dJ
	X = bh
	Y = 1453
	goto h
bc:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto Y
	}
	lH = m.G18
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = m.Env.PyErr_GivenExceptionMatches(m, dP, lI)
	a = m.M
	if lJ != 0 {
		goto b6
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	d = dQ
	e = 1455
	goto a
Y:
	b3 = Fn10904(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3
	if b3 != 0 {
		E = b3
		goto be
	}
	d = 0
	e = 1455
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bf:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dR {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dR + 1
b7:
	dS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dS {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dS + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk
	dT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dT {
		goto Z
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dU
	if dU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	ay = bk
	Z = bj
	dV = b
	dW = 2
	goto bg
bh:
	d2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d2 {
		goto aa
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = d3
	if d3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aa:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d4
	lN = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[105])))
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(lO)+76))
	if d6 == d4 {
		goto b9
	}
	lP = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, l0, d5, l4)
	a = m.M
	d7 = lP
ca:
	d8 = 0
	if d8 <= d7 {
		goto cb
	}
	d = d8
	e = 1457
	goto a
b9:
	lQ = m.Env.PyObject_SetAttr(m, l0, d5, l4)
	a = m.M
	d7 = lQ
	goto ca
cb:
	lR = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[106])))
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(lS)+76))
	if ea == 0 {
		goto cc
	}
	lT = m.G10
	lU = m.T0[ea].(func(*base.Module, int32, int32, int32) int32)(m, l0, d9, lT)
	a = m.M
	eb = lU
cd:
	ec = 0
	if ec <= eb {
		goto ce
	}
	d = ec
	e = 1458
	goto a
cc:
	lV = m.G10
	lW = m.Env.PyObject_SetAttr(m, l0, d9, lV)
	a = m.M
	eb = lW
	goto cd
ce:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[107])))
	ef = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[108])))
	lX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(lX)+76))
	if eg == 0 {
		goto cf
	}
	lY = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, l0, ef, ee)
	a = m.M
	eh = lY
cg:
	ei = 0
	if ei <= eh {
		goto ch
	}
	d = ei
	e = 1459
	goto a
cf:
	lZ = m.Env.PyObject_SetAttr(m, l0, ef, ee)
	a = m.M
	eh = lZ
	goto cg
ch:
	bm = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	if bm == 0 {
		kk = 1460
		goto V
	}
	l8 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[109])))
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(l9)+76))
	if ek == 0 {
		goto ci
	}
	ma = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, l0, ej, bm)
	a = m.M
	el = ma
cj:
	em = 0
	if em <= el {
		goto ck
	}
	d = em
	e = 1460
	goto a
ci:
	mb = m.Env.PyObject_SetAttr(m, l0, ej, bm)
	a = m.M
	el = mb
	goto cj
ck:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	en = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < en {
		goto ab
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = eo
	if eo != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ab:
	ep = 0
	bn = m.Env.PyList_New(m, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	if bn == 0 {
		W = 0
		X = ep
		Y = 1461
		goto h
	}
	mc = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[110])))
	md = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	er = *(*int32)(unsafe.Add(a, uint32(md)+76))
	if er == 0 {
		goto cl
	}
	me = m.T0[er].(func(*base.Module, int32, int32, int32) int32)(m, l0, eq, bn)
	a = m.M
	es = me
cm:
	et = 0
	if et <= es {
		goto cn
	}
	d = et
	e = 1461
	goto a
cl:
	mf = m.Env.PyObject_SetAttr(m, l0, eq, bn)
	a = m.M
	es = mf
	goto cm
cn:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eu = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eu {
		goto ac
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ev
	if ev != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ac:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ew
	mg = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[111])))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(mh)+76))
	if ey == ew {
		goto co
	}
	mi = m.T0[ey].(func(*base.Module, int32, int32, int32) int32)(m, l0, ex, l3)
	a = m.M
	ez = mi
cp:
	eA = 0
	if eA <= ez {
		goto cq
	}
	d = eA
	e = 1462
	goto a
co:
	mj = m.Env.PyObject_SetAttr(m, l0, ex, l3)
	a = m.M
	ez = mj
	goto cp
cq:
	mk = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[112])))
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(ml)+76))
	if eC == 0 {
		goto cr
	}
	mm = m.T0[eC].(func(*base.Module, int32, int32, int32) int32)(m, l0, eB, l5)
	a = m.M
	eD = mm
cs:
	eE = 0
	if eE <= eD {
		goto ct
	}
	d = eE
	e = 1463
	goto a
cr:
	mn = m.Env.PyObject_SetAttr(m, l0, eB, l5)
	a = m.M
	eD = mn
	goto cs
ct:
	mo = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[113])))
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(mp)+76))
	if eG == 0 {
		goto cu
	}
	mq = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, l0, eF, l2)
	a = m.M
	eH = mq
cv:
	eI = 0
	if eI <= eH {
		goto cw
	}
	d = eI
	e = 1464
	goto a
cu:
	mr = m.Env.PyObject_SetAttr(m, l0, eF, l2)
	a = m.M
	eH = mr
	goto cv
cw:
	ms = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[114])))
	mt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(mt)+76))
	if eK == 0 {
		goto cx
	}
	mu = m.G5
	mv = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, l0, eJ, mu)
	a = m.M
	eL = mv
cy:
	eM = 0
	if eM <= eL {
		goto cz
	}
	d = eM
	e = 1465
	goto a
cx:
	mw = m.G5
	mx = m.Env.PyObject_SetAttr(m, l0, eJ, mw)
	a = m.M
	eL = mx
	goto cy
cz:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[115])))
	eP = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[116])))
	my = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(my)+76))
	if eQ == 0 {
		goto cA
	}
	mz = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, eP, eO)
	a = m.M
	eR = mz
cB:
	eS = 0
	if eS <= eR {
		goto cC
	}
	d = eS
	e = 1466
	goto a
cA:
	mA = m.Env.PyObject_SetAttr(m, l0, eP, eO)
	a = m.M
	eR = mA
	goto cB
cC:
	mB = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[117])))
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(mC)+76))
	if eU == 0 {
		goto cD
	}
	mD = m.T0[eU].(func(*base.Module, int32, int32, int32) int32)(m, l0, eT, l6)
	a = m.M
	eV = mD
cE:
	eW = 0
	if eW <= eV {
		goto cF
	}
	d = eW
	e = 1467
	goto a
cD:
	mE = m.Env.PyObject_SetAttr(m, l0, eT, l6)
	a = m.M
	eV = mE
	goto cE
cF:
	mF = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[118])))
	mG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(mG)+76))
	if eY == 0 {
		goto cG
	}
	mH = m.T0[eY].(func(*base.Module, int32, int32, int32) int32)(m, l0, eX, l7)
	a = m.M
	eZ = mH
cH:
	e0 = 0
	if e0 <= eZ {
		goto cI
	}
	d = e0
	e = 1468
	goto a
cG:
	mI = m.Env.PyObject_SetAttr(m, l0, eX, l7)
	a = m.M
	eZ = mI
	goto cH
cI:
	mJ = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[118])))
	mK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if e2 == 0 {
		goto cJ
	}
	mL = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, l0, e1)
	a = m.M
	w = mL
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	if w != 0 {
		goto cL
	}
	kk = 1471
	goto V
cJ:
	mM = m.Env.PyObject_GetAttr(m, l0, e1)
	a = m.M
	w = mM
	goto cK
cL:
	mN = m.G9
	if w == mN {
		goto ad
	}
	mO = m.G10
	if w == mO {
		goto ad
	}
	mP = m.G5
	if w != mP {
		goto cM
	}
ad:
	mQ = m.G9
	e5 = base.B2i32(w != mQ)
	bo = w
cN:
	e6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < e6 {
		goto ae
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = e7
	if e7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ae:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e8
	if e5 != 0 {
		goto I
	}
	mS = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[98])))
	if l2 == e9 {
		goto I
	}
	mT = m.G5
	if l2 == mT {
		goto cO
	}
	mU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mV = m.G14
	if mU != mV {
		goto cP
	}
	mW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if mW != 1 {
		goto cQ
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	b6 = az & 32
	fa = int32(uint32(az)>>2) & 7
	if fa == 1 {
		goto cR
	}
	if fa != 2 {
		goto cS
	}
	if b6 == 0 {
		goto cT
	}
	if az&64 != 0 {
		goto cU
	}
	fb = 28
cV:
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(l2+fb))))
	aA = mX
s:
	if aA == 114 {
		ff = 2
		goto cW
	}
cQ:
	ff = 3
cW:
	fi = base.B2i32(3 == ff)
cX:
	if fi == 0 {
		goto I
	}
cO:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = m7
	m8 = m.G26
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	b7 = Fn10894(m, m9, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b7
	Fn10863(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	fj = 1472
	if b7 != 0 {
		goto cY
	}
	W = bp
	X = 0
	Y = fj
	goto h
af:
	d = kg
	e = 1471
	goto a
cM:
	e3 = 0
	e4 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if e4 < e3 {
		kg = e3
		goto af
	}
	mR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e5 = base.B2i32(e4 == 0)
	bo = mR
	goto cN
I:
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[120])))
	aB = Fn10883(m, nb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	if aB == 0 {
		kf = e8
		goto ag
	}
	nc = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[121])))
	nd = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if fo == 0 {
		goto cZ
	}
	ne = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, aB, fn)
	a = m.M
	N = ne
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	if N != 0 {
		goto c1
	}
	d = 0
	e = 1476
	goto a
cP:
	fg = 0
	m5 = m.Env.PyObject_RichCompare(m, l2, e9, int32(3))
	a = m.M
	fh = Fn11058(m, m5)
	a = m.M
	if fh < fg {
		kg = fg
		goto af
	}
	fi = fh
	goto cX
cS:
	if b6 == 0 {
		goto c2
	}
	if az&64 != 0 {
		goto c3
	}
	fd = 28
c4:
	fe = l2 + fd
c5:
	m4 = *(*int32)(unsafe.Add(a, uint32(fe)))
	aA = m4
	goto s
cT:
	m1 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(m1))))
	aA = m2
	goto s
cR:
	if b6 == 0 {
		goto c6
	}
	if az&64 != 0 {
		goto c7
	}
	fc = 28
c8:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(l2+fc))))
	aA = mY
	goto s
cU:
	fb = 20
	goto cV
c6:
	mZ = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ))))
	aA = m0
	goto s
c7:
	fc = 20
	goto c8
c2:
	m3 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	fe = m3
	goto c5
c3:
	fd = 20
	goto c4
cY:
	bq = 0
	Fn10935(m, b7, bq, bq, bq)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fk = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fk {
		goto ah
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = fl
	if fl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ah:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fm
	W = fm
	X = bq
	Y = fj
	goto h
ag:
	W = 0
	X = kf
	Y = 1476
	goto h
cZ:
	nf = m.Env.PyObject_GetAttr(m, aB, fn)
	a = m.M
	N = nf
	goto c0
c1:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fp = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fp {
		goto ai
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = fq
	if fq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ai:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fr
	fs = m.Env.PyObject_IsInstance(m, l1, N)
	a = m.M
	if fs == -1 {
		kf = fr
		goto ag
	}
	ft = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ft {
		goto aj
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fu
	if fu != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fv
	if fs != 0 {
		goto c9
	}
	c = l1
da:
	nq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(nq)+87)))
	ns = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[122])))
	nt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(nt)+76))
	if nr&16 == 0 {
		goto db
	}
	nu = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[107])))
	if bt == 0 {
		goto dc
	}
	nv = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, l0, bs, fL)
	a = m.M
	fM = nv
dd:
	fN = 0
	if fN <= fM {
		goto de
	}
	g = fN
	h = 1480
b:
	ke = 0
	j = ke
	k = g
	l = ke
	n = h
	o = c
	goto d
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[120])))
	F = Fn10883(m, nh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	if F == 0 {
		ko = fv
		kp = 1477
		goto U
	}
	ni = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[123])))
	nj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(nj)+72))
	if fx == 0 {
		goto df
	}
	nk = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, F, fw)
	a = m.M
	q = nk
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	fy = 1477
	if q != 0 {
		goto dh
	}
	d = 0
	e = fy
	goto a
df:
	nl = m.Env.PyObject_GetAttr(m, F, fw)
	a = m.M
	q = nl
	goto dg
dh:
	fz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fz {
		goto ak
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fA
	if fA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	nm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nn = m.G23
	if nm == nn {
		goto di
	}
	fF = -2147483647
	aC = q
	fG = b + 4
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	no = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = no
	cb = Fn10894(m, aC, fG, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb
	np = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, np)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fH {
		goto al
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fI
	if fI != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
al:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cc
	if cb == cc {
		d = cc
		e = fy
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fJ {
		goto am
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fK
	if fK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	c = cb
	goto da
di:
	ca = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fB {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fB + 1
dk:
	fC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fC {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fC + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	fD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fD {
		goto an
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fE
	if fE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	fF = 2
	aC = br
	fG = b
	goto dj
ao:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(gI))) = gJ
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[124])))
	gM = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[125])))
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(oH)+76))
	if gN == gJ {
		goto dm
	}
	oI = m.T0[gN].(func(*base.Module, int32, int32, int32) int32)(m, l0, gM, gL)
	a = m.M
	gO = oI
dn:
	gP = 0
	if gP <= gO {
		goto do
	}
	j = s
	k = gP
	l = t
	n = 1498
	o = c
	goto d
db:
	ot = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[124])))
	if bt == 0 {
		goto dp
	}
	ou = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, l0, bs, gv)
	a = m.M
	gw = ou
dq:
	gx = 0
	if gx <= gw {
		goto dr
	}
	g = gx
	h = 1495
	goto b
dc:
	nw = m.Env.PyObject_SetAttr(m, l0, bs, fL)
	a = m.M
	fM = nw
	goto dd
de:
	nx = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[126])))
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(ny)+76))
	if fP == 0 {
		goto ds
	}
	nz = m.T0[fP].(func(*base.Module, int32, int32, int32) int32)(m, l0, fO, c)
	a = m.M
	fQ = nz
dt:
	cd = 0
	if cd <= fQ {
		goto du
	}
	g = cd
	h = 1481
	goto b
ds:
	nA = m.Env.PyObject_SetAttr(m, l0, fO, c)
	a = m.M
	fQ = nA
	goto dt
du:
	f = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	G = 1482
	if f == 0 {
		g = cd
		h = G
		goto b
	}
	fR = 0
	fS = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[98])))
	nC = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[127])))
	nD = m.Env.PyDict_SetItem(m, f, nB, nC)
	a = m.M
	if nD < fR {
		g = fR
		h = G
		goto b
	}
	fT = 0
	fU = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[104])))
	nF = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[128])))
	nG = m.Env.PyDict_SetItem(m, f, nE, nF)
	a = m.M
	if nG < fT {
		g = fT
		h = G
		goto b
	}
	fV = 0
	fW = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[103])))
	nI = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[129])))
	nJ = m.Env.PyDict_SetItem(m, f, nH, nI)
	a = m.M
	if nJ < fV {
		g = fV
		h = G
		goto b
	}
	fX = 0
	fY = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[101])))
	nL = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[130])))
	nM = m.Env.PyDict_SetItem(m, f, nK, nL)
	a = m.M
	if nM < fX {
		g = fX
		h = G
		goto b
	}
	fZ = 0
	f0 = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[130])))
	nO = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[128])))
	nP = m.Env.PyDict_SetItem(m, f, nN, nO)
	a = m.M
	if nP < fZ {
		g = fZ
		h = G
		goto b
	}
	f1 = 0
	f2 = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[128])))
	nR = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[131])))
	nS = m.Env.PyDict_SetItem(m, f, nQ, nR)
	a = m.M
	if nS < f1 {
		g = f1
		h = G
		goto b
	}
	ce = 0
	f3 = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[129])))
	nU = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[132])))
	nV = m.Env.PyDict_SetItem(m, f, nT, nU)
	a = m.M
	if nV < ce {
		g = ce
		h = G
		goto b
	}
	cf = Fn11210(m, f, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	if cf == 0 {
		j = 0
		k = ce
		l = f
		n = 1484
		o = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	x = cf
dv:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10882(m, aD, b+44, b+40, b+36)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[133])))
	aE = Fn10883(m, nX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	if aE != 0 {
		goto dw
	}
	nY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bw = nY
J:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, oc)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	Fn10863(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	od = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10863(m, od)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx
	oe = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10863(m, oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx
	of = m.G54
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	oh = Fn10884(m, aD, og)
	a = m.M
	if oh != 0 {
		goto dx
	}
	by = 1487
K:
	oq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	or = *(*int32)(unsafe.Add(a, uint32(b)+40))
	os = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10887(m, aD, oq, or, os)
	a = m.M
	j = x
	k = 0
	l = f
	n = by
	o = c
	goto d
dy:
	om = m.Env.PyThreadState_Get(m)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	op = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10926(m, om, on, oo, op)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	by = 1492
	goto K
dw:
	nZ = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[134])))
	n0 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if f5 == 0 {
		goto dz
	}
	n1 = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, aE, f4)
	a = m.M
	r = n1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	if r != 0 {
		goto dB
	}
	bw = 0
	goto J
dz:
	n2 = m.Env.PyObject_GetAttr(m, aE, f4)
	a = m.M
	r = n2
	goto dA
dB:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f6 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < f6 {
		goto ap
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = f7
	if f7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ap:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f8
	n3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n4 = m.G23
	if n3 == n4 {
		goto dC
	}
	aF = f8
	bu = -2147483646
	bv = b + 4
	O = r
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	P = Fn10894(m, O, bv, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	Fn10863(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gd {
		goto aq
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ge
	if ge != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci
	if P == ci {
		bw = ci
		goto J
	}
	n5 = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[135])))
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(n6)+76))
	if gg == 0 {
		goto dD
	}
	n7 = m.T0[gg].(func(*base.Module, int32, int32, int32) int32)(m, l0, gf, P)
	a = m.M
	gh = n7
dE:
	gi = 0
	if gh < gi {
		bw = gi
		goto J
	}
	gj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gj {
		goto ar
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gk
	if gk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10863(m, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cj
	oa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10863(m, oa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	ob = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10863(m, ob)
	a = m.M
	s = x
	gI = b + 36
	t = f
	goto ao
dC:
	aa = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(r)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f9 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = f9 + 1
dF:
	ga = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ga {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ga + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ch = 3
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		aF = aa
		bu = ch
		bv = b
		O = ab
		goto L
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gc
	if gc != 0 {
		aF = aa
		bu = ch
		bv = b
		O = ab
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aF = aa
	bu = ch
	bv = b
	O = ab
	goto L
dD:
	n8 = m.Env.PyObject_SetAttr(m, l0, gf, P)
	a = m.M
	gh = n8
	goto dE
dx:
	gl = m.G1
	Fn10885(m, gl+75747, 1487, gl+2805)
	a = m.M
	Fn10886(m, aD, b+52, b+56, b+48)
	a = m.M
	gm = m.Env.PyDict_Contains(m, f, x)
	a = m.M
	if !(0 <= gm) {
		by = 1489
		goto K
	}
	if gm != 1 {
		goto dy
	}
	ck = Fn11210(m, f, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ck
	if ck == 0 {
		by = 1490
		goto K
	}
	gn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gn {
		goto as
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gp
	if gp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gq = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gq {
		goto at
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gr
	if gr != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gs = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gs {
		goto au
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gt
	if gt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
au:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gu
	oi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10863(m, oi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gu
	oj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ok = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ol = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10887(m, aD, oj, ok, ol)
	a = m.M
	x = ck
	goto dv
dp:
	ov = m.Env.PyObject_SetAttr(m, l0, bs, gv)
	a = m.M
	gw = ov
	goto dq
dr:
	ow = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[135])))
	ox = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(ox)+76))
	if gz == 0 {
		goto dH
	}
	oy = m.T0[gz].(func(*base.Module, int32, int32, int32) int32)(m, l0, gy, c)
	a = m.M
	gA = oy
dI:
	co = 0
	if co <= gA {
		goto dJ
	}
	g = co
	h = 1496
	goto b
dH:
	oz = m.Env.PyObject_SetAttr(m, l0, gy, c)
	a = m.M
	gA = oz
	goto dI
dJ:
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[136])))
	oC = m.G5
	bz = Fn11186(m, c, oB, oC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	gB = 1497
	if bz == 0 {
		g = co
		h = gB
		goto b
	}
	oD = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[126])))
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(oE)+76))
	if gD == 0 {
		goto dK
	}
	oF = m.T0[gD].(func(*base.Module, int32, int32, int32) int32)(m, l0, gC, bz)
	a = m.M
	gE = oF
dL:
	gF = 0
	if gE < gF {
		g = gF
		h = gB
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gG {
		goto av
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = gH
	if gH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
av:
	s = 0
	gI = b + 48
	t = 0
	goto ao
dK:
	oG = m.Env.PyObject_SetAttr(m, l0, gC, bz)
	a = m.M
	gE = oG
	goto dL
dm:
	oJ = m.Env.PyObject_SetAttr(m, l0, gM, gL)
	a = m.M
	gO = oJ
	goto dn
do:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gQ
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[137])))
	H = Fn10883(m, oL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	if H == 0 {
		j = s
		k = gQ
		l = t
		n = 1499
		o = c
		goto d
	}
	oM = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[138])))
	oN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if gS == 0 {
		goto dM
	}
	oO = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, H, gR)
	a = m.M
	cq = oO
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cq
	gT = 1499
	if cq != 0 {
		goto dO
	}
	aj = c
	ak = s
	al = 0
	am = t
	an = gT
	goto T
dM:
	oP = m.Env.PyObject_GetAttr(m, H, gR)
	a = m.M
	cq = oP
	goto dN
dO:
	gU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gU {
		goto aw
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gV
	if gV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oQ = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	oR = m.G23
	if oQ == oR {
		goto dP
	}
	bA = b + 4
	bB = -2147483648
	aG = 0
M:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	bC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q = Fn10894(m, bC, bA, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	Fn10863(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g1 {
		goto ax
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g2
	if g2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ax:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cv
	if Q == cv {
		a3 = s
		a4 = cv
		a5 = t
		a6 = gT
		a7 = c
		goto i
	}
	oS = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[139])))
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(oT)+76))
	if g4 == 0 {
		goto dQ
	}
	oU = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, l0, g3, Q)
	a = m.M
	g5 = oU
dR:
	g6 = 0
	if g6 <= g5 {
		goto dS
	}
	j = s
	k = g6
	l = t
	n = 1499
	o = c
	goto d
dP:
	ac = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gW {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gW + 1
dT:
	gX = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gX {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gX + 1
dU:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cs
	cu = 1
	gY = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gY {
		bA = b
		bB = cu
		aG = ac
		goto M
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = gZ
	if gZ != 0 {
		bA = b
		bB = cu
		aG = ac
		goto M
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	bA = b
	bB = cu
	aG = ac
	goto M
dQ:
	oV = m.Env.PyObject_SetAttr(m, l0, g3, Q)
	a = m.M
	g5 = oV
	goto dR
dS:
	g7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g7 {
		goto ay
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g8
	if g8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ay:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g9
	oW = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[140])))
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(oX)+76))
	if hb == g9 {
		goto dV
	}
	oY = m.G9
	oZ = m.T0[hb].(func(*base.Module, int32, int32, int32) int32)(m, l0, ha, oY)
	a = m.M
	hc = oZ
dW:
	hd = 0
	if hd <= hc {
		goto dX
	}
	j = s
	k = hd
	l = t
	n = 1500
	o = c
	goto d
dV:
	o0 = m.G9
	o1 = m.Env.PyObject_SetAttr(m, l0, ha, o0)
	a = m.M
	hc = o1
	goto dW
dX:
	o2 = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[141])))
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(o3)+76))
	if hf == 0 {
		goto dY
	}
	o4 = m.G10
	o5 = m.T0[hf].(func(*base.Module, int32, int32, int32) int32)(m, l0, he, o4)
	a = m.M
	hg = o5
dZ:
	hh = 0
	if hh <= hg {
		goto d0
	}
	j = s
	k = hh
	l = t
	n = 1501
	o = c
	goto d
dY:
	o6 = m.G10
	o7 = m.Env.PyObject_SetAttr(m, l0, he, o6)
	a = m.M
	hg = o7
	goto dZ
d0:
	cw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10882(m, cw, b+36, b+40, b+44)
	a = m.M
	o8 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[98])))
	if l2 == hi {
		goto d1
	}
	o9 = m.G5
	if l2 == o9 {
		goto az
	}
	pa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pb = m.G14
	if pa != pb {
		goto d2
	}
	pc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pc != 1 {
		goto d3
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cx = aH & 32
	hj = int32(uint32(aH)>>2) & 7
	if hj == 1 {
		goto d4
	}
	if hj != 2 {
		goto d5
	}
	if cx == 0 {
		goto d6
	}
	if aH&64 != 0 {
		goto d7
	}
	hk = 28
d8:
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(l2+hk))))
	aI = pd
t:
	if aI == 114 {
		ho = 2
		goto d9
	}
d3:
	ho = 3
d9:
	hr = base.B2i32(2 == ho)
ea:
	if hr == 0 {
		goto az
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	hs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hs {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hs + 1
eb:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[142])))
	aJ = m.Env.PyObject_VectorcallMethod(m, pn, b, int32(-2147483647), bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	po = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, po)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	if aJ != 0 {
		goto ec
	}
	u = bD
	v = 1505
e:
	sH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, sH)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c3
	Fn10863(m, u)
	a = m.M
	Fn10863(m, c3)
	a = m.M
	sI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10863(m, sI)
	a = m.M
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10863(m, sJ)
	a = m.M
	sK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10863(m, sK)
	a = m.M
	c4 = m.G1
	Fn10885(m, c4+75747, v, c4+2805)
	a = m.M
	Fn10886(m, cw, b+48, b+52, b+56)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[135])))
	sL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(sL)+72))
	if j2 == c3 {
		goto ed
	}
	sM = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, l0, j1)
	a = m.M
	a1 = sM
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	if a1 != 0 {
		goto ef
	}
	bO = 1539
N:
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10887(m, cw, s0, s1, s2)
	a = m.M
	j = s
	k = a1
	l = t
	n = bO
	o = c
	goto d
k:
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10863(m, s3)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10863(m, s4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bP
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10863(m, s5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP
	ka = m.G5
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < kb {
		kd = ka
		goto eg
	}
	kc = m.G5
	*(*int32)(unsafe.Add(a, uint32(kc))) = kb + 1
	kd = kc
eg:
	bd = c
	kw = kd
	be = s
	bf = bP
	bg = t
	goto bi
az:
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cy {
		hw = cy
		goto eh
	}
	hv = cy + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hv
	hw = hv
eh:
	pp = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	if l2 == hx {
		cA = hw
		goto ei
	}
	pq = m.G5
	if l2 == pq {
		goto ej
	}
	pr = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ps = m.G14
	if pr != ps {
		goto ek
	}
	pt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pt != 1 {
		goto el
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cz = aK & 32
	hy = int32(uint32(aK)>>2) & 7
	if hy == 1 {
		goto em
	}
	if hy != 2 {
		goto en
	}
	if cz == 0 {
		goto eo
	}
	if aK&64 != 0 {
		goto ep
	}
	hz = 28
eq:
	pu = int32(*(*uint16)(unsafe.Add(a, uint32(l2+hz))))
	aL = pu
u:
	if aL == 119 {
		hD = 2
		goto er
	}
el:
	hD = 3
er:
	hG = base.B2i32(2 == hD)
es:
	if hG == 0 {
		goto et
	}
	pG = *(*int32)(unsafe.Add(a, uint32(l2)))
	cA = pG
ei:
	if 1073741823 < cA {
		goto aA
	}
	hH = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hH
	if hH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
eu:
	pU = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[106])))
	pV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(pV)+76))
	if hV == 0 {
		goto ev
	}
	pW = m.G9
	pX = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, l0, hU, pW)
	a = m.M
	hW = pX
ew:
	hX = 0
	if hX <= hW {
		goto ex
	}
	u = hX
	v = 1509
	goto e
d2:
	hp = 0
	pl = m.Env.PyObject_RichCompare(m, l2, hi, int32(2))
	a = m.M
	hq = Fn11058(m, pl)
	a = m.M
	if hp <= hq {
		hr = hq
		goto ea
	}
	u = hp
	v = 1504
	goto e
d5:
	if cx == 0 {
		goto ey
	}
	if aH&64 != 0 {
		goto ez
	}
	hm = 28
eA:
	hn = l2 + hm
eB:
	pk = *(*int32)(unsafe.Add(a, uint32(hn)))
	aI = pk
	goto t
d6:
	ph = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(ph))))
	aI = pi
	goto t
d4:
	if cx == 0 {
		goto eC
	}
	if aH&64 != 0 {
		goto eD
	}
	hl = 28
eE:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l2+hl))))
	aI = pe
	goto t
d7:
	hk = 20
	goto d8
eC:
	pf = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(pf))))
	aI = pg
	goto t
eD:
	hl = 20
	goto eE
ey:
	pj = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	hn = pj
	goto eB
ez:
	hm = 20
	goto eA
ec:
	ht = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ht {
		goto aB
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hu
	if hu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto k
f:
	sE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	sG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10887(m, aO, sE, sF, sG)
	a = m.M
	u = K
	v = L
	goto e
aC:
	sB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10863(m, sB)
	a = m.M
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2
	sC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn10863(m, sC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c2
	sD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10863(m, sD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c2
	goto k
O:
	Fn10863(m, cZ)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	se = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10863(m, se)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	sf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10863(m, sf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	sg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10863(m, sg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	jV = *(*int32)(unsafe.Add(a, uint32(aP)+88))
	if jV == a0 {
		jW = cD
		goto eF
	}
	sh = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	jW = sh
eF:
	si = m.G54
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	sk = m.G4
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	sm = Fn10937(m, jW, sl, sj)
	a = m.M
	if sm != 0 {
		goto eG
	}
	j0 = 1519
eH:
	ss = *(*int32)(unsafe.Add(a, uint32(b)+20))
	st = *(*int32)(unsafe.Add(a, uint32(b)+16))
	su = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10887(m, aP, ss, st, su)
	a = m.M
	K = 0
	L = j0
	goto f
v:
	rz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, rz)
	a = m.M
	bJ = 0
	Fn10863(m, bJ)
	a = m.M
	rA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10863(m, rA)
	a = m.M
	rB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10863(m, rB)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(U)+88))
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	if aY != 0 {
		goto eI
	}
	jn = 0
	aZ = jn
	bK = jn
P:
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[143])))
	cO = Fn10883(m, rD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	if cO != 0 {
		goto eJ
	}
	C = 0
	D = 1528
g:
	sb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	sc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	sd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10887(m, U, sb, sc, sd)
	a = m.M
	u = C
	v = D
	goto e
aD:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rw
	rx = m.G26
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	af = Fn10894(m, ry, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	Fn10863(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	jk = 1537
	if af == aW {
		u = aW
		v = jk
		goto e
	}
	bI = 0
	Fn10935(m, af, bI, bI, bI)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jl {
		goto aE
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jm
	if jm != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	u = bI
	v = jk
	goto e
aF:
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10882(m, U, b+24, b+28, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i3 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i3 + 1
eK:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[142])))
	aU = m.Env.PyObject_VectorcallMethod(m, re, b, int32(-2147483647), cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	rf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, rf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	if aU != 0 {
		goto eL
	}
	aX = 1525
	goto v
aG:
	if i2 == 0 {
		goto aD
	}
	goto aF
eM:
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10863(m, q7)
	a = m.M
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, q8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10863(m, q9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cL
	ra = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	rc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10887(m, aO, ra, rb, rc)
	a = m.M
	goto k
eN:
	qT = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[101])))
	if l2 == iT {
		goto aF
	}
	qU = m.G5
	if l2 == qU {
		goto aD
	}
	qV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qW = m.G14
	if qV != qW {
		goto eO
	}
	qX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if qX != 1 {
		goto eP
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cK = aS & 32
	iU = int32(uint32(aS)>>2) & 7
	if iU == 1 {
		goto eQ
	}
	if iU != 2 {
		goto eR
	}
	if cK == 0 {
		goto eS
	}
	if aS&64 != 0 {
		goto eT
	}
	iV = 28
eU:
	qY = int32(*(*uint16)(unsafe.Add(a, uint32(l2+iV))))
	aT = qY
w:
	if aT == 97 {
		iZ = 2
		goto eV
	}
eP:
	iZ = 3
eV:
	i2 = base.B2i32(2 == iZ)
	goto aG
x:
	hR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hR {
		goto aH
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hS
	if hS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aH:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hT
	if bE == hT {
		goto eN
	}
	goto eu
et:
	pH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[103])))
	if l2 != hI {
		goto eW
	}
	bE = 1
	goto x
ej:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[103])))
	pF = m.G5
	bE = base.B2i32(pE == pF)
	goto x
ek:
	hE = 0
	pC = m.Env.PyObject_RichCompare(m, l2, hx, int32(2))
	a = m.M
	hF = Fn11058(m, pC)
	a = m.M
	if hE <= hF {
		hG = hF
		goto es
	}
	u = hE
	v = 1506
	goto e
en:
	if cz == 0 {
		goto eX
	}
	if aK&64 != 0 {
		goto eY
	}
	hB = 28
eZ:
	hC = l2 + hB
e0:
	pB = *(*int32)(unsafe.Add(a, uint32(hC)))
	aL = pB
	goto u
eo:
	py = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(py))))
	aL = pz
	goto u
em:
	if cz == 0 {
		goto e1
	}
	if aK&64 != 0 {
		goto e2
	}
	hA = 28
e3:
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(l2+hA))))
	aL = pv
	goto u
ep:
	hz = 20
	goto eq
e1:
	pw = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	px = int32(*(*uint8)(unsafe.Add(a, uint32(pw))))
	aL = px
	goto u
e2:
	hA = 20
	goto e3
eX:
	pA = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	hC = pA
	goto e0
eY:
	hB = 20
	goto eZ
eW:
	pI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pJ = m.G14
	if pI != pJ {
		goto e4
	}
	pK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pK != 1 {
		goto e5
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cB = aM & 32
	hJ = int32(uint32(aM)>>2) & 7
	if hJ == 1 {
		goto e6
	}
	if hJ != 2 {
		goto e7
	}
	if cB == 0 {
		goto e8
	}
	if aM&64 != 0 {
		goto e9
	}
	hK = 28
fa:
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(l2+hK))))
	aN = pL
y:
	if aN == 120 {
		hO = 2
		goto fb
	}
e5:
	hO = 3
fb:
	bE = base.B2i32(2 == hO)
	goto x
e4:
	hP = 0
	pT = m.Env.PyObject_RichCompare(m, l2, hI, int32(2))
	a = m.M
	hQ = Fn11058(m, pT)
	a = m.M
	if hP <= hQ {
		bE = hQ
		goto x
	}
	u = hP
	v = 1506
	goto e
e7:
	if cB == 0 {
		goto fc
	}
	if aM&64 != 0 {
		goto fd
	}
	hM = 28
fe:
	hN = l2 + hM
ff:
	pS = *(*int32)(unsafe.Add(a, uint32(hN)))
	aN = pS
	goto y
e8:
	pP = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	pQ = int32(*(*uint16)(unsafe.Add(a, uint32(pP))))
	aN = pQ
	goto y
e6:
	if cB == 0 {
		goto fg
	}
	if aM&64 != 0 {
		goto fh
	}
	hL = 28
fi:
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(l2+hL))))
	aN = pM
	goto y
e9:
	hK = 20
	goto fa
fg:
	pN = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(pN))))
	aN = pO
	goto y
fh:
	hL = 20
	goto fi
fc:
	pR = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	hN = pR
	goto ff
fd:
	hM = 20
	goto fe
ev:
	pY = m.G9
	pZ = m.Env.PyObject_SetAttr(m, l0, hU, pY)
	a = m.M
	hW = pZ
	goto ew
ex:
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10882(m, aO, b+32, b+28, b+24)
	a = m.M
	p0 = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[135])))
	p1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(p1)+72))
	if hZ == 0 {
		goto fj
	}
	p2 = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, l0, hY)
	a = m.M
	y = p2
fk:
	if y == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	h0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h0 {
		h1 = y
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = h0 + 1
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h1 = p4
fl:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(b))) = h1
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[145])))
	R = m.Env.PyObject_VectorcallMethod(m, p6, b, int32(-2147483647), cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, p7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cC
	h2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h2 {
		goto aI
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h3
	if h3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aI:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h4
	if R == h4 {
		goto Q
	}
	p8 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[146])))
	p9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(p9)+76))
	if h6 == 0 {
		goto fm
	}
	qa = m.T0[h6].(func(*base.Module, int32, int32, int32) int32)(m, l0, h5, R)
	a = m.M
	h7 = qa
fn:
	if h7 < 0 {
		goto Q
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h8 {
		goto aJ
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h9
	if h9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aJ:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ia
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10882(m, aP, b+20, b+16, b+12)
	a = m.M
	qc = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[135])))
	qd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(qd)+72))
	if ic == ia {
		goto fo
	}
	qe = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, l0, ib)
	a = m.M
	I = qe
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	cD = 0
	if I == cD {
		cZ = cD
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	id = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < id {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = id + 1
fq:
	qg = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[146])))
	qh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(qh)+72))
	if ig == 0 {
		goto fr
	}
	qi = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, l0, ie)
	a = m.M
	S = qi
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	if S != 0 {
		goto ft
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cZ = qk
	goto O
fj:
	p3 = m.Env.PyObject_GetAttr(m, l0, hY)
	a = m.M
	y = p3
	goto fk
Q:
	qq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, qq)
	a = m.M
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	Fn10863(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	qr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10863(m, qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	qs = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10863(m, qs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	io = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	if io == z {
		ip = z
		goto fu
	}
	qt = *(*int32)(unsafe.Add(a, uint32(io)+4))
	ip = qt
fu:
	qu = m.G54
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	qw = m.G4
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	qy = Fn10937(m, ip, qx, qv)
	a = m.M
	if qy != 0 {
		goto fv
	}
	K = z
	L = 1511
	goto f
fm:
	qb = m.Env.PyObject_SetAttr(m, l0, h5, R)
	a = m.M
	h7 = qb
	goto fn
fo:
	qf = m.Env.PyObject_GetAttr(m, l0, ib)
	a = m.M
	I = qf
	goto fp
fr:
	qj = m.Env.PyObject_GetAttr(m, l0, ie)
	a = m.M
	S = qj
	goto fs
ft:
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	ih = 0
	aQ = m.Env.PyObject_VectorcallMethod(m, qm, b, int32(-2147483646), ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	Fn10863(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ii {
		goto aK
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ij
	if ij != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ik = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ik {
		goto aL
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = il
	if il != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aL:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cF
	if aQ == cF {
		cZ = cF
		goto O
	}
	im = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < im {
		goto aM
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = in
	if in != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aM:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	qn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn10863(m, qn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF
	qo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10863(m, qo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	qp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10863(m, qp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	goto aC
fv:
	cG = m.G1
	Fn10885(m, cG+75747, 1511, cG+2805)
	a = m.M
	Fn10886(m, aO, b+52, b+60, b+48)
	a = m.M
	bG = 1513
	qz = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[148])))
	A = Fn10883(m, qz)
	a = m.M
	if A == 0 {
		K = z
		L = bG
		goto f
	}
	qA = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[135])))
	qB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(qB)+72))
	if ir == 0 {
		goto fw
	}
	qC = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, l0, iq)
	a = m.M
	ad = qC
fx:
	if ad != 0 {
		goto fy
	}
	K = A
	L = bG
	goto f
fw:
	qD = m.Env.PyObject_GetAttr(m, l0, iq)
	a = m.M
	ad = qD
	goto fx
fy:
	qE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	qF = m.G23
	if qE == qF {
		goto fz
	}
	aR = A
	iw = b + 4
	cJ = 0
	ix = -2147483647
fA:
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	T = Fn10894(m, aR, iw, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	Fn10863(m, cJ)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iy {
		goto aN
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iz
	if iz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aN:
	iA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iA {
		goto aO
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iB
	if iB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aO:
	if T != 0 {
		goto fB
	}
	K = 0
	L = bG
	goto f
fz:
	cH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	is = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < is {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = is + 1
fC:
	it = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < it {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = it + 1
fD:
	iu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iu {
		goto aP
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iv
	if iv != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	aR = cH
	iw = b
	cJ = cI
	ix = 2
	goto fA
fB:
	qG = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[135])))
	qH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(qH)+76))
	if iD == 0 {
		goto fE
	}
	qI = m.T0[iD].(func(*base.Module, int32, int32, int32) int32)(m, l0, iC, T)
	a = m.M
	iE = qI
fF:
	iF = 0
	if iE < iF {
		K = iF
		L = bG
		goto f
	}
	iG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iG {
		goto aQ
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iH
	if iH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iI
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[107])))
	iL = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[146])))
	qK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(qK)+76))
	if iM == iI {
		goto fG
	}
	qL = m.T0[iM].(func(*base.Module, int32, int32, int32) int32)(m, l0, iL, iK)
	a = m.M
	iN = qL
fH:
	iO = 0
	if iO <= iN {
		goto fI
	}
	K = iO
	L = 1514
	goto f
fE:
	qJ = m.Env.PyObject_SetAttr(m, l0, iC, T)
	a = m.M
	iE = qJ
	goto fF
fG:
	qM = m.Env.PyObject_SetAttr(m, l0, iL, iK)
	a = m.M
	iN = qM
	goto fH
fI:
	qN = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[140])))
	qO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(qO)+76))
	if iQ == 0 {
		goto fJ
	}
	qP = m.G10
	qQ = m.T0[iQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, iP, qP)
	a = m.M
	iR = qQ
fK:
	iS = 0
	if iS <= iR {
		goto eM
	}
	K = iS
	L = 1515
	goto f
fJ:
	qR = m.G10
	qS = m.Env.PyObject_SetAttr(m, l0, iP, qR)
	a = m.M
	iR = qS
	goto fK
eO:
	i0 = 0
	q6 = m.Env.PyObject_RichCompare(m, l2, iT, int32(2))
	a = m.M
	i1 = Fn11058(m, q6)
	a = m.M
	if i0 <= i1 {
		i2 = i1
		goto aG
	}
	u = i0
	v = 1522
	goto e
eR:
	if cK == 0 {
		goto fL
	}
	if aS&64 != 0 {
		goto fM
	}
	iX = 28
fN:
	iY = l2 + iX
fO:
	q5 = *(*int32)(unsafe.Add(a, uint32(iY)))
	aT = q5
	goto w
eS:
	q2 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	q3 = int32(*(*uint16)(unsafe.Add(a, uint32(q2))))
	aT = q3
	goto w
eQ:
	if cK == 0 {
		goto fP
	}
	if aS&64 != 0 {
		goto fQ
	}
	iW = 28
fR:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2+iW))))
	aT = qZ
	goto w
eT:
	iV = 20
	goto eU
fP:
	q0 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(q0))))
	aT = q1
	goto w
fQ:
	iW = 20
	goto fR
fL:
	q4 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	iY = q4
	goto fO
fM:
	iX = 20
	goto fN
eL:
	i4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < i4 {
		goto aR
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = i5
	if i5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aR:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i6
	rg = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[135])))
	rh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(rh)+72))
	if i8 == i6 {
		goto fS
	}
	ri = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, l0, i7)
	a = m.M
	B = ri
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	cN = 1527
	if B == 0 {
		aX = cN
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	i9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i9 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = i9 + 1
fU:
	rk = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[146])))
	rl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(rl)+72))
	if jb == 0 {
		goto fV
	}
	rm = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, l0, ja)
	a = m.M
	ae = rm
fW:
	if ae == 0 {
		aX = cN
		goto v
	}
	ro = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = ro
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	jc = 0
	aV = m.Env.PyObject_VectorcallMethod(m, rq, b, int32(-2147483646), jc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	rr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, rr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jd {
		goto aS
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = je
	if je != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	jf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jf {
		goto aT
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jg
	if jg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aT:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jh
	if aV == jh {
		aX = cN
		goto v
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ji {
		goto aU
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jj
	if jj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aU:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH
	rs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10863(m, rs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bH
	rt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn10863(m, rt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bH
	ru = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10863(m, ru)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bH
	goto k
fS:
	rj = m.Env.PyObject_GetAttr(m, l0, i7)
	a = m.M
	B = rj
	goto fT
fV:
	rn = m.Env.PyObject_GetAttr(m, l0, ja)
	a = m.M
	ae = rn
	goto fW
eI:
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	jo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jo {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = jo + 1
fX:
	ah = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	if ah == 0 {
		aZ = ag
		bK = 0
		goto P
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jp {
		aZ = ag
		bK = ah
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = jp + 1
	aZ = ag
	bK = ah
	goto P
eJ:
	rE = Fn10925(m, aZ, cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jq = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jq {
		goto aV
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jr
	if jr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aV:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	Fn10926(m, U, aZ, aY, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	if rE == J {
		C = J
		D = aX
		goto g
	}
	cQ = m.G1
	Fn10885(m, cQ+75747, aX, cQ+2805)
	a = m.M
	Fn10886(m, U, b+56, b+52, b+48)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[135])))
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(rF)+72))
	if jt == 0 {
		goto fY
	}
	rG = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, l0, js)
	a = m.M
	ai = rG
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	cR = 1530
	if ai == 0 {
		C = J
		D = cR
		goto g
	}
	rI = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[147])))
	rJ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(rJ)+72))
	if jv == 0 {
		goto f0
	}
	rK = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, ai, ju)
	a = m.M
	V = rK
f1:
	if V == 0 {
		C = J
		D = cR
		goto g
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jw = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jw {
		goto aW
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = jx
	if jx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aW:
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[149])))
	jy = Fn10936(m, V, rN, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jy
	if jy != 0 {
		goto f2
	}
	C = V
	D = cR
	goto g
fY:
	rH = m.Env.PyObject_GetAttr(m, l0, js)
	a = m.M
	ai = rH
	goto fZ
f0:
	rL = m.Env.PyObject_GetAttr(m, ai, ju)
	a = m.M
	V = rL
	goto f1
f2:
	jz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jz {
		goto aX
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jA
	if jA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aX:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jB = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < jB {
		goto aY
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = jC
	if jC != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
aY:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jD
	rO = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[106])))
	rP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(rP)+76))
	if jF == jD {
		goto f3
	}
	rQ = m.G9
	rR = m.T0[jF].(func(*base.Module, int32, int32, int32) int32)(m, l0, jE, rQ)
	a = m.M
	jG = rR
f4:
	cU = 0
	if cU <= jG {
		goto f5
	}
	C = cU
	D = 1534
	goto g
f3:
	rS = m.G9
	rT = m.Env.PyObject_SetAttr(m, l0, jE, rS)
	a = m.M
	jG = rT
	goto f4
f5:
	rU = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[135])))
	rV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(rV)+72))
	if jI == 0 {
		goto f6
	}
	rW = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, l0, jH)
	a = m.M
	p = rW
f7:
	cV = 1535
	if p == 0 {
		C = cU
		D = cV
		goto g
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jJ {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jJ + 1
f8:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	jK = m.Env.PyObject_VectorcallMethod(m, rZ, b, int32(-2147483647), cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jL {
		bL = jK
		goto f9
	}
	cX = jL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		jN = cX
		goto ga
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jM {
		goto aZ
	}
	jN = jM
ga:
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jO
	if jO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aZ:
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bL = r0
f9:
	if bL == 0 {
		C = cW
		D = cV
		goto g
	}
	r1 = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[146])))
	r2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(r2)+76))
	if jQ == 0 {
		goto gb
	}
	r3 = m.T0[jQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, jP, bL)
	a = m.M
	jR = r3
gc:
	jS = 0
	if jR < jS {
		C = jS
		D = cV
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jT = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < jT {
		goto a0
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jU
	if jU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
a0:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bM
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10863(m, r5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10863(m, r6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bM
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10863(m, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bM
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	sa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10887(m, U, r8, r9, sa)
	a = m.M
	goto k
f6:
	rX = m.Env.PyObject_GetAttr(m, l0, jH)
	a = m.M
	p = rX
	goto f7
gb:
	r4 = m.Env.PyObject_SetAttr(m, l0, jP, bL)
	a = m.M
	jR = r4
	goto gc
gd:
	sv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10863(m, sv)
	a = m.M
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	sw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, sw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c1
	sx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10863(m, sx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c1
	sy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10887(m, aP, sy, sz, sA)
	a = m.M
	goto aC
eG:
	c0 = m.G1
	Fn10885(m, c0+75747, 1519, c0+2805)
	a = m.M
	Fn10886(m, aP, b+48, b+60, b+52)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[140])))
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(sn)+76))
	if jY == 0 {
		goto ge
	}
	so = m.G10
	sp = m.T0[jY].(func(*base.Module, int32, int32, int32) int32)(m, l0, jX, so)
	a = m.M
	jZ = sp
gf:
	if 0 <= jZ {
		goto gd
	}
	j0 = 1521
	goto eH
ge:
	sq = m.G10
	sr = m.Env.PyObject_SetAttr(m, l0, jX, sq)
	a = m.M
	jZ = sr
	goto gf
ed:
	sN = m.Env.PyObject_GetAttr(m, l0, j1)
	a = m.M
	a1 = sN
	goto ee
ef:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j3
	sO = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[135])))
	sP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(sP)+76))
	if j5 == j3 {
		goto gg
	}
	sQ = m.G5
	sR = m.T0[j5].(func(*base.Module, int32, int32, int32) int32)(m, l0, j4, sQ)
	a = m.M
	j6 = sR
gh:
	if 0 <= j6 {
		goto gi
	}
	bO = 1540
	goto N
gg:
	sS = m.G5
	sT = m.Env.PyObject_SetAttr(m, l0, j4, sS)
	a = m.M
	j6 = sT
	goto gh
gi:
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j7 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j7 + 1
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[150])))
	a2 = m.Env.PyObject_VectorcallMethod(m, sV, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	Fn10863(m, l0)
	a = m.M
	if a2 == 0 {
		bO = 1541
		goto N
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < j8 {
		goto a1
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = j9
	if j9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a1:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	sW = m.Env.PyThreadState_Get(m)
	a = m.M
	sX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	sY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10926(m, sW, sX, sY, sZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	bO = 1542
	goto N
}
