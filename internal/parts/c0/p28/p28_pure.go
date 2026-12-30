//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p27"
	"unsafe"
)

func Fn294(m *base.Module, l0 int32) int32 {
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
	m.Env.PyErr_SetString(m, lF, lD+97561)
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
	Fn310(m, du+66222, k, du+2131)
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
	dC = m.Env.PyImport_AddModuleRef(m, dB+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[2]))) = dC
	if dC == 0 {
		j = cp
		h = b
		k = 1
		goto b
	}
	dD = m.G1
	dE = m.Env.PyImport_AddModuleRef(m, dD+64981)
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
	lI = m.Env.PyObject_SetAttrString(m, lG, cq+83040, lH)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cs + 66227
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cs + 50801
	dH = b + 64
	lK = m.Env.PyOS_snprintf(m, dH, int32(200), cs+74492, b+dG)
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
	dN = m.Env.PyBytes_FromStringAndSize(m, dM+98896, dL)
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
	dQ = m.Env.PyUnicode_FromStringAndSize(m, dP+98896, dO)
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
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(lN+103040+cv))))
	aG = dS
	bH = lO | 65280
	az = cv + 1
bp:
	if bH&1 == 0 {
		goto bq
	}
	lP = m.G1
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(lP+103040+az))))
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
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(lU+101968+bL))))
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
	dV = lR + 103040 + az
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
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(lS+103040+az+2))))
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
	m.Env.PyErr_SetString(m, uU, uS+73750)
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
	l2 = *(*int32)(unsafe.Add(a, uint32(l1+768564+cD)))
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
	bh = m.Env.PyUnicode_FromStringAndSize(m, l5+89535, int32(9))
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
	ej = Fn295(m, 0, ei+614192, bj)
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
	*(*int32)(unsafe.Add(a, uint32(lX+768564+bL+452))) = bN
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
	eo = Fn295(m, em, en+614280, 0)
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
	mn = m.Env.PyDict_GetItemString(m, cG, mm+66227)
	a = m.M
	if mn != 0 {
		goto bH
	}
	ep = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[0])))
	mp = m.Env.PyDict_SetItemString(m, cG, ep+66227, mo)
	a = m.M
	if mp < 0 {
		goto g
	}
bH:
	mq = Fn296(m)
	a = m.M
	if mq < 0 {
		goto g
	}
	mr = Fn297(m)
	a = m.M
	if mr < 0 {
		goto g
	}
	ms = Fn298(m)
	a = m.M
	if ms < 0 {
		goto g
	}
	mt = Fn299(m)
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
	Fn300(m, aH, b+60, b+56, b+52)
	a = m.M
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[166])))
	bO = Fn301(m, qf)
	a = m.M
	if bO != 0 {
		goto bM
	}
	gX = 0
	Fn293(m, gX)
	a = m.M
	qg = m.G15
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = Fn302(m, aH, qh)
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
	Fn303(m, aH, uP, uQ, uR)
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
	O = Fn301(m, qx)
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
	Fn303(m, aH, qt, qu, qv)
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
	aI = Fn301(m, qk)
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
	Fn293(m, qq)
	a = m.M
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	qr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn293(m, qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cK
	qs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn293(m, qs)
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
	qH = Fn304(m, hk, qG)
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
	P = Fn301(m, qN)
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
	aK = Fn301(m, qZ)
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
	qX = Fn304(m, hA, qW)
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
	aL = Fn305(m, aK)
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
	aM = Fn306(m, aL)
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
	aN = Fn301(m, q6)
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
	aO = Fn301(m, q8)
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
	Fn307(m, ra, hQ, hQ)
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
	aP = Fn301(m, rc)
	a = m.M
	if aP == 0 {
		j = 1
		h = b
		k = 166
		goto b
	}
	aQ = Fn308(m, aP)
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
	aR = Fn306(m, aQ)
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
	aS = Fn301(m, rj)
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
	aT = Fn301(m, rl)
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
	Fn307(m, rn, h4, h4)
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
	ar = Fn301(m, rp)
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
	b1 = Fn309(m, x, b+68, -2147483647)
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
	as = Fn301(m, r5)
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
	b2 = Fn309(m, Q, b+68, -2147483647)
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
	at = Fn301(m, sq)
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
	b3 = Fn309(m, aa, b+68, -2147483647)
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
	au = Fn301(m, sI)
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
	b4 = Fn309(m, y, b+68, -2147483647)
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
	S = Fn301(m, ts)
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
	tC = Fn304(m, jK, tB)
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
	T = Fn301(m, tI)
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
	tS = Fn304(m, jY, tR)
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
	av = Fn301(m, t3)
	a = m.M
	if av == 0 {
		a9 = A
		ba = dc
		goto l
	}
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[168])))
	aW = Fn301(m, t5)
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
	aw = Fn301(m, uf)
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
	aZ = Fn301(m, uh)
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
	a2 = Fn301(m, ur)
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
	ax = Fn301(m, uv)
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
	a3 = Fn301(m, ux)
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
	a6 = Fn301(m, uF)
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
	ay = Fn301(m, uJ)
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
	a7 = Fn301(m, uL)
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
	m.Env.PyErr_SetString(m, u2, u0+66222)
	a = m.M
	ap = h
	goto j
bk:
	lA = 0
	goto bl
}
func Fn4526(m *base.Module, l0 int32) int32 {
	a := m.M
	var d6, e, d7, a4, d8, d9, ea, a5, a6, ai, ar, a7, a8, a9, ba, bb int32
	var bc, as, eb, ec, ed, ee, at, bd, au, be, ef, bf, av, eg, bg, eh int32
	var bh, bi, bj, bk, bl, bm, bn, aw, j, R, bo, bp, ax, ei, ej, K int32
	var aj, E, ek, el, bq, br, em, bs, bt, ay, S, en, eo, az, ak, aA int32
	var aB, al, am, aC, an, aD, aE, ep, eq, bu, bv, ao, er, ap, bw, bx int32
	var es, by, bz, et, r, bA, eu, bB, ev, bC, ew, bD, ex, bE, ey, bF int32
	var ez, bG, eA, bH, bI, bJ, aF, bK, eB, eC, eD, bL, aG, eE, bM, eF int32
	var bN, T, bO, bP, bQ, bR, eG, eH, aH, eI, eJ, eK, bS, bT, bU, bV int32
	var bW, bX, bY, eL, eM, bZ, eN, U, V, b0, b1, b2, b3, b4, eO, b5 int32
	var eP, eQ, eR, eS, eT, aI, eU, eV, eW, eX, aJ, eY, eZ, b6, e0, e1 int32
	var k, aK, e2, b7, b8, e3, e4, e5, e6, e7, n, aL, e8, e9, fa, fb int32
	var aM, fc, fd, fe, F, b9, ff, ca, L, cb, fg, fh, fi, cc, cd, ce int32
	var cf, aN, fj, fk, fl, G, cg, fm, ch, N, ci, fn, fo, fp, cj, ck int32
	var cl, cm, aO, fq, fr, fs, H, cn, ft, co, O, cp, fu, fv, fw, cq int32
	var cr, cs, ct, aP, fx, fy, fz, I, cu, fA, cv, P, cw, fB, fC, fD int32
	var cx, cy, cz, cA, aQ, fE, fF, fG, b, cB, aR, W, fH, fI, fJ, fK int32
	var s, fL, fM, fN, fO, cC, fP, fQ, cD, cE, cF, cG, cH, aS, X, fR int32
	var fS, fT, fU, t, fV, fW, fX, fY, cI, fZ, f0, cJ, cK, cL, cM, cN int32
	var Y, f1, f2, f3, f4, u, f5, f6, f7, f8, cO, f9, ga, cP, cQ, cR int32
	var cS, cT, Z, gb, gc, gd, ge, v, gf, gg, gh, gi, cU, gj, gk, cV int32
	var cW, cX, cY, cZ, aa, gl, gm, gn, gp, w, gq, gr, gs, gt, c0, gu int32
	var gv, c1, c2, c3, c4, c5, aT, ab, gw, gx, gy, gz, x, gA, gB, gC int32
	var gD, c6, gE, gF, c7, c8, c9, da, ac, l, db, dc, gG, gH, gI, dd int32
	var de, gJ, gK, gL, aU, ad, gM, gN, gO, gP, o, gQ, ae, gR, gS, gT int32
	var df, gU, gV, dg, dh, di, dj, dk, aV, af, gW, gX, gY, gZ, y, g0 int32
	var g1, g2, g3, dl, g4, g5, dm, dn, do, dp, dq, aW, ag, g6, g7, g8 int32
	var g9, z, ha, hb, hc, hd, dr, he, hf, ds, dt, du, dv, dw, aX, ah int32
	var hg, hh, hi, hj, A, hk, hl, hm, hn, dx, ho, hp, dy, dz, dA, dB int32
	var dC, dD, hq, hr, J, hs, dE, dF, ht, hu, hv, dG, dH, dI, dJ, Q int32
	var dK, dL, hw, hx, hy, dM, dN, p, q, B, C, D, f, i, g, h int32
	var dO, dP, dQ, dR, dS, dT, dU, aY, aZ, dV, dW, hz, hA, hB, a0, a1 int32
	var dX, dY, dZ, d0, c, d, hC, d1, hD, hE, a2, d2, aq, hF, d3, d4 int32
	var hG, hH, hI, hJ, hK, hL, d5, a3 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = ef, fL, fV, f5, gf, gq, gA, gQ, g0, ha, hk, hs
	d6 = m.G0
	e = d6 - 256
	m.G0 = e
	d7 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[235])))
	if a4 == 0 {
		goto O
	}
	if a4 != l0 {
		goto P
	}
	a3 = 0
k:
	m.G0 = e + 256
	return a3
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a5 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5 + 1
Q:
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[235]))) = l0
	ai = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[236]))) = ai
	ar = 0
	if ai != 0 {
		goto R
	}
	c = ar
	d = 1
a:
	hC = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[235])))
	if d1 == 0 {
		goto S
	}
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[236])))
	if c^1|base.B2i32(hE == 0) != 0 {
		aq = d1
		goto T
	}
	a2 = m.G1
	Fn4538(m, a2+19994, d, a2+1246)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[235])))
	if d2 == 0 {
		goto e
	}
	aq = d2
T:
	hF = m.G1
	*(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[235]))) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d3 {
		goto e
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d4
	if d4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
e:
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[235])))
	if hL != 0 {
		goto U
	}
	d5 = -1
V:
	a3 = d5
	goto k
P:
	d8 = m.G1
	d9 = m.G6
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	m.Env.PyErr_SetString(m, ea, d8+94707)
	a = m.M
	a3 = -1
	goto k
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a7 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
W:
	a8 = m.G1
	a9 = m.Env.PyImport_AddModuleRef(m, a8+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[237]))) = a9
	if a9 == 0 {
		c = ar
		d = 1
		goto a
	}
	ba = m.G1
	bb = m.Env.PyImport_AddModuleRef(m, ba+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[238]))) = bb
	if bb == 0 {
		c = ar
		d = 1
		goto a
	}
	bc = 0
	as = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[235])))
	ec = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[237])))
	ed = m.Env.PyObject_SetAttrString(m, eb, as+83040, ec)
	a = m.M
	if !(bc <= ed) {
		c = bc
		d = 1
		goto a
	}
	ee = m.G7
	at = *(*int32)(unsafe.Add(a, uint32(ee)))
	if at&-65536 == 51314688 {
		goto X
	}
	bd = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(at) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(at)>>(uint(bd)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = au + 19999
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = au + 50801
	be = e + 48
	ef = m.Env.PyOS_snprintf(m, be, int32(200), au+74492, e+bd)
	a = m.M
	bf = 1
	av = 0
	eg = m.Env.PyErr_WarnEx(m, av, be, bf)
	a = m.M
	if eg < av {
		c = av
		d = bf
		goto a
	}
X:
	bg = 0
	eh = m.G1
	bh = m.Env.PyTuple_New(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[239]))) = bh
	if bh == 0 {
		c = bg
		d = 1
		goto a
	}
	bi = 0
	bj = m.G1
	bk = m.Env.PyBytes_FromStringAndSize(m, bj+98896, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[240]))) = bk
	if bk == 0 {
		c = bi
		d = 1
		goto a
	}
	bl = 0
	bm = m.G1
	bn = m.Env.PyUnicode_FromStringAndSize(m, bm+98896, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[241]))) = bn
	if bn == 0 {
		c = bl
		d = 1
		goto a
	}
	aw = 0
	j = m.Env.PyBytes_FromStringAndSize(m, aw, int32(2708))
	a = m.M
	if j == aw {
		c = aw
		d = 1
		goto a
	}
	R = j + 16
	bo = 0
	bp = bo
	ax = bo
Y:
	ei = m.G1
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei+355424+ax))))
	K = bp
	aj = ej | 65280
	E = ax + 1
Z:
	if aj&1 == 0 {
		goto aa
	}
	ek = m.G1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek+355424+E))))
	*(*uint8)(unsafe.Add(a, uint32(R+K))) = uint8(el)
	bq = 1
	al = K + bq
	am = E + bq
ab:
	if 2708 <= uint32(al) {
		goto ac
	}
	if aj&512 == 0 {
		bp = al
		ax = am
		goto Y
	}
	K = al
	aj = int32(uint32(aj) >> 1)
	E = am
	goto Z
ac:
	if am != 1805 {
		goto ad
	}
	aC = 0
	an = aC
	aD = aC
	aE = aC
ae:
	ep = m.G1
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(ep+354912+an))))
	bu = eq & 1023
	bv = 0
	ao = m.Env.PyUnicode_DecodeUTF8(m, R+aD, bu, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ao
	if ao == bv {
		ap = ao
		goto l
	}
	if uint32(aE) < 26 {
		ap = ao
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ap = er
l:
	if ap != 0 {
		goto af
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	c = 0
	d = 1
	goto a
aa:
	br = E + 2
	em = m.G1
	bs = em + 355424 + E
	bt = int32(*(*int8)(unsafe.Add(a, uint32(bs))))
	ay = bt & 255
	S = int32(*(*uint8)(unsafe.Add(a, uint32(bs+1))))
	if bt <= -1 {
		goto ag
	}
	az = br
	ak = S
	aA = ay
n:
	aB = ak + 3
	if aB == 0 {
		goto ah
	}
	base.MemoryCopy(m, R+K, R+(K-(aA+ak))+-3, aB)
ah:
	al = aB + K
	am = az
	goto ab
ag:
	if !(base.I32_extend8_s(S) < 0) {
		az = br
		ak = S & 31
		aA = S<<2&384 + ay
		goto n
	}
	en = m.G1
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(en+355424+E+2))))
	az = E + 3
	ak = eo
	aA = S<<7&16256 + ay
	goto n
o:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = dZ
	d = d0
	goto a
ad:
	hz = m.G1
	hA = m.G6
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.Env.PyErr_SetString(m, hB, hz+73750)
	a = m.M
	a0 = 1
	a1 = 0
	dX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dX {
		c = a1
		d = a0
		goto a
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dY
	if dY != 0 {
		c = a1
		d = a0
		goto a
	}
	dZ = a1
	d0 = a0
	goto o
ai:
	et = m.G1
	r = R + by
	bA = m.Env.PyBytes_FromStringAndSize(m, r, int32(242))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[242]))) = bA
	if bA == 0 {
		goto f
	}
	eu = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, r+242, int32(83))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[243]))) = bB
	if bB == 0 {
		goto f
	}
	ev = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, r+325, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[244]))) = bC
	if bC == 0 {
		goto f
	}
	ew = m.G1
	bD = m.Env.PyBytes_FromStringAndSize(m, r+361, int32(111))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[245]))) = bD
	if bD == 0 {
		goto f
	}
	ex = m.G1
	bE = m.Env.PyBytes_FromStringAndSize(m, r+472, int32(188))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[246]))) = bE
	if bE == 0 {
		goto f
	}
	ey = m.G1
	bF = m.Env.PyBytes_FromStringAndSize(m, r+660, int32(90))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[247]))) = bF
	if bF == 0 {
		goto f
	}
	ez = m.G1
	bG = m.Env.PyBytes_FromStringAndSize(m, r+750, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[248]))) = bG
	if bG == 0 {
		goto f
	}
	eA = m.G1
	bH = m.Env.PyBytes_FromStringAndSize(m, r+752, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[249]))) = bH
	if bH == 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aF = 152
aj:
	bK = 1
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB+809188+aF)))
	eD = m.Env.PyObject_Hash(m, eC)
	a = m.M
	if eD == -1 {
		goto ak
	}
	bL = aF + 4
	if bL == 684 {
		goto al
	}
	aF = bL
	goto aj
af:
	es = m.G1
	*(*int32)(unsafe.Add(a, uint32(es+809188+an+152))) = ap
	by = aD + bu
	bz = aE + 1
	if bz != 125 {
		an = an + 4
		aD = by
		aE = bz
		goto ae
	}
	goto ai
f:
	aY = 1
	aZ = 0
	dV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dV {
		c = aZ
		d = aY
		goto a
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dW
	if dW == 0 {
		dZ = aZ
		d0 = aY
		goto o
	}
	c = aZ
	d = aY
	goto a
al:
	aG = 0
	eE = m.G1
	bM = m.Env.PyLong_FromLong(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[250]))) = bM
	if bM == aG {
		c = aG
		d = bK
		goto a
	}
	eF = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = eF
	bN = 1
	T = m.Env.PyTuple_Pack(m, bN, e)
	a = m.M
	if T == 0 {
		goto am
	}
	bO = m.G1
	bP = Fn4527(m, 0, bO+684928, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[251]))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		aH = bP
		goto an
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bR
	if bR != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ao:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[251])))
	aH = eH
an:
	if aH != 0 {
		bS = aH
		goto q
	}
am:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto ap
	}
	c = bN
	d = 1
	goto a
ak:
	c = 0
	d = bK
	goto a
q:
	bT = m.G1
	bU = 0
	bV = Fn4527(m, bS, bT+685016, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[252]))) = bV
	if bV == bU {
		goto aq
	}
	bW = m.G1
	bX = 0
	bY = Fn4527(m, bX, bW+685036, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[253]))) = bY
	if bY != 0 {
		goto ar
	}
aq:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL != 0 {
		goto c
	}
ar:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM != 0 {
		goto c
	}
	bZ = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bZ == 0 {
		goto h
	}
	eN = m.G1
	U = m.Env.PyUnicode_FromStringAndSize(m, eN+89535, int32(9))
	a = m.M
	if U == 0 {
		goto h
	}
	V = m.Env.PyObject_GetItem(m, bZ, U)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b0 {
		goto r
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	if V == 0 {
		goto h
	}
	b2 = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if b2 == -1 {
		goto h
	}
	eO = m.G1
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[254]))) = b2
as:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR != 0 {
		goto c
	}
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[255])))
	if eT == 0 {
		goto at
	}
	aI = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[235])))
	eV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[256])))
	eW = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[257])))
	eX = m.Env.PyObject_SetAttr(m, eU, eV, eW)
	a = m.M
	if eX < 0 {
		goto c
	}
at:
	aJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aJ == 0 {
		goto c
	}
	eY = m.G1
	eZ = m.Env.PyDict_GetItemString(m, aJ, eY+19999)
	a = m.M
	if eZ != 0 {
		goto au
	}
	b6 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[235])))
	e1 = m.Env.PyDict_SetItemString(m, aJ, b6+19999, e0)
	a = m.M
	if e1 < 0 {
		goto c
	}
au:
	k = m.G1
	aK = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[258]))) = aK
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[259]))) = aK
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[260]))) = aK
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[261]))) = k + 809836
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[262]))) = k + 809780
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[263]))) = k + 809760
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = e2
	b7 = 1
	b8 = m.Env.PyTuple_FromArray(m, e+48, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[265]))) = b8
	if b8 != 0 {
		goto av
	}
	c = b7
	d = 1
	goto a
ap:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[251])))
	bS = eK
	goto q
c:
	dU = 1
	c = dU
	d = dU
	goto a
h:
	b5 = 1
	eP = m.G1
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[254]))) = b5
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		goto as
	}
	c = b5
	d = 1
	goto a
av:
	e3 = Fn4528(m)
	a = m.M
	if e3 < 0 {
		goto c
	}
	e4 = Fn4529(m)
	a = m.M
	if e4 < 0 {
		goto c
	}
	e5 = Fn4530(m)
	a = m.M
	if e5 < 0 {
		goto c
	}
	e6 = Fn4531(m)
	a = m.M
	if e6 < 0 {
		goto c
	}
	e7 = Fn4532(m)
	a = m.M
	if e7 < 0 {
		goto c
	}
	n = 1
	aL = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[236])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[266])))
	fa = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[265])))
	fb = m.Env.PyDict_SetItem(m, e8, e9, fa)
	a = m.M
	if !(0 <= fb) {
		c = n
		d = 5
		goto a
	}
	aM = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[268])))
	fe = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[269])))
	F = Fn4533(m, fd, e+48, fe)
	a = m.M
	if F == 0 {
		c = n
		d = 7
		goto a
	}
	b9 = 7
	ff = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[267])))
	L = Fn4534(m, F, ca)
	a = m.M
	if L == 0 {
		p = b9
		q = F
		goto d
	}
	cb = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[236])))
	fi = m.Env.PyDict_SetItem(m, fh, ca, L)
	a = m.M
	if fi < cb {
		f = b9
		i = F
		g = cb
		h = L
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		goto t
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto u
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cf
	if cf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	aN = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[268])))
	fl = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[269])))
	G = Fn4533(m, fk, e+48, fl)
	a = m.M
	if G != 0 {
		goto aw
	}
	c = n
	d = 8
	goto a
