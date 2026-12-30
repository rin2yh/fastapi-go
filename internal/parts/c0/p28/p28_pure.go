//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p27"
	"unsafe"
)

func Fn289(m *base.Module, l0 int32) int32 {
	a := m.M
	var bF, lB, b, lC, dx, lD, lE, lF, dy, dz, bG, cp, dA, dB, dC, dD int32
	var dE, dF, cq, lG, lH, lI, lJ, cr, dG, cs, dH, lK, dI, ct, lL, dJ int32
	var lM, dK, dL, dM, dN, dO, dP, dQ, cu, K, bf, dR, dS, cv, lN, lO int32
	var aG, bH, az, lP, lQ, dT, dU, lR, dV, dW, cw, bg, lS, lT, cx, bI int32
	var cy, cz, bJ, bK, cA, bL, cB, cC, lU, lV, dX, dY, bM, lW, bN, dZ int32
	var d0, lX, d1, d2, lY, d3, d4, lZ, d5, d6, d7, d8, cD, l1, l2, l3 int32
	var d9, l4, ea, l5, bh, bi, eb, ec, ed, ee, ef, l6, eg, l7, l8, l9 int32
	var eh, bj, ei, ej, ek, el, ma, mb, cE, mc, md, me, em, en, eo, mf int32
	var mg, mh, cF, mi, mj, mk, ml, cG, mm, mn, ep, mo, mp, mq, mr, ms int32
	var mt, l, c, eq, i, er, mu, mv, mw, es, et, mx, my, mz, eu, ev int32
	var mA, mB, mC, ew, ex, mD, mE, mF, ey, ez, mG, mH, mI, eA, eB, mJ int32
	var mK, mL, eC, eD, mM, mN, mO, eE, eF, mP, mQ, mR, eG, eH, mS, mT int32
	var mU, eI, eJ, mV, mW, mX, eK, eL, mY, mZ, m0, eM, eN, m1, m2, m3 int32
	var eO, eP, m4, m5, m6, eQ, eR, m7, m8, m9, eS, eT, na, nb, nc, eU int32
	var eV, nd, ne, nf, eW, eX, ng, nh, ni, eY, eZ, nj, nk, nl, e0, e1 int32
	var nm, nn, no, e2, e3, np, nq, nr, e4, e5, ns, nt, nu, e6, e7, nv int32
	var nw, nx, e8, e9, ny, nz, nA, fa, fb, nB, nC, nD, fc, fd, nE, nF int32
	var nG, fe, ff, nH, nI, nJ, fg, fh, nK, nL, nM, fi, fj, nN, nO, nP int32
	var fk, fl, nQ, nR, nS, fm, fn, nT, nU, nV, fo, fp, nW, nX, nY, fq int32
	var fr, nZ, n0, n1, fs, ft, n2, n3, n4, fu, fv, n5, n6, n7, fw, fx int32
	var n8, n9, oa, fy, fz, ob, oc, od, fA, fB, oe, of, og, fC, fD, oh int32
	var oi, oj, fE, fF, ok, ol, om, fG, fH, on, oo, op, fI, fJ, oq, or int32
	var os, fK, fL, ot, ou, ov, fM, fN, g, fO, aq, fP, ow, ox, oy, fQ int32
	var fR, oz, oA, oB, fS, fT, oC, oD, oE, fU, fV, oF, oG, oH, fW, fX int32
	var oI, oJ, oK, fY, fZ, oL, oM, oN, f0, f1, oO, oP, oQ, f2, f3, oR int32
	var oS, oT, f4, f5, oU, oV, oW, f6, f7, oX, oY, oZ, f8, f9, o0, o1 int32
	var o2, ga, gb, o3, o4, o5, gc, gd, o6, o7, o8, ge, gf, o9, pa, pb int32
	var gg, gh, pc, pd, pe, gi, gj, pf, pg, ph, gk, gl, pi, pj, pk, gm int32
	var gn, pl, pm, pn, gp, gq, po, pp, pq, gr, gs, pr, ps, pt, gt, gu int32
	var pu, pv, pw, gv, gw, px, py, pz, gx, gy, pA, pB, pC, gz, gA, pD int32
	var pE, pF, gB, gC, pG, pH, pI, gD, gE, pJ, pK, pL, gF, gG, pM, pN int32
	var pO, gH, gI, pP, pQ, pR, gJ, gK, pS, pT, pU, gL, gM, pV, pW, pX int32
	var gN, gO, pY, pZ, p0, gP, gQ, p1, p2, p3, gR, gS, p4, p5, p6, gT int32
	var gU, p7, p8, p9, gV, gW, cH, qa, qb, qc, qd, aH, qe, qf, bO, gX int32
	var qg, qh, qi, gY, gZ, cI, cJ, qj, qk, aI, ql, qm, aJ, g0, g1, g2 int32
	var g3, qn, qo, qp, g4, g5, qq, cK, qr, qs, bP, g6, g7, g8, qt, qu int32
	var qv, qw, qx, O, g9, qy, qz, ha, hb, hc, bQ, cL, qA, hd, qB, bR int32
	var cM, bS, bT, he, v, bU, bk, af, qC, qD, hf, qE, cN, hg, cO, hh int32
	var hi, cP, cQ, hj, hk, qF, qG, qH, hl, hm, cR, qI, qJ, qK, qL, qM int32
	var qN, P, hn, qO, qP, ho, hp, hq, hr, hs, bV, cS, qQ, ht, qR, cT int32
	var bW, bX, bY, hu, w, bZ, bl, ag, qS, qT, hv, qU, cU, hw, cV, hx int32
	var cW, hy, cX, hz, hA, qV, qW, qX, hB, hC, qY, qZ, aK, aL, hD, hE int32
	var aM, hF, hG, b0, hH, q0, q1, q2, hI, hJ, q3, q4, q5, q6, aN, hK int32
	var hL, hM, q7, q8, aO, hN, hO, hP, q9, ra, hQ, rb, rc, aP, aQ, hR int32
	var hS, aR, hT, hU, cY, hV, rd, re, rf, hW, hX, rg, rh, ri, rj, aS int32
	var hY, hZ, h0, rk, rl, aT, h1, h2, h3, rm, rn, h4, ro, rp, ar, rq int32
	var h5, rr, h6, rs, rt, x, h7, h8, L, n, h9, ia, ru, rv, rw, ib int32
	var ic, rx, ry, rz, id, ie, rA, rB, rC, ig, ih, rD, rE, rF, ii, ij int32
	var rG, rH, rI, ik, il, rJ, rK, rL, im, in, rM, rN, rO, io, ip, rP int32
	var rQ, rR, iq, ir, rS, rT, rU, is, it, rV, rW, rX, iu, iv, rY, rZ int32
	var r0, iw, ix, r1, r2, r3, b1, iy, iz, iA, iB, iC, iD, r4, r5, as int32
	var r6, iE, r7, iF, r8, r9, Q, iG, iH, F, bm, iI, sa, sb, sc, iJ int32
	var sd, se, sf, iK, sg, sh, si, iL, sj, sk, sl, iM, sm, sn, so, b2 int32
	var iN, iO, iP, iQ, iR, iS, sp, sq, at, sr, iT, ss, iU, st, su, aa int32
	var iV, iW, bn, N, iX, iY, sv, sw, sx, iZ, i0, sy, sz, sA, i1, i2 int32
	var sB, sC, sD, i3, i4, sE, sF, sG, b3, i5, i6, i7, i8, i9, ja, sH int32
	var sI, au, sJ, jb, sK, jc, sL, sM, y, jd, je, o, R, jf, sN, sO int32
	var sP, jg, sQ, sR, sS, jh, sT, sU, sV, ji, sW, sX, sY, jj, sZ, s0 int32
	var s1, jk, s2, s3, s4, jl, s5, s6, s7, jm, s8, s9, ta, jn, tb, tc int32
	var td, jo, te, tf, tg, jp, th, ti, tj, jq, tk, tl, tm, b4, jr, js int32
	var jt, ju, jv, jw, cZ, tn, to, tp, tq, tr, ts, S, jx, tt, tu, jy int32
	var jz, jA, jB, jC, b5, tv, jD, tw, c0, b6, b7, b8, jE, bo, b9, z int32
	var ah, tx, ty, jF, tz, c1, jG, c2, jH, jI, c3, c4, jJ, jK, tA, tB int32
	var tC, jL, jM, c5, tD, tE, tF, tG, tH, tI, T, jN, tJ, tK, jO, jP int32
	var jQ, ca, tL, jR, tM, cb, c6, cc, cd, jS, A, bp, ce, ai, tN, tO int32
	var jT, tP, c7, jU, c8, jV, jW, c9, da, jX, jY, tQ, tR, tS, jZ, j0 int32
	var j1, j2, db, tT, j3, tU, tV, j4, aU, j5, j6, tW, tX, tY, j7, j8 int32
	var cf, aV, j9, ka, tZ, t0, t1, kb, kc, dc, t2, t3, av, t4, t5, aW int32
	var t6, t7, aX, kd, ke, kf, kg, t8, t9, ua, kh, ki, kj, kk, dd, de int32
	var df, dg, kl, aY, cg, dh, km, ub, uc, ud, kn, ko, ue, uf, aw, kp int32
	var ug, uh, aZ, ui, uj, a0, kq, kr, ks, uk, ul, um, kt, ku, kv, kw int32
	var kx, ky, kz, kA, a1, ch, kB, kC, un, uo, up, kD, kE, uq, ur, a2 int32
	var us, ut, aj, kF, kG, uu, uv, ax, di, kH, uw, ux, a3, uy, uz, a4 int32
	var kI, kJ, uA, kK, kL, kM, kN, kO, kP, dj, dk, kQ, B, C, D, E int32
	var kR, ci, a5, kS, kT, uB, uC, uD, kU, kV, uE, uF, a6, uG, uH, bq int32
	var ak, kW, kX, dl, uI, uJ, ay, kY, uK, uL, a7, uM, uN, a8, kZ, k0 int32
	var k1, uO, k2, k3, k4, k5, k6, k7, a9, ba, k8, k9, la, dm, dn, do int32
	var uP, uQ, uR, lb, lc, ld, dp, aA, aB, aC, aD, aE, aF, p, d, e int32
	var f, ab, ac, ad, ae, le, U, V, W, X, Y, Z, lf, lg, br, bs int32
	var bt, bu, bv, cj, ck, cl, cm, cn, lh, li, bw, bx, by, bz, G, H int32
	var I, J, lj, lk, bA, bB, bC, bD, bE, q, r, s, t, u, ll, lm int32
	var bb, bc, bd, be, al, am, an, ao, ln, lo, lp, dq, dr, lq, lr, uS int32
	var uT, uU, ds, dt, ls, lt, lu, lv, j, h, k, uV, lw, uW, uX, du int32
	var lx, co, uY, ly, lz, uZ, u0, u1, u2, ap, u3, u4, lA, dv, dw int32
	_ = lK
	bF = 0
	lB = m.G0
	b = lB - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	lC = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[0])))
	if dx == bF {
		goto bf
	}
	if dx == l0 {
		dv = b
		dw = bF
		goto H
	}
	lD = m.G1
	lE = m.G6
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	m.Env.PyErr_SetString(m, lF, lD+123776)
	a = m.M
	dv = b
	dw = -1
H:
	m.G0 = dv + 272
	return dw
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	dy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dy {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dy + 1
bg:
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[0]))) = l0
	bG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[1]))) = bG
	cp = 0
	if bG != 0 {
		goto bh
	}
	j = cp
	h = b
	k = 1
b:
	uV = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[0])))
	if lw == 0 {
		goto bi
	}
	uW = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[1])))
	if j^1|base.B2i32(uX == 0) != 0 {
		co = lw
		goto bj
	}
	du = m.G1
	Fn305(m, du+80670, k, du+2651)
	a = m.M
	lx = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[0])))
	if lx == 0 {
		ap = h
		goto j
	}
	co = lx
bj:
	uY = m.G1
	*(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[0]))) = 0
	ly = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ly {
		ap = h
		goto j
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = lz
	if lz != 0 {
		ap = h
		goto j
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	ap = h
j:
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[0])))
	if u4 != 0 {
		goto bk
	}
	lA = -1
bl:
	dv = ap
	dw = lA
	goto H
bh:
	dA = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dA {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dA + 1
bm:
	dB = m.G1
	dC = m.Env.PyImport_AddModuleRef(m, dB+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[2]))) = dC
	if dC == 0 {
		j = cp
		h = b
		k = 1
		goto b
	}
	dD = m.G1
	dE = m.Env.PyImport_AddModuleRef(m, dD+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[3]))) = dE
	if dE == 0 {
		j = cp
		h = b
		k = 1
		goto b
	}
	dF = 0
	cq = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[0])))
	lH = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[2])))
	lI = m.Env.PyObject_SetAttrString(m, lG, cq+106005, lH)
	a = m.M
	if !(dF <= lI) {
		j = dF
		h = b
		k = 1
		goto b
	}
	lJ = m.G7
	cr = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if cr&-65536 == 51314688 {
		goto bn
	}
	dG = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cr) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cr)>>(uint(dG)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cs + 80675
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cs + 61814
	dH = b + 64
	lK = m.Env.PyOS_snprintf(m, dH, int32(200), cs+92658, b+dG)
	a = m.M
	dI = 1
	ct = 0
	lL = m.Env.PyErr_WarnEx(m, ct, dH, dI)
	a = m.M
	if lL < ct {
		j = ct
		h = b
		k = dI
		goto b
	}
bn:
	dJ = 0
	lM = m.G1
	dK = m.Env.PyTuple_New(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[4]))) = dK
	if dK == 0 {
		j = dJ
		h = b
		k = 1
		goto b
	}
	dL = 0
	dM = m.G1
	dN = m.Env.PyBytes_FromStringAndSize(m, dM+125401, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[5]))) = dN
	if dN == 0 {
		j = dL
		h = b
		k = 1
		goto b
	}
	dO = 0
	dP = m.G1
	dQ = m.Env.PyUnicode_FromStringAndSize(m, dP+125401, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[6]))) = dQ
	if dQ == 0 {
		j = dO
		h = b
		k = 1
		goto b
	}
	cu = 0
	K = m.Env.PyBytes_FromStringAndSize(m, cu, int32(3055))
	a = m.M
	if K == cu {
		j = cu
		h = b
		k = 1
		goto b
	}
	bf = K + 16
	dR = 0
	dS = dR
	cv = dR
bo:
	lN = m.G1
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(lN+129536+cv))))
	aG = dS
	bH = lO | 65280
	az = cv + 1
bp:
	if bH&1 == 0 {
		goto bq
	}
	lP = m.G1
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(lP+129536+az))))
	*(*uint8)(unsafe.Add(a, uint32(bf+aG))) = uint8(lQ)
	dT = 1
	bJ = aG + dT
	bK = az + dT
br:
	if 3055 <= uint32(bJ) {
		goto bs
	}
	if bH&512 == 0 {
		dS = bJ
		cv = bK
		goto bo
	}
	aG = bJ
	bH = int32(uint32(bH) >> 1)
	az = bK
	goto bp
bs:
	if bK != 1950 {
		goto bt
	}
	cA = 0
	bL = cA
	cB = cA
	cC = cA
bu:
	lU = m.G1
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(lU+128464+bL))))
	dX = lV & 31
	dY = 0
	bM = m.Env.PyUnicode_DecodeUTF8(m, bf+cB, dX, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	if bM == dY {
		bN = bM
		goto I
	}
	if uint32(cC) < 42 {
		bN = bM
		goto I
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bN = lW
I:
	if bN != 0 {
		goto bv
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dZ {
		goto t
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d0
	if d0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	j = 0
	h = b
	k = 1
	goto b
bq:
	dU = az + 2
	lR = m.G1
	dV = lR + 129536 + az
	dW = int32(*(*int8)(unsafe.Add(a, uint32(dV))))
	cw = dW & 255
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(dV+1))))
	if dW <= -1 {
		goto bw
	}
	cx = dU
	bI = bg
	cy = cw
J:
	cz = bI + 3
	if cz == 0 {
		goto bx
	}
	base.MemoryCopy(m, bf+aG, bf+(aG-(cy+bI))+-3, cz)
bx:
	bJ = cz + aG
	bK = cx
	goto br
bw:
	if !(base.I32_extend8_s(bg) < 0) {
		cx = dU
		bI = bg & 31
		cy = bg<<2&384 + cw
		goto J
	}
	lS = m.G1
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(lS+129536+az+2))))
	cx = az + 3
	bI = lT
	cy = bg<<7&16256 + cw
	goto J
K:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	j = lu
	h = b
	k = lv
	goto b
bt:
	uS = m.G1
	uT = m.G6
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	m.Env.PyErr_SetString(m, uU, uS+90949)
	a = m.M
	ds = 1
	dt = 0
	ls = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ls {
		j = dt
		h = b
		k = ds
		goto b
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lt
	if lt != 0 {
		j = dt
		h = b
		k = ds
		goto b
	}
	lu = dt
	lv = ds
	goto K
by:
	lY = m.G1
	d3 = bf + d1
	d4 = m.Env.PyBytes_FromStringAndSize(m, d3, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[7]))) = d4
	if d4 == 0 {
		goto L
	}
	lZ = m.G1
	d5 = 2
	d6 = m.Env.PyBytes_FromStringAndSize(m, d3+d5, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[8]))) = d6
	if d6 == 0 {
		goto L
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d7 {
		goto M
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d8
	if d8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	cD = 452
bz:
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1+912676+cD)))
	l3 = m.Env.PyObject_Hash(m, l2)
	a = m.M
	if l3 == -1 {
		goto t
	}
	d9 = cD + 4
	if d9 != 1532 {
		cD = d9
		goto bz
	}
	l4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l4 != 0 {
		goto g
	}
	ea = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ea == 0 {
		goto n
	}
	l5 = m.G1
	bh = m.Env.PyUnicode_FromStringAndSize(m, l5+114226, int32(9))
	a = m.M
	if bh == 0 {
		goto n
	}
	bi = m.Env.PyObject_GetItem(m, ea, bh)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eb {
		goto N
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ec
	if ec != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
N:
	if bi == 0 {
		goto n
	}
	ed = m.Env.PyObject_IsTrue(m, bi)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ee {
		goto O
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ef
	if ef != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
O:
	if ed == -1 {
		goto n
	}
	l6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[9]))) = ed
bA:
	l9 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = l9
	eh = 1
	bj = m.Env.PyTuple_Pack(m, eh, b)
	a = m.M
	if bj == 0 {
		goto bB
	}
	ei = m.G1
	ej = Fn290(m, 0, ei+655376, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[10]))) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ek {
		cE = ej
		goto bC
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = el
	if el != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bD:
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[10])))
	cE = mb
bC:
	if cE != 0 {
		em = cE
		goto P
	}
bB:
	mc = m.Env.PyErr_Occurred(m)
	a = m.M
	if mc == 0 {
		goto bE
	}
	j = eh
	h = b
	k = 1
	goto b
bv:
	lX = m.G1
	*(*int32)(unsafe.Add(a, uint32(lX+912676+bL+452))) = bN
	d1 = cB + dX
	d2 = cC + 1
	if d2 != 268 {
		bL = bL + 4
		cB = d1
		cC = d2
		goto bu
	}
	goto by
L:
	dq = 1
	dr = 0
	lq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lq {
		j = dr
		h = b
		k = dq
		goto b
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lr
	if lr == 0 {
		lu = dr
		lv = dq
		goto K
	}
	j = dr
	h = b
	k = dq
	goto b
g:
	lp = 1
	j = lp
	h = b
	k = lp
	goto b
n:
	eg = 1
	l7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[9]))) = eg
	l8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l8 == 0 {
		goto bA
	}
	j = eg
	h = b
	k = 1
	goto b
P:
	en = m.G1
	eo = Fn290(m, em, en+655464, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[11]))) = eo
	if eo != 0 {
		goto bF
	}
	mf = m.Env.PyErr_Occurred(m)
	a = m.M
	if mf != 0 {
		goto g
	}
bF:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[12])))
	if mh == 0 {
		goto bG
	}
	cF = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[0])))
	mj = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[13])))
	mk = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[14])))
	ml = m.Env.PyObject_SetAttr(m, mi, mj, mk)
	a = m.M
	if ml < 0 {
		goto g
	}
bG:
	cG = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cG == 0 {
		goto g
	}
	mm = m.G1
	mn = m.Env.PyDict_GetItemString(m, cG, mm+80675)
	a = m.M
	if mn != 0 {
		goto bH
	}
	ep = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[0])))
	mp = m.Env.PyDict_SetItemString(m, cG, ep+80675, mo)
	a = m.M
	if mp < 0 {
		goto g
	}
bH:
	mq = Fn291(m)
	a = m.M
	if mq < 0 {
		goto g
	}
	mr = Fn292(m)
	a = m.M
	if mr < 0 {
		goto g
	}
	ms = Fn293(m)
	a = m.M
	if ms < 0 {
		goto g
	}
	mt = Fn294(m)
	a = m.M
	if mt < 0 {
		goto g
	}
	l = 1
	c = m.Env.X_PyDict_NewPresized(m, int32(41))
	a = m.M
	if c != 0 {
		goto bI
	}
	j = l
	h = b
	k = 9
	goto b
bE:
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[10])))
	em = me
	goto P
bI:
	eq = 0
	i = 9
	er = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[15])))
	mv = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[16])))
	mw = m.Env.PyDict_SetItem(m, c, mu, mv)
	a = m.M
	if mw < eq {
		d = c
		e = i
		f = eq
		goto a
	}
	es = 0
	et = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[17])))
	my = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[18])))
	mz = m.Env.PyDict_SetItem(m, c, mx, my)
	a = m.M
	if mz < es {
		d = c
		e = i
		f = es
		goto a
	}
	eu = 0
	ev = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[19])))
	mB = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[20])))
	mC = m.Env.PyDict_SetItem(m, c, mA, mB)
	a = m.M
	if mC < eu {
		d = c
		e = i
		f = eu
		goto a
	}
	ew = 0
	ex = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[21])))
	mE = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[22])))
	mF = m.Env.PyDict_SetItem(m, c, mD, mE)
	a = m.M
	if mF < ew {
		d = c
		e = i
		f = ew
		goto a
	}
	ey = 0
	ez = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[23])))
	mH = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[24])))
	mI = m.Env.PyDict_SetItem(m, c, mG, mH)
	a = m.M
	if mI < ey {
		d = c
		e = i
		f = ey
		goto a
	}
	eA = 0
	eB = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[25])))
	mK = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[26])))
	mL = m.Env.PyDict_SetItem(m, c, mJ, mK)
	a = m.M
	if mL < eA {
		d = c
		e = i
		f = eA
		goto a
	}
	eC = 0
	eD = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[27])))
	mN = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[28])))
	mO = m.Env.PyDict_SetItem(m, c, mM, mN)
	a = m.M
	if mO < eC {
		d = c
		e = i
		f = eC
		goto a
	}
	eE = 0
	eF = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[29])))
	mQ = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[30])))
	mR = m.Env.PyDict_SetItem(m, c, mP, mQ)
	a = m.M
	if mR < eE {
		d = c
		e = i
		f = eE
		goto a
	}
	eG = 0
	eH = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[31])))
	mT = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[32])))
	mU = m.Env.PyDict_SetItem(m, c, mS, mT)
	a = m.M
	if mU < eG {
		d = c
		e = i
		f = eG
		goto a
	}
	eI = 0
	eJ = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[33])))
	mW = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[34])))
	mX = m.Env.PyDict_SetItem(m, c, mV, mW)
	a = m.M
	if mX < eI {
		d = c
		e = i
		f = eI
		goto a
	}
	eK = 0
	eL = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[35])))
	mZ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[36])))
	m0 = m.Env.PyDict_SetItem(m, c, mY, mZ)
	a = m.M
	if m0 < eK {
		d = c
		e = i
		f = eK
		goto a
	}
	eM = 0
	eN = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[37])))
	m2 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[38])))
	m3 = m.Env.PyDict_SetItem(m, c, m1, m2)
	a = m.M
	if m3 < eM {
		d = c
		e = i
		f = eM
		goto a
	}
	eO = 0
	eP = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[39])))
	m5 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[40])))
	m6 = m.Env.PyDict_SetItem(m, c, m4, m5)
	a = m.M
	if m6 < eO {
		d = c
		e = i
		f = eO
		goto a
	}
	eQ = 0
	eR = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[41])))
	m8 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[42])))
	m9 = m.Env.PyDict_SetItem(m, c, m7, m8)
	a = m.M
	if m9 < eQ {
		d = c
		e = i
		f = eQ
		goto a
	}
	eS = 0
	eT = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[43])))
	nb = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[44])))
	nc = m.Env.PyDict_SetItem(m, c, na, nb)
	a = m.M
	if nc < eS {
		d = c
		e = i
		f = eS
		goto a
	}
	eU = 0
	eV = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[45])))
	ne = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[46])))
	nf = m.Env.PyDict_SetItem(m, c, nd, ne)
	a = m.M
	if nf < eU {
		d = c
		e = i
		f = eU
		goto a
	}
	eW = 0
	eX = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[47])))
	nh = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[48])))
	ni = m.Env.PyDict_SetItem(m, c, ng, nh)
	a = m.M
	if ni < eW {
		d = c
		e = i
		f = eW
		goto a
	}
	eY = 0
	eZ = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[49])))
	nk = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[50])))
	nl = m.Env.PyDict_SetItem(m, c, nj, nk)
	a = m.M
	if nl < eY {
		d = c
		e = i
		f = eY
		goto a
	}
	e0 = 0
	e1 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[51])))
	nn = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[52])))
	no = m.Env.PyDict_SetItem(m, c, nm, nn)
	a = m.M
	if no < e0 {
		d = c
		e = i
		f = e0
		goto a
	}
	e2 = 0
	e3 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[53])))
	nq = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[54])))
	nr = m.Env.PyDict_SetItem(m, c, np, nq)
	a = m.M
	if nr < e2 {
		d = c
		e = i
		f = e2
		goto a
	}
	e4 = 0
	e5 = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[55])))
	nt = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[56])))
	nu = m.Env.PyDict_SetItem(m, c, ns, nt)
	a = m.M
	if nu < e4 {
		d = c
		e = i
		f = e4
		goto a
	}
	e6 = 0
	e7 = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[57])))
	nw = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[58])))
	nx = m.Env.PyDict_SetItem(m, c, nv, nw)
	a = m.M
	if nx < e6 {
		d = c
		e = i
		f = e6
		goto a
	}
	e8 = 0
	e9 = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[59])))
	nz = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[60])))
	nA = m.Env.PyDict_SetItem(m, c, ny, nz)
	a = m.M
	if nA < e8 {
		d = c
		e = i
		f = e8
		goto a
	}
	fa = 0
	fb = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[61])))
	nC = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[62])))
	nD = m.Env.PyDict_SetItem(m, c, nB, nC)
	a = m.M
	if nD < fa {
		d = c
		e = i
		f = fa
		goto a
	}
	fc = 0
	fd = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[63])))
	nF = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[64])))
	nG = m.Env.PyDict_SetItem(m, c, nE, nF)
	a = m.M
	if nG < fc {
		d = c
		e = i
		f = fc
		goto a
	}
	fe = 0
	ff = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[65])))
	nI = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[66])))
	nJ = m.Env.PyDict_SetItem(m, c, nH, nI)
	a = m.M
	if nJ < fe {
		d = c
		e = i
		f = fe
		goto a
	}
	fg = 0
	fh = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[67])))
	nL = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[68])))
	nM = m.Env.PyDict_SetItem(m, c, nK, nL)
	a = m.M
	if nM < fg {
		d = c
		e = i
		f = fg
		goto a
	}
	fi = 0
	fj = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[69])))
	nO = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[70])))
	nP = m.Env.PyDict_SetItem(m, c, nN, nO)
	a = m.M
	if nP < fi {
		d = c
		e = i
		f = fi
		goto a
	}
	fk = 0
	fl = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[71])))
	nR = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[72])))
	nS = m.Env.PyDict_SetItem(m, c, nQ, nR)
	a = m.M
	if nS < fk {
		d = c
		e = i
		f = fk
		goto a
	}
	fm = 0
	fn = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[73])))
	nU = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[74])))
	nV = m.Env.PyDict_SetItem(m, c, nT, nU)
	a = m.M
	if nV < fm {
		d = c
		e = i
		f = fm
		goto a
	}
	fo = 0
	fp = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[75])))
	nX = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[76])))
	nY = m.Env.PyDict_SetItem(m, c, nW, nX)
	a = m.M
	if nY < fo {
		d = c
		e = i
		f = fo
		goto a
	}
	fq = 0
	fr = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[77])))
	n0 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[78])))
	n1 = m.Env.PyDict_SetItem(m, c, nZ, n0)
	a = m.M
	if n1 < fq {
		d = c
		e = i
		f = fq
		goto a
	}
	fs = 0
	ft = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[79])))
	n3 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[80])))
	n4 = m.Env.PyDict_SetItem(m, c, n2, n3)
	a = m.M
	if n4 < fs {
		d = c
		e = i
		f = fs
		goto a
	}
	fu = 0
	fv = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[81])))
	n6 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[82])))
	n7 = m.Env.PyDict_SetItem(m, c, n5, n6)
	a = m.M
	if n7 < fu {
		d = c
		e = i
		f = fu
		goto a
	}
	fw = 0
	fx = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[83])))
	n9 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[84])))
	oa = m.Env.PyDict_SetItem(m, c, n8, n9)
	a = m.M
	if oa < fw {
		d = c
		e = i
		f = fw
		goto a
	}
	fy = 0
	fz = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[85])))
	oc = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[86])))
	od = m.Env.PyDict_SetItem(m, c, ob, oc)
	a = m.M
	if od < fy {
		d = c
		e = i
		f = fy
		goto a
	}
	fA = 0
	fB = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[87])))
	of = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[88])))
	og = m.Env.PyDict_SetItem(m, c, oe, of)
	a = m.M
	if og < fA {
		d = c
		e = i
		f = fA
		goto a
	}
	fC = 0
	fD = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[89])))
	oi = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[90])))
	oj = m.Env.PyDict_SetItem(m, c, oh, oi)
	a = m.M
	if oj < fC {
		d = c
		e = i
		f = fC
		goto a
	}
	fE = 0
	fF = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[91])))
	ol = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[92])))
	om = m.Env.PyDict_SetItem(m, c, ok, ol)
	a = m.M
	if om < fE {
		d = c
		e = i
		f = fE
		goto a
	}
	fG = 0
	fH = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[93])))
	oo = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[63])))
	op = m.Env.PyDict_SetItem(m, c, on, oo)
	a = m.M
	if op < fG {
		d = c
		e = i
		f = fG
		goto a
	}
	fI = 0
	fJ = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[94])))
	or = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[95])))
	os = m.Env.PyDict_SetItem(m, c, oq, or)
	a = m.M
	if os < fI {
		d = c
		e = i
		f = fI
		goto a
	}
	fK = 0
	fL = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[1])))
	ou = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[96])))
	ov = m.Env.PyDict_SetItem(m, ot, ou, c)
	a = m.M
	if fK <= ov {
		goto bJ
	}
	ab = c
	ac = 8
	ad = 0
	ae = fK
h:
	le = 0
	U = ab
	V = ac
	W = ad
	X = ae
	Y = le
	Z = le
i:
	lf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lf {
		br = V
		bs = W
		bt = X
		bu = Y
		bv = Z
		goto u
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lg
	if lg != 0 {
		br = V
		bs = W
		bt = X
		bu = Y
		bv = Z
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	br = V
	bs = W
	bt = X
	bu = Y
	bv = Z
u:
	if bt == 0 {
		bw = br
		bx = bs
		by = bu
		bz = bv
		goto v
	}
	cj = br
	ck = bs
	cl = bt
	cm = bu
	cn = bv
bK:
	lh = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lh {
		bw = cj
		bx = ck
		by = cm
		bz = cn
		goto v
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = li
	if li != 0 {
		bw = cj
		bx = ck
		by = cm
		bz = cn
		goto v
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	bw = cj
	bx = ck
	by = cm
	bz = cn
v:
	if bx == 0 {
		bA = l
		bB = b
		bC = bw
		bD = by
		bE = bz
		goto w
	}
	G = bw
	H = bx
	I = by
	J = bz
f:
	lj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lj {
		bA = l
		bB = b
		bC = G
		bD = I
		bE = J
		goto w
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = lk
	if lk != 0 {
		bA = l
		bB = b
		bC = G
		bD = I
		bE = J
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bA = l
	bB = b
	bC = G
	bD = I
	bE = J
w:
	if bE == 0 {
		bb = bA
		bc = bB
		bd = bC
		be = bD
		goto o
	}
	q = bA
	r = bB
	s = bC
	t = bD
	u = bE
d:
	ll = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ll {
		bb = q
		bc = r
		bd = s
		be = t
		goto o
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lm
	if lm != 0 {
		bb = q
		bc = r
		bd = s
		be = t
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bb = q
	bc = r
	bd = s
	be = t
o:
	if be == 0 {
		j = bb
		h = bc
		k = bd
		goto b
	}
	al = bb
	am = bc
	an = bd
	ao = be
k:
	ln = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ln {
		j = al
		h = am
		k = an
		goto b
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = lo
	if lo != 0 {
		j = al
		h = am
		k = an
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	j = al
	h = am
	k = an
	goto b
a:
	ab = d
	ac = e
	ad = 0
	ae = f
	goto h
bJ:
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fM {
		goto Q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fN
	if fN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	g = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if g == 0 {
		j = l
		h = b
		k = 57
		goto b
	}
	fO = 0
	aq = 57
	fP = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[97])))
	ox = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[98])))
	oy = m.Env.PyDict_SetItem(m, g, ow, ox)
	a = m.M
	if oy < fO {
		d = g
		e = aq
		f = fO
		goto a
	}
	fQ = 0
	fR = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[99])))
	oA = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[100])))
	oB = m.Env.PyDict_SetItem(m, g, oz, oA)
	a = m.M
	if oB < fQ {
		d = g
		e = aq
		f = fQ
		goto a
	}
	fS = 0
	fT = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[101])))
	oD = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[102])))
	oE = m.Env.PyDict_SetItem(m, g, oC, oD)
	a = m.M
	if oE < fS {
		d = g
		e = aq
		f = fS
		goto a
	}
	fU = 0
	fV = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[103])))
	oG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[104])))
	oH = m.Env.PyDict_SetItem(m, g, oF, oG)
	a = m.M
	if oH < fU {
		d = g
		e = aq
		f = fU
		goto a
	}
	fW = 0
	fX = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[105])))
	oJ = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[106])))
	oK = m.Env.PyDict_SetItem(m, g, oI, oJ)
	a = m.M
	if oK < fW {
		d = g
		e = aq
		f = fW
		goto a
	}
	fY = 0
	fZ = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[107])))
	oM = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[108])))
	oN = m.Env.PyDict_SetItem(m, g, oL, oM)
	a = m.M
	if oN < fY {
		d = g
		e = aq
		f = fY
		goto a
	}
	f0 = 0
	f1 = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[109])))
	oP = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[110])))
	oQ = m.Env.PyDict_SetItem(m, g, oO, oP)
	a = m.M
	if oQ < f0 {
		d = g
		e = aq
		f = f0
		goto a
	}
	f2 = 0
	f3 = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[111])))
	oS = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[112])))
	oT = m.Env.PyDict_SetItem(m, g, oR, oS)
	a = m.M
	if oT < f2 {
		p = f2
		goto c
	}
	f4 = 0
	f5 = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[113])))
	oV = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[114])))
	oW = m.Env.PyDict_SetItem(m, g, oU, oV)
	a = m.M
	if oW < f4 {
		p = f4
		goto c
	}
	f6 = 0
	f7 = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[115])))
	oY = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[116])))
	oZ = m.Env.PyDict_SetItem(m, g, oX, oY)
	a = m.M
	if oZ < f6 {
		p = f6
		goto c
	}
	f8 = 0
	f9 = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[117])))
	o1 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[118])))
	o2 = m.Env.PyDict_SetItem(m, g, o0, o1)
	a = m.M
	if o2 < f8 {
		p = f8
		goto c
	}
	ga = 0
	gb = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[119])))
	o4 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[120])))
	o5 = m.Env.PyDict_SetItem(m, g, o3, o4)
	a = m.M
	if o5 < ga {
		p = ga
		goto c
	}
	gc = 0
	gd = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[121])))
	o7 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[122])))
	o8 = m.Env.PyDict_SetItem(m, g, o6, o7)
	a = m.M
	if o8 < gc {
		p = gc
		goto c
	}
	ge = 0
	gf = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[123])))
	pa = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[124])))
	pb = m.Env.PyDict_SetItem(m, g, o9, pa)
	a = m.M
	if pb < ge {
		p = ge
		goto c
	}
	gg = 0
	gh = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[125])))
	pd = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[126])))
	pe = m.Env.PyDict_SetItem(m, g, pc, pd)
	a = m.M
	if pe < gg {
		p = gg
		goto c
	}
	gi = 0
	gj = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[127])))
	pg = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[128])))
	ph = m.Env.PyDict_SetItem(m, g, pf, pg)
	a = m.M
	if ph < gi {
		p = gi
		goto c
	}
	gk = 0
	gl = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[129])))
	pj = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[130])))
	pk = m.Env.PyDict_SetItem(m, g, pi, pj)
	a = m.M
	if pk < gk {
		p = gk
		goto c
	}
	gm = 0
	gn = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[131])))
	pm = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[132])))
	pn = m.Env.PyDict_SetItem(m, g, pl, pm)
	a = m.M
	if pn < gm {
		p = gm
		goto c
	}
	gp = 0
	gq = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[133])))
	pp = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[134])))
	pq = m.Env.PyDict_SetItem(m, g, po, pp)
	a = m.M
	if pq < gp {
		p = gp
		goto c
	}
	gr = 0
	gs = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[135])))
	ps = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[136])))
	pt = m.Env.PyDict_SetItem(m, g, pr, ps)
	a = m.M
	if pt < gr {
		p = gr
		goto c
	}
	gt = 0
	gu = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[137])))
	pv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[138])))
	pw = m.Env.PyDict_SetItem(m, g, pu, pv)
	a = m.M
	if pw < gt {
		p = gt
		goto c
	}
	gv = 0
	gw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[139])))
	py = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[140])))
	pz = m.Env.PyDict_SetItem(m, g, px, py)
	a = m.M
	if pz < gv {
		p = gv
		goto c
	}
	gx = 0
	gy = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[141])))
	pB = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[142])))
	pC = m.Env.PyDict_SetItem(m, g, pA, pB)
	a = m.M
	if pC < gx {
		p = gx
		goto c
	}
	gz = 0
	gA = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[143])))
	pE = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[144])))
	pF = m.Env.PyDict_SetItem(m, g, pD, pE)
	a = m.M
	if pF < gz {
		p = gz
		goto c
	}
	gB = 0
	gC = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[145])))
	pH = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[146])))
	pI = m.Env.PyDict_SetItem(m, g, pG, pH)
	a = m.M
	if pI < gB {
		p = gB
		goto c
	}
	gD = 0
	gE = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[147])))
	pK = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[148])))
	pL = m.Env.PyDict_SetItem(m, g, pJ, pK)
	a = m.M
	if pL < gD {
		p = gD
		goto c
	}
	gF = 0
	gG = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[149])))
	pN = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[150])))
	pO = m.Env.PyDict_SetItem(m, g, pM, pN)
	a = m.M
	if pO < gF {
		p = gF
		goto c
	}
	gH = 0
	gI = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[151])))
	pQ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[152])))
	pR = m.Env.PyDict_SetItem(m, g, pP, pQ)
	a = m.M
	if pR < gH {
		p = gH
		goto c
	}
	gJ = 0
	gK = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[153])))
	pT = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[154])))
	pU = m.Env.PyDict_SetItem(m, g, pS, pT)
	a = m.M
	if pU < gJ {
		p = gJ
		goto c
	}
	gL = 0
	gM = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[155])))
	pW = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[156])))
	pX = m.Env.PyDict_SetItem(m, g, pV, pW)
	a = m.M
	if pX < gL {
		p = gL
		goto c
	}
	gN = 0
	gO = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[157])))
	pZ = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[158])))
	p0 = m.Env.PyDict_SetItem(m, g, pY, pZ)
	a = m.M
	if p0 < gN {
		p = gN
		goto c
	}
	gP = 0
	gQ = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[159])))
	p2 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[160])))
	p3 = m.Env.PyDict_SetItem(m, g, p1, p2)
	a = m.M
	if p3 < gP {
		p = gP
		goto c
	}
	gR = 0
	gS = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[161])))
	p5 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[162])))
	p6 = m.Env.PyDict_SetItem(m, g, p4, p5)
	a = m.M
	if p6 < gR {
		p = gR
		goto c
	}
	gT = 0
	gU = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[1])))
	p8 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[163])))
	p9 = m.Env.PyDict_SetItem(m, p7, p8, g)
	a = m.M
	if gT <= p9 {
		goto bL
	}
	ab = g
	ac = 56
	ad = 0
	ae = gT
	goto h
c:
	ab = g
	ac = aq
	ad = p
	ae = 0
	goto h
bL:
	gV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gV {
		goto R
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gW
	if gW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	cH = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[1])))
	qb = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[164])))
	qc = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[165])))
	qd = m.Env.PyDict_SetItem(m, qa, qb, qc)
	a = m.M
	if !(0 <= qd) {
		j = l
		h = b
		k = 92
		goto b
	}
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn295(m, aH, b+60, b+56, b+52)
	a = m.M
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[166])))
	bO = Fn296(m, qf)
	a = m.M
	if bO != 0 {
		goto bM
	}
	gX = 0
	Fn288(m, gX)
	a = m.M
	qg = m.G15
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = Fn297(m, aH, qh)
	a = m.M
	if qi != 0 {
		goto bN
	}
	k9 = 144
	la = gX
bO:
	dm = 0
	dn = k9
	do = la
S:
	uP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn298(m, aH, uP, uQ, uR)
	a = m.M
	lb = dm
	lc = dn
	ld = do
bP:
	dp = 0
	aA = lb
	aB = lc
	aC = dp
	aD = ld
	aE = dp
	aF = dp
m:
	if aA == 0 {
		br = aB
		bs = aC
		bt = aD
		bu = aE
		bv = aF
		goto u
	}
	U = aA
	V = aB
	W = aC
	X = aD
	Y = aE
	Z = aF
	goto i
T:
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[164])))
	O = Fn296(m, qx)
	a = m.M
	if O != 0 {
		goto bQ
	}
	j = l
	h = b
	k = 150
	goto b
bN:
	bP = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = g6
	if bP == g6 {
		goto x
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < g7 {
		goto x
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = g8
	if g8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
x:
	qt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	qu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn298(m, aH, qt, qu, qv)
	a = m.M
	goto T
bM:
	gY = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gY {
		goto U
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gZ
	if gZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
U:
	cI = 0
	cJ = 148
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[164])))
	aI = Fn296(m, qk)
	a = m.M
	if aI == cI {
		k9 = cJ
		la = cI
		goto bO
	}
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[167])))
	aJ = m.Env.PyNumber_InPlaceAdd(m, aI, qm)
	a = m.M
	if aJ == 0 {
		dm = aI
		dn = cJ
		do = cI
		goto S
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g0 {
		goto V
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g1
	if g1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
V:
	g2 = 0
	g3 = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[1])))
	qo = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[164])))
	qp = m.Env.PyDict_SetItem(m, qn, qo, aJ)
	a = m.M
	if !(g2 <= qp) {
		dm = g2
		dn = cJ
		do = aJ
		goto S
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < g4 {
		goto W
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g5
	if g5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	qq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn288(m, qq)
	a = m.M
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	qr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn288(m, qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cK
	qs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn288(m, qs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cK
	goto T
bQ:
	g9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	qy = m.G20
	if g9 == qy {
		goto bR
	}
	qz = m.G21
	if g9 != qz {
		goto bS
	}
bR:
	ha = *(*int32)(unsafe.Add(a, uint32(O)))
	if ha <= 1073741823 {
		goto bT
	}
	v = O
	bU = 0
	bk = 0
y:
	af = bU
z:
	if bk != 0 {
		goto bU
	}
	qC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	qD = m.G20
	hf = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if qC != qD {
		goto bV
	}
	if hf <= af {
		goto p
	}
	qE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(qE+af<<2)))
	hg = *(*int32)(unsafe.Add(a, uint32(cN)))
	if hg < 1073741824 {
		hi = hg
		cP = cN
		goto X
	}
	cQ = cN
Y:
	ci = af + 1
	a5 = cQ
bW:
	kS = 0
	kT = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[1])))
	uC = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[168])))
	uD = m.Env.PyDict_SetItem(m, uB, uC, a5)
	a = m.M
	if kS <= uD {
		goto bX
	}
	ab = v
	ac = 150
	ad = kS
	ae = a5
	goto h
Z:
	if 1073741823 < cM {
		v = bR
		bU = bS
		bk = bT
		goto y
	}
	he = cM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = he
	if he != 0 {
		v = bR
		bU = bS
		bk = bT
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	v = bR
	bU = bS
	bk = bT
	goto y
bS:
	bQ = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if bQ != 0 {
		goto bY
	}
	cL = 0
	cj = 150
	ck = cL
	cl = O
	cm = cL
	cn = cL
	goto bK
bT:
	hb = ha + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = hb
	hc = 0
	bR = O
	cM = hb
	bS = hc
	bT = hc
	goto Z
bY:
	qA = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(qA)+112))
	if hd == 0 {
		ab = bQ
		ac = 150
		ad = 0
		ae = O
		goto h
	}
	qB = *(*int32)(unsafe.Add(a, uint32(O)))
	bR = bQ
	cM = qB
	bS = -1
	bT = hd
	goto Z
l:
	k8 = 0
	ab = a9
	ac = ba
	ad = k8
	ae = k8
	goto h
p:
	hl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hl {
		goto aa
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hm
	if hm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	cR = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1])))
	qJ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[169])))
	qK = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[170])))
	qL = m.Env.PyDict_SetItem(m, qI, qJ, qK)
	a = m.M
	if 0 <= qL {
		goto bZ
	}
	j = 1
	h = b
	k = 153
	goto b
bU:
	hj = m.T0[bk].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if hj != 0 {
		ci = af
		a5 = hj
		goto bW
	}
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto p
	}
	qF = m.G22
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = Fn299(m, hk, qG)
	a = m.M
	if qH != 0 {
		goto b0
	}
	a9 = v
	ba = 150
	goto l
X:
	*(*int32)(unsafe.Add(a, uint32(cP))) = hi + 1
	cQ = cP
	goto Y
bV:
	if hf <= af {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(v+16+af<<2)))
	hh = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hh {
		cQ = cO
		goto Y
	}
	hi = hh
	cP = cO
	goto X
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bZ:
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[169])))
	P = Fn296(m, qN)
	a = m.M
	if P == 0 {
		j = 1
		h = b
		k = 160
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	qO = m.G20
	if hn == qO {
		goto b1
	}
	qP = m.G21
	if hn != qP {
		goto b2
	}
b1:
	ho = *(*int32)(unsafe.Add(a, uint32(P)))
	if ho <= 1073741823 {
		goto b3
	}
	w = P
	bZ = 0
	bl = 0
A:
	ag = bZ
B:
	if bl != 0 {
		goto b4
	}
	qS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	qT = m.G20
	hv = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if qS != qT {
		goto b5
	}
	if hv <= ag {
		goto q
	}
	qU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(qU+ag<<2)))
	hw = *(*int32)(unsafe.Add(a, uint32(cU)))
	if hw < 1073741824 {
		cW = cU
		hy = hw
		goto ab
	}
	cX = cU
ac:
	a1 = cX
	ch = ag + 1
b6:
	kB = 0
	kC = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[1])))
	uo = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[168])))
	up = m.Env.PyDict_SetItem(m, un, uo, a1)
	a = m.M
	if kB <= up {
		goto b7
	}
	ab = a1
	ac = 160
	ad = w
	ae = kB
	goto h
e:
	kR = 0
	U = B
	V = C
	W = D
	X = kR
	Y = kR
	Z = E
	goto i
ad:
	if 1073741823 < cT {
		w = bW
		bZ = bX
		bl = bY
		goto A
	}
	hu = cT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hu
	if hu != 0 {
		w = bW
		bZ = bX
		bl = bY
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	w = bW
	bZ = bX
	bl = bY
	goto A
b2:
	hr = 160
	hs = 0
	bV = m.Env.PyObject_GetIter(m, P)
	a = m.M
	if bV != 0 {
		goto b8
	}
	cS = 0
	U = P
	V = hr
	W = cS
	X = cS
	Y = cS
	Z = hs
	goto i
b3:
	hp = ho + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = hp
	hq = 0
	cT = hp
	bW = P
	bX = hq
	bY = hq
	goto ad
b8:
	qQ = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(qQ)+112))
	if ht == 0 {
		B = P
		C = hr
		D = bV
		E = hs
		goto e
	}
	qR = *(*int32)(unsafe.Add(a, uint32(P)))
	cT = qR
	bW = bV
	bX = -1
	bY = ht
	goto ad
C:
	kQ = 0
	G = dj
	H = dk
	I = kQ
	J = kQ
	goto f
q:
	hB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hB {
		goto ae
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hC
	if hC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ae:
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[96])))
	aK = Fn296(m, qZ)
	a = m.M
	if aK != 0 {
		goto b9
	}
	j = 1
	h = b
	k = 164
	goto b
b4:
	hz = m.T0[bl].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if hz != 0 {
		a1 = hz
		ch = ag
		goto b6
	}
	hA = m.Env.PyErr_Occurred(m)
	a = m.M
	if hA == 0 {
		goto q
	}
	qV = m.G22
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = Fn299(m, hA, qW)
	a = m.M
	if qX != 0 {
		goto ca
	}
	dj = 160
	dk = w
	goto C
ab:
	*(*int32)(unsafe.Add(a, uint32(cW))) = hy + 1
	cX = cW
	goto ac
b5:
	if hv <= ag {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(w+16+ag<<2)))
	hx = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hx {
		cX = cV
		goto ac
	}
	cW = cV
	hy = hx
	goto ab
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
b9:
	aL = Fn300(m, aK)
	a = m.M
	if aL == 0 {
		dj = 164
		dk = aK
		goto C
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hD {
		goto af
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hE
	if hE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
af:
	aM = Fn301(m, aL)
	a = m.M
	if aM == 0 {
		al = l
		am = b
		an = 164
		ao = aL
		goto k
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hF {
		goto ag
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hG
	if hG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ag:
	b0 = 0
	hH = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[1])))
	q1 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[171])))
	q2 = m.Env.PyDict_SetItem(m, q0, q1, aM)
	a = m.M
	if !(b0 <= q2) {
		G = 164
		H = aM
		I = 0
		J = b0
		goto f
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hI {
		goto ah
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hJ
	if hJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ah:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[9])))
	if q4 == 0 {
		goto ai
	}
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[171])))
	aN = Fn296(m, q6)
	a = m.M
	if aN == 0 {
		goto aj
	}
	hK = m.Env.PyObject_Size(m, aN)
	a = m.M
	if hK == -1 {
		kA = aN
		goto ak
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hL {
		goto al
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hM
	if hM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
al:
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[96])))
	aO = Fn296(m, q8)
	a = m.M
	if aO == 0 {
		goto aj
	}
	hN = m.Env.PyObject_Size(m, aO)
	a = m.M
	if hN == -1 {
		kA = aO
		goto ak
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hO {
		goto am
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hP
	if hP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
am:
	if hK == hN {
		goto ai
	}
	q9 = m.G23
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	hQ = 0
	Fn302(m, ra, hQ, hQ)
	a = m.M
aj:
	j = 1
	h = b
	k = 165
	goto b
ak:
	G = 165
	H = kA
	I = 0
	J = b0
	goto f
ai:
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[163])))
	aP = Fn296(m, rc)
	a = m.M
	if aP == 0 {
		j = 1
		h = b
		k = 166
		goto b
	}
	aQ = Fn303(m, aP)
	a = m.M
	if aQ == 0 {
		ky = aP
		kz = b0
		goto an
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hR {
		goto ao
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hS
	if hS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ao:
	aR = Fn301(m, aQ)
	a = m.M
	if aR != 0 {
		goto cb
	}
	al = l
	am = b
	an = 166
	ao = aQ
	goto k
an:
	G = 166
	H = ky
	I = 0
	J = kz
	goto f
cb:
	hT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hT {
		goto ap
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hU
	if hU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ap:
	cY = 0
	hV = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[1])))
	re = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[172])))
	rf = m.Env.PyDict_SetItem(m, rd, re, aR)
	a = m.M
	if rf < cY {
		ky = aR
		kz = cY
		goto an
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hW {
		goto aq
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hX
	if hX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aq:
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[9])))
	if rh == 0 {
		goto ar
	}
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[172])))
	aS = Fn296(m, rj)
	a = m.M
	if aS == 0 {
		goto as
	}
	hY = m.Env.PyObject_Size(m, aS)
	a = m.M
	if hY == -1 {
		kx = aS
		goto at
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hZ {
		goto au
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = h0
	if h0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
au:
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[163])))
	aT = Fn296(m, rl)
	a = m.M
	if aT == 0 {
		goto as
	}
	h1 = m.Env.PyObject_Size(m, aT)
	a = m.M
	if h1 == -1 {
		kx = aT
		goto at
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < h2 {
		goto av
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = h3
	if h3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
av:
	if hY == h1 {
		goto ar
	}
	rm = m.G23
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	h4 = 0
	Fn302(m, rn, h4, h4)
	a = m.M
as:
	j = 1
	h = b
	k = 167
	goto b
at:
	G = 167
	H = kx
	I = 0
	J = cY
	goto f
ar:
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[96])))
	ar = Fn296(m, rp)
	a = m.M
	if ar == 0 {
		goto aw
	}
	rq = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[173])))
	rr = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(rr)+72))
	if h6 == 0 {
		goto cc
	}
	rs = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, ar, h5)
	a = m.M
	x = rs
cd:
	if x != 0 {
		goto ce
	}
	q = l
	r = b
	s = 171
	t = 0
	u = ar
	goto d
aw:
	j = 1
	h = b
	k = 171
	goto b
cc:
	rt = m.Env.PyObject_GetAttr(m, ar, h5)
	a = m.M
	x = rt
	goto cd
ce:
	h7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h7 {
		goto ax
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h8
	if h8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ax:
	L = 172
	n = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if n == 0 {
		a9 = x
		ba = L
		goto l
	}
	h9 = 0
	ia = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[174])))
	rv = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[175])))
	rw = m.Env.PyDict_SetItem(m, n, ru, rv)
	a = m.M
	if rw < h9 {
		B = x
		C = L
		D = h9
		E = n
		goto e
	}
	ib = 0
	ic = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[176])))
	ry = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[177])))
	rz = m.Env.PyDict_SetItem(m, n, rx, ry)
	a = m.M
	if rz < ib {
		B = x
		C = L
		D = ib
		E = n
		goto e
	}
	id = 0
	ie = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[178])))
	rB = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[28])))
	rC = m.Env.PyDict_SetItem(m, n, rA, rB)
	a = m.M
	if rC < id {
		B = x
		C = L
		D = id
		E = n
		goto e
	}
	ig = 0
	ih = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[179])))
	rE = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[30])))
	rF = m.Env.PyDict_SetItem(m, n, rD, rE)
	a = m.M
	if rF < ig {
		B = x
		C = L
		D = ig
		E = n
		goto e
	}
	ii = 0
	ij = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[180])))
	rH = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[70])))
	rI = m.Env.PyDict_SetItem(m, n, rG, rH)
	a = m.M
	if rI < ii {
		B = x
		C = L
		D = ii
		E = n
		goto e
	}
	ik = 0
	il = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[181])))
	rK = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[82])))
	rL = m.Env.PyDict_SetItem(m, n, rJ, rK)
	a = m.M
	if rL < ik {
		B = x
		C = L
		D = ik
		E = n
		goto e
	}
	im = 0
	in = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[182])))
	rN = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[183])))
	rO = m.Env.PyDict_SetItem(m, n, rM, rN)
	a = m.M
	if rO < im {
		B = x
		C = L
		D = im
		E = n
		goto e
	}
	io = 0
	ip = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[184])))
	rQ = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[183])))
	rR = m.Env.PyDict_SetItem(m, n, rP, rQ)
	a = m.M
	if rR < io {
		B = x
		C = L
		D = io
		E = n
		goto e
	}
	iq = 0
	ir = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[185])))
	rT = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[183])))
	rU = m.Env.PyDict_SetItem(m, n, rS, rT)
	a = m.M
	if rU < iq {
		B = x
		C = L
		D = iq
		E = n
		goto e
	}
	is = 0
	it = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[186])))
	rW = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[63])))
	rX = m.Env.PyDict_SetItem(m, n, rV, rW)
	a = m.M
	if rX < is {
		B = x
		C = L
		D = is
		E = n
		goto e
	}
	iu = 0
	iv = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[187])))
	rZ = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[188])))
	r0 = m.Env.PyDict_SetItem(m, n, rY, rZ)
	a = m.M
	if r0 < iu {
		B = x
		C = L
		D = iu
		E = n
		goto e
	}
	iw = 0
	ix = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[189])))
	r2 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[188])))
	r3 = m.Env.PyDict_SetItem(m, n, r1, r2)
	a = m.M
	if r3 < iw {
		B = x
		C = L
		D = iw
		E = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	b1 = Fn304(m, x, b+68, -2147483647)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iy {
		goto ay
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iz
	if iz != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ay:
	iA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iA {
		goto az
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iB
	if iB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	if b1 == 0 {
		goto aw
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iC {
		goto aA
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iD
	if iD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aA:
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[171])))
	as = Fn296(m, r5)
	a = m.M
	if as == 0 {
		goto aB
	}
	r6 = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[173])))
	r7 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(r7)+72))
	if iF == 0 {
		goto cf
	}
	r8 = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, as, iE)
	a = m.M
	Q = r8
cg:
	if Q != 0 {
		goto ch
	}
	q = l
	r = b
	s = 187
	t = 0
	u = as
	goto d
aB:
	j = 1
	h = b
	k = 187
	goto b
cf:
	r9 = m.Env.PyObject_GetAttr(m, as, iE)
	a = m.M
	Q = r9
	goto cg
ch:
	iG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iG {
		goto aC
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iH
	if iH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aC:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		al = l
		am = b
		an = 188
		ao = Q
		goto k
	}
	bm = 188
	iI = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[190])))
	sb = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[191])))
	sc = m.Env.PyDict_SetItem(m, F, sa, sb)
	a = m.M
	if sc < 0 {
		q = l
		r = b
		s = bm
		t = Q
		u = F
		goto d
	}
	iJ = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[192])))
	se = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[63])))
	sf = m.Env.PyDict_SetItem(m, F, sd, se)
	a = m.M
	if sf < 0 {
		q = l
		r = b
		s = bm
		t = Q
		u = F
		goto d
	}
	iK = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[193])))
	sh = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[194])))
	si = m.Env.PyDict_SetItem(m, F, sg, sh)
	a = m.M
	if si < 0 {
		q = l
		r = b
		s = bm
		t = Q
		u = F
		goto d
	}
	iL = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[195])))
	sk = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[65])))
	sl = m.Env.PyDict_SetItem(m, F, sj, sk)
	a = m.M
	if sl < 0 {
		q = l
		r = b
		s = bm
		t = Q
		u = F
		goto d
	}
	iM = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[196])))
	sn = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[175])))
	so = m.Env.PyDict_SetItem(m, F, sm, sn)
	a = m.M
	if so < 0 {
		q = l
		r = b
		s = bm
		t = Q
		u = F
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	b2 = Fn304(m, Q, b+68, -2147483647)
	a = m.M
	iN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iN {
		goto aD
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iO
	if iO != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aD:
	iP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iP {
		goto aE
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iQ
	if iQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aE:
	if b2 == 0 {
		goto aB
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iR {
		goto aF
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iS
	if iS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aF:
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[163])))
	at = Fn296(m, sq)
	a = m.M
	if at == 0 {
		goto aG
	}
	sr = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[173])))
	ss = *(*int32)(unsafe.Add(a, uint32(at)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(ss)+72))
	if iU == 0 {
		goto ci
	}
	st = m.T0[iU].(func(*base.Module, int32, int32) int32)(m, at, iT)
	a = m.M
	aa = st
cj:
	if aa != 0 {
		goto ck
	}
	q = l
	r = b
	s = 195
	t = 0
	u = at
	goto d
aG:
	j = 1
	h = b
	k = 195
	goto b
ci:
	su = m.Env.PyObject_GetAttr(m, at, iT)
	a = m.M
	aa = su
	goto cj
ck:
	iV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iV {
		goto aH
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iW
	if iW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aH:
	bn = 196
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		a9 = aa
		ba = bn
		goto l
	}
	iX = 0
	iY = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[197])))
	sw = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[106])))
	sx = m.Env.PyDict_SetItem(m, N, sv, sw)
	a = m.M
	if sx < iX {
		B = aa
		C = bn
		D = iX
		E = N
		goto e
	}
	iZ = 0
	i0 = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[198])))
	sz = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[199])))
	sA = m.Env.PyDict_SetItem(m, N, sy, sz)
	a = m.M
	if sA < iZ {
		B = aa
		C = bn
		D = iZ
		E = N
		goto e
	}
	i1 = 0
	i2 = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[200])))
	sC = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[120])))
	sD = m.Env.PyDict_SetItem(m, N, sB, sC)
	a = m.M
	if sD < i1 {
		B = aa
		C = bn
		D = i1
		E = N
		goto e
	}
	i3 = 0
	i4 = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[201])))
	sF = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[202])))
	sG = m.Env.PyDict_SetItem(m, N, sE, sF)
	a = m.M
	if sG < i3 {
		B = aa
		C = bn
		D = i3
		E = N
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	b3 = Fn304(m, aa, b+68, -2147483647)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < i5 {
		goto aI
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = i6
	if i6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aI:
	i7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i7 {
		goto aJ
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i8
	if i8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aJ:
	if b3 == 0 {
		goto aG
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i9 {
		goto aK
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ja
	if ja != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aK:
	sH = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[172])))
	au = Fn296(m, sI)
	a = m.M
	if au == 0 {
		goto aL
	}
	sJ = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[173])))
	sK = *(*int32)(unsafe.Add(a, uint32(au)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(sK)+72))
	if jc == 0 {
		goto cl
	}
	sL = m.T0[jc].(func(*base.Module, int32, int32) int32)(m, au, jb)
	a = m.M
	y = sL
cm:
	if y != 0 {
		goto cn
	}
	q = l
	r = b
	s = 202
	t = 0
	u = au
	goto d
aL:
	j = 1
	h = b
	k = 202
	goto b
cl:
	sM = m.Env.PyObject_GetAttr(m, au, jb)
	a = m.M
	y = sM
	goto cm
cn:
	jd = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jd {
		goto aM
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = je
	if je != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aM:
	o = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if o == 0 {
		al = l
		am = b
		an = 203
		ao = y
		goto k
	}
	R = 203
	jf = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[203])))
	sO = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[99])))
	sP = m.Env.PyDict_SetItem(m, o, sN, sO)
	a = m.M
	if sP < 0 {
		q = l
		r = b
		s = R
		t = y
		u = o
		goto d
	}
	jg = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[204])))
	sR = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[205])))
	sS = m.Env.PyDict_SetItem(m, o, sQ, sR)
	a = m.M
	if sS < 0 {
		q = l
		r = b
		s = R
		t = y
		u = o
		goto d
	}
	jh = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[206])))
	sU = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[207])))
	sV = m.Env.PyDict_SetItem(m, o, sT, sU)
	a = m.M
	if sV < 0 {
		q = l
		r = b
		s = R
		t = y
		u = o
		goto d
	}
	ji = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[208])))
	sX = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[209])))
	sY = m.Env.PyDict_SetItem(m, o, sW, sX)
	a = m.M
	if sY < 0 {
		q = l
		r = b
		s = R
		t = y
		u = o
		goto d
	}
	jj = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[210])))
	s0 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[211])))
	s1 = m.Env.PyDict_SetItem(m, o, sZ, s0)
	a = m.M
	if s1 < 0 {
		q = l
		r = b
		s = R
		t = y
		u = o
		goto d
	}
	jk = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[212])))
	s3 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[213])))
	s4 = m.Env.PyDict_SetItem(m, o, s2, s3)
	a = m.M
	if s4 < 0 {
		q = l
		r = b
		s = R
		t = y
		u = o
		goto d
	}
	jl = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[214])))
	s6 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[215])))
	s7 = m.Env.PyDict_SetItem(m, o, s5, s6)
	a = m.M
	if s7 < 0 {
		q = l
		r = b
		s = R
		t = y
		u = o
		goto d
	}
	jm = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[216])))
	s9 = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[217])))
	ta = m.Env.PyDict_SetItem(m, o, s8, s9)
	a = m.M
	if ta < 0 {
		q = l
		r = b
		s = R
		t = y
		u = o
		goto d
	}
	jn = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[218])))
	tc = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[219])))
	td = m.Env.PyDict_SetItem(m, o, tb, tc)
	a = m.M
	if td < 0 {
		q = l
		r = b
		s = R
		t = y
		u = o
		goto d
	}
	jo = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[220])))
	tf = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[221])))
	tg = m.Env.PyDict_SetItem(m, o, te, tf)
	a = m.M
	if tg < 0 {
		q = l
		r = b
		s = R
		t = y
		u = o
		goto d
	}
	jp = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[222])))
	ti = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[223])))
	tj = m.Env.PyDict_SetItem(m, o, th, ti)
	a = m.M
	if tj < 0 {
		q = l
		r = b
		s = R
		t = y
		u = o
		goto d
	}
	jq = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[224])))
	tl = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[201])))
	tm = m.Env.PyDict_SetItem(m, o, tk, tl)
	a = m.M
	if tm < 0 {
		q = l
		r = b
		s = R
		t = y
		u = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	b4 = Fn304(m, y, b+68, -2147483647)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jr {
		goto aN
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = js
	if js != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aN:
	jt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jt {
		goto aO
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ju
	if ju != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aO:
	if b4 == 0 {
		goto aL
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jv {
		goto aP
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jw
	if jw != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aP:
	cZ = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[1])))
	to = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[225])))
	tp = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[226])))
	tq = m.Env.PyDict_SetItem(m, tn, to, tp)
	a = m.M
	if !(0 <= tq) {
		j = 1
		h = b
		k = 222
		goto b
	}
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[225])))
	S = Fn296(m, ts)
	a = m.M
	if S == 0 {
		j = 1
		h = b
		k = 239
		goto b
	}
	jx = *(*int32)(unsafe.Add(a, uint32(S)+4))
	tt = m.G20
	if jx == tt {
		goto co
	}
	tu = m.G21
	if jx != tu {
		goto cp
	}
co:
	jy = *(*int32)(unsafe.Add(a, uint32(S)))
	if jy <= 1073741823 {
		goto cq
	}
	bo = 0
	b9 = 0
	z = S
D:
	ah = b9
E:
	if bo != 0 {
		goto cr
	}
	tx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ty = m.G20
	jF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if tx != ty {
		goto cs
	}
	if jF <= ah {
		goto r
	}
	tz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(tz+ah<<2)))
	jG = *(*int32)(unsafe.Add(a, uint32(c1)))
	if jG < 1073741824 {
		jI = jG
		c3 = c1
		goto aQ
	}
	c4 = c1
aR:
	aY = c4
	cg = ah + 1
ct:
	dh = 0
	km = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[1])))
	uc = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[168])))
	ud = m.Env.PyDict_SetItem(m, ub, uc, aY)
	a = m.M
	if dh <= ud {
		goto cu
	}
	G = 239
	H = aY
	I = z
	J = dh
	goto f
aS:
	if 1073741823 < c0 {
		bo = b6
		b9 = b7
		z = b8
		goto D
	}
	jE = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jE
	if jE != 0 {
		bo = b6
		b9 = b7
		z = b8
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	bo = b6
	b9 = b7
	z = b8
	goto D
cp:
	jB = 239
	jC = 0
	b5 = m.Env.PyObject_GetIter(m, S)
	a = m.M
	if b5 != 0 {
		goto cv
	}
	G = jB
	H = S
	I = 0
	J = jC
	goto f
cq:
	jz = jy + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = jz
	jA = 0
	c0 = jz
	b6 = jA
	b7 = jA
	b8 = S
	goto aS
cv:
	tv = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(tv)+112))
	if jD == 0 {
		G = jB
		H = S
		I = b5
		J = jC
		goto f
	}
	tw = *(*int32)(unsafe.Add(a, uint32(S)))
	c0 = tw
	b6 = jD
	b7 = -1
	b8 = b5
	goto aS
r:
	jL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jL {
		goto aT
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jM
	if jM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aT:
	c5 = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[1])))
	tE = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[227])))
	tF = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[228])))
	tG = m.Env.PyDict_SetItem(m, tD, tE, tF)
	a = m.M
	if 0 <= tG {
		goto cw
	}
	j = 1
	h = b
	k = 242
	goto b
cr:
	jJ = m.T0[bo].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if jJ != 0 {
		aY = jJ
		cg = ah
		goto ct
	}
	jK = m.Env.PyErr_Occurred(m)
	a = m.M
	if jK == 0 {
		goto r
	}
	tA = m.G22
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	tC = Fn299(m, jK, tB)
	a = m.M
	if tC != 0 {
		goto cx
	}
	al = l
	am = b
	an = 239
	ao = z
	goto k
aQ:
	*(*int32)(unsafe.Add(a, uint32(c3))) = jI + 1
	c4 = c3
	goto aR
cs:
	if jF <= ah {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(z+16+ah<<2)))
	jH = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jH {
		c4 = c2
		goto aR
	}
	jI = jH
	c3 = c2
	goto aQ
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
cw:
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[227])))
	T = Fn296(m, tI)
	a = m.M
	if T == 0 {
		j = 1
		h = b
		k = 247
		goto b
	}
	jN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	tJ = m.G20
	if jN == tJ {
		goto cy
	}
	tK = m.G21
	if jN != tK {
		goto cz
	}
cy:
	jO = *(*int32)(unsafe.Add(a, uint32(T)))
	if jO <= 1073741823 {
		goto cA
	}
	A = T
	bp = 0
	ce = 0
F:
	ai = ce
G:
	if bp != 0 {
		goto cB
	}
	tN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	tO = m.G20
	jT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if tN != tO {
		goto cC
	}
	if jT <= ai {
		goto s
	}
	tP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(tP+ai<<2)))
	jU = *(*int32)(unsafe.Add(a, uint32(c7)))
	if jU < 1073741824 {
		jW = jU
		c9 = c7
		goto aU
	}
	da = c7
aV:
	cf = ai + 1
	aV = da
cD:
	j9 = 0
	ka = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[1])))
	t0 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[168])))
	t1 = m.Env.PyDict_SetItem(m, tZ, t0, aV)
	a = m.M
	if j9 <= t1 {
		goto cE
	}
	dd = A
	de = 247
	df = j9
	dg = aV
aW:
	kl = 0
	U = dd
	V = de
	W = kl
	X = df
	Y = dg
	Z = kl
	goto i
aX:
	if 1073741823 < c6 {
		A = cb
		bp = cc
		ce = cd
		goto F
	}
	jS = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jS
	if jS != 0 {
		A = cb
		bp = cc
		ce = cd
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	A = cb
	bp = cc
	ce = cd
	goto F
cz:
	ca = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if ca != 0 {
		goto cF
	}
	al = l
	am = b
	an = 247
	ao = T
	goto k
cA:
	jP = jO + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = jP
	jQ = 0
	cb = T
	c6 = jP
	cc = jQ
	cd = jQ
	goto aX
cF:
	tL = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(tL)+112))
	if jR == 0 {
		dd = ca
		de = 247
		df = 0
		dg = T
		goto aW
	}
	tM = *(*int32)(unsafe.Add(a, uint32(T)))
	cb = ca
	c6 = tM
	cc = jR
	cd = -1
	goto aX
s:
	jZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jZ {
		goto aY
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = j0
	if j0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aY:
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[168])))
	db = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[0])))
	tT = *(*int32)(unsafe.Add(a, uint32(db)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(tT)+76))
	if j3 == 0 {
		goto cG
	}
	tU = m.T0[j3].(func(*base.Module, int32, int32, int32) int32)(m, db, j2, 0)
	a = m.M
	j4 = tU
cH:
	if 0 <= j4 {
		goto cI
	}
	j = 1
	h = b
	k = 249
	goto b
cB:
	jX = m.T0[bp].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if jX != 0 {
		cf = ai
		aV = jX
		goto cD
	}
	jY = m.Env.PyErr_Occurred(m)
	a = m.M
	if jY == 0 {
		goto s
	}
	tQ = m.G22
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tS = Fn299(m, jY, tR)
	a = m.M
	if tS != 0 {
		goto cJ
	}
	a9 = A
	ba = 247
	goto l
aU:
	*(*int32)(unsafe.Add(a, uint32(c9))) = jW + 1
	da = c9
	goto aV
cC:
	if jT <= ai {
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(A+16+ai<<2)))
	jV = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < jV {
		da = c8
		goto aV
	}
	jW = jV
	c9 = c8
	goto aU
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
cG:
	tV = m.Env.PyObject_SetAttr(m, db, j2, int32(0))
	a = m.M
	j4 = tV
	goto cH