b:
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dO {
		goto v
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dP
	if dP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if h == 0 {
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dQ {
		goto i
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dR
	if dR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		c = n
		d = f
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dS {
		c = n
		d = f
		goto a
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dT
	if dT != 0 {
		c = n
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = n
	d = f
	goto a
g:
	f = B
	i = C
	g = 0
	h = D
	goto b
d:
	B = p
	C = q
	D = 0
	goto g
aw:
	cg = 8
	fm = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[270])))
	N = Fn4534(m, G, ch)
	a = m.M
	if N == 0 {
		p = cg
		q = G
		goto d
	}
	ci = 0
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[236])))
	fp = m.Env.PyDict_SetItem(m, fo, ch, N)
	a = m.M
	if fp < ci {
		f = cg
		i = G
		g = ci
		h = N
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cj {
		goto w
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ck
	if ck != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	cl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cl {
		goto x
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cm
	if cm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	aO = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[268])))
	fs = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[269])))
	H = Fn4533(m, fr, e+48, fs)
	a = m.M
	if H == 0 {
		c = n
		d = 9
		goto a
	}
	cn = 9
	ft = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[271])))
	O = Fn4534(m, H, co)
	a = m.M
	if O == 0 {
		p = cn
		q = H
		goto d
	}
	cp = 0
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[236])))
	fw = m.Env.PyDict_SetItem(m, fv, co, O)
	a = m.M
	if fw < cp {
		f = cn
		i = H
		g = cp
		h = O
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cs {
		goto z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ct
	if ct != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	aP = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[268])))
	fz = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[269])))
	I = Fn4533(m, fy, e+48, fz)
	a = m.M
	if I == 0 {
		c = n
		d = 10
		goto a
	}
	cu = 10
	fA = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[272])))
	P = Fn4534(m, I, cv)
	a = m.M
	if P == 0 {
		p = cu
		q = I
		goto d
	}
	cw = 0
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[236])))
	fD = m.Env.PyDict_SetItem(m, fC, cv, P)
	a = m.M
	if fD < cw {
		f = cu
		i = I
		g = cw
		h = P
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cx {
		goto A
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cy
	if cy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	cz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cz {
		goto B
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cA
	if cA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	aQ = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[264])))
	fF = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[273])))
	fG = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[274])))
	b = Fn4535(m, fE, fF, fG)
	a = m.M
	if b == 0 {
		c = n
		d = 13
		goto a
	}
	cB = 29
	aR = 0
	W = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[275])))
	fI = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[273])))
	fJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[236])))
	fK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[276])))
	s = Fn4536(m, W+684768, aR, fH, fI, fJ, fK)
	a = m.M
	if s == aR {
		B = cB
		C = b
		D = aR
		goto g
	}
	fL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fN = m.G9
	fO = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[277])))
	if fM != fN {
		goto ax
	}
	fP = m.Env.PyDict_SetItem(m, b, cC, s)
	a = m.M
	cD = fP
ay:
	cE = 0
	if cE <= cD {
		goto az
	}
	f = cB
	i = b
	g = cE
	h = s
	goto b
ax:
	fQ = m.Env.PyObject_SetItem(m, b, cC, s)
	a = m.M
	cD = fQ
	goto ay
az:
	cF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cF {
		goto C
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cG
	if cG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cH = 42
	aS = 0
	X = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[278])))
	fS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[273])))
	fT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[236])))
	fU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[279])))
	t = Fn4536(m, X+684784, aS, fR, fS, fT, fU)
	a = m.M
	if t == aS {
		B = cH
		C = b
		D = aS
		goto g
	}
	fV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fX = m.G9
	fY = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[280])))
	if fW != fX {
		goto aA
	}
	fZ = m.Env.PyDict_SetItem(m, b, cI, t)
	a = m.M
	cJ = fZ
aB:
	cK = 0
	if cK <= cJ {
		goto aC
	}
	f = cH
	i = b
	g = cK
	h = t
	goto b
aA:
	f0 = m.Env.PyObject_SetItem(m, b, cI, t)
	a = m.M
	cJ = f0
	goto aB
aC:
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	cN = 56
	Y = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[281])))
	f2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[273])))
	f3 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[236])))
	f4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[282])))
	u = Fn4536(m, Y+684800, 8, f1, f2, f3, f4)
	a = m.M
	if u == 0 {
		p = cN
		q = b
		goto d
	}
	f5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f7 = m.G9
	f8 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[283])))
	if f6 != f7 {
		goto aD
	}
	f9 = m.Env.PyDict_SetItem(m, b, cO, u)
	a = m.M
	cP = f9
aE:
	cQ = 0
	if cP < cQ {
		f = cN
		i = b
		g = cQ
		h = u
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	cT = 72
	Z = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[284])))
	gc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[273])))
	gd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[236])))
	ge = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[285])))
	v = Fn4536(m, Z+684816, 8, gb, gc, gd, ge)
	a = m.M
	if v == 0 {
		p = cT
		q = b
		goto d
	}
	gf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gh = m.G9
	gi = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[286])))
	if gg != gh {
		goto aF
	}
	gj = m.Env.PyDict_SetItem(m, b, cU, v)
	a = m.M
	cV = gj
aG:
	cW = 0
	if cV < cW {
		f = cT
		i = b
		g = cW
		h = v
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cX {
		goto F
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cY
	if cY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	cZ = 86
	aa = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[287])))
	gm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[273])))
	gn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[236])))
	gp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[288])))
	w = Fn4536(m, aa+684832, 8, gl, gm, gn, gp)
	a = m.M
	if w == 0 {
		p = cZ
		q = b
		goto d
	}
	gq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gs = m.G9
	gt = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[289])))
	if gr != gs {
		goto aH
	}
	gu = m.Env.PyDict_SetItem(m, b, c0, w)
	a = m.M
	c1 = gu
aI:
	c2 = 0
	if c1 < c2 {
		f = cZ
		i = b
		g = c2
		h = w
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c3 {
		goto G
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c4
	if c4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	c5 = 206
	aT = 0
	ab = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[290])))
	gx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[273])))
	gy = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[236])))
	gz = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[291])))
	x = Fn4536(m, ab+684848, aT, gw, gx, gy, gz)
	a = m.M
	if x == aT {
		B = c5
		C = b
		D = aT
		goto g
	}
	gA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gC = m.G9
	gD = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[292])))
	if gB != gC {
		goto aJ
	}
	gE = m.Env.PyDict_SetItem(m, b, c6, x)
	a = m.M
	c7 = gE
aK:
	c8 = 0
	if c8 <= c7 {
		goto aL
	}
	f = c5
	i = b
	g = c8
	h = x
	goto b
aD:
	ga = m.Env.PyObject_SetItem(m, b, cO, u)
	a = m.M
	cP = ga
	goto aE
aF:
	gk = m.Env.PyObject_SetItem(m, b, cU, v)
	a = m.M
	cV = gk
	goto aG
aH:
	gv = m.Env.PyObject_SetItem(m, b, c0, w)
	a = m.M
	c1 = gv
	goto aI
aJ:
	gF = m.Env.PyObject_SetItem(m, b, c6, x)
	a = m.M
	c7 = gF
	goto aK
aL:
	c9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c9 {
		goto H
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = da
	if da != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	ac = 244
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		p = ac
		q = b
		goto d
	}
	db = 0
	dc = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[293])))
	gH = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[294])))
	gI = m.Env.PyDict_SetItem(m, l, gG, gH)
	a = m.M
	if gI < db {
		f = ac
		i = b
		g = db
		h = l
		goto b
	}
	dd = 0
	de = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[295])))
	gK = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[296])))
	gL = m.Env.PyDict_SetItem(m, l, gJ, gK)
	a = m.M
	if gL < dd {
		f = ac
		i = b
		g = dd
		h = l
		goto b
	}
	aU = 0
	ad = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[297])))
	gN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[273])))
	gO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[236])))
	gP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[298])))
	o = Fn4536(m, ad+684864, aU, gM, gN, gO, gP)
	a = m.M
	if o == aU {
		f = ac
		i = b
		g = aU
		h = l
		goto b
	}
	gQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	if ae == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gS = m.G9
	gT = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[299])))
	if gR != gS {
		goto aM
	}
	gU = m.Env.PyDict_SetItem(m, b, df, o)
	a = m.M
	dg = gU
aN:
	dh = 0
	if dh <= dg {
		goto aO
	}
	f = ac
	i = b
	g = o
	h = dh
	goto b
aM:
	gV = m.Env.PyObject_SetItem(m, b, df, o)
	a = m.M
	dg = gV
	goto aN
aO:
	di = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < di {
		goto I
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dj
	if dj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	dk = 248
	aV = 0
	af = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[300])))
	gX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[273])))
	gY = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[236])))
	gZ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[301])))
	y = Fn4536(m, af+684880, aV, gW, gX, gY, gZ)
	a = m.M
	if y == aV {
		B = dk
		C = b
		D = aV
		goto g
	}
	g0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g2 = m.G9
	g3 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[302])))
	if g1 != g2 {
		goto aP
	}
	g4 = m.Env.PyDict_SetItem(m, b, dl, y)
	a = m.M
	dm = g4
aQ:
	dn = 0
	if dm < dn {
		f = dk
		i = b
		g = y
		h = dn
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < do {
		goto J
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dp
	if dp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	dq = 255
	aW = 0
	ag = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[303])))
	g7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[273])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[236])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[304])))
	z = Fn4536(m, ag+684896, aW, g6, g7, g8, g9)
	a = m.M
	if z == aW {
		B = dq
		C = b
		D = aW
		goto g
	}
	ha = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hc = m.G9
	hd = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[305])))
	if hb != hc {
		goto aR
	}
	he = m.Env.PyDict_SetItem(m, b, dr, z)
	a = m.M
	ds = he
aS:
	dt = 0
	if ds < dt {
		f = dq
		i = b
		g = z
		h = dt
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < du {
		goto K
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dv
	if dv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	dw = 309
	aX = 0
	ah = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[306])))
	hh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[273])))
	hi = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[236])))
	hj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[307])))
	A = Fn4536(m, ah+684912, aX, hg, hh, hi, hj)
	a = m.M
	if A == aX {
		B = dw
		C = b
		D = aX
		goto g
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hm = m.G9
	hn = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[308])))
	if hl != hm {
		goto aT
	}
	ho = m.Env.PyDict_SetItem(m, b, dx, A)
	a = m.M
	dy = ho
aU:
	dz = 0
	if dy < dz {
		f = dw
		i = b
		g = A
		h = dz
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dA {
		goto L
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dB
	if dB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	dC = 13
	dD = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[264])))
	hr = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[239])))
	J = Fn4537(m, hq, hr, b)
	a = m.M
	if J == 0 {
		p = dC
		q = b
		goto d
	}
	hs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	dE = 0
	dF = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[236])))
	hu = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[264])))
	hv = m.Env.PyDict_SetItem(m, ht, hu, J)
	a = m.M
	if hv < dE {
		f = dC
		i = b
		g = J
		h = dE
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dG {
		goto M
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dH
	if dH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	dI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dI {
		goto N
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dJ
	if dJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		goto c
	}
	dK = 0
	dL = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[236])))
	hx = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[309])))
	hy = m.Env.PyDict_SetItem(m, hw, hx, Q)
	a = m.M
	if dK <= hy {
		goto aV
	}
	B = 1
	C = Q
	D = dK
	goto g
aP:
	g5 = m.Env.PyObject_SetItem(m, b, dl, y)
	a = m.M
	dm = g5
	goto aQ
aR:
	hf = m.Env.PyObject_SetItem(m, b, dr, z)
	a = m.M
	ds = hf
	goto aS
aT:
	hp = m.Env.PyObject_SetItem(m, b, dx, A)
	a = m.M
	dy = hp
	goto aU
aV:
	dM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dM {
		goto e
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN
	if dN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto e
S:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG != 0 {
		goto e
	}
	hH = m.G1
	hI = m.G3
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	m.Env.PyErr_SetString(m, hJ, hH+19994)
	a = m.M
	goto e
U:
	d5 = 0
	goto V
}
func Fn5700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[310])))
	if lN == aP {
		goto ad
	}
	eh = 942
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[311])))
	ei = Fn5675(m, l2, lP)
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
	Fn5446(m, lR, Z, Z, Z)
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
	Fn5456(m, lC+71005, eb, lC+939)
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
	lS = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[312])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[313])))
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
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[314])))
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
	em = Fn5459(m, cQ)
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
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[315])))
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
	kY = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[316])))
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
	Fn5585(m, y, u, v, t)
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
	l7 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[312])))
	cU = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[313])))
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
	ey = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[314])))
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
	op = m.G84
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
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[317])))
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
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[318])))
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
	oY = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[312])))
	dK = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[319])))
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
	ji = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[320])))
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
	pV = Fn5614(m)
	a = m.M
	if pV != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kO
	kR = m.G1
	if ag != 0 {
		goto cq
	}
	kS = 24710
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kR + kS
	pW = m.G25
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, kR+49421, b+80)
	a = m.M
cp:
	Fn5585(m, y, u, v, t)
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
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[318])))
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
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[317])))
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
	nY = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[312])))
	dm = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[319])))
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
	hB = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[320])))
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
	cV = Fn5459(m, cU)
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
	mg = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[312])))
	cW = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[313])))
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
	eG = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[321])))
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
	cX = Fn5459(m, cW)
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
	mp = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[312])))
	cY = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[313])))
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
	eN = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[322])))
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
	my = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[312])))
	c0 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[313])))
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
	eW = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[323])))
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
	cZ = Fn5459(m, cY)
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
	c1 = Fn5459(m, c0)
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
	aQ = Fn5701(m, P, av)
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
	q = Fn5445(m, bf, e9, fa, fb)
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
	fm = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[324])))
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
	mN = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[312])))
	c2 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[313])))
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
	fr = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[325])))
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
	fw = Fn5595(m, Q, ax)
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
	mW = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[312])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[313])))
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
	fN = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[314])))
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
	m5 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[312])))
	c7 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[313])))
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
	fU = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[321])))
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
	c3 = Fn5459(m, c2)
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
	c5 = Fn5459(m, c4)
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
	c8 = Fn5459(m, c7)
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
	ne = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[312])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[313])))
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
	f1 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[326])))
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
	nn = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[312])))
	db = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[313])))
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
	f8 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[327])))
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
	dd = Fn5701(m, aa, aC)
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
	da = Fn5459(m, c9)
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
	dc = Fn5459(m, db)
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
	ny = Fn5445(m, bm, gk, gl, gm)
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
	nM = Fn5614(m)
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
	gW = 24710
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gV + gW
	nN = m.G25
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = m.Env.PyErr_Format(m, nO, gV+49421, b+32)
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
	nH = m.Env.PyErr_Format(m, nG, nE+98363, b)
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
	gK = 24710
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gJ + gK
	nI = m.G25
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, gJ+49421, b+16)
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
	gK = 98896
	goto dW
dP:
	gX = 0
	nQ = m.T0[dk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	nR = Fn5617(m, nQ)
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
	gW = 98896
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
	hi = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[328])))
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
	ob = m.Env.Py_EnterRecursiveCall(m, oa+15237)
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
	dn = Fn5459(m, dm)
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
	m.Env.PyErr_SetString(m, of, od+46857)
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
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = on
	hN = 0
	oo = Fn5445(m, bw, hM, hK, hN)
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
	or = Fn5582(m, aF, ac)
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
	jF = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[330])))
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
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[328])))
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
	pm = Fn5582(m, af, O)
	a = m.M
	dV = pm
bw:
	if dV == 0 {
		goto am
	}
er:
	j5 = m.G1
	Fn5456(m, j5+71005, bN, j5+939)
	a = m.M
	Fn5593(m, y, b+184, b+180, b+188)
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
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[318])))
	k = m.Env.PyObject_VectorcallMethod(m, pu, b+144, int32(-2147483645), j7)
	a = m.M
	Fn5428(m, l0)
	a = m.M
	dW = 975
	if k != 0 {
		goto eu
	}
	j8 = 0
	Fn5585(m, y, u, v, t)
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
	oS = Fn5614(m)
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
	i0 = 24710
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iZ + i0
	oT = m.G25
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = m.Env.PyErr_Format(m, oU, iZ+49421, b+128)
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
	oN = m.Env.PyErr_Format(m, oM, oK+98363, b+96)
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
	iQ = 24710
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iP + iQ
	oO = m.G25
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oQ = m.Env.PyErr_Format(m, oP, iP+49421, b+112)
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
	iQ = 98896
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
	oX = Fn5617(m, oW)
	a = m.M
	if i2 <= oX {
		goto eE
	}
	i3 = i2
	goto bA
ex:
	i0 = 98896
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
	jh = Fn5459(m, dK)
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
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = pa
	jr = 0
	bL = Fn5445(m, aI, cy, cx, jr)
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
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[319])))
	ai = Fn5443(m, pJ)
	a = m.M
	if ai != 0 {
		goto eV
	}
	Fn5585(m, y, u, v, t)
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
	Fn5585(m, y, u, v, t)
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
	pB = m.Env.PyErr_Format(m, pA, py+98363, b+48)
	a = m.M
	kg = 0
	Fn5585(m, y, u, v, t)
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
	kj = 24710
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ki + kj
	pC = m.G25
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	pE = m.Env.PyErr_Format(m, pD, ki+49421, b+64)
	a = m.M