cI:
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		goto g
	}
	j5 = 0
	j6 = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	tX = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[229])))
	tY = m.Env.PyDict_SetItem(m, tW, tX, aU)
	a = m.M
	if !(j5 <= tY) {
		ab = aU
		ac = 1
		ad = 0
		ae = j5
		goto h
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < j7 {
		ap = b
		goto j
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = j8
	if j8 != 0 {
		ap = b
		goto j
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ap = b
	goto j
cE:
	kb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kb {
		goto aZ
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kc
	if kc != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aZ:
	dc = 248
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[172])))
	av = Fn296(m, t3)
	a = m.M
	if av == 0 {
		a9 = A
		ba = dc
		goto l
	}
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[168])))
	aW = Fn296(m, t5)
	a = m.M
	if aW == 0 {
		dd = A
		de = dc
		df = 0
		dg = av
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t7
	aX = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if aX == 0 {
		kd = 0
		U = A
		V = dc
		W = aW
		X = kd
		Y = av
		Z = kd
		goto i
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ke {
		goto a0
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kf
	if kf != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a0:
	kg = 0
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[230])))
	ua = m.Env.PyObject_SetItem(m, av, aX, t9)
	a = m.M
	if !(kg <= ua) {
		aA = A
		aB = 248
		aC = kg
		aD = 0
		aE = av
		aF = aX
		goto m
	}
	kh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kh {
		goto a1
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ki
	if ki != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a1:
	kj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kj {
		ai = cf
		goto G
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kk
	if kk != 0 {
		ai = cf
		goto G
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ai = cf
	goto G
cu:
	kn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kn {
		goto a2
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ko
	if ko != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a2:
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[172])))
	aw = Fn296(m, uf)
	a = m.M
	if aw == 0 {
		bb = l
		bc = b
		bd = 240
		be = z
		goto o
	}
	kp = 240
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[168])))
	aZ = Fn296(m, uh)
	a = m.M
	if aZ == 0 {
		G = kp
		H = aw
		I = z
		J = dh
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uj
	a0 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if a0 == 0 {
		G = kp
		H = aw
		I = z
		J = aZ
		goto f
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kq {
		goto a3
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kr
	if kr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a3:
	ks = 0
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[231])))
	um = m.Env.PyObject_SetItem(m, aw, a0, ul)
	a = m.M
	if !(ks <= um) {
		U = a0
		V = 240
		W = aw
		X = ks
		Y = z
		Z = 0
		goto i
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kt {
		goto a4
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ku
	if ku != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a4:
	kv = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kv {
		ah = cg
		goto E
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kw
	if kw != 0 {
		ah = cg
		goto E
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ah = cg
	goto E
b7:
	kD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kD {
		goto a5
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kE
	if kE != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a5:
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[168])))
	a2 = Fn296(m, ur)
	a = m.M
	if a2 == 0 {
		dj = 161
		dk = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ut
	aj = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if aj == 0 {
		ab = a2
		ac = 161
		ad = w
		ae = 0
		goto h
	}
	kF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kF {
		goto a6
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kG
	if kG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a6:
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[163])))
	ax = Fn296(m, uv)
	a = m.M
	if ax == 0 {
		G = 161
		H = w
		I = aj
		J = 0
		goto f
	}
	di = 161
	kH = 0
	uw = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[168])))
	a3 = Fn296(m, ux)
	a = m.M
	if a3 == 0 {
		U = ax
		V = di
		W = w
		X = 0
		Y = aj
		Z = kH
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uz
	a4 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if a4 == 0 {
		U = ax
		V = di
		W = w
		X = a3
		Y = aj
		Z = kH
		goto i
	}
	kI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kI {
		goto a7
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kJ
	if kJ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a7:
	uA = m.Env.PyObject_SetItem(m, ax, a4, aj)
	a = m.M
	if !(0 <= uA) {
		U = ax
		V = di
		W = w
		X = 0
		Y = aj
		Z = a4
		goto i
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kK {
		goto a8
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kL
	if kL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a8:
	kM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kM {
		goto a9
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kN
	if kN != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a9:
	kO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kO {
		ag = ch
		goto B
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kP
	if kP != 0 {
		ag = ch
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	ag = ch
	goto B
bX:
	kU = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kU {
		goto ba
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kV
	if kV != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ba:
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[168])))
	a6 = Fn296(m, uF)
	a = m.M
	if a6 == 0 {
		a9 = v
		ba = 151
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uH
	bq = 151
	ak = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if ak == 0 {
		lb = v
		lc = bq
		ld = a6
		goto bP
	}
	kW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kW {
		goto bb
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kX
	if kX != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bb:
	dl = 0
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[163])))
	ay = Fn296(m, uJ)
	a = m.M
	if ay == 0 {
		kY = 0
		aA = v
		aB = bq
		aC = ak
		aD = kY
		aE = dl
		aF = kY
		goto m
	}
	uK = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[168])))
	a7 = Fn296(m, uL)
	a = m.M
	if a7 == 0 {
		aA = v
		aB = bq
		aC = ak
		aD = ay
		aE = dl
		aF = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uN
	a8 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if a8 == 0 {
		aA = v
		aB = bq
		aC = ak
		aD = ay
		aE = dl
		aF = a7
		goto m
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kZ {
		goto bc
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = k0
	if k0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bc:
	k1 = 0
	uO = m.Env.PyObject_SetItem(m, ay, a8, ak)
	a = m.M
	if !(k1 <= uO) {
		aA = v
		aB = bq
		aC = ak
		aD = ay
		aE = a8
		aF = k1
		goto m
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < k2 {
		goto bd
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = k3
	if k3 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bd:
	k4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < k4 {
		goto be
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = k5
	if k5 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
be:
	k6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < k6 {
		af = ci
		goto z
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = k7
	if k7 != 0 {
		af = ci
		goto z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	af = ci
	goto z
bi:
	uZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if uZ != 0 {
		ap = h
		goto j
	}
	u0 = m.G1
	u1 = m.G3
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	m.Env.PyErr_SetString(m, u2, u0+80670)
	a = m.M
	ap = h
	goto j
bk:
	lA = 0
	goto bl
}
func Fn783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fu, nR, b, fv, fw, nS, fx, nT, eh, nU, bY, fy, fz, nV, nW, nX int32
	var nY, nZ, fA, G, n0, n1, ei, ej, fB, fC, fD, fE, fF, bZ, fG, bj int32
	var fH, dc, fI, fJ, fK, fL, n2, n3, fM, n4, fN, n5, t, fO, n6, ek int32
	var n7, b0, fP, fQ, n8, n9, oa, fR, H, ob, oc, el, em, fS, fT, fU int32
	var fV, ay, bk, fW, fX, od, az, fY, e, fZ, f0, f1, f2, f3, f4, f5 int32
	var I, oe, f6, of, f7, og, oh, u, oi, oj, ok, ol, f8, f9, ga, gb int32
	var gc, gd, ge, om, en, on, b1, gf, gg, oo, op, oq, gh, D, or, gi int32
	var os, gj, ot, ou, bl, ov, ow, eo, ep, gk, gl, gm, gn, bm, gp, b2 int32
	var gq, J, gr, gs, gt, gu, gv, gw, gx, aA, ox, oy, v, gy, gz, oz int32
	var oA, gA, gB, gC, oB, eq, dd, gD, de, gE, oC, oD, gF, oE, oF, oG int32
	var k, oH, gG, er, oI, oJ, oK, oL, b3, es, gH, gI, oM, gJ, oN, oO int32
	var oP, oQ, oR, gK, oS, gL, oT, b4, gM, oU, gN, b5, gO, oV, oW, gP int32
	var oX, oY, oZ, bn, gQ, gR, o0, s, o1, et, gS, o2, o3, gT, gU, o4 int32
	var eu, gV, o5, o6, o7, gW, gX, o8, gY, o9, gZ, pa, pb, K, g0, g1 int32
	var g2, g3, pc, pd, pe, pf, Z, g4, g5, g6, g7, g8, g9, pg, ph, pi int32
	var df, ha, hb, hc, pj, pk, hd, pl, pm, pn, l, po, he, ev, pp, pq int32
	var pr, ps, b6, ew, hf, hg, pt, hh, pu, pv, pw, px, py, hi, pz, hj int32
	var pA, b7, hk, pB, hl, b8, hm, hn, ho, pC, ex, pD, b9, hp, hq, pE int32
	var pF, pG, hr, r, pH, hs, pI, ht, pJ, pK, L, pL, hu, pM, hv, pN int32
	var pO, aa, ey, dg, pP, hw, pQ, hx, pR, pS, p, hy, pT, pU, bo, ez int32
	var hz, hA, hB, pV, pW, pX, pY, pZ, p0, p1, p2, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, hK, hL, hM, hN, hO, p3, bp, bq, hP, hQ, p4, p5, eA int32
	var eB, hR, hS, hT, hU, br, ca, hV, hW, dh, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, h5, h6, h7, h8, g, p6, h9, p7, ia, p8, p9, f, ib, qa int32
	var qb, ic, qc, qd, qe, d, qf, id, qg, qh, ie, qi, qj, qk, ab, ql int32
	var ig, ih, ii, eC, eD, di, eE, eF, eG, eH, ij, ik, cb, il, im, in int32
	var io, ip, qm, qn, bs, eI, iq, ir, is, qo, qp, qq, qr, qs, qt, qu int32
	var qv, it, qw, qx, iu, qy, qz, qA, ac, qB, iv, iw, ix, iy, iz, iA int32
	var iB, cc, cd, qC, qD, iC, dj, iD, iE, iF, iG, iH, qE, qF, iI, qG int32
	var qH, qI, ad, iJ, qJ, iK, iL, iM, iN, iO, iP, qK, iQ, qL, iR, qM int32
	var qN, aB, iS, iT, iU, bt, iV, iW, iX, iY, iZ, i0, i1, i2, qO, qP int32
	var dk, i3, i4, i5, i6, qQ, bu, ae, dl, dm, dn, bv, qR, qS, do, i7 int32
	var i8, i9, ja, jb, jc, ce, eJ, h, qT, qU, qV, qW, jd, je, jf, qX int32
	var jg, qY, jh, qZ, q0, aC, ji, q1, q2, jj, jk, jl, jm, q3, q4, jn int32
	var q5, q6, q7, af, q8, jo, jp, jq, jr, js, jt, ju, jv, q9, jw, ra int32
	var jx, jy, jz, c, rb, rc, rd, jA, re, jB, jC, jD, jE, rf, rg, jF int32
	var rh, ri, rj, w, rk, rl, rm, rn, jG, jH, jI, jJ, jK, ro, jL, rp int32
	var jM, rq, rr, x, rs, rt, ru, rv, jN, jO, jP, jQ, jR, rw, eK, jS int32
	var rx, ry, rz, jT, rA, jU, rB, rC, eL, j, rD, jV, rE, jW, rF, rG int32
	var ag, rH, jX, rI, jY, rJ, rK, aD, jZ, eM, j0, j1, j2, bw, i, j3 int32
	var j4, j5, j6, j7, rL, rM, j8, rN, rO, rP, ah, rQ, j9, ka, kb, kc int32
	var kd, ke, rR, kf, kg, kh, rS, rT, ki, rU, rV, rW, ai, rX, kj, kk int32
	var kl, km, kn, ko, kp, kq, rY, rZ, kr, r0, r1, r2, aj, r3, ks, kt int32
	var ku, kv, kw, kx, r4, ky, r5, kz, r6, r7, aE, kA, r8, r9, kB, kC int32
	var kD, kE, sa, sb, kF, kG, sc, eN, kH, dp, dq, dr, kI, kJ, sd, se int32
	var ak, kK, kL, sf, eO, kM, eP, ds, kN, kO, sg, sh, si, sj, sk, sl int32
	var sm, sn, kP, kQ, so, eQ, kR, sp, sq, sr, kS, kT, ss, bx, al, n int32
	var eR, st, su, kU, sv, eS, kV, sw, sx, aF, by, sy, sz, bz, kW, kX int32
	var sA, kY, sB, kZ, sC, sD, aG, k0, k1, dt, k2, k3, k4, k5, k6, k7 int32
	var k8, sE, k9, sF, la, sG, sH, aH, lb, lc, ld, bA, le, lf, lg, lh int32
	var sI, du, sJ, dv, sK, sL, E, sM, li, sN, lj, sO, sP, aI, dw, dx int32
	var lk, ll, lm, bB, bC, ln, lo, lp, sQ, sR, bD, lq, lr, eT, eU, ls int32
	var lt, lu, lv, sS, eV, lw, sT, sU, sV, sW, aJ, aK, o, lx, ly, sX int32
	var sY, sZ, s0, lz, lA, lB, aL, lC, s1, eW, lD, s2, s3, am, s4, lE int32
	var s5, lF, s6, s7, aM, lG, aN, lH, eX, lI, lJ, N, O, lK, dy, lL int32
	var s8, eY, s9, cf, lM, lN, ta, tb, tc, lO, P, td, te, eZ, e0, lP int32
	var lQ, lR, lS, cg, lT, bE, lU, lV, lW, lX, lY, lZ, e1, e2, ch, ci int32
	var cj, l4, e3, e4, l5, l6, dz, dA, dB, dC, l7, e5, dD, l8, l9, ma int32
	var mb, dE, dF, dG, dH, dI, dJ, mc, ck, e6, e7, e8, e9, fa, fb, fc int32
	var fd, fe, ff, md, me, q, cl, mf, mg, tf, tg, mh, fg, mi, mj, mk int32
	var th, fh, ti, cm, ml, mm, tj, tk, tl, mn, Q, tm, tn, fi, fj, mo int32
	var mp, mq, mr, ms, cn, bF, mt, to, mu, mv, mw, mx, my, fk, aO, fl int32
	var fm, fn, F, fo, fp, fq, mz, dK, dL, dM, dN, dO, dP, mA, mB, mC int32
	var mD, mE, mF, mG, mH, mI, fr, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, mJ, mK, mL, dQ, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV int32
	var mW, mX, mY, mZ, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, fs, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var m0, m1, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, a3, a4, m2 int32
	var m3, m4, m5, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, m6, m7 int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, dR, m8, bg, bh, bi, m9, bT int32
	var bU, bV, bW, y, z, A, B, C, na, nb, nc, nd, ne, nf, R, S int32
	var T, U, V, W, X, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, ng, d4, d5, bX, d6, d7, d8, d9, ea, eb, ec, ed, ee, nh, ni int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, nj, nk, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, ft, nl, nm, nn, Y, c3, c4, c5, ef int32
	var c6, c7, no, c8, c9, da, db, eg, np, nq, nr, ns, nt, nu, nv, nw int32
	var nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK int32
	var tp, tq, nL, nM, tr, ts, nN, nO, tt, tu, nP, nQ int64
	var tv, tw, tx float64
	_ = sr
	fu = 0
	nR = m.G0
	b = nR - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fv {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fv + 1
b2:
	fw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fw {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fw + 1
b3:
	nS = m.G5
	if l2 != nS {
		t = l2
		goto H
	}
	fx = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[235])))
	eh = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[238])))
	nU = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, nT, eh, nU)
	a = m.M
	if bY == 0 {
		goto b4
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fy {
		G = bY
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fy + 1
	G = bY
aq:
	n0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n1 = m.G43
	if n0 == n1 {
		goto b5
	}
	fF = -2147483648
	bZ = G
	fG = b + 20
	bj = 0
b6:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	dc = Fn400(m, bZ, fG, fF)
	a = m.M
	if bj == fH {
		goto I
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fI {
		goto I
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fJ
	if fJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
I:
	fK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fK {
		goto ar
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fL
	if fL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ar:
	n2 = m.G5
	if dc == 0 {
		ft = n2
		goto J
	}
	n3 = m.G5
	fM = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < fM {
		t = dc
		goto H
	}
	n4 = m.G5
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(n4))) = fN
	if fN != 0 {
		t = dc
		goto H
	}
	n5 = m.G5
	m.Env.X_Py_Dealloc(m, n5)
	a = m.M
	t = dc
H:
	fO = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[235])))
	ek = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[236])))
	n7 = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, n6, ek, n7)
	a = m.M
	if b0 == 0 {
		goto b7
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fP {
		H = b0
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fP + 1
	H = b0
as:
	ob = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oc = m.G43
	if ob == oc {
		goto b8
	}
	ay = 0
	bk = H
	fW = b + 20
	fX = -2147483647
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	od = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[237])))
	if az == 0 {
		goto ca
	}
	fY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fY {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fY + 1
cb:
	e = m.Env.PyObject_Vectorcall(m, bk, fW, fX, az)
	a = m.M
	if ay == 0 {
		goto K
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fZ {
		goto K
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f0
	if f0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
K:
	f1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f1 {
		goto at
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = f2
	if f2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
at:
	f3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f3 {
		goto au
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f4
	if f4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
au:
	if e != 0 {
		goto cc
	}
	f5 = m.G1
	Fn389(m, f5+104871, 3843, f5+2451)
	a = m.M
	I = 0
	cT = l0
	cU = I
	cV = I
	cW = I
	cX = I
	cY = I
	cZ = I
	c0 = I
	c1 = I
	c2 = I
s:
	c3 = cT
	c4 = cU
	c5 = cV
	ef = t
	c6 = cW
	c7 = cX
	no = cY
	c8 = cZ
	c9 = c0
	da = c1
	db = c2
cd:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if eg == 0 {
		goto L
	}
	np = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < np {
		goto L
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = nq
	if nq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
L:
	if c7 == 0 {
		goto M
	}
	nr = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < nr {
		goto M
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = ns
	if ns != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
M:
	if c4 == 0 {
		goto N
	}
	nt = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < nt {
		goto N
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = nu
	if nu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
N:
	if db == 0 {
		goto O
	}
	nv = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < nv {
		goto O
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = nw
	if nw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
O:
	if da == 0 {
		goto P
	}
	nx = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nx {
		goto P
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = ny
	if ny != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
P:
	if c6 == 0 {
		goto Q
	}
	nz = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < nz {
		goto Q
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = nA
	if nA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
Q:
	if c9 == 0 {
		goto R
	}
	nB = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < nB {
		goto R
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = nC
	if nC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
R:
	if c8 == 0 {
		goto S
	}
	nD = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < nD {
		goto S
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = nE
	if nE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
S:
	if c5 == 0 {
		goto T
	}
	nF = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < nF {
		goto T
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = nG
	if nG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
T:
	if c3 == 0 {
		goto U
	}
	nH = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < nH {
		goto U
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = nI
	if nI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
U:
	nJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nJ {
		goto av
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = nK
	if nK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
av:
	m.G0 = b + 48
	return no
aw:
	nn = m.G1
	Fn389(m, nn+104871, nl, nn+2451)
	a = m.M
	Y = 0
	c3 = l0
	c4 = Y
	c5 = Y
	ef = nm
	c6 = Y
	c7 = Y
	no = Y
	c8 = Y
	c9 = Y
	da = Y
	db = Y
	goto cd
J:
	nl = 3841
	nm = ft
	goto aw
b4:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto ce
	}
	nV = m.G11
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.G5
	nY = m.Env.PyErr_GivenExceptionMatches(m, fz, nW)
	a = m.M
	if nY == 0 {
		ft = nX
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	nZ = m.G5
	fA = Fn411(m, eh)
	a = m.M
	if fA == 0 {
		ft = nZ
		goto J
	}
	G = fA
	goto aq
b5:
	ei = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < fB {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = fB + 1
cf:
	fC = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < fC {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = fC + 1
cg:
	fD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fD {
		goto ax
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fE
	if fE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ax:
	fF = 1
	bZ = ei
	fG = b + 16
	bj = ej
	goto b6
ay:
	nl = 3843
	nm = t
	goto aw
b7:
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ == 0 {
		goto ch
	}
	n8 = m.G11
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_GivenExceptionMatches(m, fQ, n9)
	a = m.M
	if oa == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	fR = Fn411(m, ek)
	a = m.M
	if fR == 0 {
		goto ay
	}
	H = fR
	goto as
b8:
	el = *(*int32)(unsafe.Add(a, uint32(H)+8))
	em = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < fS {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = fS + 1
ci:
	fT = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < fT {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = fT + 1
cj:
	fU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fU {
		goto az
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fV
	if fV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	ay = em
	bk = el
	fW = b + 16
	fX = 2
	goto b9
aA:
	if cL == 0 {
		cT = cI
		cU = cJ
		cV = cK
		cW = cM
		cX = cN
		cY = cO
		cZ = cP
		c0 = cQ
		c1 = cR
		c2 = cS
		goto s
	}
	nj = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nj {
		cT = cI
		cU = cJ
		cV = cK
		cW = cM
		cX = cN
		cY = cO
		cZ = cP
		c0 = cQ
		c1 = cR
		c2 = cS
		goto s
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = nk
	if nk != 0 {
		cT = cI
		cU = cJ
		cV = cK
		cW = cM
		cX = cN
		cY = cO
		cZ = cP
		c0 = cQ
		c1 = cR
		c2 = cS
		goto s
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	cT = cI
	cU = cJ
	cV = cK
	cW = cM
	cX = cN
	cY = cO
	cZ = cP
	c0 = cQ
	c1 = cR
	c2 = cS
	goto s
t:
	nh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < nh {
		goto aB
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ni
	if ni != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aB:
	cI = d4
	cJ = d5
	cK = d7
	cL = d6
	cM = d8
	cN = d9
	cO = ee
	cP = ea
	cQ = eb
	cR = ec
	cS = ed
	goto aA
u:
	ng = m.G1
	Fn389(m, ng+104871, dZ, ng+2451)
	a = m.M
	d4 = dT
	d5 = dU
	bX = e
	d6 = dV
	d7 = dW
	d8 = dX
	d9 = dY
	ea = d0
	eb = d1
	ec = d2
	ed = d3
	ee = 0
	goto t
c:
	dS = 0
	dT = R
	dU = S
	dV = T
	dW = dS
	dX = dS
	dY = U
	dZ = V
	d0 = dS
	d1 = dS
	d2 = W
	d3 = X
	goto u
aC:
	R = na
	S = nb
	T = nc
	U = nd
	V = ne
	W = 0
	X = nf
	goto c
a:
	na = y
	nb = z
	nc = A
	nd = B
	ne = C
	nf = 0
	goto aC
e:
	y = bT
	z = 0
	A = bU
	B = bV
	C = bW
	goto a
d:
	m9 = 0
	bT = bh
	bU = m9
	bV = m9
	bW = bi
	goto e
v:
	m8 = m.G1
	Fn389(m, m8+104871, dR, m8+2451)
	a = m.M
	bg = 0
	if cB == bg {
		cI = cz
		cJ = cA
		cK = bg
		cL = cC
		cM = cD
		cN = cE
		cO = bg
		cP = bg
		cQ = cF
		cR = cG
		cS = cH
		goto aA
	}
	d4 = cz
	d5 = cA
	bX = cB
	d6 = cC
	d7 = bg
	d8 = cD
	d9 = cE
	ea = bg
	eb = cF
	ec = cG
	ed = cH
	ee = bg
	goto t
i:
	m6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < m6 {
		cz = a5
		cA = a6
		cB = a7
		cC = a8
		cD = a9
		cE = ba
		cF = bc
		cG = bd
		cH = be
		dR = bf
		goto v
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = m7
	if m7 != 0 {
		cz = a5
		cA = a6
		cB = a7
		cC = a8
		cD = a9
		cE = ba
		cF = bc
		cG = bd
		cH = be
		dR = bf
		goto v
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	cz = a5
	cA = a6
	cB = a7
	cC = a8
	cD = a9
	cE = ba
	cF = bc
	cG = bd
	cH = be
	dR = bf
	goto v
w:
	if a3 == 0 {
		goto V
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < m2 {
		goto V
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = m3
	if m3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
V:
	if a4 == 0 {
		goto W
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < m4 {
		goto W
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = m5
	if m5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
W:
	if cu == 0 {
		cz = co
		cA = cp
		cB = cq
		cC = cr
		cD = cs
		cE = ct
		cF = cv
		cG = cw
		cH = cx
		dR = cy
		goto v
	}
	a5 = co
	a6 = cp
	a7 = cq
	a8 = cr
	a9 = cs
	ba = ct
	bb = cu
	bc = cv
	bd = cw
	be = cx
	bf = cy
	goto i
j:
	m0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < m0 {
		co = aP
		cp = aQ
		cq = aR
		cr = aS
		cs = aU
		ct = aV
		cu = aW
		cv = aX
		cw = aY
		cx = aZ
		cy = a0
		a3 = a1
		a4 = a2
		goto w
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = m1
	if m1 != 0 {
		co = aP
		cp = aQ
		cq = aR
		cr = aS
		cs = aU
		ct = aV
		cu = aW
		cv = aX
		cw = aY
		cx = aZ
		cy = a0
		a3 = a1
		a4 = a2
		goto w
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	co = aP
	cp = aQ
	cq = aR
	cr = aS
	cs = aU
	ct = aV
	cu = aW
	cv = aX
	cw = aY
	cx = aZ
	cy = a0
	a3 = a1
	a4 = a2
	goto w
k:
	fs = 0
	if bK == fs {
		co = bG
		cp = bH
		cq = bI
		cr = bJ
		cs = bL
		ct = bM
		cu = bN
		cv = fs
		cw = bO
		cx = bP
		cy = bQ
		a3 = bR
		a4 = bS
		goto w
	}
	aP = bG
	aQ = bH
	aR = bI
	aS = bJ
	aT = bK
	aU = bL
	aV = bM
	aW = bN
	aX = fs
	aY = bO
	aZ = bP
	a0 = bQ
	a1 = bR
	a2 = bS
	goto j
aD:
	m.Env.X_Py_Dealloc(m, mP)
	a = m.M
	bG = mM
	bH = mN
	bI = mO
	bJ = mQ
	bK = mR
	bL = mS
	bM = mT
	bN = mU
	bO = mW
	bP = mX
	bQ = mY
	bR = mZ
	bS = mV
	goto k
f:
	mJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if mJ <= 1073741823 {
		goto ck
	}
	mK = 0
	bG = an
	bH = ao
	bI = e
	bJ = aq
	bK = ar
	bL = as
	bM = at
	bN = au
	bO = av
	bP = aw
	bQ = ax
	bR = mK
	bS = mK
	goto k
aE:
	fr = 0
	an = mB
	ao = mC
	ap = mD
	aq = mE
	ar = fr
	as = fr
	at = mF
	au = fr
	av = mG
	aw = mH
	ax = mI
	goto f
x:
	mA = 0
	mB = dK
	mC = dL
	mD = dM
	mE = dN
	mF = dO
	mG = mA
	mH = mA
	mI = dP
	goto aE
X:
	mz = 0
	dK = l0
	dL = mz
	dM = fo
	dN = fp
	dO = mz
	dP = fq
	goto x
Y:
	bh = l0
	bi = 3847
	goto d
Z:
	F = 0
	aP = l0
	aQ = F
	aR = e
	aS = F
	aT = fm
	aU = F
	aV = F
	aW = F
	aX = F
	aY = F
	aZ = F
	a0 = fn
	a1 = F
	a2 = F
	goto j
l:
	mf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mf {
		goto aF
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = mg
	if mg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aF:
	if cl == 0 {
		goto y
	}
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[239])))
	mh = Fn785(m, b+44, tg)
	a = m.M
	if mh != 0 {
		goto cl
	}
	bT = l0
	bU = J
	bV = aA
	bW = 3850
	goto e
aG:
	cl = 1
	goto l
cm:
	me = mc + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = me
	q = 0
	if me != 0 {
		bG = l0
		bH = q
		bI = dE
		bJ = q
		bK = dG
		bL = q
		bM = q
		bN = q
		bO = q
		bP = q
		bQ = dI
		bR = dJ
		bS = dH
		goto k
	}
	mM = l0
	mN = q
	mO = dE
	mP = dF
	mQ = q
	mR = dG
	mS = q
	mT = q
	mU = q
	mV = dH
	mW = q
	mX = q
	mY = dI
	mZ = dJ
	goto aD
aa:
	md = 0
	bG = l0
	bH = e6
	bI = e7
	bJ = e8
	bK = e9
	bL = md
	bM = fa
	bN = md
	bO = fb
	bP = fc
	bQ = fd
	bR = fe
	bS = ff
	goto k
aH:
	mc = *(*int32)(unsafe.Add(a, uint32(dF)))
	if mc <= 1073741823 {
		goto cm
	}
	ck = 0
	e6 = ck
	e7 = dE
	e8 = ck
	e9 = dG
	fa = ck
	fb = ck
	fc = ck
	fd = dI
	fe = dJ
	ff = dH
	goto aa
ab:
	bh = l0
	bi = 3859
	goto d
b:
	qT = m.G31
	if h == qT {
		goto aI
	}
	qU = m.G30
	if h == qU {
		goto aI
	}
	qV = m.G5
	if h != qV {
		goto cn
	}
aI:
	qW = m.G31
	jf = base.B2i32(h == qW)
co:
	if jf != 0 {
		c = h
		goto z
	}
	qX = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[240])))
	qY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(qY)+72))
	if jh == 0 {
		goto cp
	}
	qZ = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, h, jg)
	a = m.M
	aC = qZ
cq:
	if aC == 0 {
		goto aJ
	}
	ji = 0
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[241])))
	jj = Fn403(m, aC, q2)
	a = m.M
	if jj < ji {
		ma = aC
		mb = ji
		goto aK
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jk {
		goto aL
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jl
	if jl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aL:
	if jj == 0 {
		c = h
		goto z
	}
	jm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q3 = m.G9
	q4 = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[242])))
	if jm == q3 {
		goto cr
	}
	q5 = m.G28
	if jm != q5 {
		goto cs
	}
cr:
	q6 = Fn784(m, e, jn)
	a = m.M
	af = q6
ct:
	if af == 0 {
		goto aJ
	}
	q8 = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[243])))
	if af != jo {
		goto cu
	}
	jr = 0
cv:
	js = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < js {
		goto aM
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jt
	if jt != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aM:
	if jr != 0 {
		c = h
		goto z
	}
	ju = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ju {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ju + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	jv = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q9
	jw = 0
	ra = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[244])))
	jx = m.Env.PyObject_VectorcallMethod(m, ra, b+16, int32(-2147483645), jw)
	a = m.M
	Fn369(m, h)
	a = m.M
	if jx != 0 {
		goto cx
	}
	y = h
	z = d
	A = jw
	B = f
	C = 3874
	goto a
ac:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = eJ
	goto b
m:
	y = g
	z = d
	A = 0
	B = f
	C = ce
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	do = m.Env.PyObject_VectorcallMethod(m, qS, b+16, int32(-2147483645), int32(0))
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i7 {
		goto aN
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i8
	if i8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	i9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < i9 {
		goto aO
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ja
	if ja != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aO:
	if do != 0 {
		goto cy
	}
	ce = 3866
	goto m
A:
	dK = g
	dL = d
	dM = dl
	dN = dm
	dO = f
	dP = dn
	goto x
aP:
	im = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < im {
		goto aQ
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = in
	if in != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aQ:
	if il != 0 {
		goto cz
	}
	io = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < io {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = io + 1
cA:
	ip = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qm = m.G36
	qn = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[246])))
	if ip != qm {
		goto cB
	}
	eI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eI&1 == 0 {
		goto cC
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iq {
		bv = bs
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = iq + 1
	bv = bs
	goto ad
aR:
	ij = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ij {
		goto aS
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = ik
	if ik != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
aS:
	if eD == 0 {
		goto cD
	}
	dE = eC
	dF = eD
	dG = eE
	dH = eH
	dI = eF
	dJ = eG
	goto aH
B:
	p6 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[247])))
	p7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(p7)+72))
	if ia == 0 {
		goto cE
	}
	p8 = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, t, h9)
	a = m.M
	f = p8
cF:
	if f != 0 {
		goto cG
	}
	bh = g
	bi = 3862
	goto d
ae:
	hP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hP {
		goto aT
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hQ
	if hQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aT:
	p4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	p5 = m.G43
	if p4 == p5 {
		goto cH
	}
	br = 0
	ca = r
	hV = b + 16 | 4
	hW = -2147483645
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br
	dh = Fn400(m, ca, hV, hW)
	a = m.M
	if br == 0 {
		goto af
	}
	hX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hX {
		goto af
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hY
	if hY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
af:
	hZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hZ {
		goto aU
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = h0
	if h0 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aU:
	h1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < h1 {
		goto aV
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = h2
	if h2 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aV:
	h3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < h3 {
		goto aW
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = h4
	if h4 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aW:
	h5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < h5 {
		goto aX
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h6
	if h6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aX:
	if dh == 0 {
		goto ab
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h7 {
		g = dh
		goto B
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h8
	if h8 != 0 {
		g = dh
		goto B
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	g = dh
	goto B
n:
	if bp == 0 {
		eC = e
		eD = dg
		di = L
		eE = r
		eF = ey
		eG = aa
		eH = p
		goto aR
	}
	bq = bp
	goto ae
cJ:
	hN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if hA != 0 {
		goto cK
	}
	hO = hN
cL:
	p3 = m.Env.PyLong_FromLong(m, hO+2)
	a = m.M
	bp = p3
	goto n
aY:
	eC = hH
	eD = hI
	di = hJ
	eE = hK
	eF = hL
	eG = hM
	eH = 0
	goto aR
aZ:
	hH = hC
	hI = hD
	hJ = hE
	hK = hF
	hL = hG
	hM = 0
	goto aY
a0:
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gc {
		goto a1
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gd
	if gd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a1:
	if gb == 0 {
		goto cM
	}
	ge = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[235])))
	en = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[248])))
	on = *(*int32)(unsafe.Add(a, uint32(en)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, om, en, on)
	a = m.M
	if b1 == 0 {
		goto cN
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gf {
		D = b1
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = gf + 1
	D = b1
a2:
	or = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[249])))
	os = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if gj == 0 {
		goto cO
	}
	ot = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, l0, gi)
	a = m.M
	bl = ot
cP:
	if bl != 0 {
		goto cQ
	}
	fm = D
	fn = 3847
	goto Z
ca:
	ga = 0
	hC = ga
	hD = ay
	hE = bk
	hF = ga
	hG = 3843
	goto aZ
cc:
	oe = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[250])))
	of = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if f7 == 0 {
		goto cR
	}
	og = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, l0, f6)
	a = m.M
	u = og
cS:
	if u != 0 {
		goto cT
	}
	bh = l0
	bi = 3846
	goto d
cR:
	oh = m.Env.PyObject_GetAttr(m, l0, f6)
	a = m.M
	u = oh
	goto cS
cT:
	oi = m.G31
	if u == oi {
		goto a3
	}
	oj = m.G30
	if u == oj {
		goto a3
	}
	ok = m.G5
	if u != ok {
		goto cU
	}
a3:
	ol = m.G31
	gb = base.B2i32(u == ol)
	goto a0
cU:
	f8 = 0
	f9 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if f8 <= f9 {
		gb = f9
		goto a0
	}
	fo = u
	fp = f8
	fq = 3846
	goto X
cM:
	gO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oV = m.G9
	oW = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[242])))
	if gO == oV {
		goto cV
	}
	oX = m.G28
	if gO != oX {
		goto cW
	}
cV:
	oY = Fn784(m, e, gP)
	a = m.M
	bn = oY
cX:
	if bn != 0 {
		goto cY
	}
	bh = l0
	bi = 3854
	goto d
cN:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto cZ
	}
	oo = m.G11
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_GivenExceptionMatches(m, gg, op)
	a = m.M
	if oq == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	gh = Fn411(m, en)
	a = m.M
	if gh == 0 {
		goto Y
	}
	D = gh
	goto a2
cO:
	ou = m.Env.PyObject_GetAttr(m, l0, gi)
	a = m.M
	bl = ou
	goto cP
cQ:
	ov = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ow = m.G43
	if ov == ow {
		goto c0
	}
	bm = 0
	gp = b + 20
	b2 = D
	gq = -2147483646
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bm
	J = Fn400(m, b2, gp, gq)
	a = m.M
	if bm == 0 {
		goto ag
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gr {
		goto ag
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gs
	if gs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ag:
	gt = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gt {
		goto a4
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gu
	if gu != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a4:
	gv = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gv {
		goto a5
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gw
	if gw != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
a5:
	if J == 0 {
		goto Y
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gx {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gx + 1
c2:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	v = m.Env.PyObject_VectorcallMethod(m, oy, b+16, int32(-2147483647), aA)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gy {
		goto a6
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gz
	if gz != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a6:
	if v != 0 {
		goto c3
	}
	bT = l0
	bU = J
	bV = aA
	bW = 3848
	goto e
c0:
	eo = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < gk {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = gk + 1
c4:
	gl = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < gl {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = gl + 1
c5:
	gm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gm {
		goto a7
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gn
	if gn != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a7:
	bm = ep
	gp = b + 16
	b2 = eo
	gq = 3
	goto c1
c3:
	oz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	oA = m.G17
	if oz != oA {
		goto c6
	}
	gA = *(*int32)(unsafe.Add(a, uint32(v)))
	if gA <= 1073741823 {
		goto c7
	}
	de = v
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = de
	gE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oC = m.G9
	oD = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[242])))
	if gE == oC {
		goto c8
	}
	oE = m.G28
	if gE != oE {
		goto c9
	}
c8:
	oF = Fn784(m, e, gF)
	a = m.M
	k = oF
da:
	if k != 0 {
		goto db
	}
	bT = l0
	bU = J
	bV = aA
	bW = 3849
	goto e
a8:
	if 1073741823 < eq {
		de = dd
		goto ah
	}
	gD = eq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gD
	if gD != 0 {
		de = dd
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	de = dd
	goto ah
c6:
	gC = m.Env.PyObject_Str(m, v)
	a = m.M
	if gC != 0 {
		goto dc
	}
	fo = v
	fp = J
	fq = 3848
	goto X
c7:
	gB = gA + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = gB
	eq = gB
	dd = v
	goto a8
dc:
	oB = *(*int32)(unsafe.Add(a, uint32(v)))
	eq = oB
	dd = gC
	goto a8
c9:
	oG = m.Env.PyObject_GetItem(m, e, gF)
	a = m.M
	k = oG
	goto da
db:
	oH = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[239])))
	if k == gG {
		goto aG
	}
	er = 0
	oI = m.G5
	if k == oI {
		cl = er
		goto l
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	oK = m.G17
	if oJ != oK {
		goto dd
	}
	oL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if oL != 1 {
		cl = er
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	es = b3 & 32
	gH = int32(uint32(b3)>>2) & 7
	if gH == 1 {
		goto de
	}
	if gH != 2 {
		goto df
	}
	if es == 0 {
		goto dg
	}
	if b3&64 != 0 {
		goto dh
	}
	gI = 28
di:
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(k+gI))))
	b4 = oM
C:
	if b4 == 37 {
		goto aG
	}
	cl = er
	goto l
dd:
	gM = 0
	oU = m.Env.PyObject_RichCompare(m, k, gG, int32(2))
	a = m.M
	gN = Fn424(m, oU)
	a = m.M
	if gM <= gN {
		cl = gN
		goto l
	}
	b5 = 0
	e6 = gM
	e7 = e
	e8 = J
	e9 = k
	fa = b5
	fb = b5
	fc = b5
	fd = 3849
	fe = b5
	ff = b5
	goto aa
df:
	if es == 0 {
		goto dj
	}
	if b3&64 != 0 {
		goto dk
	}
	gK = 28
dl:
	gL = k + gK
dm:
	oT = *(*int32)(unsafe.Add(a, uint32(gL)))
	b4 = oT
	goto C
dg:
	oQ = *(*int32)(unsafe.Add(a, uint32(k)+28))
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(oQ))))
	b4 = oR
	goto C
de:
	if es == 0 {
		goto dn
	}
	if b3&64 != 0 {
		goto do
	}
	gJ = 28
dp:
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(k+gJ))))
	b4 = oN
	goto C
dh:
	gI = 20
	goto di
dn:
	oO = *(*int32)(unsafe.Add(a, uint32(k)+28))
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(oO))))
	b4 = oP
	goto C
do:
	gJ = 20
	goto dp
dj:
	oS = *(*int32)(unsafe.Add(a, uint32(k)+28))
	gL = oS
	goto dm
dk:
	gK = 20
	goto dl
cW:
	oZ = m.Env.PyObject_GetItem(m, e, gP)
	a = m.M
	bn = oZ
	goto cX
cY:
	gQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gQ {
		goto a9
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gR
	if gR != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a9:
	o0 = m.G5
	if bn != o0 {
		goto D
	}
	s = m.Env.PyList_New(m, int32(2))
	a = m.M
	if s != 0 {
		goto dq
	}
	bh = l0
	bi = 3855
	goto d
D:
	hc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pj = m.G9
	pk = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[242])))
	if hc == pj {
		goto dr
	}
	pl = m.G28
	if hc != pl {
		goto ds
	}
dr:
	pm = Fn784(m, e, hd)
	a = m.M
	l = pm
dt:
	if l != 0 {
		goto du
	}
	bh = l0
	bi = 3858
	goto d
dq:
	o1 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[252])))
	gS = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < gS {
		gT = et
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = gS + 1
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[252])))
	gT = o3
dv:
	gU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gT
	o4 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[253])))
	gV = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < gV {
		gW = eu
		gX = gU
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = gV + 1
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[253])))
	o7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gW = o6
	gX = o7
dw:
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = gW
	o8 = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[254])))
	o9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(o9)+72))
	if gZ == 0 {
		goto dx
	}
	pa = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, t, gY)
	a = m.M
	K = pa
dy:
	if K != 0 {
		goto dz
	}
	fm = s
	fn = 3855
	goto Z
dx:
	pb = m.Env.PyObject_GetAttr(m, t, gY)
	a = m.M
	K = pb
	goto dy
dz:
	g0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+52))
	g2 = *(*int32)(unsafe.Add(a, uint32(g0)+56))
	if g2 == 0 {
		goto ba
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	if g3 == 0 {
		goto ba
	}
	pc = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, s, K)
	a = m.M
	Z = pc
bb:
	if Z != 0 {
		goto dA
	}
	g4 = 0
	dE = e
	dF = K
	dG = s
	dH = g4
	dI = 3855
	dJ = g4
	goto aH
ba:
	if g1 == 0 {
		goto dB
	}
	pd = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	if pd != 0 {
		pe = Fn536(m, s, K)
		a = m.M
		Z = pe
		goto bb
	}
dB:
	pf = Fn537(m, s, K)
	a = m.M
	Z = pf
	goto bb
dA:
	g5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g5 {
		goto bc
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g6
	if g6 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bc:
	g7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g7 {
		goto bd
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g8
	if g8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bd:
	g9 = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[242])))
	pi = m.Env.PyObject_SetItem(m, e, ph, Z)
	a = m.M
	if !(g9 <= pi) {
		df = 0
		mB = l0
		mC = df
		mD = Z
		mE = g9
		mF = df
		mG = df
		mH = df
		mI = 3855
		goto aE
	}
	ha = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ha {
		goto D
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hb
	if hb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto D
ds:
	pn = m.Env.PyObject_GetItem(m, e, hd)
	a = m.M
	l = pn
	goto dt
du:
	po = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[239])))
	if l == he {
		goto be
	}
	ev = 0
	pp = m.G5
	if l == pp {
		b8 = ev
		goto E
	}
	pq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pr = m.G17
	if pq != pr {
		goto dC
	}
	ps = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ps != 1 {
		b8 = ev
		goto E
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ew = b6 & 32
	hf = int32(uint32(b6)>>2) & 7
	if hf == 1 {
		goto dD
	}
	if hf != 2 {
		goto dE
	}
	if ew == 0 {
		goto dF
	}
	if b6&64 != 0 {
		goto dG
	}
	hg = 28
dH:
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(l+hg))))
	b7 = pt