e0:
	Fn5585(m, y, u, v, t)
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
	kj = 98896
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
	pH = Fn5617(m, pG)
	a = m.M
	if !(ks <= pH) {
		Fn5585(m, y, u, v, t)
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
	ky = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[320])))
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
	Fn5585(m, y, u, v, t)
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
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = pR
	cD = Fn5445(m, aK, cC, cB, 0)
	a = m.M
	Fn5428(m, bV)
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
	Fn5585(m, y, u, v, t)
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
	Fn5428(m, pS)
	a = m.M
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d3
	pT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn5428(m, pT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d3
	pU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn5428(m, pU)
	a = m.M
	Fn5585(m, y, u, v, t)
	a = m.M
	aL = c
	aM = X
	aN = ah
	aO = d3
	goto j
cq:
	kS = 98896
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
func Fn5708(m *base.Module, l0 int32) int32 {
	a := m.M
	var iI, d, iJ, c4, iK, iL, iM, c5, c6, bM, b3, c7, c8, c9, da, db int32
	var dc, b4, iN, iO, iP, iQ, b5, dd, b6, de, iR, df, b7, iS, dg, iT int32
	var dh, di, dj, dk, dl, dm, dn, b8, s, a0, do, dp, b9, iU, iV, aL int32
	var bN, an, iW, iX, dq, dr, iY, ds, dt, ca, a1, iZ, i0, cb, bO, cc int32
	var cd, bP, bQ, ce, cf, bR, cg, i1, i2, du, dv, bS, i3, bT, dw, dx int32
	var i4, dy, dz, ch, bU, dA, i5, dB, dC, ci, cj, dD, dE, dF, dG, dH int32
	var ck, dI, i6, i7, i8, dJ, A, i9, dK, ao, ja, dL, jb, dM, jc, dN int32
	var jd, dO, je, dP, jf, dQ, jg, jh, dR, a2, dS, dT, dU, dV, ji, jj int32
	var dW, jk, jl, jm, jn, cl, jo, jp, jq, jr, cm, js, jt, dX, ju, jv int32
	var jw, jx, jy, jz, jA, jB, jC, aM, dY, dZ, jD, jE, jF, d0, d1, o int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, aN, d2, d3, jQ, jR, jS int32
	var d4, d5, jT, jU, i, aO, d6, d7, jV, jW, jX, d8, d9, jY, aP, ea int32
	var eb, jZ, j0, j1, ec, ed, a3, j2, j3, j4, j5, ap, j6, ee, ef, j7 int32
	var j8, j9, eg, eh, v, ei, cn, ka, kb, kc, kd, co, ej, ke, kf, kg int32
	var a4, kh, ki, kj, kk, B, kl, km, cp, ek, a5, el, em, kn, ko, kp int32
	var en, eo, a6, kq, kr, ks, kt, r, ku, bV, kv, kw, ep, cq, kx, ky int32
	var eq, kz, kA, kB, er, kC, kD, es, et, kE, kF, kG, eu, ev, a7, kH int32
	var kI, kJ, kK, aq, kL, ew, ex, kM, kN, kO, ey, ez, a8, kP, kQ, kR int32
	var kS, ar, kT, cr, eA, kU, kV, kW, eB, eC, kX, eD, kY, kZ, eE, k0 int32
	var k1, k2, k3, as, k4, k5, aQ, eF, eG, eH, eI, k6, k7, k8, eJ, eK int32
	var C, cs, eL, k9, la, lb, lc, a9, ld, le, lf, lg, R, lh, ba, eM int32
	var eN, li, lj, lk, eO, eP, D, ct, eQ, ll, lm, ln, lo, bb, lp, lq int32
	var lr, ls, S, lt, bc, eR, eS, lu, lv, lw, eT, eU, cu, lx, ly, lz int32
	var lA, cv, lB, lC, lD, lE, cw, lF, lG, lH, lI, w, eV, cx, lJ, lK int32
	var lL, lM, cy, eW, lN, lO, lP, bd, lQ, lR, lS, lT, T, lU, be, eX int32
	var eY, lV, lW, lX, eZ, e0, lY, lZ, U, l1, e1, l2, e2, l3, l4, at int32
	var e3, e4, e5, e6, l5, au, e7, V, e8, e9, fa, fb, fc, fd, l6, l7 int32
	var W, l8, fe, l9, ff, ma, mb, fg, fh, fi, fj, fk, fl, t, bW, mc int32
	var md, me, mf, fm, mg, mh, mi, mj, mk, ml, mm, bf, mn, mo, mp, mq int32
	var E, mr, ms, cz, fn, bg, fo, fp, mt, mu, mv, fq, fr, mw, mx, X int32
	var my, fs, mz, ft, mA, mB, Y, fu, fv, mC, mD, aR, fw, fx, fy, mE int32
	var av, fz, Z, fA, fB, fC, fD, fE, fF, fG, fH, fI, mF, mG, aa, mH int32
	var fJ, mI, fK, mJ, mK, fL, fM, fN, fO, fP, fQ, x, fR, cA, mL, mM int32
	var mN, mO, cB, fS, mP, mQ, mR, bh, mS, mT, mU, mV, ab, mW, bi, fT int32
	var fU, mX, mY, mZ, fV, fW, m0, m1, ac, m2, fX, m3, fY, m4, m5, aw int32
	var fZ, f0, cC, f1, m6, ax, f2, ad, f3, f4, f5, f6, f7, f8, m7, m8 int32
	var ae, m9, f9, na, ga, nb, nc, gb, gc, gd, ge, gf, gg, u, gh, bX int32
	var nd, ne, nf, ng, gi, gj, nh, ni, nj, cD, nk, nl, nm, nn, bj, no int32
	var np, nq, nr, F, ns, nt, cE, gk, bk, gl, gm, nu, nv, nw, gn, gp int32
	var nx, ny, af, nz, gq, nA, gr, nB, nC, ay, gs, gt, cF, cG, nD, nE int32
	var az, gu, ag, gv, gw, gx, gy, gz, cH, cI, cJ, cK, nF, nG, ah, nH int32
	var gA, nI, gB, nJ, nK, gC, gD, gE, gF, gG, gH, G, cL, gI, gJ, nL int32
	var nM, nN, bl, nO, nP, nQ, nR, ai, nS, bm, gK, gL, nT, nU, nV, gM int32
	var gN, H, cM, gO, gP, nW, nX, nY, bn, nZ, n0, n1, n2, I, n3, n4 int32
	var cN, gQ, bo, gR, gS, n5, n6, n7, gT, gU, p, gV, bp, n8, n9, oa int32
	var ob, gW, gX, oc, od, oe, gY, of, og, oh, oi, cO, oj, ok, ol, om int32
	var bq, on, oo, op, oq, aj, or, br, gZ, g0, os, ot, ou, g1, g2, q int32
	var g3, bs, ov, ow, ox, oy, g4, oz, oA, oB, oC, g5, g6, oD, oE, oF int32
	var cP, oG, oH, oI, oJ, bt, oK, oL, oM, oN, ak, oO, bu, g7, g8, oP int32
	var oQ, oR, g9, ha, J, cQ, hb, hc, oS, oT, oU, bv, oV, oW, oX, oY int32
	var K, oZ, o0, cR, hd, bw, he, hf, o1, o2, o3, hg, hh, y, hi, cS int32
	var hj, o4, o5, o6, cT, o7, o8, o9, pa, bx, pb, pc, pd, pe, al, pf int32
	var by, hk, hl, pg, ph, pi, hm, hn, L, cU, ho, hp, pj, pk, pl, bz int32
	var pm, pn, po, pp, N, pq, pr, cV, hq, bA, hr, hs, ps, pt, pu, ht int32
	var hu, z, hv, cW, hw, pv, pw, px, cX, py, pz, pA, pB, bB, pC, pD int32
	var pE, pF, am, pG, bC, hx, hy, pH, pI, pJ, hz, hA, cY, pK, pL, pM int32
	var pN, pO, pP, aS, pQ, pR, aT, hB, hC, pS, pT, aU, hD, hE, hF, hG int32
	var pU, pV, pW, hH, hI, hJ, hK, bD, pX, pY, pZ, p0, aA, p1, hL, hM int32
	var p2, p3, p4, hN, hO, bE, p5, p6, p7, p8, aB, p9, hP, hQ, qa, qb int32
	var qc, hR, hS, bF, qd, qe, qf, qg, aC, qh, hT, hU, qi, qj, qk, hV int32
	var hW, bG, ql, qm, qn, qo, aD, qp, hX, hY, qq, qr, qs, hZ, h0, bH int32
	var qt, qu, qv, qw, aE, qx, h1, h2, qy, qz, qA, h3, h4, bI, qB, qC int32
	var qD, qE, aF, qF, h5, h6, qG, qH, qI, h7, h8, qJ, qK, aV, h9, qL int32
	var qM, ia, ib, ic, id, qN, qO, bJ, bY, ie, ig, ih, ii, aW, ij, ik int32
	var qP, qQ, qR, il, im, f, e, g, h, in, io, cZ, bZ, b0, ip, iq int32
	var bK, bL, ir, j, k, l, n, is, it, aG, aH, aI, O, P, Q, iu int32
	var iv, aX, aY, aJ, aK, iw, ix, b1, iy, qS, qT, qU, c0, c1, iz, iA int32
	var iB, iC, b, c, qV, iD, qW, qX, c2, iE, b2, qY, iF, iG, qZ, q0 int32
	var q1, q2, q3, q4, iH, c3 int32
	var q5, aZ, q6, q7, q8, q9, ra, rb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iR, j6, kl, ku, kL, kT, lh, lt, lU, mr, mW, ns, nS, n3, or, oO
	_, _, _, _, _, _, _, _, _, _ = oZ, pf, pq, pG, p1, p9, qh, qp, qx, qF
	iI = m.G0
	d = iI - 256
	m.G0 = d
	iJ = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[331])))
	if c4 == 0 {
		goto aP
	}
	if c4 != l0 {
		goto aQ
	}
	c3 = 0
B:
	m.G0 = d + 256
	return c3
aP:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c5 + 1
aR:
	c6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[331]))) = l0
	bM = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[332]))) = bM
	b3 = 0
	if bM != 0 {
		goto aS
	}
	b = b3
	c = 1
a:
	qV = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[331])))
	if iD == 0 {
		goto aT
	}
	qW = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[332])))
	if b^1|base.B2i32(qX == 0) != 0 {
		b2 = iD
		goto aU
	}
	c2 = m.G1
	Fn5725(m, c2+91198, c, c2+2436)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[331])))
	if iE == 0 {
		goto e
	}
	b2 = iE
aU:
	qY = m.G1
	*(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[331]))) = 0
	iF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iF {
		goto e
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iG
	if iG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
e:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[331])))
	if q4 != 0 {
		goto aV
	}
	iH = -1
aW:
	c3 = iH
	goto B
aQ:
	iK = m.G1
	iL = m.G6
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	m.Env.PyErr_SetString(m, iM, iK+98155)
	a = m.M
	c3 = -1
	goto B
aS:
	c7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < c7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = c7 + 1
aX:
	c8 = m.G1
	c9 = m.Env.PyImport_AddModuleRef(m, c8+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[333]))) = c9
	if c9 == 0 {
		b = b3
		c = 1
		goto a
	}
	da = m.G1
	db = m.Env.PyImport_AddModuleRef(m, da+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[334]))) = db
	if db == 0 {
		b = b3
		c = 1
		goto a
	}
	dc = 0
	b4 = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[331])))
	iO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[333])))
	iP = m.Env.PyObject_SetAttrString(m, iN, b4+83040, iO)
	a = m.M
	if !(dc <= iP) {
		b = dc
		c = 1
		goto a
	}
	iQ = m.G7
	b5 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if b5&-65536 == 51314688 {
		goto aY
	}
	dd = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(b5) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(b5)>>(uint(dd)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	b6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b6 + 91203
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b6 + 50801
	de = d + 48
	iR = m.Env.PyOS_snprintf(m, de, int32(200), b6+74492, d+dd)
	a = m.M
	df = 1
	b7 = 0
	iS = m.Env.PyErr_WarnEx(m, b7, de, df)
	a = m.M
	if iS < b7 {
		b = b7
		c = df
		goto a
	}
aY:
	dg = 0
	iT = m.G1
	dh = m.Env.PyTuple_New(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[335]))) = dh
	if dh == 0 {
		b = dg
		c = 1
		goto a
	}
	di = 0
	dj = m.G1
	dk = m.Env.PyBytes_FromStringAndSize(m, dj+98896, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[336]))) = dk
	if dk == 0 {
		b = di
		c = 1
		goto a
	}
	dl = 0
	dm = m.G1
	dn = m.Env.PyUnicode_FromStringAndSize(m, dm+98896, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[337]))) = dn
	if dn == 0 {
		b = dl
		c = 1
		goto a
	}
	b8 = 0
	s = m.Env.PyBytes_FromStringAndSize(m, b8, int32(5058))
	a = m.M
	if s == b8 {
		b = b8
		c = 1
		goto a
	}
	a0 = s + 16
	do = 0
	dp = do
	b9 = do
aZ:
	iU = m.G1
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(iU+402176+b9))))
	aL = dp
	bN = iV | 65280
	an = b9 + 1
a0:
	if bN&1 == 0 {
		goto a1
	}
	iW = m.G1
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(iW+402176+an))))
	*(*uint8)(unsafe.Add(a, uint32(a0+aL))) = uint8(iX)
	dq = 1
	bP = aL + dq
	bQ = an + dq
a2:
	if 5058 <= uint32(bP) {
		goto a3
	}
	if bN&512 == 0 {
		dp = bP
		b9 = bQ
		goto aZ
	}
	aL = bP
	bN = int32(uint32(bN) >> 1)
	an = bQ
	goto a0
a3:
	if bQ != 3535 {
		goto a4
	}
	ce = 0
	cf = ce
	bR = ce
	cg = ce
a5:
	i1 = m.G1
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(i1+401328+bR))))
	du = i2 & 1023
	dv = 0
	bS = m.Env.PyUnicode_DecodeUTF8(m, a0+cf, du, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bS
	if bS == dv {
		bT = bS
		goto C
	}
	if uint32(cg) < 33 {
		bT = bS
		goto C
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bT = i3
C:
	if bT != 0 {
		goto a6
	}
	dw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dw {
		goto D
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dx
	if dx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	b = 0
	c = 1
	goto a
a1:
	dr = an + 2
	iY = m.G1
	ds = iY + 402176 + an
	dt = int32(*(*int8)(unsafe.Add(a, uint32(ds))))
	ca = dt & 255
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ds+1))))
	if dt <= -1 {
		goto a7
	}
	cb = dr
	bO = a1
	cc = ca
E:
	cd = bO + 3
	if cd == 0 {
		goto a8
	}
	base.MemoryCopy(m, a0+aL, a0+(aL-(cc+bO))+-3, cd)
a8:
	bP = cd + aL
	bQ = cb
	goto a2
a7:
	if !(base.I32_extend8_s(a1) < 0) {
		cb = dr
		bO = a1 & 31
		cc = a1<<2&384 + ca
		goto E
	}
	iZ = m.G1
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(iZ+402176+an+2))))
	cb = an + 3
	bO = i0
	cc = a1<<7&16256 + ca
	goto E
F:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = iB
	c = iC
	goto a
a4:
	qS = m.G1
	qT = m.G6
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	m.Env.PyErr_SetString(m, qU, qS+73750)
	a = m.M
	c0 = 1
	c1 = 0
	iz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iz {
		b = c1
		c = c0
		goto a
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iA
	if iA != 0 {
		b = c1
		c = c0
		goto a
	}
	iB = c1
	iC = c0
	goto F
a9:
	ch = dy
	bU = -132
ba:
	dA = m.G1
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(dA+402032+bU+132))))
	dB = i5 & 511
	dC = m.Env.PyBytes_FromStringAndSize(m, a0+ch, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA+818276+bU+1144))) = dC
	if dC != 0 {
		goto bb
	}
	ci = 1
	cj = 0
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dD {
		b = cj
		c = ci
		goto a
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dE
	if dE == 0 {
		iB = cj
		iC = ci
		goto F
	}
	b = cj
	c = ci
	goto a
a6:
	i4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i4+818276+bR+312))) = bT
	dy = cf + du
	dz = cg + 1
	if dz != 175 {
		cf = dy
		bR = bR + 4
		cg = dz
		goto a5
	}
	goto a9
bc:
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		goto G
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	ck = 312
bd:
	dI = 1
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6+818276+ck)))
	i8 = m.Env.PyObject_Hash(m, i7)
	a = m.M
	if i8 == -1 {
		goto be
	}
	dJ = ck + 4
	if dJ != 1144 {
		ck = dJ
		goto bd
	}
	A = 0
	i9 = m.G1
	dK = m.Env.PyLong_FromLong(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[338]))) = dK
	if dK == A {
		b = A
		c = dI
		goto a
	}
	ao = 1
	ja = m.G1
	dL = m.Env.PyLong_FromLong(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[339]))) = dL
	if dL == 0 {
		b = A
		c = ao
		goto a
	}
	jb = m.G1
	dM = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[340]))) = dM
	if dM == 0 {
		b = A
		c = ao
		goto a
	}
	jc = m.G1
	dN = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[341]))) = dN
	if dN == 0 {
		b = A
		c = ao
		goto a
	}
	jd = m.G1
	dO = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[342]))) = dO
	if dO == 0 {
		b = A
		c = ao
		goto a
	}
	je = m.G1
	dP = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[343]))) = dP
	if dP == 0 {
		b = A
		c = ao
		goto a
	}
	jf = m.G1
	dQ = m.Env.PyLong_FromLong(m, int32(76))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[344]))) = dQ
	if dQ == 0 {
		b = A
		c = ao
		goto a
	}
	jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if jg != 0 {
		goto d
	}
	jh = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = jh
	dR = 1
	a2 = m.Env.PyTuple_Pack(m, dR, d)
	a = m.M
	if a2 == 0 {
		goto bf
	}
	dS = m.G1
	dT = Fn5709(m, 0, dS+704488, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[345]))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dU {
		dW = dT
		goto bg
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dV
	if dV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bh:
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[345])))
	dW = jj
bg:
	if dW != 0 {
		goto H
	}
bf:
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk == 0 {
		goto H
	}
	b = dR
	c = 1
	goto a
bb:
	dF = bU + 4
	if dF != 0 {
		ch = ch + dB
		bU = dF
		goto ba
	}
	goto bc
d:
	iy = 1
	b = iy
	c = iy
	goto a
k:
	b = 1
	c = b1
	goto a
h:
	iw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iw {
		b1 = aJ
		goto k
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ix
	if ix != 0 {
		b1 = aJ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	b1 = aJ
	goto k
i:
	if aY == 0 {
		b1 = aX
		goto k
	}
	aJ = aX
	aK = aY
	goto h
f:
	iu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iu {
		aX = O
		aY = Q
		goto i
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iv
	if iv != 0 {
		aX = O
		aY = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aX = O
	aY = Q
	goto i
g:
	if aH == 0 {
		aX = aG
		aY = aI
		goto i
	}
	O = aG
	P = aH
	Q = aI
	goto f
c:
	is = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < is {
		aG = j
		aH = k
		aI = n
		goto g
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = it
	if it != 0 {
		aG = j
		aH = k
		aI = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aG = j
	aH = k
	aI = n
	goto g
j:
	ir = 0
	j = bK
	k = ir
	l = bL
	n = ir
	goto c
I:
	ip = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ip {
		b = i
		c = bZ
		goto a
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iq
	if iq != 0 {
		b = i
		c = bZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	b = i
	c = bZ
	goto a
b:
	in = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < in {
		goto J
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = io
	if io != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	cZ = 0
	if h == cZ {
		aG = f
		aH = g
		aI = cZ
		goto g
	}
	j = f
	k = g
	l = h
	n = cZ
	goto c
be:
	b = 0
	c = dI
	goto a
H:
	jl = m.Env.PyErr_Occurred(m)
	a = m.M
	if jl != 0 {
		goto d
	}
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[346])))
	if jn == 0 {
		goto bi
	}
	cl = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[331])))
	jp = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[347])))
	jq = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[348])))
	jr = m.Env.PyObject_SetAttr(m, jo, jp, jq)
	a = m.M
	if jr < 0 {
		goto d
	}
bi:
	cm = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cm == 0 {
		goto d
	}
	js = m.G1
	jt = m.Env.PyDict_GetItemString(m, cm, js+91203)
	a = m.M
	if jt != 0 {
		goto bj
	}
	dX = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[331])))
	jv = m.Env.PyDict_SetItemString(m, cm, dX+91203, ju)
	a = m.M
	if jv < 0 {
		goto d
	}
bj:
	jw = Fn5710(m)
	a = m.M
	if jw < 0 {
		goto d
	}
	jx = Fn5711(m)
	a = m.M
	if jx < 0 {
		goto d
	}
	jy = Fn5712(m)
	a = m.M
	if jy < 0 {
		goto d
	}
	jz = Fn5713(m)
	a = m.M
	if jz < 0 {
		goto d
	}
	jA = Fn5714(m)
	a = m.M
	if jA < 0 {
		goto d
	}
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[349])))
	aM = Fn5715(m, jC)
	a = m.M
	if aM == 0 {
		b = 1
		c = 7
		goto a
	}
	dY = 0
	dZ = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[332])))
	jE = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[349])))
	jF = m.Env.PyDict_SetItem(m, jD, jE, aM)
	a = m.M
	if !(dY <= jF) {
		f = 7
		e = aM
		g = dY
		h = 0
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d0 {
		goto K
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d1
	if d1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	o = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = jP
	q5 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[360])))
	aZ = 32
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = base.I64_rotl(q5, aZ)
	q6 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = base.I64_rotl(q6, aZ)
	q7 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = base.I64_rotl(q7, aZ)
	q8 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = base.I64_rotl(q8, aZ)
	q9 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = base.I64_rotl(q9, aZ)
	ra = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = base.I64_rotl(ra, aZ)
	aN = Fn5716(m, d+48, 22)
	a = m.M
	if aN == 0 {
		b = 1
		c = 10
		goto a
	}
	d2 = 0
	d3 = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[332])))
	jR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[366])))
	jS = m.Env.PyDict_SetItem(m, jQ, jR, aN)
	a = m.M
	if !(d2 <= jS) {
		f = 10
		e = aN
		g = d2
		h = 0
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d4 {
		goto L
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d5
	if d5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
L:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jU
	i = 1
	aO = Fn5716(m, d+48, i)
	a = m.M
	if aO == 0 {
		b = i
		c = 28
		goto a
	}
	d6 = 0
	d7 = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[332])))
	jW = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[368])))
	jX = m.Env.PyDict_SetItem(m, jV, jW, aO)
	a = m.M
	if !(d6 <= jX) {
		f = 28
		e = aO
		g = d6
		h = 0
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d8 {
		goto M
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d9
	if d9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
M:
	jY = m.G1
	rb = *(*int64)(unsafe.Add(a, uint32(jY)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = rb
	aP = m.Env.PyTuple_FromArray(m, d+48, int32(2))
	a = m.M
	if aP == 0 {
		b = i
		c = 30
		goto a
	}
	ea = 0
	eb = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[332])))
	j0 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[370])))
	j1 = m.Env.PyDict_SetItem(m, jZ, j0, aP)
	a = m.M
	if !(ea <= j1) {
		f = 30
		e = aP
		g = ea
		h = 0
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ec {
		goto N
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ed
	if ed != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
N:
	a3 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[371])))
	j3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[372])))
	j4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[332])))
	j5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[373])))
	ap = Fn5717(m, a3+704088, j2, j3, j4, j5)
	a = m.M
	if ap == 0 {
		b = i
		c = 32
		goto a
	}
	j6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	ee = 0
	ef = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[332])))
	j8 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[371])))
	j9 = m.Env.PyDict_SetItem(m, j7, j8, ap)
	a = m.M
	if !(ee <= j9) {
		f = 32
		e = ap
		g = ee
		h = 0
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eg {
		goto O
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eh
	if eh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
O:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		b = i
		c = 49
		goto a
	}
	ei = 0
	cn = 49
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[374])))
	kc = m.G31
	kd = m.Env.PyDict_SetItem(m, v, kb, kc)
	a = m.M
	if !(ei <= kd) {
		f = cn
		e = v
		g = ei
		h = 0
		goto b
	}
	co = 0
	ej = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[375])))
	kf = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[338])))
	kg = m.Env.PyDict_SetItem(m, v, ke, kf)
	a = m.M
	if !(co <= kg) {
		f = cn
		e = v
		g = co
		h = 0
		goto b
	}
	a4 = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[354])))
	ki = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[372])))
	kj = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[332])))
	kk = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[376])))
	B = Fn5717(m, a4+704104, kh, ki, kj, kk)
	a = m.M
	if B == 0 {
		f = cn
		e = v
		g = co
		h = 0
		goto b
	}
	kl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	km = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = cp
	ek = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ek {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = ek + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = v
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a5 + 1
	if a5 == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	el = 0
	em = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[332])))
	ko = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[354])))
	kp = m.Env.PyDict_SetItem(m, kn, ko, B)
	a = m.M
	if !(el <= kp) {
		j = 49
		k = el
		l = B
		n = 0
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < en {
		goto P
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eo
	if eo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	a6 = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[355])))
	kr = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[372])))
	ks = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[332])))
	kt = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[378])))
	r = Fn5717(m, a6+704120, kq, kr, ks, kt)
	a = m.M
	if r == 0 {
		b = i
		c = 70
		goto a
	}
	ku = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	bV = 0
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[379])))
	ep = m.Env.PyObject_CallObject(m, kw, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = ep
	cq = 70
	if ep == 0 {
		j = cq
		k = bV
		l = r
		n = 0
		goto c
	}
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[368])))
	eq = Fn5718(m, ky)
	a = m.M
	if eq == 0 {
		j = cq
		k = bV
		l = r
		n = 0
		goto c
	}
	kz = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(kz)+8)) = eq
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[368])))
	er = Fn5718(m, kB)
	a = m.M
	if er == 0 {
		j = 71
		k = bV
		l = r
		n = 0
		goto c
	}
	kC = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(kC)+12)) = er
	kD = m.G2
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = kD + 3283
	es = 0
	et = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[332])))
	kF = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[355])))
	kG = m.Env.PyDict_SetItem(m, kE, kF, r)
	a = m.M
	if !(es <= kG) {
		j = cq
		k = es
		l = r
		n = 0
		goto c
	}
	eu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eu {
		goto Q
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ev
	if ev != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	a7 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[380])))
	kI = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[372])))
	kJ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[332])))
	kK = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[381])))
	aq = Fn5717(m, a7+704136, kH, kI, kJ, kK)
	a = m.M
	if aq == 0 {
		b = i
		c = 135
		goto a
	}
	kL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	ew = 0
	ex = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[332])))
	kN = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[380])))
	kO = m.Env.PyDict_SetItem(m, kM, kN, aq)
	a = m.M
	if !(ew <= kO) {
		j = 135
		k = ew
		l = aq
		n = 0
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ey {
		goto R
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ez
	if ez != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	a8 = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[364])))
	kQ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[372])))
	kR = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[332])))
	kS = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[382])))
	ar = Fn5717(m, a8+704152, kP, kQ, kR, kS)
	a = m.M
	if ar == 0 {
		b = i
		c = 142
		goto a
	}
	kT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	cr = 0
	eA = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[332])))
	kV = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[364])))
	kW = m.Env.PyDict_SetItem(m, kU, kV, ar)
	a = m.M
	if !(cr <= kW) {
		j = 142
		k = cr
		l = ar
		n = 0
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
S:
	kX = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[383])))
	kY = m.G37
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if eE == 0 {
		goto bl
	}
	k0 = m.G37
	k1 = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, k0, eD)
	a = m.M
	as = k1