F:
	if b7 == 37 {
		goto be
	}
	b8 = ev
E:
	hm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hm {
		goto bf
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hn
	if hn != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bf:
	if b8 != 0 {
		goto dI
	}
	g = l0
	goto B
be:
	b8 = 1
	goto E
dC:
	hk = 0
	pB = m.Env.PyObject_RichCompare(m, l, he, int32(2))
	a = m.M
	hl = Fn424(m, pB)
	a = m.M
	if hk <= hl {
		b8 = hl
		goto E
	}
	fo = l
	fp = hk
	fq = 3858
	goto X
dE:
	if ew == 0 {
		goto dJ
	}
	if b6&64 != 0 {
		goto dK
	}
	hi = 28
dL:
	hj = l + hi
dM:
	pA = *(*int32)(unsafe.Add(a, uint32(hj)))
	b7 = pA
	goto F
dF:
	px = *(*int32)(unsafe.Add(a, uint32(l)+28))
	py = int32(*(*uint16)(unsafe.Add(a, uint32(px))))
	b7 = py
	goto F
dD:
	if ew == 0 {
		goto dN
	}
	if b6&64 != 0 {
		goto dO
	}
	hh = 28
dP:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(l+hh))))
	b7 = pu
	goto F
dG:
	hg = 20
	goto dH
dN:
	pv = *(*int32)(unsafe.Add(a, uint32(l)+28))
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(pv))))
	b7 = pw
	goto F
dO:
	hh = 20
	goto dP
dJ:
	pz = *(*int32)(unsafe.Add(a, uint32(l)+28))
	hj = pz
	goto dM
dK:
	hi = 20
	goto dL
dI:
	ho = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[235])))
	ex = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[255])))
	pD = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	b9 = m.Env.X_PyDict_GetItem_KnownHash(m, pC, ex, pD)
	a = m.M
	if b9 == 0 {
		goto dQ
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hp {
		r = b9
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hp + 1
	r = b9
bg:
	pH = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[249])))
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(pI)+72))
	if ht == 0 {
		goto dR
	}
	pJ = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, l0, hs)
	a = m.M
	L = pJ
dS:
	if L != 0 {
		goto dT
	}
	fm = r
	fn = 3859
	goto Z
dQ:
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto dU
	}
	pE = m.G11
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = m.Env.PyErr_GivenExceptionMatches(m, hq, pF)
	a = m.M
	if pG == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	hr = Fn411(m, ex)
	a = m.M
	if hr == 0 {
		goto ab
	}
	r = hr
	goto bg
dR:
	pK = m.Env.PyObject_GetAttr(m, l0, hs)
	a = m.M
	L = pK
	goto dS
dT:
	pL = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[256])))
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(pM)+72))
	if hv == 0 {
		goto dV
	}
	pN = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, l0, hu)
	a = m.M
	aa = pN
dW:
	ey = 3859
	dg = 0
	if aa == dg {
		hC = e
		hD = dg
		hE = L
		hF = r
		hG = ey
		goto aZ
	}
	pP = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[240])))
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(pQ)+72))
	if hx == 0 {
		goto dX
	}
	pR = m.T0[hx].(func(*base.Module, int32, int32) int32)(m, l0, hw)
	a = m.M
	p = pR
dY:
	if p == 0 {
		hH = e
		hI = dg
		hJ = L
		hK = r
		hL = ey
		hM = aa
		goto aY
	}
	hy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pT = m.G36
	pU = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[257])))
	if hy != pT {
		goto dZ
	}
	ez = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ez&1 == 0 {
		goto d0
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hz {
		bq = bo
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = hz + 1
	bq = bo
	goto ae
dV:
	pO = m.Env.PyObject_GetAttr(m, l0, hu)
	a = m.M
	aa = pO
	goto dW
dX:
	pS = m.Env.PyObject_GetAttr(m, l0, hw)
	a = m.M
	p = pS
	goto dY
dZ:
	p0 = m.G35
	if hy != p0 {
		goto d1
	}
	tv = *(*float64)(unsafe.Add(a, uint32(p)+8))
	p1 = m.Env.PyFloat_FromDouble(m, base.F64_add(tv, float64(2)))
	a = m.M
	bp = p1
	goto n
d0:
	hA = ez & 2
	hB = int32(uint32(ez) >> 3)
	if hB == 1 {
		goto cJ
	}
	if hB != 2 {
		goto d2
	}
	tp = int64(*(*uint32)(unsafe.Add(a, uint32(p)+16)))
	tq = int64(*(*uint32)(unsafe.Add(a, uint32(p)+12)))
	nL = tp<<30 | tq
	if hA != 0 {
		goto d3
	}
	nM = nL
d4:
	pV = m.Env.PyLong_FromLongLong(m, nM+2)
	a = m.M
	bp = pV
	goto n
d2:
	pW = m.G36
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+48))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = m.T0[pY].(func(*base.Module, int32, int32) int32)(m, p, bo)
	a = m.M
	bp = pZ
	goto n
d3:
	nM = 0 - nL
	goto d4
d1:
	p2 = m.Env.PyNumber_Add(m, p, bo)
	a = m.M
	bp = p2
	goto n
cK:
	hO = 0 - hN
	goto cL
cH:
	eA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < hR {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = hR + 1
d5:
	hS = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < hS {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = hS + 1
d6:
	hT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hT {
		goto bh
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hU
	if hU != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bh:
	br = eB
	ca = eA
	hV = b + 16
	hW = 4
	goto cI
cE:
	p9 = m.Env.PyObject_GetAttr(m, t, h9)
	a = m.M
	f = p9
	goto cF
cG:
	ib = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qa = m.G9
	qb = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[258])))
	if ib == qa {
		goto d7
	}
	qc = m.G28
	if ib != qc {
		goto d8
	}
d7:
	qd = Fn784(m, e, ic)
	a = m.M
	d = qd
d9:
	if d != 0 {
		goto ea
	}
	bT = g
	bU = 0
	bV = f
	bW = 3863
	goto e
d8:
	qe = m.Env.PyObject_GetItem(m, e, ic)
	a = m.M
	d = qe
	goto d9
ea:
	qf = m.G5
	if d == qf {
		h = g
		goto b
	}
	id = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qg = m.G9
	qh = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[242])))
	if id == qg {
		goto eb
	}
	qi = m.G28
	if id != qi {
		goto ec
	}
eb:
	qj = Fn784(m, e, ie)
	a = m.M
	ab = qj
ed:
	if ab != 0 {
		goto ee
	}
	y = g
	z = d
	A = 0
	B = f
	C = 3865
	goto a
ec:
	qk = m.Env.PyObject_GetItem(m, e, ie)
	a = m.M
	ab = qk
	goto ed
ee:
	ql = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[259])))
	if ab == ig {
		il = 0
		goto aP
	}
	ih = 0
	ii = m.Env.PyUnicode_Contains(m, ig, ab)
	a = m.M
	if !(ii < ih) {
		il = base.B2i32(ii != 1)
		goto aP
	}
	dl = ab
	dm = ih
	dn = 3865
	goto A
cD:
	cb = 0
	e6 = cb
	e7 = eC
	e8 = cb
	e9 = eE
	fa = cb
	fb = cb
	fc = cb
	fd = eF
	fe = eG
	ff = eH
	goto aa
o:
	if bu != 0 {
		bv = bu
		goto ad
	}
	ae = 0
	aP = g
	aQ = d
	aR = e
	aS = ae
	aT = g
	aU = ae
	aV = f
	aW = ae
	aX = ae
	aY = ae
	aZ = ae
	a0 = 3866
	a1 = ae
	a2 = ae
	goto j
ef:
	dl = ac
	dm = iw
	dn = 3867
	goto A
eg:
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ir != 0 {
		goto eh
	}
	i6 = i5
ei:
	qQ = m.Env.PyLong_FromLong(m, i6+1)
	a = m.M
	bu = qQ
	goto o
cz:
	it = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qw = m.G9
	qx = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[242])))
	if it == qw {
		goto ej
	}
	qy = m.G28
	if it != qy {
		goto ek
	}
ej:
	qz = Fn784(m, e, iu)
	a = m.M
	ac = qz
el:
	if ac != 0 {
		goto em
	}
	ce = 3867
	goto m
cB:
	qt = m.G35
	if ip != qt {
		goto en
	}
	tw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	qu = m.Env.PyFloat_FromDouble(m, base.F64_add(tw, float64(1)))
	a = m.M
	bu = qu
	goto o
cC:
	ir = eI & 2
	is = int32(uint32(eI) >> 3)
	if is == 1 {
		goto eg
	}
	if is != 2 {
		goto eo
	}
	tr = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	ts = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	nN = tr<<30 | ts
	if ir != 0 {
		goto ep
	}
	nO = nN
eq:
	qo = m.Env.PyLong_FromLongLong(m, nO+1)
	a = m.M
	bu = qo
	goto o
eo:
	qp = m.G36
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+48))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	qs = m.T0[qr].(func(*base.Module, int32, int32) int32)(m, d, bs)
	a = m.M
	bu = qs
	goto o
ep:
	nO = 0 - nN
	goto eq
en:
	qv = m.Env.PyNumber_Add(m, d, bs)
	a = m.M
	bu = qv
	goto o
ek:
	qA = m.Env.PyObject_GetItem(m, e, iu)
	a = m.M
	ac = qA
	goto el
em:
	qB = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[243])))
	if ac != iv {
		goto er
	}
	iy = 0
es:
	iz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iz {
		goto bi
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iA
	if iA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bi:
	if iy != 0 {
		goto et
	}
	iB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iB {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iB + 1
eu:
	cc = m.Env.PyNumber_Negative(m, d)
	a = m.M
	if cc != 0 {
		goto ev
	}
	cd = 0
	a5 = g
	a6 = d
	a7 = e
	a8 = cd
	a9 = cd
	ba = f
	bb = g
	bc = cd
	bd = cd
	be = cd
	bf = 3868
	goto i
er:
	iw = 0
	ix = m.Env.PyUnicode_Contains(m, iv, ac)
	a = m.M
	if ix < iw {
		goto ef
	}
	iy = base.B2i32(ix != 1)
	goto es
et:
	iH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qE = m.G9
	qF = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[242])))
	if iH == qE {
		goto ew
	}
	qG = m.G28
	if iH != qG {
		goto ex
	}
ew:
	qH = Fn784(m, e, iI)
	a = m.M
	ad = qH
ey:
	iJ = 3869
	if ad == 0 {
		ce = iJ
		goto m
	}
	qJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[260])))
	if ad != iK {
		goto ez
	}
	iN = 0
eA:
	iO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iO {
		goto bj
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iP
	if iP != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bj:
	if iN == 0 {
		goto eB
	}
	h = g
	goto b
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc
	iC = 0
	dj = m.Env.PyObject_VectorcallMethod(m, qD, b+16, int32(-2147483645), iC)
	a = m.M
	Fn369(m, g)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iD {
		goto bk
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iE
	if iE != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bk:
	if dj == 0 {
		y = g
		z = d
		A = iC
		B = f
		C = 3868
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iF {
		h = dj
		goto b
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iG
	if iG == 0 {
		eJ = dj
		goto ac
	}
	h = dj
	goto b
ex:
	qI = m.Env.PyObject_GetItem(m, e, iI)
	a = m.M
	ad = qI
	goto ey
eC:
	iZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iZ {
		goto bl
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = i0
	if i0 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bl:
	if iW != 0 {
		goto eD
	}
	h = g
	goto b
bm:
	dl = iX
	dm = iY
	dn = 3869
	goto A
ez:
	iL = 0
	iM = m.Env.PyUnicode_Contains(m, iK, ad)
	a = m.M
	if iM < iL {
		iX = ad
		iY = iL
		goto bm
	}
	iN = base.B2i32(iM != 1)
	goto eA
eB:
	qK = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[256])))
	qL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(qL)+72))
	if iR == 0 {
		goto eE
	}
	qM = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, g, iQ)
	a = m.M
	aB = qM
eF:
	if aB == 0 {
		ce = iJ
		goto m
	}
	iS = m.Env.PyObject_Size(m, aB)
	a = m.M
	if iS != -1 {
		goto eG
	}
	dl = aB
	dm = 0
	dn = 3869
	goto A
eE:
	qN = m.Env.PyObject_GetAttr(m, g, iQ)
	a = m.M
	aB = qN
	goto eF
eG:
	iT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iT {
		goto bn
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iU
	if iU != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bn:
	bt = m.Env.PyLong_FromSsize_t(m, iS)
	a = m.M
	if bt == 0 {
		ce = 3869
		goto m
	}
	iV = 0
	iW = Fn677(m, bt, d)
	a = m.M
	if iV <= iW {
		goto eC
	}
	iX = bt
	iY = iV
	goto bm
eD:
	i1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i1 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i1 + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	i2 = 0
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[245])))
	dk = m.Env.PyObject_VectorcallMethod(m, qP, b+16, int32(-2147483645), i2)
	a = m.M
	Fn369(m, g)
	a = m.M
	if dk == 0 {
		y = g
		z = d
		A = i2
		B = f
		C = 3870
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i3 {
		h = dk
		goto b
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i4
	if i4 != 0 {
		h = dk
		goto b
	}
	eJ = dk
	goto ac
eh:
	i6 = 0 - i5
	goto ei
cy:
	jb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jb {
		h = do
		goto b
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jc
	if jc == 0 {
		eJ = do
		goto ac
	}
	h = do
	goto b
cn:
	jd = 0
	je = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if jd <= je {
		jf = je
		goto co
	}
	y = h
	z = d
	A = jd
	B = f
	C = 3873
	goto a
aJ:
	y = h
	z = d
	A = 0
	B = f
	C = 3873
	goto a
aK:
	dK = h
	dL = d
	dM = ma
	dN = mb
	dO = f
	dP = 3873
	goto x
z:
	rb = m.G5
	rc = m.G30
	rd = m.G31
	jA = base.B2i32(c == rd) | (base.B2i32(c == rc) | base.B2i32(c == rb))
	if jA != 1 {
		goto eI
	}
	re = m.G31
	jD = base.B2i32(c == re)
eJ:
	if jD != 0 {
		goto ai
	}
	jE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	rf = m.G9
	rg = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[261])))
	if jE == rf {
		goto eK
	}
	rh = m.G28
	if jE != rh {
		goto eL
	}
eK:
	ri = Fn784(m, e, jF)
	a = m.M
	w = ri
eM:
	if w == 0 {
		goto bo
	}
	rk = m.G31
	if w == rk {
		goto bp
	}
	rl = m.G30
	if w == rl {
		goto bp
	}
	rm = m.G5
	if w != rm {
		goto eN
	}
bp:
	rn = m.G31
	jI = base.B2i32(w == rn)
eO:
	jJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jJ {
		goto bq
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jK
	if jK != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bq:
	if jI == 0 {
		goto ai
	}
	ro = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[249])))
	rp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(rp)+72))
	if jM == 0 {
		goto eP
	}
	rq = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, c, jL)
	a = m.M
	x = rq
eQ:
	if x == 0 {
		goto bo
	}
	rs = m.G31
	if x == rs {
		goto br
	}
	rt = m.G30
	if x == rt {
		goto br
	}
	ru = m.G5
	if x != ru {
		goto eR
	}
br:
	rv = m.G31
	jP = base.B2i32(x == rv)
eS:
	jQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jQ {
		goto bs
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jR
	if jR != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bs:
	if jP == 0 {
		goto ai
	}
	rw = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[241])))
	jS = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < jS {
		j = eK
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = jS + 1
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[241])))
	j = ry
bt:
	rD = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[240])))
	rE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jW = *(*int32)(unsafe.Add(a, uint32(rE)+72))
	if jW == 0 {
		goto eT
	}
	rF = m.T0[jW].(func(*base.Module, int32, int32) int32)(m, c, jV)
	a = m.M
	ag = rF
eU:
	if ag != 0 {
		goto eV
	}
	na = c
	nb = d
	nc = 0
	nd = f
	ne = 3881
	nf = j
	goto aC
cp:
	q0 = m.Env.PyObject_GetAttr(m, h, jg)
	a = m.M
	aC = q0
	goto cq
cs:
	q7 = m.Env.PyObject_GetItem(m, e, jn)
	a = m.M
	af = q7
	goto ct
cu:
	jp = 0
	jq = m.Env.PyUnicode_Contains(m, jo, af)
	a = m.M
	if jq < jp {
		ma = af
		mb = jp
		goto aK
	}
	jr = base.B2i32(jq != 1)
	goto cv
cx:
	jy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jy {
		goto bu
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jz
	if jz != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bu:
	c = jx
	goto z
eI:
	jB = 0
	jC = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if jB <= jC {
		jD = jC
		goto eJ
	}
	y = c
	z = d
	A = jB
	B = f
	C = 3875
	goto a
bo:
	y = c
	z = d
	A = 0
	B = f
	C = 3875
	goto a
bv:
	dK = c
	dL = d
	dM = l8
	dN = l9
	dO = f
	dP = 3875
	goto x
ai:
	rz = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[249])))
	rA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(rA)+72))
	if jU == 0 {
		goto eW
	}
	rB = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, c, jT)
	a = m.M
	eL = rB
eX:
	if eL != 0 {
		j = eL
		goto bt
	}
	y = c
	z = d
	A = 0
	B = f
	C = 3878
	goto a
eL:
	rj = m.Env.PyObject_GetItem(m, e, jF)
	a = m.M
	w = rj
	goto eM
eN:
	jG = 0
	jH = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if jH < jG {
		l8 = w
		l9 = jG
		goto bv
	}
	jI = jH
	goto eO
eP:
	rr = m.Env.PyObject_GetAttr(m, c, jL)
	a = m.M
	x = rr
	goto eQ
eR:
	jN = 0
	jO = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if jO < jN {
		l8 = x
		l9 = jN
		goto bv
	}
	jP = jO
	goto eS
eW:
	rC = m.Env.PyObject_GetAttr(m, c, jT)
	a = m.M
	eL = rC
	goto eX
eT:
	rG = m.Env.PyObject_GetAttr(m, c, jV)
	a = m.M
	ag = rG
	goto eU
eV:
	rH = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[256])))
	rI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(rI)+72))
	if jY == 0 {
		goto eY
	}
	rJ = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, c, jX)
	a = m.M
	aD = rJ
eZ:
	jZ = 3881
	eM = 0
	if aD == eM {
		goto bw
	}
	j0 = m.Env.PyObject_Size(m, aD)
	a = m.M
	if j0 == -1 {
		l7 = aD
		goto bx
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j1 {
		goto by
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = j2
	if j2 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
by:
	bw = m.Env.PyLong_FromSsize_t(m, j0)
	a = m.M
	if bw == 0 {
		goto bw
	}
	i = Fn627(m, ag, bw)
	a = m.M
	if i == 0 {
		l7 = bw
		goto bx
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < j3 {
		goto bz
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = j4
	if j4 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bz:
	j5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < j5 {
		goto bA
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = j6
	if j6 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bA:
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	rL = m.G9
	rM = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[242])))
	if j7 == rL {
		goto e0
	}
	rN = m.G28
	if j7 != rN {
		goto e1
	}
e0:
	rO = Fn784(m, e, j8)
	a = m.M
	ah = rO
e2:
	if ah != 0 {
		goto e3
	}
	R = c
	S = d
	T = 0
	U = f
	V = 3882
	W = i
	X = j
	goto c
eY:
	rK = m.Env.PyObject_GetAttr(m, c, jX)
	a = m.M
	aD = rK
	goto eZ
bw:
	dD = 0
	an = c
	ao = d
	ap = ag
	aq = dD
	ar = dD
	as = dD
	at = f
	au = eM
	av = dD
	aw = j
	ax = jZ
	goto f
bx:
	e5 = 0
	an = c
	ao = d
	ap = ag
	aq = e5
	ar = l7
	as = e5
	at = f
	au = eM
	av = e5
	aw = j
	ax = jZ
	goto f
e1:
	rP = m.Env.PyObject_GetItem(m, e, j8)
	a = m.M
	ah = rP
	goto e2
e3:
	rQ = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[259])))
	if ah != j9 {
		goto e4
	}
	kc = 0
e5:
	kd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kd {
		goto bB
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ke
	if ke != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bB:
	if kc != 0 {
		goto e6
	}
	if jA == 0 {
		goto e7
	}
	rR = m.G31
	kJ = base.B2i32(c == rR)
e8:
	sd = m.G5
	se = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[246])))
	if d == sd {
		goto e9
	}
	if kJ == 0 {
		goto fa
	}
e9:
	kK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if kK < 1073741824 {
		kP = kK
		kQ = ak
		goto bC
	}
	al = ak
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	n = al
fb:
	eR = 0
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[241])))
	kU = Fn401(m, n, su)
	a = m.M
	if eR <= kU {
		goto fc
	}
	l5 = 3896
fd:
	l6 = 0
	dz = eR
	dA = l5
	dB = l6
	dC = l6
aj:
	dT = c
	dU = d
	dV = dz
	dW = 0
	dX = n
	dY = f
	dZ = dA
	d0 = dB
	d1 = dC
	d2 = i
	d3 = j
	goto u
p:
	if bx != 0 {
		al = bx
		goto g
	}
	R = c
	S = d
	T = 0
	U = f
	V = 3884
	W = i
	X = j
	goto c
fe:
	kS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if kN != 0 {
		goto ff
	}
	kT = 0 - kS
fg:
	ss = m.Env.PyLong_FromLong(m, kT+1)
	a = m.M
	bx = ss
	goto p
bD:
	kR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = kR + 85160
	sp = m.G27
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_Format(m, sq, kR+11197, b)
	a = m.M
	R = c
	S = d
	T = 0
	U = f
	V = 3896
	W = i
	X = j
	goto c
bC:
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kP + 1
	so = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eQ
	if eQ != 0 {
		n = eQ
		goto fb
	}
	goto bD
fh:
	sl = m.G35
	if kL != sl {
		goto fi
	}
	tx = *(*float64)(unsafe.Add(a, uint32(d)+8))
	sm = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), tx))
	a = m.M
	bx = sm
	goto p
fj:
	kN = eO & 2
	kO = int32(uint32(eO) >> 3)
	if kO == 1 {
		goto fe
	}
	if kO != 2 {
		goto fk
	}
	tt = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	tu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	nP = tt<<30 | tu
	if kN != 0 {
		goto fl
	}
	nQ = 0 - nP
fm:
	sg = m.Env.PyLong_FromLongLong(m, nQ+1)
	a = m.M
	bx = sg
	goto p
ak:
	*(*int32)(unsafe.Add(a, uint32(ds))) = eP + 1
	al = ds
	goto g
G:
	kI = 0
	a5 = c
	a6 = d
	a7 = e
	a8 = dp
	a9 = kI
	ba = f
	bb = dq
	bc = kI
	bd = i
	be = j
	bf = dr
	goto i
e4:
	ka = 0
	kb = m.Env.PyUnicode_Contains(m, j9, ah)
	a = m.M
	if !(kb < ka) {
		kc = base.B2i32(kb != 1)
		goto e5
	}
	dp = ka
	dq = ah
	dr = 3882
	goto G
e6:
	kh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	rS = m.G9
	rT = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[242])))
	if kh == rS {
		goto fn
	}
	rU = m.G28
	if kh != rU {
		goto fo
	}
fn:
	rV = Fn784(m, e, ki)
	a = m.M
	ai = rV
fp:
	if ai != 0 {
		goto fq
	}
	R = c
	S = d
	T = 0
	U = f
	V = 3887
	W = i
	X = j
	goto c
e7:
	kf = 0
	kg = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if kf <= kg {
		kJ = kg
		goto e8
	}
	R = c
	S = d
	T = kf
	U = f
	V = 3883
	W = i
	X = j
	goto c
fo:
	rW = m.Env.PyObject_GetItem(m, e, ki)
	a = m.M
	ai = rW
	goto fp
fq:
	rX = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[243])))
	if ai != kj {
		goto fr
	}
	km = 0
fs:
	kn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kn {
		goto bE
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ko
	if ko != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bE:
	if km != 0 {
		goto ft
	}
	kp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= kp {
		al = i
		goto g
	}
	eP = kp
	ds = i
	goto ak
fu:
	dp = kt
	dq = aj
	dr = 3889
	goto G
fv:
	dp = kk
	dq = ai
	dr = 3887
	goto G
fr:
	kk = 0
	kl = m.Env.PyUnicode_Contains(m, kj, ai)
	a = m.M
	if kl < kk {
		goto fv
	}
	km = base.B2i32(kl != 1)
	goto fs
ft:
	kq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	rY = m.G9
	rZ = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[242])))
	if kq == rY {
		goto fw
	}
	r0 = m.G28
	if kq != r0 {
		goto fx
	}
fw:
	r1 = Fn784(m, e, kr)
	a = m.M
	aj = r1
fy:
	if aj != 0 {
		goto fz
	}
	R = c
	S = d
	T = 0
	U = f
	V = 3889
	W = i
	X = j
	goto c
fx:
	r2 = m.Env.PyObject_GetItem(m, e, kr)
	a = m.M
	aj = r2
	goto fy
fz:
	r3 = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[260])))
	if aj != ks {
		goto fA
	}
	kv = 0
fB:
	kw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kw {
		goto bF
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kx
	if kx != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bF:
	if kv != 0 {
		goto bD
	}
	r4 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[240])))
	r5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(r5)+72))
	if kz == 0 {
		goto fC
	}
	r6 = m.T0[kz].(func(*base.Module, int32, int32) int32)(m, c, ky)
	a = m.M
	aE = r6
fD:
	if aE != 0 {
		goto fE
	}
	R = c
	S = d
	T = 0
	U = f
	V = 3890
	W = i
	X = j
	goto c
fA:
	kt = 0
	ku = m.Env.PyUnicode_Contains(m, ks, aj)
	a = m.M
	if ku < kt {
		goto fu
	}
	kv = base.B2i32(ku != 1)
	goto fB
fC:
	r7 = m.Env.PyObject_GetAttr(m, c, ky)
	a = m.M
	aE = r7
	goto fD
fE:
	kA = 0
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[241])))
	kB = Fn560(m, aE, r9)
	a = m.M
	if !(kA <= kB) {
		dp = kA
		dq = aE
		dr = 3890
		goto G
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kC {
		goto bG
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kD
	if kD != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bG:
	if kB == 0 {
		goto bH
	}
	kE = 0
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[262])))
	kF = Fn403(m, i, sb)
	a = m.M
	if kE <= kF {
		goto fF
	}
	R = c
	S = d
	T = kE
	U = f
	V = 3890
	W = i
	X = j
	goto c
bH:
	sc = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[246])))
	kH = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < kH {
		al = eN
		goto g
	}
	kP = kH
	kQ = eN
	goto bC
fF:
	if kF == 0 {
		goto bH
	}
	kG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= kG {
		al = i
		goto g
	}
	eP = kG
	ds = i
	goto ak
fa:
	kL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sf = m.G36
	if kL != sf {
		goto fh
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eO&1 == 0 {
		goto fj
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741824 <= kM {
		al = ak
		goto g
	}
	eP = kM
	ds = ak
	goto ak
fk:
	sh = m.G36
	si = *(*int32)(unsafe.Add(a, uint32(sh)+48))
	sj = *(*int32)(unsafe.Add(a, uint32(si)+4))
	sk = m.T0[sj].(func(*base.Module, int32, int32) int32)(m, ak, d)
	a = m.M
	bx = sk
	goto p
fl:
	nQ = nP
	goto fm
fi:
	sn = m.Env.PyNumber_Subtract(m, ak, d)
	a = m.M
	bx = sn
	goto p
ff:
	kT = kS
	goto fg
fc:
	if kU == 0 {
		goto fG
	}
	sv = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[263])))
	kV = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < kV {
		aF = eS
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = kV + 1
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[263])))
	aF = sx
fH:
	by = m.Env.PyNumber_Negative(m, n)
	a = m.M
	if by != 0 {
		goto fI
	}
	dz = eR
	dA = 3898
	dB = 0
	dC = aF
	goto aj
al:
	e4 = 0
	dz = e4
	dA = e3
	dB = e4
	dC = e4
	goto aj
q:
	l4 = 0
	an = c
	ao = d
	ap = ch
	aq = l4
	ar = ci
	as = n
	at = f
	au = l4
	av = i
	aw = j
	ax = cj
	goto f
am:
	an = c
	ao = d
	ap = E
	aq = 0
	ar = e1
	as = n
	at = f
	au = e2
	av = i
	aw = j
	ax = dw
	goto f
h:
	lK = 0
	dy = Fn395(m, i, n, lK)
	a = m.M
	if dy != 0 {
		goto fJ
	}
	dT = c
	dU = d
	dV = 0
	dW = lK
	dX = n
	dY = f
	dZ = 3905
	d0 = N
	d1 = O
	d2 = i
	d3 = j
	goto u
fG:
	sE = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[256])))
	sF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	la = *(*int32)(unsafe.Add(a, uint32(sF)+72))
	if la == 0 {
		goto fK
	}
	sG = m.T0[la].(func(*base.Module, int32, int32) int32)(m, c, k9)
	a = m.M
	aH = sG
fL:
	if aH != 0 {
		goto fM
	}
	l5 = 3899
	goto fd
fI:
	sy = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[263])))
	bz = m.Env.PyNumber_Multiply(m, sz, by)
	a = m.M
	if bz == 0 {
		a5 = c
		a6 = d
		a7 = e
		a8 = 0
		a9 = n
		ba = f
		bb = by
		bc = aF
		bd = i
		be = j
		bf = 3898
		goto i
	}
	kW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kW {
		goto bI
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kX
	if kX != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bI:
	sA = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[256])))
	sB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(sB)+72))
	if kZ == 0 {
		goto fN
	}
	sC = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, c, kY)
	a = m.M
	aG = sC
fO:
	if aG != 0 {
		goto fP
	}
	k0 = 0
	k2 = k0
	k3 = k0
fQ:
	k4 = 0
	aP = c
	aQ = d
	aR = e
	aS = k4
	aT = bz
	aU = n
	aV = f
	aW = k2
	aX = aF
	aY = i
	aZ = j
	a0 = 3898
	a1 = k4
	a2 = k3
	goto j
fN:
	sD = m.Env.PyObject_GetAttr(m, c, kY)
	a = m.M
	aG = sD
	goto fO
fR:
	k5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < k5 {
		goto bJ
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = k6
	if k6 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bJ:
	k7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < k7 {
		N = dt
		O = aF
		goto h
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = k8
	if k8 != 0 {
		N = dt
		O = aF
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	N = dt
	O = aF
	goto h
fP:
	k1 = 0
	dt = Fn592(m, bz, aG, k1)
	a = m.M
	if dt != 0 {
		goto fR
	}
	k2 = aG
	k3 = k1
	goto fQ
fK:
	sH = m.Env.PyObject_GetAttr(m, c, k9)
	a = m.M
	aH = sH
	goto fL
fM:
	lb = m.Env.PyObject_Size(m, aH)
	a = m.M
	if lb == -1 {
		ch = aH
		ci = 0
		cj = 3899
		goto q
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lc {
		goto bK
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ld
	if ld != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bK:
	bA = m.Env.PyLong_FromSsize_t(m, lb)
	a = m.M
	if bA == 0 {
		e3 = 3899
		goto al
	}
	le = 0
	lf = Fn403(m, n, bA)
	a = m.M
	if !(le <= lf) {
		ch = bA
		ci = le
		cj = 3899
		goto q
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < lg {
		goto bL
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = lh
	if lh != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bL:
	sI = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[256])))
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(sJ)+72))
	if lf == 0 {
		goto fS
	}
	if dv == 0 {
		goto fT
	}
	sK = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, c, du)
	a = m.M
	E = sK
fU:
	if E != 0 {
		goto fV
	}
	e3 = 3900
	goto al
fS:
	if dv == 0 {
		goto fW
	}
	sV = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, c, du)
	a = m.M
	aJ = sV
fX:
	if aJ != 0 {
		goto fY
	}
	e3 = 3903
	goto al
fT:
	sL = m.Env.PyObject_GetAttr(m, c, du)
	a = m.M
	E = sL
	goto fU
fV:
	sM = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[256])))
	sN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(sN)+72))
	if lj == 0 {
		goto fZ
	}
	sO = m.T0[lj].(func(*base.Module, int32, int32) int32)(m, c, li)
	a = m.M
	aI = sO
f0:
	dw = 3900
	dx = 0
	if aI == dx {
		ch = E
		ci = dx
		cj = dw
		goto q
	}
	lk = m.Env.PyObject_Size(m, aI)
	a = m.M
	if lk == -1 {
		e1 = dx
		e2 = aI
		goto am
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ll {
		goto bM
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lm
	if lm != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bM:
	bB = m.Env.PyLong_FromSsize_t(m, lk)
	a = m.M
	if bB == 0 {
		ch = E
		ci = dx
		cj = dw
		goto q
	}
	bC = Fn628(m, n, bB, 0)
	a = m.M
	if bC != 0 {
		goto f1
	}
	ln = 0
	an = c
	ao = d
	ap = E
	aq = ln
	ar = ln
	as = n
	at = f
	au = bB
	av = i
	aw = j
	ax = dw
	goto f
fZ:
	sP = m.Env.PyObject_GetAttr(m, c, li)
	a = m.M
	aI = sP
	goto f0
f1:
	lo = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < lo {
		goto bN
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = lp
	if lp != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bN:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[263])))
	bD = m.Env.PyNumber_Multiply(m, sR, bC)
	a = m.M
	if bD == 0 {
		e1 = bC
		e2 = 0
		goto am
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lq {
		goto bO
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = lr
	if lr != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bO:
	eT = 0
	eU = Fn592(m, E, bD, eT)
	a = m.M
	if eU == eT {
		e1 = eT
		e2 = bD
		goto am
	}
	ls = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ls {
		goto bP
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lt
	if lt != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bP:
	lu = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < lu {
		goto bQ
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = lv
	if lv != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bQ:
	sS = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[264])))
	lw = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < lw {
		N = eV
		O = eU
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = lw + 1
	sT = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[264])))
	N = sU
	O = eU
	goto h
fW:
	sW = m.Env.PyObject_GetAttr(m, c, du)
	a = m.M
	aJ = sW
	goto fX
fY:
	aK = 0
	o = Fn629(m, aJ, aK, aK, aK, b+40, aK, aK, aK)
	a = m.M
	if o == 0 {
		a5 = c
		a6 = d
		a7 = e
		a8 = 0
		a9 = n
		ba = f
		bb = aJ
		bc = aK
		bd = i
		be = j
		bf = 3903
		goto i
	}
	lx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lx {
		goto bR
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ly
	if ly != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bR:
	sX = m.G31
	if o == sX {
		goto bS
	}
	sY = m.G30
	if o == sY {
		goto bS
	}
	sZ = m.G5
	if o != sZ {
		goto f2
	}
bS:
	s0 = m.G31
	lB = base.B2i32(o == s0)
f3:
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if lB != 0 {
		goto f4
	}
	if 1073741823 < aL {
		goto bT
	}
	lC = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lC
	if lC != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bT:
	s1 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[263])))
	lD = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < lD {
		am = eW
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = lD + 1
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[263])))
	am = s3
r:
	s4 = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[256])))
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(s5)+72))
	if lF == 0 {
		goto f5
	}
	s6 = m.T0[lF].(func(*base.Module, int32, int32) int32)(m, c, lE)
	a = m.M
	aM = s6
f6:
	if aM != 0 {
		goto f7
	}
	lG = 0
	dz = lG
	dA = 3904
	dB = lG
	dC = am
	goto aj
f2:
	lz = 0
	lA = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if lz <= lA {
		lB = lA
		goto f3
	}
	ch = o
	ci = lz
	cj = 3903
	goto q
f4:
	if 1073741823 < aL {
		am = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aL + 1
	if aL == 1073741823 {
		am = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		am = o
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	am = o
	goto r
f5:
	s7 = m.Env.PyObject_GetAttr(m, c, lE)
	a = m.M
	aM = s7
	goto f6
f7:
	aN = 0
	lH = Fn629(m, aM, aN, aN, b+40, aN, aN, aN, aN)
	a = m.M
	if lH == 0 {
		eX = 0
		aP = c
		aQ = d
		aR = e
		aS = eX
		aT = aM
		aU = n
		aV = f
		aW = aN
		aX = am
		aY = i
		aZ = j
		a0 = 3904
		a1 = eX
		a2 = eX
		goto j
	}
	lI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lI {
		goto bU
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lJ
	if lJ != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bU:
	N = lH
	O = am
	goto h
fJ:
	lL = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[235])))
	eY = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[265])))
	s9 = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, s8, eY, s9)
	a = m.M
	if cf == 0 {
		goto f8
	}
	lM = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lM {
		P = cf
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = lM + 1
	P = cf
bV:
	td = *(*int32)(unsafe.Add(a, uint32(P)+4))
	te = m.G43
	if td == te {
		goto f9
	}
	cg = P
	lT = b + 16 | 4
	bE = 0
	lU = -2147483643
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	lV = Fn400(m, cg, lT, lU)
	a = m.M
	if bE == 0 {
		goto an
	}
	lW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < lW {
		goto an
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = lX
	if lX != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
an:
	lY = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < lY {
		goto bW
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = lZ
	if lZ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bW:
	if lV != 0 {
		d4 = c
		d5 = d
		bX = e
		d6 = 0
		d7 = dy
		d8 = n
		d9 = f
		ea = N
		eb = O
		ec = i
		ed = j
		ee = lV
		goto t
	}
bX:
	dT = c
	dU = d
	dV = 0
	dW = dy
	dX = n
	dY = f
	dZ = 3909
	d0 = N
	d1 = O
	d2 = i
	d3 = j
	goto u
f8:
	lN = m.Env.PyErr_Occurred(m)
	a = m.M
	if lN == 0 {
		goto gb
	}
	ta = m.G11
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_GivenExceptionMatches(m, lN, tb)
	a = m.M
	if tc == 0 {
		goto bX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gb:
	lO = Fn411(m, eY)
	a = m.M
	if lO == 0 {
		goto bX
	}
	P = lO
	goto bV
f9:
	eZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < lP {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = lP + 1
gc:
	lQ = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < lQ {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = lQ + 1
gd:
	lR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lR {
		goto bY
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lS
	if lS != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bY:
	cg = eZ
	lT = b + 16
	bE = e0
	lU = 6
	goto ga
y:
	mk = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[235])))
	fh = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[266])))
	ti = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, th, fh, ti)
	a = m.M
	if cm == 0 {
		goto ge
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ml {
		Q = cm
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ml + 1
	Q = cm
bZ:
	tm = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	tn = m.G43
	if tm == tn {
		goto gf
	}
	ms = b + 16 | 4
	cn = Q
	bF = 0
	mt = -2147483645
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	to = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = to
	mu = Fn400(m, cn, ms, mt)
	a = m.M
	if bF == 0 {
		goto ao
	}
	mv = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < mv {
		goto ao
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = mw
	if mw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ao:
	mx = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < mx {
		goto b0
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = my
	if my != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
b0:
	fk = 0
	if mu == fk {
		fl = fk
		goto ap
	}
	aO = 0
	d4 = l0
	d5 = aO
	bX = e
	d6 = J
	d7 = aO
	d8 = aO
	d9 = fk
	ea = aO
	eb = aO
	ec = aO
	ed = aO
	ee = mu
	goto t
cl:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < mi {
		goto y
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = mj
	if mj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
	goto y
ap:
	bT = l0
	bU = J
	bV = fl
	bW = 3851
	goto e
ge:
	mm = m.Env.PyErr_Occurred(m)
	a = m.M
	if mm == 0 {
		goto gh
	}
	tj = m.G11
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	tl = m.Env.PyErr_GivenExceptionMatches(m, mm, tk)
	a = m.M
	if tl == 0 {
		fl = aA
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gh:
	mn = Fn411(m, fh)
	a = m.M
	if mn == 0 {
		fl = aA
		goto ap
	}
	Q = mn
	goto bZ
gf:
	fi = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	mo = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < mo {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = mo + 1
gi:
	mp = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < mp {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = mp + 1
gj:
	mq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mq {
		goto b1
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mr
	if mr != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b1:
	ms = b + 16
	cn = fi
	bF = fj
	mt = 4
	goto gg
ck:
	mL = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mL
	dQ = 0
	if mL != 0 {
		bG = an
		bH = ao
		bI = e
		bJ = aq
		bK = ar
		bL = as
		bM = at
		bN = au
		bO = av
		bP = aw
		bQ = ax
		bR = dQ
		bS = dQ
		goto k
	}
	mM = an
	mN = ao
	mO = e
	mP = ap
	mQ = aq
	mR = ar
	mS = as
	mT = at
	mU = au
	mV = dQ
	mW = av
	mX = aw
	mY = ax
	mZ = dQ
	goto aD
}
func Fn8734(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn8735(m)
	return a
}
func Fn9984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, mG, b, c, mH, mI, e3, mJ, mK, mL, mM, dm, aP, mN, e4, dn int32
	var e5, do, e6, mO, S, T, U, mP, e7, dp, mQ, e8, mR, mS, dq, dr int32
	var mT, e9, ds, mU, fa, mV, mW, dt, mX, fb, du, mY, fc, mZ, m0, bc int32
	var fd, fe, m1, aQ, ff, dv, by, m2, m3, m4, m5, bd, m6, fg, dw, m7 int32
	var fh, m8, m9, aR, na, nb, bz, fi, fj, fk, fl, fm, fn, cb, fo, fp int32
	var fq, fr, nc, cc, fs, ft, dx, dy, dz, fu, fv, t, A, B, C, fw int32
	var nd, ne, fx, fy, cd, fz, nf, fA, dA, fB, fC, bA, ng, nh, ni, nj int32
	var dB, fD, fE, fF, nk, nl, nm, bB, fG, dC, fH, dD, fI, fJ, bC, bD int32
	var fK, fL, L, ce, fM, fN, nn, dE, cf, dF, fO, no, np, fP, fQ, cg int32
	var ch, fR, nq, fS, dG, nr, fT, ns, nt, aS, fU, dH, nu, nv, fV, fW int32
	var V, W, X, nw, fX, dI, nx, fY, ny, nz, be, fZ, f0, f1, nA, aI int32
	var f2, dJ, bE, nB, nC, nD, nE, bf, nF, f3, dK, nG, f4, nH, nI, aT int32
	var nJ, nK, bF, f5, f6, f7, f8, dL, f9, ga, gb, gc, gd, ge, gf, nL int32
	var ci, gg, gh, dM, dN, dO, gi, gj, u, D, E, F, gk, nM, nN, gl int32
	var gm, cj, gn, nO, gp, ck, gq, gr, bG, nP, nQ, nR, nS, dP, gs, gt int32
	var gu, nT, nU, nV, bH, gv, bI, gw, bJ, bK, gx, gy, cl, N, gz, gA int32
	var nW, dQ, bg, bL, gB, nX, nY, gC, gD, gE, gF, gG, bM, bN, cm, gH int32
	var gI, cn, gJ, gK, gL, gM, nZ, gN, dR, n0, gO, n1, n2, aU, gP, gQ int32
	var n3, n4, gR, gS, Y, Z, aa, n5, gT, dS, n6, gU, n7, n8, bh, gV int32
	var gW, gX, n9, aV, gY, dT, bO, oa, ob, oc, od, bi, oe, gZ, dU, of int32
	var g0, og, oh, bj, oi, oj, bP, g1, g2, g3, g4, dV, g5, g6, g7, g8 int32
	var g9, ha, ok, co, hb, hc, dW, dX, dY, hd, he, v, G, H, I, hf int32
	var ol, om, hg, hh, dZ, hi, on, hj, cp, hk, hl, bQ, oo, op, oq, or int32
	var d0, hm, hn, ho, os, ot, ou, cq, hp, bR, hq, bS, bT, hr, hs, O int32
	var cr, ht, hu, ov, d1, bk, d2, hv, ow, ox, hw, hx, cs, ct, cu, hy int32
	var hz, cv, hA, hB, hC, oy, hD, d3, oz, hE, oA, oB, aW, hF, hG, oC int32
	var oD, hH, hI, p, q, r, oE, oF, oG, hJ, d4, oH, hK, oI, oJ, bl int32
	var hL, hM, hN, oK, cw, oL, oM, aX, hO, oN, hP, d5, oO, hQ, oP, oQ int32
	var aB, hR, d6, oR, hS, oS, hT, oT, oU, aY, hU, hV, oV, oW, oX, cx int32
	var hW, hX, hY, hZ, bm, h0, h1, oY, h2, d7, oZ, h3, o0, o1, P, aZ int32
	var h4, o2, o3, h5, h6, d8, o4, h7, d9, h8, h9, aJ, o5, o6, ia, cy int32
	var o7, ea, ib, eb, ic, ec, id, ed, o8, ie, ig, o9, pa, pb, ih, ii int32
	var ij, pc, ik, ee, pd, il, pe, pf, pg, ph, im, in, bU, pi, io, cz int32
	var pj, pk, as, ip, pl, pm, pn, po, iq, ir, is, it, cA, iu, pp, pq int32
	var pr, iv, bV, iw, ix, w, iy, ps, pt, iz, iA, ef, iB, pu, iC, eg int32
	var iD, iE, bW, pv, pw, px, py, eh, iF, iG, pz, pA, pB, ei, iH, ej int32
	var iI, ek, iJ, bX, iK, iL, iM, iN, iO, at, pC, el, em, en, iP, pD int32
	var pE, iQ, iR, cB, cC, pF, iS, iT, cD, iU, iV, iW, pG, iX, eo, pH int32
	var iY, pI, pJ, J, aK, ep, iZ, pK, i0, bn, pL, pM, i1, eq, bY, a0 int32
	var i2, i3, i4, i5, pN, i6, pO, pP, i7, er, pQ, pR, pS, pT, i8, i9 int32
	var es, cE, ja, jb, jc, jd, je, jf, jg, jh, ji, et, pU, jj, jk, pV int32
	var pW, pX, jl, jm, jn, jo, jp, jq, jr, eu, pY, js, jt, pZ, p0, p1 int32
	var ju, jv, jw, jx, p2, jy, jz, p3, p4, p5, bo, bp, bq, br, jA, jB int32
	var jC, jD, ev, p6, jE, jF, p7, p8, p9, ab, ac, ad, ae, af, f, g int32
	var h, e, i, j, k, l, n, o, cF, jG, jH, jI, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, jJ, jK, au, x, d, s, aL, av, aw, ax int32
	var ay, cQ, jL, jM, jN, jO, jP, cR, jQ, jR, ew, jS, qa, z, qb, a1 int32
	var qc, ag, qd, qe, qf, bZ, ex, ey, jT, jU, ez, eA, jV, eB, qg, eC int32
	var jW, qh, jX, eD, jY, eE, eF, jZ, j0, eG, j1, qi, Q, cS, qj, qk int32
	var j2, j3, j4, bs, cT, cU, ql, qm, cV, j5, j6, j7, j8, j9, ka, kb int32
	var kc, kd, ke, kf, kg, kh, ki, kj, qn, a2, aM, qo, kk, qp, qq, qr int32
	var qs, qt, eH, kl, eI, km, qu, kn, eJ, ko, qv, qw, eK, kp, eL, kq int32
	var kr, qx, ks, eM, qy, kt, qz, qA, y, b0, ku, qB, kv, qC, qD, qE int32
	var qF, kw, qG, qH, kx, qI, ky, kz, kA, kB, a3, kC, kD, qJ, qK, eN int32
	var eO, kE, kF, qL, cW, cX, b1, eP, eQ, a4, kG, kH, kI, kJ, eR, kK int32
	var qM, cY, eS, kL, kM, qN, bt, qO, qP, kN, qQ, kO, qR, qS, ah, kP int32
	var kQ, qT, qU, b2, kR, eT, kS, kT, kU, kV, kW, kX, kY, cZ, kZ, qV int32
	var qW, qX, k0, qY, k1, qZ, k2, q0, q1, aN, a5, bu, c0, k3, q2, q3 int32
	var q4, q5, k4, q6, k5, q7, q8, c1, c2, k6, q9, ra, rb, rc, k7, rd int32
	var k8, re, rf, c3, K, b3, eU, b4, k9, c4, la, lb, rg, aC, rh, lc int32
	var ld, ri, rj, c5, le, lf, lg, lh, li, lj, lk, b5, rk, ll, eV, rl int32
	var rm, az, lm, rn, ro, rp, rq, ln, lo, lp, lq, lr, ls, c6, lt, rr int32
	var lu, rs, rt, c7, lv, lw, eW, lx, ly, c8, ru, rv, rw, lz, lA, aD int32
	var aE, aF, ai, aj, ak, al, aG, c9, da, lB, lC, lD, lE, lF, lG, lH int32
	var lI, lJ, lK, aH, eX, rx, lL, lM, eY, lN, b6, lO, eZ, lP, b7, b8 int32
	var lQ, e0, lR, lS, lT, lU, db, lV, lW, lX, lY, lZ, l3, bv, dc, dd int32
	var ry, rz, de, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg int32
	var mh, mi, mj, mk, ml, a6, a7, a8, a9, ba, e1, am, R, an, ao, aO int32
	var ap, aq, mm, df, mn, mo, mp, mq, mr, ms, bb, bw, ar, bx, dg, mt int32
	var mu, dh, mv, mw, di, mx, my, dj, mz, mA, rA, mB, e2, dk, mC, mD int32
	var rB, b9, dl, ca, rC, mE, mF int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nj, nm, nS, nV, or, ou, py, pB, pX, p1, p5, p9, qm, qE, qX, q4
	_, _ = rb, rz
	aA = 0
	mG = m.G0
	b = mG - 304
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aA
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch mH {
	case 0:
		goto bK
	case 1:
		goto bL
	case 2:
		goto bM
	case 3:
		goto bN
	default:
		mE = b
		mF = aA
	}
bO:
	m.G0 = mE + 304
	return mF
l:
	rC = *(*int32)(unsafe.Add(a, uint32(ca)+300))
	mE = ca
	mF = rC
	goto bO
m:
	*(*int32)(unsafe.Add(a, uint32(b9)+56)) = -1
	Fn9834(m, b9)
	a = m.M
	ca = dl
	goto l
ao:
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk)+300)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 1073741823 < mD {
		b9 = e2
		dl = dk
		goto m
	}
	rB = m.G5
	*(*int32)(unsafe.Add(a, uint32(rB))) = mD + 1
	b9 = e2
	dl = dk
	goto m
g:
	dg = *(*int32)(unsafe.Add(a, uint32(ar)+296))
	if dg == 0 {
		goto u
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mt {
		goto u
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = mu
	if mu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
u:
	dh = *(*int32)(unsafe.Add(a, uint32(ar)+292))
	if dh == 0 {
		goto v
	}
	mv = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < mv {
		goto v
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = mw
	if mw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
v:
	di = *(*int32)(unsafe.Add(a, uint32(ar)+284))
	if di == 0 {
		goto w
	}
	mx = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < mx {
		goto w
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = my
	if my != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
w:
	dj = *(*int32)(unsafe.Add(a, uint32(ar)+280))
	if dj == 0 {
		goto x
	}
	mz = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < mz {
		goto x
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = mA
	if mA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
x:
	rA = *(*int32)(unsafe.Add(a, uint32(bw)+88))
	if rA == 0 {
		b9 = bb
		dl = ar
		goto m
	}
	mB = m.G1
	Fn9987(m)
	a = m.M
	Fn9822(m, mB+28361, bx, mB+1085)
	a = m.M
	b9 = bb
	dl = ar
	goto m
d:
	mm = *(*int32)(unsafe.Add(a, uint32(R)+92))
	df = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = aO
	if df == 0 {
		goto y
	}
	mn = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < mn {
		goto y
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = mo
	if mo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
y:
	if ap == 0 {
		goto z
	}
	mp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mp {
		goto z
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mq
	if mq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	if aq == 0 {
		bb = am
		bw = R
		ar = an
		bx = ao
		goto g
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mr {
		bb = am
		bw = R
		ar = an
		bx = ao
		goto g
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ms
	if ms != 0 {
		bb = am
		bw = R
		ar = an
		bx = ao
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	bb = am
	bw = R
	ar = an
	bx = ao
	goto g
j:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if cQ == 0 {
		goto A
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jL {
		goto A
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = jM
	if jM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
A:
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = jN
	if aL == jN {
		goto B
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jO {
		goto B
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jP
	if jP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
B:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+292))
	if cR == 0 {
		goto C
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jQ {
		goto C
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = jR
	if jR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
C:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = ew
	jS = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if jS == ew {
		z = ew
		goto bP
	}
	qa = *(*int32)(unsafe.Add(a, uint32(jS)+4))
	z = qa
bP:
	qb = m.G75
	a1 = *(*int32)(unsafe.Add(a, uint32(qb)))
	qc = m.G76
	if z == a1 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, uint32(qc)))
	if z == ag {
		goto D
	}
	qd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+84))
	if -1 < qe {
		goto ap
	}
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if qf&64 == 0 {
		goto ap
	}
	if a1 == 0 {
		goto bQ
	}
	bZ = 1
	if z == a1 {
		Q = bZ
		goto b
	}
	if z == ag {
		Q = bZ
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if ex != 0 {
		goto bR
	}
	ey = z
bS:
	if ey == 0 {
		goto bT
	}
	jT = *(*int32)(unsafe.Add(a, uint32(ey)+128))
	if jT != a1 {
		ey = jT
		goto bS
	}
	Q = bZ
b:
	cS = Q
E:
	j2 = cS
bU:
	if j2 == 0 {
		goto bV
	}
D:
	j3 = m.G1
	Fn9822(m, j3+28313, av, j3+1085)
	a = m.M
	Fn9939(m, x, d+292, d+296, d+284)
	a = m.M
	j4 = m.Env.PyThreadState_Get(m)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(d)+284))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+292))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if cU == 0 {
		goto aq
	}
	ql = *(*int32)(unsafe.Add(a, uint32(cU)+20))
	if ql == bs {
		goto aq
	}
	qm = m.Env.PyException_SetTraceback(m, cU, bs)
	a = m.M
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(j4)+88))
	*(*int32)(unsafe.Add(a, uint32(j4)+88)) = cU
	if cV == 0 {
		goto F
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < j5 {
		goto F
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = j6
	if j6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
F:
	if cT == 0 {
		goto G
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < j7 {
		goto G
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = j8
	if j8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
G:
	j9 = 212
	ka = d + 284
	kb = d + 296
	kc = d + 292
	if bs == 0 {
		a6 = x
		a7 = ka
		a8 = kb
		a9 = j9
		ba = kc
		goto h
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kd {
		a6 = x
		a7 = ka
		a8 = kb
		a9 = j9
		ba = kc
		goto h
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ke
	kf = d + 284
	kg = d + 296
	kh = d + 292
	ki = 212
	if ke == 0 {
		mg = x
		mh = bs
		mi = kf
		mj = kg
		mk = ki
		ml = kh
		goto ar
	}
	a6 = x
	a7 = kf
	a8 = kg
	a9 = ki
	ba = kh
h:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(a8))) = e1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e1
	am = au
	R = a6
	an = d
	ao = a9
	aO = aw
	ap = ax
	aq = ay
	goto d
as:
	jJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jJ {
		au = cG
		x = cH
		d = cJ
		s = cK
		aL = cL
		av = cM
		aw = cN
		ax = cO
		ay = cP
		goto j
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jK
	if jK != 0 {
		au = cG
		x = cH
		d = cJ
		s = cK
		aL = cL
		av = cM
		aw = cN
		ax = cO
		ay = cP
		goto j
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	au = cG
	x = cH
	d = cJ
	s = cK
	aL = cL
	av = cM
	aw = cN
	ax = cO
	ay = cP
	goto j
a:
	cF = *(*int32)(unsafe.Add(a, uint32(e)+284))
	if cF == 0 {
		goto H
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jG {
		goto H
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jH
	if jH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
H:
	jI = 0
	*(*int32)(unsafe.Add(a, uint32(e)+284)) = jI
	if h == jI {
		au = f
		x = g
		d = e
		s = i
		aL = j
		av = k
		aw = l
		ax = n
		ay = o
		goto j
	}
	cG = f
	cH = g
	cI = h
	cJ = e
	cK = i
	cL = j
	cM = k
	cN = l
	cO = n
	cP = o
	goto as
c:
	f = l0
	g = l1
	h = 0
	e = b
	i = c
	j = ab
	k = ac
	l = ad
	n = ae
	o = af
	goto a
at:
	jC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jC {
		goto au
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jD
	if jD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ev
	p6 = Fn9957(m)
	a = m.M
	if p6 != 0 {
		ab = ev
		ac = ce
		ad = A
		ae = B
		af = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jB
	jE = m.G1
	if cf != 0 {
		goto bW
	}
	jF = 30796
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jE + jF
	p7 = m.G25
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = m.Env.PyErr_Format(m, p8, jE+60307, b+240)
	a = m.M
	ab = ev
	ac = ce
	ad = A
	ae = B
	af = C
	goto c
i:
	jA = 0
	f = l0
	g = l1
	h = jA
	e = b
	i = c
	j = jA
	k = bo
	l = bp
	n = bq
	o = br
	goto a
av:
	jv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jv {
		goto aw
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jw
	if jw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aw:
	jx = 0
	p2 = Fn9957(m)
	a = m.M
	if p2 != 0 {
		ab = jx
		ac = cl
		ad = D
		ae = E
		af = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ju
	jy = m.G1
	if bg != 0 {
		goto bY
	}
	jz = 30796
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jy + jz
	p3 = m.G25
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = m.Env.PyErr_Format(m, p4, jy+60307, b+192)
	a = m.M
	f = l0
	g = l1
	h = 0
	e = b
	i = c
	j = jx
	k = cl
	l = D
	n = E
	o = F
	goto a
ax:
	jq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jq {
		goto ay
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jr
	if jr != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eu
	pY = Fn9957(m)
	a = m.M
	if pY != 0 {
		f = l0
		g = l1
		h = eu
		e = b
		i = c
		j = bk
		k = cr
		l = G
		n = H
		o = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jp
	js = m.G1
	if bk != 0 {
		goto b0
	}
	jt = 30796
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = js + jt
	pZ = m.G25
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = m.Env.PyErr_Format(m, p0, js+60307, b+144)
	a = m.M
	f = l0
	g = l1
	h = eu
	e = b
	i = c
	j = bk
	k = cr
	l = G
	n = H
	o = I
	goto a
n:
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[267])))
	if oF == 0 {
		goto az
	}
	oG = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[268])))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	oH = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(oH)+72))
	if hK == 0 {
		goto b2
	}
	oI = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, d4, hJ)
	a = m.M
	bl = oI
b3:
	hL = 205
	if bl == 0 {
		bo = hL
		bp = p
		bq = q
		br = r
		goto i
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hM {
		goto aA
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hN
	if hN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aA:
	oK = m.G5
	if bl != oK {
		goto az
	}
	cw = 0
	oL = m.G23
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	Fn9856(m, oM, cw, cw)
	a = m.M
	f = l0
	g = l1
	h = cw
	e = b
	i = c
	j = cw
	k = hL
	l = p
	n = q
	o = r
	goto a
I:
	hf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ol = m.G21
	if hf == ol {
		goto b4
	}
	om = m.G20
	if hf != om {
		goto b5
	}
	hg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if hg != 2 {
		bQ = hg
		goto aB
	}
	hh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < hi {
		hj = hh
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = hi + 1
	on = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hj = on
b6:
	cp = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hk {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = hk + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cp
	bS = dZ
	bT = cp
aC:
	hr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hr {
		cs = bS
		ct = bT
		goto J
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hs
	if hs != 0 {
		cs = bS
		ct = bT
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	cs = bS
	ct = bT
J:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cs
	if cu == 0 {
		goto K
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hy {
		goto K
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = hz
	if hz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
K:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ct
	if cv == 0 {
		goto L
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < hA {
		goto L
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = hB
	if hB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
L:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hC
	oy = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[269])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	oz = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(oz)+72))
	if hE == hC {
		goto b8
	}
	oA = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, d3, hD)
	a = m.M
	aW = oA
b9:
	hF = 203
	if aW == 0 {
		bo = hF
		bp = G
		bq = H
		br = I
		goto i
	}
	hG = 0
	oC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	oD = Fn9935(m, aW, 2, oC)
	a = m.M
	if oD < hG {
		f = l0
		g = l1
		h = aW
		e = b
		i = c
		j = hG
		k = hF
		l = G
		n = H
		o = I
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hH {
		p = G
		q = H
		r = I
		goto n
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hI
	if hI != 0 {
		p = G
		q = H
		r = I
		goto n
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	p = G
	q = H
	r = I
	goto n
bN:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hd
	if l2 != 0 {
		goto ca
	}
	f = l0
	g = l1
	h = 0
	e = b
	i = c
	j = hd
	k = 200
	l = dW
	n = dX
	o = dY
	goto a
o:
	n5 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[270])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n6 = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if gU == 0 {
		goto cb
	}
	n7 = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, dS, gT)
	a = m.M
	bh = n7
cc:
	if bh != 0 {
		goto cd
	}
	gV = 0
	f = l0
	g = l1
	h = gV
	e = b
	i = c
	j = gV
	k = 199
	l = Y
	n = Z
	o = aa
	goto a
M:
	gk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nM = m.G21
	if gk == nM {
		goto ce
	}
	nN = m.G20
	if gk != nN {
		goto cf
	}
	gl = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if gl != 2 {
		bG = gl
		goto aD
	}
	gm = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gn {
		gp = gm
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gn + 1
	nO = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gp = nO
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gq {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gq + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ck
	bJ = cj
	bK = ck
aE:
	gx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gx {
		bM = bJ
		bN = bK
		goto p
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gy
	if gy == 0 {
		gE = u
		gF = bJ
		gG = bK
		goto aF
	}
	bM = bJ
	bN = bK
p:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bM
	if cm == 0 {
		goto N
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gH {
		goto N
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gI
	if gI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
N:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bN
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gJ
	if cn == gJ {
		goto O
	}
	gK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gK {
		goto O
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = gL
	if gL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
O:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gM
	nZ = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[269])))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n0 = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if gO == gM {
		goto ci
	}
	n1 = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, dR, gN)
	a = m.M
	aU = n1
cj:
	gP = 197
	if aU == 0 {
		bo = gP
		bp = D
		bq = E
		br = F
		goto i
	}
	gQ = 0
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n4 = Fn9935(m, aU, 1, n3)
	a = m.M
	if n4 < gQ {
		f = l0
		g = l1
		h = aU
		e = b
		i = c
		j = gQ
		k = gP
		l = D
		n = E
		o = F
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gR {
		Y = D
		Z = E
		aa = F
		goto o
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gS
	if gS != 0 {
		Y = D
		Z = E
		aa = F
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	Y = D
	Z = E
	aa = F
	goto o
bM:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gi
	if l2 != 0 {
		goto ck
	}
	f = l0
	g = l1
	h = 0
	e = b
	i = c
	j = gi
	k = 194
	l = dM
	n = dN
	o = dO
	goto a
q:
	nw = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[271])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nx = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if fY == 0 {
		goto cl
	}
	ny = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, dI, fX)
	a = m.M
	be = ny
cm:
	if be != 0 {
		goto cn
	}
	fZ = 0
	f = l0
	g = l1
	h = fZ
	e = b
	i = c
	j = fZ
	k = 193
	l = V
	n = W
	o = X
	goto a
P:
	fw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	nd = m.G21
	if fw == nd {
		goto co
	}
	ne = m.G20
	if fw != ne {
		goto cp
	}
	fx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if fx != 2 {
		bA = fx
		goto aG
	}
	fy = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fz {
		fA = fy
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fz + 1
	nf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fA = nf
cq:
	dA = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(dA)))
	if fB <= 1073741823 {
		dD = dA
		fI = cd
		fJ = fB
		goto aH
	}
	bC = dA
	bD = cd
aI:
	fK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fK {
		cg = bC
		ch = bD
		goto Q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fL
	if fL != 0 {
		cg = bC
		ch = bD
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	cg = bC
	ch = bD
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cg
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fR
	nq = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[269])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	nr = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if fT == fR {
		goto cr
	}
	ns = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, dG, fS)
	a = m.M
	aS = ns
cs:
	fU = 191
	if aS == 0 {
		bo = fU
		bp = A
		bq = B
		br = C
		goto i
	}
	dH = 0
	nu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nv = Fn9935(m, aS, dH, nu)
	a = m.M
	if nv < dH {
		f = l0
		g = l1
		h = aS
		e = b
		i = c
		j = dH
		k = fU
		l = A
		n = B
		o = C
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fV {
		V = A
		W = B
		X = C
		goto q
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fW
	if fW != 0 {
		V = A
		W = B
		X = C
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	V = A
	W = B
	X = C
	goto q
bL:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fu
	if l2 != 0 {
		goto ct
	}
	f = l0
	g = l1
	h = 0
	e = b
	i = c
	j = fu
	k = 188
	l = dx
	n = dy
	o = dz
	goto a
bK:
	mI = m.G5
	if l2 == mI {
		goto cu
	}
	e3 = 182
	if l2 == 0 {
		bb = l0
		bw = l1
		ar = b
		bx = e3
		goto g
	}
	mJ = m.G1
	mK = m.G10
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	m.Env.PyErr_SetString(m, mL, mJ+79133)
	a = m.M
	bb = l0
	bw = l1
	ar = b
	bx = e3
	goto g
cu:
	mM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dm = mM
cv:
	aP = *(*int32)(unsafe.Add(a, uint32(dm)))
	if aP == 0 {
		goto cw
	}
	mN = m.G5
	if aP != mN {
		goto cx
	}
cw:
	e4 = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if e4 != 0 {
		dm = e4
		goto cv
	}
	dn = 0
	S = dn
	T = dn
	U = dn
cy:
	mP = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[272])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	mQ = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(mQ)+72))
	if e8 == 0 {
		goto cz
	}
	mR = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, dp, e7)
	a = m.M
	dq = mR
cA:
	dr = 0
	if dq != 0 {
		goto cB
	}
	f = l0
	g = l1
	h = 0
	e = b
	i = c
	j = dr
	k = 184
	l = S
	n = T
	o = U
	goto a
cx:
	e5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e5 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = e5 + 1
cC:
	do = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < e6 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = e6 + 1
cD:
	mO = m.Env.PyException_GetTraceback(m, aP)
	a = m.M
	S = aP
	T = do
	U = mO
	goto cy
cz:
	mS = m.Env.PyObject_GetAttr(m, dp, e7)
	a = m.M
	dq = mS
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dq
	mT = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[273])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+44))
	mU = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if fa == 0 {
		goto cE
	}
	mV = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, ds, e9)
	a = m.M
	dt = mV
cF:
	if dt != 0 {
		goto cG
	}
	f = l0
	g = l1
	h = 0
	e = b
	i = c
	j = dr
	k = 185
	l = S
	n = T
	o = U
	goto a
cE:
	mW = m.Env.PyObject_GetAttr(m, ds, e9)
	a = m.M
	dt = mW
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dt
	mX = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[274])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+32))
	mY = *(*int32)(unsafe.Add(a, uint32(du)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(mY)+72))
	if fc == 0 {
		goto cH
	}
	mZ = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, du, fb)
	a = m.M
	bc = mZ
cI:
	if bc != 0 {
		goto cJ
	}
	f = l0
	g = l1
	h = 0
	e = b
	i = c
	j = dr
	k = 187
	l = S
	n = T
	o = U
	goto a
cH:
	m0 = m.Env.PyObject_GetAttr(m, du, fb)
	a = m.M
	bc = m0
	goto cI
cJ:
	fd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fd {
		goto aJ
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fe
	if fe != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aJ:
	m1 = m.G5
	if bc == m1 {
		V = S
		W = T
		X = U
		goto q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aQ
	ff = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ff {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ff + 1
cK:
	dv = 0
	by = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[275])))
	m3 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[276])))
	m4 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[277])))
	m5 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[278])))
	bd = Fn9817(m, by+837484, dv, m2, c, m3, m4, m5)
	a = m.M
	if bd == 0 {
		f = l0
		g = l1
		h = dv
		e = b
		i = c
		j = 0
		k = 189
		l = S
		n = T
		o = U
		goto a
	}
	m6 = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[274])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m7 = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if fh == 0 {
		goto cL
	}
	m8 = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, dw, fg)
	a = m.M
	aR = m8
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aR
	if aR != 0 {
		goto cN
	}
	f = l0
	g = l1
	h = dv
	e = b
	i = c
	j = bd
	k = 190
	l = S
	n = T
	o = U
	goto a
cL:
	m9 = m.Env.PyObject_GetAttr(m, dw, fg)
	a = m.M
	aR = m9
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bd
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aQ
	bz = m.Env.PyObject_VectorcallMethod(m, nb, b+256, int32(-2147483645), int32(0))
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fi {
		goto aK
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fj
	if fj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	fk = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fk {
		goto aL
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fl
	if fl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aL:
	fm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fm {
		goto aM
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fn
	if fn != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aM:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cb
	fo = 188
	if bz == cb {
		ab = cb
		ac = fo
		ad = S
		ae = T
		af = U
		goto c
	}
	fp = Fn9986(m, l0, bz, b+300)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fq {
		goto aN
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fr
	if fr != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aN:
	if fp == 1 {
		goto cO
	}
	if fp != 0 {
		ab = cb
		ac = fo
		ad = S
		ae = T
		af = U
		goto c
	}
	nc = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	t = nc
	A = S
	B = T
	C = U
	goto P
cO:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = T
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cc == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fs = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fs {
		goto R
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ft
	if ft != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ca = b
	goto l
ct:
	fv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fv {
		t = l2
		A = dx
		B = dy
		C = dz
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fv + 1
	t = l2
	A = dx
	B = dy
	C = dz
	goto P
cp:
	L = m.Env.PyObject_GetIter(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = L
	ce = 188
	if L != 0 {
		goto cP
	}
	f = l0
	g = l1
	h = t
	e = b
	i = c
	j = 0
	k = ce
	l = A
	n = B
	o = C
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(dD))) = fJ + 1
	bC = dD
	bD = fI
	goto aI
cQ:
	bB = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bB
	fG = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fG {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fG + 1
cR:
	dC = *(*int32)(unsafe.Add(a, uint32(t)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741824 <= fH {
		bC = dC
		bD = bB
		goto aI
	}
	dD = dC
	fI = bB
	fJ = fH
	goto aH
aG:
	if bA < 3 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	ng = m.G1
	nh = m.G25
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_Format(m, ni, ng+124907, b+208)
	a = m.M
	f = l0
	g = l1
	h = t
	e = b
	i = c
	j = 0
	k = 188
	l = A
	n = B
	o = C
	goto a
co:
	fC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if fC == 2 {
		goto cQ
	}
	bA = fC
	goto aG
cS:
	dB = 0
	fD = 188
	if bA < dB {
		f = l0
		g = l1
		h = t
		e = b
		i = c
		j = dB
		k = fD
		l = A
		n = B
		o = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bA
	fE = m.G1
	if bA == 1 {
		goto cT
	}
	fF = 30796
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fE + fF
	nk = m.G25
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = m.Env.PyErr_Format(m, nl, fE+60307, b+224)
	a = m.M
	f = l0
	g = l1
	h = t
	e = b
	i = c
	j = dB
	k = fD
	l = A
	n = B
	o = C
	goto a
cT:
	fF = 125401
	goto cU
cP:
	fM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fM {
		goto aO
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fN
	if fN != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aO:
	nn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(nn)+112))
	cf = m.T0[dE].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cf
	if cf == 0 {
		jB = 0
		goto at
	}
	dF = m.T0[dE].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if dF == 0 {
		jB = 1
		goto at
	}
	fO = 0
	no = m.T0[dE].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	np = Fn9960(m, no)
	a = m.M
	if np < fO {
		f = l0
		g = l1
		h = fO
		e = b
		i = c
		j = dF
		k = ce
		l = A
		n = B
		o = C
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fP {
		goto aP
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fQ
	if fQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	cg = dF
	ch = cf
	goto Q
cr:
	nt = m.Env.PyObject_GetAttr(m, dG, fS)
	a = m.M
	aS = nt
	goto cs
cl:
	nz = m.Env.PyObject_GetAttr(m, dI, fX)
	a = m.M
	be = nz
	goto cm
cn:
	f0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f0 {
		goto aQ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f1
	if f1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aQ:
	nA = m.G5
	if be == nA {
		Y = V
		Z = W
		aa = X
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f2 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = f2 + 1
cV:
	dJ = 0
	bE = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[275])))
	nC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[276])))
	nD = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[277])))
	nE = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[280])))
	bf = Fn9817(m, bE+837500, dJ, nB, c, nC, nD, nE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bf
	if bf == 0 {
		f = l0
		g = l1
		h = dJ
		e = b
		i = c
		j = aI
		k = 195
		l = V
		n = W
		o = X
		goto a
	}
	nF = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[271])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nG = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(nG)+72))
	if f4 == 0 {
		goto cW
	}
	nH = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, dK, f3)
	a = m.M
	aT = nH
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aT
	if aT != 0 {
		goto cY
	}
	f = l0
	g = l1
	h = dJ
	e = b
	i = c
	j = aI
	k = 196
	l = V
	n = W
	o = X
	goto a
cW:
	nI = m.Env.PyObject_GetAttr(m, dK, f3)
	a = m.M
	aT = nI
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bf
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aI
	bF = m.Env.PyObject_VectorcallMethod(m, nK, b+256, int32(-2147483645), int32(0))
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f5 {
		goto aR
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f6
	if f6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aR:
	f7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f7 {
		goto aS
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f8
	if f8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aS:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dL
	f9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < f9 {
		goto aT
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ga
	if ga != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aT:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gb
	gc = 194
	if bF == gb {
		ab = dL
		ac = gc
		ad = V
		ae = W
		af = X
		goto c
	}
	gd = Fn9986(m, l0, bF, b+300)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ge {
		goto aU
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gf
	if gf != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aU:
	if gd == 1 {
		goto cZ
	}
	if gd != 0 {
		ab = dL
		ac = gc
		ad = V
		ae = W
		af = X
		goto c
	}
	nL = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	u = nL
	D = V
	E = W
	F = X
	goto M
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = W
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ci == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gg {
		goto S
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = gh
	if gh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ca = b
	goto l
ck:
	gj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gj {
		u = l2
		D = dM
		E = dN
		F = dO
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gj + 1
	u = l2
	D = dM
	E = dN
	F = dO
	goto M
aF:
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
	bM = gF
	bN = gG
	goto p
cf:
	cl = 194
	N = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if N != 0 {
		goto c0
	}
	f = l0
	g = l1
	h = u
	e = b
	i = c
	j = 0
	k = cl
	l = D
	n = E
	o = F
	goto a
c1:
	bH = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bH
	gv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gv {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = gv + 1
c2:
	bI = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bI
	gw = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gw {
		bJ = bH
		bK = bI
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gw + 1
	bJ = bH
	bK = bI
	goto aE
aD:
	if bG < 3 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	nP = m.G1
	nQ = m.G25
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_Format(m, nR, nP+124907, b+160)
	a = m.M
	f = l0
	g = l1
	h = u
	e = b
	i = c
	j = 0
	k = 194
	l = D
	n = E
	o = F
	goto a
ce:
	gr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if gr == 2 {
		goto c1
	}
	bG = gr
	goto aD
c3:
	dP = 0
	gs = 194
	if bG < dP {
		f = l0
		g = l1
		h = u
		e = b
		i = c
		j = dP
		k = gs
		l = D
		n = E
		o = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bG
	gt = m.G1
	if bG == 1 {
		goto c4
	}
	gu = 30796
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gt + gu
	nT = m.G25
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, gt+60307, b+176)
	a = m.M
	f = l0
	g = l1
	h = u
	e = b
	i = c
	j = dP
	k = gs
	l = D
	n = E
	o = F
	goto a
c4:
	gu = 125401
	goto c5
c0:
	gz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gz {
		goto aV
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gA
	if gA != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aV:
	nW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(nW)+112))
	bg = m.T0[dQ].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bg
	if bg == 0 {
		ju = 0
		goto av
	}
	bL = m.T0[dQ].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bL
	if bL == 0 {
		ju = 1
		goto av
	}
	gB = 0
	nX = m.T0[dQ].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	nY = Fn9960(m, nX)
	a = m.M
	if nY < gB {
		f = l0
		g = l1
		h = gB
		e = b
		i = c
		j = N
		k = cl
		l = D
		n = E
		o = F
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gC {
		bM = bg
		bN = bL
		goto p
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gD
	if gD != 0 {
		bM = bg
		bN = bL
		goto p
	}
	gE = N
	gF = bg
	gG = bL
	goto aF
ci:
	n2 = m.Env.PyObject_GetAttr(m, dR, gN)
	a = m.M
	aU = n2
	goto cj
cb:
	n8 = m.Env.PyObject_GetAttr(m, dS, gT)
	a = m.M
	bh = n8
	goto cc
cd:
	gW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gW {
		goto aW
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gX
	if gX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aW:
	n9 = m.G5
	if bh == n9 {
		p = Y
		q = Z
		r = aa
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aV
	gY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gY {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gY + 1
c6:
	dT = 0
	bO = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[275])))
	ob = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[276])))
	oc = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[277])))
	od = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[282])))
	bi = Fn9817(m, bO+837516, dT, oa, c, ob, oc, od)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bi
	if bi == 0 {
		f = l0
		g = l1
		h = 0
		e = b
		i = c
		j = dT
		k = 201
		l = Y
		n = Z
		o = aa
		goto a
	}
	oe = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[270])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	of = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if g0 == 0 {
		goto c7
	}
	og = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, dU, gZ)
	a = m.M
	bj = og