bm:
	if as != 0 {
		goto bn
	}
	b = i
	c = 153
	goto a
bl:
	k2 = m.G37
	k3 = m.Env.PyObject_GetAttr(m, k2, eD)
	a = m.M
	as = k3
	goto bm
bn:
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[384])))
	aQ = Fn5720(m, as, k5)
	a = m.M
	if aQ == 0 {
		j = 153
		k = cr
		l = as
		n = 0
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eF {
		goto T
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eG
	if eG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
T:
	eH = 0
	eI = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[332])))
	k7 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[385])))
	k8 = m.Env.PyDict_SetItem(m, k6, k7, aQ)
	a = m.M
	if !(eH <= k8) {
		f = 153
		e = aQ
		g = eH
		h = 0
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eJ {
		goto U
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK
	if eK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
U:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		b = i
		c = 155
		goto a
	}
	cs = 0
	eL = 155
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[374])))
	lb = m.G31
	lc = m.Env.PyDict_SetItem(m, C, la, lb)
	a = m.M
	if !(cs <= lc) {
		f = eL
		e = C
		g = cs
		h = 0
		goto b
	}
	a9 = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[386])))
	le = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[372])))
	lf = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[332])))
	lg = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[387])))
	R = Fn5717(m, a9+704168, ld, le, lf, lg)
	a = m.M
	if R == 0 {
		f = eL
		e = C
		g = cs
		h = 0
		goto b
	}
	lh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+68)) = C
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ba + 1
	if ba == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	eM = 0
	eN = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[332])))
	lj = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[386])))
	lk = m.Env.PyDict_SetItem(m, li, lj, R)
	a = m.M
	if !(eM <= lk) {
		j = 155
		k = eM
		l = R
		n = 0
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eO {
		goto V
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eP
	if eP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
V:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		b = i
		c = 167
		goto a
	}
	ct = 0
	eQ = 167
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[374])))
	ln = m.G30
	lo = m.Env.PyDict_SetItem(m, D, lm, ln)
	a = m.M
	if !(ct <= lo) {
		j = eQ
		k = ct
		l = D
		n = 0
		goto c
	}
	bb = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[365])))
	lq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[372])))
	lr = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[332])))
	ls = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[388])))
	S = Fn5717(m, bb+704184, lp, lq, lr, ls)
	a = m.M
	if S == 0 {
		j = eQ
		k = ct
		l = D
		n = 0
		goto c
	}
	lt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = D
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bc + 1
	if bc == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	eR = 0
	eS = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[332])))
	lv = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[365])))
	lw = m.Env.PyDict_SetItem(m, lu, lv, S)
	a = m.M
	if !(eR <= lw) {
		f = 167
		e = S
		g = eR
		h = 0
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eT {
		goto W
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eU
	if eU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	cu = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[332])))
	ly = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[389])))
	lz = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[390])))
	lA = m.Env.PyDict_SetItem(m, lx, ly, lz)
	a = m.M
	if !(0 <= lA) {
		b = i
		c = 198
		goto a
	}
	cv = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[332])))
	lC = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[391])))
	lD = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[392])))
	lE = m.Env.PyDict_SetItem(m, lB, lC, lD)
	a = m.M
	if !(0 <= lE) {
		b = i
		c = 206
		goto a
	}
	cw = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[332])))
	lG = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[393])))
	lH = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[394])))
	lI = m.Env.PyDict_SetItem(m, lF, lG, lH)
	a = m.M
	if !(0 <= lI) {
		b = i
		c = 221
		goto a
	}
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = i
		c = 231
		goto a
	}
	eV = 0
	cx = 231
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[374])))
	lL = m.G31
	lM = m.Env.PyDict_SetItem(m, w, lK, lL)
	a = m.M
	if !(eV <= lM) {
		f = cx
		e = w
		g = eV
		h = 0
		goto b
	}
	cy = 0
	eW = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[375])))
	lO = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[338])))
	lP = m.Env.PyDict_SetItem(m, w, lN, lO)
	a = m.M
	if !(cy <= lP) {
		f = cx
		e = w
		g = cy
		h = 0
		goto b
	}
	bd = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[356])))
	lR = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[372])))
	lS = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[332])))
	lT = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[395])))
	T = Fn5717(m, bd+704200, lQ, lR, lS, lT)
	a = m.M
	if T == 0 {
		f = cx
		e = w
		g = cy
		h = 0
		goto b
	}
	lU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = w
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = be + 1
	if be == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	eX = 0
	eY = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[332])))
	lW = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[356])))
	lX = m.Env.PyDict_SetItem(m, lV, lW, T)
	a = m.M
	if !(eX <= lX) {
		j = 231
		k = eX
		l = T
		n = 0
		goto c
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eZ {
		goto X
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e0
	if e0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[389])))
	U = Fn5718(m, lZ)
	a = m.M
	if U == 0 {
		b = i
		c = 233
		goto a
	}
	l1 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[396])))
	l2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if e2 == 0 {
		goto bo
	}
	l3 = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, U, e1)
	a = m.M
	at = l3
bp:
	if at != 0 {
		goto bq
	}
	O = 233
	P = U
	Q = 0
	goto f
bo:
	l4 = m.Env.PyObject_GetAttr(m, U, e1)
	a = m.M
	at = l4
	goto bp
bq:
	e3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e3 {
		goto Y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e4
	if e4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Y:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e5
	e6 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l5
	au = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[398])))
	if au == e5 {
		fc = at
		goto br
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e7 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = e7 + 1
bs:
	V = m.Env.PyObject_Vectorcall(m, at, d+52, int32(-2147483648), au)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e8 {
		goto Z
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e9
	if e9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Z:
	fa = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fa {
		goto aa
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fb
	if fb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aa:
	if V != 0 {
		goto bt
	}
	fc = 0
br:
	aX = 233
	aY = fc
	goto i
bt:
	fd = 233
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[356])))
	W = Fn5718(m, l7)
	a = m.M
	if W == 0 {
		bK = fd
		bL = V
		goto j
	}
	l8 = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[399])))
	l9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(l9)+76))
	if ff == 0 {
		goto bu
	}
	ma = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, W, fe, V)
	a = m.M
	fg = ma
bv:
	fh = 0
	if fg < fh {
		j = fd
		k = fh
		l = V
		n = W
		goto c
	}
	fi = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fi {
		goto ab
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fj
	if fj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ab:
	fk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fk {
		goto ac
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fl
	if fl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto bw
	}
	b = i
	c = 235
	goto a
bu:
	mb = m.Env.PyObject_SetAttr(m, W, fe, V)
	a = m.M
	fg = mb
	goto bv
bw:
	bW = 235
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[374])))
	me = m.G31
	mf = m.Env.PyDict_SetItem(m, t, md, me)
	a = m.M
	if mf < 0 {
		aJ = bW
		aK = t
		goto h
	}
	fm = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[400])))
	mh = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[401])))
	mi = m.Env.PyDict_SetItem(m, t, mg, mh)
	a = m.M
	if mi < 0 {
		aJ = bW
		aK = t
		goto h
	}
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[402])))
	ml = m.G30
	mm = m.Env.PyDict_SetItem(m, t, mk, ml)
	a = m.M
	if mm < 0 {
		aJ = bW
		aK = t
		goto h
	}
	bf = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[357])))
	mo = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[372])))
	mp = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[332])))
	mq = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[403])))
	E = Fn5717(m, bf+704216, mn, mo, mp, mq)
	a = m.M
	if E == 0 {
		aJ = bW
		aK = t
		goto h
	}
	mr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	ms = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = cz
	fn = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fn {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fn + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(E)+68)) = t
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bg + 1
	if bg == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	fo = 0
	fp = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[332])))
	mu = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[357])))
	mv = m.Env.PyDict_SetItem(m, mt, mu, E)
	a = m.M
	if !(fo <= mv) {
		j = 235
		k = fo
		l = E
		n = 0
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fq {
		goto ad
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fr
	if fr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ad:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[391])))
	X = Fn5718(m, mx)
	a = m.M
	if X == 0 {
		b = i
		c = 248
		goto a
	}
	my = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[396])))
	mz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if ft == 0 {
		goto by
	}
	mA = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, X, fs)
	a = m.M
	Y = mA
bz:
	if Y != 0 {
		goto bA
	}
	O = 248
	P = X
	Q = 0
	goto f
by:
	mB = m.Env.PyObject_GetAttr(m, X, fs)
	a = m.M
	Y = mB
	goto bz
bA:
	fu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fu {
		goto ae
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fv
	if fv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[393])))
	aR = Fn5718(m, mD)
	a = m.M
	if aR == 0 {
		fw = 0
		f = 249
		e = Y
		g = fw
		h = fw
		goto b
	}
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fx
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aR
	fy = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = mE
	av = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[405])))
	if av == fx {
		fH = Y
		fI = aR
		goto bB
	}
	fz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fz {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fz + 1
bC:
	Z = m.Env.PyObject_Vectorcall(m, Y, d+52, int32(-2147483648), av)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fA {
		goto af
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fB
	if fB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
af:
	fC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fC {
		goto ag
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fD
	if fD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ag:
	fE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fE {
		goto ah
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fF
	if fF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ah:
	if Z != 0 {
		goto bD
	}
	fG = 0
	fH = fG
	fI = fG
bB:
	cH = 248
	cI = fH
	cJ = fI
bE:
	cK = 0
	if cI == cK {
		aG = cH
		aH = cJ
		aI = cK
		goto g
	}
	f = cH
	e = cI
	g = cJ
	h = cK
	goto b
bF:
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[359])))
	ah = Fn5718(m, nG)
	a = m.M
	if ah != 0 {
		goto bG
	}
	bK = 265
	bL = ag
	goto j
bD:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[357])))
	aa = Fn5718(m, mG)
	a = m.M
	if aa == 0 {
		bK = 248
		bL = Z
		goto j
	}
	mH = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[399])))
	mI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(mI)+76))
	if fK == 0 {
		goto bH
	}
	mJ = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, aa, fJ, Z)
	a = m.M
	fL = mJ
bI:
	fM = 0
	if fM <= fL {
		goto bJ
	}
	f = 248
	e = aa
	g = fM
	h = Z
	goto b
bH:
	mK = m.Env.PyObject_SetAttr(m, aa, fJ, Z)
	a = m.M
	fL = mK
	goto bI
bJ:
	fN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fN {
		goto ai
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fO
	if fO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ai:
	fP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fP {
		goto aj
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fQ
	if fQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aj:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		b = i
		c = 251
		goto a
	}
	fR = 0
	cA = 251
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[374])))
	mN = m.G31
	mO = m.Env.PyDict_SetItem(m, x, mM, mN)
	a = m.M
	if !(fR <= mO) {
		f = cA
		e = x
		g = fR
		h = 0
		goto b
	}
	cB = 0
	fS = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[375])))
	mQ = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[338])))
	mR = m.Env.PyDict_SetItem(m, x, mP, mQ)
	a = m.M
	if !(cB <= mR) {
		f = cA
		e = x
		g = cB
		h = 0
		goto b
	}
	bh = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[358])))
	mT = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[372])))
	mU = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[332])))
	mV = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[406])))
	ab = Fn5717(m, bh+704232, mS, mT, mU, mV)
	a = m.M
	if ab == 0 {
		f = cA
		e = x
		g = cB
		h = 0
		goto b
	}
	mW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+68)) = x
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bi + 1
	if bi == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	fT = 0
	fU = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[332])))
	mY = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[358])))
	mZ = m.Env.PyDict_SetItem(m, mX, mY, ab)
	a = m.M
	if !(fT <= mZ) {
		j = 251
		k = fT
		l = ab
		n = 0
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fV {
		goto ak
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fW
	if fW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ak:
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[389])))
	ac = Fn5718(m, m1)
	a = m.M
	if ac == 0 {
		b = i
		c = 254
		goto a
	}
	m2 = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[396])))
	m3 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if fY == 0 {
		goto bK
	}
	m4 = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, ac, fX)
	a = m.M
	aw = m4
bL:
	if aw != 0 {
		goto bM
	}
	bZ = 254
	b0 = ac
	goto I
bK:
	m5 = m.Env.PyObject_GetAttr(m, ac, fX)
	a = m.M
	aw = m5
	goto bL
bM:
	fZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fZ {
		goto al
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f0
	if f0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cC
	f1 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = m6
	ax = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[398])))
	if ax == cC {
		f7 = aw
		goto bN
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f2 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = f2 + 1
bO:
	ad = m.Env.PyObject_Vectorcall(m, aw, d+52, int32(-2147483648), ax)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f3 {
		goto am
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = f4
	if f4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
am:
	f5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f5 {
		goto an
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f6
	if f6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
an:
	if ad != 0 {
		goto bP
	}
	f7 = 0
bN:
	aG = 254
	aH = f7
	aI = cC
	goto g
bP:
	f8 = 254
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[358])))
	ae = Fn5718(m, m8)
	a = m.M
	if ae == 0 {
		bK = f8
		bL = ad
		goto j
	}
	m9 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[399])))
	na = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(na)+76))
	if ga == 0 {
		goto bQ
	}
	nb = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, ae, f9, ad)
	a = m.M
	gb = nb
bR:
	gc = 0
	if gb < gc {
		j = f8
		k = ae
		l = ad
		n = gc
		goto c
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gd {
		goto ao
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ge
	if ge != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ao:
	gf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gf {
		goto ap
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gg
	if gg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ap:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto bS
	}
	b = i
	c = 256
	goto a
bQ:
	nc = m.Env.PyObject_SetAttr(m, ae, f9, ad)
	a = m.M
	gb = nc
	goto bR
bS:
	gh = 0
	bX = 256
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[374])))
	nf = m.G31
	ng = m.Env.PyDict_SetItem(m, u, ne, nf)
	a = m.M
	if ng < gh {
		O = bX
		P = u
		Q = gh
		goto f
	}
	gi = 0
	gj = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[400])))
	ni = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[401])))
	nj = m.Env.PyDict_SetItem(m, u, nh, ni)
	a = m.M
	if nj < gi {
		O = bX
		P = u
		Q = gi
		goto f
	}
	cD = 0
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[402])))
	nm = m.G30
	nn = m.Env.PyDict_SetItem(m, u, nl, nm)
	a = m.M
	if nn < cD {
		O = bX
		P = u
		Q = cD
		goto f
	}
	bj = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[359])))
	np = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[372])))
	nq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[332])))
	nr = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[408])))
	F = Fn5717(m, bj+704248, no, np, nq, nr)
	a = m.M
	if F == 0 {
		O = bX
		P = u
		Q = cD
		goto f
	}
	ns = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	nt = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = cE
	gk = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gk {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = gk + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = u
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bk + 1
	if bk == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	gl = 0
	gm = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[332])))
	nv = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[359])))
	nw = m.Env.PyDict_SetItem(m, nu, nv, F)
	a = m.M
	if !(gl <= nw) {
		j = 256
		k = gl
		l = F
		n = 0
		goto c
	}
	gn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gn {
		goto aq
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gp
	if gp != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aq:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[391])))
	af = Fn5718(m, ny)
	a = m.M
	if af == 0 {
		b = i
		c = 265
		goto a
	}
	nz = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[396])))
	nA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if gr == 0 {
		goto bU
	}
	nB = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, af, gq)
	a = m.M
	ay = nB
bV:
	if ay != 0 {
		goto bW
	}
	bZ = 265
	b0 = af
	goto I
bU:
	nC = m.Env.PyObject_GetAttr(m, af, gq)
	a = m.M
	ay = nC
	goto bV
bW:
	gs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gs {
		goto ar
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gt
	if gt != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ar:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cF
	cG = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = nE
	az = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[405])))
	if az == cF {
		gz = ay
		goto bX
	}
	gu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gu {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gu + 1
bY:
	ag = m.Env.PyObject_Vectorcall(m, ay, d+52, int32(-2147483648), az)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gv {
		goto as
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gw
	if gw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
as:
	gx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gx {
		goto at
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gy
	if gy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	if ag != 0 {
		goto bF
	}
	gz = 0
bX:
	cH = 265
	cI = gz
	cJ = cF
	goto bE
bG:
	nH = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[399])))
	nI = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(nI)+76))
	if gB == 0 {
		goto bZ
	}
	nJ = m.T0[gB].(func(*base.Module, int32, int32, int32) int32)(m, ah, gA, ag)
	a = m.M
	gC = nJ
b0:
	gD = 0
	if gD <= gC {
		goto b1
	}
	f = 265
	e = ah
	g = gD
	h = ag
	goto b
bZ:
	nK = m.Env.PyObject_SetAttr(m, ah, gA, ag)
	a = m.M
	gC = nK
	goto b0
b1:
	gE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gE {
		goto au
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gF
	if gF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
au:
	gG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gG {
		goto av
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gH
	if gH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
av:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		b = i
		c = 272
		goto a
	}
	cL = 0
	gI = 272
	gJ = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[375])))
	nM = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[338])))
	nN = m.Env.PyDict_SetItem(m, G, nL, nM)
	a = m.M
	if !(cL <= nN) {
		f = gI
		e = G
		g = cL
		h = 0
		goto b
	}
	bl = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[411])))
	nP = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[372])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[332])))
	nR = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[412])))
	ai = Fn5717(m, bl+704264, nO, nP, nQ, nR)
	a = m.M
	if ai == 0 {
		f = gI
		e = G
		g = cL
		h = 0
		goto b
	}
	nS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+68)) = G
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bm + 1
	if bm == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	gK = 0
	gL = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[332])))
	nU = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[411])))
	nV = m.Env.PyDict_SetItem(m, nT, nU, ai)
	a = m.M
	if !(gK <= nV) {
		j = 272
		k = gK
		l = ai
		n = 0
		goto c
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gM {
		goto aw
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gN
	if gN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		b = i
		c = 287
		goto a
	}
	cM = 0
	gO = 287
	gP = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[400])))
	nX = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[401])))
	nY = m.Env.PyDict_SetItem(m, H, nW, nX)
	a = m.M
	if !(cM <= nY) {
		j = gO
		k = cM
		l = H
		n = 0
		goto c
	}
	bn = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[360])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[372])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[332])))
	n2 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[413])))
	I = Fn5717(m, bn+704280, nZ, n0, n1, n2)
	a = m.M
	if I == 0 {
		j = gO
		k = cM
		l = H
		n = 0
		goto c
	}
	n3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	n4 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = cN
	gQ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gQ {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gQ + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(I)+68)) = H
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bo + 1
	if bo == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	gR = 0
	gS = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[332])))
	n6 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[360])))
	n7 = m.Env.PyDict_SetItem(m, n5, n6, I)
	a = m.M
	if !(gR <= n7) {
		f = 287
		e = I
		g = gR
		h = 0
		goto b
	}
	gT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gT {
		goto ax
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gU
	if gU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ax:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		b = i
		c = 313
		goto a
	}
	gV = 0
	bp = 313
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[414])))
	oa = m.G30
	ob = m.Env.PyDict_SetItem(m, p, n9, oa)
	a = m.M
	if !(gV <= ob) {
		f = bp
		e = p
		g = gV
		h = 0
		goto b
	}
	gW = 0
	gX = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[375])))
	od = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[338])))
	oe = m.Env.PyDict_SetItem(m, p, oc, od)
	a = m.M
	if !(gW <= oe) {
		f = bp
		e = p
		g = gW
		h = 0
		goto b
	}
	gY = 0
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[415])))
	oh = m.G30
	oi = m.Env.PyDict_SetItem(m, p, og, oh)
	a = m.M
	if !(gY <= oi) {
		f = bp
		e = p
		g = gY
		h = 0
		goto b
	}
	cO = 0
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[416])))
	ol = m.G30
	om = m.Env.PyDict_SetItem(m, p, ok, ol)
	a = m.M
	if !(cO <= om) {
		f = bp
		e = p
		g = cO
		h = 0
		goto b
	}
	bq = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[417])))
	oo = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[372])))
	op = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[332])))
	oq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[418])))
	aj = Fn5717(m, bq+704296, on, oo, op, oq)
	a = m.M
	if aj == 0 {
		f = bp
		e = p
		g = cO
		h = 0
		goto b
	}
	or = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+68)) = p
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = br + 1
	if br == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	gZ = 0
	g0 = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[332])))
	ot = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[417])))
	ou = m.Env.PyDict_SetItem(m, os, ot, aj)
	a = m.M
	if !(gZ <= ou) {
		j = 313
		k = gZ
		l = aj
		n = 0
		goto c
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g1 {
		goto ay
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g2
	if g2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ay:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		b = i
		c = 336
		goto a
	}
	g3 = 0
	bs = 336
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[414])))
	ox = m.G30
	oy = m.Env.PyDict_SetItem(m, q, ow, ox)
	a = m.M
	if !(g3 <= oy) {
		j = bs
		k = g3
		l = q
		n = 0
		goto c
	}
	g4 = 0
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[416])))
	oB = m.G30
	oC = m.Env.PyDict_SetItem(m, q, oA, oB)
	a = m.M
	if !(g4 <= oC) {
		j = bs
		k = g4
		l = q
		n = 0
		goto c
	}
	g5 = 0
	g6 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[400])))
	oE = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[419])))
	oF = m.Env.PyDict_SetItem(m, q, oD, oE)
	a = m.M
	if !(g5 <= oF) {
		j = bs
		k = g5
		l = q
		n = 0
		goto c
	}
	cP = 0
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[402])))
	oI = m.G30
	oJ = m.Env.PyDict_SetItem(m, q, oH, oI)
	a = m.M
	if !(cP <= oJ) {
		j = bs
		k = cP
		l = q
		n = 0
		goto c
	}
	bt = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[362])))
	oL = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[372])))
	oM = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[332])))
	oN = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[420])))
	ak = Fn5717(m, bt+704312, oK, oL, oM, oN)
	a = m.M
	if ak == 0 {
		j = bs
		k = cP
		l = q
		n = 0
		goto c
	}
	oO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = q
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bu + 1
	if bu == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	g7 = 0
	g8 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[332])))
	oQ = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[362])))
	oR = m.Env.PyDict_SetItem(m, oP, oQ, ak)
	a = m.M
	if !(g7 <= oR) {
		f = 336
		e = ak
		g = g7
		h = 0
		goto b
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < g9 {
		goto az
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ha
	if ha != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		b = i
		c = 361
		goto a
	}
	cQ = 0
	hb = 361
	hc = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[375])))
	oT = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[338])))
	oU = m.Env.PyDict_SetItem(m, J, oS, oT)
	a = m.M
	if !(cQ <= oU) {
		f = hb
		e = J
		g = cQ
		h = 0
		goto b
	}
	bv = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[421])))
	oW = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[372])))
	oX = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[332])))
	oY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[422])))
	K = Fn5717(m, bv+704328, oV, oW, oX, oY)
	a = m.M
	if K == 0 {
		f = hb
		e = J
		g = cQ
		h = 0
		goto b
	}
	oZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	o0 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = cR
	hd = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hd {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hd + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(K)+68)) = J
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bw + 1
	if bw == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	he = 0
	hf = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[332])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[421])))
	o3 = m.Env.PyDict_SetItem(m, o1, o2, K)
	a = m.M
	if !(he <= o3) {
		j = 361
		k = he
		l = K
		n = 0
		goto c
	}
	hg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hg {
		goto aA
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hh
	if hh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aA:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		b = i
		c = 374
		goto a
	}
	hi = 0
	cS = 374
	hj = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[400])))
	o5 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[401])))
	o6 = m.Env.PyDict_SetItem(m, y, o4, o5)
	a = m.M
	if !(hi <= o6) {
		j = cS
		k = hi
		l = y
		n = 0
		goto c
	}
	cT = 0
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[402])))
	o9 = m.G30
	pa = m.Env.PyDict_SetItem(m, y, o8, o9)
	a = m.M
	if !(cT <= pa) {
		j = cS
		k = cT
		l = y
		n = 0
		goto c
	}
	bx = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[361])))
	pc = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[372])))
	pd = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[332])))
	pe = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[423])))
	al = Fn5717(m, bx+704344, pb, pc, pd, pe)
	a = m.M
	if al == 0 {
		j = cS
		k = cT
		l = y
		n = 0
		goto c
	}
	pf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = y
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = by + 1
	if by == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	hk = 0
	hl = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[332])))
	ph = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[361])))
	pi = m.Env.PyDict_SetItem(m, pg, ph, al)
	a = m.M
	if !(hk <= pi) {
		f = 374
		e = al
		g = hk
		h = 0
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hm {
		goto aB
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hn
	if hn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aB:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		b = i
		c = 384
		goto a
	}
	cU = 0
	ho = 384
	hp = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[375])))
	pk = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[338])))
	pl = m.Env.PyDict_SetItem(m, L, pj, pk)
	a = m.M
	if !(cU <= pl) {
		f = ho
		e = L
		g = cU
		h = 0
		goto b
	}
	bz = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[424])))
	pn = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[372])))
	po = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[332])))
	pp = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[425])))
	N = Fn5717(m, bz+704360, pm, pn, po, pp)
	a = m.M
	if N == 0 {
		f = ho
		e = L
		g = cU
		h = 0
		goto b
	}
	pq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	pr = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = cV
	hq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hq {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = hq + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(N)+68)) = L
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bA + 1
	if bA == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	hr = 0
	hs = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[332])))
	pt = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[424])))
	pu = m.Env.PyDict_SetItem(m, ps, pt, N)
	a = m.M
	if !(hr <= pu) {
		j = 384
		k = hr
		l = N
		n = 0
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ht {
		goto aC
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hu
	if hu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aC:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		b = i
		c = 398
		goto a
	}
	hv = 0
	cW = 398
	hw = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[400])))
	pw = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[401])))
	px = m.Env.PyDict_SetItem(m, z, pv, pw)
	a = m.M
	if !(hv <= px) {
		j = cW
		k = hv
		l = z
		n = 0
		goto c
	}
	cX = 0
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[402])))
	pA = m.G30
	pB = m.Env.PyDict_SetItem(m, z, pz, pA)
	a = m.M
	if !(cX <= pB) {
		j = cW
		k = cX
		l = z
		n = 0
		goto c
	}
	bB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[363])))
	pD = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[372])))
	pE = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[332])))
	pF = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[426])))
	am = Fn5717(m, bB+704376, pC, pD, pE, pF)
	a = m.M
	if am == 0 {
		j = cW
		k = cX
		l = z
		n = 0
		goto c
	}
	pG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+68)) = z
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bC + 1
	if bC == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	hx = 0
	hy = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[332])))
	pI = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[363])))
	pJ = m.Env.PyDict_SetItem(m, pH, pI, am)
	a = m.M
	if !(hx <= pJ) {
		f = 398
		e = am
		g = hx
		h = 0
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hz {
		goto aD
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hA
	if hA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aD:
	cY = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[332])))
	pL = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[427])))
	pM = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[344])))
	pN = m.Env.PyDict_SetItem(m, pK, pL, pM)
	a = m.M
	if !(0 <= pN) {
		b = i
		c = 412
		goto a
	}
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[427])))
	aS = Fn5718(m, pP)
	a = m.M
	if aS == 0 {
		b = i
		c = 413
		goto a
	}
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[343])))
	aT = Fn5721(m, aS, pR, 4)
	a = m.M
	if aT != 0 {
		goto b5
	}
	hH = aS
	hI = 0
b6:
	f = 413
	e = hH
	g = hI
	h = 0
	goto b
b7:
	hJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hJ {
		goto aE
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hK
	if hK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aE:
	bD = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[350])))
	pY = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[372])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[332])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[428])))
	aA = Fn5717(m, bD+704392, pX, pY, pZ, p0)
	a = m.M
	if aA != 0 {
		goto b8
	}
	b = i
	c = 415
	goto a
b5:
	hB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hB {
		goto aF
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hC
	if hC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aF:
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[342])))
	aU = Fn5722(m, aT, pT)
	a = m.M
	if aU == 0 {
		bK = 413
		bL = aT
		goto j
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hD {
		goto aG
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hE
	if hE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aG:
	hF = 0
	hG = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[332])))
	pV = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[429])))
	pW = m.Env.PyDict_SetItem(m, pU, pV, aU)
	a = m.M
	if hF <= pW {
		goto b7
	}
	hH = aU
	hI = hF
	goto b6