c8:
	if bj != 0 {
		goto c9
	}
	f = l0
	g = l1
	h = 0
	e = b
	i = c
	j = dT
	k = 202
	l = Y
	n = Z
	o = aa
	goto a
c7:
	oh = m.Env.PyObject_GetAttr(m, dU, gZ)
	a = m.M
	bj = oh
	goto c8
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bi
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aV
	bP = m.Env.PyObject_VectorcallMethod(m, oj, b+256, int32(-2147483645), int32(0))
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < g1 {
		goto aX
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = g2
	if g2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	g3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < g3 {
		goto aY
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = g4
	if g4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aY:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dV
	g5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < g5 {
		goto aZ
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = g6
	if g6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aZ:
	g7 = 200
	if bP == 0 {
		ab = dV
		ac = g7
		ad = Y
		ae = Z
		af = aa
		goto c
	}
	g8 = Fn9986(m, l0, bP, b+300)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < g9 {
		goto a0
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ha
	if ha != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a0:
	if g8 == 1 {
		goto da
	}
	if g8 != 0 {
		ab = dV
		ac = g7
		ad = Y
		ae = Z
		af = aa
		goto c
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	v = ok
	G = Y
	H = Z
	I = aa
	goto I
da:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if co == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hb = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hb {
		goto T
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = hc
	if hc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ca = b
	goto l
ca:
	he = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < he {
		v = l2
		G = dW
		H = dX
		I = dY
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = he + 1
	v = l2
	G = dW
	H = dX
	I = dY
	goto I
b5:
	O = m.Env.PyObject_GetIter(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = O
	cr = 200
	if O != 0 {
		goto db
	}
	f = l0
	g = l1
	h = v
	e = b
	i = c
	j = 0
	k = cr
	l = G
	n = H
	o = I
	goto a
dc:
	cq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	hp = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hp {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = hp + 1
dd:
	bR = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bR
	hq = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hq {
		bS = cq
		bT = bR
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hq + 1
	bS = cq
	bT = bR
	goto aC
aB:
	if bQ < 3 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	oo = m.G1
	op = m.G25
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.Env.PyErr_Format(m, oq, oo+124907, b+112)
	a = m.M
	f = l0
	g = l1
	h = v
	e = b
	i = c
	j = 0
	k = 200
	l = G
	n = H
	o = I
	goto a
b4:
	hl = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if hl == 2 {
		goto dc
	}
	bQ = hl
	goto aB
de:
	d0 = 0
	hm = 200
	if bQ < d0 {
		f = l0
		g = l1
		h = v
		e = b
		i = c
		j = d0
		k = hm
		l = G
		n = H
		o = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	hn = m.G1
	if bQ == 1 {
		goto df
	}
	ho = 30796
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hn + ho
	os = m.G25
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_Format(m, ot, hn+60307, b+128)
	a = m.M
	f = l0
	g = l1
	h = v
	e = b
	i = c
	j = d0
	k = hm
	l = G
	n = H
	o = I
	goto a
df:
	ho = 125401
	goto dg
db:
	ht = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ht {
		goto a1
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hu
	if hu != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a1:
	ov = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ov)+112))
	bk = m.T0[d1].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if bk == 0 {
		jp = 0
		goto ax
	}
	d2 = m.T0[d1].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d2
	if d2 == 0 {
		jp = 1
		goto ax
	}
	hv = 0
	ow = m.T0[d1].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	ox = Fn9960(m, ow)
	a = m.M
	if ox < hv {
		f = l0
		g = l1
		h = hv
		e = b
		i = c
		j = bk
		k = cr
		l = G
		n = H
		o = I
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hw {
		goto a2
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hx
	if hx != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	cs = bk
	ct = d2
	goto J
b8:
	oB = m.Env.PyObject_GetAttr(m, d3, hD)
	a = m.M
	aW = oB
	goto b9
az:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aX
	hO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hO {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = hO + 1
dh:
	oN = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[283])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	oO = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if hQ == 0 {
		goto di
	}
	oP = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, d5, hP)
	a = m.M
	aB = oP
dj:
	hR = 0
	d6 = 207
	if aB != 0 {
		goto dk
	}
	f = l0
	g = l1
	h = hR
	e = b
	i = c
	j = 0
	k = d6
	l = p
	n = q
	o = r
	goto a
b2:
	oJ = m.Env.PyObject_GetAttr(m, d4, hJ)
	a = m.M
	bl = oJ
	goto b3
di:
	oQ = m.Env.PyObject_GetAttr(m, d5, hP)
	a = m.M
	aB = oQ
	goto dj
dk:
	oR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[284])))
	oS = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(oS)+72))
	if hT == 0 {
		goto dl
	}
	oT = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, aB, hS)
	a = m.M
	aY = oT
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aY
	if aY == 0 {
		f = l0
		g = l1
		h = hR
		e = b
		i = c
		j = aB
		k = d6
		l = p
		n = q
		o = r
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hU {
		goto a3
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hV
	if hV != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aY
	oV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = oV
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aX
	cx = m.Env.PyObject_VectorcallMethod(m, oX, b+256, int32(-2147483645), int32(0))
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hW {
		goto a4
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hX
	if hX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	hY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hY {
		goto a5
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hZ
	if hZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a5:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bm
	if cx == bm {
		ab = bm
		ac = d6
		ad = p
		ae = q
		af = r
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < h0 {
		goto a6
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = h1
	if h1 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
a6:
	oY = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[268])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	oZ = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(oZ)+72))
	if h3 == 0 {
		goto dn
	}
	o0 = m.T0[h3].(func(*base.Module, int32, int32) int32)(m, d7, h2)
	a = m.M
	P = o0
do:
	aZ = 208
	if P == 0 {
		ab = bm
		ac = aZ
		ad = p
		ae = q
		af = r
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	o2 = m.G20
	if h4 == o2 {
		goto dp
	}
	o3 = m.G21
	if h4 != o3 {
		goto dq
	}
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = P
	h5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h5 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = h5 + 1
dr:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h6
	d9 = h6
ds:
	h8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h8 {
		goto U
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h9
	if h9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if d9 != 0 {
		goto dt
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	o6 = m.G20
	ia = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if o5 != o6 {
		goto du
	}
	if ia <= cy {
		goto r
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(o7+cy<<2)))
	ib = *(*int32)(unsafe.Add(a, uint32(ea)))
	if ib < 1073741824 {
		ec = ea
		id = ib
		goto a7
	}
	ed = ea
a8:
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = o8 + 1
	w = ed
dv:
	iy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ps = m.G21
	if iy == ps {
		goto dw
	}
	pt = m.G20
	if iy != pt {
		goto dx
	}
	iz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if iz != 2 {
		bW = iz
		goto a9
	}
	iA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < iB {
		iC = iA
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = iB + 1
	pu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	iC = pu
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(eg)))
	if iD <= 1073741823 {
		ek = eg
		iJ = iD
		goto ba
	}
	bX = eg
bb:
	iK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iK {
		cB = bX
		goto V
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iL
	if iL != 0 {
		cB = bX
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	cB = bX
V:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	pF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = pF
	if cC == 0 {
		goto W
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iS {
		goto W
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iT
	if iT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
W:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cB
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iU
	if cD == iU {
		goto X
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < iV {
		goto X
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = iW
	if iW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
X:
	pG = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[285])))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	pH = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(pH)+72))
	if iY == 0 {
		goto dz
	}
	pI = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, eo, iX)
	a = m.M
	J = pI
dA:
	if J != 0 {
		goto dB
	}
	bo = 209
	bp = p
	bq = q
	br = r
	goto i
dl:
	oU = m.Env.PyObject_GetAttr(m, aB, hS)
	a = m.M
	aY = oU
	goto dm
dn:
	o1 = m.Env.PyObject_GetAttr(m, d7, h2)
	a = m.M
	P = o1
	goto do
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -1
	d8 = m.Env.PyObject_GetIter(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d8
	if d8 == 0 {
		f = l0
		g = l1
		h = P
		e = b
		i = c
		j = bm
		k = aZ
		l = p
		n = q
		o = r
		goto a
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(o4)+112))
	if h7 == 0 {
		f = l0
		g = l1
		h = P
		e = b
		i = c
		j = bm
		k = aZ
		l = p
		n = q
		o = r
		goto a
	}
	d9 = h7
	goto ds
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	cG = l0
	cH = l1
	cI = jm
	cJ = b
	cK = c
	cL = jn
	cM = jo
	cN = p
	cO = q
	cP = r
	goto as
dC:
	jh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jh {
		goto bd
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ji
	if ji != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bd:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = et
	pU = Fn9957(m)
	a = m.M
	if pU == et {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	au = l0
	x = l1
	d = b
	s = c
	aL = et
	av = 208
	aw = p
	ax = q
	ay = r
	goto j
r:
	ih = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ih {
		goto be
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ii
	if ii != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
be:
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ij
	pc = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[268])))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+44))
	pd = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	il = *(*int32)(unsafe.Add(a, uint32(pd)+76))
	if il == ij {
		goto dE
	}
	pe = m.G5
	pf = m.T0[il].(func(*base.Module, int32, int32, int32) int32)(m, ee, ik, pe)
	a = m.M
	im = pf
dF:
	in = 0
	if in <= im {
		goto dG
	}
	f = l0
	g = l1
	h = 0
	e = b
	i = c
	j = in
	k = 210
	l = p
	n = q
	o = r
	goto a
dt:
	ie = m.T0[d9].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	if ie != 0 {
		w = ie
		goto dv
	}
	ig = m.Env.PyErr_Occurred(m)
	a = m.M
	if ig == 0 {
		goto r
	}
	o9 = m.G22
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = Fn9857(m, ig, pa)
	a = m.M
	if pb == 0 {
		bo = aZ
		bp = p
		bq = q
		br = r
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
a7:
	*(*int32)(unsafe.Add(a, uint32(ec))) = id + 1
	ed = ec
	goto a8
du:
	if ia <= cy {
		goto r
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aJ+cy<<2+16)))
	ic = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ic {
		ed = eb
		goto a8
	}
	ec = eb
	id = ic
	goto a7
dE:
	pg = m.G5
	ph = m.Env.PyObject_SetAttr(m, ee, ik, pg)
	a = m.M
	im = ph
	goto dF
dG:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pi = m.G5
	if bU == pi {
		goto Y
	}
	io = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < io {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = io + 1
dH:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bU
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[286])))
	as = m.Env.PyObject_VectorcallMethod(m, pk, b+256, int32(-2147483647), cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = as
	Fn9800(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cz
	ip = 225
	if as == cz {
		am = l0
		R = l1
		an = b
		ao = ip
		aO = p
		ap = q
		aq = r
		goto d
	}
	pl = m.G31
	if as == pl {
		goto bf
	}
	pm = m.G30
	if as == pm {
		goto bf
	}
	pn = m.G5
	if as != pn {
		goto dI
	}
bf:
	po = m.G31
	ir = base.B2i32(as == po)
dJ:
	is = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < is {
		goto bg
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = it
	if it != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	if ir != 0 {
		goto Y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iu = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iu {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = iu + 1
dK:
	pp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = pp
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cA
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[287])))
	iv = 0
	bV = m.Env.PyObject_VectorcallMethod(m, pr, b+256, int32(-2147483646), iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bV
	Fn9800(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iv
	if bV != 0 {
		goto dL
	}
	am = l0
	R = l1
	an = b
	ao = 226
	aO = p
	ap = q
	aq = r
	goto d
Y:
	Fn9800(m, q)
	a = m.M
	Fn9800(m, p)
	a = m.M
	Fn9800(m, r)
	a = m.M
	e2 = l0
	dk = b
	goto ao
dI:
	iq = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if iq < 0 {
		am = l0
		R = l1
		an = b
		ao = ip
		aO = p
		ap = q
		aq = r
		goto d
	}
	ir = iq
	goto dJ
dL:
	iw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iw {
		goto bh
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ix
	if ix != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	goto Y
bi:
	goto dC
dx:
	iM = m.Env.PyObject_GetIter(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = iM
	if iM != 0 {
		goto dM
	}
	jm = w
	jn = 0
	jo = 208
	goto bc
ba:
	*(*int32)(unsafe.Add(a, uint32(ek))) = iJ + 1
	bX = ek
	goto bb
dN:
	ei = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ei
	iH = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < iH {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = iH + 1
dO:
	ej = *(*int32)(unsafe.Add(a, uint32(w)+20))
	iI = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741824 <= iI {
		bX = ej
		goto bb
	}
	ek = ej
	iJ = iI
	goto ba
a9:
	if bW < 3 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	pv = m.G1
	pw = m.G25
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = m.Env.PyErr_Format(m, px, pv+124907, b+64)
	a = m.M
	f = l0
	g = l1
	h = w
	e = b
	i = c
	j = 0
	k = aZ
	l = p
	n = q
	o = r
	goto a
dw:
	iE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if iE == 2 {
		goto dN
	}
	bW = iE
	goto a9
dP:
	eh = 0
	if bW < eh {
		f = l0
		g = l1
		h = w
		e = b
		i = c
		j = eh
		k = aZ
		l = p
		n = q
		o = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	iF = m.G1
	if bW == 1 {
		goto dQ
	}
	iG = 30796
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iF + iG
	pz = m.G25
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_Format(m, pA, iF+60307, b+80)
	a = m.M
	f = l0
	g = l1
	h = w
	e = b
	i = c
	j = eh
	k = aZ
	l = p
	n = q
	o = r
	goto a
dQ:
	iG = 125401
	goto dR
dM:
	iN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iN {
		goto bj
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iO
	if iO != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bj:
	at = *(*int32)(unsafe.Add(a, uint32(b)+284))
	pC = *(*int32)(unsafe.Add(a, uint32(at)+4))
	el = *(*int32)(unsafe.Add(a, uint32(pC)+112))
	em = m.T0[el].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = em
	if em == 0 {
		jg = 0
		goto bi
	}
	en = m.T0[el].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	if en == 0 {
		jg = 1
		goto bi
	}
	iP = 0
	pD = m.T0[el].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	pE = Fn9960(m, pD)
	a = m.M
	if !(iP <= pE) {
		f = l0
		g = l1
		h = iP
		e = b
		i = c
		j = en
		k = 208
		l = p
		n = q
		o = r
		goto a
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iQ {
		goto bk
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iR
	if iR != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	cB = en
	goto V
dz:
	pJ = m.Env.PyObject_GetAttr(m, eo, iX)
	a = m.M
	J = pJ
	goto dA
dB:
	aK = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if aK == 0 {
		f = l0
		g = l1
		h = J
		e = b
		i = c
		j = 0
		k = 209
		l = p
		n = q
		o = r
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < iZ {
		i0 = ep
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = iZ + 1
	pK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i0 = pK
dS:
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = i0
	bn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	pL = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	pM = m.G21
	if pL != pM {
		goto dT
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < i1 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = i1 + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bn
	bY = bn
dV:
	a0 = m.Env.PyNumber_Add(m, aK, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = a0
	if a0 != 0 {
		goto dW
	}
	jm = J
	jn = aK
	jo = 209
	goto bc
dT:
	eq = m.Env.PySequence_Tuple(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eq
	if eq != 0 {
		bY = eq
		goto dV
	}
	f = l0
	g = l1
	h = J
	e = b
	i = c
	j = aK
	k = 209
	l = p
	n = q
	o = r
	goto a
dW:
	i2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < i2 {
		goto bl
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = i3
	if i3 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bl:
	i4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < i4 {
		goto bm
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = i5
	if i5 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bm:
	pN = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(pN)+64))
	if i6 == 0 {
		goto dX
	}
	pO = m.G1
	pP = m.Env.Py_EnterRecursiveCall(m, pO+19531)
	a = m.M
	if pP != 0 {
		goto Z
	}
	i7 = 0
	er = m.T0[i6].(func(*base.Module, int32, int32, int32) int32)(m, J, a0, i7)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if er == i7 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = er
	cE = er
dZ:
	ja = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ja {
		goto bn
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jb
	if jb != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bn:
	jc = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jc {
		goto bo
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jd
	if jd != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	je = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < je {
		goto bp
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jf
	if jf != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	goto U
dX:
	i9 = 0
	es = m.Env.PyObject_Call(m, J, a0, i9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = es
	if es != 0 {
		cE = es
		goto dZ
	}
	f = l0
	g = l1
	h = J
	e = b
	i = c
	j = i9
	k = 209
	l = p
	n = q
	o = r
	goto a
Z:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = i8
	f = l0
	g = l1
	h = J
	e = b
	i = c
	j = i8
	k = 209
	l = p
	n = q
	o = r
	goto a
dY:
	pQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if pQ != 0 {
		goto Z
	}
	pR = m.G1
	pS = m.G12
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	m.Env.PyErr_SetString(m, pT, pR+56327)
	a = m.M
	goto Z
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jg
	jj = m.G1
	if em != 0 {
		goto d0
	}
	jk = 30796
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jj + jk
	pV = m.G25
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = m.Env.PyErr_Format(m, pW, jj+60307, b+96)
	a = m.M
	jl = 0
	f = l0
	g = l1
	h = jl
	e = b
	i = c
	j = jl
	k = 208
	l = p
	n = q
	o = r
	goto a
d0:
	jk = 125401
	goto d1
b0:
	jt = 125401
	goto b1
bY:
	jz = 125401
	goto bZ
bW:
	jF = 125401
	goto bX
ar:
	m.Env.X_Py_Dealloc(m, mh)
	a = m.M
	a6 = mg
	a7 = mi
	a8 = mj
	a9 = mk
	ba = ml
	goto h
bV:
	kj = *(*int32)(unsafe.Add(a, uint32(x)+88))
	qn = m.G70
	if kj == 0 {
		am = au
		R = x
		an = d
		ao = av
		aO = aw
		ap = ax
		aq = ay
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(kj)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(qn)))
	if a2 == aM {
		goto aa
	}
	qo = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(qo)+84))
	if kk&67108864 == 0 {
		goto d2
	}
	qp = Fn9980(m, a2, aM)
	a = m.M
	eK = qp
bq:
	if eK == 0 {
		am = au
		R = x
		an = d
		ao = av
		aO = aw
		ap = ax
		aq = ay
		goto d
	}
aa:
	kp = m.G1
	Fn9822(m, kp+28313, av, kp+1085)
	a = m.M
	Fn9939(m, x, d+284, d+296, d+292)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(d)+296))
	kq = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < kq {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = kq + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = eL
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = kr
	qx = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[269])))
	eM = *(*int32)(unsafe.Add(a, uint32(s)+44))
	qy = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(qy)+72))
	if kt == kr {
		goto d4
	}
	qz = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, eM, ks)
	a = m.M
	y = qz
d5:
	b0 = 216
	if y != 0 {
		goto d6
	}
	ku = 0
	aD = ku
	aE = b0
	aF = ku
e:
	ai = aD
	aj = 0
	ak = aE
	al = aF
f:
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = c9
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = c9
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(d)+280))
	if da == c9 {
		goto ab
	}
	lB = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < lB {
		goto ab
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = lC
	if lC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ab:
	lD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = lD
	if al == lD {
		goto ac
	}
	lE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lE {
		goto ac
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lF
	if lF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ac:
	if aj == 0 {
		goto ad
	}
	lG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lG {
		goto ad
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lH
	if lH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ad:
	if ai == 0 {
		goto ae
	}
	lI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lI {
		goto ae
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lJ
	if lJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	lK = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(lK)))
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(lK))) = eX
	if aH == eX {
		goto d7
	}
	rx = m.G5
	if aH != rx {
		goto d8
	}
d7:
	if aH == 0 {
		goto af
	}
	lL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lL {
		goto af
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lM
	if lM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
af:
	lP = 0
	b7 = lP
	b8 = lP
	lQ = eX
d9:
	Fn9939(m, aG, d+276, d+272, d+268)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	lR = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < lR {
		goto br
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = lS
	if lS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
br:
	lT = 0
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	db = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lQ
	if db == lT {
		goto ag
	}
	lV = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < lV {
		goto ag
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lW
	if lW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
ag:
	if b8 == 0 {
		goto ah
	}
	lX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lX {
		goto ah
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lY
	if lY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ah:
	if b7 == 0 {
		goto ai
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lZ {
		goto ai
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = l3
	if l3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+268))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+276))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if dd == 0 {
		goto bs
	}
	ry = *(*int32)(unsafe.Add(a, uint32(dd)+20))
	if ry == bv {
		goto bs
	}
	rz = m.Env.PyException_SetTraceback(m, dd, bv)
	a = m.M
bs:
	de = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	*(*int32)(unsafe.Add(a, uint32(aG)+88)) = dd
	if de == 0 {
		goto aj
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < l4 {
		goto aj
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = l5
	if l5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aj:
	if dc == 0 {
		goto ak
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < l6 {
		goto ak
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = l7
	if l7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
ak:
	l8 = d + 268
	l9 = d + 272
	ma = d + 276
	if bv == 0 {
		a6 = aG
		a7 = l8
		a8 = l9
		a9 = ak
		ba = ma
		goto h
	}
	mb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mb {
		a6 = aG
		a7 = l8
		a8 = l9
		a9 = ak
		ba = ma
		goto h
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mc
	md = d + 268
	me = d + 272
	mf = d + 276
	if mc != 0 {
		a6 = aG
		a7 = md
		a8 = me
		a9 = ak
		ba = mf
		goto h
	}
	mg = aG
	mh = bv
	mi = md
	mj = me
	mk = ak
	ml = mf
	goto ar
ap:
	qj = m.Env.PyErr_GivenExceptionMatches(m, z, a1)
	a = m.M
	if qj != 0 {
		goto D
	}
	qk = m.Env.PyErr_GivenExceptionMatches(m, z, ag)
	a = m.M
	j2 = qk
	goto bU
bQ:
	jX = 1
	if z == ag {
		Q = jX
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if eD == 0 {
		goto ea
	}
	jY = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	if 1 <= jY {
		goto eb
	}
	cS = 0
	goto E
bT:
	qg = m.G14
	if a1 == qg {
		Q = bZ
		goto b
	}
	eC = z
ec:
	if eC == 0 {
		goto ed
	}
	jW = *(*int32)(unsafe.Add(a, uint32(eC)+128))
	if jW != ag {
		eC = jW
		goto ec
	}
	Q = bZ
	goto b
bR:
	jU = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	if !(1 <= jU) {
		cS = 0
		goto E
	}
	ez = ex + 16
	eA = jU + -1
ee:
	jV = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = base.B2i32(jV == a1) | base.B2i32(jV == ag)
	if eB != 0 {
		Q = eB
		goto b
	}
	if eA != 0 {
		ez = ez + 4
		eA = eA + -1
		goto ee
	}
	Q = eB
	goto b
ed:
	qh = m.G14
	cS = base.B2i32(ag == qh)
	goto E
ea:
	eG = z
ef:
	if eG == 0 {
		goto eg
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(eG)+128))
	if j1 != ag {
		eG = j1
		goto ef
	}
	Q = jX
	goto b
eb:
	eE = eD + 16
	eF = jY + -1
eh:
	jZ = *(*int32)(unsafe.Add(a, uint32(eE)))
	j0 = base.B2i32(jZ == ag)
	if jZ == ag {
		Q = j0
		goto b
	}
	if eF != 0 {
		eE = eE + 4
		eF = eF + -1
		goto eh
	}
	Q = j0
	goto b
eg:
	qi = m.G14
	Q = base.B2i32(ag == qi)
	goto b
d2:
	qq = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+84))
	if -1 < qr {
		goto s
	}
	if -1 < kk {
		goto s
	}
	qs = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	if qs&1073741824 == 0 {
		goto s
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+87)))
	if qt&64 == 0 {
		goto s
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a2)+172))
	if eH == 0 {
		goto ei
	}
	kl = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	if kl < 1 {
		am = au
		R = x
		an = d
		ao = av
		aO = aw
		ap = ax
		aq = ay
		goto d
	}
	eI = eH + 16
	km = kl
ej:
	qu = *(*int32)(unsafe.Add(a, uint32(eI)))
	if qu == aM {
		goto aa
	}
	kn = km + -1
	if kn == 0 {
		am = au
		R = x
		an = d
		ao = av
		aO = aw
		ap = ax
		aq = ay
		goto d
	}
	eI = eI + 4
	km = kn
	goto ej
s:
	qw = m.Env.PyErr_GivenExceptionMatches(m, a2, aM)
	a = m.M
	eK = qw
	goto bq
ei:
	eJ = a2
ek:
	if eJ == 0 {
		goto el
	}
	ko = *(*int32)(unsafe.Add(a, uint32(eJ)+128))
	if ko != aM {
		eJ = ko
		goto ek
	}
	goto aa
el:
	qv = m.G14
	eK = base.B2i32(aM == qv)
	goto bq
d4:
	qA = m.Env.PyObject_GetAttr(m, eM, ks)
	a = m.M
	y = qA
	goto d5
d6:
	qB = m.G5
	if y == qB {
		kv = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = kv + 26937
		qC = m.G4
		qD = *(*int32)(unsafe.Add(a, uint32(qC)))
		qE = m.Env.PyErr_Format(m, qD, kv+125044, d)
		a = m.M
		qF = m.G5
		aD = qF
		aE = b0
		aF = 0
		goto e
	}
	kw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	qG = m.G9
	qH = m.G1
	if kw == qG {
		goto em
	}
	kx = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[288])))
	qI = m.G28
	if kw != qI {
		goto en
	}
em:
	ky = m.Env.PyDict_Size(m, y)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(y)))
	if kz <= 1073741823 {
		goto eo
	}
	b1 = y
	eP = 1
	eQ = ky
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = b1
	if b1 != 0 {
		a4 = b1
		kG = eP
		kH = eQ
		goto bu
	}
	lz = y
	lA = b0
ep:
	aD = lz
	aE = lA
	aF = 0
	goto e
bu:
	kI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kI {
		goto bv
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kJ
	if kJ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bv:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = eR
bw:
	kK = 0
	qM = Fn9956(m, a4, kH, d+288, kK, d+280, kG)
	a = m.M
	switch qM + 1 {
	case 0:
		ai = kK
		aj = a4
		ak = b0
		al = eR
		goto f
	case 1:
		goto eq
	default:
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)+36))
	eS = *(*int32)(unsafe.Add(a, uint32(d)+280))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = eS
	if cY == 0 {
		bt = eS
		goto bx
	}
	kL = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kL {
		bt = eS
		goto bx
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = kM
	if kM != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
er:
	qN = *(*int32)(unsafe.Add(a, uint32(s)+36))
	bt = qN
bx:
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = 0
	qO = m.G5
	if bt == qO {
		goto bw
	}
	qP = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[289])))
	qQ = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if kO == 0 {
		goto es
	}
	qR = m.T0[kO].(func(*base.Module, int32, int32) int32)(m, bt, kN)
	a = m.M
	ah = qR
et:
	if ah == 0 {
		goto by
	}
	kP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kP {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = kP + 1
eu:
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = kQ
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = ah
	b2 = m.Env.PyObject_VectorcallMethod(m, qU, d+256, int32(-2147483647), kQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = b2
	kR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kR {
		goto al
	}
	eT = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eT
	if eT != 0 {
		kT = eT
		goto ev
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	kS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kS {
		goto al
	}
	kT = kS
ev:
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kU
	if kU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
al:
	if b2 == 0 {
		goto by
	}
	kV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kV {
		goto bz
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kW
	if kW != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = 0
	goto bw
bA:
	a4 = a3
	kG = 0
	kH = kB
	goto bu
en:
	if kx == 0 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = y
	kB = 0
	a3 = m.Env.PyObject_VectorcallMethod(m, kx, d+256, int32(-2147483647), kB)
	a = m.M
	if a3 != 0 {
		goto ex
	}
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = kC
	aD = y
	aE = b0
	aF = kC
	goto e
eo:
	kA = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = kz + kA
	b1 = y
	eP = kA
	eQ = ky
	goto bt
t:
	b1 = cW
	eP = cX
	eQ = 0
	goto bt
ew:
	qL = m.Env.PyObject_GetIter(m, y)
	a = m.M
	cW = qL
	cX = 0
	goto t
ex:
	kD = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	qJ = m.G21
	if kD == qJ {
		goto bA
	}
	qK = m.G20
	if kD == qK {
		goto bA
	}
	eN = m.Env.PyObject_GetIter(m, a3)
	a = m.M
	eO = 0
	kE = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kE {
		cW = eN
		cX = eO
		goto t
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kF
	if kF != 0 {
		cW = eN
		cX = eO
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	cW = eN
	cX = eO
	goto t
by:
	ai = 0
	aj = a4
	ak = 218
	al = eR
	goto f
eq:
	kX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kX {
		goto bB
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kY
	if kY != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bB:
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if cZ != 0 {
		goto ey
	}
	kZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = kZ + 92801
	qV = m.G27
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = m.Env.PyErr_Format(m, qW, kZ+11197, d+16)
	a = m.M
	k0 = 0
	aD = k0
	aE = 219
	aF = k0
	goto e
es:
	qS = m.Env.PyObject_GetAttr(m, bt, kN)
	a = m.M
	ah = qS
	goto et
ey:
	qY = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[274])))
	qZ = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(qZ)+72))
	if k2 == 0 {
		goto ez
	}
	q0 = m.T0[k2].(func(*base.Module, int32, int32) int32)(m, cZ, k1)
	a = m.M
	aN = q0
eA:
	a5 = 0
	bu = 219
	if aN == a5 {
		lz = a5
		lA = bu
		goto ep
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if c0 != 0 {
		goto eB
	}
	k3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k3 + 92801
	q2 = m.G27
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_Format(m, q3, k3+11197, d+32)
	a = m.M
	ai = a5
	aj = aN
	ak = bu
	al = 0
	goto f
ez:
	q1 = m.Env.PyObject_GetAttr(m, cZ, k1)
	a = m.M
	aN = q1
	goto eA
eB:
	q5 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[271])))
	q6 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(q6)+72))
	if k5 == 0 {
		goto eC
	}
	q7 = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, c0, k4)
	a = m.M
	c1 = q7
eD:
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = c1
	if c1 != 0 {
		goto eE
	}
	ai = a5
	aj = aN
	ak = bu
	al = 0
	goto f
eC:
	q8 = m.Env.PyObject_GetAttr(m, c0, k4)
	a = m.M
	c1 = q8
	goto eD
eE:
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if c2 == 0 {
		k6 = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+48)) = k6 + 92801
		q9 = m.G27
		ra = *(*int32)(unsafe.Add(a, uint32(q9)))
		rb = m.Env.PyErr_Format(m, ra, k6+11197, d+48)
		a = m.M
		ai = a5
		aj = aN
		ak = bu
		al = 0
		goto f
	}
	rc = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[270])))
	rd = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(rd)+72))
	if k8 == 0 {
		goto eF
	}
	re = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, c2, k7)
	a = m.M
	c3 = re
eG:
	if c3 != 0 {
		goto eH
	}
	ai = a5
	aj = aN
	ak = bu
	al = 0
	goto f
eF:
	rf = m.Env.PyObject_GetAttr(m, c2, k7)
	a = m.M
	c3 = rf
	goto eG
eH:
	K = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if K == 0 {
		ai = a5
		aj = aN
		ak = bu
		al = c3
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = c3
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = c1
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b3 + 1
	if b3 == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	eU = 16
eI:
	b4 = *(*int32)(unsafe.Add(a, uint32(K+eU)))
	k9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < k9 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = k9 + 1
eJ:
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = b4
	if c4 == 0 {
		aC = b4
		goto bC
	}
	la = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < la {
		aC = b4
		goto bC
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = lb
	if lb != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
eK:
	rg = *(*int32)(unsafe.Add(a, uint32(s)+40))
	aC = rg
bC:
	rh = m.G5
	if aC == rh {
		goto an
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lc {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = lc + 1
eL:
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = ld
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = aC
	c5 = m.Env.PyObject_VectorcallMethod(m, rj, d+256, int32(-2147483647), ld)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < le {
		goto bD
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lf
	if lf != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bD:
	if c5 == 0 {
		goto eM
	}
	lg = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < lg {
		goto an
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = lh
	if lh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
an:
	li = eU + 4
	if li != 28 {
		eU = li
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = 0
	lj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lj {
		goto bE
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lk
	if lk != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bE:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+48))
	rk = m.G5
	if b5 == rk {
		goto k
	}
	ll = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ll {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = ll + 1
eN:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = eV
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = b5
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[286])))
	az = m.Env.PyObject_VectorcallMethod(m, rm, d+256, int32(-2147483647), eV)
	a = m.M
	Fn9800(m, b5)
	a = m.M
	lm = 222
	if az != 0 {
		goto eO
	}
	aD = 0
	aE = lm
	aF = eV
	goto e
k:
	eW = *(*int32)(unsafe.Add(a, uint32(s)+20))
	lx = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < lx {
		goto bF
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = ly
	if ly != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bF:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = c8
	ru = *(*int32)(unsafe.Add(a, uint32(d)+284))
	Fn9800(m, ru)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = c8
	rv = *(*int32)(unsafe.Add(a, uint32(d)+296))
	Fn9800(m, rv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = c8
	rw = *(*int32)(unsafe.Add(a, uint32(d)+292))
	Fn9800(m, rw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = c8
	Fn9940(m, x, ax, aw, ay)
	a = m.M
	e2 = au
	dk = d
	goto ao
bG:
	lr = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lr {
		goto bH
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ls
	if ls != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bH:
	if lq != 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+48))
	lt = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < lt {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = lt + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = c6
	rr = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = rr
	lu = 0
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[291])))
	c7 = m.Env.PyObject_VectorcallMethod(m, rt, d+256, int32(-2147483646), lu)
	a = m.M
	Fn9800(m, c6)
	a = m.M
	if c7 != 0 {
		goto eQ
	}
	aD = 0
	aE = 223
	aF = lu
	goto e
eM:
	lp = 0
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = lp
	aD = lp
	aE = 221
	aF = K
	goto e
eO:
	rn = m.G31
	if az == rn {
		goto bI
	}
	ro = m.G30
	if az == ro {
		goto bI
	}
	rp = m.G5
	if az != rp {
		goto eR
	}
bI:
	rq = m.G31
	lq = base.B2i32(az == rq)
	goto bG
eR:
	ln = 0
	lo = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	if ln <= lo {
		lq = lo
		goto bG
	}
	aD = ln
	aE = lm
	aF = az
	goto e
eQ:
	lv = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < lv {
		goto k
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = lw
	if lw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	goto k
d8:
	eY = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < lN {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = lN + 1
eS:
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if b6 != 0 {
		goto eT
	}
	eZ = 0
bJ:
	b7 = eZ
	b8 = eY
	lQ = aH
	goto d9
eT:
	lO = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lO {
		eZ = b6
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = lO + 1
	eZ = b6
	goto bJ
}
func Fn12947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aP, lL, b, lM, lN, eh, lO, lP, ei, Z, lQ, lR, ej, lS, cQ, lT int32
	var a9, ek, el, lU, lV, lW, em, am, lX, lY, en, ba, eo, ep, b0, an int32
	var lZ, cR, ao, l5, eq, cS, er, cT, es, l6, z, ap, B, l, et, eu int32
	var l7, cU, l8, bb, ev, ew, l9, ma, mb, ex, cV, aq, mc, ey, md, ez int32
	var me, mf, I, ar, eA, eB, eC, mg, cW, mh, bc, eD, eE, mi, mj, mk int32
	var eF, cX, as, ml, eG, mm, eH, mn, mo, C, eI, eJ, eK, mp, cY, mq int32
	var bd, eL, eM, mr, ms, mt, cZ, at, mu, eN, mv, eO, mw, mx, P, eP int32
	var eQ, eR, my, c0, mz, be, eS, eT, mA, mB, mC, eU, c1, eV, au, mD int32
	var eW, mE, eX, mF, mG, av, eY, eZ, e0, aQ, e1, e2, e3, e4, mH, mI int32
	var b1, b2, e5, e6, e7, e8, e9, aR, fa, bf, fb, q, fc, fd, fe, ff int32
	var fg, fh, fi, fj, bg, fk, fl, mJ, fm, mK, fn, mL, mM, Q, b3, fo int32
	var mN, c2, mO, bh, fp, fq, mP, mQ, mR, c3, aw, mS, fr, mT, fs, mU int32
	var mV, ax, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, mW, c4, mX, bi int32
	var fD, fE, mY, mZ, m0, fF, c5, fG, fH, fI, fJ, fK, fL, fM, ay, m1 int32
	var fN, m2, fO, m3, m4, A, c6, fP, fQ, fR, m5, c7, m6, bj, fS, fT int32
	var m7, m8, m9, c8, az, na, fU, nb, fV, nc, nd, b4, fW, fX, fY, ne int32
	var c9, nf, bk, fZ, f0, ng, nh, ni, da, aA, nj, f1, nk, f2, nl, nm int32
	var aa, f3, f4, f5, nn, db, no, bl, f6, f7, np, nq, nr, dc, aB, ns int32
	var f8, nt, f9, nu, nv, aC, ga, gb, dd, gc, gd, ge, gf, nw, nx, de int32
	var df, gg, gh, gi, gj, gk, aS, gl, bm, gm, ny, gn, gp, dg, gq, gr int32
	var dh, gs, gt, gu, gv, b5, gw, gx, gy, nz, nA, b6, r, gz, gA, gB int32
	var ab, gC, nB, nC, gD, gE, b7, gF, nD, gG, b8, gH, gI, bn, nE, nF int32
	var nG, nH, b9, di, gJ, gK, nI, nJ, nK, ca, bo, gL, bp, gM, bq, br int32
	var gN, gO, D, gP, gQ, dj, nL, dk, aT, bs, gR, gS, gT, gU, nM, gV int32
	var gW, nN, nO, nP, cb, gX, nQ, nR, gY, gZ, g0, g1, g2, w, x, g3 int32
	var g4, nS, nT, J, g5, g6, dl, g7, nU, nV, nW, nX, g8, g9, ha, hb int32
	var hc, hd, he, hf, nY, dm, nZ, bt, hg, hh, n0, n1, n2, cc, dn, do int32
	var n3, hi, n4, hj, n5, n6, R, bu, cd, S, hk, hl, hm, n7, n8, hn int32
	var dp, bv, aD, ho, hp, hq, hr, n9, hs, oa, ob, ht, dq, oc, od, oe int32
	var of, ce, dr, ds, cf, hu, hv, hw, hx, hy, hz, hA, aE, og, hB, oh int32
	var hC, oi, oj, T, hD, dt, hE, hF, ok, ol, cg, du, hG, hH, hI, hJ int32
	var hK, hL, hM, bw, om, on, hN, oo, ch, hO, hP, hQ, hR, hS, ci, dv int32
	var hT, hU, aU, aV, hV, cj, ck, hW, hX, bx, by, bz, aW, bA, bB, hY int32
	var hZ, cl, cm, cn, co, h0, h1, h2, n, o, p, cp, h3, h4, U, bC int32
	var bD, h5, cq, h6, h7, h8, cr, h9, ia, ib, ic, id, dw, op, aF, ac int32
	var oq, ie, or, os, ot, ou, ov, dx, ig, dy, ih, ow, ii, dz, ij, ox int32
	var oy, dA, ik, il, cs, im, in, io, ct, ip, iq, ir, is, it, iu, iv int32
	var c, iw, dB, oz, oA, K, ix, iy, iz, oB, oC, oD, oE, iA, iB, iC int32
	var iD, iE, iF, oF, oG, cu, s, iG, iH, aG, iI, oH, oI, iJ, iK, dC int32
	var iL, oJ, iM, cv, iN, iO, bE, oK, oL, oM, oN, dD, dE, iP, iQ, oO int32
	var oP, oQ, dF, cw, iR, bF, iS, bG, bH, iT, E, iU, iV, dG, oR, dH int32
	var aH, bI, iW, iX, iY, dI, oS, iZ, i0, oT, oU, oV, i1, i2, oW, oX int32
	var i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, V, ad, bJ, dJ, je int32
	var oY, dK, oZ, bK, jf, jg, o0, o1, o2, jh, W, o3, ji, o4, jj, o5 int32
	var o6, L, jk, jl, jm, o7, o8, aX, aY, jn, jo, dL, dM, jp, jq, cx int32
	var ae, cy, aI, o9, pa, jr, bL, js, jt, ju, jv, jw, jx, jy, jz, jA int32
	var y, pb, dN, aJ, pc, jB, dO, jC, dP, jD, pd, t, u, v, jE, pe int32
	var jF, pf, jG, pg, ph, aZ, pi, pj, bM, jH, jI, jJ, jK, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, jU, dQ, jV, jW, bN, N, jX, pk, af, O int32
	var pl, jY, pm, pn, po, pp, pq, jZ, dR, j0, dS, dT, j1, j2, dU, j3 int32
	var pr, bO, j4, ps, dV, j5, j6, j7, pt, pu, k, dW, j8, j9, pv, pw int32
	var ka, kb, cz, kc, px, kd, dX, ke, kf, bP, py, pz, pA, pB, kg, kh int32
	var ki, kj, pC, pD, pE, cA, kk, dY, kl, km, kn, dZ, bQ, bR, ko, kp int32
	var F, kq, kr, pF, d0, ag, bS, ks, pG, pH, kt, ku, kv, kw, kx, X int32
	var ah, pI, pJ, ai, pK, ky, pL, kz, pM, pN, Y, kA, kB, kC, pO, pP int32
	var bT, bU, kD, kE, d1, d2, kF, kG, bV, aK, cB, cC, pQ, pR, cD, kH int32
	var kI, kJ, kK, pS, d3, pT, pU, kL, kM, kN, d4, kO, kP, kQ, pV, kR int32
	var kS, pW, pX, pY, kT, H, cE, cF, cG, cH, a0, cI, cJ, kU, kV, kW int32
	var d5, kX, aL, aM, aN, aO, pZ, kY, p0, kZ, p1, p2, G, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, p3, p4, bW, k8, d6, k9, la, lb, d7, lc, ld int32
	var le, lf, lg, lh, li, cK, lj, lk, ll, lm, bX, ln, lo, d8, aj, ak int32
	var al, d9, cL, bY, bZ, cM, d, e, f, g, h, i, j, lp, a1, ea int32
	var eb, ec, ed, ee, a2, a3, a4, cN, lq, lr, cO, ls, lt, cP, lu, lv int32
	var lw, lx, ly, lz, lA, lB, lC, ef, a5, eg, a6, a7, a8, lD, lE, lF int32
	var lG, lH, lI, lJ, lK int32
	_, _, _, _, _, _, _, _, _ = nH, nK, nP, oN, oQ, oV, pB, pE, pY
	aP = 0
	lL = m.G0
	b = lL - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[292])))
	if lN == aP {
		goto ad
	}
	eh = 942
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[293])))
	ei = Fn12922(m, l2, lP)
	a = m.M
	if ei < 0 {
		bY = aP
		bZ = eh
		goto f
	}
	if ei != 0 {
		goto ad
	}
	Z = 0
	lQ = m.G23
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	Fn12692(m, lR, Z, Z, Z)
	a = m.M
	d = b
	e = Z
	f = eh
	g = Z
	h = Z
	i = Z
	j = Z
a:
	lp = 0
	a1 = d
	ea = e
	eb = f
	ec = g
	ed = h
	ee = i
	a2 = j
	a3 = lp
	a4 = lp
ae:
	cN = *(*int32)(unsafe.Add(a, uint32(a1)+188))
	if cN == 0 {
		goto u
	}
	lq = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lq {
		goto u
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lr
	if lr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
u:
	cO = *(*int32)(unsafe.Add(a, uint32(a1)+184))
	if cO == 0 {
		goto v
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ls {
		goto v
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lt
	if lt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
v:
	cP = *(*int32)(unsafe.Add(a, uint32(a1)+180))
	if cP == 0 {
		goto w
	}
	lu = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lu {
		goto w
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lv
	if lv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
w:
	if a2 == 0 {
		goto x
	}
	lw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lw {
		goto x
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lx
	if lx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
x:
	if a4 == 0 {
		goto y
	}
	ly = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ly {
		goto y
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lz
	if lz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
y:
	if a3 == 0 {
		goto z
	}
	lA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lA {
		goto z
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lB
	if lB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
z:
	lC = m.G1
	Fn12702(m, lC+87480, eb, lC+903)
	a = m.M
	ef = a1
	a5 = ea
	eg = 0
	a6 = ec
	a7 = ed
	a8 = ee
af:
	if a5 == 0 {
		goto A
	}
	lD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lD {
		goto A
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lE
	if lE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
A:
	if a6 == 0 {
		goto B
	}
	lF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lF {
		goto B
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lG
	if lG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
B:
	if a7 == 0 {
		goto C
	}
	lH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lH {
		goto C
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lI
	if lI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
C:
	if a8 == 0 {
		goto D
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lJ {
		goto D
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = lK
	if lK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
D:
	m.G0 = ef + 192
	return eg
f:
	cM = 0
	d = b
	e = bY
	f = bZ
	g = cM
	h = cM
	i = cM
	j = cM
	goto a
ad:
	ej = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[294])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[295])))
	lT = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lS, cQ, lT)
	a = m.M
	if a9 == 0 {
		goto bN
	}
	ek = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ek {
		am = a9
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ek + 1
	am = a9
ag:
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[296])))
	en = m.Env.PyObject_HasAttrWithError(m, am, lY)
	a = m.M
	if en != -1 {
		goto bO
	}
	ba = 0
	cE = ba
	cF = ba
	cG = ba
	cH = 944
	a0 = am
	cI = ba
	cJ = ba
E:
	kU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kU {
		goto ah
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kV
	if kV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ah:
	kW = 0
	a1 = b
	ea = cG
	eb = cH
	ec = cI
	ed = cF
	ee = kW
	a2 = kW
	a3 = cJ
	a4 = cE
	goto ae
ai:
	cL = 0
	d = b
	e = aP
	f = 944
	g = cL
	h = cL
	i = cL
	j = cL
	goto a
bN:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto bP
	}
	lU = m.G11
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = m.Env.PyErr_GivenExceptionMatches(m, el, lV)
	a = m.M
	if lW == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	em = Fn12705(m, cQ)
	a = m.M
	if em == 0 {
		goto ai
	}
	am = em
	goto ag
c:
	d9 = 0
	d = b
	e = aj
	f = ak
	g = al
	h = d9
	i = d9
	j = d9
	goto a
i:
	li = *(*int32)(unsafe.Add(a, uint32(an)+92))
	cK = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(li))) = ap
	if cK == 0 {
		goto F
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lj {
		goto F
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lk
	if lk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
F:
	if z == 0 {
		goto G
	}
	ll = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ll {
		goto G
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lm
	if lm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	bX = 0
	if B == bX {
		aj = U
		ak = bC
		al = bX
		goto c
	}
	ln = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ln {
		aj = U
		ak = bC
		al = bX
		goto c
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lo
	if lo != 0 {
		aj = U
		ak = bC
		al = bX
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d8 = 0
	d = b
	e = U
	f = bC
	g = bX
	h = d8
	i = d8
	j = d8
	goto a
aj:
	lh = 0
	d = b
	e = c
	f = 966
	g = V
	h = ad
	i = lh
	j = lh
	goto a
bQ:
	k7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < k7 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = k7 + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l2
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = G
	bW = m.Env.PyObject_VectorcallMethod(m, p4, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bW
	k8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if k8 < 1073741824 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
H:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d7
	if bW == d7 {
		d = b
		e = aL
		f = k0
		g = aM
		h = aN
		i = aO
		j = d7
		goto a
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < lc {
		goto ak
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ld
	if ld != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	le = m.G5
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < lf {
		ef = b
		a5 = aL
		eg = le
		a6 = aM
		a7 = aN
		a8 = aO
		goto af
	}
	lg = m.G5
	*(*int32)(unsafe.Add(a, uint32(lg))) = lf + 1
	ef = b
	a5 = aL
	eg = lg
	a6 = aM
	a7 = aN
	a8 = aO
	goto af
al:
	d = k1
	e = k2
	f = k3
	g = k4
	h = k5
	i = k6
	j = 0
	goto a
j:
	pZ = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[298])))
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(p0)+72))
	if kZ == 0 {
		goto bT
	}
	p1 = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, l0, kY)
	a = m.M
	G = p1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
	k0 = 988
	if G != 0 {
		goto bQ
	}
	k1 = b
	k2 = aL
	k3 = k0
	k4 = aM
	k5 = aN
	k6 = aO
	goto al
k:
	kX = 0
	aL = c
	aM = kX
	aN = kX
	aO = jS
	goto j
am:
	d5 = 0
	Fn12832(m, y, u, v, t)
	a = m.M
	d = b
	e = c
	f = bN
	g = d5
	h = d5
	i = N
	j = d5
	goto a
bO:
	eo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eo {
		goto an
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ep
	if ep != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
an:
	if en == 0 {
		goto bV
	}
	b0 = b + 144 | 4
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(an)+92))
	cR = lZ
bW:
	ao = *(*int32)(unsafe.Add(a, uint32(cR)))
	if ao == 0 {
		goto bX
	}
	l5 = m.G5
	if ao != l5 {
		goto bY
	}
bX:
	eq = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if eq != 0 {
		cR = eq
		goto bW
	}
	cS = 0
	z = cS
	ap = cS
	B = cS
bZ:
	l = 0
b0:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = et
	eu = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[294])))
	cU = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[295])))
	l8 = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, l7, cU, l8)
	a = m.M
	if bb == et {
		goto b1
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ev {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ev + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bb
	aq = bb
b3:
	mc = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[296])))
	md = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if ez == 0 {
		goto b4
	}
	me = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, aq, ey)
	a = m.M
	I = me
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = I
	ar = 952
	if I != 0 {
		goto b6
	}
	n = ar
	o = 0
	p = l
b:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cp == 0 {
		goto I
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < h3 {
		goto I
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = h4
	if h4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
I:
	U = p
	bC = n
	bD = o
b7:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h5
	cq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cq == h5 {
		goto J
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < h6 {
		goto J
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = h7
	if h7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
J:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h8
	cr = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cr == h8 {
		goto K
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < h9 {
		goto K
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ia
	if ia != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
K:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ib
	if bD == ib {
		goto L
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ic {
		goto L
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = id
	if id != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
L:
	dw = *(*int32)(unsafe.Add(a, uint32(an)+88))
	op = m.G86
	if dw == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(op)))
	if aF != ac {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = 0
	cs = dw
b9:
	im = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < im {
		goto M
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = in
	if in != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
M:
	io = *(*int32)(unsafe.Add(a, uint32(an)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(io))) = ap
	if ct == 0 {
		goto N
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ip {
		goto N
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iq
	if iq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
N:
	if z == 0 {
		goto O
	}
	ir = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ir {
		goto O
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = is
	if is != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	if B == 0 {
		c = U
		goto d
	}
	it = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < it {
		c = U
		goto d
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iu
	if iu != 0 {
		c = U
		goto d
	}
	iv = U
ca:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = iv
d:
	iw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iw {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iw + 1
cb:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dB
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	K = m.Env.PyObject_VectorcallMethod(m, oA, b+144, int32(-2147483647), dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = K
	ix = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ix {
		goto ao
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = iy
	if iy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
ao:
	iz = 963
	if K == 0 {
		aj = c
		ak = iz
		al = dB
		goto c
	}
	oB = m.G31
	if K == oB {
		goto ap
	}
	oC = m.G30
	if K == oC {
		goto ap
	}
	oD = m.G5
	if K != oD {
		goto cc
	}
ap:
	oE = m.G31
	iC = base.B2i32(K == oE)
cd:
	iD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iD {
		goto aq
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iE
	if iE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	if iC == 0 {
		goto ce
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iF {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iF + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	cu = 0
	s = m.Env.PyObject_VectorcallMethod(m, oG, b+144, int32(-2147483645), cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = s
	iG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iG {
		goto ar
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iH
	if iH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ar:
	aG = 965
	if s == 0 {
		aj = c
		ak = aG
		al = cu
		goto c
	}
	iI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	oH = m.G21
	if iI == oH {
		goto cg
	}
	oI = m.G20
	if iI != oI {
		goto ch
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if iJ != 2 {
		bE = iJ
		goto as
	}
	iK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < iL {
		iM = iK
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = iL + 1
	oJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	iM = oJ
ci:
	cv = *(*int32)(unsafe.Add(a, uint32(iM)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iN {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = iN + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cv
	bG = dC
	bH = cv
at:
	iT = *(*int32)(unsafe.Add(a, uint32(s)))
	if iT <= 1073741823 {
		goto ck
	}
	V = bG
	ad = bH
	bJ = b + 184
l:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dJ
	je = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[294])))
	dK = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[301])))
	oZ = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, oY, dK, oZ)
	a = m.M
	if bK == dJ {
		goto cl
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jf {
		W = bK
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = jf + 1
	W = bK
au:
	o3 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[302])))
	o4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(o4)+72))
	if jj == 0 {
		goto cm
	}
	o5 = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, W, ji)
	a = m.M
	L = o5
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = L
	jk = 966
	if L != 0 {
		goto co
	}
	d = b
	e = c
	f = jk
	g = V
	h = ad
	i = 0
	j = W
	goto a
av:
	kP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kP {
		goto aw
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kQ
	if kQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	pV = Fn12861(m)
	a = m.M
	if pV != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kO
	kR = m.G1
	if ag != 0 {
		goto cq
	}
	kS = 30796
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kR + kS
	pW = m.G25
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, kR+60307, b+80)
	a = m.M
cp:
	Fn12832(m, y, u, v, t)
	a = m.M
	kT = 975
	H = 0
	if ag == H {
		a1 = b
		ea = c
		eb = kT
		ec = H
		ed = H
		ee = H
		a2 = H
		a3 = H
		a4 = H
		goto ae
	}
	cE = H
	cF = H
	cG = c
	cH = kT
	a0 = ag
	cI = H
	cJ = H
	goto E
ax:
	d4 = 0
	d = b
	e = kL
	f = kM
	g = d4
	h = d4
	i = d4
	j = kN
	goto a
ay:
	n = 952
	o = h2
	p = l
	goto b
az:
	h0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < h0 {
		n = cl
		o = cn
		p = co
		goto b
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = h1
	if h1 != 0 {
		n = cl
		o = cn
		p = co
		goto b
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	n = cl
	o = cn
	p = co
	goto b
m:
	hY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hY {
		goto aA
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hZ
	if hZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aA:
	if bz == 0 {
		n = by
		o = bA
		p = bB
		goto b
	}
	cl = by
	cm = bz
	cn = bA
	co = bB
	goto az
g:
	n = bx
	o = bg
	p = q
	goto b
n:
	hW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hW {
		bx = b3
		goto g
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hX
	if hX != 0 {
		bx = b3
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	bx = b3
	goto g
o:
	n = ck
	o = A
	p = q
	goto b
aB:
	ck = 957
	goto o
P:
	cl = 957
	cm = aa
	cn = A
	co = q
	goto az
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l0
	gy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gy {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gy + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	b6 = 0
	r = m.Env.PyObject_VectorcallMethod(m, nA, b+144, int32(-2147483645), b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = r
	gz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gz {
		goto aC
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gA
	if gA != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aC:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gB
	ab = 981
	if r == gB {
		bY = b6
		bZ = ab
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nB = m.G21
	if gC == nB {
		goto ct
	}
	nC = m.G20
	if gC != nC {
		goto cu
	}
	gD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gD != 2 {
		bn = gD
		goto aD
	}
	gE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gF {
		gG = gE
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gF + 1
	nD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gG = nD
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gH {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = gH + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b8
	bq = b7
	br = b8
aE:
	gN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gN {
		w = bq
		x = br
		goto p
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gO
	if gO == 0 {
		g0 = r
		g1 = bq
		g2 = br
		goto aF
	}
	w = bq
	x = br
p:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l1
	g3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g3 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g3 + 1
cx:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g4
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	J = m.Env.PyObject_VectorcallMethod(m, nT, b+144, int32(-2147483647), g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = J
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g5 {
		goto aG
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g6
	if g6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aG:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dl
	g7 = 982
	if J == dl {
		aU = dl
		aV = g7
		goto e
	}
	nU = m.G31
	if J == nU {
		goto aH
	}
	nV = m.G30
	if J == nV {
		goto aH
	}
	nW = m.G5
	if J != nW {
		goto cy
	}
aH:
	nX = m.G31
	ha = base.B2i32(J == nX)
cz:
	hb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hb {
		goto aI
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hc
	if hc != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aI:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hd
	if ha == hd {
		goto cA
	}
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = he
	hf = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[294])))
	dm = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[301])))
	nZ = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, nY, dm, nZ)
	a = m.M
	if bt == he {
		goto cB
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hg {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hg + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bt
	aE = bt
cD:
	og = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[302])))
	oh = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(oh)+72))
	if hC == 0 {
		goto cE
	}
	oi = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, aE, hB)
	a = m.M
	T = oi
cF:
	hD = 983
	if T != 0 {
		goto cG
	}
	dt = 0
	d = b
	e = dt
	f = hD
	g = w
	h = dt
	i = x
	j = dt
	goto a
bY:
	er = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < er {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = er + 1
cH:
	cT = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	es = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < es {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = es + 1
cI:
	l6 = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	z = cT
	ap = ao
	B = l6
	goto bZ
b1:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto aJ
	}
	l9 = m.G11
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.Env.PyErr_GivenExceptionMatches(m, ew, ma)
	a = m.M
	if mb != 0 {
		goto cJ
	}
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ex
	h2 = ex
	goto ay
aJ:
	cV = Fn12705(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cV
	if cV != 0 {
		aq = cV
		goto b3
	}
	n = 952
	o = 0
	p = l
	goto b
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
b4:
	mf = m.Env.PyObject_GetAttr(m, aq, ey)
	a = m.M
	I = mf
	goto b5
b6:
	eA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eA {
		goto aK
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eB
	if eB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aK:
	eC = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[294])))
	cW = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[295])))
	mh = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, mg, cW, mh)
	a = m.M
	if bc == 0 {
		goto cK
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eD {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eD + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bc
	as = bc
cM:
	ml = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[303])))
	mm = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if eH == 0 {
		goto cN
	}
	mn = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, as, eG)
	a = m.M
	C = mn
cO:
	if C != 0 {
		goto cP
	}
	n = ar
	o = 0
	p = l
	goto b
cK:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto aL
	}
	mi = m.G11
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_GivenExceptionMatches(m, eE, mj)
	a = m.M
	if mk != 0 {
		goto cQ
	}
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eF
	n = ar
	o = eF
	p = l
	goto b
aL:
	cX = Fn12705(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cX
	if cX != 0 {
		as = cX
		goto cM
	}
	n = ar
	o = 0
	p = l
	goto b
cQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
cN:
	mo = m.Env.PyObject_GetAttr(m, as, eG)
	a = m.M
	C = mo
	goto cO
cP:
	eI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eI {
		goto aM
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eJ
	if eJ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aM:
	eK = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[294])))
	cY = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[295])))
	mq = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, mp, cY, mq)
	a = m.M
	if bd == 0 {
		goto cR
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eL {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eL + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bd
	at = bd
cT:
	mu = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[304])))
	mv = *(*int32)(unsafe.Add(a, uint32(at)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(mv)+72))
	if eO == 0 {
		goto cU
	}
	mw = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, at, eN)
	a = m.M
	P = mw
cV:
	if P == 0 {
		n = ar
		o = C
		p = l
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eP {
		goto aN
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eQ
	if eQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	eR = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[294])))
	c0 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[295])))
	mz = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, my, c0, mz)
	a = m.M
	if be == 0 {
		goto cW
	}
	eS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eS {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eS + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = be
	au = be
cY:
	mD = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[305])))
	mE = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if eX == 0 {
		goto cZ
	}
	mF = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, au, eW)
	a = m.M
	av = mF
c0:
	eY = 952
	if av != 0 {
		goto c1
	}
	by = eY
	bz = 0
	aW = P
	bA = C
	bB = l
	goto m
cR:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto aO
	}
	mr = m.G11
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = m.Env.PyErr_GivenExceptionMatches(m, eM, ms)
	a = m.M
	if mt != 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	n = ar
	o = C
	p = l
	goto b
aO:
	cZ = Fn12705(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cZ
	if cZ == 0 {
		n = ar
		o = C
		p = l
		goto b
	}
	at = cZ
	goto cT
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cU:
	mx = m.Env.PyObject_GetAttr(m, at, eN)
	a = m.M
	P = mx
	goto cV
cW:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto aP
	}
	mA = m.G11
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_GivenExceptionMatches(m, eT, mB)
	a = m.M
	if mC != 0 {
		goto c3
	}
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eU
	eV = eU
c4:
	by = 952
	bz = eV
	aW = P
	bA = C
	bB = l
	goto m
aP:
	c1 = Fn12705(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c1
	if c1 != 0 {
		au = c1
		goto cY
	}
	eV = 0
	goto c4
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cZ:
	mG = m.Env.PyObject_GetAttr(m, au, eW)
	a = m.M
	av = mG
	goto c0
c1:
	eZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eZ {
		goto aQ
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e0
	if e0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aQ:
	aQ = Fn12948(m, P, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aQ
	if aQ == 0 {
		by = eY
		bz = av
		aW = P
		bA = C
		bB = l
		goto m
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e1 {
		goto aR
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e2
	if e2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aR:
	e3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e3 {
		goto aS
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e4
	if e4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aS:
	mH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mI = m.G43
	if mH == mI {
		goto c5
	}
	e9 = b0
	aR = 0
	fa = -2147483645
	bf = I
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	fb = 0
	q = Fn12691(m, bf, e9, fa, fb)
	a = m.M
	if aR == fb {
		goto Q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fc {
		goto Q
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fd
	if fd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fe {
		goto aT
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ff
	if ff != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aT:
	fg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fg {
		goto aU
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fh
	if fh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fi {
		goto aV
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fj
	if fj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aV:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bg
	if q == bg {
		h2 = bg
		goto ay
	}
	if l == 0 {
		goto R
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fk {
		goto R
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fl
	if fl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	mJ = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[306])))
	mK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if fn == 0 {
		goto c7
	}
	mL = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, q, fm)
	a = m.M
	Q = mL
c8:
	b3 = 956
	if Q == 0 {
		bx = b3
		goto g
	}
	fo = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[294])))
	c2 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[295])))
	mO = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, mN, c2, mO)
	a = m.M
	if bh == 0 {
		goto c9
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fp {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fp + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bh
	aw = bh
db:
	mS = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[307])))
	mT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if fs == 0 {
		goto dc
	}
	mU = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, aw, fr)
	a = m.M
	ax = mU
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ax
	if ax == 0 {
		goto n
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ft {
		goto aW
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fu
	if fu != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aW:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fv
	fw = Fn12842(m, Q, ax)
	a = m.M
	if fw < fv {
		goto n
	}
	fx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fx {
		goto aX
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fy
	if fy != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aX:
	fz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fz {
		goto aY
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fA
	if fA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aY:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fB
	if fw == fB {
		goto de
	}
	fC = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[294])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[295])))
	mX = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, mW, c4, mX)
	a = m.M
	if bi == 0 {
		goto df
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fD {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fD + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bi
	ay = bi
dh:
	m1 = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[296])))
	m2 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if fO == 0 {
		goto di
	}
	m3 = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, ay, fN)
	a = m.M
	A = m3
dj:
	c6 = 957
	if A == 0 {
		bx = c6
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fP {
		goto aZ
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fQ
	if fQ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aZ:
	fR = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[294])))
	c7 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[295])))
	m6 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, m5, c7, m6)
	a = m.M
	if bj == 0 {
		goto dk
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fS {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fS + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bj
	az = bj
dm:
	na = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[303])))
	nb = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if fV == 0 {
		goto dn
	}
	nc = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, az, fU)
	a = m.M
	b4 = nc
do:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b4
	if b4 != 0 {
		goto dp
	}
	U = q
	bC = 957
	bD = A
	goto b7
c5:
	b1 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < e5 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = e5 + 1
dq:
	e6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < e6 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = e6 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b2
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto a0
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a0:
	e9 = b + 144
	aR = b1
	fa = 4
	bf = b2
	goto c6
c7:
	mM = m.Env.PyObject_GetAttr(m, q, fm)
	a = m.M
	Q = mM
	goto c8
c9:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto a1
	}
	mP = m.G11
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_GivenExceptionMatches(m, fq, mQ)
	a = m.M
	if mR != 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	goto n
a1:
	c3 = Fn12705(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c3
	if c3 == 0 {
		goto n
	}
	aw = c3
	goto db
ds:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
dc:
	mV = m.Env.PyObject_GetAttr(m, aw, fr)
	a = m.M
	ax = mV
	goto dd
de:
	if z == 0 {
		goto S
	}
	fH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fH {
		goto S
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fI
	if fI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	if ap == 0 {
		goto T
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fJ {
		goto T
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fK
	if fK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	if B == 0 {
		c = q
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fL {
		c = q
		goto d
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fM
	if fM == 0 {
		iv = q
		goto ca
	}
	c = q
	goto d
df:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto a2
	}
	mY = m.G11
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_GivenExceptionMatches(m, fE, mZ)
	a = m.M
	if m0 != 0 {
		goto dt
	}
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fF
	fG = fF
du:
	n = 957
	o = fG
	p = q
	goto b
a2:
	c5 = Fn12705(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c5
	if c5 != 0 {
		ay = c5
		goto dh
	}
	fG = bg
	goto du
dt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
di:
	m4 = m.Env.PyObject_GetAttr(m, ay, fN)
	a = m.M
	A = m4
	goto dj
dk:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto a3
	}
	m7 = m.G11
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_GivenExceptionMatches(m, fT, m8)
	a = m.M
	if m9 != 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	ck = c6
	goto o
a3:
	c8 = Fn12705(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c8
	if c8 == 0 {
		ck = c6
		goto o
	}
	az = c8
	goto dm
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
dn:
	nd = m.Env.PyObject_GetAttr(m, az, fU)
	a = m.M
	b4 = nd
	goto do
dp:
	fW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fW {
		goto a4
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fX
	if fX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a4:
	fY = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[294])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[295])))
	nf = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, ne, c9, nf)
	a = m.M
	if bk == 0 {
		goto dw
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fZ {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fZ + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bk
	aA = bk
dy:
	nj = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[308])))
	nk = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(nk)+72))
	if f2 == 0 {
		goto dz
	}
	nl = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, aA, f1)
	a = m.M
	aa = nl
dA:
	if aa == 0 {
		goto aB
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < f3 {
		goto a5
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = f4
	if f4 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a5:
	f5 = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[294])))
	db = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[295])))
	no = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, nn, db, no)
	a = m.M
	if bl == 0 {
		goto dB
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f6 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = f6 + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bl
	aB = bl
dD:
	ns = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[309])))
	nt = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(nt)+72))
	if f9 == 0 {
		goto dE
	}
	nu = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, aB, f8)
	a = m.M
	aC = nu