b8:
	p1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	hL = 0
	hM = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[332])))
	p3 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[350])))
	p4 = m.Env.PyDict_SetItem(m, p2, p3, aA)
	a = m.M
	if !(hL <= p4) {
		f = 415
		e = aA
		g = hL
		h = 0
		goto b
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hN {
		goto aH
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hO
	if hO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aH:
	bE = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[351])))
	p6 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[372])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[332])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[430])))
	aB = Fn5717(m, bE+704408, p5, p6, p7, p8)
	a = m.M
	if aB == 0 {
		b = i
		c = 424
		goto a
	}
	p9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	hP = 0
	hQ = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[332])))
	qb = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[351])))
	qc = m.Env.PyDict_SetItem(m, qa, qb, aB)
	a = m.M
	if !(hP <= qc) {
		f = 424
		e = aB
		g = hP
		h = 0
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hR {
		goto aI
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hS
	if hS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aI:
	bF = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[431])))
	qe = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[372])))
	qf = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[332])))
	qg = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[432])))
	aC = Fn5717(m, bF+704424, qd, qe, qf, qg)
	a = m.M
	if aC == 0 {
		b = i
		c = 430
		goto a
	}
	qh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	hT = 0
	hU = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[332])))
	qj = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[431])))
	qk = m.Env.PyDict_SetItem(m, qi, qj, aC)
	a = m.M
	if !(hT <= qk) {
		f = 430
		e = aC
		g = hT
		h = 0
		goto b
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hV {
		goto aJ
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hW
	if hW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aJ:
	bG = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[352])))
	qm = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[372])))
	qn = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[332])))
	qo = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[433])))
	aD = Fn5717(m, bG+704440, ql, qm, qn, qo)
	a = m.M
	if aD == 0 {
		b = i
		c = 446
		goto a
	}
	qp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	hX = 0
	hY = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[332])))
	qr = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[352])))
	qs = m.Env.PyDict_SetItem(m, qq, qr, aD)
	a = m.M
	if !(hX <= qs) {
		f = 446
		e = aD
		g = hX
		h = 0
		goto b
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hZ {
		goto aK
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = h0
	if h0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aK:
	bH = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[353])))
	qu = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[372])))
	qv = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[332])))
	qw = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[434])))
	aE = Fn5717(m, bH+704456, qt, qu, qv, qw)
	a = m.M
	if aE == 0 {
		b = i
		c = 456
		goto a
	}
	qx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	h1 = 0
	h2 = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[332])))
	qz = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[353])))
	qA = m.Env.PyDict_SetItem(m, qy, qz, aE)
	a = m.M
	if !(h1 <= qA) {
		f = 456
		e = aE
		g = h1
		h = 0
		goto b
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < h3 {
		goto aL
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h4
	if h4 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aL:
	bI = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[435])))
	qC = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[372])))
	qD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[332])))
	qE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[436])))
	aF = Fn5717(m, bI+704472, qB, qC, qD, qE)
	a = m.M
	if aF == 0 {
		b = i
		c = 463
		goto a
	}
	qF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	h5 = 0
	h6 = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[332])))
	qH = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[435])))
	qI = m.Env.PyDict_SetItem(m, qG, qH, aF)
	a = m.M
	if !(h5 <= qI) {
		f = 463
		e = aF
		g = h5
		h = 0
		goto b
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h7 {
		goto aM
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = h8
	if h8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aM:
	qJ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[347])))
	aV = Fn5718(m, qK)
	a = m.M
	if aV == 0 {
		b = i
		c = 497
		goto a
	}
	h9 = 0
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[348])))
	ia = Fn5723(m, aV, qM)
	a = m.M
	if !(h9 <= ia) {
		f = 497
		e = aV
		g = h9
		h = 0
		goto b
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ib {
		goto aN
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ic
	if ic != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aN:
	if ia == 0 {
		goto A
	}
	id = 498
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[435])))
	bJ = Fn5718(m, qO)
	a = m.M
	if bJ == 0 {
		b = i
		c = id
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	bY = Fn5724(m, bJ, d+52, -2147483648)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ie {
		goto aO
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ig
	if ig != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aO:
	if bY == 0 {
		b = i
		c = id
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ih {
		goto A
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ii
	if ii != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
A:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		goto d
	}
	ij = 0
	ik = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[332])))
	qQ = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[437])))
	qR = m.Env.PyDict_SetItem(m, qP, qQ, aW)
	a = m.M
	if !(ij <= qR) {
		f = 1
		e = aW
		g = ij
		h = 0
		goto b
	}
	il = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < il {
		goto e
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = im
	if im != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto e
aT:
	qZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if qZ != 0 {
		goto e
	}
	q0 = m.G1
	q1 = m.G3
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	m.Env.PyErr_SetString(m, q2, q0+91198)
	a = m.M
	goto e
aV:
	iH = 0
	goto aW
}
func Fn9390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n4, b, d4, n5, d5, d6, gb, d7, gc, d8, gd, d9, ge, n6, n7, gf int32
	var n8, cF, gg, ea, gh, n9, gi, oa, gj, eb, gk, ob, cG, gl, ec, oc int32
	var cH, od, oe, of, cI, gm, gn, ba, cJ, gp, gq, cK, gr, gs, gt, cL int32
	var gu, ed, ee, ef, eg, gv, og, cM, gw, eh, oh, gx, oi, gy, ei, oj int32
	var cN, gz, cO, al, cP, g, gA, gB, gC, ok, ol, cQ, gD, gE, bb, om int32
	var gF, gG, gH, on, oo, op, cR, gI, gJ, cS, gK, gL, cT, gM, gN, gO int32
	var gP, gQ, oq, or, gR, os, gS, ot, ou, ej, ov, ow, gT, ox, gU, oy int32
	var G, oz, gV, gW, oA, oB, oC, oD, gX, ek, oE, el, gY, oF, oG, cU int32
	var gZ, g0, D, g1, oH, em, oI, bG, g2, g3, oJ, oK, oL, g4, H, oM int32
	var g5, oN, g6, oO, oP, ao, g7, K, oQ, g8, oR, g9, oS, oT, bc, L int32
	var oU, oV, en, eo, ha, hb, hc, hd, bd, he, hf, bH, c, hg, hh, hi int32
	var hj, hk, hl, hm, hn, oW, be, oX, oY, oZ, o0, ho, o1, hp, o2, o3 int32
	var C, ep, ap, hq, o4, o5, hr, hs, ht, hu, hv, eq, cV, bf, o6, hw int32
	var er, bI, o7, es, cW, cX, cY, hx, n, cZ, bJ, hy, bg, et, p, bK int32
	var f, r, i, j, k, h, o, s, N, o8, o9, hz, pa, eu, hA, ev int32
	var hB, hC, ew, ex, hD, hE, pb, pc, pd, hF, hG, pe, hH, pf, hI, pg int32
	var ph, I, pi, pj, pk, pl, hJ, hK, ey, hL, hM, hN, hO, ez, pm, pn int32
	var c0, hP, hQ, hR, hS, hT, po, pp, hU, A, hV, hW, pq, pr, am, ps int32
	var hX, pt, hY, pu, pv, R, hZ, h0, pw, px, eA, eB, h1, h2, h3, h4 int32
	var bL, eC, h5, h6, O, h7, h8, py, pz, pA, pB, h9, ia, ib, ic, id int32
	var ie, pC, pD, P, pE, bh, ig, pF, pG, ih, an, ii, ij, ik, pH, pI int32
	var il, pJ, pK, pL, pM, pN, pO, eD, eE, im, in, io, ip, eF, iq, ir int32
	var bM, bN, is, it, iu, iv, iw, ix, iy, iz, c1, c2, iA, v, bO, iB int32
	var pP, pQ, iC, iD, c3, iE, pR, iF, eG, iG, iH, bP, pS, pT, pU, pV int32
	var iI, iJ, iK, pW, pX, pY, c4, iL, eH, iM, iN, eI, iO, bQ, bR, iP int32
	var iQ, E, iR, iS, pZ, eJ, aq, bS, iT, p0, p1, iU, iV, iW, iX, iY int32
	var d, e, iZ, i0, i1, i2, p2, p3, p4, p5, p6, i3, i4, i5, i6, i7 int32
	var i8, eK, bT, i9, p7, p8, S, ja, jb, jc, jd, bU, l, je, jf, jg int32
	var eL, p9, jh, qa, bV, qb, qc, eM, qd, qe, qf, T, qg, qh, qi, qj int32
	var qk, eN, ji, jj, jk, ql, bW, jl, jm, qm, qn, qo, qp, jn, jo, jp int32
	var jq, jr, eO, eP, qq, js, qr, bX, qs, qt, eQ, qu, qv, qw, U, qx int32
	var qy, qz, qA, qB, eR, jt, ju, jv, qC, bY, jw, jx, qD, qE, qF, qG int32
	var jy, jz, jA, jB, jC, jD, jE, qH, qI, c5, jF, jG, jH, jI, jJ, jK int32
	var eS, eT, qJ, jL, qK, bZ, qL, qM, eU, qN, qO, qP, V, qQ, qR, qS int32
	var qT, qU, eV, jM, jN, jO, qV, b0, jP, jQ, jR, jS, qW, qX, c6, jT int32
	var jU, jV, jW, jX, jY, c7, u, qY, qZ, q0, q1, jZ, j0, j1, j2, j3 int32
	var b1, eW, q2, q3, W, j4, j5, j6, j7, b2, w, j8, j9, ka, kb, kc int32
	var q4, kd, q5, ke, kf, kg, kh, q6, q7, t, ki, kj, c8, q8, kk, kl int32
	var q9, ra, rb, rc, km, kn, rd, ko, c9, kp, eX, re, b3, kq, kr, rf int32
	var rg, da, ks, kt, ku, kv, rh, kw, kx, ky, kz, ri, db, kA, kB, rj int32
	var kC, kD, kE, kF, kG, kH, rk, rl, rm, rn, ro, rp, rq, rr, rs, F int32
	var kI, rt, ru, kJ, kK, kL, kM, kN, rv, dc, rw, kO, rx, ry, eY, dd int32
	var de, df, kP, dg, b4, y, J, B, z, x, rz, rA, kQ, rB, eZ, kR int32
	var e0, kS, kT, e1, e2, kU, kV, rC, rD, rE, rF, kW, kX, kY, rG, rH int32
	var kZ, k0, rI, rJ, dh, k1, k2, rK, k3, rL, e3, k4, rM, rN, k5, k6 int32
	var k7, k8, k9, la, lb, lc, q, bi, ld, le, lf, lg, rO, rP, di, lh int32
	var li, rQ, b5, lj, lk, rR, ll, rS, lm, rT, rU, bj, rV, ln, lo, rW int32
	var lp, rX, lq, rY, lr, rZ, r0, ar, r1, ls, lt, r2, r3, bk, lu, lv int32
	var r4, r5, r6, r7, b6, lw, lx, ly, lz, r8, r9, dj, lA, lB, lC, lD int32
	var lE, lF, sa, lG, lH, lI, lJ, sb, sc, as, lK, lL, sd, lM, lN, lO int32
	var se, lP, sf, lQ, e4, sg, sh, b7, lR, b8, lS, lT, si, sj, bl, lU int32
	var lV, sk, lW, lX, lY, sl, sm, dk, lZ, l4, sn, l5, l6, l7, l8, l9 int32
	var ma, so, sp, sq, sr, ss, st, mb, mc, md, me, mf, mg, mh, mi, mj int32
	var mk, ml, mm, mn, bm, mo, mp, mq, mr, ms, mt, dl, dm, dn, mu, mv int32
	var mw, mx, e5, e6, e7, e8, e9, fa, fb, fc, fd, do, dp, dq, fe, ff int32
	var bn, bo, fg, bp, bq, br, my, mz, mA, mB, mC, mD, mE, mF, mG, mH int32
	var mI, mJ, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, mK, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, fI, mL, mM, mN int32
	var mO, mP, su, mQ, mR, sv, sw, sx, mS, mT, mU, mV, mW, mX, mY, mZ int32
	var m0, m1, m2, m3, m4, m5, X, Q, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, m6, m7, m8, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, m9, na, cn, co, cp, aY, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, nb, nc, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, nd, ne, dH, aZ, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, nf, ng, fY, fZ, f0, f1, f2 int32
	var nh, f3, f4, f5, f6, f7, f8, f9, ga, ni, nj, nk, nl, nm, nn, no int32
	var np, nq, nr, ns, nt, nu, nv, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, nw, nx, a0, a1, dV, dW, dX, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ int32
	var nK, nL, nM, nN, nO, nP, nQ, nR, dY, dZ, nS, ak, cB, cC, nT, nU int32
	var d0, nV, nW, d1, nX, nY, d2, nZ, n0, d3, n1, n2, cD, cE int32
	var n3, sy, sz int64
	var sA float64
	_, _, _, _, _, _, _, _, _ = of, om, op, pM, pV, pY, ro, ss, sx
	n4 = m.G0
	b = n4 - 208
	m.G0 = b
	n3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n3
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n3
	d4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n5
	sy = *(*int64)(unsafe.Add(a, uint32(d4)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(d4)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sz
	if l3 == 0 {
		goto at
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d5 < 0 {
		goto F
	}
	if d5 == 0 {
		goto at
	}
	switch l2 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ca
	default:
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 68715
	om = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto cc
	}
	gF = bb + 5792
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gF
	if l2 < 1 {
		goto ce
	}
	gG = 4
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gG
	if l2 < 1 {
		goto cg
	}
	gH = bb + 24710
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gH
	on = m.G10
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_Format(m, oo, bb+98279, b)
	a = m.M
k:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cR == 0 {
		goto G
	}
	gI = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gI {
		goto G
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = gJ
	if gJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
G:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cS == 0 {
		goto H
	}
	gK = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gK {
		goto H
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = gL
	if gL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
H:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cT == 0 {
		goto I
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gM {
		goto I
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = gN
	if gN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
I:
	gO = m.G1
	Fn9254(m, gO+68681, 318, gO+1766)
	a = m.M
	cD = b
	cE = 0
l:
	m.G0 = cD + 208
	return cE
ay:
	if cB == 0 {
		goto J
	}
	nT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < nT {
		goto J
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = nU
	if nU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
J:
	d0 = *(*int32)(unsafe.Add(a, uint32(ak)+160))
	if d0 == 0 {
		goto K
	}
	nV = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < nV {
		goto K
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = nW
	if nW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
K:
	d1 = *(*int32)(unsafe.Add(a, uint32(ak)+164))
	if d1 == 0 {
		goto L
	}
	nX = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < nX {
		goto L
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = nY
	if nY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
L:
	d2 = *(*int32)(unsafe.Add(a, uint32(ak)+168))
	if d2 == 0 {
		goto M
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < nZ {
		goto M
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = n0
	if n0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
M:
	d3 = *(*int32)(unsafe.Add(a, uint32(ak)+172))
	if d3 == 0 {
		cD = ak
		cE = cC
		goto l
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < n1 {
		cD = ak
		cE = cC
		goto l
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = n2
	if n2 != 0 {
		cD = ak
		cE = cC
		goto l
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	cD = ak
	cE = cC
	goto l
m:
	nS = m.G1
	Fn9254(m, nS+68681, dY, nS+1766)
	a = m.M
	ak = b
	cB = dZ
	cC = 0
	goto ay
ci:
	gP = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gP {
		goto az
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gQ
	if gQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
az:
	oq = m.G5
	if al != oq {
		G = al
		goto aA
	}
	or = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[441])))
	os = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if gS == 0 {
		goto cj
	}
	ot = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, g, gR)
	a = m.M
	ej = ot
ck:
	ov = m.G5
	if ej != 0 {
		goto cl
	}
	dY = 353
	dZ = ov
	goto m
n:
	g = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gA {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gA + 1
cm:
	gB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gB {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gB + 1
cn:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gC
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	cQ = m.Env.PyObject_VectorcallMethod(m, ol, b+176, int32(-2147483647), gC)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gD {
		goto aB
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gE
	if gE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aB:
	if cQ != 0 {
		goto ci
	}
	dY = 351
	dZ = al
	goto m
at:
	ba = 0
	switch l2 + -1 {
	case 0:
		ed = ba
		ee = ba
		ef = ba
		goto aC
	case 1:
		gs = ba
		gt = ba
		goto aD
	case 2:
		gq = ba
		goto aE
	case 3:
		goto co
	default:
		goto cb
	}
F:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cI == 0 {
		goto k
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gm {
		goto k
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = gn
	if gn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	goto k
au:
	n6 = m.G1
	n7 = Fn9343(m, l3, l1+l2<<2, b+176, b+160, l2, d5, n6+68715)
	a = m.M
	if n7 < 0 {
		goto F
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if gf != 0 {
		ea = gf
		goto cp
	}
	n8 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[443])))
	gg = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gg {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gg + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cF
	ea = cF
cp:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if gh != 0 {
		eb = gh
		goto cr
	}
	n9 = m.G5
	gi = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < gi {
		goto cs
	}
	oa = m.G5
	*(*int32)(unsafe.Add(a, uint32(oa))) = gi + 1
cs:
	gj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gj
	eb = gj
cr:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gk != 0 {
		ec = gk
		goto ct
	}
	ob = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[444])))
	gl = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gl {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gl + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cG
	ec = cG
ct:
	if l2 != 0 {
		cO = ea
		al = eb
		cP = ec
		goto n
	}
	oc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if oc != 0 {
		cO = ea
		al = eb
		cP = ec
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cH + 68715
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cH + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cH + 98896
	od = m.G10
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, cH+98279, b+128)
	a = m.M
	goto F
av:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ge = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < ge {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = ge + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d9
	goto au
aw:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < gd {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = gd + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d8
	goto av
ax:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < gc {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = gc + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d7
	goto aw
ca:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < gb {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = gb + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d6
	goto ax
aC:
	eg = *(*int32)(unsafe.Add(a, uint32(l1)))
	gv = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < gv {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = gv + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eg
	if ed != 0 {
		eh = ed
		goto cA
	}
	og = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[443])))
	gw = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gw {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gw + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cM
	eh = cM
cA:
	if ee != 0 {
		ei = ee
		goto cC
	}
	oh = m.G5
	gx = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < gx {
		goto cD
	}
	oi = m.G5
	*(*int32)(unsafe.Add(a, uint32(oi))) = gx + 1
cD:
	gy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gy
	ei = gy
cC:
	if ef != 0 {
		cO = eh
		al = ei
		cP = ef
		goto n
	}
	oj = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[444])))
	gz = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gz {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gz + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cN
	cO = eh
	al = ei
	cP = cN
	goto n
aD:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gu {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gu + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	ed = cL
	ee = gs
	ef = gt
	goto aC
aE:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gr {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gr + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cK
	gs = cK
	gt = gq
	goto aD
co:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gp {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gp + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cJ
	gq = cJ
	goto aE
cc:
	gF = bb + 6863
	goto cd
ce:
	gG = 1
	goto cf
cg:
	gH = bb + 98896
	goto ch
aA:
	oz = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[445])))
	if G == gV {
		goto aF
	}
	gW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	oA = m.G36
	if gW != oA {
		goto cI
	}
	oB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ek = oB & 1
aG:
	if ek != 0 {
		goto aF
	}
	D = G
N:
	g1 = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[446])))
	em = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[447])))
	oI = *(*int32)(unsafe.Add(a, uint32(em)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, oH, em, oI)
	a = m.M
	if bG == 0 {
		goto cJ
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g2 {
		H = bG
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = g2 + 1
	H = bG
aH:
	oM = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[448])))
	oN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if g6 == 0 {
		goto cK
	}
	oO = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, g, g5)
	a = m.M
	ao = oO
cL:
	g7 = 0
	if ao != 0 {
		goto cM
	}
	K = 0
	fh = K
	fi = g7
	fj = H
	fk = 359
	fl = K
	fm = K
	fn = K
	fo = K
	fp = K
	fq = K
	fr = K
	fs = K
	ft = K
aI:
	fu = fh
	fv = fi
	fw = fj
	fx = 0
	fy = fk
	fz = fl
	fA = fm
	fB = fn
	fC = fo
	fD = fp
	fE = fq
	fF = fr
	fG = fs
	fH = ft
aJ:
	mK = 0
	aI = fu
	aJ = mK
	aK = fv
	aL = fw
	aM = fx
	aN = fy
	aO = fz
	aP = fA
	aQ = fB
	aR = fC
	aS = fD
	aT = fE
	aU = fF
	aV = fG
	aW = fH
	aX = mK
o:
	m9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < m9 {
		cn = aI
		co = aJ
		cp = aK
		aY = aM
		cq = aN
		cr = aO
		cs = aP
		ct = aQ
		cu = aR
		cv = aS
		cw = aT
		cx = aU
		cy = aV
		cz = aW
		cA = aX
		goto O
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = na
	if na != 0 {
		cn = aI
		co = aJ
		cp = aK
		aY = aM
		cq = aN
		cr = aO
		cs = aP
		ct = aQ
		cu = aR
		cv = aS
		cw = aT
		cx = aU
		cy = aV
		cz = aW
		cA = aX
		goto O
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	cn = aI
	co = aJ
	cp = aK
	aY = aM
	cq = aN
	cr = aO
	cs = aP
	ct = aQ
	cu = aR
	cv = aS
	cw = aT
	cx = aU
	cy = aV
	cz = aW
	cA = aX
O:
	if aY == 0 {
		goto P
	}
	nb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nb {
		goto P
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nc
	if nc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
P:
	if cA == 0 {
		dH = cn
		aZ = co
		dI = b
		dJ = cp
		dK = D
		dL = cq
		dM = cr
		dN = cs
		dO = ct
		dP = cu
		dQ = cv
		dR = cw
		dS = cx
		dT = cy
		dU = cz
		goto Q
	}
	dr = cn
	ds = co
	dt = b
	du = cp
	dv = D
	dw = cq
	dx = cr
	dy = cs
	dz = ct
	dA = cu
	dB = cv
	dC = cw
	dD = cx
	dE = cy
	dF = cz
	dG = cA
cN:
	nd = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < nd {
		dH = dr
		aZ = ds
		dI = dt
		dJ = du
		dK = dv
		dL = dw
		dM = dx
		dN = dy
		dO = dz
		dP = dA
		dQ = dB
		dR = dC
		dS = dD
		dT = dE
		dU = dF
		goto Q
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = ne
	if ne != 0 {
		dH = dr
		aZ = ds
		dI = dt
		dJ = du
		dK = dv
		dL = dw
		dM = dx
		dN = dy
		dO = dz
		dP = dA
		dQ = dB
		dR = dC
		dS = dD
		dT = dE
		dU = dF
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	dH = dr
	aZ = ds
	dI = dt
	dJ = du
	dK = dv
	dL = dw
	dM = dx
	dN = dy
	dO = dz
	dP = dA
	dQ = dB
	dR = dC
	dS = dD
	dT = dE
	dU = dF
Q:
	if aZ == 0 {
		goto R
	}
	nf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nf {
		goto R
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ng
	if ng != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
R:
	fY = dH
	fZ = dU
	f0 = dI
	f1 = dJ
	f2 = dK
	nh = dL
	f3 = dM
	f4 = dO
	f5 = dR
	f6 = dS
	f7 = dT
	f8 = dN
	f9 = dQ
	ga = dP
cO:
	ni = m.G1
	Fn9254(m, ni+68681, nh, ni+1766)
	a = m.M
	nj = 0
	if f1 != 0 {
		bs = fY
		bt = fZ
		bu = f0
		bv = f1
		bw = nj
		bx = f2
		by = f3
		bz = f4
		bA = f5
		bB = f6
		bC = f7
		bD = f8
		bE = f9
		bF = ga
		goto p
	}
	a0 = fY
	a1 = fZ
	dV = f0
	dW = nj
	dX = f2
	a2 = f3
	a3 = f4
	a4 = f5
	a5 = f6
	a6 = f7
	a7 = f8
	a8 = f9
	a9 = ga
S:
	if a2 == 0 {
		goto T
	}
	ny = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ny {
		goto T
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nz
	if nz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
T:
	if a0 == 0 {
		goto U
	}
	nA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < nA {
		goto U
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = nB
	if nB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
U:
	if a7 == 0 {
		goto V
	}
	nC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < nC {
		goto V
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = nD
	if nD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
V:
	if a3 == 0 {
		goto W
	}
	nE = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < nE {
		goto W
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = nF
	if nF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
W:
	if a9 == 0 {
		goto X
	}
	nG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < nG {
		goto X
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = nH
	if nH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
X:
	if a8 == 0 {
		goto Y
	}
	nI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nI {
		goto Y
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = nJ
	if nJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
Y:
	if a4 == 0 {
		goto Z
	}
	nK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < nK {
		goto Z
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = nL
	if nL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Z:
	if a5 == 0 {
		goto aa
	}
	nM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < nM {
		goto aa
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = nN
	if nN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aa:
	if a6 == 0 {
		goto ab
	}
	nO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < nO {
		goto ab
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = nP
	if nP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ab:
	if a1 == 0 {
		goto ac
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < nQ {
		goto ac
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = nR
	if nR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ac:
	ak = dV
	cB = dX
	cC = dW
	goto ay
cj:
	ou = m.Env.PyObject_GetAttr(m, g, gR)
	a = m.M
	ej = ou
	goto ck
cl:
	ow = m.G5
	gT = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < gT {
		goto aK
	}
	ox = m.G5
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ox))) = gU
	if gU != 0 {
		goto aK
	}
	oy = m.G5
	m.Env.X_Py_Dealloc(m, oy)
	a = m.M
aK:
	G = ej
	goto aA
aF:
	oE = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[449])))
	gY = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < gY {
		cU = el
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = gY + 1
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[449])))
	cU = oG
cP:
	gZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gZ {
		D = cU
		goto N
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = g0
	if g0 != 0 {
		D = cU
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	D = cU
	goto N
cI:
	oC = m.G35
	if gW == oC {
		sA = *(*float64)(unsafe.Add(a, uint32(G)+8))
		ek = base.F64_eq(sA, float64(0))
		goto aG
	}
	oD = m.Env.PyObject_RichCompare(m, G, gV, int32(2))
	a = m.M
	gX = Fn9355(m, oD)
	a = m.M
	if 0 <= gX {
		ek = gX
		goto aG
	}
	dY = 357
	dZ = G
	goto m
ad:
	dY = 359
	dZ = D
	goto m
cJ:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto cQ
	}
	oJ = m.G11
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_GivenExceptionMatches(m, g3, oK)
	a = m.M
	if oL == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	g4 = Fn9257(m, em)
	a = m.M
	if g4 == 0 {
		goto ad
	}
	H = g4
	goto aH
cK:
	oP = m.Env.PyObject_GetAttr(m, g, g5)
	a = m.M
	ao = oP
	goto cL
p:
	nw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nw {
		a0 = bs
		a1 = bt
		dV = bu
		dW = bw
		dX = bx
		a2 = by
		a3 = bz
		a4 = bA
		a5 = bB
		a6 = bC
		a7 = bD
		a8 = bE
		a9 = bF
		goto S
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = nx
	if nx != 0 {
		a0 = bs
		a1 = bt
		dV = bu
		dW = bw
		dX = bx
		a2 = by
		a3 = bz
		a4 = bA
		a5 = bB
		a6 = bC
		a7 = bD
		a8 = bE
		a9 = bF
		goto S
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	a0 = bs
	a1 = bt
	dV = bu
	dW = bw
	dX = bx
	a2 = by
	a3 = bz
	a4 = bA
	a5 = bB
	a6 = bC
	a7 = bD
	a8 = bE
	a9 = bF
	goto S
aL:
	nv = m.G1
	Fn9254(m, nv+68681, nl, nv+1766)
	a = m.M
	bs = nk
	bt = nm
	bu = b
	bv = c
	bw = 0
	bx = D
	by = nn
	bz = no
	bA = np
	bB = nq
	bC = nr
	bD = ns
	bE = nt
	bF = nu
	goto p
aM:
	if fL == 0 {
		cn = fJ
		co = fK
		cp = c
		aY = fM
		cq = fN
		cr = fO
		cs = fP
		ct = fQ
		cu = fR
		cv = fS
		cw = fT
		cx = fU
		cy = fV
		cz = fW
		cA = fX
		goto O
	}
	aI = fJ
	aJ = fK
	aK = c
	aL = fL
	aM = fM
	aN = fN
	aO = fO
	aP = fP
	aQ = fQ
	aR = fR
	aS = fS
	aT = fT
	aU = fU
	aV = fV
	aW = fW
	aX = fX
	goto o
c:
	fJ = at
	fK = au
	fL = av
	fM = aw
	fN = ax
	fO = ay
	fP = aE
	fQ = az
	fR = aG
	fS = aF
	fT = aA
	fU = aB
	fV = aC
	fW = aD
	fX = aH
	goto aM
b:
	m6 = 0
	m7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < m7 {
		goto aN
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = m8
	if m8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	at = X
	au = m6
	av = Y
	aw = 0
	ax = Z
	ay = aa
	az = ab
	aA = ac
	aB = ad
	aC = ae
	aD = af
	aE = ag
	aF = ah
	aG = ai
	aH = aj
	goto c
aO:
	m5 = 0
	X = mT
	Q = mU
	Y = mV
	Z = mW
	aa = mX
	ab = mY
	ac = mZ
	ad = m0
	ae = m1
	af = m5
	ag = m2
	ah = m3
	ai = m4
	aj = m5
	goto b
aP:
	mO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mO {
		goto aQ
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mP
	if mP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aQ:
	su = Fn9347(m)
	a = m.M
	if su != 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mN
	mQ = m.G1
	if aq != 0 {
		goto cS
	}
	mR = 24710
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mQ + mR
	sv = m.G25
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sx = m.Env.PyErr_Format(m, sw, mQ+49421, b+96)
	a = m.M
cR:
	mS = 0
	aI = p
	aJ = mS
	aK = c
	aL = n
	aM = mS
	aN = 363
	aO = f
	aP = h
	aQ = r
	aR = s
	aS = o
	aT = i
	aU = j
	aV = k
	aW = 0
	aX = aq
	goto o
ae:
	fI = 0
	mL = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < mL {
		at = b9
		au = ca
		av = n
		aw = cc
		ax = cd
		ay = ce
		az = cf
		aA = cg
		aB = ch
		aC = ci
		aD = fI
		aE = cj
		aF = ck
		aG = cl
		aH = cm
		goto c
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = mM
	if mM != 0 {
		at = b9
		au = ca
		av = n
		aw = cc
		ax = cd
		ay = ce
		az = cf
		aA = cg
		aB = ch
		aC = ci
		aD = fI
		aE = cj
		aF = ck
		aG = cl
		aH = cm
		goto c
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	at = b9
	au = ca
	av = n
	aw = cc
	ax = cd
	ay = ce
	az = cf
	aA = cg
	aB = ch
	aC = ci
	aD = fI
	aE = cj
	aF = ck
	aG = cl
	aH = cm
	goto c
cM:
	oQ = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[450])))
	oR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(oR)+72))
	if g9 == 0 {
		goto cU
	}
	oS = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, g, g8)
	a = m.M
	bc = oS
cV:
	if bc != 0 {
		goto cW
	}
	L = 0
	fu = L
	fv = g7
	fw = H
	fx = ao
	fy = 360
	fz = L
	fA = L
	fB = L
	fC = L
	fD = L
	fE = L
	fF = L
	fG = L
	fH = L
	goto aJ
cU:
	oT = m.Env.PyObject_GetAttr(m, g, g8)
	a = m.M
	bc = oT
	goto cV
cW:
	oU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oV = m.G43
	if oU == oV {
		goto cX
	}
	bd = 0
	he = b + 176 | 4
	hf = -2147483644
	bH = H
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bd
	c = Fn9246(m, bH, he, hf)
	a = m.M
	if bd == 0 {
		goto af
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hg {
		goto af
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hh
	if hh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
af:
	hi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hi {
		goto aR
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hj
	if hj != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aR:
	hk = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hk {
		goto aS
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hl
	if hl != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aS:
	hm = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hm {
		goto aT
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hn
	if hn != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aT:
	if c == 0 {
		goto ad
	}
	oW = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < be {
		goto ag
	}
	oX = m.G5
	*(*int32)(unsafe.Add(a, uint32(oX))) = be + 1
	if be == 1073741823 {
		goto ag
	}
	oY = m.G5
	*(*int32)(unsafe.Add(a, uint32(oY))) = be + 2
	if 1073741821 < be {
		goto ag
	}
	oZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(oZ))) = be + 3
ag:
	o0 = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[451])))
	o1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(o1)+72))
	if hp == 0 {
		goto cZ
	}
	o2 = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, g, ho)
	a = m.M
	C = o2
c0:
	ep = m.G5
	if C != 0 {
		goto c1
	}
	ap = 0
	nk = ep
	nl = 363
	nm = ap
	nn = ep
	no = ap
	np = ap
	nq = ap
	nr = ap
	ns = ep
	nt = ap
	nu = ap
	goto aL
cX:
	en = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < ha {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = ha + 1
c2:
	hb = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < hb {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = hb + 1
c3:
	hc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hc {
		goto aU
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hd
	if hd != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aU:
	bd = eo
	he = b + 176
	hf = 5
	bH = en
	goto cY
cZ:
	o3 = m.Env.PyObject_GetAttr(m, g, ho)
	a = m.M
	C = o3
	goto c0
c1:
	hq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	o4 = m.G20
	if hq == o4 {
		goto c4
	}
	o5 = m.G21
	if hq != o5 {
		goto c5
	}
c4:
	hr = *(*int32)(unsafe.Add(a, uint32(C)))
	if hr <= 1073741823 {
		goto c6
	}
	n = C
	cZ = 0
	bJ = 0
ah:
	hy = b + 180
	bg = 0
	et = m.G5
	p = et
	bK = 1
	f = et
	r = bg
	i = bg
	j = bg
	k = bg
	h = et
	o = bg
	s = bg
	N = cZ
q:
	if bJ != 0 {
		goto c7
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o9 = m.G20
	hz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o8 != o9 {
		goto c8
	}
	if hz <= N {
		goto r
	}
	pa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(pa+N<<2)))
	hA = *(*int32)(unsafe.Add(a, uint32(eu)))
	if hA < 1073741824 {
		hC = hA
		ew = eu
		goto aV
	}
	ex = eu
aW:
	v = ex
	bO = N + 1
c9:
	iB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	pP = m.G21
	if iB == pP {
		goto da
	}
	pQ = m.G20
	if iB != pQ {
		goto db
	}
	iC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iC != 2 {
		bP = iC
		goto aX
	}
	iD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < iE {
		iF = iD
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = iE + 1
	pR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	iF = pR
dc:
	eG = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(eG)))
	if iG <= 1073741823 {
		iN = iG
		eI = eG
		iO = c3
		goto aY
	}
	bQ = eG
	bR = c3
aZ:
	iP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iP {
		d = bQ
		e = bR
		goto s
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iQ
	if iQ == 0 {
		iW = v
		iX = bQ
		iY = bR
		goto a0
	}
	d = bQ
	e = bR
s:
	if r == 0 {
		goto ai
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iZ {
		goto ai
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = i0
	if i0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if s == 0 {
		goto aj
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < i1 {
		goto aj
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i2
	if i2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	p2 = m.G5
	if bK&1 != 0 {
		u = p2
		goto a
	}
	p3 = m.G31
	if e == p3 {
		goto a1
	}
	p4 = m.G30
	if e == p4 {
		goto a1
	}
	p5 = m.G5
	if e != p5 {
		goto dd
	}
a1:
	p6 = m.G31
	i5 = base.B2i32(e == p6)
de:
	if i5 != 0 {
		goto df
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i6 {
		l = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i6 + 1
	l = e
f:
	je = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < je {
		goto a2
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jf
	if jf != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	jg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jg {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = jg + 1
dg:
	eL = 0
	p9 = m.G5
	jh = Fn9363(m, f, p9)
	a = m.M
	if jh < eL {
		fg = eL
		goto ak
	}
	if jh == 0 {
		goto dh
	}
	qa = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[452])))
	qb = m.G5
	if bV != qb {
		goto di
	}
	qc = m.G5
	if f != qc {
		goto t
	}
	bW = 0
u:
	jl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jl {
		goto a3
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jm
	if jm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a3:
	if bW == 0 {
		goto v
	}
	qm = m.G31
	if l == qm {
		goto a4
	}
	qn = m.G30
	if l == qn {
		goto a4
	}
	qo = m.G5
	if l != qo {
		goto dj
	}
a4:
	qp = m.G31
	jJ = base.B2i32(l == qp)
dk:
	if jJ == 0 {
		goto dl
	}
	jK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jK {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jK + 1
dm:
	eS = 0
	eT = 367
	qJ = m.G5
	jL = Fn9363(m, d, qJ)
	a = m.M
	if jL < eS {
		bn = eT
		bo = eS
		goto d
	}
	if jL == 0 {
		goto dn
	}
	qK = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[452])))
	qL = m.G5
	if bZ != qL {
		goto do
	}
	qM = m.G5
	if d != qM {
		goto w
	}
	b0 = 0
x:
	jP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jP {
		goto a5
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jQ
	if jQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	if b0 == 0 {
		u = l
		goto a
	}
dl:
	jR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jR {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jR + 1
dp:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jS
	qW = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	c6 = m.Env.PyObject_VectorcallMethod(m, qX, b+176, int32(-2147483647), jS)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jT {
		goto a6
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jU
	if jU != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a6:
	if c6 != 0 {
		goto dq
	}
	fe = l
	ff = 368
a7:
	bp = fe
	bq = ff
	br = 0
g:
	my = bp
	mz = bq
	mA = f
	mB = h
	mC = br
dr:
	mD = my
	mE = mz
	mF = mA
	mG = mB
	mH = e
	mI = d
	mJ = mC
ds:
	fh = mD
	fi = c
	fj = n
	fk = mE
	fl = mF
	fm = mG
	fn = mH
	fo = mI
	fp = o
	fq = i
	fr = j
	fs = k
	ft = mJ
	goto aI
ak:
	X = l
	Q = f
	Y = n
	Z = 366
	aa = f
	ab = e
	ac = i
	ad = j
	ae = k
	af = fg
	ag = h
	ah = o
	ai = d
	aj = 0
	goto b
d:
	X = l
	Q = d
	Y = n
	Z = bn
	aa = f
	ab = e
	ac = i
	ad = j
	ae = k
	af = bo
	ag = h
	ah = o
	ai = d
	aj = 0
	goto b
y:
	fh = do
	fi = c
	fj = n
	fk = dp
	fl = d
	fm = w
	fn = e
	fo = d
	fp = t
	fq = i
	fr = j
	fs = k
	ft = dq
	goto aI
al:
	fJ = e5
	fK = e6
	fL = n
	fM = e7
	fN = e8
	fO = d
	fP = w
	fQ = e
	fR = d
	fS = t
	fT = e9
	fU = fa
	fV = fb
	fW = fc
	fX = fd
	goto aM
a8:
	e5 = mu
	e6 = mv
	e7 = mw
	e8 = mx
	e9 = q
	fa = z
	fb = x
	fc = 0
	fd = y
	goto al
z:
	mu = dl
	mv = dm
	mw = 0
	mx = dn
	goto a8
a9:
	e5 = mp
	e6 = b5
	e7 = mq
	e8 = mr
	e9 = q
	fa = as
	fb = ms
	fc = mt
	fd = y
	goto al
e:
	mo = 0
	mp = bm
	mq = mo
	mr = 386
	ms = x
	mt = mo
	goto a9
ba:
	mn = 0
	X = mb
	Q = mc
	Y = mn
	Z = md
	aa = me
	ab = mf
	ac = mg
	ad = mh
	ae = mi
	af = mj
	ag = mk
	ah = ml
	ai = mm
	aj = mn
	goto b
bb:
	if 1073741823 < es {
		n = cW
		cZ = cX
		bJ = cY
		goto ah
	}
	hx = es + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hx
	if hx != 0 {
		n = cW
		cZ = cX
		bJ = cY
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = cW
	cZ = cX
	bJ = cY
	goto ah
c5:
	hu = 363
	hv = 0
	eq = m.G5
	cV = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if cV != 0 {
		goto dt
	}
	bf = 0
	mb = eq
	mc = C
	md = hu
	me = eq
	mf = hv
	mg = bf
	mh = bf
	mi = bf
	mj = bf
	mk = eq
	ml = bf
	mm = bf
	goto ba
c6:
	hs = hr + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = hs
	ht = 0
	es = hs
	cW = C
	cX = ht
	cY = ht
	goto bb
dt:
	o6 = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(o6)+112))
	er = m.G5
	if hw == 0 {
		bI = 0
		mT = er
		mU = C
		mV = cV
		mW = hu
		mX = er
		mY = hv
		mZ = bI
		m0 = bI
		m1 = bI
		m2 = er
		m3 = bI
		m4 = bI
		goto aO
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(C)))
	es = o7
	cW = cV
	cX = -1
	cY = hw
	goto bb
du:
	so = *(*int32)(unsafe.Add(a, uint32(lQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = so
	sp = m.G1
	sq = m.G10
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = m.Env.PyErr_Format(m, sr, sp+67404, b+48)
	a = m.M
	st = m.G30
	bm = st
	goto e
r:
	hF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hF {
		goto bc
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hG
	if hG != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bc:
	pe = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[451])))
	pf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(pf)+72))
	if hI == 0 {
		goto dv
	}
	pg = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, g, hH)
	a = m.M
	I = pg
dw:
	if I != 0 {
		goto dx
	}
	fY = p
	fZ = 0
	f0 = b
	f1 = c
	f2 = D
	nh = 390
	f3 = f
	f4 = r
	f5 = i
	f6 = j
	f7 = k
	f8 = h
	f9 = o
	ga = s
	goto cO
c7:
	hD = m.T0[bJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if hD != 0 {
		v = hD
		bO = N
		goto c9
	}
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto r
	}
	pb = m.G22
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = Fn9276(m, hE, pc)
	a = m.M
	if pd != 0 {
		goto dy
	}
	mD = p
	mE = 363
	mF = f
	mG = h
	mH = r
	mI = s
	mJ = 0
	goto ds
aV:
	*(*int32)(unsafe.Add(a, uint32(ew))) = hC + 1
	ex = ew
	goto aW
c8:
	if hz <= N {
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n+16+N<<2)))
	hB = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < hB {
		ex = ev
		goto aW
	}
	hC = hB
	ew = ev
	goto aV
dy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
dv:
	ph = m.Env.PyObject_GetAttr(m, g, hH)
	a = m.M
	I = ph
	goto dw
dx:
	pi = m.G31
	if I == pi {
		goto bd
	}
	pj = m.G30
	if I == pj {
		goto bd
	}
	pk = m.G5
	if I != pk {
		goto dz
	}
bd:
	pl = m.G31
	hL = base.B2i32(I == pl)
dA:
	hM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hM {
		goto be
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hN
	if hN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
be:
	if hL == 0 {
		goto A
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hO {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hO + 1
dB:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ez
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	c0 = m.Env.PyObject_VectorcallMethod(m, pn, b+176, int32(-2147483647), ez)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hP {
		goto bf
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hQ
	if hQ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bf:
	if c0 != 0 {
		goto dC
	}
	c1 = 391
	c2 = ez
am:
	iA = m.G1
	Fn9254(m, iA+68681, c1, iA+1766)
	a = m.M
	bs = p
	bt = c2
	bu = b
	bv = c
	bw = 0
	bx = D
	by = f
	bz = r
	bA = i
	bB = j
	bC = k
	bD = h
	bE = o
	bF = s
	goto p
dz:
	hJ = 0
	hK = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if hJ <= hK {
		hL = hK
		goto dA
	}
	ey = 0
	at = p
	au = hJ
	av = I
	aw = ey
	ax = 390
	ay = f
	az = r
	aA = i
	aB = j
	aC = k
	aD = ey
	aE = h
	aF = o
	aG = s
	aH = ey
	goto c
A:
	hT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hT {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hT + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cP
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	hU = 0
	A = m.Env.PyObject_VectorcallMethod(m, pp, b+176, int32(-2147483646), hU)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hV {
		goto bg
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hW
	if hW != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bg:
	if A != 0 {
		goto dE
	}
	c1 = 392
	c2 = hU
	goto am
dC:
	hR = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hR {
		goto A
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hS
	if hS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	goto A
dE:
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[455])))
	am = Fn9245(m, pr)
	a = m.M
	if am == 0 {
		goto bh
	}
	ps = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[456])))
	pt = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(pt)+72))
	if hY == 0 {
		goto dF
	}
	pu = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, am, hX)
	a = m.M
	R = pu
dG:
	if R != 0 {
		goto dH
	}
	mb = p
	mc = am
	md = 393
	me = f
	mf = r
	mg = i
	mh = j
	mi = k
	mj = A
	mk = h
	ml = o
	mm = s
	goto ba
bh:
	c1 = 393
	c2 = A
	goto am
dF:
	pv = m.Env.PyObject_GetAttr(m, am, hX)
	a = m.M
	R = pv
	goto dG
dH:
	hZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hZ {
		goto bi
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h0
	if h0 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bi:
	pw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	px = m.G43
	if pw == px {
		goto dI
	}
	bL = R
	eC = 0
	h5 = -2147483647
	h6 = hy
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eC
	O = Fn9246(m, bL, h6, h5)
	a = m.M
	Fn9232(m, eC)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h7 {
		goto bj
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h8
	if h8 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bj:
	if O == 0 {
		goto bh
	}
	py = m.G31
	if O == py {
		goto bk
	}
	pz = m.G30
	if O == pz {
		goto bk
	}
	pA = m.G5
	if O != pA {
		goto dK
	}
bk:
	pB = m.G31
	ic = base.B2i32(O == pB)
dL:
	id = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < id {
		goto bl
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ie
	if ie != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bl:
	if ic == 0 {
		goto dM
	}
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[457])))
	P = Fn9245(m, pD)
	a = m.M
	if P != 0 {
		goto dN
	}
	c1 = 394
	c2 = A
	goto am
dI:
	eA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(R)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < h1 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = h1 + 1
dO:
	h2 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < h2 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = h2 + 1
dP:
	h3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h3 {
		goto bm
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h4
	if h4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bm:
	bL = eA
	eC = eB
	h5 = 2
	h6 = b + 176
	goto dJ
dK:
	h9 = 0
	ia = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if h9 <= ia {
		ic = ia
		goto dL
	}
	ib = 0
	at = p
	au = h9
	av = O
	aw = ib
	ax = 393
	ay = f
	az = r
	aA = i
	aB = j
	aC = k
	aD = A
	aE = h
	aF = o
	aG = s
	aH = ib
	goto c
dM:
	iz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iz {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = iz + 1
dQ:
	bs = p
	bt = A
	bu = b
	bv = c
	bw = A
	bx = D
	by = f
	bz = r
	bA = i
	bB = j
	bC = k
	bD = h
	bE = o
	bF = s
	goto p
dN:
	pE = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[458])))
	ig = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ig {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ig + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bh
	ih = 0
	an = m.Env.PyObject_VectorcallMethod(m, pG, b+176, int32(-2147483646), ih)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ii {
		goto bn
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ij
	if ij != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bn:
	if an == 0 {
		dr = p
		ds = ih
		dt = b
		du = c
		dv = D
		dw = 395
		dx = f
		dy = h
		dz = r
		dA = s
		dB = o
		dC = i
		dD = j
		dE = k
		dF = A
		dG = P
		goto cN
	}
	ik = *(*int32)(unsafe.Add(a, uint32(an)+4))
	pH = m.G17
	if ik == pH {
		goto dS
	}
	pI = m.G5
	if an != pI {
		il = m.G1
		pJ = *(*int32)(unsafe.Add(a, uint32(ik)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = il + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = pJ
		pK = m.G10
		pL = *(*int32)(unsafe.Add(a, uint32(pK)))
		pM = m.Env.PyErr_Format(m, pL, il+24481, b+112)
		a = m.M
		X = p
		Q = an
		Y = 0
		Z = 395
		aa = f
		ab = r
		ac = i
		ad = j
		ae = k
		af = A
		ag = h
		ah = o
		ai = s
		aj = P
		goto b
	}
dS:
	pN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	pO = m.G43
	if pN == pO {
		goto dT
	}
	eF = 0
	iq = -2147483647
	ir = hy
	bM = P
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
	bN = Fn9246(m, bM, ir, iq)
	a = m.M
	Fn9232(m, eF)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < is {
		goto bo
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = it
	if it != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bo:
	iu = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iu {
		goto bp
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iv
	if iv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bp:
	if bN == 0 {
		goto an
	}
	iw = 0
	Fn9287(m, bN, iw, iw)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ix {
		goto an
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = iy
	if iy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
an:
	nk = p
	nl = 394
	nm = A
	nn = f
	no = r
	np = i
	nq = j
	nr = k
	ns = h
	nt = o
	nu = s
	goto aL
dT:
	eD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(P)+12))
	im = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < im {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = im + 1
dV:
	in = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < in {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = in + 1
dW:
	io = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < io {
		goto bq
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ip
	if ip != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bq:
	eF = eE
	iq = 2
	ir = b + 176
	bM = eD
	goto dU
a0:
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
	d = iX
	e = iY
	goto s
dX:
	iR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iR {
		goto br
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iS
	if iS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
br:
	pZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(pZ)+112))
	aq = m.T0[eJ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if aq != 0 {
		goto dY
	}
	mN = 0
	goto aP
bs:
	mT = p
	mU = v
	mV = n
	mW = 363
	mX = f
	mY = r
	mZ = i
	m0 = j
	m1 = k
	m2 = h
	m3 = o
	m4 = s
	goto aO
db:
	E = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if E != 0 {
		goto dX
	}
	goto bs
aY:
	*(*int32)(unsafe.Add(a, uint32(eI))) = iN + 1
	bQ = eI
	bR = iO
	goto aZ
dZ:
	c4 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < iL {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = iL + 1
d0:
	eH = *(*int32)(unsafe.Add(a, uint32(v)+20))
	iM = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741824 <= iM {
		bQ = eH
		bR = c4
		goto aZ
	}
	iN = iM
	eI = eH
	iO = c4
	goto aY
aX:
	if bP < 3 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	pS = m.G1
	pT = m.G25
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	pV = m.Env.PyErr_Format(m, pU, pS+98363, b+64)
	a = m.M
	goto bs
da:
	iH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iH == 2 {
		goto dZ
	}
	bP = iH
	goto aX
d1:
	iI = 0
	if bP < iI {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	iJ = m.G1
	if bP == 1 {
		goto d3
	}
	iK = 24710
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iJ + iK
	pW = m.G25
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, iJ+49421, b+80)
	a = m.M
d2:
	X = p
	Q = v
	Y = n
	Z = 363
	aa = f
	ab = r
	ac = i
	ad = j
	ae = k
	af = iI
	ag = h
	ah = o
	ai = s
	aj = 0
	goto b
d3:
	iK = 98896
	goto d4
dY:
	bS = m.T0[eJ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if bS == 0 {
		mN = 1
		goto aP
	}
	iT = 0
	p0 = m.T0[eJ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	p1 = Fn9348(m, p0, 2)
	a = m.M
	if !(iT <= p1) {
		b9 = p
		ca = iT
		cb = E
		cc = bS
		cd = 363
		ce = f
		cf = r
		cg = i
		ch = j
		ci = k
		cj = h
		ck = o
		cl = s
		cm = aq
		goto ae
	}
	iU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iU {
		d = bS
		e = aq
		goto s
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iV
	if iV != 0 {
		d = bS
		e = aq
		goto s
	}
	iW = E
	iX = bS
	iY = aq
	goto a0
a:
	qY = m.G31
	if e == qY {
		goto bt
	}
	qZ = m.G30
	if e == qZ {
		goto bt
	}
	q0 = m.G5
	if e != q0 {
		goto d5
	}
bt:
	q1 = m.G31
	j1 = base.B2i32(e == q1)
d6:
	if j1 != 0 {
		goto d7
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j2 {
		w = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j2 + 1
	w = e
h:
	j8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j8 {
		goto bu
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = j9
	if j9 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bu:
	ka = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ka {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ka + 1
d8:
	kb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kb {
		goto bv
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kc
	if kc != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bv:
	q4 = m.G30
	kd = *(*int32)(unsafe.Add(a, uint32(q4)))
	if 1073741823 < kd {
		goto d9
	}
	q5 = m.G30
	*(*int32)(unsafe.Add(a, uint32(q5))) = kd + 1
d9:
	ke = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ke {
		goto bw
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kf
	if kf != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bw:
	kg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kg {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kg + 1
ea:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kh
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	t = m.Env.PyObject_VectorcallMethod(m, q7, b+176, int32(-2147483647), kh)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ki {
		goto bx
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kj
	if kj != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bx:
	c8 = 0
	q8 = m.G30
	if t != 0 {
		goto eb
	}
	my = q8
	mz = 374
	mA = d
	mB = w
	mC = c8
	goto dr
dd:
	i3 = 0
	i4 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if i3 <= i4 {
		i5 = i4
		goto de
	}
	bp = p
	bq = 365
	br = i3
	goto g
df:
	i7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i7 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i7 + 1
ec:
	i8 = 365
	eK = 0
	bT = Fn9350(m, e, eK, eK)
	a = m.M
	if bT == 0 {
		i9 = 0
		aI = p
		aJ = i9
		aK = c
		aL = n
		aM = i9
		aN = i8
		aO = f
		aP = h
		aQ = e
		aR = d
		aS = o
		aT = i
		aU = j
		aV = k
		aW = eK
		aX = g
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bT
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	S = m.Env.PyObject_VectorcallMethod(m, p8, b+176, int32(-2147483646), int32(0))
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ja {
		goto by
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jb
	if jb != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
by:
	jc = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jc {
		goto bz
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jd
	if jd != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bz:
	if S == 0 {
		bp = p
		bq = i8
		br = 0
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		l = S
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bU + 1
	if bU == 1073741823 {
		l = S
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bU
	if bU != 0 {
		l = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	l = S
	goto f
B:
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	u = l
	goto a
v:
	jr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jr {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jr + 1
ed:
	eO = 0
	eP = 369
	qq = m.G5
	js = Fn9363(m, d, qq)
	a = m.M
	if js < eO {
		bn = eP
		bo = eO
		goto d
	}
	if js == 0 {
		goto ee
	}
	qr = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[452])))
	qs = m.G5
	if bX != qs {
		goto ef
	}
	qt = m.G5
	if d != qt {
		goto C
	}
	bY = 0
D:
	jw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jw {
		goto bA
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jx
	if jx != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bA:
	if bY == 0 {
		u = l
		goto a
	}
	qD = m.G31
	if h == qD {
		goto bB
	}
	qE = m.G30
	if h == qE {
		goto bB
	}
	qF = m.G5
	if h != qF {
		goto eg
	}
bB:
	qG = m.G31
	jC = base.B2i32(h == qG)
eh:
	if jC != 0 {
		u = l
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jD {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jD + 1
ei:
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jE
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	c5 = m.Env.PyObject_VectorcallMethod(m, qI, b+176, int32(-2147483647), jE)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jF {
		goto bC
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jG
	if jG != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bC:
	if c5 != 0 {
		goto ej
	}
	fe = l
	ff = 370
	goto a7
dh:
	jp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jp {
		goto v
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jq
	if jq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto v
ek:
	ql = m.Env.PyUnicode_Equal(m, f, bV)
	a = m.M
	bW = base.B2i32(ql == 0)
	goto u
t:
	T = m.Env.PyObject_RichCompare(m, f, bV, int32(3))
	a = m.M
	if T == 0 {
		fg = eL
		goto ak
	}
	qg = m.G31
	if T == qg {
		goto bD
	}
	qh = m.G30
	if T == qh {
		goto bD
	}
	qi = m.G5
	if T != qi {
		goto el
	}
bD:
	qj = m.G31
	eN = base.B2i32(T == qj)
em:
	ji = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ji {
		goto bE
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jj
	if jj != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bE:
	jk = 0
	if eN < jk {
		fg = jk
		goto ak
	}
	bW = eN
	goto u
di:
	eM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qd = m.G35
	if eM == qd {
		goto t
	}
	qe = m.G36
	if eM != qe {
		goto en
	}
	if f != bV {
		goto t
	}
	bW = 0
	goto u
en:
	qf = m.G17
	if eM != qf {
		goto t
	}
	if f != bV {
		goto ek
	}
	bW = 0
	goto u
el:
	qk = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	eN = qk
	goto em
dj:
	jn = 0
	jo = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if jn <= jo {
		jJ = jo
		goto dk
	}
	bp = l
	bq = 367
	br = jn
	goto g
eg:
	jA = 0
	jB = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if jA <= jB {
		jC = jB
		goto eh
	}
	bp = l
	bq = 369
	br = jA
	goto g
ee:
	jy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jy {
		u = l
		goto a
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jz
	if jz == 0 {
		c7 = d
		goto B
	}
	u = l
	goto a
eo:
	qC = m.Env.PyUnicode_Equal(m, d, bX)
	a = m.M
	bY = base.B2i32(qC == 0)
	goto D
C:
	U = m.Env.PyObject_RichCompare(m, d, bX, int32(3))
	a = m.M
	if U == 0 {
		bn = eP
		bo = eO
		goto d
	}
	qx = m.G31
	if U == qx {
		goto bF
	}
	qy = m.G30
	if U == qy {
		goto bF
	}
	qz = m.G5
	if U != qz {
		goto ep
	}
bF:
	qA = m.G31
	eR = base.B2i32(U == qA)
eq:
	jt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jt {
		goto bG
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ju
	if ju != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bG:
	jv = 0
	if eR < jv {
		bn = eP
		bo = jv
		goto d
	}
	bY = eR
	goto D
ef:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qu = m.G35
	if eQ == qu {
		goto C
	}
	qv = m.G36
	if eQ != qv {
		goto er
	}
	if d != bX {
		goto C
	}
	bY = 0
	goto D
er:
	qw = m.G17
	if eQ != qw {
		goto C
	}
	if d != bX {
		goto eo
	}
	bY = 0
	goto D
ep:
	qB = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	eR = qB
	goto eq
ej:
	jH = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < jH {
		u = l
		goto a
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = jI
	if jI == 0 {
		c7 = c5
		goto B
	}
	u = l
	goto a
dn:
	jX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jX {
		u = l
		goto a
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jY
	if jY != 0 {
		u = l
		goto a
	}
	c7 = d
	goto B
es:
	qV = m.Env.PyUnicode_Equal(m, d, bZ)
	a = m.M
	b0 = base.B2i32(qV == 0)
	goto x
w:
	V = m.Env.PyObject_RichCompare(m, d, bZ, int32(3))
	a = m.M
	if V == 0 {
		bn = eT
		bo = eS
		goto d
	}
	qQ = m.G31
	if V == qQ {
		goto bH
	}
	qR = m.G30
	if V == qR {
		goto bH
	}
	qS = m.G5
	if V != qS {
		goto et
	}
bH:
	qT = m.G31
	eV = base.B2i32(V == qT)
eu:
	jM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jM {
		goto bI
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jN
	if jN != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bI:
	jO = 0
	if eV < jO {
		bn = eT
		bo = jO
		goto d
	}
	b0 = eV
	goto x
do:
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qN = m.G35
	if eU == qN {
		goto w
	}
	qO = m.G36
	if eU != qO {
		goto ev
	}
	if d != bZ {
		goto w
	}
	b0 = 0
	goto x
ev:
	qP = m.G17
	if eU != qP {
		goto w
	}
	if d != bZ {
		goto es
	}
	b0 = 0
	goto x
et:
	qU = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	eV = qU
	goto eu
dq:
	jV = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < jV {
		u = l
		goto a
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = jW
	if jW == 0 {
		c7 = c6
		goto B
	}
	u = l
	goto a
d5:
	jZ = 0
	j0 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if jZ <= j0 {
		j1 = j0
		goto d6
	}
	bp = u
	bq = 371
	br = jZ
	goto g
d7:
	j3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j3 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j3 + 1
ew:
	b1 = Fn9350(m, e, -1, 1)
	a = m.M
	if b1 == 0 {
		eW = 0
		b9 = u
		ca = eW
		cb = g
		cc = eW
		cd = 371
		ce = f
		cf = e
		cg = i
		ch = j
		ci = k
		cj = h
		ck = o
		cl = d
		cm = eW
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b1
	q2 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	W = m.Env.PyObject_VectorcallMethod(m, q3, b+176, int32(-2147483646), int32(0))
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j4 {
		goto bJ
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = j5
	if j5 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bJ:
	j6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < j6 {
		goto bK
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = j7
	if j7 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bK:
	if W == 0 {
		fe = u
		ff = 371
		goto a7
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b2 {
		w = W
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b2 + 1
	if b2 == 1073741823 {
		w = W
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b2
	if b2 != 0 {
		w = W
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	w = W
	goto h
eb:
	if o == 0 {
		goto ao
	}
	kk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kk {
		goto ao
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kl
	if kl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	q9 = m.G31
	if t == q9 {
		goto bL
	}
	ra = m.G30
	if t == ra {
		goto bL
	}
	rb = m.G5
	if t != rb {
		goto ex
	}
bL:
	rc = m.G31
	ko = base.B2i32(t == rc)
ey:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if ko == 0 {
		goto ez
	}
	if 1073741823 < c9 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
eA:
	kp = 376
	eX = 0
	re = m.G30
	b3 = Fn9350(m, t, eX, eX)
	a = m.M
	if b3 != 0 {
		goto eB
	}
	kq = 0
	aI = re
	aJ = kq
	aK = c
	aL = n
	aM = c
	aN = kp
	aO = d
	aP = w
	aQ = e
	aR = d
	aS = t
	aT = i
	aU = j
	aV = k
	aW = kq
	aX = eX
	goto o
ex:
	km = 0
	kn = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	rd = m.G30
	if km <= kn {
		ko = kn
		goto ey
	}
	fu = rd
	fv = c
	fw = n
	fx = km
	fy = 375
	fz = d
	fA = w
	fB = e
	fC = d
	fD = t
	fE = i
	fF = j
	fG = k
	fH = 0
	goto aJ
i:
	kF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+56))
	if kG == 0 {
		goto eC
	}
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+4))
	if kH != 0 {
		goto eD
	}
eC:
	rk = *(*int32)(unsafe.Add(a, uint32(kF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = rk
	rl = m.G1
	rm = m.G10
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	ro = m.Env.PyErr_Format(m, rn, rl+67404, b+32)
	a = m.M
	rp = m.G30
	do = rp
	dp = 379
	dq = c8
	goto y
bM:
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
	goto i
ez:
	if 1073741823 < c9 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kz
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kz
	ri = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	db = m.Env.PyObject_VectorcallMethod(m, ri, b+176, int32(-2147483644), int32(0))
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kA {
		goto bN
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kB
	if kB != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bN:
	rj = m.G30
	if db != 0 {
		goto eF
	}
	do = rj
	dp = 378
	dq = c8
	goto y
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b3
	kr = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = rf
	rg = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	da = m.Env.PyObject_VectorcallMethod(m, rg, b+176, int32(-2147483644), int32(0))
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ks {
		goto bO
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kt
	if kt != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bO:
	ku = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ku {
		goto bP
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = kv
	if kv != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bP:
	rh = m.G30
	if da == 0 {
		do = rh
		dp = kp
		dq = 0
		goto y
	}
	kw = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < kw {
		goto i
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = kx
	if kx == 0 {
		kE = da
		goto bM
	}
	goto i
eF:
	kC = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < kC {
		goto i
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = kD
	if kD != 0 {
		goto i
	}
	kE = db
	goto bM
eD:
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[464])))
	rs = m.G30
	F = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, t, rr)
	a = m.M
	if F == 0 {
		do = rs
		dp = 379
		dq = c8
		goto y
	}
	kI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	rt = m.G20
	if kI == rt {
		goto eG
	}
	ru = m.G21
	if kI != ru {
		goto eH
	}
eG:
	kJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if kJ <= 1073741823 {
		goto eI
	}
	dg = 0
	b4 = 0
	y = F
ap:
	J = dg
	B = i
	z = j
	x = k
j:
	if b4 != 0 {
		goto eJ
	}
	rz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	rA = m.G20
	kQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if rz != rA {
		goto eK
	}
	if kQ <= J {
		goto E
	}
	rB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(rB+J<<2)))
	kR = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if kR < 1073741824 {
		kT = kR
		e1 = eZ
		goto bQ
	}
	e2 = eZ
bR:
	q = e2
	bi = J + 1
eL:
	if B == 0 {
		goto aq
	}
	ld = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ld {
		goto aq
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = le
	if le != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	lf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lf {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lf + 1
eM:
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lg
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	di = m.Env.PyObject_VectorcallMethod(m, rP, b+176, int32(-2147483647), lg)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lh {
		goto bS
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = li
	if li != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bS:
	rQ = m.G30
	b5 = 0
	if di != 0 {
		goto eN
	}
	dl = rQ
	dm = b5
	dn = 380
	goto z
bT:
	if 1073741823 < eY {
		dg = dd
		b4 = de
		y = df
		goto ap
	}
	kP = eY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kP
	if kP != 0 {
		dg = dd
		b4 = de
		y = df
		goto ap
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	dg = dd
	b4 = de
	y = df
	goto ap
eH:
	kM = 379
	kN = 0
	rv = m.G30
	dc = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if dc != 0 {
		goto eO
	}
	X = rv
	Q = F
	Y = n
	Z = kM
	aa = d
	ab = e
	ac = i
	ad = j
	ae = k
	af = kN
	ag = w
	ah = t
	ai = d
	aj = 0
	goto b
eI:
	kK = kJ + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = kK
	kL = 0
	eY = kK
	dd = kL
	de = kL
	df = F
	goto bT
eO:
	rw = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(rw)+112))
	rx = m.G30
	if kO == 0 {
		X = rx
		Q = F
		Y = n
		Z = kM
		aa = d
		ab = e
		ac = i
		ad = j
		ae = k
		af = kN
		ag = w
		ah = t
		ai = d
		aj = dc
		goto b
	}
	ry = *(*int32)(unsafe.Add(a, uint32(F)))
	eY = ry
	dd = -1
	de = kO
	df = dc
	goto bT
bU:
	lc = 0
	e5 = k8
	e6 = k9
	e7 = lc
	e8 = la
	e9 = B
	fa = z
	fb = x
	fc = lc
	fd = lb
	goto al
E:
	kW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kW {
		goto bV
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kX
	if kX != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bV:
	kY = m.Env.PyObject_Size(m, t)
	a = m.M
	rG = m.G30
	if kY != -1 {
		goto eP
	}
	k5 = rG
	k6 = 388
eQ:
	k7 = 0
	k8 = k5
	k9 = k7
	la = k6
	lb = k7
	goto bU
eJ:
	kU = m.T0[b4].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if kU != 0 {
		q = kU
		bi = J
		goto eL
	}
	kV = m.Env.PyErr_Occurred(m)
	a = m.M
	if kV == 0 {
		goto E
	}
	rC = m.G22
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = m.G30
	rF = Fn9276(m, kV, rD)
	a = m.M
	if rF != 0 {
		goto eR
	}
	k8 = rE
	k9 = 0
	la = 379
	lb = y
	goto bU
bQ:
	*(*int32)(unsafe.Add(a, uint32(e1))) = kT + 1
	e2 = e1
	goto bR
eK:
	if kQ <= J {
		goto E
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(y+16+J<<2)))
	kS = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < kS {
		e2 = e0
		goto bR
	}
	kT = kS
	e1 = e0
	goto bQ
eR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
eP:
	rH = m.G30
	if kY < 2 {
		p = rH
		bK = 0
		f = d
		r = e
		i = B
		j = z
		k = x
		h = w
		o = t
		s = d
		N = bO
		goto q
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kZ {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kZ + 1
eS:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k0
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	dh = m.Env.PyObject_VectorcallMethod(m, rJ, b+176, int32(-2147483647), k0)
	a = m.M
	k1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k1 {
		goto bW
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k2
	if k2 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bW:
	rK = m.G30
	if dh == 0 {
		k5 = rK
		k6 = 389
		goto eQ
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	rL = m.G30
	e3 = 0
	if 1073741823 < k3 {
		p = rL
		bK = e3
		f = d
		r = e
		i = B
		j = z
		k = x
		h = w
		o = t
		s = d
		N = bO
		goto q
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = k4
	rM = m.G30
	if k4 != 0 {
		p = rM
		bK = e3
		f = d
		r = e
		i = B
		j = z
		k = x
		h = w
		o = t
		s = d
		N = bO
		goto q
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	rN = m.G30
	p = rN
	bK = e3
	f = d
	r = e
	i = B
	j = z
	k = x
	h = w
	o = t
	s = d
	N = bO
	goto q
eN:
	lj = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lj {
		goto bX
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lk
	if lk != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bX:
	rR = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[466])))
	rS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(rS)+72))
	if lm == 0 {
		goto eT
	}
	rT = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, d, ll)
	a = m.M
	bj = rT
eU:
	rV = m.G30
	if bj != 0 {
		goto eV
	}
	dl = rV
	dm = b5
	dn = 381
	goto z
eT:
	rU = m.Env.PyObject_GetAttr(m, d, ll)
	a = m.M
	bj = rU
	goto eU
eV:
	ln = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ln {
		goto bY
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lo
	if lo != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bY:
	rW = m.G5
	if bj == rW {
		goto eW
	}
	lp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lp {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lp + 1
eX:
	rX = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[450])))
	rY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(rY)+72))
	if lr == 0 {
		goto eY
	}
	rZ = m.T0[lr].(func(*base.Module, int32, int32) int32)(m, g, lq)
	a = m.M
	ar = rZ
eZ:
	r1 = m.G30
	if ar != 0 {
		goto e0
	}
	mu = r1
	mv = b5
	mw = c
	mx = 382
	goto a8
bZ:
	goto du
b0:
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
	J = bi
	B = q
	z = l8
	x = ma
	goto j
eW:
	lI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lI {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = lI + 1
e1:
	lJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lJ
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	as = m.Env.PyObject_VectorcallMethod(m, sc, b+176, int32(-2147483647), lJ)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lK {
		goto b1
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lL
	if lL != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
b1:
	sd = m.G30
	if as != 0 {
		goto e2
	}
	dl = sd
	dm = b5
	dn = 385
	goto z
eY:
	r0 = m.Env.PyObject_GetAttr(m, g, lq)
	a = m.M
	ar = r0
	goto eZ
e0:
	ls = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ls {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ls + 1
e3:
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lt
	r2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	bk = m.Env.PyObject_VectorcallMethod(m, r3, b+176, int32(-2147483647), lt)
	a = m.M
	lu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lu {
		goto b2
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lv
	if lv != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
b2:
	r4 = m.G30
	if bk != 0 {
		goto e4
	}
	lw = r4
	lx = 0
e5:
	b9 = lw
	ca = lx
	cb = ar
	cc = c
	cd = 382
	ce = d
	cf = e
	cg = q
	ch = z
	ci = x
	cj = w
	ck = t
	cl = d
	cm = y
	goto ae
e6:
	ly = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ly {
		goto b3
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lz
	if lz != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ar
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	dj = m.Env.PyObject_VectorcallMethod(m, r9, b+176, int32(-2147483644), int32(0))
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lA {
		goto b4
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lB
	if lB != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b4:
	lC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lC {
		goto b5
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = lD
	if lD != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
b5:
	lE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lE {
		goto b6
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = lF
	if lF != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
b6:
	sa = m.G30
	if dj != 0 {
		goto e7
	}
	dl = sa
	dm = 0
	dn = 382
	goto z
e4:
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[468])))
	r7 = m.G30
	b6 = m.Env.PyNumber_Add(m, r6, bk)
	a = m.M
	if b6 != 0 {
		goto e6
	}
	lw = r7
	lx = bk
	goto e5
e7:
	lG = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lG {
		J = bi
		B = q
		goto j
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = lH
	if lH != 0 {
		J = bi
		B = q
		goto j
	}
	l8 = z
	l9 = dj
	ma = x
	goto b0
e2:
	if z == 0 {
		goto ar
	}
	lM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lM {
		goto ar
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lN
	if lN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	lO = m.Env.PyObject_Size(m, q)
	a = m.M
	se = m.G30
	if lO == -1 {
		bm = se
		goto e
	}
	lP = m.Env.PyObject_Size(m, as)
	a = m.M
	sf = m.G30
	if lP == -1 {
		bm = sf
		goto e
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(lQ)+56))
	if e4 == 0 {
		goto bZ
	}
	sg = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	if sg == 0 {
		goto bZ
	}
	sh = m.G30
	b7 = m.Env.PyLong_FromSsize_t(m, lO-lP)
	a = m.M
	if b7 == 0 {
		bm = sh
		goto e
	}
	lR = m.G5
	b8 = m.Env.PySlice_New(m, lR, b7, lR)
	a = m.M
	lS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lS {
		goto b7
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lT
	if lT != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
b7:
	si = m.G30
	if b8 == 0 {
		bm = si
		goto e
	}
	sj = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	bl = m.T0[sj].(func(*base.Module, int32, int32) int32)(m, q, b8)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lU {
		goto b8
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lV
	if lV != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
b8:
	sk = m.G30
	if bl == 0 {
		bm = sk
		goto e
	}
	if x == 0 {
		goto as
	}
	lW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lW {
		goto as
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lX
	if lX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
as:
	lY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lY {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lY + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bl
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	dk = m.Env.PyObject_VectorcallMethod(m, sm, b+176, int32(-2147483644), int32(0))
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lZ {
		goto b9
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	if l4 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b9:
	sn = m.G30
	if dk == 0 {
		l5 = 0
		mp = sn
		mq = l5
		mr = 387
		ms = bl
		mt = l5
		goto a9
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < l6 {
		J = bi
		B = q
		z = as
		x = bl
		goto j
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = l7
	if l7 != 0 {
		J = bi
		B = q
		z = as
		x = bl
		goto j
	}
	l8 = as
	l9 = dk
	ma = bl
	goto b0
cS:
	mR = 98896
	goto cT
aN:
	at = X
	au = m6
	av = Y
	aw = 0
	ax = Z
	ay = aa
	az = ab
	aA = ac
	aB = ad
	aC = ae
	aD = af
	aE = ag
	aF = ah
	aG = ai
	aH = aj
	goto c
}