dF:
	if aC == 0 {
		goto P
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ga {
		goto a6
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gb
	if gb != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a6:
	dd = Fn12948(m, aa, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dd
	if dd != 0 {
		goto dG
	}
	by = 957
	bz = aa
	aW = aC
	bA = A
	bB = q
	goto m
dw:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto a7
	}
	ng = m.G11
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_GivenExceptionMatches(m, f0, nh)
	a = m.M
	if ni != 0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	ck = 957
	goto o
a7:
	da = Fn12705(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = da
	if da == 0 {
		goto aB
	}
	aA = da
	goto dy
dH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
dz:
	nm = m.Env.PyObject_GetAttr(m, aA, f1)
	a = m.M
	aa = nm
	goto dA
dB:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto a8
	}
	np = m.G11
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_GivenExceptionMatches(m, f7, nq)
	a = m.M
	if nr != 0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	goto P
a8:
	dc = Fn12705(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dc
	if dc == 0 {
		goto P
	}
	aB = dc
	goto dD
dI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
dE:
	nv = m.Env.PyObject_GetAttr(m, aB, f8)
	a = m.M
	aC = nv
	goto dF
dG:
	gc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gc {
		goto a9
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gd
	if gd != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a9:
	ge = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ge {
		goto ba
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gf
	if gf != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ba:
	nw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nx = m.G43
	if nw == nx {
		goto dJ
	}
	gk = b0
	aS = 0
	gl = -2147483645
	bm = A
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	gm = 0
	ny = Fn12691(m, bm, gk, gl, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ny
	if aS == gm {
		goto U
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gn {
		goto U
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gp
	if gp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
U:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	gq = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gq {
		goto bb
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = gr
	if gr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(b)+180))
	gs = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < gs {
		goto bc
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = gt
	if gt != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	gu = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gu {
		goto bd
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gv
	if gv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bd:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if b5 != 0 {
		goto dL
	}
	n = 957
	o = 0
	p = q
	goto b
dJ:
	de = *(*int32)(unsafe.Add(a, uint32(A)+8))
	df = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gg {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gg + 1
dM:
	gh = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gh {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gh + 1
dN:
	gi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gi {
		goto be
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gj
	if gj != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
be:
	gk = b + 144
	aS = df
	gl = 4
	bm = de
	goto dK
dL:
	gw = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gw {
		goto bf
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gx
	if gx != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	l = q
	goto b0
aF:
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
	w = g1
	x = g2
	goto p
cu:
	D = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if D == 0 {
		bY = b6
		bZ = ab
		goto f
	}
	gP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gP {
		goto bg
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gQ
	if gQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bg:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dj
	nL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(nL)+112))
	aT = m.T0[dk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aT
	if aT == dj {
		gR = dj
		goto dO
	}
	bs = m.T0[dk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bs
	if bs != 0 {
		goto dP
	}
	gR = 1
dO:
	gS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gS {
		goto bh
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gT
	if gT != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bh:
	gU = 0
	nM = Fn12861(m)
	a = m.M
	if nM != 0 {
		bY = gU
		bZ = ab
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gR
	gV = m.G1
	if aT != 0 {
		goto dQ
	}
	gW = 30796
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gV + gW
	nN = m.G25
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = m.Env.PyErr_Format(m, nO, gV+60307, b+32)
	a = m.M
	cb = 0
	d = b
	e = gU
	f = ab
	g = cb
	h = cb
	i = cb
	j = cb
	goto a
dS:
	bo = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bo
	gL = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gL {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gL + 1
dT:
	bp = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bp
	gM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gM {
		bq = bo
		br = bp
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gM + 1
	bq = bo
	br = bp
	goto aE
aD:
	if bn < 3 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	nE = m.G1
	nF = m.G25
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_Format(m, nG, nE+124907, b)
	a = m.M
	b9 = 0
	d = b
	e = b6
	f = ab
	g = b9
	h = b9
	i = b9
	j = b9
	goto a
ct:
	gI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gI == 2 {
		goto dS
	}
	bn = gI
	goto aD
dU:
	di = 0
	if bn < di {
		bY = di
		bZ = ab
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bn
	gJ = m.G1
	if bn == 1 {
		goto dV
	}
	gK = 30796
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gJ + gK
	nI = m.G25
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, gJ+60307, b+16)
	a = m.M
	ca = 0
	d = b
	e = di
	f = ab
	g = ca
	h = ca
	i = ca
	j = ca
	goto a
dV:
	gK = 125401
	goto dW
dP:
	gX = 0
	nQ = m.T0[dk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	nR = Fn12864(m, nQ)
	a = m.M
	if nR < gX {
		kL = gX
		kM = ab
		kN = D
		goto ax
	}
	gY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gY {
		w = aT
		x = bs
		goto p
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gZ
	if gZ != 0 {
		w = aT
		x = bs
		goto p
	}
	g0 = D
	g1 = aT
	g2 = bs
	goto aF
dQ:
	gW = 125401
	goto dR
q:
	aL = 0
	aM = w
	aN = cj
	aO = x
	goto j
e:
	hV = 0
	d = b
	e = aU
	f = aV
	g = w
	h = hV
	i = x
	j = hV
	goto a
cy:
	g8 = 0
	g9 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if g9 < g8 {
		aU = g8
		aV = g7
		goto e
	}
	ha = g9
	goto cz
cA:
	n3 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[310])))
	n4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(n4)+72))
	if hj == 0 {
		goto dX
	}
	n5 = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, l1, hi)
	a = m.M
	R = n5
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = R
	bu = 986
	cd = 0
	if R == cd {
		aU = cd
		aV = bu
		goto e
	}
	S = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if S == 0 {
		aU = cd
		aV = bu
		goto e
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < hk {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hk + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = l3
	hl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hl {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hl + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = w
	hm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hm {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hm + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = x
	n7 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	n8 = m.G21
	if n7 != n8 {
		goto d2
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < hn {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = hn + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l4
	bv = l4
d4:
	aD = m.Env.PyNumber_Add(m, S, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aD
	if aD == 0 {
		goto bi
	}
	ho = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ho {
		goto bj
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hp
	if hp != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bj:
	hq = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hq {
		goto bk
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hr
	if hr != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bk:
	n9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(n9)+64))
	if hs == 0 {
		goto d5
	}
	oa = m.G1
	ob = m.Env.Py_EnterRecursiveCall(m, oa+19531)
	a = m.M
	if ob != 0 {
		goto V
	}
	ht = 0
	dq = m.T0[hs].(func(*base.Module, int32, int32, int32) int32)(m, R, aD, ht)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dq == ht {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dq
	cf = dq
d7:
	hu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hu {
		goto bl
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hv
	if hv != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	hw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hw {
		goto bm
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hx
	if hx != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	hy = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hy {
		goto bn
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hz
	if hz != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bn:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hA
	cj = hA
	goto q
cB:
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh == 0 {
		goto bo
	}
	n0 = m.G11
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = m.Env.PyErr_GivenExceptionMatches(m, hh, n1)
	a = m.M
	if n2 != 0 {
		goto d8
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cc
	d = b
	e = cc
	f = 983
	g = w
	h = cc
	i = x
	j = cc
	goto a
bo:
	dn = Fn12705(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dn
	if dn != 0 {
		aE = dn
		goto cD
	}
	do = 0
	d = b
	e = do
	f = 983
	g = w
	h = do
	i = x
	j = do
	goto a
d8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
dX:
	n6 = m.Env.PyObject_GetAttr(m, l1, hi)
	a = m.M
	R = n6
	goto dY
d5:
	dr = 0
	ds = m.Env.PyObject_Call(m, R, aD, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ds
	if ds == dr {
		aU = dr
		aV = bu
		goto e
	}
	cf = ds
	goto d7
V:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ce
	d = b
	e = ce
	f = bu
	g = w
	h = ce
	i = x
	j = ce
	goto a
d6:
	oc = m.Env.PyErr_Occurred(m)
	a = m.M
	if oc != 0 {
		goto V
	}
	od = m.G1
	oe = m.G12
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	m.Env.PyErr_SetString(m, of, od+56327)
	a = m.M
	goto V
bi:
	d = b
	e = cd
	f = bu
	g = w
	h = 0
	i = x
	j = S
	goto a
d2:
	dp = m.Env.PySequence_Tuple(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dp
	if dp == 0 {
		goto bi
	}
	bv = dp
	goto d4
cE:
	oj = m.Env.PyObject_GetAttr(m, aE, hB)
	a = m.M
	T = oj
	goto cF
cG:
	hE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hE {
		goto bp
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hF
	if hF != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	ok = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ol = m.G43
	if ok == ol {
		goto d9
	}
	hK = -2147483645
	hL = 0
	hM = b + 144 | 4
	bw = T
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hL
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l1
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = on
	hN = 0
	oo = Fn12691(m, bw, hM, hK, hN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = oo
	ch = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ch == hN {
		goto W
	}
	hO = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hO {
		goto W
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hP
	if hP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
W:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hR {
		goto bq
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hS
	if hS != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bq:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ci == 0 {
		aU = hQ
		aV = hD
		goto e
	}
	dv = 0
	hT = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hT {
		cj = dv
		goto q
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = hU
	if hU != 0 {
		cj = dv
		goto q
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	cj = dv
	goto q
d9:
	cg = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cg
	du = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hG {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hG + 1
eb:
	hH = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hH {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hH + 1
ec:
	hI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hI {
		goto br
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hJ
	if hJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
br:
	hK = 4
	hL = cg
	hM = b + 144
	bw = du
	goto ea
b8:
	oq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(oq)+84))
	if ie&67108864 == 0 {
		goto ed
	}
	or = Fn12829(m, aF, ac)
	a = m.M
	dA = or
bs:
	if dA == 0 {
		goto i
	}
bt:
	ik = *(*int32)(unsafe.Add(a, uint32(an)+88))
	il = 0
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = il
	if ik == il {
		goto M
	}
	cs = ik
	goto b9
ed:
	os = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ot = *(*int32)(unsafe.Add(a, uint32(os)+84))
	if -1 < ot {
		goto r
	}
	if -1 < ie {
		goto r
	}
	ou = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if ou&1073741824 == 0 {
		goto r
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+87)))
	if ov&64 == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aF)+172))
	if dx == 0 {
		goto ee
	}
	ig = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	if ig < 1 {
		goto i
	}
	dy = dx + 16
	ih = ig
ef:
	ow = *(*int32)(unsafe.Add(a, uint32(dy)))
	if ow == ac {
		goto bt
	}
	ii = ih + -1
	if ii == 0 {
		goto i
	}
	dy = dy + 4
	ih = ii
	goto ef
r:
	oy = m.Env.PyErr_GivenExceptionMatches(m, aF, ac)
	a = m.M
	dA = oy
	goto bs
ee:
	dz = aF
eg:
	if dz == 0 {
		goto eh
	}
	ij = *(*int32)(unsafe.Add(a, uint32(dz)+128))
	if ij != ac {
		dz = ij
		goto eg
	}
	goto bt
eh:
	ox = m.G14
	dA = base.B2i32(ac == ox)
	goto bs
cc:
	iA = 0
	iB = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if iB < iA {
		aj = c
		ak = iz
		al = iA
		goto c
	}
	iC = iB
	goto cd
ce:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pb = *(*int32)(unsafe.Add(a, uint32(y)+92))
	dN = pb
ei:
	aJ = *(*int32)(unsafe.Add(a, uint32(dN)))
	if aJ == 0 {
		goto ej
	}
	pc = m.G5
	if aJ != pc {
		goto ek
	}
ej:
	jB = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	if jB != 0 {
		dN = jB
		goto ei
	}
	dO = 0
	t = dO
	u = dO
	v = dO
el:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l1
	jE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jE {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jE + 1
em:
	pe = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[312])))
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(pf)+72))
	if jG == 0 {
		goto en
	}
	pg = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, l0, jF)
	a = m.M
	aZ = pg
eo:
	if aZ == 0 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[310])))
	bM = m.Env.PyObject_VectorcallMethod(m, pj, b+144, int32(-2147483642), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bM
	jH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jH {
		goto bu
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = jI
	if jI != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bu:
	jJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jJ {
		goto bv
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jK
	if jK != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if bM != 0 {
		goto eq
	}
	bN = 970
X:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N
	jX = *(*int32)(unsafe.Add(a, uint32(y)+88))
	pk = m.G6
	if jX == N {
		goto am
	}
	af = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	O = *(*int32)(unsafe.Add(a, uint32(pk)))
	if af == O {
		goto er
	}
	pl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(pl)+84))
	if jY&67108864 == 0 {
		goto es
	}
	pm = Fn12829(m, af, O)
	a = m.M
	dV = pm
bw:
	if dV == 0 {
		goto am
	}
er:
	j5 = m.G1
	Fn12702(m, j5+87480, bN, j5+903)
	a = m.M
	Fn12840(m, y, b+184, b+180, b+188)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j6 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j6 + 1
et:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	j7 = 0
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[300])))
	k = m.Env.PyObject_VectorcallMethod(m, pu, b+144, int32(-2147483645), j7)
	a = m.M
	Fn12674(m, l0)
	a = m.M
	dW = 975
	if k != 0 {
		goto eu
	}
	j8 = 0
	Fn12832(m, y, u, v, t)
	a = m.M
	d = b
	e = c
	f = dW
	g = j8
	h = j7
	i = N
	j = j8
	goto a
bx:
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
	V = jb
	ad = jc
	bJ = jd
	goto l
ck:
	i8 = iT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i8
	i9 = b + 184
	if i8 != 0 {
		V = bG
		ad = bH
		bJ = i9
		goto l
	}
	ja = s
	jb = bG
	jc = bH
	jd = i9
	goto bx
ch:
	E = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = E
	if E == 0 {
		aj = c
		ak = aG
		al = cu
		goto c
	}
	iU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iU {
		goto by
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iV
	if iV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
by:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dG
	oR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(oR)+112))
	aH = m.T0[dH].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if aH == dG {
		iW = dG
		goto ev
	}
	bI = m.T0[dH].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	if bI != 0 {
		goto ew
	}
	iW = 1
ev:
	iX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iX {
		goto bz
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iY
	if iY != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bz:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dI
	oS = Fn12861(m)
	a = m.M
	if oS != 0 {
		i3 = dI
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iW
	iZ = m.G1
	if aH != 0 {
		goto ex
	}
	i0 = 30796
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iZ + i0
	oT = m.G25
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = m.Env.PyErr_Format(m, oU, iZ+60307, b+128)
	a = m.M
	i1 = 0
	d = b
	e = c
	f = aG
	g = dI
	h = i1
	i = i1
	j = aH
	goto a
ez:
	cw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	iR = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iR {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = iR + 1
eA:
	bF = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bF
	iS = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iS {
		bG = cw
		bH = bF
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iS + 1
	bG = cw
	bH = bF
	goto at
as:
	if bE < 3 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	oK = m.G1
	oL = m.G25
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = m.Env.PyErr_Format(m, oM, oK+124907, b+96)
	a = m.M
	dD = 0
	d = b
	e = c
	f = aG
	g = cu
	h = dD
	i = dD
	j = dD
	goto a
cg:
	iO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if iO == 2 {
		goto ez
	}
	bE = iO
	goto as
eB:
	dE = 0
	if bE < dE {
		aj = c
		ak = aG
		al = dE
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bE
	iP = m.G1
	if bE == 1 {
		goto eC
	}
	iQ = 30796
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iP + iQ
	oO = m.G25
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oQ = m.Env.PyErr_Format(m, oP, iP+60307, b+112)
	a = m.M
	dF = 0
	d = b
	e = c
	f = aG
	g = dE
	h = dF
	i = dF
	j = dF
	goto a
eC:
	iQ = 125401
	goto eD
eE:
	i5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if i5 <= 1073741823 {
		goto eF
	}
	V = aH
	ad = bI
	bJ = b + 188
	goto l
bA:
	i4 = 0
	d = b
	e = c
	f = aG
	g = i3
	h = i4
	i = i4
	j = aH
	goto a
ew:
	i2 = 0
	oW = m.T0[dH].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	oX = Fn12864(m, oW)
	a = m.M
	if i2 <= oX {
		goto eE
	}
	i3 = i2
	goto bA
ex:
	i0 = 125401
	goto ey
eF:
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = i6
	i7 = b + 188
	if i6 == 0 {
		ja = E
		jb = aH
		jc = bI
		jd = i7
		goto bx
	}
	V = aH
	ad = bI
	bJ = i7
	goto l
cl:
	jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if jg == 0 {
		goto eG
	}
	o0 = m.G11
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = m.Env.PyErr_GivenExceptionMatches(m, jg, o1)
	a = m.M
	if o2 == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eG:
	jh = Fn12705(m, dK)
	a = m.M
	if jh == 0 {
		goto aj
	}
	W = jh
	goto au
cm:
	o6 = m.Env.PyObject_GetAttr(m, W, ji)
	a = m.M
	L = o6
	goto cn
co:
	jl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jl {
		goto bB
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jm
	if jm != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bB:
	o7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	o8 = m.G43
	if o7 == o8 {
		goto eH
	}
	cx = -2147483645
	ae = 0
	cy = b0
	aI = L
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l1
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = pa
	jr = 0
	bL = Fn12691(m, aI, cy, cx, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bL
	if ae == jr {
		goto Z
	}
	js = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < js {
		goto Z
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jt
	if jt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Z:
	ju = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jv {
		goto bC
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jw
	if jw != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bC:
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jx
	if bL == jx {
		k1 = b
		k2 = c
		k3 = jk
		k4 = V
		k5 = ad
		k6 = ju
		goto al
	}
	jy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jy {
		goto bD
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jz
	if jz != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bD:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jA
	aL = c
	aM = V
	aN = ad
	aO = jA
	goto j
eH:
	aX = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(L)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jn {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = jn + 1
eI:
	jo = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jo {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = jo + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aY
	dL = 4
	dM = b + 144
	jp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jp {
		cx = dL
		ae = aX
		cy = dM
		aI = aY
		goto Y
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jq
	if jq != 0 {
		cx = dL
		ae = aX
		cy = dM
		aI = aY
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	cx = dL
	ae = aX
	cy = dM
	aI = aY
	goto Y
ek:
	jC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jC {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jC + 1
eK:
	dP = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < jD {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = jD + 1
eL:
	pd = m.Env.PyException_GetTraceback(m, aJ)
	a = m.M
	t = pd
	u = dP
	v = aJ
	goto el
en:
	ph = m.Env.PyObject_GetAttr(m, l0, jF)
	a = m.M
	aZ = ph
	goto eo
ep:
	dQ = 971
	jV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jV {
		bN = dQ
		goto X
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = jW
	if jW != 0 {
		bN = dQ
		goto X
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	bN = dQ
	goto X
eq:
	jL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jL {
		goto bE
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jM
	if jM != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bE:
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jN
	if u == jN {
		goto aa
	}
	jO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jO {
		goto aa
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jP
	if jP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	if v == 0 {
		goto ab
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jQ {
		goto ab
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jR
	if jR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	jS = 0
	if t == jS {
		goto k
	}
	jT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jT {
		goto k
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jU
	if jU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto k
es:
	pn = *(*int32)(unsafe.Add(a, uint32(af)+4))
	po = *(*int32)(unsafe.Add(a, uint32(pn)+84))
	if -1 < po {
		goto s
	}
	if -1 < jY {
		goto s
	}
	pp = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if pp&1073741824 == 0 {
		goto s
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if pq&64 == 0 {
		goto s
	}
	jZ = 1
	if af == O {
		bO = jZ
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if dR == 0 {
		goto eM
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	if 1 <= j0 {
		goto eN
	}
	j4 = 0
eO:
	dV = j4
	goto bw
s:
	ps = m.Env.PyErr_GivenExceptionMatches(m, af, O)
	a = m.M
	dV = ps
	goto bw
h:
	j4 = bO
	goto eO
eM:
	dU = af
eP:
	if dU == 0 {
		goto eQ
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(dU)+128))
	if j3 != O {
		dU = j3
		goto eP
	}
	bO = jZ
	goto h
eN:
	dS = dR + 16
	dT = j0 + -1
eR:
	j1 = *(*int32)(unsafe.Add(a, uint32(dS)))
	j2 = base.B2i32(j1 == O)
	if j1 == O {
		bO = j2
		goto h
	}
	if dT != 0 {
		dS = dS + 4
		dT = dT + -1
		goto eR
	}
	bO = j2
	goto h
eQ:
	pr = m.G14
	bO = base.B2i32(O == pr)
	goto h
eu:
	j9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pv = m.G21
	if j9 == pv {
		goto eS
	}
	pw = m.G20
	if j9 != pw {
		goto eT
	}
	ka = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ka != 2 {
		bP = ka
		goto bF
	}
	kb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(kb)))
	kc = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kc {
		kd = kb
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = kc + 1
	px = *(*int32)(unsafe.Add(a, uint32(k)+12))
	kd = px
eU:
	dX = *(*int32)(unsafe.Add(a, uint32(kd)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(dX)))
	if ke <= 1073741823 {
		km = ke
		kn = cz
		dZ = dX
		goto bG
	}
	bQ = cz
	bR = dX
bH:
	ko = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ko {
		X = bQ
		ah = bR
		goto t
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kp
	if kp == 0 {
		kv = bQ
		kw = bR
		kx = k
		goto bI
	}
	X = bQ
	ah = bR
t:
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[301])))
	ai = Fn12689(m, pJ)
	a = m.M
	if ai != 0 {
		goto eV
	}
	Fn12832(m, y, u, v, t)
	a = m.M
	d = b
	e = c
	f = 976
	g = X
	h = ah
	i = N
	j = 0
	goto a
bI:
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
	X = kv
	ah = kw
	goto t
eT:
	F = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if F != 0 {
		goto eW
	}
	Fn12832(m, y, u, v, t)
	a = m.M
	kL = c
	kM = 975
	kN = k
	goto ax
bG:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = km + 1
	bQ = kn
	bR = dZ
	goto bH
eX:
	cA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	kk = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kk {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = kk + 1
eY:
	dY = *(*int32)(unsafe.Add(a, uint32(k)+20))
	kl = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741824 <= kl {
		bQ = cA
		bR = dY
		goto bH
	}
	km = kl
	kn = cA
	dZ = dY
	goto bG
bF:
	if bP < 3 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	py = m.G1
	pz = m.G25
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_Format(m, pA, py+124907, b+48)
	a = m.M
	kg = 0
	Fn12832(m, y, u, v, t)
	a = m.M
	d = b
	e = c
	f = dW
	g = kg
	h = kg
	i = N
	j = k
	goto a
eS:
	kf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if kf == 2 {
		goto eX
	}
	bP = kf
	goto bF
eZ:
	kh = 0
	if bP < kh {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	ki = m.G1
	if bP == 1 {
		goto e1
	}
	kj = 30796
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ki + kj
	pC = m.G25
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	pE = m.Env.PyErr_Format(m, pD, ki+60307, b+64)
	a = m.M
e0:
	Fn12832(m, y, u, v, t)
	a = m.M
	d = b
	e = c
	f = dW
	g = 0
	h = kh
	i = N
	j = k
	goto a
e1:
	kj = 125401
	goto e2
eW:
	kq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kq {
		goto bJ
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kr
	if kr != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bJ:
	pF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(pF)+112))
	ag = m.T0[d0].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if ag == 0 {
		kO = 0
		goto av
	}
	bS = m.T0[d0].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if bS == 0 {
		kO = 1
		goto av
	}
	ks = 0
	pG = m.T0[d0].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	pH = Fn12864(m, pG)
	a = m.M
	if !(ks <= pH) {
		Fn12832(m, y, u, v, t)
		a = m.M
		cE = bS
		cF = 0
		cG = c
		cH = 975
		a0 = ag
		cI = ks
		cJ = F
		goto E
	}
	kt = *(*int32)(unsafe.Add(a, uint32(F)))
	if !(kt <= 1073741823) {
		X = ag
		ah = bS
		goto t
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ku
	if ku != 0 {
		X = ag
		ah = bS
		goto t
	}
	kv = ag
	kw = bS
	kx = F
	goto bI
eV:
	pK = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[302])))
	pL = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(pL)+72))
	if kz == 0 {
		goto e3
	}
	pM = m.T0[kz].(func(*base.Module, int32, int32) int32)(m, ai, ky)
	a = m.M
	Y = pM
e4:
	if Y != 0 {
		goto e5
	}
	kA = 0
	Fn12832(m, y, u, v, t)
	a = m.M
	cE = kA
	cF = ah
	cG = c
	cH = 976
	a0 = ai
	cI = X
	cJ = kA
	goto E
e3:
	pN = m.Env.PyObject_GetAttr(m, ai, ky)
	a = m.M
	Y = pN
	goto e4
e5:
	kB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kB {
		goto bK
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kC
	if kC != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bK:
	pO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	pP = m.G43
	if pO == pP {
		goto e6
	}
	bV = 0
	aK = Y
	cB = -2147483645
	cC = b0
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l1
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = pR
	cD = Fn12691(m, aK, cC, cB, 0)
	a = m.M
	Fn12674(m, bV)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kH {
		goto bL
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kI
	if kI != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bL:
	if cD != 0 {
		goto e7
	}
	Fn12832(m, y, u, v, t)
	a = m.M
	d = b
	e = c
	f = 976
	g = X
	h = ah
	i = N
	j = 0
	goto a
e6:
	bT = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kD {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = kD + 1
e8:
	kE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kE {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = kE + 1
e9:
	d1 = 4
	d2 = b + 144
	kF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kF {
		bV = bU
		aK = bT
		cB = d1
		cC = d2
		goto ac
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kG
	if kG != 0 {
		bV = bU
		aK = bT
		cB = d1
		cC = d2
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	bV = bU
	aK = bT
	cB = d1
	cC = d2
	goto ac
e7:
	kJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kJ {
		goto bM
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kK
	if kK != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
bM:
	pS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn12674(m, pS)
	a = m.M
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d3
	pT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn12674(m, pT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d3
	pU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn12674(m, pU)
	a = m.M
	Fn12832(m, y, u, v, t)
	a = m.M
	aL = c
	aM = X
	aN = ah
	aO = d3
	goto j
cq:
	kS = 125401
	goto cr
bT:
	p2 = m.Env.PyObject_GetAttr(m, l0, kY)
	a = m.M
	G = p2
	goto bU
bS:
	d6 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d6
	if d6 == 0 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	la = d6
fb:
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lb
	if lb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto H
fa:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < k9 {
		goto H
	}
	la = k9
	goto fb
}
func Fn14408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ez, b, bJ, eA, aq, bK, aU, bL, aV, bM, aW, eB, eC, aX, bN, aY int32
	var bO, ar, eD, eE, eF, aZ, eG, eH, bP, a0, a1, bQ, eI, bR, bS, a2 int32
	var A, B, eJ, eK, eL, eM, bT, bU, C, D, eN, a3, eO, S, bV, bW int32
	var eP, eQ, eR, bX, s, bY, eS, a4, eT, T, bZ, b0, eU, eV, eW, b1 int32
	var E, eX, eY, a5, a6, b2, b3, b4, b5, F, U, b6, b7, eZ, e0, c int32
	var b8, b9, ca, cb, cc, cd, ce, e1, a7, e2, V, cf, cg, ch, e3, e4 int32
	var e5, a8, e6, a9, W, ci, ba, cj, e7, e, e8, ck, e9, cl, fa, fb int32
	var g, cm, bb, fc, cn, co, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm int32
	var fn, as, cp, fo, bc, at, cq, p, fp, cr, fq, cs, fr, fs, h, bd int32
	var be, bf, ft, ct, cu, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var au, fF, av, bg, cv, t, bh, fG, fH, fI, cw, fJ, fK, cx, cy, cz int32
	var cA, cB, X, cC, cD, cE, cF, cG, fL, fM, Y, cH, cI, cJ, aw, cK int32
	var cL, bi, cM, cN, cO, fN, bj, fO, Z, cP, cQ, fP, fQ, fR, cR, r int32
	var cS, fS, bk, fT, aa, cT, cU, fU, fV, fW, cV, G, fX, fY, bl, bm int32
	var cW, cX, cY, cZ, c0, ab, H, c1, fZ, f0, d, c2, c3, c4, c5, c6 int32
	var c7, ax, c8, f1, bn, f2, ac, c9, da, db, f3, f4, f5, bo, f6, ad int32
	var bp, dc, bq, dd, f7, f, f8, de, f9, df, ga, gb, i, br, gc, dg int32
	var dh, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, ay, gp, az, bs int32
	var di, q, gq, dj, gr, dk, gs, gt, j, dl, bt, gu, dm, dn, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, aA, gG, aB, bu, do, u, bv int32
	var gH, gI, gJ, dp, gK, gL, dq, dr, ds, dt, du, ae, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, aC, bF, dv, dw, I, J, K, L, N, dx, dy int32
	var af, ag, ah, ai, aD, aE, aF, aG, dz, dA, aH, aI, aJ, dB, dC, dD int32
	var dE, dF, dG, dH, gM, gN, aj, dI, dJ, dK, ak, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, gO, gP, al, am, dT, dU, bG, bH, dV, dW, aK, v, w int32
	var aL, dX, O, dY, dZ, d0, d1, d2, d3, gQ, gR, d4, aM, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, k, l, n, o, ee, bI, an, aN, ef, eg int32
	var eh, P, x, y, z, Q, aO, ei, ej, ek, el, em, en, eo, ep, R int32
	var aP, eq, er, aQ, es, et, ao, aR, gS, gT, gU, aS, eu, ev, aT, ew int32
	var ex, ey, ap int32
	var gV int64
	_, _ = eF, gU
	ez = m.G0
	b = ez - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bJ = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eA
	gV = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gV
	if l3 == 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto c
	}
	if aq == 0 {
		goto C
	}
	bK = l1 + l2<<2
	switch l2 {
	case 0:
		goto aA
	case 1:
		goto D
	case 2:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 5233
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 30796
	eD = m.G10
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, ar+124823, b)
	a = m.M
d:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aT == 0 {
		goto j
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ew {
		goto j
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ex
	if ex != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
j:
	ey = m.G1
	Fn14065(m, ey+5207, 578, ey+2827)
	a = m.M
	ap = 0
e:
	m.G0 = b + 112
	return ap
c:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aS == 0 {
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eu {
		goto d
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ev
	if ev != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 5233
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 30796
	gS = m.G10
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, aR+124823, b+32)
	a = m.M
	goto c
aD:
	ao = A + 2
	goto b
aE:
	ao = A + 3
	goto b
f:
	bU = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[315])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[316])))
	eO = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eN, a3, eO)
	a = m.M
	if S == 0 {
		goto aF
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		s = S
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bV + 1
	s = S
E:
	bY = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[315])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[317])))
	eT = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eS, a4, eT)
	a = m.M
	if T == 0 {
		goto aG
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bZ {
		E = T
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bZ + 1
	E = T
F:
	eX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eY = m.G43
	if eX == eY {
		goto aH
	}
	F = 0
	U = s
	b6 = b + 80 | 4
	b7 = -2147483645
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e0
	c = Fn14063(m, U, b6, b7)
	a = m.M
	if F == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ca {
		goto G
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cb
	if cb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto H
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	if c == 0 {
		goto l
	}
	ce = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[315])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[317])))
	e2 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, e1, a7, e2)
	a = m.M
	if V == 0 {
		goto aJ
	}
	cf = *(*int32)(unsafe.Add(a, uint32(V)))
	if cf < 1073741824 {
		goto aK
	}
	if c == V {
		goto m
	}
I:
	cO = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[315])))
	bj = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[316])))
	fO = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fN, bj, fO)
	a = m.M
	if Z == 0 {
		goto aL
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cP {
		r = Z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cP + 1
	r = Z
J:
	cS = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[315])))
	bk = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[317])))
	fT = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fS, bk, fT)
	a = m.M
	if aa == 0 {
		goto aM
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cT {
		G = aa
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cT + 1
	G = aa
K:
	fX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fY = m.G43
	if fX == fY {
		goto aN
	}
	c0 = b + 80 | 4
	ab = r
	H = 0
	c1 = -2147483645
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f0
	d = Fn14063(m, ab, c0, c1)
	a = m.M
	if H == 0 {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c2 {
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c3
	if c3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	c4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c4 {
		goto L
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c5
	if c5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c6 {
		goto M
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c7
	if c7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
M:
	ax = 0
	if d == ax {
		ea = ax
		goto N
	}
	c8 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[315])))
	bn = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[317])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, f1, bn, f2)
	a = m.M
	if ac == 0 {
		goto aP
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if c9 < 1073741824 {
		goto aQ
	}
	if d == ac {
		goto o
	}
O:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dS + 1
aR:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = m.G43
	if gO == gP {
		goto aS
	}
	aK = b + 84
	v = 0
	w = c
	aL = -2147483648
p:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	O = Fn14063(m, w, aK, aL)
	a = m.M
	if v == dX {
		goto q
	}
	dY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dY {
		goto q
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dZ
	if dZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	d0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d0 {
		goto P
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d1
	if d1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	if O != 0 {
		goto aT
	}
	d2 = 0
	k = d
	l = d2
	n = d2
	o = 594
a:
	ee = m.G1
	Fn14065(m, ee+5207, o, ee+2827)
	a = m.M
	x = k
	y = l
	z = n
	Q = c
	aO = 0
r:
	ei = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ei {
		goto Q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ej
	if ej != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	if z == 0 {
		goto s
	}
	ek = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ek {
		goto s
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = el
	if el != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	em = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < em {
		goto t
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = en
	if en != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if y == 0 {
		goto u
	}
	eo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eo {
		goto u
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ep
	if ep != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	R = aO
R:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aP == 0 {
		goto v
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eq {
		goto v
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = er
	if er != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aQ == 0 {
		ap = R
		goto e
	}
	es = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < es {
		ap = R
		goto e
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = et
	if et != 0 {
		ap = R
		goto e
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ap = R
	goto e
S:
	bP = (2 - l2) & 3
	if bP == 0 {
		a2 = l2
		goto aU
	}
	a0 = l2
	a1 = b + 64 + l2<<2
	bQ = bP
aV:
	eI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if eI == 0 {
		ao = a0
		goto b
	}
	bR = a0 + 1
	bS = bQ + -1
	if bS != 0 {
		a0 = bR
		a1 = a1 + 4
		bQ = bS
		goto aV
	}
	a2 = bR
aU:
	if uint32(l2+1) < 3 {
		goto f
	}
	A = a2
	B = b + 64 + a2<<2
aW:
	eJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if eJ == 0 {
		ao = A
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if eK != 0 {
		goto aX
	}
	ao = A + 1
	goto b
aA:
	aZ = 0
	eG = m.G1
	eH = Fn14322(m, l3, bK, b+80, aZ, b+64, l2, aq, eG+5233, aZ)
	a = m.M
	if eH < aZ {
		goto c
	}
	goto S
C:
	if l2 != 2 {
		goto aC
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bN {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bN + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bO {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bO + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	goto f
D:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bM {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = 0
	eB = m.G1
	eC = Fn14322(m, l3, bK, b+80, aW, b+64, l2, aq, eB+5233, aW)
	a = m.M
	if eC < aW {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto S
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bL {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bL + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	goto D
aX:
	eL = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if eL == 0 {
		goto aD
	}
	eM = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if eM == 0 {
		goto aE
	}
	bT = A + 4
	if bT != 2 {
		A = bT
		B = B + 16
		goto aW
	}
	goto f
w:
	ef = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ef {
		goto T
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eg
	if eg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
T:
	eh = m.G1
	Fn14065(m, eh+5207, bI, eh+2827)
	a = m.M
	P = 0
	if aN == P {
		R = P
		goto R
	}
	x = P
	y = P
	z = P
	Q = aN
	aO = P
	goto r
U:
	bI = 584
	an = s
	aN = 0
	goto w
V:
	ed = 0
	k = ed
	l = eb
	n = ed
	o = ec
	goto a
N:
	eb = ea
	ec = 589
	goto V
W:
	ea = 0
	goto N
X:
	k = d
	l = ax
	n = 0
	o = 590
	goto a
Y:
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	k = dO
	l = 0
	n = dP
	o = dQ
	goto a
a2:
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dD {
		goto Z
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	if dE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dF {
		goto aa
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dG
	if dG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	gM = m.G10
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	aj = Fn14063(m, gN, b+76, -2147483647)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dI {
		goto ab
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dJ
	if dJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ab:
	dK = 592
	if aj == 0 {
		k = d
		l = dH
		n = f
		o = dK
		goto a
	}
	ak = 0
	Fn14098(m, aj, ak, ak, ak)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dL {
		k = d
		l = ak
		n = f
		o = dK
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dM
	dN = 592
	if dM != 0 {
		k = d
		l = ak
		n = f
		o = dN
		goto a
	}
	dO = d
	dP = f
	dQ = dN
	dR = aj
	goto Y
g:
	dB = m.G1
	Fn14065(m, dB+5207, aJ, dB+2827)
	a = m.M
	dC = 0
	x = aH
	y = dC
	z = aI
	Q = c
	aO = dC
	goto r
ac:
	dz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dz {
		aH = aD
		aI = aE
		aJ = aG
		goto g
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dA
	if dA != 0 {
		aH = aD
		aI = aE
		aJ = aG
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aH = aD
	aI = aE
	aJ = aG
	goto g
h:
	if ah == 0 {
		aH = af
		aI = ag
		aJ = ai
		goto g
	}
	aD = af
	aE = ag
	aF = ah
	aG = ai
	goto ac
i:
	dx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dx {
		af = I
		ag = K
		ah = L
		ai = N
		goto h
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dy
	if dy != 0 {
		af = I
		ag = K
		ah = L
		ai = N
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	af = I
	ag = K
	ah = L
	ai = N
	goto h
ad:
	dv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dv {
		goto ae
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dw
	if dw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ae:
	if bC == 0 {
		af = bB
		ag = bD
		ah = bE
		ai = bF
		goto h
	}
	I = bB
	J = bC
	K = bD
	L = bE
	N = bF
	goto i
x:
	bB = bw
	bC = bx
	bD = by
	bE = 0
	aC = bz
	bF = bA
	goto ad
af:
	eb = 0
	ec = 585
	goto V
l:
	cN = m.G1
	Fn14065(m, cN+5207, 584, cN+2827)
	a = m.M
	R = 0
	goto R
aF:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto a3
	}
	eP = m.G11
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, bW, eQ)
	a = m.M
	if eR == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bX = Fn14068(m, a3)
	a = m.M
	if bX == 0 {
		goto l
	}
	s = bX
	goto E
aG:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto a4
	}
	eU = m.G11
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, b0, eV)
	a = m.M
	if eW == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	b1 = Fn14068(m, a4)
	a = m.M
	if b1 == 0 {
		goto U
	}
	E = b1
	goto F
aH:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b2 + 1
a5:
	b3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b3 + 1
a6:
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto ag
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	F = a6
	U = a5
	b6 = b + 80
	b7 = 4
	goto aI
m:
	ba = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cj {
		e = ba
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cj + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = e7
a7:
	e8 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[320])))
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if cl == 0 {
		goto a8
	}
	fa = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, e, ck)
	a = m.M
	g = fa
a9:
	if g != 0 {
		goto ba
	}
	cm = 0
	k = cm
	l = cm
	n = e
	o = 587
	goto a
ah:
	if 1073741823 < a9 {
		goto ai
	}
	ci = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	if c != W {
		goto I
	}
	goto m
aJ:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto bb
	}
	e3 = m.G11
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, ch, e4)
	a = m.M
	if e5 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	a8 = Fn14068(m, a7)
	a = m.M
	if a8 == 0 {
		goto af
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = e6
	W = a8
	goto ah
aK:
	cg = cf + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = cg
	a9 = cg
	W = V
	goto ah
ai:
	if c != W {
		goto I
	}
	goto m
a8:
	fb = m.Env.PyObject_GetAttr(m, e, ck)
	a = m.M
	g = fb
	goto a9
ba:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fc = m.G17
	if bb != fc {
		goto bc
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if cn <= 1073741823 {
		goto bd
	}
	p = g
y:
	fp = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[321])))
	fq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cs == 0 {
		goto be
	}
	fr = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, e, cr)
	a = m.M
	h = fr
bf:
	bd = 587
	be = 0
	if h != 0 {
		goto bg
	}
	bw = be
	bx = 0
	by = e
	bz = p
	bA = bd
	goto x
aj:
	if 1073741823 < bc {
		p = at
		goto y
	}
	cq = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		p = at
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = at
	goto y
bc:
	fd = m.G36
	if bb != fd {
		goto bh
	}
	fe = m.G36
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
	fg = m.T0[ff].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	as = fg
ak:
	if as != 0 {
		goto bi
	}
	cp = 0
	I = cp
	J = g
	K = e
	L = cp
	N = 587
	goto i
bd:
	co = cn + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	bc = co
	at = g
	goto aj
bh:
	fh = m.G35
	if bb == fh {
		fi = m.G35
		fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
		fk = m.T0[fj].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		as = fk
		goto ak
	}
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[322])))
	fn = m.Env.PyObject_Format(m, g, fm)
	a = m.M
	as = fn
	goto ak
bi:
	fo = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = fo
	at = as
	goto aj
be:
	fs = m.Env.PyObject_GetAttr(m, e, cr)
	a = m.M
	h = fs
	goto bf
bg:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ft = m.G17
	if bf != ft {
		goto bj
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if ct <= 1073741823 {
		goto bk
	}
	t = h
z:
	bh = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	cw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	fJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cy = 25
	cz = 31
	cA = 2
	cB = 7
	X = Fn14409(m, b+80, fJ+fK+56, cx<<(uint(cy)%32)>>(uint(cz)%32)+int32(uint32(cx)>>(uint(cA)%32))&cB|(cw<<(uint(cy)%32)>>(uint(cz)%32)+int32(uint32(cw)>>(uint(cA)%32))&cB))
	a = m.M
	if X != 0 {
		goto bl
	}
	bB = be
	bC = 0
	bD = e
	bE = t
	aC = p
	bF = bd
	goto ad
al:
	if 1073741823 < bg {
		t = av
		goto z
	}
	cv = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		t = av
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = av
	goto z
bj:
	fu = m.G36
	if bf != fu {
		goto bm
	}
	fv = m.G36
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+44))
	fx = m.T0[fw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	au = fx
am:
	if au == 0 {
		bw = be
		bx = h
		by = e
		bz = p
		bA = bd
		goto x
	}
	fF = *(*int32)(unsafe.Add(a, uint32(h)))
	av = au
	bg = fF
	goto al
bk:
	cu = ct + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	av = h
	bg = cu
	goto al
bm:
	fy = m.G35
	if bf == fy {
		fz = m.G35
		fA = *(*int32)(unsafe.Add(a, uint32(fz)+44))
		fB = m.T0[fA].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		au = fB
		goto am
	}
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[322])))
	fE = m.Env.PyObject_Format(m, h, fD)
	a = m.M
	au = fE
	goto am
bl:
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto an
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto ao
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	fL = m.G10
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	Y = Fn14063(m, fM, b+76, -2147483647)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto ap
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cI
	if cI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ap:
	cJ = 587
	if Y == 0 {
		k = 0
		l = cG
		n = e
		o = cJ
		goto a
	}
	aw = 0
	Fn14098(m, Y, aw, aw, aw)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if !(cK <= 1073741823) {
		k = 0
		l = aw
		n = e
		o = cJ
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cL
	bi = 0
	cM = 587
	if cL != 0 {
		k = bi
		l = bi
		n = e
		o = cM
		goto a
	}
	dO = bi
	dP = e
	dQ = cM
	dR = Y
	goto Y
aL:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bn
	}
	fP = m.G11
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_GivenExceptionMatches(m, cQ, fQ)
	a = m.M
	if fR == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cR = Fn14068(m, bj)
	a = m.M
	if cR == 0 {
		goto W
	}
	r = cR
	goto J
aM:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto aq
	}
	fU = m.G11
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, cU, fV)
	a = m.M
	if fW != 0 {
		goto bo
	}
	bI = 589
	an = r
	aN = c
	goto w
aq:
	cV = Fn14068(m, bk)
	a = m.M
	if cV != 0 {
		G = cV
		goto K
	}
	bI = 589
	an = r
	aN = c
	goto w
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
aN:
	bl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cW {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cW + 1
bp:
	cX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cX {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cX + 1
bq:
	cY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cY {
		goto ar
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cZ
	if cZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ar:
	c0 = b + 80
	ab = bl
	H = bm
	c1 = 4
	goto aO
o:
	bq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dd {
		f = bq
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dd + 1
	f7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = f7
br:
	f8 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[320])))
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	df = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if df == 0 {
		goto bs
	}
	ga = m.T0[df].(func(*base.Module, int32, int32) int32)(m, f, de)
	a = m.M
	i = ga
bt:
	if i != 0 {
		goto bu
	}
	k = d
	l = ax
	n = f
	o = 592
	goto a
as:
	if 1073741823 < bp {
		goto at
	}
	dc = bp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dc
	if dc != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	if d != ad {
		goto O
	}
	goto o
aP:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bv
	}
	f3 = m.G11
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, db, f4)
	a = m.M
	if f5 == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	bo = Fn14068(m, bn)
	a = m.M
	if bo == 0 {
		goto X
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	ad = bo
	bp = f6
	goto as
aQ:
	da = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = da
	ad = ac
	bp = da
	goto as
at:
	if d != ad {
		goto O
	}
	goto o
bs:
	gb = m.Env.PyObject_GetAttr(m, f, de)
	a = m.M
	i = gb
	goto bt
bu:
	br = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gc = m.G17
	if br != gc {
		goto bw
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if dg <= 1073741823 {
		goto bx
	}
	q = i
A:
	gq = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[321])))
	gr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if dk == 0 {
		goto by
	}
	gs = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, f, dj)
	a = m.M
	j = gs
bz:
	dl = 592
	if j != 0 {
		goto bA
	}
	I = d
	J = q
	K = f
	L = 0
	N = dl
	goto i
au:
	if 1073741823 < bs {
		q = az
		goto A
	}
	di = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	if di != 0 {
		q = az
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	q = az
	goto A
bw:
	gd = m.G36
	if br != gd {
		goto bB
	}
	ge = m.G36
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+44))
	gg = m.T0[gf].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ay = gg
av:
	if ay == 0 {
		aD = d
		aE = f
		aF = i
		aG = 592
		goto ac
	}
	gp = *(*int32)(unsafe.Add(a, uint32(i)))
	az = ay
	bs = gp
	goto au
bx:
	dh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	az = i
	bs = dh
	goto au
bB:
	gh = m.G35
	if br == gh {
		gi = m.G35
		gj = *(*int32)(unsafe.Add(a, uint32(gi)+44))
		gk = m.T0[gj].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ay = gk
		goto av
	}
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[322])))
	gn = m.Env.PyObject_Format(m, i, gm)
	a = m.M
	ay = gn
	goto av
by:
	gt = m.Env.PyObject_GetAttr(m, f, dj)
	a = m.M
	j = gt
	goto bz
bA:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gu = m.G17
	if bt != gu {
		goto bC
	}
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if dm <= 1073741823 {
		goto bD
	}
	u = j
B:
	bv = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	dp = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	gK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dr = 25
	ds = 31
	dt = 2
	du = 7
	ae = Fn14409(m, b+80, gK+gL+56, dq<<(uint(dr)%32)>>(uint(ds)%32)+int32(uint32(dq)>>(uint(dt)%32))&du|(dp<<(uint(dr)%32)>>(uint(ds)%32)+int32(uint32(dp)>>(uint(dt)%32))&du))
	a = m.M
	if ae != 0 {
		goto a2
	}
	bw = d
	bx = q
	by = f
	bz = u
	bA = 592
	goto x
aw:
	if 1073741823 < bu {
		u = aB
		goto B
	}
	do = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	if do != 0 {
		u = aB
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = aB
	goto B
bC:
	gv = m.G36
	if bt != gv {
		goto bE
	}
	gw = m.G36
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+44))
	gy = m.T0[gx].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aA = gy
ax:
	if aA == 0 {
		I = d
		J = q
		K = f
		L = j
		N = dl
		goto i
	}
	gG = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = aA
	bu = gG
	goto aw
bD:
	dn = dm + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dn
	aB = j
	bu = dn
	goto aw
bE:
	gz = m.G35
	if bt == gz {
		gA = m.G35
		gB = *(*int32)(unsafe.Add(a, uint32(gA)+44))
		gC = m.T0[gB].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aA = gC
		goto ax
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[322])))
	gF = m.Env.PyObject_Format(m, j, gE)
	a = m.M
	aA = gF
	goto ax
aS:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dT {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dT + 1
bF:
	dU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dU {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dU + 1
bG:
	bG = 1
	bH = b + 80
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		aK = bH
		v = am
		w = al
		aL = bG
		goto p
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	if dW != 0 {
		aK = bH
		v = am
		w = al
		aL = bG
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aK = bH
	v = am
	w = al
	aL = bG
	goto p
aT:
	d3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = d3 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	d4 = 0
	aM = m.Env.PyObject_VectorcallMethod(m, gR, b+80, int32(-2147483646), d4)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d5 {
		goto ay
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d6
	if d6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ay:
	if aM == 0 {
		k = d
		l = O
		n = d4
		o = 595
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d7 {
		goto az
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8
	if d8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
az:
	d9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d9 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = d9 + 1
bI:
	x = d
	y = O
	z = 0
	Q = c
	aO = O
	goto r
}
