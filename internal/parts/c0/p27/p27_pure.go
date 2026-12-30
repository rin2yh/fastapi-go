//go:build !arm64 && !amd64

package p27

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p26"
	"unsafe"
)

func Fn7589(m *base.Module, l0 int32) int32 {
	a := m.M
	var l4, b, l5, eV, l6, l7, l8, eW, eX, cP, dw, eY, eZ, e0, e1, e2 int32
	var e3, dx, l9, ma, mb, mc, dy, e4, dz, e5, md, e6, dA, me, e7, mf int32
	var e8, e9, fa, fb, fc, fd, fe, dB, A, bW, ff, fg, dC, mg, mh, bq int32
	var cQ, aN, mi, mj, fh, fi, mk, fj, fk, dD, bX, ml, mm, dE, cR, dF int32
	var dG, cS, cT, dH, dI, cU, dJ, mn, mo, fl, fm, cV, mp, cW, fn, fo int32
	var mq, fp, fq, dK, cX, fr, mr, fs, ft, dL, dM, fu, fv, fw, fx, fy int32
	var dN, fz, ms, mt, mu, fA, aO, mv, fB, bY, mw, fC, mx, fD, my, fE int32
	var mz, fF, mA, fG, bZ, fH, fI, fJ, fK, mB, mC, dO, mD, mE, mF, fL int32
	var fM, fN, fO, fP, fQ, fR, mG, mH, mI, mJ, mK, dP, mL, mM, mN, mO int32
	var dQ, mP, mQ, fS, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int32
	var m3, T, dR, m4, m5, m6, m7, b0, m8, m9, br, fT, na, nb, nc, fU int32
	var fV, dS, nd, dT, ne, J, dU, fW, fX, bs, fY, bt, fZ, nf, ng, nh int32
	var f0, f1, bu, f2, ni, nj, nk, f3, f4, bv, f5, nl, nm, nn, f6, f7 int32
	var f8, f9, dV, no, np, dW, nq, ac, ga, gb, cY, gc, bw, gd, nr, ns int32
	var nt, ge, gf, bx, gg, nu, nv, nw, gh, gi, gj, gk, dX, nx, ny, dY int32
	var nz, ad, gl, gm, cZ, gn, by, gp, nA, nB, nC, gq, gr, bz, gs, nD int32
	var nE, nF, gt, gu, gv, gw, c0, nG, nH, x, c1, gx, gy, gz, aB, gA int32
	var bA, gB, nI, nJ, nK, gC, gD, bB, gE, nL, nM, nN, gF, gG, bC, gH int32
	var nO, nP, nQ, gI, gJ, bD, gK, nR, nS, nT, gL, gM, gN, gO, bE, nU int32
	var nV, nW, nX, bF, c2, nY, nZ, dZ, gP, bG, n0, n1, n2, gQ, gR, gS int32
	var gT, gU, n3, n4, aC, n5, gV, n6, gW, n7, n8, aP, gX, gY, d0, n9 int32
	var oa, ob, gZ, g0, g1, g2, oc, d1, od, aQ, oe, g3, bH, g4, g5, of int32
	var og, oh, g6, g7, g8, g9, ha, oi, d2, oj, aR, ok, hb, bI, hc, hd int32
	var ol, om, on, he, hf, hg, hh, hi, oo, op, bJ, u, hj, hk, hl, c3 int32
	var d, b1, hm, hn, ho, e, hp, d3, hq, oq, or, c, d4, hr, os, ot int32
	var hs, ht, K, hu, c4, hv, ou, ov, ow, hw, hx, ox, oy, oz, hy, hz int32
	var oA, oB, oC, oD, oE, oF, hA, oG, oH, hB, hC, hD, hE, d5, oI, oJ int32
	var bK, oK, oL, c5, oM, aS, hF, aT, hG, hH, hI, hJ, oN, oO, oP, hK int32
	var oQ, oR, hL, hM, hN, hO, d6, oS, oT, bL, hP, c6, oU, aU, hQ, aV int32
	var hR, hS, hT, hU, oV, oW, oX, hV, oY, oZ, hW, hX, hY, hZ, ao, d7 int32
	var h0, h1, o0, o1, o2, b2, o3, o4, o5, o6, ap, o7, b3, o8, o9, pa int32
	var h2, pb, pc, h3, h4, h5, h6, b4, aq, h7, h8, pd, pe, pf, d8, b5 int32
	var pg, ph, pi, pj, aW, pk, b6, h9, pl, pm, aX, ia, ib, pn, po, pp int32
	var ic, pq, pr, id, ie, ig, ih, ar, ii, ij, ik, ps, pt, pu, il, b7 int32
	var pv, pw, px, py, aY, im, pz, b8, in, pA, pB, aZ, io, ip, iq, pC int32
	var pD, pE, ir, pF, pG, is, it, iu, iv, b9, Z, iw, ix, pH, pI, pJ int32
	var iy, iz, pK, pL, pM, d9, ca, pN, pO, pP, pQ, as, pR, cb, pS, pT int32
	var pU, iA, pV, pW, iB, iC, iD, iE, cc, aa, iF, iG, pX, pY, pZ, ea int32
	var iH, p0, p1, p2, cd, p3, p4, p5, p6, ae, p7, p8, eb, iI, ce, p9 int32
	var qa, qb, iJ, qc, qd, iK, iL, iM, iN, cf, ab, iO, iP, qe, qf, qg int32
	var ec, iQ, qh, qi, qj, cg, qk, ql, qm, qn, at, qo, ch, qp, qq, qr int32
	var iR, qs, qt, iS, iT, iU, iV, bM, L, iW, iX, qu, qv, qw, iY, iZ int32
	var qx, qy, qz, ed, i0, qA, qB, qC, ci, qD, qE, qF, qG, au, qH, cj int32
	var qI, qJ, qK, i1, qL, qM, i2, i3, i4, i5, i6, qN, qO, af, i7, qP int32
	var ee, qQ, qR, bN, qS, ef, qT, a0, i8, ck, i9, ja, jb, jc, jd, je int32
	var bO, jf, jg, jh, ji, qU, qV, qW, jj, jk, jl, jm, jn, jo, jp, jq int32
	var jr, js, jt, ju, jv, jw, qX, qY, a1, qZ, q0, bP, jx, v, eg, eh int32
	var ei, jy, jz, jA, jB, jC, jD, j, jE, jF, jG, s, cl, c7, ej, jH int32
	var q1, q2, i, jI, q3, q4, jJ, jK, ek, B, aD, jL, jM, q5, q6, q7 int32
	var el, cm, q8, q9, ra, rb, ag, rc, rd, cn, re, rf, rg, jN, rh, ri int32
	var jO, jP, jQ, jR, jS, rj, rk, aE, jT, av, em, jU, rl, rm, rn, co int32
	var ro, rp, rq, rr, a2, rs, cp, a3, jV, jW, jX, jY, en, rt, ru, rv int32
	var jZ, rw, rx, j0, j1, j2, j3, eo, ry, rz, bQ, aw, j4, j5, rA, rB int32
	var rC, ep, j6, rD, rE, rF, cq, rG, rH, rI, rJ, a4, rK, cr, a5, j7 int32
	var j8, j9, ka, rL, rM, rN, kb, rO, rP, kc, kd, ke, kf, rQ, rR, aF int32
	var rS, kg, kh, ki, kj, rT, rU, rV, kk, kl, km, kn, ko, kp, kq, kr int32
	var rW, rX, bR, w, ks, kt, ku, eq, t, kv, kw, kx, ky, y, kz, er int32
	var kA, rY, rZ, k, kB, r0, r1, kC, kD, c8, ax, kE, kF, r2, r3, r4 int32
	var es, cs, r5, r6, r7, r8, ay, r9, ct, sa, sb, sc, kG, sd, se, kH int32
	var kI, kJ, kK, kL, cu, sf, sg, a6, aG, kM, kN, sh, si, sj, cv, sk int32
	var sl, sm, sn, a7, so, cw, a8, kO, kP, kQ, kR, sp, sq, sr, kS, ss int32
	var st, kT, kU, kV, kW, kX, su, sv, a9, sw, kY, kZ, sx, sy, sz, k0 int32
	var k1, k2, k3, k4, k5, k6, k7, bS, k8, k9, sA, sB, sC, la, lb, et int32
	var eu, ev, lc, c9, da, db, dc, dd, de, ld, ew, le, df, dg, dh, di int32
	var dj, dk, lf, lg, lh, li, lj, lk, ex, ll, lm, ln, ey, cx, cy, cz int32
	var lo, lp, lq, lr, ls, lt, lu, cA, l, n, o, p, q, r, lv, aH int32
	var aI, aJ, aK, U, V, W, X, Y, N, O, P, Q, R, S, lw, ez int32
	var eA, eB, eC, eD, eE, eF, eG, ah, ai, aj, lx, dl, dm, dn, do, aL int32
	var aM, ak, al, am, an, ly, lz, lA, lB, lC, eH, bT, bU, bV, cB, C int32
	var z, D, E, F, G, H, I, lD, lE, cC, ba, bb, az, bc, bd, be int32
	var bf, bg, bh, lF, lG, eI, eJ, eK, eL, eM, eN, eO, eP, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, lH, lI, cL, bi, cM, bj, cN, cO, bk, lJ, lK int32
	var lL, lM, lN, lO, dp, dq, dr, ds, dt, du, lP, lQ, bl, bm, bn, bo int32
	var bp, lR, lS, lT, lU, lV, sD, sE, sF, eQ, eR, lW, lX, g, f, h int32
	var sG, lY, sH, sI, eS, lZ, dv, sJ, l1, l2, sK, sL, sM, sN, aA, sO int32
	var sP, l3, eT, eU int32
	var sQ, sR, sS, sT, sU, sV, sW int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = md, o7, pk, pz, pR, p7, qo, qH, qP, rc, rd, rs, rK, rS, r9, so
	_ = sw
	l4 = m.G0
	b = l4 - 256
	m.G0 = b
	l5 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[0])))
	if eV == 0 {
		goto bw
	}
	if eV != l0 {
		goto bx
	}
	eT = 0
	eU = b
O:
	m.G0 = eU + 256
	return eT
bw:
	eW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eW {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eW + 1
by:
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[0]))) = l0
	cP = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[1]))) = cP
	dw = 0
	if cP != 0 {
		goto bz
	}
	g = dw
	f = b
	h = 1
a:
	sG = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[0])))
	if lY == 0 {
		goto bA
	}
	sH = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[1])))
	if g^1|base.B2i32(sI == 0) != 0 {
		dv = lY
		goto bB
	}
	eS = m.G1
	Fn7613(m, eS+89959, h, eS+2708)
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[0])))
	if lZ == 0 {
		aA = f
		goto i
	}
	dv = lZ
bB:
	sJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[0]))) = 0
	l1 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < l1 {
		aA = f
		goto i
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = l2
	if l2 != 0 {
		aA = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	aA = f
i:
	sO = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[0])))
	if sP != 0 {
		goto bC
	}
	l3 = -1
bD:
	eT = l3
	eU = aA
	goto O
bx:
	l6 = m.G1
	l7 = m.G6
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	m.Env.PyErr_SetString(m, l8, l6+123945)
	a = m.M
	eT = -1
	eU = b
	goto O
bz:
	eY = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < eY {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = eY + 1
bE:
	eZ = m.G1
	e0 = m.Env.PyImport_AddModuleRef(m, eZ+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[2]))) = e0
	if e0 == 0 {
		g = dw
		f = b
		h = 1
		goto a
	}
	e1 = m.G1
	e2 = m.Env.PyImport_AddModuleRef(m, e1+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[3]))) = e2
	if e2 == 0 {
		g = dw
		f = b
		h = 1
		goto a
	}
	e3 = 0
	dx = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[0])))
	ma = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[2])))
	mb = m.Env.PyObject_SetAttrString(m, l9, dx+106005, ma)
	a = m.M
	if !(e3 <= mb) {
		g = e3
		f = b
		h = 1
		goto a
	}
	mc = m.G7
	dy = *(*int32)(unsafe.Add(a, uint32(mc)))
	if dy&-65536 == 51314688 {
		goto bF
	}
	e4 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dy) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dy)>>(uint(e4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dz + 89964
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dz + 61814
	e5 = b + 48
	md = m.Env.PyOS_snprintf(m, e5, int32(200), dz+92658, b+e4)
	a = m.M
	e6 = 1
	dA = 0
	me = m.Env.PyErr_WarnEx(m, dA, e5, e6)
	a = m.M
	if me < dA {
		g = dA
		f = b
		h = e6
		goto a
	}
bF:
	e7 = 0
	mf = m.G1
	e8 = m.Env.PyTuple_New(m, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[4]))) = e8
	if e8 == 0 {
		g = e7
		f = b
		h = 1
		goto a
	}
	e9 = 0
	fa = m.G1
	fb = m.Env.PyBytes_FromStringAndSize(m, fa+125401, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[5]))) = fb
	if fb == 0 {
		g = e9
		f = b
		h = 1
		goto a
	}
	fc = 0
	fd = m.G1
	fe = m.Env.PyUnicode_FromStringAndSize(m, fd+125401, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[6]))) = fe
	if fe == 0 {
		g = fc
		f = b
		h = 1
		goto a
	}
	dB = 0
	A = m.Env.PyBytes_FromStringAndSize(m, dB, int32(2297))
	a = m.M
	if A == dB {
		g = dB
		f = b
		h = 1
		goto a
	}
	bW = A + 16
	ff = 0
	fg = ff
	dC = ff
bG:
	mg = m.G1
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(mg+414080+dC))))
	bq = fg
	cQ = mh | 65280
	aN = dC + 1
bH:
	if cQ&1 == 0 {
		goto bI
	}
	mi = m.G1
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(mi+414080+aN))))
	*(*uint8)(unsafe.Add(a, uint32(bW+bq))) = uint8(mj)
	fh = 1
	cS = bq + fh
	cT = aN + fh
bJ:
	if 2297 <= uint32(cS) {
		goto bK
	}
	if cQ&512 == 0 {
		fg = cS
		dC = cT
		goto bG
	}
	bq = cS
	cQ = int32(uint32(cQ) >> 1)
	aN = cT
	goto bH
bK:
	if cT != 1413 {
		goto bL
	}
	dH = 0
	dI = dH
	cU = dH
	dJ = dH
bM:
	mn = m.G1
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(mn+413520+cU))))
	fl = mo & 511
	fm = 0
	cV = m.Env.PyUnicode_DecodeUTF8(m, bW+dI, fl, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cV
	if cV == fm {
		cW = cV
		goto P
	}
	if uint32(dJ) < 15 {
		cW = cV
		goto P
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	mp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cW = mp
P:
	if cW != 0 {
		goto bN
	}
	fn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fn {
		goto Q
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fo
	if fo != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	g = 0
	f = b
	h = 1
	goto a
bI:
	fi = aN + 2
	mk = m.G1
	fj = mk + 414080 + aN
	fk = int32(*(*int8)(unsafe.Add(a, uint32(fj))))
	dD = fk & 255
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(fj+1))))
	if fk <= -1 {
		goto bO
	}
	dE = fi
	cR = bX
	dF = dD
R:
	dG = cR + 3
	if dG == 0 {
		goto bP
	}
	base.MemoryCopy(m, bW+bq, bW+(bq-(dF+cR))+-3, dG)
bP:
	cS = dG + bq
	cT = dE
	goto bJ
bO:
	if !(base.I32_extend8_s(bX) < 0) {
		dE = fi
		cR = bX & 31
		dF = bX<<2&384 + dD
		goto R
	}
	ml = m.G1
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(ml+414080+aN+2))))
	dE = aN + 3
	cR = mm
	dF = bX<<7&16256 + dD
	goto R
bL:
	sD = m.G1
	sE = m.G6
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	m.Env.PyErr_SetString(m, sF, sD+90949)
	a = m.M
	eQ = 1
	eR = 0
	lW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lW {
		g = eR
		f = b
		h = eQ
		goto a
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lX
	if lX != 0 {
		g = eR
		f = b
		h = eQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	g = eR
	f = b
	h = eQ
	goto a
bQ:
	dK = fp
	cX = -48
bR:
	fr = m.G1
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(fr+414032+cX+48))))
	fs = mr & 31
	ft = m.Env.PyBytes_FromStringAndSize(m, bW+dK, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr+970644+cX+772))) = ft
	if ft != 0 {
		goto bS
	}
	dL = 1
	dM = 0
	fu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fu {
		g = dM
		f = b
		h = dL
		goto a
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fv
	if fv != 0 {
		g = dM
		f = b
		h = dL
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	g = dM
	f = b
	h = dL
	goto a
bN:
	mq = m.G1
	*(*int32)(unsafe.Add(a, uint32(mq+970644+cU+212))) = cW
	fp = dI + fl
	fq = dJ + 1
	if fq != 128 {
		dI = fp
		cU = cU + 4
		dJ = fq
		goto bM
	}
	goto bQ
bT:
	fx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fx {
		goto S
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fy
	if fy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	dN = 212
bU:
	fz = 1
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms+970644+dN)))
	mu = m.Env.PyObject_Hash(m, mt)
	a = m.M
	if mu == -1 {
		goto bV
	}
	fA = dN + 4
	if fA == 772 {
		goto bW
	}
	dN = fA
	goto bU
bS:
	fw = cX + 4
	if fw != 0 {
		dK = dK + fs
		cX = fw
		goto bR
	}
	goto bT
bW:
	aO = 0
	mv = m.G1
	fB = m.Env.PyLong_FromLong(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[7]))) = fB
	if fB == aO {
		g = aO
		f = b
		h = fz
		goto a
	}
	bY = 1
	mw = m.G1
	fC = m.Env.PyLong_FromLong(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[8]))) = fC
	if fC == 0 {
		g = aO
		f = b
		h = bY
		goto a
	}
	mx = m.G1
	fD = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[9]))) = fD
	if fD == 0 {
		g = aO
		f = b
		h = bY
		goto a
	}
	my = m.G1
	fE = m.Env.PyLong_FromLong(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[10]))) = fE
	if fE == 0 {
		g = aO
		f = b
		h = bY
		goto a
	}
	mz = m.G1
	fF = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[11]))) = fF
	if fF == 0 {
		g = aO
		f = b
		h = bY
		goto a
	}
	mA = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = mA
	fG = 1
	bZ = m.Env.PyTuple_Pack(m, fG, b)
	a = m.M
	if bZ == 0 {
		goto bX
	}
	fH = m.G1
	fI = Fn7590(m, 0, fH+795568, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[12]))) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fJ {
		dO = fI
		goto bY
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fK
	if fK != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bZ:
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[12])))
	dO = mC
bY:
	if dO != 0 {
		fL = dO
		goto T
	}
bX:
	mD = m.Env.PyErr_Occurred(m)
	a = m.M
	if mD == 0 {
		goto b0
	}
	g = fG
	f = b
	h = 1
	goto a
bV:
	g = 0
	f = b
	h = fz
	goto a
T:
	fM = m.G1
	fN = 0
	fO = Fn7590(m, fL, fM+795656, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[13]))) = fO
	if fO == fN {
		goto b1
	}
	fP = m.G1
	fQ = 0
	fR = Fn7590(m, fQ, fP+795676, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[14]))) = fR
	if fR != 0 {
		goto b2
	}
b1:
	mG = m.Env.PyErr_Occurred(m)
	a = m.M
	if mG != 0 {
		goto c
	}
b2:
	mH = m.Env.PyErr_Occurred(m)
	a = m.M
	if mH != 0 {
		goto c
	}
	mI = m.Env.PyErr_Occurred(m)
	a = m.M
	if mI != 0 {
		goto c
	}
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[15])))
	if mK == 0 {
		goto b3
	}
	dP = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[0])))
	mM = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[16])))
	mN = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[17])))
	mO = m.Env.PyObject_SetAttr(m, mL, mM, mN)
	a = m.M
	if mO < 0 {
		goto c
	}
b3:
	dQ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dQ == 0 {
		goto c
	}
	mP = m.G1
	mQ = m.Env.PyDict_GetItemString(m, dQ, mP+89964)
	a = m.M
	if mQ != 0 {
		goto b4
	}
	fS = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[0])))
	mS = m.Env.PyDict_SetItemString(m, dQ, fS+89964, mR)
	a = m.M
	if mS < 0 {
		goto c
	}
b4:
	mT = Fn7591(m)
	a = m.M
	if mT < 0 {
		goto c
	}
	mU = Fn7592(m)
	a = m.M
	if mU < 0 {
		goto c
	}
	mV = Fn7593(m)
	a = m.M
	if mV < 0 {
		goto c
	}
	mW = Fn7594(m)
	a = m.M
	if mW < 0 {
		goto c
	}
	mX = Fn7595(m)
	a = m.M
	if mX < 0 {
		goto c
	}
	mY = Fn7596(m)
	a = m.M
	if mY < 0 {
		goto c
	}
	mZ = Fn7597(m)
	a = m.M
	if mZ < 0 {
		goto c
	}
	m0 = Fn7598(m)
	a = m.M
	if m0 < 0 {
		goto c
	}
	m1 = Fn7599(m)
	a = m.M
	if m1 < 0 {
		goto c
	}
	m2 = Fn7600(m)
	a = m.M
	if m2 < 0 {
		goto c
	}
	m3 = Fn7601(m)
	a = m.M
	if m3 < 0 {
		goto c
	}
	T = 1
	dR = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	m5 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[18])))
	m6 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[19])))
	m7 = m.Env.PyDict_SetItem(m, m4, m5, m6)
	a = m.M
	if 0 <= m7 {
		goto b5
	}
	g = T
	f = b
	h = 3
	goto a
b0:
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[12])))
	fL = mF
	goto T
c:
	lV = 1
	g = lV
	f = b
	h = lV
	goto a
b5:
	b0 = 0
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[20])))
	br = Fn7602(m, m9, b0, b0, b0, b0)
	a = m.M
	if br == 0 {
		g = T
		f = b
		h = 9
		goto a
	}
	fT = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[1])))
	nb = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[20])))
	nc = m.Env.PyDict_SetItem(m, na, nb, br)
	a = m.M
	if 0 <= nc {
		goto b6
	}
	bT = 9
	bU = br
	bV = b0
m:
	cB = 0
	C = bT
	z = bU
	D = cB
	E = cB
	F = cB
	G = bV
	H = cB
	I = cB
e:
	lD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lD {
		goto U
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lE
	if lE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	cC = 0
	if E == cC {
		eI = C
		eJ = cC
		eK = D
		eL = F
		eM = G
		eN = H
		eO = I
		eP = cC
		goto b7
	}
	ba = C
	bb = D
	az = E
	bc = F
	bd = G
	be = H
	bf = I
	bg = cC
	bh = cC
l:
	lF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lF {
		goto V
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lG
	if lG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
V:
	eI = ba
	eJ = bh
	eK = bb
	eL = bc
	eM = bd
	eN = be
	eO = bf
	eP = bg
b7:
	if eO == 0 {
		cL = eI
		bi = eJ
		cM = eK
		bj = eL
		cN = eM
		cO = eN
		bk = eP
		goto s
	}
	cD = eI
	cE = eJ
	cF = eK
	cG = eL
	cH = eM
	cI = eN
	cJ = eO
	cK = eP
W:
	lH = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lH {
		cL = cD
		bi = cE
		cM = cF
		bj = cG
		cN = cH
		cO = cI
		bk = cK
		goto s
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lI
	if lI != 0 {
		cL = cD
		bi = cE
		cM = cF
		bj = cG
		cN = cH
		cO = cI
		bk = cK
		goto s
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	cL = cD
	bi = cE
	cM = cF
	bj = cG
	cN = cH
	cO = cI
	bk = cK
s:
	if bj == 0 {
		goto t
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lJ {
		goto t
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lK
	if lK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
t:
	if bk == 0 {
		goto u
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lL {
		goto u
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lM
	if lM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
u:
	if bi == 0 {
		goto v
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lN {
		goto v
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lO
	if lO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
v:
	if cM == 0 {
		bl = T
		bm = b
		bn = cL
		bo = cN
		bp = cO
		goto w
	}
	dp = T
	dq = b
	dr = cL
	ds = cM
	dt = cN
	du = cO
b8:
	lP = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < lP {
		bl = dp
		bm = dq
		bn = dr
		bo = dt
		bp = du
		goto w
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lQ
	if lQ != 0 {
		bl = dp
		bm = dq
		bn = dr
		bo = dt
		bp = du
		goto w
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	bl = dp
	bm = dq
	bn = dr
	bo = dt
	bp = du
w:
	if bp == 0 {
		goto x
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lR {
		goto x
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = lS
	if lS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
x:
	if bo == 0 {
		g = bl
		f = bm
		h = bn
		goto a
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lT {
		g = bl
		f = bm
		h = bn
		goto a
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lU
	if lU != 0 {
		g = bl
		f = bm
		h = bn
		goto a
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	g = bl
	f = bm
	h = bn
	goto a
b6:
	fU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fU {
		goto X
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fV
	if fV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
X:
	dS = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nd
	sQ = *(*int64)(unsafe.Add(a, uint32(dS)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = sQ
	dT = 0
	ne = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[23])))
	J = Fn7602(m, ne, b+48, 3, dT, dT)
	a = m.M
	if J == 0 {
		g = T
		f = b
		h = 10
		goto a
	}
	dU = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[24])))
	fX = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[22])))
	bs = 10
	fY = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[21])))
	bt = Fn7603(m, J, fY)
	a = m.M
	if bt == 0 {
		bT = bs
		bU = J
		bV = dT
		goto m
	}
	fZ = 0
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[1])))
	nh = m.Env.PyDict_SetItem(m, ng, fY, bt)
	a = m.M
	if nh < fZ {
		ak = bs
		al = J
		am = bt
		an = fZ
		goto g
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f0 {
		goto Y
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = f1
	if f1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Y:
	bu = Fn7603(m, J, fX)
	a = m.M
	if bu == 0 {
		aL = bs
		aM = J
		goto j
	}
	f2 = 0
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[1])))
	nk = m.Env.PyDict_SetItem(m, nj, fX, bu)
	a = m.M
	if nk < f2 {
		ak = bs
		al = J
		am = bu
		an = f2
		goto g
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f3 {
		goto Z
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f4
	if f4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
Z:
	bv = Fn7603(m, J, fW)
	a = m.M
	if bv == 0 {
		aL = bs
		aM = J
		goto j
	}
	f5 = 0
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[1])))
	nn = m.Env.PyDict_SetItem(m, nm, fW, bv)
	a = m.M
	if nn < f5 {
		dl = bs
		dm = J
		dn = bv
		do = f5
		goto p
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f6 {
		goto aa
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f7
	if f7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aa:
	f8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f8 {
		goto ab
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f9
	if f9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	dV = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = no
	np = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = np
	dW = 0
	nq = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[27])))
	ac = Fn7602(m, nq, b+48, 2, dW, dW)
	a = m.M
	if ac != 0 {
		goto b9
	}
	g = T
	f = b
	h = 11
	goto a
ac:
	eH = 0
	C = ly
	z = lz
	D = eH
	E = lA
	F = eH
	G = lB
	H = lC
	I = eH
	goto e
g:
	ly = ak
	lz = al
	lA = am
	lB = an
	lC = 0
	goto ac
j:
	bT = aL
	bU = aM
	bV = 0
	goto m
p:
	ly = dl
	lz = dm
	lA = dn
	lB = 0
	lC = do
	goto ac
b9:
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[26])))
	cY = 11
	gc = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[25])))
	bw = Fn7603(m, ac, gc)
	a = m.M
	if bw == 0 {
		bT = cY
		bU = ac
		bV = dW
		goto m
	}
	gd = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[1])))
	nt = m.Env.PyDict_SetItem(m, ns, gc, bw)
	a = m.M
	if nt < gd {
		ak = cY
		al = ac
		am = bw
		an = gd
		goto g
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ge {
		goto ad
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gf
	if gf != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ad:
	bx = Fn7603(m, ac, gb)
	a = m.M
	if bx == 0 {
		aL = cY
		aM = ac
		goto j
	}
	gg = 0
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[1])))
	nw = m.Env.PyDict_SetItem(m, nv, gb, bx)
	a = m.M
	if nw < gg {
		dl = cY
		dm = ac
		dn = bx
		do = gg
		goto p
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gh {
		goto ae
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gi
	if gi != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ae:
	gj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gj {
		goto af
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gk
	if gk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	dX = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ny
	dY = 0
	nz = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[30])))
	ad = Fn7602(m, nz, b+48, 2, dY, dY)
	a = m.M
	if ad == 0 {
		g = T
		f = b
		h = 12
		goto a
	}
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[29])))
	cZ = 12
	gn = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[28])))
	by = Fn7603(m, ad, gn)
	a = m.M
	if by == 0 {
		bT = cZ
		bU = ad
		bV = dY
		goto m
	}
	gp = 0
	nA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[1])))
	nC = m.Env.PyDict_SetItem(m, nB, gn, by)
	a = m.M
	if nC < gp {
		ak = cZ
		al = ad
		am = by
		an = gp
		goto g
	}
	gq = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gq {
		goto ag
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gr
	if gr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ag:
	bz = Fn7603(m, ad, gm)
	a = m.M
	if bz == 0 {
		aL = cZ
		aM = ad
		goto j
	}
	gs = 0
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[1])))
	nF = m.Env.PyDict_SetItem(m, nE, gm, bz)
	a = m.M
	if nF < gs {
		dl = cZ
		dm = ad
		dn = bz
		do = gs
		goto p
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gt {
		goto ah
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gu
	if gu != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ah:
	gv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gv {
		goto ai
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gw
	if gw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ai:
	c0 = m.G1
	sR = *(*int64)(unsafe.Add(a, uint32(c0)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(c0)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sS
	nG = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[33])))
	nH = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[34])))
	x = Fn7602(m, nG, b+48, 4, nH, 2)
	a = m.M
	if x == 0 {
		g = T
		f = b
		h = 14
		goto a
	}
	c1 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[35])))
	gy = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[32])))
	gz = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[36])))
	aB = 14
	gA = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[31])))
	bA = Fn7603(m, x, gA)
	a = m.M
	if bA == 0 {
		aL = aB
		aM = x
		goto j
	}
	gB = 0
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[1])))
	nK = m.Env.PyDict_SetItem(m, nJ, gA, bA)
	a = m.M
	if nK < gB {
		ak = aB
		al = x
		am = bA
		an = gB
		goto g
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gC {
		goto aj
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gD
	if gD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aj:
	bB = Fn7603(m, x, gz)
	a = m.M
	if bB == 0 {
		aL = aB
		aM = x
		goto j
	}
	gE = 0
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[1])))
	nN = m.Env.PyDict_SetItem(m, nM, gz, bB)
	a = m.M
	if nN < gE {
		ak = aB
		al = x
		am = bB
		an = gE
		goto g
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gF {
		goto ak
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gG
	if gG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ak:
	bC = Fn7603(m, x, gy)
	a = m.M
	if bC == 0 {
		aL = aB
		aM = x
		goto j
	}
	gH = 0
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[1])))
	nQ = m.Env.PyDict_SetItem(m, nP, gy, bC)
	a = m.M
	if nQ < gH {
		ak = aB
		al = x
		am = bC
		an = gH
		goto g
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gI {
		goto al
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gJ
	if gJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
al:
	bD = Fn7603(m, x, gx)
	a = m.M
	if bD == 0 {
		aL = aB
		aM = x
		goto j
	}
	gK = 0
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[1])))
	nT = m.Env.PyDict_SetItem(m, nS, gx, bD)
	a = m.M
	if nT < gK {
		dl = aB
		dm = x
		dn = bD
		do = gK
		goto p
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gL {
		goto am
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gM
	if gM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
am:
	gN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gN {
		goto an
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gO
	if gO != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	bE = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nU
	sT = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = sT
	nV = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nV
	sU = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sU
	nW = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[41])))
	nX = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[42])))
	bF = Fn7602(m, nW, b+48, 6, nX, 2)
	a = m.M
	if bF == 0 {
		g = T
		f = b
		h = 15
		goto a
	}
	c2 = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nY
	sV = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = sV
	nZ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nZ
	sW = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sW
	dZ = 0
ca:
	gP = *(*int32)(unsafe.Add(a, uint32(b+48+dZ)))
	bG = Fn7603(m, bF, gP)
	a = m.M
	if bG == 0 {
		goto ao
	}
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[1])))
	n2 = m.Env.PyDict_SetItem(m, n1, gP, bG)
	a = m.M
	if n2 < 0 {
		goto ao
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gQ {
		goto ap
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gR
	if gR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ap:
	gS = dZ + 4
	if gS != 24 {
		dZ = gS
		goto ca
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gT {
		goto aq
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gU
	if gU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aq:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[20])))
	aC = Fn7604(m, n4)
	a = m.M
	if aC != 0 {
		goto cb
	}
	g = T
	f = b
	h = 24
	goto a
h:
	lx = 0
	C = ah
	z = ai
	D = lx
	E = e
	F = c
	G = aj
	H = lx
	I = d
	goto e
y:
	ba = ez
	bb = eA
	az = eB
	bc = eC
	bd = 0
	be = eD
	bf = eE
	bg = eF
	bh = eG
	goto l
d:
	lw = 0
	ez = N
	eA = lw
	eB = O
	eC = P
	eD = lw
	eE = Q
	eF = R
	eG = S
	goto y
f:
	N = U
	O = V
	P = W
	Q = X
	R = Y
	S = 0
	goto d
k:
	U = aH
	V = aI
	W = aJ
	X = aK
	Y = 0
	goto f
b:
	lv = 0
	ez = l
	eA = n
	eB = o
	eC = p
	eD = lv
	eE = q
	eF = r
	eG = lv
	goto y
ar:
	cA = 0
	cD = ls
	cE = cA
	cF = cA
	cG = cA
	cH = lt
	cI = cA
	cJ = lu
	cK = cA
	goto W
as:
	lr = 0
	ba = 174
	bb = i
	az = s
	bc = B
	bd = lr
	be = lr
	bf = j
	bg = lp
	bh = lq
	goto l
at:
	lp = aD
	lq = lo
	goto as
n:
	ba = 182
	bb = i
	az = s
	bc = B
	bd = 0
	be = cx
	bf = j
	bg = cy
	bh = cz
	goto l
au:
	ey = 0
	ba = 186
	bb = i
	az = s
	bc = B
	bd = ey
	be = ey
	bf = j
	bg = ln
	bh = ey
	goto l
av:
	ba = 186
	bb = i
	az = s
	bc = B
	bd = bQ
	be = 0
	bf = j
	bg = ll
	bh = lm
	goto l
z:
	ll = aw
	lm = ex
	goto av
aw:
	l = lg
	n = lh
	o = li
	p = lj
	q = lk
	r = 0
	goto b
q:
	lf = 0
	C = df
	z = dg
	D = dh
	E = lf
	F = lf
	G = di
	H = dj
	I = dk
	goto e
A:
	le = 0
	df = ew
	dg = k
	dh = t
	di = le
	dj = le
	dk = y
	goto q
r:
	ld = 0
	C = c9
	z = da
	D = db
	E = dc
	F = ld
	G = dd
	H = ld
	I = de
	goto e
B:
	lc = 0
	C = et
	z = k
	D = t
	E = lc
	F = eu
	G = ev
	H = lc
	I = y
	goto e
ax:
	C = cu
	z = k
	D = t
	E = 0
	F = kM
	G = a6
	H = aG
	I = y
	goto e
ao:
	ak = 15
	al = bF
	am = bG
	an = 0
	goto g
cb:
	n5 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[43])))
	n6 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if gW == 0 {
		goto cc
	}
	n7 = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, aC, gV)
	a = m.M
	aP = n7
cd:
	if aP != 0 {
		goto ce
	}
	bT = 24
	bU = aC
	bV = 0
	goto m
cc:
	n8 = m.Env.PyObject_GetAttr(m, aC, gV)
	a = m.M
	aP = n8
	goto cd
ce:
	gX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gX {
		goto ay
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gY
	if gY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ay:
	d0 = 0
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[44])))
	ob = m.Env.PyObject_RichCompare(m, aP, oa, int32(5))
	a = m.M
	gZ = Fn7605(m, ob)
	a = m.M
	if d0 <= gZ {
		goto cf
	}
	eg = 24
	eh = aP
	ei = d0
az:
	jy = 0
	U = eg
	V = eh
	W = jy
	X = ei
	Y = jy
	goto f
cg:
	jz = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jz {
		goto aA
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jA
	if jA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aA:
	jB = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jB {
		goto aB
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = jC
	if jC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aB:
	jD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jD {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = jD + 1
ch:
	j = Fn7606(m, v)
	a = m.M
	if j != 0 {
		goto ci
	}
	jE = 0
	U = jx
	V = v
	W = v
	X = jE
	Y = jE
	goto f
cf:
	g0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < g0 {
		goto aC
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = g1
	if g1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aC:
	if gZ == 0 {
		goto cj
	}
	g2 = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oc
	d1 = 0
	od = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[30])))
	aQ = Fn7602(m, od, b+48, 1, d1, d1)
	a = m.M
	if aQ != 0 {
		goto ck
	}
	g = 1
	f = b
	h = 25
	goto a
o:
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[39])))
	bJ = Fn7604(m, op)
	a = m.M
	if bJ != 0 {
		goto cl
	}
	g = T
	f = b
	h = 31
	goto a
aD:
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
	goto o
cj:
	ha = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oi
	d2 = 0
	oj = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[46])))
	aR = Fn7602(m, oj, b+48, 1, d2, d2)
	a = m.M
	if aR != 0 {
		goto cm
	}
	g = 1
	f = b
	h = 27
	goto a
ck:
	oe = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[45])))
	bH = Fn7603(m, aQ, g3)
	a = m.M
	if bH == 0 {
		g4 = 0
		U = 25
		V = aQ
		W = d1
		X = g4
		Y = g4
		goto f
	}
	g5 = 0
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[1])))
	oh = m.Env.PyDict_SetItem(m, og, g3, bH)
	a = m.M
	if !(g5 <= oh) {
		ak = 25
		al = bH
		am = aQ
		an = g5
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < g6 {
		goto aE
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = g7
	if g7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aE:
	g8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g8 {
		goto o
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g9
	if g9 == 0 {
		hi = aQ
		goto aD
	}
	goto o
cm:
	ok = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[45])))
	bI = Fn7603(m, aR, hb)
	a = m.M
	if bI == 0 {
		hc = 0
		U = 27
		V = aR
		W = d2
		X = hc
		Y = hc
		goto f
	}
	hd = 0
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[1])))
	on = m.Env.PyDict_SetItem(m, om, hb, bI)
	a = m.M
	if !(hd <= on) {
		ak = 27
		al = bI
		am = aR
		an = hd
		goto g
	}
	he = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < he {
		goto aF
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hf
	if hf != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aF:
	hg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hg {
		goto o
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hh
	if hh != 0 {
		goto o
	}
	hi = aR
	goto aD
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bJ
	u = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if u == 0 {
		eg = 31
		eh = bJ
		ei = d0
		goto az
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hj {
		goto aG
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hk
	if hk != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aG:
	hl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hl {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hl + 1
cn:
	c3 = 31
	d = Fn7606(m, u)
	a = m.M
	if d == 0 {
		b1 = 0
		C = c3
		z = u
		D = b1
		E = u
		F = b1
		G = b1
		H = b1
		I = b1
		goto e
	}
	hm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hm {
		goto aH
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hn
	if hn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	ho = 0
	e = Fn7607(m, d)
	a = m.M
	if e == 0 {
		hp = 0
		df = c3
		dg = u
		dh = hp
		di = ho
		dj = hp
		dk = d
		goto q
	}
	d3 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[47])))
	oq = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[48])))
	or = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[49])))
	c = Fn7608(m, e, d, hq, hq, oq, or)
	a = m.M
	if c == 0 {
		d4 = 0
		C = c3
		z = u
		D = d4
		E = e
		F = d4
		G = ho
		H = d4
		I = d
		goto e
	}
	if d == u {
		goto co
	}
	hr = 0
	os = m.G1
	ot = m.Env.PyDict_SetItemString(m, c, os+106098, u)
	a = m.M
	if ot < hr {
		ah = c3
		ai = u
		aj = hr
		goto h
	}
co:
	hs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hs {
		goto aI
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ht
	if ht != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		U = 31
		V = e
		W = c
		X = d
		Y = 0
		goto f
	}
	hu = 0
	c4 = 31
	hv = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[50])))
	ov = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[37])))
	ow = m.Env.PyDict_SetItem(m, K, ou, ov)
	a = m.M
	if ow < hu {
		ah = c4
		ai = K
		aj = hu
		goto h
	}
	hw = 0
	hx = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[51])))
	oy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[52])))
	oz = m.Env.PyDict_SetItem(m, K, ox, oy)
	a = m.M
	if oz < hw {
		ah = c4
		ai = K
		aj = hw
		goto h
	}
	hy = 0
	hz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[53])))
	oB = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[54])))
	oC = m.Env.PyDict_SetItem(m, K, oA, oB)
	a = m.M
	if oC < hy {
		ah = c4
		ai = K
		aj = hy
		goto h
	}
	oD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oE = m.G9
	oF = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[55])))
	if oD != oE {
		goto cp
	}
	oG = m.Env.PyDict_SetItem(m, c, hA, K)
	a = m.M
	hB = oG
cq:
	hC = 0
	if hB < hC {
		ah = c4
		ai = K
		aj = hC
		goto h
	}
	hD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hD {
		goto aJ
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hE
	if hE != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aJ:
	d5 = 38
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[26])))
	bK = Fn7604(m, oJ)
	a = m.M
	if bK == 0 {
		aH = d5
		aI = e
		aJ = c
		aK = d
		goto k
	}
	oK = m.G38
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oK
	oL = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oL
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c5
	oM = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[56])))
	if aS == c5 {
		N = d5
		O = e
		P = c
		Q = d
		R = c5
		S = bK
		goto d
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hF {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hF + 1
cr:
	aT = m.Env.PyObject_Vectorcall(m, bK, b+52, int32(-2147483648), aS)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hG {
		goto aK
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hH
	if hH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aK:
	hI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hI {
		goto aL
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hJ
	if hJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aL:
	if aT == 0 {
		U = d5
		V = e
		W = c
		X = d
		Y = c5
		goto f
	}
	oN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oO = m.G9
	oP = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[51])))
	if oN != oO {
		goto cs
	}
	oQ = m.Env.PyDict_SetItem(m, c, hK, aT)
	a = m.M
	hL = oQ
ct:
	hM = 0
	if hM <= hL {
		goto cu
	}
	ah = 38
	ai = aT
	aj = hM
	goto h
cp:
	oH = m.Env.PyObject_SetItem(m, c, hA, K)
	a = m.M
	hB = oH
	goto cq
cs:
	oR = m.Env.PyObject_SetItem(m, c, hK, aT)
	a = m.M
	hL = oR
	goto ct
cu:
	hN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hN {
		goto aM
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hO
	if hO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aM:
	d6 = 39
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[26])))
	bL = Fn7604(m, oT)
	a = m.M
	if bL == 0 {
		aH = d6
		aI = e
		aJ = c
		aK = d
		goto k
	}
	hP = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hP
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c6
	oU = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[57])))
	if aU == c6 {
		l = d6
		n = bL
		o = e
		p = c
		q = d
		r = c6
		goto b
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hQ {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = hQ + 1
cv:
	aV = m.Env.PyObject_Vectorcall(m, bL, b+52, int32(-2147483648), aU)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hR {
		goto aN
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hS
	if hS != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aN:
	hT = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hT {
		goto aO
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hU
	if hU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aO:
	if aV == 0 {
		l = d6
		n = 0
		o = e
		p = c
		q = d
		r = c6
		goto b
	}
	oV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oW = m.G9
	oX = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[53])))
	if oV != oW {
		goto cw
	}
	oY = m.Env.PyDict_SetItem(m, c, hV, aV)
	a = m.M
	hW = oY
cx:
	hX = 0
	if hX <= hW {
		goto cy
	}
	ah = 39
	ai = aV
	aj = hX
	goto h
cw:
	oZ = m.Env.PyObject_SetItem(m, c, hV, aV)
	a = m.M
	hW = oZ
	goto cx
cy:
	hY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hY {
		goto aP
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hZ
	if hZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aP:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		U = 41
		V = e
		W = c
		X = d
		Y = 0
		goto f
	}
	d7 = 0
	h0 = 41
	h1 = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[58])))
	o1 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[59])))
	o2 = m.Env.PyDict_SetItem(m, ao, o0, o1)
	a = m.M
	if o2 < d7 {
		ah = h0
		ai = ao
		aj = d7
		goto h
	}
	b2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[60])))
	o4 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[48])))
	o5 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[1])))
	o6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[61])))
	ap = Fn7609(m, b2+795376, 8, o3, o4, o5, o6)
	a = m.M
	if ap == 0 {
		ah = h0
		ai = ao
		aj = d7
		goto h
	}
	o7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = ao
	b3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b3 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b3 + 1
	if b3 == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b3
	if b3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
C:
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o9 = m.G9
	pa = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[62])))
	if o8 != o9 {
		goto cz
	}
	pb = m.Env.PyDict_SetItem(m, c, h2, ap)
	a = m.M
	h3 = pb
cA:
	h4 = 0
	if h4 <= h3 {
		goto cB
	}
	l = 41
	n = ap
	o = e
	p = c
	q = d
	r = h4
	goto b
cz:
	pc = m.Env.PyObject_SetItem(m, c, h2, ap)
	a = m.M
	h3 = pc
	goto cA
cB:
	h5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < h5 {
		goto aQ
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = h6
	if h6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aQ:
	b4 = 45
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		aH = b4
		aI = e
		aJ = c
		aK = d
		goto k
	}
	h7 = 0
	h8 = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[58])))
	pe = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[63])))
	pf = m.Env.PyDict_SetItem(m, aq, pd, pe)
	a = m.M
	if pf < h7 {
		N = b4
		O = e
		P = c
		Q = d
		R = aq
		S = h7
		goto d
	}
	d8 = 0
	b5 = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[64])))
	ph = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[48])))
	pi = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[1])))
	pj = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[65])))
	aW = Fn7609(m, b5+795392, d8, pg, ph, pi, pj)
	a = m.M
	if aW == d8 {
		N = b4
		O = e
		P = c
		Q = d
		R = aq
		S = d8
		goto d
	}
	pk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = aq
	b6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b6 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = b6 + 1
	if b6 == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = b6
	if b6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
D:
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h9
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aX = Fn7610(m, pm, b+52, -2147483647)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ia {
		goto aR
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ib
	if ib != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aR:
	if aX == 0 {
		U = b4
		V = e
		W = c
		X = d
		Y = h9
		goto f
	}
	pn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	po = m.G9
	pp = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[67])))
	if pn != po {
		goto cC
	}
	pq = m.Env.PyDict_SetItem(m, c, ic, aX)
	a = m.M
	id = pq
cD:
	ie = 0
	if id < ie {
		l = b4
		n = aX
		o = e
		p = c
		q = d
		r = ie
		goto b
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ig {
		goto aS
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ih
	if ih != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aS:
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar != 0 {
		goto cE
	}
	U = 50
	V = e
	W = c
	X = d
	Y = 0
	goto f
cC:
	pr = m.Env.PyObject_SetItem(m, c, ic, aX)
	a = m.M
	id = pr
	goto cD
cE:
	ii = 0
	ij = 50
	ik = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[58])))
	pt = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[68])))
	pu = m.Env.PyDict_SetItem(m, ar, ps, pt)
	a = m.M
	if pu < ii {
		ah = ij
		ai = ar
		aj = ii
		goto h
	}
	il = 0
	b7 = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[69])))
	pw = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[48])))
	px = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[1])))
	py = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[70])))
	aY = Fn7609(m, b7+795408, il, pv, pw, px, py)
	a = m.M
	if aY == 0 {
		im = 0
		C = ij
		z = ar
		D = im
		E = e
		F = c
		G = im
		H = il
		I = d
		goto e
	}
	pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = ar
	b8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b8 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b8 + 1
	if b8 == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b8
	if b8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = in
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	aZ = Fn7610(m, pB, b+52, -2147483647)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < io {
		goto aT
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ip
	if ip != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aT:
	iq = 50
	if aZ == 0 {
		U = iq
		V = e
		W = c
		X = d
		Y = in
		goto f
	}
	pC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pD = m.G9
	pE = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[71])))
	if pC != pD {
		goto cF
	}
	pF = m.Env.PyDict_SetItem(m, c, ir, aZ)
	a = m.M
	is = pF
cG:
	it = 0
	if is < it {
		l = iq
		n = aZ
		o = e
		p = c
		q = d
		r = it
		goto b
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iu {
		goto aU
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iv
	if iv != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aU:
	b9 = 54
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		aH = b9
		aI = e
		aJ = c
		aK = d
		goto k
	}
	iw = 0
	ix = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[72])))
	pI = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[73])))
	pJ = m.Env.PyDict_SetItem(m, Z, pH, pI)
	a = m.M
	if pJ < iw {
		l = b9
		n = Z
		o = e
		p = c
		q = d
		r = iw
		goto b
	}
	iy = 0
	iz = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[58])))
	pL = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[59])))
	pM = m.Env.PyDict_SetItem(m, Z, pK, pL)
	a = m.M
	if pM < iy {
		l = b9
		n = Z
		o = e
		p = c
		q = d
		r = iy
		goto b
	}
	d9 = 0
	ca = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[74])))
	pO = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[48])))
	pP = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[1])))
	pQ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[75])))
	as = Fn7609(m, ca+795424, d9, pN, pO, pP, pQ)
	a = m.M
	if as == d9 {
		l = b9
		n = Z
		o = e
		p = c
		q = d
		r = d9
		goto b
	}
	pR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = Z
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb + 1
	if cb == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb
	if cb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	pS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pT = m.G9
	pU = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[76])))
	if pS != pT {
		goto cH
	}
	pV = m.Env.PyDict_SetItem(m, c, iA, as)
	a = m.M
	iB = pV
cI:
	iC = 0
	if iC <= iB {
		goto cJ
	}
	N = b9
	O = e
	P = c
	Q = d
	R = as
	S = iC
	goto d
cF:
	pG = m.Env.PyObject_SetItem(m, c, ir, aZ)
	a = m.M
	is = pG
	goto cG
cH:
	pW = m.Env.PyObject_SetItem(m, c, iA, as)
	a = m.M
	iB = pW
	goto cI
cJ:
	iD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iD {
		goto aV
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iE
	if iE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aV:
	cc = 67
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		aH = cc
		aI = e
		aJ = c
		aK = d
		goto k
	}
	iF = 0
	iG = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[77])))
	pY = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[78])))
	pZ = m.Env.PyDict_SetItem(m, aa, pX, pY)
	a = m.M
	if pZ < iF {
		N = cc
		O = e
		P = c
		Q = d
		R = aa
		S = iF
		goto d
	}
	ea = 0
	iH = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[58])))
	p1 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[63])))
	p2 = m.Env.PyDict_SetItem(m, aa, p0, p1)
	a = m.M
	if p2 < ea {
		N = cc
		O = e
		P = c
		Q = d
		R = aa
		S = ea
		goto d
	}
	cd = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[79])))
	p4 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[48])))
	p5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[1])))
	p6 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[80])))
	ae = Fn7609(m, cd+795440, 8, p3, p4, p5, p6)
	a = m.M
	if ae == 0 {
		N = cc
		O = e
		P = c
		Q = d
		R = aa
		S = ea
		goto d
	}
	p7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	p8 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = eb
	iI = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < iI {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = iI + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = aa
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ce {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce + 1
	if ce == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qa = m.G9
	qb = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[82])))
	if p9 != qa {
		goto cL
	}
	qc = m.Env.PyDict_SetItem(m, c, iJ, ae)
	a = m.M
	iK = qc
cM:
	iL = 0
	if iK < iL {
		l = cc
		n = ae
		o = e
		p = c
		q = d
		r = iL
		goto b
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iM {
		goto aW
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iN
	if iN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aW:
	cf = 94
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		aH = cf
		aI = e
		aJ = c
		aK = d
		goto k
	}
	iO = 0
	iP = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[83])))
	qf = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[78])))
	qg = m.Env.PyDict_SetItem(m, ab, qe, qf)
	a = m.M
	if qg < iO {
		l = cf
		n = ab
		o = e
		p = c
		q = d
		r = iO
		goto b
	}
	ec = 0
	iQ = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[58])))
	qi = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[63])))
	qj = m.Env.PyDict_SetItem(m, ab, qh, qi)
	a = m.M
	if qj < ec {
		l = cf
		n = ab
		o = e
		p = c
		q = d
		r = ec
		goto b
	}
	cg = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[84])))
	ql = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[48])))
	qm = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[1])))
	qn = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[85])))
	at = Fn7609(m, cg+795456, 8, qk, ql, qm, qn)
	a = m.M
	if at == 0 {
		l = cf
		n = ab
		o = e
		p = c
		q = d
		r = ec
		goto b
	}
	qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = ab
	ch = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ch {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ch + 1
	if ch == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ch
	if ch != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	qp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qq = m.G9
	qr = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[86])))
	if qp != qq {
		goto cN
	}
	qs = m.Env.PyDict_SetItem(m, c, iR, at)
	a = m.M
	iS = qs
cO:
	iT = 0
	if iT <= iS {
		goto cP
	}
	N = cf
	O = e
	P = c
	Q = d
	R = at
	S = iT
	goto d
cL:
	qd = m.Env.PyObject_SetItem(m, c, iJ, ae)
	a = m.M
	iK = qd
	goto cM
cN:
	qt = m.Env.PyObject_SetItem(m, c, iR, at)
	a = m.M
	iS = qt
	goto cO
cP:
	iU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iU {
		goto aX
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iV
	if iV != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aX:
	bM = 125
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		aH = bM
		aI = e
		aJ = c
		aK = d
		goto k
	}
	iW = 0
	iX = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[87])))
	qv = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[63])))
	qw = m.Env.PyDict_SetItem(m, L, qu, qv)
	a = m.M
	if qw < iW {
		N = bM
		O = e
		P = c
		Q = d
		R = L
		S = iW
		goto d
	}
	iY = 0
	iZ = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[77])))
	qy = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[78])))
	qz = m.Env.PyDict_SetItem(m, L, qx, qy)
	a = m.M
	if qz < iY {
		N = bM
		O = e
		P = c
		Q = d
		R = L
		S = iY
		goto d
	}
	ed = 0
	i0 = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[58])))
	qB = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[63])))
	qC = m.Env.PyDict_SetItem(m, L, qA, qB)
	a = m.M
	if qC < ed {
		N = bM
		O = e
		P = c
		Q = d
		R = L
		S = ed
		goto d
	}
	ci = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[88])))
	qE = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[48])))
	qF = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[1])))
	qG = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[89])))
	au = Fn7609(m, ci+795472, 8, qD, qE, qF, qG)
	a = m.M
	if au == 0 {
		N = bM
		O = e
		P = c
		Q = d
		R = L
		S = ed
		goto d
	}
	qH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = L
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cj + 1
	if cj == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cj
	if cj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	qI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qJ = m.G9
	qK = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[90])))
	if qI != qJ {
		goto cQ
	}
	qL = m.Env.PyDict_SetItem(m, c, i1, au)
	a = m.M
	i2 = qL
cR:
	i3 = 0
	if i2 < i3 {
		l = bM
		n = au
		o = e
		p = c
		q = d
		r = i3
		goto b
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i4 {
		goto aY
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i5
	if i5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aY:
	i6 = 0
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[47])))
	af = Fn7611(m, e, qO, d, c)
	a = m.M
	if af != 0 {
		goto cS
	}
	i7 = 0
	jj = i7
	jk = i6
	jl = i7
cT:
	jm = 0
	ba = 31
	bb = jj
	az = e
	bc = c
	bd = jm
	be = jm
	bf = d
	bg = jk
	bh = jl
	goto l
cQ:
	qM = m.Env.PyObject_SetItem(m, c, i1, au)
	a = m.M
	i2 = qM
	goto cR
cU:
	jn = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jn {
		goto aZ
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = jo
	if jo != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aZ:
	jp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jp {
		goto a0
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jq
	if jq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a0:
	jr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jr {
		goto a1
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = js
	if js != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a1:
	jt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jt {
		goto a2
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ju
	if ju != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a2:
	jv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jv {
		goto a3
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jw
	if jw != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a3:
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[47])))
	a1 = Fn7604(m, qY)
	a = m.M
	if a1 != 0 {
		goto cV
	}
	g = 1
	f = b
	h = 168
	goto a
cS:
	qP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	ee = 30
	qQ = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[25])))
	bN = Fn7604(m, qR)
	a = m.M
	if bN == 0 {
		l = ee
		n = af
		o = e
		p = c
		q = d
		r = i6
		goto b
	}
	qS = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qS
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ef
	qT = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[91])))
	if a0 == ef {
		jd = bN
		goto cW
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i8 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = i8 + 1
cX:
	ck = m.Env.PyObject_Vectorcall(m, bN, b+52, int32(-2147483648), a0)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i9 {
		goto a4
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ja
	if ja != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a4:
	jb = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jb {
		goto a5
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = jc
	if jc != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
a5:
	if ck != 0 {
		goto cY
	}
	jd = 0
cW:
	ez = ee
	eA = af
	eB = e
	eC = c
	eD = jd
	eE = d
	eF = ef
	eG = 0
	goto y
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = je
	bO = Fn7610(m, ck, b+52, -2147483647)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jf {
		goto a6
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jg
	if jg != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
a6:
	if bO == 0 {
		l = ee
		n = af
		o = e
		p = c
		q = d
		r = je
		goto b
	}
	jh = 0
	ji = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[1])))
	qV = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[47])))
	qW = m.Env.PyDict_SetItem(m, qU, qV, bO)
	a = m.M
	if jh <= qW {
		goto cU
	}
	jj = af
	jk = bO
	jl = jh
	goto cT
cV:
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[40])))
	bP = Fn7604(m, q0)
	a = m.M
	if bP == 0 {
		ls = 168
		lt = 0
		lu = a1
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	jx = 168
	v = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if v != 0 {
		goto cg
	}
	eg = jx
	eh = bP
	ei = a1
	goto az
ci:
	jF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jF {
		goto a7
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jG
	if jG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a7:
	s = Fn7607(m, j)
	a = m.M
	if s == 0 {
		cl = 0
		cD = 168
		cE = cl
		cF = cl
		cG = v
		cH = cl
		cI = cl
		cJ = j
		cK = cl
		goto W
	}
	c7 = 168
	ej = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[92])))
	q1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[48])))
	q2 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[93])))
	i = Fn7608(m, s, j, jH, jH, q1, q2)
	a = m.M
	if i == 0 {
		aH = c7
		aI = s
		aJ = v
		aK = j
		goto k
	}
	if j == v {
		goto cZ
	}
	jI = 0
	q3 = m.G1
	q4 = m.Env.PyDict_SetItemString(m, i, q3+106098, v)
	a = m.M
	if q4 < jI {
		l = c7
		n = i
		o = s
		p = v
		q = j
		r = jI
		goto b
	}
cZ:
	jJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jJ {
		goto a8
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jK
	if jK != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a8:
	ek = 0
	B = m.Env.PyList_New(m, ek)
	a = m.M
	if B == 0 {
		l = c7
		n = i
		o = s
		p = 0
		q = j
		r = ek
		goto b
	}
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		lp = ek
		lq = 0
		goto as
	}
	jL = 0
	jM = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[94])))
	q6 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[38])))
	q7 = m.Env.PyDict_SetItem(m, aD, q5, q6)
	a = m.M
	if q7 < jL {
		lo = jL
		goto at
	}
	el = 0
	cm = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[95])))
	q9 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[48])))
	ra = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[1])))
	rb = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[96])))
	ag = Fn7609(m, cm+795488, el, q8, q9, ra, rb)
	a = m.M
	if ag == el {
		lo = el
		goto at
	}
	rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	rd = m.Env.PyList_Append(m, B, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = aD
	cn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cn {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cn + 1
	if cn == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cn
	if cn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
J:
	re = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rf = m.G9
	rg = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[97])))
	if re != rf {
		goto c0
	}
	rh = m.Env.PyDict_SetItem(m, i, jN, ag)
	a = m.M
	jO = rh
c1:
	jP = 0
	if jP <= jO {
		goto c2
	}
	C = 174
	z = ag
	D = i
	E = s
	F = B
	G = jP
	H = 0
	I = j
	goto e
c0:
	ri = m.Env.PyObject_SetItem(m, i, jN, ag)
	a = m.M
	jO = ri
	goto c1
c2:
	jQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jQ {
		goto a9
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jR
	if jR != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a9:
	jS = 0
	rj = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[45])))
	aE = Fn7604(m, rk)
	a = m.M
	if aE == 0 {
		jT = 0
		cx = jT
		cy = jS
		cz = jT
		goto n
	}
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		cx = 0
		cy = jS
		cz = aE
		goto n
	}
	em = 0
	jU = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[58])))
	rm = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[59])))
	rn = m.Env.PyDict_SetItem(m, av, rl, rm)
	a = m.M
	if rn < em {
		cx = av
		cy = em
		cz = aE
		goto n
	}
	co = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[98])))
	rp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[48])))
	rq = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[1])))
	rr = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[99])))
	a2 = Fn7609(m, co+795504, 8, ro, rp, rq, rr)
	a = m.M
	if a2 == 0 {
		cx = av
		cy = em
		cz = aE
		goto n
	}
	rs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+76)) = av
	cp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cp {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cp + 1
	if cp == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cp
	if cp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	a3 = Fn7610(m, aE, b+52, -2147483647)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jV {
		goto ba
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jW
	if jW != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ba:
	jX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jX {
		goto bb
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jY
	if jY != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bb:
	if a3 == 0 {
		en = 0
		cx = en
		cy = en
		cz = en
		goto n
	}
	rt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ru = m.G9
	rv = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[100])))
	if rt != ru {
		goto c3
	}
	rw = m.Env.PyDict_SetItem(m, i, jZ, a3)
	a = m.M
	j0 = rw
c4:
	j1 = 0
	if j1 <= j0 {
		goto c5
	}
	C = 182
	z = a3
	D = i
	E = s
	F = B
	G = j1
	H = 0
	I = j
	goto e
c3:
	rx = m.Env.PyObject_SetItem(m, i, jZ, a3)
	a = m.M
	j0 = rx
	goto c4
c5:
	j2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < j2 {
		goto bc
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = j3
	if j3 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bc:
	eo = 0
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[45])))
	bQ = Fn7604(m, rz)
	a = m.M
	if bQ == eo {
		ln = eo
		goto au
	}
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		ll = eo
		lm = 0
		goto av
	}
	j4 = 0
	j5 = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[101])))
	rB = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[63])))
	rC = m.Env.PyDict_SetItem(m, aw, rA, rB)
	a = m.M
	if rC < j4 {
		ex = j4
		goto z
	}
	ep = 0
	j6 = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[58])))
	rE = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[59])))
	rF = m.Env.PyDict_SetItem(m, aw, rD, rE)
	a = m.M
	if rF < ep {
		ex = ep
		goto z
	}
	cq = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[102])))
	rH = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[48])))
	rI = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[1])))
	rJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[103])))
	a4 = Fn7609(m, cq+795520, 8, rG, rH, rI, rJ)
	a = m.M
	if a4 == 0 {
		ex = ep
		goto z
	}
	rK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = aw
	cr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cr {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cr + 1
	if cr == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cr
	if cr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = Fn7610(m, bQ, b+52, -2147483647)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < j7 {
		goto bd
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = j8
	if j8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bd:
	j9 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < j9 {
		goto be
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ka
	if ka != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
be:
	if a5 == 0 {
		ln = 0
		goto au
	}
	rL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rM = m.G9
	rN = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[104])))
	if rL != rM {
		goto c6
	}
	rO = m.Env.PyDict_SetItem(m, i, kb, a5)
	a = m.M
	kc = rO
c7:
	kd = 0
	if kd <= kc {
		goto c8
	}
	C = 186
	z = a5
	D = i
	E = s
	F = B
	G = kd
	H = 0
	I = j
	goto e
c6:
	rP = m.Env.PyObject_SetItem(m, i, kb, a5)
	a = m.M
	kc = rP
	goto c7
c8:
	ke = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ke {
		goto bf
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kf
	if kf != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bf:
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[92])))
	aF = Fn7611(m, s, rR, j, i)
	a = m.M
	if aF == 0 {
		lg = c7
		lh = i
		li = s
		lj = B
		lk = j
		goto aw
	}
	rS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	Fn7612(m, B, aF)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kg {
		goto bg
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kh
	if kh != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bg:
	ki = 0
	kj = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[1])))
	rU = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[92])))
	rV = m.Env.PyDict_SetItem(m, rT, rU, aF)
	a = m.M
	if !(ki <= rV) {
		c9 = 168
		da = aF
		db = i
		dc = s
		dd = ki
		de = j
		goto r
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kk {
		goto bh
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kl
	if kl != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bh:
	km = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < km {
		goto bi
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kn
	if kn != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bi:
	ko = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ko {
		goto bj
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kp
	if kp != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bj:
	kq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kq {
		goto bk
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kr
	if kr != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bk:
	rW = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[105])))
	bR = Fn7604(m, rX)
	a = m.M
	if bR == 0 {
		g = 1
		f = b
		h = 191
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bR
	w = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if w == 0 {
		ls = 191
		lt = 0
		lu = bR
		goto ar
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ks {
		goto bl
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kt
	if kt != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bl:
	ku = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ku {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ku + 1
c9:
	eq = 191
	t = Fn7606(m, w)
	a = m.M
	if t == 0 {
		kv = 0
		U = eq
		V = w
		W = kv
		X = w
		Y = kv
		goto f
	}
	kw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kw {
		goto bm
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kx
	if kx != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bm:
	ky = 0
	y = Fn7607(m, t)
	a = m.M
	if y == 0 {
		kz = 0
		l = eq
		n = t
		o = w
		p = ky
		q = kz
		r = kz
		goto b
	}
	er = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[106])))
	rY = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[48])))
	rZ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[107])))
	k = Fn7608(m, y, t, kA, kA, rY, rZ)
	a = m.M
	if k == 0 {
		lg = eq
		lh = t
		li = w
		lj = ky
		lk = y
		goto aw
	}
	if t == w {
		goto da
	}
	kB = 0
	r0 = m.G1
	r1 = m.Env.PyDict_SetItemString(m, k, r0+106098, w)
	a = m.M
	if !(kB <= r1) {
		c9 = 191
		da = k
		db = t
		dc = w
		dd = kB
		de = y
		goto r
	}
da:
	kC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kC {
		goto bn
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kD
	if kD != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bn:
	c8 = 202
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		ew = c8
		goto A
	}
	kE = 0
	kF = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[108])))
	r3 = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[109])))
	r4 = m.Env.PyDict_SetItem(m, ax, r2, r3)
	a = m.M
	if r4 < kE {
		c9 = c8
		da = k
		db = t
		dc = ax
		dd = kE
		de = y
		goto r
	}
	es = 0
	cs = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[110])))
	r6 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[48])))
	r7 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[1])))
	r8 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[111])))
	ay = Fn7609(m, cs+795536, es, r5, r6, r7, r8)
	a = m.M
	if ay == es {
		c9 = c8
		da = k
		db = t
		dc = ax
		dd = es
		de = y
		goto r
	}
	r9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = ax
	ct = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ct {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ct + 1
	if ct == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ct
	if ct != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
M:
	sa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	sb = m.G9
	sc = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[97])))
	if sa != sb {
		goto db
	}
	sd = m.Env.PyDict_SetItem(m, k, kG, ay)
	a = m.M
	kH = sd
dc:
	kI = 0
	if kH < kI {
		et = c8
		eu = ay
		ev = kI
		goto B
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kJ {
		goto bo
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kK
	if kK != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bo:
	kL = 0
	cu = 209
	sf = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[45])))
	a6 = Fn7604(m, sg)
	a = m.M
	if a6 != 0 {
		goto dd
	}
	df = cu
	dg = k
	dh = t
	di = 0
	dj = kL
	dk = y
	goto q
db:
	se = m.Env.PyObject_SetItem(m, k, kG, ay)
	a = m.M
	kH = se
	goto dc
dd:
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG == 0 {
		df = cu
		dg = k
		dh = t
		di = a6
		dj = kL
		dk = y
		goto q
	}
	kM = 0
	kN = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[58])))
	si = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[92])))
	sj = m.Env.PyDict_SetItem(m, aG, sh, si)
	a = m.M
	if sj < kM {
		goto ax
	}
	cv = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[112])))
	sl = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[48])))
	sm = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[1])))
	sn = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[113])))
	a7 = Fn7609(m, cv+795552, 8, sk, sl, sm, sn)
	a = m.M
	if a7 == 0 {
		goto ax
	}
	so = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = aG
	cw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cw {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cw + 1
	if cw == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cw
	if cw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	a8 = Fn7610(m, a6, b+52, -2147483647)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kO {
		goto bp
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kP
	if kP != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bp:
	kQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kQ {
		goto bq
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kR
	if kR != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bq:
	if a8 == 0 {
		ew = cu
		goto A
	}
	sp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	sq = m.G9
	sr = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[114])))
	if sp != sq {
		goto de
	}
	ss = m.Env.PyDict_SetItem(m, k, kS, a8)
	a = m.M
	kT = ss
df:
	kU = 0
	if kT < kU {
		et = cu
		eu = a8
		ev = kU
		goto B
	}
	kV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kV {
		goto br
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kW
	if kW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
br:
	kX = 191
	su = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[106])))
	a9 = Fn7611(m, y, sv, t, k)
	a = m.M
	if a9 == 0 {
		ew = kX
		goto A
	}
	sw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	kY = 0
	kZ = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[1])))
	sy = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[106])))
	sz = m.Env.PyDict_SetItem(m, sx, sy, a9)
	a = m.M
	if sz < kY {
		et = kX
		eu = a9
		ev = kY
		goto B
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < k0 {
		goto bs
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = k1
	if k1 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bs:
	k2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < k2 {
		goto bt
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = k3
	if k3 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bt:
	k4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < k4 {
		goto bu
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = k5
	if k5 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bu:
	k6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < k6 {
		goto bv
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = k7
	if k7 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bv:
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		goto c
	}
	k8 = 0
	k9 = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[1])))
	sB = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[115])))
	sC = m.Env.PyDict_SetItem(m, sA, sB, bS)
	a = m.M
	if k8 <= sC {
		goto dg
	}
	dp = T
	dq = b
	dr = 1
	ds = bS
	dt = k8
	du = 0
	goto b8
de:
	st = m.Env.PyObject_SetItem(m, k, kS, a8)
	a = m.M
	kT = st
	goto df
dg:
	la = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < la {
		aA = b
		goto i
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = lb
	if lb != 0 {
		aA = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	aA = b
	goto i
bA:
	sK = m.Env.PyErr_Occurred(m)
	a = m.M
	if sK != 0 {
		aA = f
		goto i
	}
	sL = m.G1
	sM = m.G3
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	m.Env.PyErr_SetString(m, sN, sL+89959)
	a = m.M
	aA = f
	goto i
bC:
	l3 = 0
	goto bD
}
func Fn8848(m *base.Module, l0 int32) int32 {
	a := m.M
	var jj, i, jk, di, jl, jm, jn, dj, dk, bV, cf, dl, dm, dn, do, dp int32
	var dq, cg, jo, jp, jq, jr, ch, dr, ci, ds, js, dt, cj, jt, du, ju int32
	var dv, dw, dx, dy, dz, dA, dB, ck, F, be, dC, dD, cl, jv, jw, aY int32
	var bW, aC, jx, jy, dE, dF, jz, dG, dH, cm, bf, jA, jB, cn, bX, co int32
	var cp, bY, bZ, cq, cr, b0, cs, jC, jD, dI, dJ, b1, jE, b2, dK, dL int32
	var jF, dM, dN, ct, b3, dO, jG, dP, dQ, cu, cv, dR, dS, dT, dU, dV int32
	var cw, cx, jH, jI, jJ, dW, aZ, jK, dX, jL, dY, cy, jM, dZ, jN, d0 int32
	var jO, jP, d1, bg, d2, d3, d4, d5, jQ, jR, d6, jS, jT, cz, jU, d7 int32
	var jV, jW, jX, cA, jY, jZ, j0, j1, cB, j2, j3, d8, j4, j5, j6, j7 int32
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, d9, ki, kj, a0, ea, kk int32
	var eb, ec, A, ed, bh, kl, km, kn, ko, ee, kp, kq, kr, ks, ef, eg int32
	var kt, ku, kv, eh, kw, kx, ky, kz, b4, bi, kA, kB, kC, kD, Z, kE int32
	var kF, cC, ei, bj, ej, ek, kG, kH, kI, el, em, cD, bk, kJ, kK, kL int32
	var kM, aD, kN, en, kO, kP, kQ, eo, ep, cE, bl, kR, kS, kT, kU, aE int32
	var kV, eq, kW, kX, kY, er, es, H, et, b5, kZ, k0, k1, k2, eu, k3 int32
	var k4, k5, k6, ev, k7, k8, k9, la, cF, bm, lb, lc, ld, le, aa, lf int32
	var lg, cG, ew, bn, ex, ey, lh, li, lj, ez, eA, cH, bo, lk, ll, lm int32
	var ln, aF, lo, eB, lp, lq, lr, eC, eD, cI, bp, ls, lt, lu, lv, aG int32
	var lw, eE, lx, ly, lz, eF, eG, bq, eH, lA, lB, lC, lD, ak, lE, lF int32
	var cJ, eI, eJ, eK, lG, lH, lI, eL, eM, cK, br, lJ, lK, lL, lM, aH int32
	var lN, eN, lO, lP, lQ, eO, eP, cL, bs, lR, lS, lT, lU, aI, lV, eQ int32
	var lW, lX, lY, eR, eS, bt, eT, lZ, l1, l2, l3, al, l4, l5, cM, eU int32
	var eV, eW, l6, l7, l8, eX, eY, eZ, l9, ma, mb, mc, bu, e0, md, me int32
	var mf, mg, am, mh, mi, cN, e1, e2, e3, mj, mk, ml, e4, e5, cO, bv int32
	var mm, mn, mo, mp, aJ, mq, e6, mr, ms, mt, e7, e8, ab, e9, fa, mu int32
	var mv, mw, mx, b6, bw, my, mz, mA, mB, an, mC, bx, fb, fc, mD, mE int32
	var mF, fd, fe, cP, by, mG, mH, mI, mJ, aK, mK, ff, mL, mM, mN, fg int32
	var fh, ac, fi, fj, mO, mP, mQ, mR, cQ, bz, mS, mT, mU, mV, ao, mW int32
	var bA, b7, fk, mX, mY, mZ, fl, fm, m0, m1, B, cR, O, cS, fn, m2 int32
	var m3, o, m4, fo, fp, m5, m6, cT, bB, m7, m8, m9, na, ap, nb, nc int32
	var nd, ne, fq, nf, ng, fr, fs, ft, cU, bC, nh, ni, nj, nk, aq, nl int32
	var nm, nn, no, fu, np, nq, fv, fw, fx, nr, ns, aL, nt, fy, nu, nv int32
	var nw, fz, fA, fB, fC, fD, fE, fF, fG, nx, ny, a1, fH, cV, p, fI int32
	var fJ, fK, C, fL, fM, P, b8, cW, fN, nz, nA, G, nB, nC, fO, fP int32
	var bD, fQ, nD, nE, nF, nG, ar, nH, nI, nJ, nK, fR, nL, nM, fS, fT int32
	var fU, nN, nO, aM, nP, fV, nQ, nR, nS, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, nT, nU, a2, q, f4, f5, f6, b9, I, f7, f8, f9, U, cX, ga int32
	var nV, nW, ad, nX, nY, gb, gc, nZ, n0, aN, n1, gd, n2, n3, n4, ge int32
	var gf, gg, gh, gi, gj, gk, gl, n5, n6, a3, r, gm, gn, gp, D, gq int32
	var gr, gs, Q, cY, gt, n7, n8, R, n9, oa, gu, gv, gw, cZ, bE, ob int32
	var oc, od, oe, aO, of, og, oh, oi, gx, gy, gz, oj, ok, aP, ol, gA int32
	var om, on, oo, gB, gC, gD, gE, gF, gG, gH, gI, op, oq, a4, gJ, gK int32
	var s, gL, gM, gN, E, gO, gP, bF, S, c0, gQ, or, os, T, ot, ou int32
	var gR, gS, gT, bG, ov, ow, ox, oy, as, oz, oA, c1, gU, oB, oC, oD int32
	var gV, gW, oE, oF, aQ, oG, gX, oH, oI, oJ, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, a5, oK, oL, a6, ca, oM, oN, g6, g7, g8, c2, bH, oO, oP int32
	var oQ, oR, aR, oS, g9, oT, oU, oV, ha, hb, c3, bI, oW, oX, oY, oZ int32
	var aS, o0, hc, o1, o2, o3, hd, he, o4, o5, a7, o6, o7, bJ, hf, o8 int32
	var o9, at, hg, hh, hi, hj, hk, pa, pb, au, pc, hl, pd, hm, pe, pf int32
	var hn, ho, hp, hq, hr, hs, pg, ph, a8, t, ht, hu, hv, cb, J, hw int32
	var hx, V, c4, hy, pi, pj, ae, pk, pl, hz, hA, pm, pn, aT, po, hB int32
	var pp, pq, pr, hC, hD, hE, hF, hG, hH, hI, hJ, ps, pt, a9, hK, u int32
	var hL, hM, hN, K, hO, hP, hQ, W, c5, hR, pu, pv, af, pw, px, hS int32
	var hT, hU, py, pz, aU, pA, hV, pB, pC, pD, hW, hX, hY, hZ, h0, h1 int32
	var h2, h3, pE, pF, ba, h4, h5, v, h6, h7, h8, L, h9, ia, bK, X int32
	var c6, ib, pG, pH, ag, pI, pJ, ic, id, pK, pL, aV, pM, ie, pN, pO int32
	var pP, ig, ih, ii, ij, ik, il, im, in, pQ, pR, bb, io, c7, w, ip int32
	var iq, ir, N, is, it, Y, cc, c8, iu, pS, pT, ah, pU, pV, iv, iw int32
	var pW, pX, aW, pY, ix, pZ, p0, p1, iy, iz, iA, iB, iC, iD, iE, iF int32
	var bL, bM, iG, p2, p3, p4, p5, aX, p6, iH, p7, p8, p9, iI, iJ, bN int32
	var iK, qa, qb, qc, qd, av, qe, qf, c9, iL, iM, qg, qh, qi, iN, iO int32
	var qj, qk, bc, ql, qm, iP, iQ, iR, iS, qn, qo, bO, cd, iT, iU, iV int32
	var iW, bd, iX, qp, qq, qr, iY, iZ, da, db, dc, i0, dd, aw, ax, ay int32
	var i1, x, y, z, i2, e, d, f, g, h, i3, i4, j, k, l, n int32
	var i5, i6, bP, bQ, bR, az, aA, aB, i7, i8, bS, bT, ai, aj, i9, ja int32
	var bU, jb, qs, qt, qu, de, df, jc, jd, b, c, qv, je, qw, qx, dg int32
	var jf, ce, qy, jg, jh, qz, qA, qB, qC, qD, qE, ji, dh int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = js, kE, kN, kV, lf, lo, lw, lE, lN, lV, l4, mh, mq, mC, mK, mW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nb, nl, nt, nH, nP, n1, of, ol, oz, oG, oS, o0, po, pA, pM, pY
	_, _ = p6, qe
	jj = m.G0
	i = jj - 256
	m.G0 = i
	jk = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[116])))
	if di == 0 {
		goto bd
	}
	if di != l0 {
		goto be
	}
	dh = 0
u:
	m.G0 = i + 256
	return dh
bd:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dj + 1
bf:
	dk = m.G1
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[116]))) = l0
	bV = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[117]))) = bV
	cf = 0
	if bV != 0 {
		goto bg
	}
	b = cf
	c = 1
a:
	qv = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[116])))
	if je == 0 {
		goto bh
	}
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[117])))
	if b^1|base.B2i32(qx == 0) != 0 {
		ce = je
		goto bi
	}
	dg = m.G1
	Fn8873(m, dg+7451, c, dg+775)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[116])))
	if jf == 0 {
		goto f
	}
	ce = jf
bi:
	qy = m.G1
	*(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[116]))) = 0
	jg = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jg {
		goto f
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jh
	if jh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
f:
	qD = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[116])))
	if qE != 0 {
		goto bj
	}
	ji = -1
bk:
	dh = ji
	goto u
be:
	jl = m.G1
	jm = m.G6
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	m.Env.PyErr_SetString(m, jn, jl+118851)
	a = m.M
	dh = -1
	goto u
bg:
	dl = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dl {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dl + 1
bl:
	dm = m.G1
	dn = m.Env.PyImport_AddModuleRef(m, dm+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[118]))) = dn
	if dn == 0 {
		b = cf
		c = 1
		goto a
	}
	do = m.G1
	dp = m.Env.PyImport_AddModuleRef(m, do+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[119]))) = dp
	if dp == 0 {
		b = cf
		c = 1
		goto a
	}
	dq = 0
	cg = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[116])))
	jp = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[118])))
	jq = m.Env.PyObject_SetAttrString(m, jo, cg+106005, jp)
	a = m.M
	if !(dq <= jq) {
		b = dq
		c = 1
		goto a
	}
	jr = m.G7
	ch = *(*int32)(unsafe.Add(a, uint32(jr)))
	if ch&-65536 == 51314688 {
		goto bm
	}
	dr = 16
	*(*int32)(unsafe.Add(a, uint32(i+32))) = int32(uint32(ch) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+36))) = int32(uint32(ch)>>(uint(dr)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 64424509443
	ci = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ci + 7456
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ci + 61814
	ds = i + 48
	js = m.Env.PyOS_snprintf(m, ds, int32(200), ci+92658, i+dr)
	a = m.M
	dt = 1
	cj = 0
	jt = m.Env.PyErr_WarnEx(m, cj, ds, dt)
	a = m.M
	if jt < cj {
		b = cj
		c = dt
		goto a
	}
bm:
	du = 0
	ju = m.G1
	dv = m.Env.PyTuple_New(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[120]))) = dv
	if dv == 0 {
		b = du
		c = 1
		goto a
	}
	dw = 0
	dx = m.G1
	dy = m.Env.PyBytes_FromStringAndSize(m, dx+125401, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[121]))) = dy
	if dy == 0 {
		b = dw
		c = 1
		goto a
	}
	dz = 0
	dA = m.G1
	dB = m.Env.PyUnicode_FromStringAndSize(m, dA+125401, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[122]))) = dB
	if dB == 0 {
		b = dz
		c = 1
		goto a
	}
	ck = 0
	F = m.Env.PyBytes_FromStringAndSize(m, ck, int32(9211))
	a = m.M
	if F == ck {
		b = ck
		c = 1
		goto a
	}
	be = F + 16
	dC = 0
	dD = dC
	cl = dC
bn:
	jv = m.G1
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(jv+442272+cl))))
	aY = dD
	bW = jw | 65280
	aC = cl + 1
bo:
	if bW&1 == 0 {
		goto bp
	}
	jx = m.G1
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(jx+442272+aC))))
	*(*uint8)(unsafe.Add(a, uint32(be+aY))) = uint8(jy)
	dE = 1
	bY = aY + dE
	bZ = aC + dE
bq:
	if 9211 <= uint32(bY) {
		goto br
	}
	if bW&512 == 0 {
		dD = bY
		cl = bZ
		goto bn
	}
	aY = bY
	bW = int32(uint32(bW) >> 1)
	aC = bZ
	goto bo
br:
	if bZ != 6618 {
		goto bs
	}
	cq = 0
	cr = cq
	b0 = cq
	cs = cq
bt:
	jC = m.G1
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(jC+440848+b0))))
	dI = jD & 2047
	dJ = 0
	b1 = m.Env.PyUnicode_DecodeUTF8(m, be+cr, dI, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = b1
	if b1 == dJ {
		b2 = b1
		goto v
	}
	if uint32(cs) < 57 {
		b2 = b1
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, i+48)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(i)+48))
	b2 = jE
v:
	if b2 != 0 {
		goto bu
	}
	dK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dK {
		goto w
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dL
	if dL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	b = 0
	c = 1
	goto a
bp:
	dF = aC + 2
	jz = m.G1
	dG = jz + 442272 + aC
	dH = int32(*(*int8)(unsafe.Add(a, uint32(dG))))
	cm = dH & 255
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(dG+1))))
	if dH <= -1 {
		goto bv
	}
	cn = dF
	bX = bf
	co = cm
x:
	cp = bX + 3
	if cp == 0 {
		goto bw
	}
	base.MemoryCopy(m, be+aY, be+(aY-(co+bX))+-3, cp)
bw:
	bY = cp + aY
	bZ = cn
	goto bq
bv:
	if !(base.I32_extend8_s(bf) < 0) {
		cn = dF
		bX = bf & 31
		co = bf<<2&384 + cm
		goto x
	}
	jA = m.G1
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(jA+442272+aC+2))))
	cn = aC + 3
	bX = jB
	co = bf<<7&16256 + cm
	goto x
bs:
	qs = m.G1
	qt = m.G6
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	m.Env.PyErr_SetString(m, qu, qs+90949)
	a = m.M
	de = 0
	df = 1
	jc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jc {
		b = de
		c = df
		goto a
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jd
	if jd != 0 {
		b = de
		c = df
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	b = de
	c = df
	goto a
bx:
	ct = dM
	b3 = -112
by:
	dO = m.G1
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(dO+442160+b3+112))))
	dP = jG & 1023
	dQ = m.Env.PyBytes_FromStringAndSize(m, be+ct, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO+978756+b3+1812))) = dQ
	if dQ != 0 {
		goto bz
	}
	cu = 0
	cv = 1
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		b = cu
		c = cv
		goto a
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dS
	if dS != 0 {
		b = cu
		c = cv
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	b = cu
	c = cv
	goto a
bu:
	jF = m.G1
	*(*int32)(unsafe.Add(a, uint32(jF+978756+b0+392))) = b2
	dM = cr + dI
	dN = cs + 1
	if dN != 327 {
		cr = dM
		b0 = b0 + 4
		cs = dN
		goto bt
	}
	goto bx
bA:
	dU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dU {
		goto y
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dV
	if dV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	cw = 392
bB:
	cx = 1
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH+978756+cw)))
	jJ = m.Env.PyObject_Hash(m, jI)
	a = m.M
	if jJ == -1 {
		goto bC
	}
	dW = cw + 4
	if dW != 1812 {
		cw = dW
		goto bB
	}
	aZ = 0
	jK = m.G1
	dX = m.Env.PyLong_FromLong(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[123]))) = dX
	if dX == aZ {
		b = aZ
		c = cx
		goto a
	}
	jL = m.G1
	dY = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[124]))) = dY
	if dY == 0 {
		b = aZ
		c = cx
		goto a
	}
	cy = 1
	jM = m.G1
	dZ = m.Env.PyLong_FromLong(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[125]))) = dZ
	if dZ == 0 {
		b = aZ
		c = cy
		goto a
	}
	jN = m.G1
	d0 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[126]))) = d0
	if d0 == 0 {
		b = aZ
		c = cy
		goto a
	}
	jO = m.Env.PyErr_Occurred(m)
	a = m.M
	if jO != 0 {
		goto d
	}
	jP = m.G8
	*(*int32)(unsafe.Add(a, uint32(i))) = jP
	d1 = 1
	bg = m.Env.PyTuple_Pack(m, d1, i)
	a = m.M
	if bg == 0 {
		goto bD
	}
	d2 = m.G1
	d3 = Fn8849(m, 0, d2+816032, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[127]))) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d4 {
		d6 = d3
		goto bE
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = d5
	if d5 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bF:
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[127])))
	d6 = jR
bE:
	if d6 != 0 {
		goto bG
	}
bD:
	jS = m.Env.PyErr_Occurred(m)
	a = m.M
	if jS != 0 {
		bU = d1
		goto j
	}
bG:
	jT = m.Env.PyErr_Occurred(m)
	a = m.M
	if jT != 0 {
		goto d
	}
	cz = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[127])))
	d7 = Fn8849(m, jU, cz+816120, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[128]))) = d7
	if d7 != 0 {
		goto bH
	}
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV != 0 {
		goto d
	}
bH:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[129])))
	if jX == 0 {
		goto bI
	}
	cA = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[116])))
	jZ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[130])))
	j0 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[131])))
	j1 = m.Env.PyObject_SetAttr(m, jY, jZ, j0)
	a = m.M
	if j1 < 0 {
		goto d
	}
bI:
	cB = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cB == 0 {
		goto d
	}
	j2 = m.G1
	j3 = m.Env.PyDict_GetItemString(m, cB, j2+7456)
	a = m.M
	if j3 != 0 {
		goto bJ
	}
	d8 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[116])))
	j5 = m.Env.PyDict_SetItemString(m, cB, d8+7456, j4)
	a = m.M
	if j5 < 0 {
		goto d
	}
bJ:
	j6 = Fn8850(m)
	a = m.M
	if j6 < 0 {
		goto d
	}
	j7 = Fn8851(m)
	a = m.M
	if j7 < 0 {
		goto d
	}
	j8 = Fn8852(m)
	a = m.M
	if j8 < 0 {
		goto d
	}
	j9 = Fn8853(m)
	a = m.M
	if j9 < 0 {
		goto d
	}
	ka = Fn8854(m)
	a = m.M
	if ka < 0 {
		goto d
	}
	kb = Fn8855(m)
	a = m.M
	if kb < 0 {
		goto d
	}
	kc = Fn8856(m)
	a = m.M
	if kc < 0 {
		goto d
	}
	kd = Fn8857(m)
	a = m.M
	if kd < 0 {
		goto d
	}
	ke = Fn8858(m)
	a = m.M
	if ke < 0 {
		goto d
	}
	kf = Fn8859(m)
	a = m.M
	if kf < 0 {
		goto d
	}
	kg = Fn8860(m)
	a = m.M
	if kg < 0 {
		goto d
	}
	kh = Fn8861(m)
	a = m.M
	if kh < 0 {
		goto d
	}
	d9 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[133])))
	a0 = Fn8862(m, kj, i+48, 1)
	a = m.M
	if a0 != 0 {
		goto bK
	}
	b = 1
	c = 23
	goto a
bz:
	dT = b3 + 4
	if dT != 0 {
		ct = ct + dP
		b3 = dT
		goto by
	}
	goto bA
d:
	jb = 1
	b = jb
	c = jb
	goto a
j:
	b = 1
	c = bU
	goto a
h:
	i9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < i9 {
		bU = ai
		goto j
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ja
	if ja != 0 {
		bU = ai
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	bU = ai
	goto j
k:
	if bT == 0 {
		bU = bS
		goto j
	}
	ai = bS
	aj = bT
	goto h
i:
	i7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i7 {
		bS = az
		bT = aB
		goto k
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i8
	if i8 != 0 {
		bS = az
		bT = aB
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	bS = az
	bT = aB
	goto k
l:
	if bQ == 0 {
		bS = bP
		bT = bR
		goto k
	}
	az = bP
	aA = bQ
	aB = bR
	goto i
c:
	i5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i5 {
		bP = j
		bQ = l
		bR = n
		goto l
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i6
	if i6 != 0 {
		bP = j
		bQ = l
		bR = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bP = j
	bQ = l
	bR = n
	goto l
b:
	i3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i3 {
		goto z
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i4
	if i4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if f == 0 {
		bP = e
		bQ = g
		bR = h
		goto l
	}
	j = e
	k = f
	l = g
	n = h
	goto c
e:
	i2 = 0
	e = x
	d = y
	f = z
	g = i2
	h = i2
	goto b
g:
	i1 = 0
	e = aw
	d = ax
	f = i1
	g = ay
	h = i1
	goto b
n:
	e = cR
	d = B
	f = O
	g = o
	h = dd
	goto b
o:
	i0 = 0
	e = da
	d = db
	f = i0
	g = i0
	h = dc
	goto b
bC:
	b = 0
	c = cx
	goto a
bK:
	ea = 0
	kk = Fn8863(m, a0)
	a = m.M
	if !(ea <= kk) {
		x = 23
		y = a0
		z = ea
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eb {
		goto A
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ec
	if ec != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
A:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		b = 1
		c = 26
		goto a
	}
	ed = 0
	bh = 26
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[134])))
	kn = m.G30
	ko = m.Env.PyDict_SetItem(m, A, km, kn)
	a = m.M
	if ko < ed {
		x = bh
		y = A
		z = ed
		goto e
	}
	ee = 0
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[135])))
	kr = m.G5
	ks = m.Env.PyDict_SetItem(m, A, kq, kr)
	a = m.M
	if ks < ee {
		x = bh
		y = A
		z = ee
		goto e
	}
	ef = 0
	eg = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[136])))
	ku = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[124])))
	kv = m.Env.PyDict_SetItem(m, A, kt, ku)
	a = m.M
	if kv < ef {
		x = bh
		y = A
		z = ef
		goto e
	}
	eh = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[137])))
	ky = m.G5
	kz = m.Env.PyDict_SetItem(m, A, kx, ky)
	a = m.M
	if kz < eh {
		x = bh
		y = A
		z = eh
		goto e
	}
	b4 = 0
	bi = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[138])))
	kB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[139])))
	kC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[117])))
	kD = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[140])))
	Z = Fn8864(m, bi+815648, b4, kA, b4, kB, kC, kD)
	a = m.M
	if Z == b4 {
		aw = bh
		ax = A
		ay = b4
		goto g
	}
	kE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	kF = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = cC
	ei = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ei {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ei + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(Z)+68)) = A
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bj + 1
	if bj == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	ej = 0
	ek = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[117])))
	kH = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[138])))
	kI = m.Env.PyDict_SetItem(m, kG, kH, Z)
	a = m.M
	if !(ej <= kI) {
		j = 26
		k = Z
		l = ej
		n = 0
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < el {
		goto B
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = em
	if em != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	cD = 0
	bk = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[142])))
	kK = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[139])))
	kL = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[117])))
	kM = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[143])))
	aD = Fn8864(m, bk+815664, cD, kJ, cD, kK, kL, kM)
	a = m.M
	if aD == 0 {
		b = 1
		c = 51
		goto a
	}
	kN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	en = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[117])))
	kP = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[142])))
	kQ = m.Env.PyDict_SetItem(m, kO, kP, aD)
	a = m.M
	if !(0 <= kQ) {
		j = 51
		k = aD
		l = cD
		n = 0
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eo {
		goto C
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ep
	if ep != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
C:
	cE = 0
	bl = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[144])))
	kS = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[139])))
	kT = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[117])))
	kU = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[145])))
	aE = Fn8864(m, bl+815680, cE, kR, cE, kS, kT, kU)
	a = m.M
	if aE == 0 {
		b = 1
		c = 67
		goto a
	}
	kV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	eq = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[117])))
	kX = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[144])))
	kY = m.Env.PyDict_SetItem(m, kW, kX, aE)
	a = m.M
	if !(0 <= kY) {
		j = 67
		k = aE
		l = cE
		n = 0
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < er {
		goto D
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = es
	if es != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
D:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		b = 1
		c = 117
		goto a
	}
	et = 0
	b5 = 117
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[146])))
	k1 = m.G30
	k2 = m.Env.PyDict_SetItem(m, H, k0, k1)
	a = m.M
	if !(et <= k2) {
		j = b5
		k = H
		l = et
		n = 0
		goto c
	}
	eu = 0
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[147])))
	k5 = m.G5
	k6 = m.Env.PyDict_SetItem(m, H, k4, k5)
	a = m.M
	if !(eu <= k6) {
		j = b5
		k = H
		l = eu
		n = 0
		goto c
	}
	ev = 0
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[148])))
	k9 = m.G30
	la = m.Env.PyDict_SetItem(m, H, k8, k9)
	a = m.M
	if !(ev <= la) {
		j = b5
		k = H
		l = ev
		n = 0
		goto c
	}
	cF = 0
	bm = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[149])))
	lc = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[139])))
	ld = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[117])))
	le = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[150])))
	aa = Fn8864(m, bm+815696, cF, lb, cF, lc, ld, le)
	a = m.M
	if aa == 0 {
		j = b5
		k = H
		l = cF
		n = 0
		goto c
	}
	lf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	lg = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = cG
	ew = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ew {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ew + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(aa)+68)) = H
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bn + 1
	if bn == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	ex = 0
	ey = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[117])))
	li = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[149])))
	lj = m.Env.PyDict_SetItem(m, lh, li, aa)
	a = m.M
	if !(ex <= lj) {
		x = 117
		y = aa
		z = ex
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ez {
		goto E
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eA
	if eA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	cH = 0
	bo = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[152])))
	ll = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[139])))
	lm = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[117])))
	ln = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[153])))
	aF = Fn8864(m, bo+815712, cH, lk, cH, ll, lm, ln)
	a = m.M
	if aF == 0 {
		b = 1
		c = 229
		goto a
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	eB = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[117])))
	lq = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[152])))
	lr = m.Env.PyDict_SetItem(m, lp, lq, aF)
	a = m.M
	if !(0 <= lr) {
		x = 229
		y = aF
		z = cH
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eC {
		goto F
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eD
	if eD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	cI = 0
	bp = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[154])))
	lt = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[139])))
	lu = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[117])))
	lv = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[155])))
	aG = Fn8864(m, bp+815728, cI, ls, cI, lt, lu, lv)
	a = m.M
	if aG == 0 {
		b = 1
		c = 246
		goto a
	}
	lw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	eE = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[117])))
	ly = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[154])))
	lz = m.Env.PyDict_SetItem(m, lx, ly, aG)
	a = m.M
	if !(0 <= lz) {
		x = 246
		y = aG
		z = cI
		goto e
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eF {
		goto G
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eG
	if eG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	bq = m.G1
	eH = 0
	lA = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[156])))
	lB = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[139])))
	lC = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[117])))
	lD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[157])))
	ak = Fn8864(m, bq+815744, eH, lA, eH, lB, lC, lD)
	a = m.M
	if ak == 0 {
		b = 1
		c = 281
		goto a
	}
	lE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	lF = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(ak)+64)) = cJ
	eI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eI {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eI + 1
bN:
	eJ = 0
	eK = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[117])))
	lH = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[156])))
	lI = m.Env.PyDict_SetItem(m, lG, lH, ak)
	a = m.M
	if !(eJ <= lI) {
		x = 281
		y = ak
		z = eJ
		goto e
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto H
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
H:
	cK = 0
	br = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[159])))
	lK = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[139])))
	lL = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[117])))
	lM = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[160])))
	aH = Fn8864(m, br+815760, cK, lJ, cK, lK, lL, lM)
	a = m.M
	if aH == 0 {
		b = 1
		c = 304
		goto a
	}
	lN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	eN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[117])))
	lP = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[159])))
	lQ = m.Env.PyDict_SetItem(m, lO, lP, aH)
	a = m.M
	if !(0 <= lQ) {
		x = 304
		y = aH
		z = cK
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eO {
		goto I
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eP
	if eP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
I:
	cL = 0
	bs = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[161])))
	lS = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[139])))
	lT = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[117])))
	lU = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[162])))
	aI = Fn8864(m, bs+815776, cL, lR, cL, lS, lT, lU)
	a = m.M
	if aI == 0 {
		b = 1
		c = 316
		goto a
	}
	lV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	eQ = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[117])))
	lX = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[161])))
	lY = m.Env.PyDict_SetItem(m, lW, lX, aI)
	a = m.M
	if !(0 <= lY) {
		x = 316
		y = aI
		z = cL
		goto e
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eR {
		goto J
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eS
	if eS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
J:
	bt = m.G1
	eT = 0
	lZ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[163])))
	l1 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[139])))
	l2 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[117])))
	l3 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[164])))
	al = Fn8864(m, bt+815792, eT, lZ, eT, l1, l2, l3)
	a = m.M
	if al == 0 {
		b = 1
		c = 330
		goto a
	}
	l4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	l5 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(al)+64)) = cM
	eU = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eU {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = eU + 1
bO:
	eV = 0
	eW = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[117])))
	l7 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[163])))
	l8 = m.Env.PyDict_SetItem(m, l6, l7, al)
	a = m.M
	if !(eV <= l8) {
		x = 330
		y = al
		z = eV
		goto e
	}
	eX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eX {
		goto K
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eY
	if eY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
K:
	eZ = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[117])))
	ma = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[166])))
	mb = m.G5
	mc = m.Env.PyDict_SetItem(m, l9, ma, mb)
	a = m.M
	if !(0 <= mc) {
		b = 1
		c = 354
		goto a
	}
	bu = m.G1
	e0 = 0
	md = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[167])))
	me = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[139])))
	mf = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[117])))
	mg = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[168])))
	am = Fn8864(m, bu+815808, e0, md, e0, me, mf, mg)
	a = m.M
	if am == 0 {
		b = 1
		c = 355
		goto a
	}
	mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	mi = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = cN
	e1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < e1 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = e1 + 1
bP:
	e2 = 0
	e3 = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[117])))
	mk = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[167])))
	ml = m.Env.PyDict_SetItem(m, mj, mk, am)
	a = m.M
	if !(e2 <= ml) {
		x = 355
		y = am
		z = e2
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e4 {
		goto L
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e5
	if e5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
L:
	cO = 0
	bv = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[170])))
	mn = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[139])))
	mo = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[117])))
	mp = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[171])))
	aJ = Fn8864(m, bv+815824, cO, mm, cO, mn, mo, mp)
	a = m.M
	if aJ == 0 {
		b = 1
		c = 374
		goto a
	}
	mq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	e6 = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[117])))
	ms = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[170])))
	mt = m.Env.PyDict_SetItem(m, mr, ms, aJ)
	a = m.M
	if !(0 <= mt) {
		x = 374
		y = aJ
		z = cO
		goto e
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e7 {
		goto M
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e8
	if e8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
M:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		b = 1
		c = 385
		goto a
	}
	e9 = 0
	fa = 385
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[172])))
	mw = m.G30
	mx = m.Env.PyDict_SetItem(m, ab, mv, mw)
	a = m.M
	if mx < e9 {
		x = fa
		y = ab
		z = e9
		goto e
	}
	b6 = 0
	bw = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[173])))
	mz = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[139])))
	mA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[117])))
	mB = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[174])))
	an = Fn8864(m, bw+815840, b6, my, b6, mz, mA, mB)
	a = m.M
	if an == b6 {
		aw = fa
		ax = ab
		ay = b6
		goto g
	}
	mC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = ab
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bx {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bx + 1
	if bx == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bx
	if bx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	fb = 0
	fc = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[117])))
	mE = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[173])))
	mF = m.Env.PyDict_SetItem(m, mD, mE, an)
	a = m.M
	if !(fb <= mF) {
		j = 385
		k = an
		l = fb
		n = 0
		goto c
	}
	fd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fd {
		goto N
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fe
	if fe != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	cP = 0
	by = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[175])))
	mH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[139])))
	mI = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[117])))
	mJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[176])))
	aK = Fn8864(m, by+815856, cP, mG, cP, mH, mI, mJ)
	a = m.M
	if aK == 0 {
		b = 1
		c = 422
		goto a
	}
	mK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	ff = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[117])))
	mM = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[175])))
	mN = m.Env.PyDict_SetItem(m, mL, mM, aK)
	a = m.M
	if !(0 <= mN) {
		j = 422
		k = aK
		l = cP
		n = 0
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fg {
		goto O
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fh
	if fh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		b = 1
		c = 436
		goto a
	}
	fi = 0
	fj = 436
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[177])))
	mQ = m.G30
	mR = m.Env.PyDict_SetItem(m, ac, mP, mQ)
	a = m.M
	if !(fi <= mR) {
		j = fj
		k = ac
		l = fi
		n = 0
		goto c
	}
	cQ = 0
	bz = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[178])))
	mT = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[139])))
	mU = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[117])))
	mV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[179])))
	ao = Fn8864(m, bz+815872, cQ, mS, cQ, mT, mU, mV)
	a = m.M
	if ao == 0 {
		j = fj
		k = ac
		l = cQ
		n = 0
		goto c
	}
	mW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+68)) = ac
	bA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bA {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bA + 1
	if bA == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	b7 = 0
	fk = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[117])))
	mY = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[178])))
	mZ = m.Env.PyDict_SetItem(m, mX, mY, ao)
	a = m.M
	if !(b7 <= mZ) {
		aw = 436
		ax = ao
		ay = b7
		goto g
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fl {
		goto P
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fm
	if fm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
P:
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[180])))
	B = Fn8865(m, m1)
	a = m.M
	if B == 0 {
		b = 1
		c = 518
		goto a
	}
	cR = 518
	O = Fn8866(m, B)
	a = m.M
	if O == 0 {
		aw = cR
		ax = B
		ay = b7
		goto g
	}
	cS = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[181])))
	m2 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[139])))
	m3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[182])))
	o = Fn8867(m, O, B, fn, fn, m2, m3)
	a = m.M
	if o == 0 {
		e = cR
		d = B
		f = O
		g = b7
		h = 0
		goto b
	}
	m4 = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[180])))
	if B == fo {
		goto bQ
	}
	fp = 0
	m5 = m.G1
	m6 = m.Env.PyDict_SetItemString(m, o, m5+106098, fo)
	a = m.M
	if m6 < fp {
		dd = fp
		goto n
	}
bQ:
	cT = 0
	bB = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[183])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[139])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[117])))
	na = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[184])))
	ap = Fn8864(m, bB+815888, cT, m7, cT, m8, m9, na)
	a = m.M
	if ap == 0 {
		e = 538
		d = B
		f = O
		g = o
		h = cT
		goto b
	}
	nb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nd = m.G9
	ne = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[185])))
	if nc != nd {
		goto bR
	}
	nf = m.Env.PyDict_SetItem(m, o, fq, ap)
	a = m.M
	fr = nf
bS:
	if 0 <= fr {
		goto bT
	}
	e = 538
	d = B
	f = O
	g = o
	h = ap
	goto b
bR:
	ng = m.Env.PyObject_SetItem(m, o, fq, ap)
	a = m.M
	fr = ng
	goto bS
bT:
	fs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fs {
		goto Q
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ft
	if ft != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Q:
	cU = 0
	bC = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[186])))
	ni = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[139])))
	nj = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[117])))
	nk = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[187])))
	aq = Fn8864(m, bC+815904, cU, nh, cU, ni, nj, nk)
	a = m.M
	if aq == 0 {
		e = 544
		d = B
		f = O
		g = o
		h = cU
		goto b
	}
	nl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nn = m.G9
	no = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[188])))
	if nm != nn {
		goto bU
	}
	np = m.Env.PyDict_SetItem(m, o, fu, aq)
	a = m.M
	fv = np
bV:
	if 0 <= fv {
		goto bW
	}
	e = 544
	d = B
	f = O
	g = o
	h = aq
	goto b
bU:
	nq = m.Env.PyObject_SetItem(m, o, fu, aq)
	a = m.M
	fv = nq
	goto bV
bW:
	fw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fw {
		goto R
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fx
	if fx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[181])))
	aL = Fn8868(m, O, ns, B, o)
	a = m.M
	if aL == 0 {
		dd = 0
		goto n
	}
	nt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	fy = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[117])))
	nv = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[181])))
	nw = m.Env.PyDict_SetItem(m, nu, nv, aL)
	a = m.M
	if nw < 0 {
		dd = aL
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fz {
		goto S
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fA
	if fA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
S:
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fB {
		goto T
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fC
	if fC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	fD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fD {
		goto U
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fE
	if fE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	fF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fF {
		goto V
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fG
	if fG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[181])))
	a1 = Fn8869(m, ny)
	a = m.M
	if a1 == 0 {
		b = 1
		c = 555
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = a1
	fH = 555
	cV = 0
	p = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if p == cV {
		da = fH
		db = a1
		dc = cV
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fI {
		goto W
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fJ
	if fJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
W:
	fK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fK {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fK + 1
bX:
	C = Fn8865(m, p)
	a = m.M
	if C == 0 {
		e = fH
		d = p
		f = p
		g = 0
		h = cV
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fL {
		goto X
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fM
	if fM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	P = Fn8866(m, C)
	a = m.M
	if P == 0 {
		j = 555
		k = p
		l = C
		n = 0
		goto c
	}
	b8 = 555
	cW = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[189])))
	nz = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[139])))
	nA = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[190])))
	G = Fn8867(m, P, C, fN, fN, nz, nA)
	a = m.M
	if G == 0 {
		e = b8
		d = P
		f = p
		g = C
		h = 0
		goto b
	}
	if C == p {
		goto bY
	}
	nB = m.G1
	nC = m.Env.PyDict_SetItemString(m, G, nB+106098, p)
	a = m.M
	if nC < 0 {
		e = b8
		d = P
		f = p
		g = C
		h = G
		goto b
	}
bY:
	fO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fO {
		goto Y
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fP
	if fP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	bD = m.G1
	fQ = 0
	nD = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[191])))
	nE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[139])))
	nF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[117])))
	nG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[192])))
	ar = Fn8864(m, bD+815920, fQ, nD, fQ, nE, nF, nG)
	a = m.M
	if ar == 0 {
		e = 591
		d = P
		f = 0
		g = C
		h = G
		goto b
	}
	nH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	nI = *(*int32)(unsafe.Add(a, uint32(G)+4))
	nJ = m.G9
	nK = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[188])))
	if nI != nJ {
		goto bZ
	}
	nL = m.Env.PyDict_SetItem(m, G, fR, ar)
	a = m.M
	fS = nL
b0:
	if 0 <= fS {
		goto b1
	}
	e = 591
	d = P
	f = ar
	g = C
	h = G
	goto b
bZ:
	nM = m.Env.PyObject_SetItem(m, G, fR, ar)
	a = m.M
	fS = nM
	goto b0
b1:
	fT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fT {
		goto Z
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fU
	if fU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Z:
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[189])))
	aM = Fn8868(m, P, nO, C, G)
	a = m.M
	if aM == 0 {
		e = b8
		d = P
		f = 0
		g = C
		h = G
		goto b
	}
	nP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	fV = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[117])))
	nR = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[189])))
	nS = m.Env.PyDict_SetItem(m, nQ, nR, aM)
	a = m.M
	if nS < 0 {
		e = b8
		d = P
		f = aM
		g = C
		h = G
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fW {
		goto aa
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fX
	if fX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aa:
	fY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fY {
		goto ab
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fZ
	if fZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	f0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f0 {
		goto ac
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f1
	if f1 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ac:
	f2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f2 {
		goto ad
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f3
	if f3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[193])))
	a2 = Fn8869(m, nU)
	a = m.M
	if a2 == 0 {
		b = 1
		c = 613
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = a2
	q = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if q == 0 {
		az = 613
		aA = a2
		aB = 0
		goto i
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f4 {
		goto ae
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f5
	if f5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ae:
	f6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f6 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = f6 + 1
b2:
	b9 = 613
	I = Fn8865(m, q)
	a = m.M
	if I == 0 {
		f7 = 0
		e = b9
		d = q
		f = f7
		g = q
		h = f7
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f8 {
		goto af
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f9
	if f9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	U = Fn8866(m, I)
	a = m.M
	if U == 0 {
		da = b9
		db = q
		dc = I
		goto o
	}
	cX = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[194])))
	nV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[139])))
	nW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[195])))
	ad = Fn8867(m, U, I, ga, ga, nV, nW)
	a = m.M
	if ad == 0 {
		e = b9
		d = q
		f = 0
		g = U
		h = I
		goto b
	}
	if I == q {
		goto b3
	}
	nX = m.G1
	nY = m.Env.PyDict_SetItemString(m, ad, nX+106098, q)
	a = m.M
	if nY < 0 {
		e = b9
		d = q
		f = ad
		g = U
		h = I
		goto b
	}
b3:
	gb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gb {
		goto ag
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gc
	if gc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[194])))
	aN = Fn8868(m, U, n0, I, ad)
	a = m.M
	if aN == 0 {
		j = 613
		k = ad
		l = U
		n = I
		goto c
	}
	n1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	gd = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[117])))
	n3 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[194])))
	n4 = m.Env.PyDict_SetItem(m, n2, n3, aN)
	a = m.M
	if !(0 <= n4) {
		e = 613
		d = aN
		f = ad
		g = U
		h = I
		goto b
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ge {
		goto ah
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gf
	if gf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ah:
	gg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gg {
		goto ai
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gh
	if gh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ai:
	gi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gi {
		goto aj
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gj
	if gj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	gk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gk {
		goto ak
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gl
	if gl != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[194])))
	a3 = Fn8869(m, n6)
	a = m.M
	if a3 == 0 {
		b = 1
		c = 616
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = a3
	r = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if r == 0 {
		ai = 616
		aj = a3
		goto h
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gm {
		goto al
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gn
	if gn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
al:
	gp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gp {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gp + 1
b4:
	D = Fn8865(m, r)
	a = m.M
	if D == 0 {
		az = 616
		aA = r
		aB = r
		goto i
	}
	gq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gq {
		goto am
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gr
	if gr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	gs = 616
	Q = Fn8866(m, D)
	a = m.M
	if Q == 0 {
		j = gs
		k = D
		l = r
		n = 0
		goto c
	}
	cY = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[196])))
	n7 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[139])))
	n8 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[197])))
	R = Fn8867(m, Q, D, gt, gt, n7, n8)
	a = m.M
	if R == 0 {
		j = gs
		k = D
		l = r
		n = Q
		goto c
	}
	if D == r {
		goto b5
	}
	n9 = m.G1
	oa = m.Env.PyDict_SetItemString(m, R, n9+106098, r)
	a = m.M
	if !(0 <= oa) {
		e = 616
		d = R
		f = D
		g = r
		h = Q
		goto b
	}
b5:
	gu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gu {
		goto an
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gv
	if gv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	gw = 618
	cZ = 0
	bE = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[198])))
	oc = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[139])))
	od = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[117])))
	oe = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[199])))
	aO = Fn8864(m, bE+815936, 1, ob, cZ, oc, od, oe)
	a = m.M
	if aO == cZ {
		e = gw
		d = R
		f = D
		g = cZ
		h = Q
		goto b
	}
	of = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[200])))
	oi = Fn8870(m, R, oh, aO)
	a = m.M
	if !(0 <= oi) {
		e = gw
		d = R
		f = D
		g = aO
		h = Q
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gx {
		goto ao
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gy
	if gy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ao:
	gz = 616
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[196])))
	aP = Fn8868(m, Q, ok, D, R)
	a = m.M
	if aP == 0 {
		e = gz
		d = R
		f = D
		g = 0
		h = Q
		goto b
	}
	ol = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	gA = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[117])))
	on = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[196])))
	oo = m.Env.PyDict_SetItem(m, om, on, aP)
	a = m.M
	if oo < 0 {
		e = gz
		d = R
		f = D
		g = aP
		h = Q
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gB {
		goto ap
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gC
	if gC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ap:
	gD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gD {
		goto aq
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gE
	if gE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	gF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gF {
		goto ar
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gG
	if gG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ar:
	gH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gH {
		goto as
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gI
	if gI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[194])))
	a4 = Fn8869(m, oq)
	a = m.M
	if a4 == 0 {
		b = 1
		c = 621
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = a4
	gJ = 621
	gK = 0
	s = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if s == 0 {
		j = gJ
		k = a4
		l = gK
		n = 0
		goto c
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gL {
		goto at
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gM
	if gM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
at:
	gN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gN {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = gN + 1
b6:
	E = Fn8865(m, s)
	a = m.M
	if E == 0 {
		j = gJ
		k = s
		l = gK
		n = s
		goto c
	}
	gO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gO {
		goto au
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gP
	if gP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	bF = 621
	S = Fn8866(m, E)
	a = m.M
	if S == 0 {
		da = bF
		db = E
		dc = s
		goto o
	}
	c0 = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[201])))
	or = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[139])))
	os = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[202])))
	T = Fn8867(m, S, E, gQ, gQ, or, os)
	a = m.M
	if T == 0 {
		e = bF
		d = E
		f = S
		g = 0
		h = s
		goto b
	}
	if E == s {
		goto b7
	}
	ot = m.G1
	ou = m.Env.PyDict_SetItemString(m, T, ot+106098, s)
	a = m.M
	if ou < 0 {
		e = bF
		d = E
		f = S
		g = T
		h = s
		goto b
	}
b7:
	gR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gR {
		goto av
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gS
	if gS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	gT = 0
	bG = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[203])))
	ow = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[139])))
	ox = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[117])))
	oy = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[204])))
	as = Fn8864(m, bG+815952, 1, ov, gT, ow, ox, oy)
	a = m.M
	if as == 0 {
		e = 623
		d = E
		f = S
		g = T
		h = gT
		goto b
	}
	oz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	oA = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = c1
	gU = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gU {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = gU + 1
b8:
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[200])))
	oD = Fn8870(m, T, oC, as)
	a = m.M
	if !(0 <= oD) {
		e = 623
		d = E
		f = S
		g = T
		h = as
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gV {
		goto aw
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gW
	if gW != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aw:
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[201])))
	aQ = Fn8868(m, S, oF, E, T)
	a = m.M
	if aQ == 0 {
		e = bF
		d = E
		f = S
		g = T
		h = 0
		goto b
	}
	oG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	gX = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[117])))
	oI = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[201])))
	oJ = m.Env.PyDict_SetItem(m, oH, oI, aQ)
	a = m.M
	if oJ < 0 {
		e = bF
		d = E
		f = S
		g = T
		h = aQ
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gY {
		goto ax
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gZ
	if gZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ax:
	g0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g0 {
		goto ay
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g1
	if g1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ay:
	g2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g2 {
		goto az
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g3
	if g3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
az:
	g4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g4 {
		goto aA
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g5
	if g5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aA:
	a5 = 1
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[206])))
	a6 = Fn8869(m, oL)
	a = m.M
	if a6 == 0 {
		b = a5
		c = 627
		goto a
	}
	ca = 0
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[207])))
	g6 = m.Env.PyObject_HasAttrWithError(m, a6, oN)
	a = m.M
	if g6 == -1 {
		x = 627
		y = a6
		z = ca
		goto e
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < g7 {
		goto aB
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = g8
	if g8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aB:
	if g6 != 0 {
		goto m
	}
	c2 = 0
	bH = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[208])))
	oP = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[139])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[117])))
	oR = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[209])))
	aR = Fn8864(m, bH+815968, c2, oO, c2, oP, oQ, oR)
	a = m.M
	if aR != 0 {
		goto b9
	}
	b = a5
	c = 631
	goto a
m:
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[210])))
	a8 = Fn8869(m, ph)
	a = m.M
	if a8 != 0 {
		goto ca
	}
	b = a5
	c = 640
	goto a
b9:
	oS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	g9 = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[117])))
	oU = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[208])))
	oV = m.Env.PyDict_SetItem(m, oT, oU, aR)
	a = m.M
	if !(0 <= oV) {
		aw = 631
		ax = aR
		ay = c2
		goto g
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ha {
		goto aC
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hb
	if hb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aC:
	c3 = 0
	bI = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[211])))
	oX = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[139])))
	oY = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[117])))
	oZ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[212])))
	aS = Fn8864(m, bI+815984, c3, oW, c3, oX, oY, oZ)
	a = m.M
	if aS == 0 {
		b = a5
		c = 635
		goto a
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	hc = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[117])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[211])))
	o3 = m.Env.PyDict_SetItem(m, o1, o2, aS)
	a = m.M
	if !(0 <= o3) {
		aw = 635
		ax = aS
		ay = c3
		goto g
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hd {
		goto aD
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = he
	if he != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aD:
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[208])))
	a7 = Fn8869(m, o5)
	a = m.M
	if a7 == 0 {
		b = a5
		c = 638
		goto a
	}
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[211])))
	bJ = Fn8869(m, o7)
	a = m.M
	if bJ == 0 {
		az = 638
		aA = a7
		aB = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = bJ
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = hf
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = a7
	at = Fn8871(m, o9, i+52, -2147483646, hf)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hg {
		goto aE
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hh
	if hh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aE:
	hi = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hi {
		goto aF
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hj
	if hj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aF:
	if at == 0 {
		b = a5
		c = 638
		goto a
	}
	hk = 638
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[206])))
	au = Fn8869(m, pb)
	a = m.M
	if au == 0 {
		x = hk
		y = at
		z = 0
		goto e
	}
	pc = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[207])))
	pd = *(*int32)(unsafe.Add(a, uint32(au)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(pd)+76))
	if hm == 0 {
		goto cb
	}
	pe = m.T0[hm].(func(*base.Module, int32, int32, int32) int32)(m, au, hl, at)
	a = m.M
	hn = pe
cc:
	ho = 0
	if ho <= hn {
		goto cd
	}
	e = hk
	d = at
	f = 0
	g = ho
	h = au
	goto b
cb:
	pf = m.Env.PyObject_SetAttr(m, au, hl, at)
	a = m.M
	hn = pf
	goto cc
cd:
	hp = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hp {
		goto aG
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hq
	if hq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aG:
	hr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hr {
		goto m
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hs
	if hs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto m
ca:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = a8
	t = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if t == 0 {
		ai = 640
		aj = a8
		goto h
	}
	ht = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ht {
		goto aH
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hu
	if hu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aH:
	hv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hv {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hv + 1
ce:
	cb = 640
	J = Fn8865(m, t)
	a = m.M
	if J == 0 {
		e = cb
		d = t
		f = ca
		g = 0
		h = t
		goto b
	}
	hw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hw {
		goto aI
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hx
	if hx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aI:
	V = Fn8866(m, J)
	a = m.M
	if V == 0 {
		e = cb
		d = t
		f = ca
		g = J
		h = 0
		goto b
	}
	c4 = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[214])))
	pi = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[139])))
	pj = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[215])))
	ae = Fn8867(m, V, J, hy, hy, pi, pj)
	a = m.M
	if ae == 0 {
		e = cb
		d = t
		f = ca
		g = J
		h = V
		goto b
	}
	if J == t {
		goto cf
	}
	pk = m.G1
	pl = m.Env.PyDict_SetItemString(m, ae, pk+106098, t)
	a = m.M
	if !(0 <= pl) {
		e = cb
		d = t
		f = ae
		g = J
		h = V
		goto b
	}
cf:
	hz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hz {
		goto aJ
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hA
	if hA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aJ:
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[214])))
	aT = Fn8868(m, V, pn, J, ae)
	a = m.M
	if aT == 0 {
		j = 640
		k = ae
		l = J
		n = V
		goto c
	}
	po = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	hB = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[117])))
	pq = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[214])))
	pr = m.Env.PyDict_SetItem(m, pp, pq, aT)
	a = m.M
	if !(0 <= pr) {
		e = 640
		d = aT
		f = ae
		g = J
		h = V
		goto b
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hC {
		goto aK
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hD
	if hD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aK:
	hE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hE {
		goto aL
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hF
	if hF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aL:
	hG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hG {
		goto aM
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hH
	if hH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aM:
	hI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hI {
		goto aN
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hJ
	if hJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[216])))
	a9 = Fn8869(m, pt)
	a = m.M
	if a9 == 0 {
		b = 1
		c = 643
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = a9
	hK = 643
	u = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if u == 0 {
		az = hK
		aA = a9
		aB = 0
		goto i
	}
	hL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hL {
		goto aO
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hM
	if hM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aO:
	hN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hN {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hN + 1
cg:
	K = Fn8865(m, u)
	a = m.M
	if K == 0 {
		az = hK
		aA = u
		aB = u
		goto i
	}
	hO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hO {
		goto aP
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hP
	if hP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	hQ = 643
	W = Fn8866(m, K)
	a = m.M
	if W == 0 {
		j = hQ
		k = K
		l = 0
		n = u
		goto c
	}
	c5 = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[217])))
	pu = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[139])))
	pv = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[215])))
	af = Fn8867(m, W, K, hR, hR, pu, pv)
	a = m.M
	if af == 0 {
		j = hQ
		k = K
		l = W
		n = u
		goto c
	}
	if K == u {
		goto ch
	}
	pw = m.G1
	px = m.Env.PyDict_SetItemString(m, af, pw+106098, u)
	a = m.M
	if !(0 <= px) {
		e = 643
		d = af
		f = K
		g = W
		h = u
		goto b
	}
ch:
	hS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hS {
		goto aQ
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hT
	if hT != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aQ:
	hU = 643
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[217])))
	aU = Fn8868(m, W, pz, K, af)
	a = m.M
	if aU == 0 {
		e = hU
		d = af
		f = K
		g = W
		h = 0
		goto b
	}
	pA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	hV = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[117])))
	pC = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[217])))
	pD = m.Env.PyDict_SetItem(m, pB, pC, aU)
	a = m.M
	if pD < 0 {
		e = hU
		d = af
		f = K
		g = W
		h = aU
		goto b
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hW {
		goto aR
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hX
	if hX != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aR:
	hY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hY {
		goto aS
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hZ
	if hZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aS:
	h0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h0 {
		goto aT
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h1
	if h1 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aT:
	h2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < h2 {
		goto aU
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = h3
	if h3 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aU:
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[216])))
	ba = Fn8869(m, pF)
	a = m.M
	if ba == 0 {
		b = 1
		c = 646
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ba
	h4 = 646
	h5 = 0
	v = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if v == 0 {
		j = h4
		k = ba
		l = 0
		n = h5
		goto c
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < h6 {
		goto aV
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = h7
	if h7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aV:
	h8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h8 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = h8 + 1
ci:
	L = Fn8865(m, v)
	a = m.M
	if L == 0 {
		j = h4
		k = v
		l = v
		n = h5
		goto c
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h9 {
		goto aW
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ia
	if ia != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aW:
	bK = 646
	X = Fn8866(m, L)
	a = m.M
	if X == 0 {
		aw = bK
		ax = L
		ay = v
		goto g
	}
	c6 = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[218])))
	pG = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[139])))
	pH = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[215])))
	ag = Fn8867(m, X, L, ib, ib, pG, pH)
	a = m.M
	if ag == 0 {
		e = bK
		d = L
		f = X
		g = v
		h = 0
		goto b
	}
	if L == v {
		goto cj
	}
	pI = m.G1
	pJ = m.Env.PyDict_SetItemString(m, ag, pI+106098, v)
	a = m.M
	if pJ < 0 {
		e = bK
		d = L
		f = X
		g = v
		h = ag
		goto b
	}
cj:
	ic = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ic {
		goto aX
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = id
	if id != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aX:
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[218])))
	aV = Fn8868(m, X, pL, L, ag)
	a = m.M
	if aV == 0 {
		e = bK
		d = L
		f = X
		g = 0
		h = ag
		goto b
	}
	pM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	ie = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[117])))
	pO = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[218])))
	pP = m.Env.PyDict_SetItem(m, pN, pO, aV)
	a = m.M
	if pP < 0 {
		e = bK
		d = L
		f = X
		g = aV
		h = ag
		goto b
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ig {
		goto aY
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ih
	if ih != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aY:
	ii = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ii {
		goto aZ
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ij
	if ij != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aZ:
	ik = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ik {
		goto a0
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = il
	if il != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a0:
	im = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < im {
		goto a1
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = in
	if in != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a1:
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[216])))
	bb = Fn8869(m, pR)
	a = m.M
	if bb == 0 {
		b = 1
		c = 649
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = bb
	io = 649
	c7 = 0
	w = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if w == c7 {
		aw = io
		ax = bb
		ay = c7
		goto g
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ip {
		goto a2
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iq
	if iq != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a2:
	ir = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ir {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ir + 1
ck:
	N = Fn8865(m, w)
	a = m.M
	if N == 0 {
		e = io
		d = w
		f = w
		g = c7
		h = 0
		goto b
	}
	is = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < is {
		goto a3
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = it
	if it != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a3:
	Y = Fn8866(m, N)
	a = m.M
	if Y == 0 {
		j = 649
		k = w
		l = 0
		n = N
		goto c
	}
	cc = 649
	c8 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[219])))
	pS = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[139])))
	pT = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[215])))
	ah = Fn8867(m, Y, N, iu, iu, pS, pT)
	a = m.M
	if ah == 0 {
		e = cc
		d = Y
		f = w
		g = 0
		h = N
		goto b
	}
	if N == w {
		goto cl
	}
	pU = m.G1
	pV = m.Env.PyDict_SetItemString(m, ah, pU+106098, w)
	a = m.M
	if pV < 0 {
		e = cc
		d = Y
		f = w
		g = ah
		h = N
		goto b
	}
cl:
	iv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iv {
		goto a4
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iw
	if iw != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a4:
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[219])))
	aW = Fn8868(m, Y, pX, N, ah)
	a = m.M
	if aW == 0 {
		e = cc
		d = Y
		f = 0
		g = ah
		h = N
		goto b
	}
	pY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	ix = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[117])))
	p0 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[219])))
	p1 = m.Env.PyDict_SetItem(m, pZ, p0, aW)
	a = m.M
	if p1 < 0 {
		e = cc
		d = Y
		f = aW
		g = ah
		h = N
		goto b
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iy {
		goto a5
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iz
	if iz != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a5:
	iA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iA {
		goto a6
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iB
	if iB != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a6:
	iC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iC {
		goto a7
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iD
	if iD != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a7:
	iE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iE {
		goto a8
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iF
	if iF != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a8:
	bL = 1
	bM = m.G1
	iG = 0
	p2 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[220])))
	p3 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[139])))
	p4 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[117])))
	p5 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[221])))
	aX = Fn8864(m, bM+816000, iG, p2, iG, p3, p4, p5)
	a = m.M
	if aX == 0 {
		b = bL
		c = 653
		goto a
	}
	p6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	iH = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[117])))
	p8 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[220])))
	p9 = m.Env.PyDict_SetItem(m, p7, p8, aX)
	a = m.M
	if !(0 <= p9) {
		ai = 653
		aj = aX
		goto h
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iI {
		goto a9
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iJ
	if iJ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a9:
	bN = m.G1
	iK = 0
	qa = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[222])))
	qb = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[139])))
	qc = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[117])))
	qd = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[223])))
	av = Fn8864(m, bN+816016, iK, qa, iK, qb, qc, qd)
	a = m.M
	if av == 0 {
		b = bL
		c = 663
		goto a
	}
	qe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	qf = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(av)+64)) = c9
	iL = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < iL {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = iL + 1
cm:
	iM = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[117])))
	qh = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[222])))
	qi = m.Env.PyDict_SetItem(m, qg, qh, av)
	a = m.M
	if !(0 <= qi) {
		ai = 663
		aj = av
		goto h
	}
	iN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iN {
		goto ba
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iO
	if iO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ba:
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[130])))
	bc = Fn8869(m, qk)
	a = m.M
	if bc == 0 {
		b = bL
		c = 717
		goto a
	}
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[131])))
	iP = Fn8872(m, bc, qm)
	a = m.M
	if !(0 <= iP) {
		ai = 717
		aj = bc
		goto h
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iQ {
		goto bb
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iR
	if iR != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bb:
	if iP == 0 {
		goto t
	}
	iS = 718
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[222])))
	bO = Fn8869(m, qo)
	a = m.M
	if bO == 0 {
		b = bL
		c = iS
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 0
	cd = Fn8871(m, bO, i+52, -2147483648, 0)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < iT {
		goto bc
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = iU
	if iU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bc:
	if cd == 0 {
		b = bL
		c = iS
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iV {
		goto t
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = iW
	if iW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
t:
	bd = m.Env.PyDict_New(m)
	a = m.M
	if bd == 0 {
		goto d
	}
	iX = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[117])))
	qq = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[224])))
	qr = m.Env.PyDict_SetItem(m, qp, qq, bd)
	a = m.M
	if !(0 <= qr) {
		ai = 1
		aj = bd
		goto h
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iY {
		goto f
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = iZ
	if iZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto f
bh:
	qz = m.Env.PyErr_Occurred(m)
	a = m.M
	if qz != 0 {
		goto f
	}
	qA = m.G1
	qB = m.G3
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	m.Env.PyErr_SetString(m, qC, qA+7451)
	a = m.M
	goto f
bj:
	ji = 0
	goto bk
}
func Fn9801(m *base.Module, l0 int32) int32 {
	a := m.M
	var li, p, lj, dW, lk, ll, lm, dX, dY, ci, c0, dZ, d0, d1, d2, d3 int32
	var d4, c1, ln, lo, lp, lq, c2, d5, c3, d6, lr, d7, c4, ls, d8, lt int32
	var d9, ea, eb, ec, ed, ee, ef, c5, U, bm, eg, eh, c6, lu, lv, a9 int32
	var cj, aK, lw, lx, ei, ej, ly, ek, el, c7, bn, lz, lA, c8, ck, c9 int32
	var da, cl, cm, db, dc, cn, dd, lB, lC, em, en, co, lD, cp, eo, ep int32
	var lE, eq, er, de, cq, es, lF, et, eu, df, dg, ev, ew, ex, ey, ez int32
	var dh, eA, lG, lH, lI, eB, bo, lJ, eC, di, lK, eD, lL, eE, lM, lN int32
	var eF, bp, eG, eH, eI, eJ, lO, lP, eK, lQ, lR, dj, lS, eL, eM, eN int32
	var eO, eP, lT, lU, eQ, lV, bq, br, eR, eS, eT, eU, eV, lW, eW, lX int32
	var lY, dk, lZ, eX, l1, l2, l3, dl, l4, l5, l6, l7, dm, l8, l9, eY int32
	var ma, mb, mc, md, me, mf, mg, mh, mi, mj, ba, mk, ml, bb, eZ, mm int32
	var mn, mo, dn, e0, e1, bs, bt, mp, mq, bc, e2, mr, ms, mt, do, e3 int32
	var e4, bu, mu, mv, bd, e5, mw, mx, my, dp, e6, e7, bv, mz, mA, be int32
	var e8, mB, mC, mD, dq, e9, fa, bw, mE, mF, bf, fb, mG, mH, mI, dr int32
	var fc, fd, bg, mJ, mK, bh, fe, mL, mM, mN, ds, ff, fg, dt, mO, du int32
	var mP, mQ, aL, fh, mR, fi, bi, dv, fj, mS, mT, mU, fk, fl, fm, fn int32
	var fo, dw, mV, dx, mW, mX, aM, fp, mY, fq, bj, fr, mZ, m0, m1, fs int32
	var ft, fu, fv, dy, m2, cr, m3, m4, aN, fw, m5, fx, bk, fy, m6, m7 int32
	var m8, fz, fA, fB, fC, m9, na, Y, nb, fD, nc, fE, nd, ne, aO, fF int32
	var fG, G, dz, fH, fI, fJ, cs, c, dA, fK, fL, fM, d, fN, fO, fP int32
	var nf, b, fQ, ng, nh, fR, fS, fT, e, fU, ct, bx, ni, nj, nk, nl int32
	var X, nm, nn, no, dB, fV, np, nq, nr, fW, ns, nt, fX, fY, fZ, f0 int32
	var f1, cu, by, nu, nv, nw, nx, Z, ny, nz, nA, nB, f2, nC, nD, f3 int32
	var f4, f5, f6, f7, cv, bz, nE, nF, nG, nH, aa, nI, nJ, nK, nL, f8 int32
	var nM, nN, f9, ga, gb, gc, gd, cw, bA, nO, nP, nQ, nR, ab, nS, nT int32
	var nU, nV, ge, nW, nX, gf, gg, gh, gi, gj, cx, bB, nY, nZ, n0, n1 int32
	var ac, n2, n3, n4, n5, gk, n6, n7, gl, gm, gn, gp, gq, cy, bC, n8 int32
	var n9, oa, ob, ad, oc, od, oe, of, gr, og, oh, gs, gt, gu, gv, gw int32
	var cz, bD, oi, oj, ok, ol, ae, om, on, oo, op, gx, oq, or, gy, gz int32
	var gA, gB, cA, cB, bE, os, ot, ou, ov, V, ow, cC, ox, oy, gC, oz int32
	var oA, af, oB, gD, oC, gE, oD, oE, dC, gF, gG, oF, oG, oH, oI, oJ int32
	var gH, oK, oL, gI, gJ, gK, gL, gM, cD, bF, oM, oN, oO, oP, ag, oQ int32
	var oR, oS, oT, gN, oU, oV, gO, gP, gQ, gR, gS, cE, bG, oW, oX, oY int32
	var oZ, ah, o0, o1, o2, o3, gT, o4, o5, gU, gV, gW, gX, gY, cF, bH int32
	var o6, o7, o8, o9, ai, pa, pb, pc, pd, gZ, pe, pf, g0, g1, g2, g3 int32
	var g4, cG, bI, pg, ph, pi, pj, aj, pk, pl, pm, pn, g5, po, pp, g6 int32
	var g7, g8, g9, dD, ha, pq, pr, ak, ps, hb, pt, hc, pu, pv, aP, hd int32
	var he, hf, pw, px, hg, hh, hi, dE, hj, hk, hl, hm, cH, hn, py, al int32
	var pz, pA, pB, pC, ho, pD, pE, hp, hq, hr, hs, ht, cI, bJ, pF, pG int32
	var pH, pI, am, pJ, pK, pL, pM, hu, pN, pO, hv, hw, hx, hy, hz, cJ int32
	var bK, pP, pQ, pR, pS, an, pT, pU, pV, pW, hA, pX, pY, hB, hC, hD int32
	var hE, hF, cK, hG, pZ, ao, p0, p1, p2, p3, hH, p4, p5, hI, hJ, hK int32
	var hL, hM, cL, bL, p6, p7, p8, p9, ap, qa, qb, qc, qd, hN, qe, qf int32
	var hO, hP, hQ, hR, hS, cM, bM, qg, qh, qi, qj, aq, qk, ql, qm, qn int32
	var hT, qo, qp, hU, hV, hW, hX, hY, hZ, dF, bN, qq, qr, qs, qt, ar int32
	var qu, qv, qw, qx, h0, qy, qz, h1, h2, h3, h4, h5, cN, bO, qA, qB int32
	var qC, qD, as, qE, qF, qG, qH, h6, qI, qJ, h7, h8, h9, ia, ib, cO int32
	var bP, qK, qL, qM, qN, at, qO, qP, qQ, qR, ic, qS, qT, id, ie, ig int32
	var ih, ii, cP, bQ, qU, qV, qW, qX, au, qY, qZ, q0, q1, ij, q2, q3 int32
	var ik, il, im, in, io, cQ, bR, q4, q5, q6, q7, av, q8, q9, ra, rb int32
	var ip, rc, rd, iq, ir, is, it, iu, dG, bS, re, rf, rg, rh, aw, ri int32
	var rj, rk, rl, iv, rm, rn, iw, ix, iy, iz, iA, cR, bT, ro, rp, rq int32
	var rr, ax, rs, rt, ru, rv, iB, rw, rx, iC, iD, iE, iF, iG, cS, bU int32
	var ry, rz, rA, rB, ay, rC, rD, rE, rF, iH, rG, rH, iI, iJ, iK, iL int32
	var rI, rJ, az, rK, iM, iN, iO, iP, rL, rM, rN, iQ, iR, iS, iT, iU int32
	var iV, iW, iX, rO, rP, aA, rQ, iY, rR, iZ, rS, rT, aQ, cT, i0, i1 int32
	var i2, i3, H, i4, i5, i6, i7, r, i8, i9, J, dH, cU, ja, jb, rU int32
	var o, jc, rV, rW, jd, je, dI, bV, rX, rY, rZ, r0, aB, r1, r2, r3 int32
	var r4, jf, r5, r6, jg, jh, ji, jj, dJ, bW, r7, r8, r9, sa, aC, sb int32
	var sc, sd, se, jk, sf, sg, jl, jm, jn, jo, dK, bX, sh, si, sj, sk int32
	var aD, sl, sm, sn, so, jp, sp, sq, jq, jr, js, jt, dL, bY, sr, ss int32
	var st, su, aE, sv, sw, sx, sy, ju, sz, sA, jv, jw, jx, jy, dM, bZ int32
	var sB, sC, sD, sE, aF, sF, sG, sH, sI, jz, sJ, sK, jA, jB, jC, jD int32
	var dN, b0, sL, sM, sN, sO, aG, sP, sQ, sR, sS, jE, sT, sU, jF, jG int32
	var jH, jI, sV, sW, aR, dO, sX, jJ, jK, sY, sZ, s0, jL, jM, jN, jO int32
	var jP, jQ, jR, jS, s1, s2, aH, s3, s4, aI, s5, jT, s6, jU, s7, s8 int32
	var aS, jV, jW, jX, I, jY, jZ, j0, j1, j2, j3, cV, K, cW, j4, j5 int32
	var j6, W, j7, j8, s9, T, j9, ka, ta, tb, kb, kc, dP, b1, tc, td int32
	var te, tf, aJ, tg, th, ti, tj, kd, tk, tl, ke, kf, kg, kh, tm, tn int32
	var aT, ki, to, kj, kk, tp, tq, tr, kl, km, kn, ko, kp, kq, kr, ks int32
	var bl, kt, ku, ts, tt, tu, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE int32
	var kF, kG, kH, kI, kJ, kK, kL, kM, aU, aV, aW, aX, aY, kN, kO, kP int32
	var kQ, kR, kS, dQ, dR, cX, f, g, h, i, j, k, L, N, O, P int32
	var Q, R, S, s, t, q, u, v, w, x, y, kT, kU, z, A, B int32
	var C, D, E, F, kV, kW, b2, b3, b4, b5, b6, b7, aZ, a0, a1, a2 int32
	var a3, a4, kX, kY, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, kZ, k0 int32
	var a5, a6, a7, a8, k1, k2, k3, k4, cY, k5, k6, k7, tv, tw, tx, dS int32
	var dT, k8, k9, la, lb, lc, l, n, ty, ld, tz, tA, dU, le, cZ, tB int32
	var lf, lg, tC, tD, tE, tF, tG, tH, lh, dV int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lr, nm, nn, ny, nI, nS, n2, oc, om, ow, oQ, o0, pa, pk, pz, pJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pT, p0, qa, qk, qu, qE, qO, qY, q8, ri, rs, rC, rK, r1, sb, sl
	_, _, _, _, _, _ = sv, sF, sP, sX, tg, to
	li = m.G0
	p = li - 256
	m.G0 = p
	lj = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[225])))
	if dW == 0 {
		goto aZ
	}
	if dW != l0 {
		goto a0
	}
	dV = 0
r:
	m.G0 = p + 256
	return dV
aZ:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dX + 1
a1:
	dY = m.G1
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[225]))) = l0
	ci = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[226]))) = ci
	c0 = 0
	if ci != 0 {
		goto a2
	}
	l = c0
	n = 1
b:
	ty = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[225])))
	if ld == 0 {
		goto a3
	}
	tz = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[226])))
	if l^1|base.B2i32(tA == 0) != 0 {
		cZ = ld
		goto a4
	}
	dU = m.G1
	Fn9822(m, dU+23443, n, dU+1085)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[225])))
	if le == 0 {
		goto g
	}
	cZ = le
a4:
	tB = m.G1
	*(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[225]))) = 0
	lf = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lf {
		goto g
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lg
	if lg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
g:
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[225])))
	if tH != 0 {
		goto a5
	}
	lh = -1
a6:
	dV = lh
	goto r
a0:
	lk = m.G1
	ll = m.G6
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	m.Env.PyErr_SetString(m, lm, lk+119754)
	a = m.M
	dV = -1
	goto r
a2:
	dZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dZ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dZ + 1
a7:
	d0 = m.G1
	d1 = m.Env.PyImport_AddModuleRef(m, d0+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[227]))) = d1
	if d1 == 0 {
		l = c0
		n = 1
		goto b
	}
	d2 = m.G1
	d3 = m.Env.PyImport_AddModuleRef(m, d2+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[228]))) = d3
	if d3 == 0 {
		l = c0
		n = 1
		goto b
	}
	d4 = 0
	c1 = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[225])))
	lo = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[227])))
	lp = m.Env.PyObject_SetAttrString(m, ln, c1+106005, lo)
	a = m.M
	if !(d4 <= lp) {
		l = d4
		n = 1
		goto b
	}
	lq = m.G7
	c2 = *(*int32)(unsafe.Add(a, uint32(lq)))
	if c2&-65536 == 51314688 {
		goto a8
	}
	d5 = 16
	*(*int32)(unsafe.Add(a, uint32(p+32))) = int32(uint32(c2) >> 24)
	*(*int32)(unsafe.Add(a, uint32(p+36))) = int32(uint32(c2)>>(uint(d5)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 64424509443
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = c3 + 23448
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = c3 + 61814
	d6 = p + 48
	lr = m.Env.PyOS_snprintf(m, d6, int32(200), c3+92658, p+d5)
	a = m.M
	d7 = 1
	c4 = 0
	ls = m.Env.PyErr_WarnEx(m, c4, d6, d7)
	a = m.M
	if ls < c4 {
		l = c4
		n = d7
		goto b
	}
a8:
	d8 = 0
	lt = m.G1
	d9 = m.Env.PyTuple_New(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[229]))) = d9
	if d9 == 0 {
		l = d8
		n = 1
		goto b
	}
	ea = 0
	eb = m.G1
	ec = m.Env.PyBytes_FromStringAndSize(m, eb+125401, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[230]))) = ec
	if ec == 0 {
		l = ea
		n = 1
		goto b
	}
	ed = 0
	ee = m.G1
	ef = m.Env.PyUnicode_FromStringAndSize(m, ee+125401, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[231]))) = ef
	if ef == 0 {
		l = ed
		n = 1
		goto b
	}
	c5 = 0
	U = m.Env.PyBytes_FromStringAndSize(m, c5, int32(4208))
	a = m.M
	if U == c5 {
		l = c5
		n = 1
		goto b
	}
	bm = U + 16
	eg = 0
	eh = eg
	c6 = eg
a9:
	lu = m.G1
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(lu+482640+c6))))
	a9 = eh
	cj = lv | 65280
	aK = c6 + 1
ba:
	if cj&1 == 0 {
		goto bb
	}
	lw = m.G1
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(lw+482640+aK))))
	*(*uint8)(unsafe.Add(a, uint32(bm+a9))) = uint8(lx)
	ei = 1
	cl = a9 + ei
	cm = aK + ei
bc:
	if 4208 <= uint32(cl) {
		goto bd
	}
	if cj&512 == 0 {
		eh = cl
		c6 = cm
		goto a9
	}
	a9 = cl
	cj = int32(uint32(cj) >> 1)
	aK = cm
	goto ba
bd:
	if cm != 2441 {
		goto be
	}
	db = 0
	dc = db
	cn = db
	dd = db
bf:
	lB = m.G1
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(lB+481680+cn))))
	em = lC & 63
	en = 0
	co = m.Env.PyUnicode_DecodeUTF8(m, bm+dc, em, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = co
	if co == en {
		cp = co
		goto s
	}
	if uint32(dd) < 26 {
		cp = co
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, p+48)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(p)+48))
	cp = lD
s:
	if cp != 0 {
		goto bg
	}
	eo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eo {
		goto t
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ep
	if ep != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	lc = 1
bh:
	l = 0
	n = lc
	goto b
bb:
	ej = aK + 2
	ly = m.G1
	ek = ly + 482640 + aK
	el = int32(*(*int8)(unsafe.Add(a, uint32(ek))))
	c7 = el & 255
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ek+1))))
	if el <= -1 {
		goto bi
	}
	c8 = ej
	ck = bn
	c9 = c7
u:
	da = ck + 3
	if da == 0 {
		goto bj
	}
	base.MemoryCopy(m, bm+a9, bm+(a9-(c9+ck))+-3, da)
bj:
	cl = da + a9
	cm = c8
	goto bc
bi:
	if !(base.I32_extend8_s(bn) < 0) {
		c8 = ej
		ck = bn & 31
		c9 = bn<<2&384 + c7
		goto u
	}
	lz = m.G1
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(lz+482640+aK+2))))
	c8 = aK + 3
	ck = lA
	c9 = bn<<7&16256 + c7
	goto u
v:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	l = la
	n = lb
	goto b
be:
	tv = m.G1
	tw = m.G6
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	m.Env.PyErr_SetString(m, tx, tv+90949)
	a = m.M
	dS = 1
	dT = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < k8 {
		l = dT
		n = dS
		goto b
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = k9
	if k9 != 0 {
		l = dT
		n = dS
		goto b
	}
	la = dT
	lb = dS
	goto v
bk:
	de = eq
	cq = -124
bl:
	es = m.G1
	lF = int32(*(*uint16)(unsafe.Add(a, uint32(es+482512+cq+124))))
	et = lF & 511
	eu = m.Env.PyBytes_FromStringAndSize(m, bm+de, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(es+987844+cq+1220))) = eu
	if eu != 0 {
		goto bm
	}
	df = 1
	dg = 0
	ev = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ev {
		l = dg
		n = df
		goto b
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ew
	if ew == 0 {
		la = dg
		lb = df
		goto v
	}
	l = dg
	n = df
	goto b
bg:
	lE = m.G1
	*(*int32)(unsafe.Add(a, uint32(lE+987844+cn+272))) = cp
	eq = dc + em
	er = dd + 1
	if er != 206 {
		dc = eq
		cn = cn + 4
		dd = er
		goto bf
	}
	goto bk
bn:
	ey = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ey {
		goto w
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ez
	if ez != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	dh = 272
bo:
	eA = 1
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG+987844+dh)))
	lI = m.Env.PyObject_Hash(m, lH)
	a = m.M
	if lI == -1 {
		lc = eA
		goto bh
	}
	eB = dh + 4
	if eB != 1220 {
		dh = eB
		goto bo
	}
	bo = 0
	lJ = m.G1
	eC = m.Env.PyLong_FromLong(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[232]))) = eC
	if eC == bo {
		l = bo
		n = eA
		goto b
	}
	di = 1
	lK = m.G1
	eD = m.Env.PyLong_FromLong(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[233]))) = eD
	if eD == 0 {
		l = bo
		n = di
		goto b
	}
	lL = m.G1
	eE = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[234]))) = eE
	if eE == 0 {
		l = bo
		n = di
		goto b
	}
	lM = m.Env.PyErr_Occurred(m)
	a = m.M
	if lM != 0 {
		goto c
	}
	lN = m.G8
	*(*int32)(unsafe.Add(a, uint32(p))) = lN
	eF = 1
	bp = m.Env.PyTuple_Pack(m, eF, p)
	a = m.M
	if bp == 0 {
		goto bp
	}
	eG = m.G1
	eH = Fn9802(m, 0, eG+834752, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[235]))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eI {
		eK = eH
		goto bq
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eJ
	if eJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
br:
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[235])))
	eK = lP
bq:
	if eK != 0 {
		goto x
	}
bp:
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ == 0 {
		goto x
	}
	l = eF
	n = 1
	goto b
bm:
	ex = cq + 4
	if ex != 0 {
		de = de + et
		cq = ex
		goto bl
	}
	goto bn
c:
	k7 = 1
	l = k7
	n = k7
	goto b
x:
	lR = m.Env.PyErr_Occurred(m)
	a = m.M
	if lR != 0 {
		goto c
	}
	dj = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[235])))
	eL = 0
	eM = Fn9802(m, lS, dj+834840, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[236]))) = eM
	if eM == eL {
		goto bs
	}
	eN = m.G1
	eO = 0
	eP = Fn9802(m, eO, eN+834860, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[237]))) = eP
	if eP != 0 {
		goto bt
	}
bs:
	lT = m.Env.PyErr_Occurred(m)
	a = m.M
	if lT != 0 {
		goto c
	}
bt:
	lU = m.Env.PyErr_Occurred(m)
	a = m.M
	if lU != 0 {
		goto c
	}
	eQ = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if eQ == 0 {
		goto j
	}
	lV = m.G1
	bq = m.Env.PyUnicode_FromStringAndSize(m, lV+114226, int32(9))
	a = m.M
	if bq == 0 {
		goto j
	}
	br = m.Env.PyObject_GetItem(m, eQ, bq)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eR {
		goto y
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eS
	if eS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
y:
	if br == 0 {
		goto j
	}
	eT = m.Env.PyObject_IsTrue(m, br)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eU {
		goto z
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eV
	if eV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
z:
	if eT == -1 {
		goto j
	}
	lW = m.G1
	*(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[238]))) = eT
bu:
	dk = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[235])))
	eX = Fn9802(m, lZ, dk+835440, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[239]))) = eX
	if eX != 0 {
		goto bv
	}
	l1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l1 != 0 {
		goto c
	}
bv:
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[240])))
	if l3 == 0 {
		goto bw
	}
	dl = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[225])))
	l5 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[241])))
	l6 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[242])))
	l7 = m.Env.PyObject_SetAttr(m, l4, l5, l6)
	a = m.M
	if l7 < 0 {
		goto c
	}
bw:
	dm = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dm == 0 {
		goto c
	}
	l8 = m.G1
	l9 = m.Env.PyDict_GetItemString(m, dm, l8+23448)
	a = m.M
	if l9 != 0 {
		goto bx
	}
	eY = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[225])))
	mb = m.Env.PyDict_SetItemString(m, dm, eY+23448, ma)
	a = m.M
	if mb < 0 {
		goto c
	}
bx:
	mc = Fn9803(m)
	a = m.M
	if mc < 0 {
		goto c
	}
	md = Fn9804(m)
	a = m.M
	if md < 0 {
		goto c
	}
	me = Fn9805(m)
	a = m.M
	if me < 0 {
		goto c
	}
	mf = Fn9806(m)
	a = m.M
	if mf < 0 {
		goto c
	}
	mg = Fn9807(m)
	a = m.M
	if mg < 0 {
		goto c
	}
	mh = Fn9808(m)
	a = m.M
	if mh < 0 {
		goto c
	}
	mi = Fn9809(m)
	a = m.M
	if mi < 0 {
		goto c
	}
	mj = Fn9810(m)
	a = m.M
	if mj < 0 {
		goto c
	}
	ba = 0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[243])))
	bb = Fn9811(m, ml, ba, ba, ba, ba)
	a = m.M
	if bb == ba {
		goto c
	}
	eZ = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[226])))
	mn = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[243])))
	mo = m.Env.PyDict_SetItem(m, mm, mn, bb)
	a = m.M
	if 0 <= mo {
		goto by
	}
	dn = 0
	f = dn
	g = 1
	h = bb
	i = ba
	j = dn
	k = dn
a:
	L = f
	N = g
	O = h
	P = i
	Q = j
	R = k
	S = 0
f:
	s = L
	t = N
	q = O
	u = P
	v = 0
	w = Q
	x = R
	y = S
d:
	kT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kT {
		goto A
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kU
	if kU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if u == 0 {
		b2 = s
		b3 = t
		b4 = v
		b5 = w
		b6 = x
		b7 = y
		goto l
	}
	z = s
	A = t
	B = u
	C = v
	D = w
	E = x
	F = y
e:
	kV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kV {
		b2 = z
		b3 = A
		b4 = C
		b5 = D
		b6 = E
		b7 = F
		goto l
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kW
	if kW != 0 {
		b2 = z
		b3 = A
		b4 = C
		b5 = D
		b6 = E
		b7 = F
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	b2 = z
	b3 = A
	b4 = C
	b5 = D
	b6 = E
	b7 = F
l:
	if b5 == 0 {
		b8 = b2
		b9 = b3
		ca = b4
		cb = b6
		cc = b7
		goto m
	}
	aZ = b2
	a0 = b3
	a1 = b4
	a2 = b5
	a3 = b6
	a4 = b7
k:
	kX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kX {
		b8 = aZ
		b9 = a0
		ca = a1
		cb = a3
		cc = a4
		goto m
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kY
	if kY != 0 {
		b8 = aZ
		b9 = a0
		ca = a1
		cb = a3
		cc = a4
		goto m
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	b8 = aZ
	b9 = a0
	ca = a1
	cb = a3
	cc = a4
m:
	if b8 == 0 {
		a5 = b9
		a6 = ca
		a7 = cb
		a8 = cc
		goto n
	}
	cd = b8
	ce = b9
	cf = ca
	cg = cb
	ch = cc
B:
	kZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < kZ {
		a5 = ce
		a6 = cf
		a7 = cg
		a8 = ch
		goto n
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = k0
	if k0 != 0 {
		a5 = ce
		a6 = cf
		a7 = cg
		a8 = ch
		goto n
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	a5 = ce
	a6 = cf
	a7 = cg
	a8 = ch
n:
	if a7 == 0 {
		goto o
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < k1 {
		goto o
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = k2
	if k2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
o:
	if a8 == 0 {
		goto p
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < k3 {
		goto p
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = k4
	if k4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
p:
	cY = 1
	if a6 == 0 {
		l = cY
		n = a5
		goto b
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < k5 {
		l = cY
		n = a5
		goto b
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = k6
	if k6 != 0 {
		l = cY
		n = a5
		goto b
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	l = cY
	n = a5
	goto b
j:
	eW = 1
	lX = m.G1
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[238]))) = eW
	lY = m.Env.PyErr_Occurred(m)
	a = m.M
	if lY == 0 {
		goto bu
	}
	l = eW
	n = 1
	goto b
by:
	e0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e0 {
		goto C
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e1
	if e1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
C:
	bs = 1
	bt = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[244])))
	bc = Fn9811(m, mq, bt, bt, bt, bt)
	a = m.M
	if bc == 0 {
		l = bs
		n = 2
		goto b
	}
	e2 = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[226])))
	ms = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[244])))
	mt = m.Env.PyDict_SetItem(m, mr, ms, bc)
	a = m.M
	if !(0 <= mt) {
		do = 0
		f = do
		g = 2
		h = bc
		i = bt
		j = do
		k = do
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e3 {
		goto D
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e4
	if e4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
D:
	bu = 0
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[245])))
	bd = Fn9811(m, mv, bu, bu, bu, bu)
	a = m.M
	if bd == 0 {
		l = bs
		n = 3
		goto b
	}
	e5 = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[226])))
	mx = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[245])))
	my = m.Env.PyDict_SetItem(m, mw, mx, bd)
	a = m.M
	if !(0 <= my) {
		dp = 0
		f = dp
		g = 3
		h = bd
		i = bu
		j = dp
		k = dp
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e6 {
		goto E
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e7
	if e7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
E:
	bv = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[246])))
	be = Fn9811(m, mA, bv, bv, bv, bv)
	a = m.M
	if be == 0 {
		l = bs
		n = 4
		goto b
	}
	e8 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[226])))
	mC = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[246])))
	mD = m.Env.PyDict_SetItem(m, mB, mC, be)
	a = m.M
	if !(0 <= mD) {
		dq = 0
		f = dq
		g = 4
		h = be
		i = bv
		j = dq
		k = dq
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e9 {
		goto F
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fa
	if fa != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
F:
	bw = 0
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[247])))
	bf = Fn9811(m, mF, bw, bw, bw, bw)
	a = m.M
	if bf == 0 {
		l = bs
		n = 5
		goto b
	}
	fb = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[226])))
	mH = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[247])))
	mI = m.Env.PyDict_SetItem(m, mG, mH, bf)
	a = m.M
	if !(0 <= mI) {
		dr = 0
		f = dr
		g = 5
		h = bf
		i = bw
		j = dr
		k = dr
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fc {
		goto G
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fd
	if fd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	bg = 0
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[248])))
	bh = Fn9811(m, mK, bg, bg, bg, bg)
	a = m.M
	if bh == 0 {
		l = bs
		n = 6
		goto b
	}
	fe = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[226])))
	mM = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[248])))
	mN = m.Env.PyDict_SetItem(m, mL, mM, bh)
	a = m.M
	if !(0 <= mN) {
		ds = 0
		f = ds
		g = 6
		h = bh
		i = bg
		j = ds
		k = ds
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ff {
		goto H
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fg
	if fg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
H:
	dt = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = mO
	du = 1
	mP = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[250])))
	mQ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[251])))
	aL = Fn9811(m, mP, p+48, du, mQ, du)
	a = m.M
	if aL == 0 {
		l = du
		n = 8
		goto b
	}
	fh = 8
	mR = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[249])))
	bi = Fn9812(m, aL, fi)
	a = m.M
	if bi == 0 {
		dv = 0
		f = dv
		g = fh
		h = aL
		i = bg
		j = dv
		k = dv
		goto a
	}
	fj = 0
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[226])))
	mU = m.Env.PyDict_SetItem(m, mT, fi, bi)
	a = m.M
	if !(fj <= mU) {
		fk = 0
		f = fk
		g = fh
		h = aL
		i = bi
		j = fj
		k = fk
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fl {
		goto I
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fm
	if fm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
I:
	fn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fn {
		goto J
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fo
	if fo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
J:
	dw = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = mV
	dx = 1
	mW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[250])))
	mX = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[251])))
	aM = Fn9811(m, mW, p+48, dx, mX, dx)
	a = m.M
	if aM == 0 {
		l = dx
		n = 9
		goto b
	}
	fp = 9
	mY = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[252])))
	bj = Fn9812(m, aM, fq)
	a = m.M
	if bj == 0 {
		dQ = fp
		dR = aM
		goto q
	}
	fr = 0
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[226])))
	m1 = m.Env.PyDict_SetItem(m, m0, fq, bj)
	a = m.M
	if m1 < fr {
		kO = fp
		kP = aM
		kQ = bj
		kR = fr
		goto K
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fs {
		goto L
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ft
	if ft != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
L:
	fu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fu {
		goto M
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fv
	if fv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
M:
	dy = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = m2
	cr = 1
	m3 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[254])))
	m4 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[255])))
	aN = Fn9811(m, m3, p+48, cr, m4, cr)
	a = m.M
	if aN != 0 {
		goto bz
	}
	l = cr
	n = 10
	goto b
q:
	cX = 0
	f = cX
	g = dQ
	h = dR
	i = cX
	j = cX
	k = cX
	goto a
K:
	kS = 0
	f = kS
	g = kO
	h = kP
	i = kQ
	j = kR
	k = kS
	goto a
bz:
	fw = 10
	m5 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[253])))
	bk = Fn9812(m, aN, fx)
	a = m.M
	if bk == 0 {
		dQ = fw
		dR = aN
		goto q
	}
	fy = 0
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[226])))
	m8 = m.Env.PyDict_SetItem(m, m7, fx, bk)
	a = m.M
	if m8 < fy {
		kO = fw
		kP = aN
		kQ = bk
		kR = fy
		goto K
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fz {
		goto N
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fA
	if fA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
N:
	fB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fB {
		goto O
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fC
	if fC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
O:
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[252])))
	Y = Fn9813(m, na)
	a = m.M
	if Y == 0 {
		l = cr
		n = 13
		goto b
	}
	nb = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[256])))
	nc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(nc)+72))
	if fE == 0 {
		goto bA
	}
	nd = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, Y, fD)
	a = m.M
	aO = nd
bB:
	if aO != 0 {
		goto bC
	}
	dQ = 13
	dR = Y
	goto q
bA:
	ne = m.Env.PyObject_GetAttr(m, Y, fD)
	a = m.M
	aO = ne
	goto bB
bC:
	fF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fF {
		goto P
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fG
	if fG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aO
	G = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if G != 0 {
		goto bD
	}
	dz = 0
	aU = dz
	aV = 13
	aW = aO
	aX = dz
	aY = dz
h:
	kN = 0
	z = aU
	A = aV
	B = aW
	C = kN
	D = aX
	E = aY
	F = kN
	goto e
bD:
	fH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fH {
		goto Q
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fI
	if fI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Q:
	fJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fJ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fJ + 1
bE:
	cs = 13
	c = Fn9814(m, G)
	a = m.M
	if c == 0 {
		dA = 0
		f = dA
		g = cs
		h = G
		i = G
		j = dA
		k = dA
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fK {
		goto R
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fL
	if fL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	fM = 0
	d = Fn9815(m, c)
	a = m.M
	if d == 0 {
		fN = 0
		f = fN
		g = cs
		h = G
		i = fN
		j = c
		k = fM
		goto a
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[257])))
	nf = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[258])))
	b = Fn9816(m, d, c, fP, fP, nf)
	a = m.M
	if b == 0 {
		f = 0
		g = cs
		h = G
		i = d
		j = c
		k = fM
		goto a
	}
	if c == G {
		goto bF
	}
	fQ = 0
	ng = m.G1
	nh = m.Env.PyDict_SetItemString(m, b, ng+106098, G)
	a = m.M
	if nh < fQ {
		f = b
		g = cs
		h = G
		i = d
		j = c
		k = fQ
		goto a
	}
bF:
	fR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fR {
		goto S
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fS
	if fS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	fT = 0
	e = m.Env.PyList_New(m, fT)
	a = m.M
	if e == 0 {
		aU = b
		aV = 13
		aW = d
		aX = c
		aY = fT
		goto h
	}
	fU = 15
	ct = 0
	bx = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[259])))
	nj = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[258])))
	nk = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[226])))
	nl = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[260])))
	X = Fn9817(m, bx+834224, ct, ni, ct, nj, nk, nl)
	a = m.M
	if X == ct {
		f = b
		g = fU
		h = e
		i = d
		j = c
		k = ct
		goto a
	}
	nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	nn = m.Env.PyList_Append(m, e, X)
	a = m.M
	no = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = dB
	fV = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fV {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = fV + 1
bG:
	np = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nq = m.G9
	nr = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[262])))
	if np != nq {
		goto bH
	}
	ns = m.Env.PyDict_SetItem(m, b, fW, X)
	a = m.M
	fX = ns
bI:
	fY = 0
	if fY <= fX {
		goto bJ
	}
	L = b
	N = fU
	O = e
	P = d
	Q = c
	R = X
	S = fY
	goto f
bH:
	nt = m.Env.PyObject_SetItem(m, b, fW, X)
	a = m.M
	fX = nt
	goto bI
bJ:
	fZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fZ {
		goto T
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f0
	if f0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	f1 = 58
	cu = 0
	by = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[263])))
	nv = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[258])))
	nw = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[226])))
	nx = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[264])))
	Z = Fn9817(m, by+834240, cu, nu, cu, nv, nw, nx)
	a = m.M
	if Z == cu {
		f = b
		g = f1
		h = e
		i = d
		j = c
		k = cu
		goto a
	}
	ny = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nA = m.G9
	nB = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[265])))
	if nz != nA {
		goto bK
	}
	nC = m.Env.PyDict_SetItem(m, b, f2, Z)
	a = m.M
	f3 = nC
bL:
	f4 = 0
	if f4 <= f3 {
		goto bM
	}
	L = b
	N = f1
	O = e
	P = d
	Q = c
	R = Z
	S = f4
	goto f
bK:
	nD = m.Env.PyObject_SetItem(m, b, f2, Z)
	a = m.M
	f3 = nD
	goto bL
bM:
	f5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f5 {
		goto U
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f6
	if f6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
U:
	f7 = 87
	cv = 0
	bz = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[266])))
	nF = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[258])))
	nG = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[226])))
	nH = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[267])))
	aa = Fn9817(m, bz+834256, cv, nE, cv, nF, nG, nH)
	a = m.M
	if aa == cv {
		f = b
		g = f7
		h = e
		i = d
		j = c
		k = cv
		goto a
	}
	nI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nK = m.G9
	nL = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[268])))
	if nJ != nK {
		goto bN
	}
	nM = m.Env.PyDict_SetItem(m, b, f8, aa)
	a = m.M
	f9 = nM
bO:
	ga = 0
	if ga <= f9 {
		goto bP
	}
	L = b
	N = f7
	O = e
	P = d
	Q = c
	R = aa
	S = ga
	goto f
bN:
	nN = m.Env.PyObject_SetItem(m, b, f8, aa)
	a = m.M
	f9 = nN
	goto bO
bP:
	gb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gb {
		goto V
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gc
	if gc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	gd = 90
	cw = 0
	bA = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[269])))
	nP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[258])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[226])))
	nR = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[270])))
	ab = Fn9817(m, bA+834272, cw, nO, cw, nP, nQ, nR)
	a = m.M
	if ab == cw {
		f = b
		g = gd
		h = e
		i = d
		j = c
		k = cw
		goto a
	}
	nS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nU = m.G9
	nV = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[271])))
	if nT != nU {
		goto bQ
	}
	nW = m.Env.PyDict_SetItem(m, b, ge, ab)
	a = m.M
	gf = nW
bR:
	gg = 0
	if gg <= gf {
		goto bS
	}
	L = b
	N = gd
	O = e
	P = d
	Q = c
	R = ab
	S = gg
	goto f
bQ:
	nX = m.Env.PyObject_SetItem(m, b, ge, ab)
	a = m.M
	gf = nX
	goto bR
bS:
	gh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gh {
		goto W
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gi
	if gi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
W:
	gj = 93
	cx = 0
	bB = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[272])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[258])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[226])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[273])))
	ac = Fn9817(m, bB+834288, cx, nY, cx, nZ, n0, n1)
	a = m.M
	if ac == cx {
		f = b
		g = gj
		h = e
		i = d
		j = c
		k = cx
		goto a
	}
	n2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n4 = m.G9
	n5 = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[274])))
	if n3 != n4 {
		goto bT
	}
	n6 = m.Env.PyDict_SetItem(m, b, gk, ac)
	a = m.M
	gl = n6
bU:
	gm = 0
	if gm <= gl {
		goto bV
	}
	L = b
	N = gj
	O = e
	P = d
	Q = c
	R = ac
	S = gm
	goto f
bT:
	n7 = m.Env.PyObject_SetItem(m, b, gk, ac)
	a = m.M
	gl = n7
	goto bU
bV:
	gn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gn {
		goto X
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gp
	if gp != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
X:
	gq = 96
	cy = 0
	bC = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[275])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[258])))
	oa = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[226])))
	ob = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[276])))
	ad = Fn9817(m, bC+834304, cy, n8, cy, n9, oa, ob)
	a = m.M
	if ad == cy {
		f = b
		g = gq
		h = e
		i = d
		j = c
		k = cy
		goto a
	}
	oc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	od = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oe = m.G9
	of = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[277])))
	if od != oe {
		goto bW
	}
	og = m.Env.PyDict_SetItem(m, b, gr, ad)
	a = m.M
	gs = og
bX:
	gt = 0
	if gt <= gs {
		goto bY
	}
	L = b
	N = gq
	O = e
	P = d
	Q = c
	R = ad
	S = gt
	goto f
bW:
	oh = m.Env.PyObject_SetItem(m, b, gr, ad)
	a = m.M
	gs = oh
	goto bX
bY:
	gu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gu {
		goto Y
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gv
	if gv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	gw = 99
	cz = 0
	bD = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[278])))
	oj = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[258])))
	ok = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[226])))
	ol = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[279])))
	ae = Fn9817(m, bD+834320, cz, oi, cz, oj, ok, ol)
	a = m.M
	if ae == cz {
		f = b
		g = gw
		h = e
		i = d
		j = c
		k = cz
		goto a
	}
	om = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oo = m.G9
	op = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[280])))
	if on != oo {
		goto bZ
	}
	oq = m.Env.PyDict_SetItem(m, b, gx, ae)
	a = m.M
	gy = oq
b0:
	gz = 0
	if gz <= gy {
		goto b1
	}
	L = b
	N = gw
	O = e
	P = d
	Q = c
	R = ae
	S = gz
	goto f
bZ:
	or = m.Env.PyObject_SetItem(m, b, gx, ae)
	a = m.M
	gy = or
	goto b0
b1:
	gA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gA {
		goto Z
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gB
	if gB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Z:
	cA = 132
	cB = 0
	bE = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[281])))
	ot = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[258])))
	ou = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[226])))
	ov = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[282])))
	V = Fn9817(m, bE+834336, cB, os, cB, ot, ou, ov)
	a = m.M
	if V == cB {
		f = b
		g = cA
		h = e
		i = d
		j = c
		k = cB
		goto a
	}
	ow = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	cC = 0
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[283])))
	gC = m.Env.PyObject_CallObject(m, oy, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = gC
	if gC == cC {
		goto aa
	}
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[245])))
	af = Fn9813(m, oA)
	a = m.M
	if af == 0 {
		goto aa
	}
	oB = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[284])))
	oC = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if gE == 0 {
		goto b2
	}
	oD = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, af, gD)
	a = m.M
	dC = oD
b3:
	if dC != 0 {
		goto b4
	}
	s = b
	t = cA
	q = e
	u = d
	v = cC
	w = c
	x = V
	y = af
	goto d
aa:
	s = b
	t = cA
	q = e
	u = d
	v = cC
	w = c
	x = V
	y = 0
	goto d
b2:
	oE = m.Env.PyObject_GetAttr(m, af, gD)
	a = m.M
	dC = oE
	goto b3
b4:
	gF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gF {
		goto ab
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gG
	if gG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ab:
	oF = *(*int32)(unsafe.Add(a, uint32(V)+56))
	*(*int32)(unsafe.Add(a, uint32(oF)+8)) = dC
	oG = m.G2
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = oG + 6119
	oH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oI = m.G9
	oJ = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[285])))
	if oH != oI {
		goto b5
	}
	oK = m.Env.PyDict_SetItem(m, b, gH, V)
	a = m.M
	gI = oK
b6:
	gJ = 0
	if gJ <= gI {
		goto b7
	}
	L = b
	N = cA
	O = e
	P = d
	Q = c
	R = V
	S = gJ
	goto f
b5:
	oL = m.Env.PyObject_SetItem(m, b, gH, V)
	a = m.M
	gI = oL
	goto b6
b7:
	gK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gK {
		goto ac
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gL
	if gL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ac:
	gM = 137
	cD = 0
	bF = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[286])))
	oN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[258])))
	oO = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[226])))
	oP = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[287])))
	ag = Fn9817(m, bF+834352, cD, oM, cD, oN, oO, oP)
	a = m.M
	if ag == cD {
		f = b
		g = gM
		h = e
		i = d
		j = c
		k = cD
		goto a
	}
	oQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	oR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oS = m.G9
	oT = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[288])))
	if oR != oS {
		goto b8
	}
	oU = m.Env.PyDict_SetItem(m, b, gN, ag)
	a = m.M
	gO = oU
b9:
	gP = 0
	if gP <= gO {
		goto ca
	}
	L = b
	N = gM
	O = e
	P = d
	Q = c
	R = ag
	S = gP
	goto f
b8:
	oV = m.Env.PyObject_SetItem(m, b, gN, ag)
	a = m.M
	gO = oV
	goto b9
ca:
	gQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gQ {
		goto ad
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gR
	if gR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ad:
	gS = 140
	cE = 0
	bG = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[289])))
	oX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[258])))
	oY = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[226])))
	oZ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[290])))
	ah = Fn9817(m, bG+834368, cE, oW, cE, oX, oY, oZ)
	a = m.M
	if ah == cE {
		f = b
		g = gS
		h = e
		i = d
		j = c
		k = cE
		goto a
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o2 = m.G9
	o3 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[291])))
	if o1 != o2 {
		goto cb
	}
	o4 = m.Env.PyDict_SetItem(m, b, gT, ah)
	a = m.M
	gU = o4
cc:
	gV = 0
	if gV <= gU {
		goto cd
	}
	L = b
	N = gS
	O = e
	P = d
	Q = c
	R = ah
	S = gV
	goto f
cb:
	o5 = m.Env.PyObject_SetItem(m, b, gT, ah)
	a = m.M
	gU = o5
	goto cc
cd:
	gW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gW {
		goto ae
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gX
	if gX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ae:
	gY = 143
	cF = 0
	bH = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[292])))
	o7 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[258])))
	o8 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[226])))
	o9 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[293])))
	ai = Fn9817(m, bH+834384, cF, o6, cF, o7, o8, o9)
	a = m.M
	if ai == cF {
		f = b
		g = gY
		h = e
		i = d
		j = c
		k = cF
		goto a
	}
	pa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	pb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pc = m.G9
	pd = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[294])))
	if pb != pc {
		goto ce
	}
	pe = m.Env.PyDict_SetItem(m, b, gZ, ai)
	a = m.M
	g0 = pe
cf:
	g1 = 0
	if g1 <= g0 {
		goto cg
	}
	L = b
	N = gY
	O = e
	P = d
	Q = c
	R = ai
	S = g1
	goto f
ce:
	pf = m.Env.PyObject_SetItem(m, b, gZ, ai)
	a = m.M
	g0 = pf
	goto cf
cg:
	g2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g2 {
		goto af
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g3
	if g3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
af:
	g4 = 149
	cG = 0
	bI = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[295])))
	ph = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[258])))
	pi = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[226])))
	pj = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[296])))
	aj = Fn9817(m, bI+834400, cG, pg, cG, ph, pi, pj)
	a = m.M
	if aj == cG {
		f = b
		g = g4
		h = e
		i = d
		j = c
		k = cG
		goto a
	}
	pk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	pl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pm = m.G9
	pn = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[297])))
	if pl != pm {
		goto ch
	}
	po = m.Env.PyDict_SetItem(m, b, g5, aj)
	a = m.M
	g6 = po
ci:
	g7 = 0
	if g7 <= g6 {
		goto cj
	}
	L = b
	N = g4
	O = e
	P = d
	Q = c
	R = aj
	S = g7
	goto f
ch:
	pp = m.Env.PyObject_SetItem(m, b, g5, aj)
	a = m.M
	g6 = pp
	goto ci
cj:
	g8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g8 {
		goto ag
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g9
	if g9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	dD = 153
	ha = 0
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[248])))
	ak = Fn9813(m, pr)
	a = m.M
	if ak == 0 {
		L = b
		N = dD
		O = e
		P = d
		Q = c
		R = 0
		S = ha
		goto f
	}
	ps = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[298])))
	pt = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(pt)+72))
	if hc == 0 {
		goto ck
	}
	pu = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, ak, hb)
	a = m.M
	aP = pu
cl:
	if aP == 0 {
		L = b
		N = dD
		O = e
		P = d
		Q = c
		R = ak
		S = ha
		goto f
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hd {
		goto ah
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = he
	if he != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	hf = 0
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[299])))
	hg = Fn9819(m, aP, px)
	a = m.M
	if hf <= hg {
		goto cm
	}
	s = b
	t = dD
	q = e
	u = d
	v = aP
	w = c
	x = hf
	y = 0
	goto d
ck:
	pv = m.Env.PyObject_GetAttr(m, ak, hb)
	a = m.M
	aP = pv
	goto cl
cm:
	hh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hh {
		goto ai
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hi
	if hi != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ai:
	dE = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[226])))
	hk = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[258])))
	hl = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[300])))
	if hg == 0 {
		goto cn
	}
	hm = 154
	cH = 0
	hn = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[301])))
	al = Fn9817(m, hn+834416, cH, hl, cH, hk, hj, py)
	a = m.M
	if al == cH {
		f = b
		g = hm
		h = e
		i = d
		j = c
		k = cH
		goto a
	}
	pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	pA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pB = m.G9
	pC = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[302])))
	if pA != pB {
		goto co
	}
	pD = m.Env.PyDict_SetItem(m, b, ho, al)
	a = m.M
	hp = pD
cp:
	hq = 0
	if hq <= hp {
		goto cq
	}
	s = b
	t = hm
	q = e
	u = d
	v = al
	w = c
	x = hq
	y = 0
	goto d
i:
	hZ = 182
	dF = 0
	bN = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[303])))
	qr = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[258])))
	qs = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[226])))
	qt = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[304])))
	ar = Fn9817(m, bN+834512, 8, qq, dF, qr, qs, qt)
	a = m.M
	if ar == dF {
		f = b
		g = hZ
		h = e
		i = d
		j = c
		k = dF
		goto a
	}
	qu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	qv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qw = m.G9
	qx = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[305])))
	if qv != qw {
		goto cr
	}
	qy = m.Env.PyDict_SetItem(m, b, h0, ar)
	a = m.M
	h1 = qy
cs:
	h2 = 0
	if h2 <= h1 {
		goto ct
	}
	s = b
	t = hZ
	q = e
	u = d
	v = ar
	w = c
	x = h2
	y = 0
	goto d
aj:
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
	goto i
cn:
	hF = 166
	cK = 0
	hG = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[306])))
	ao = Fn9817(m, hG+834464, cK, hl, cK, hk, hj, pZ)
	a = m.M
	if ao == cK {
		f = b
		g = hF
		h = e
		i = d
		j = c
		k = cK
		goto a
	}
	p0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p2 = m.G9
	p3 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[302])))
	if p1 != p2 {
		goto cu
	}
	p4 = m.Env.PyDict_SetItem(m, b, hH, ao)
	a = m.M
	hI = p4
cv:
	hJ = 0
	if hJ <= hI {
		goto cw
	}
	s = b
	t = hF
	q = e
	u = d
	v = ao
	w = c
	x = hJ
	y = 0
	goto d
co:
	pE = m.Env.PyObject_SetItem(m, b, ho, al)
	a = m.M
	hp = pE
	goto cp
cq:
	hr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hr {
		goto ak
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hs
	if hs != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ak:
	ht = 158
	cI = 0
	bJ = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[307])))
	pG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[258])))
	pH = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[226])))
	pI = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[308])))
	am = Fn9817(m, bJ+834432, cI, pF, cI, pG, pH, pI)
	a = m.M
	if am == cI {
		f = b
		g = ht
		h = e
		i = d
		j = c
		k = cI
		goto a
	}
	pJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	pK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pL = m.G9
	pM = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[309])))
	if pK != pL {
		goto cx
	}
	pN = m.Env.PyDict_SetItem(m, b, hu, am)
	a = m.M
	hv = pN
cy:
	hw = 0
	if hw <= hv {
		goto cz
	}
	s = b
	t = ht
	q = e
	u = d
	v = am
	w = c
	x = hw
	y = 0
	goto d
cx:
	pO = m.Env.PyObject_SetItem(m, b, hu, am)
	a = m.M
	hv = pO
	goto cy
cz:
	hx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hx {
		goto al
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hy
	if hy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
al:
	hz = 162
	cJ = 0
	bK = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[310])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[258])))
	pR = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[226])))
	pS = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[311])))
	an = Fn9817(m, bK+834448, cJ, pP, cJ, pQ, pR, pS)
	a = m.M
	if an == cJ {
		f = b
		g = hz
		h = e
		i = d
		j = c
		k = cJ
		goto a
	}
	pT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	pU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pV = m.G9
	pW = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[312])))
	if pU != pV {
		goto cA
	}
	pX = m.Env.PyDict_SetItem(m, b, hA, an)
	a = m.M
	hB = pX
cB:
	hC = 0
	if hC <= hB {
		goto cC
	}
	s = b
	t = hz
	q = e
	u = d
	v = an
	w = c
	x = hC
	y = 0
	goto d
cA:
	pY = m.Env.PyObject_SetItem(m, b, hA, an)
	a = m.M
	hB = pY
	goto cB
cC:
	hD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hD {
		goto i
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hE
	if hE == 0 {
		hY = an
		goto aj
	}
	goto i
cu:
	p5 = m.Env.PyObject_SetItem(m, b, hH, ao)
	a = m.M
	hI = p5
	goto cv
cw:
	hK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hK {
		goto am
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hL
	if hL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	hM = 176
	cL = 0
	bL = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[307])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[258])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[226])))
	p9 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[313])))
	ap = Fn9817(m, bL+834480, cL, p6, cL, p7, p8, p9)
	a = m.M
	if ap == cL {
		f = b
		g = hM
		h = e
		i = d
		j = c
		k = cL
		goto a
	}
	qa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	qb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qc = m.G9
	qd = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[309])))
	if qb != qc {
		goto cD
	}
	qe = m.Env.PyDict_SetItem(m, b, hN, ap)
	a = m.M
	hO = qe
cE:
	hP = 0
	if hP <= hO {
		goto cF
	}
	s = b
	t = hM
	q = e
	u = d
	v = ap
	w = c
	x = hP
	y = 0
	goto d
cD:
	qf = m.Env.PyObject_SetItem(m, b, hN, ap)
	a = m.M
	hO = qf
	goto cE
cF:
	hQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hQ {
		goto an
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hR
	if hR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
an:
	hS = 179
	cM = 0
	bM = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[310])))
	qh = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[258])))
	qi = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[226])))
	qj = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[314])))
	aq = Fn9817(m, bM+834496, cM, qg, cM, qh, qi, qj)
	a = m.M
	if aq == cM {
		f = b
		g = hS
		h = e
		i = d
		j = c
		k = cM
		goto a
	}
	qk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	ql = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qm = m.G9
	qn = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[312])))
	if ql != qm {
		goto cG
	}
	qo = m.Env.PyDict_SetItem(m, b, hT, aq)
	a = m.M
	hU = qo
cH:
	hV = 0
	if hV <= hU {
		goto cI
	}
	s = b
	t = hS
	q = e
	u = d
	v = aq
	w = c
	x = hV
	y = 0
	goto d
cG:
	qp = m.Env.PyObject_SetItem(m, b, hT, aq)
	a = m.M
	hU = qp
	goto cH
cI:
	hW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hW {
		goto i
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hX
	if hX != 0 {
		goto i
	}
	hY = aq
	goto aj
cr:
	qz = m.Env.PyObject_SetItem(m, b, h0, ar)
	a = m.M
	h1 = qz
	goto cs
ct:
	h3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h3 {
		goto ao
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h4
	if h4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	h5 = 228
	cN = 0
	bO = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[315])))
	qB = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[258])))
	qC = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[226])))
	qD = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[316])))
	as = Fn9817(m, bO+834528, cN, qA, cN, qB, qC, qD)
	a = m.M
	if as == cN {
		f = b
		g = h5
		h = e
		i = d
		j = c
		k = cN
		goto a
	}
	qE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	qF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qG = m.G9
	qH = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[317])))
	if qF != qG {
		goto cJ
	}
	qI = m.Env.PyDict_SetItem(m, b, h6, as)
	a = m.M
	h7 = qI
cK:
	h8 = 0
	if h8 <= h7 {
		goto cL
	}
	s = b
	t = h5
	q = e
	u = d
	v = as
	w = c
	x = h8
	y = 0
	goto d
cJ:
	qJ = m.Env.PyObject_SetItem(m, b, h6, as)
	a = m.M
	h7 = qJ
	goto cK
cL:
	h9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h9 {
		goto ap
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ia
	if ia != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ap:
	ib = 234
	cO = 0
	bP = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[318])))
	qL = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[258])))
	qM = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[226])))
	qN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[319])))
	at = Fn9817(m, bP+834544, cO, qK, cO, qL, qM, qN)
	a = m.M
	if at == cO {
		f = b
		g = ib
		h = e
		i = d
		j = c
		k = cO
		goto a
	}
	qO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	qP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qQ = m.G9
	qR = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[320])))
	if qP != qQ {
		goto cM
	}
	qS = m.Env.PyDict_SetItem(m, b, ic, at)
	a = m.M
	id = qS
cN:
	ie = 0
	if ie <= id {
		goto cO
	}
	s = b
	t = ib
	q = e
	u = d
	v = at
	w = c
	x = ie
	y = 0
	goto d
cM:
	qT = m.Env.PyObject_SetItem(m, b, ic, at)
	a = m.M
	id = qT
	goto cN
cO:
	ig = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ig {
		goto aq
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ih
	if ih != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aq:
	ii = 238
	cP = 0
	bQ = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[321])))
	qV = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[258])))
	qW = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[226])))
	qX = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[322])))
	au = Fn9817(m, bQ+834560, cP, qU, cP, qV, qW, qX)
	a = m.M
	if au == cP {
		f = b
		g = ii
		h = e
		i = d
		j = c
		k = cP
		goto a
	}
	qY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q0 = m.G9
	q1 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[323])))
	if qZ != q0 {
		goto cP
	}
	q2 = m.Env.PyDict_SetItem(m, b, ij, au)
	a = m.M
	ik = q2
cQ:
	il = 0
	if il <= ik {
		goto cR
	}
	s = b
	t = ii
	q = e
	u = d
	v = au
	w = c
	x = il
	y = 0
	goto d
cP:
	q3 = m.Env.PyObject_SetItem(m, b, ij, au)
	a = m.M
	ik = q3
	goto cQ
cR:
	im = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < im {
		goto ar
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = in
	if in != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ar:
	io = 241
	cQ = 0
	bR = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[324])))
	q5 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[258])))
	q6 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[226])))
	q7 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[325])))
	av = Fn9817(m, bR+834576, cQ, q4, cQ, q5, q6, q7)
	a = m.M
	if av == cQ {
		f = b
		g = io
		h = e
		i = d
		j = c
		k = cQ
		goto a
	}
	q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ra = m.G9
	rb = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[326])))
	if q9 != ra {
		goto cS
	}
	rc = m.Env.PyDict_SetItem(m, b, ip, av)
	a = m.M
	iq = rc
cT:
	ir = 0
	if ir <= iq {
		goto cU
	}
	s = b
	t = io
	q = e
	u = d
	v = av
	w = c
	x = ir
	y = 0
	goto d
cS:
	rd = m.Env.PyObject_SetItem(m, b, ip, av)
	a = m.M
	iq = rd
	goto cT
cU:
	is = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < is {
		goto as
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = it
	if it != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	iu = 263
	dG = 0
	bS = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[327])))
	rf = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[258])))
	rg = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[226])))
	rh = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[328])))
	aw = Fn9817(m, bS+834592, 8, re, dG, rf, rg, rh)
	a = m.M
	if aw == dG {
		f = b
		g = iu
		h = e
		i = d
		j = c
		k = dG
		goto a
	}
	ri = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rk = m.G9
	rl = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[329])))
	if rj != rk {
		goto cV
	}
	rm = m.Env.PyDict_SetItem(m, b, iv, aw)
	a = m.M
	iw = rm
cW:
	ix = 0
	if ix <= iw {
		goto cX
	}
	s = b
	t = iu
	q = e
	u = d
	v = aw
	w = c
	x = ix
	y = 0
	goto d
cV:
	rn = m.Env.PyObject_SetItem(m, b, iv, aw)
	a = m.M
	iw = rn
	goto cW
cX:
	iy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iy {
		goto at
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iz
	if iz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
at:
	iA = 278
	cR = 0
	bT = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[330])))
	rp = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[258])))
	rq = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[226])))
	rr = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[331])))
	ax = Fn9817(m, bT+834608, cR, ro, cR, rp, rq, rr)
	a = m.M
	if ax == cR {
		f = b
		g = iA
		h = e
		i = d
		j = c
		k = cR
		goto a
	}
	rs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	rt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ru = m.G9
	rv = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[332])))
	if rt != ru {
		goto cY
	}
	rw = m.Env.PyDict_SetItem(m, b, iB, ax)
	a = m.M
	iC = rw
cZ:
	iD = 0
	if iD <= iC {
		goto c0
	}
	s = b
	t = iA
	q = e
	u = d
	v = ax
	w = c
	x = iD
	y = 0
	goto d
cY:
	rx = m.Env.PyObject_SetItem(m, b, iB, ax)
	a = m.M
	iC = rx
	goto cZ
c0:
	iE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iE {
		goto au
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iF
	if iF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
au:
	iG = 288
	cS = 0
	bU = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[333])))
	rz = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[258])))
	rA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[226])))
	rB = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[334])))
	ay = Fn9817(m, bU+834624, cS, ry, cS, rz, rA, rB)
	a = m.M
	if ay == cS {
		f = b
		g = iG
		h = e
		i = d
		j = c
		k = cS
		goto a
	}
	rC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	rD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rE = m.G9
	rF = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[335])))
	if rD != rE {
		goto c1
	}
	rG = m.Env.PyDict_SetItem(m, b, iH, ay)
	a = m.M
	iI = rG
c2:
	iJ = 0
	if iJ <= iI {
		goto c3
	}
	s = b
	t = iG
	q = e
	u = d
	v = ay
	w = c
	x = iJ
	y = 0
	goto d
c1:
	rH = m.Env.PyObject_SetItem(m, b, iH, ay)
	a = m.M
	iI = rH
	goto c2
c3:
	iK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iK {
		goto av
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iL
	if iL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
av:
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[257])))
	az = Fn9820(m, d, rJ, c, b)
	a = m.M
	if az == 0 {
		f = b
		g = 13
		h = e
		i = d
		j = c
		k = 0
		goto a
	}
	rK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	Fn9821(m, e, az)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iM {
		goto aw
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iN
	if iN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	iO = 0
	iP = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[226])))
	rM = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[257])))
	rN = m.Env.PyDict_SetItem(m, rL, rM, az)
	a = m.M
	if !(iO <= rN) {
		z = b
		A = 13
		B = d
		C = az
		D = c
		E = iO
		F = 0
		goto e
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iQ {
		goto ax
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iR
	if iR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ax:
	iS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iS {
		goto ay
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = iT
	if iT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ay:
	iU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iU {
		goto az
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iV
	if iV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iW {
		goto aA
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iX
	if iX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[249])))
	aA = Fn9813(m, rP)
	a = m.M
	if aA == 0 {
		l = 1
		n = 297
		goto b
	}
	rQ = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[336])))
	rR = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(rR)+72))
	if iZ == 0 {
		goto c4
	}
	rS = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, aA, iY)
	a = m.M
	aQ = rS
c5:
	if aQ != 0 {
		goto c6
	}
	cT = 0
	aZ = cT
	a0 = 297
	a1 = cT
	a2 = aA
	a3 = cT
	a4 = cT
	goto k
c4:
	rT = m.Env.PyObject_GetAttr(m, aA, iY)
	a = m.M
	aQ = rT
	goto c5
c6:
	i0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i0 {
		goto aB
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i1
	if i1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aQ
	i2 = 297
	i3 = 0
	H = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if H == 0 {
		i4 = 0
		aU = i4
		aV = i2
		aW = aQ
		aX = i4
		aY = i3
		goto h
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < i5 {
		goto aC
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = i6
	if i6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aC:
	i7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i7 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = i7 + 1
c7:
	r = Fn9814(m, H)
	a = m.M
	if r == 0 {
		aU = 0
		aV = i2
		aW = H
		aX = H
		aY = i3
		goto h
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i8 {
		goto aD
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = i9
	if i9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aD:
	J = Fn9815(m, r)
	a = m.M
	if J == 0 {
		dH = 0
		aZ = r
		a0 = 297
		a1 = dH
		a2 = H
		a3 = dH
		a4 = dH
		goto k
	}
	cU = 297
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[337])))
	rU = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[258])))
	o = Fn9816(m, J, r, jb, jb, rU)
	a = m.M
	if o == 0 {
		aU = r
		aV = cU
		aW = J
		aX = H
		aY = 0
		goto h
	}
	if r == H {
		goto c8
	}
	jc = 0
	rV = m.G1
	rW = m.Env.PyDict_SetItemString(m, o, rV+106098, H)
	a = m.M
	if !(jc <= rW) {
		z = r
		A = cU
		B = J
		C = o
		D = H
		E = jc
		F = 0
		goto e
	}
c8:
	jd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jd {
		goto aE
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = je
	if je != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aE:
	dI = 0
	bV = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[338])))
	rY = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[258])))
	rZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[226])))
	r0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[339])))
	aB = Fn9817(m, bV+834640, dI, rX, dI, rY, rZ, r0)
	a = m.M
	if aB != 0 {
		goto c9
	}
	kL = dI
	kM = 0
da:
	z = r
	A = 299
	B = J
	C = o
	D = kL
	E = kM
	F = 0
	goto e
c9:
	r1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	r2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r3 = m.G9
	r4 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[262])))
	if r2 != r3 {
		goto db
	}
	r5 = m.Env.PyDict_SetItem(m, o, jf, aB)
	a = m.M
	jg = r5
dc:
	jh = 0
	if jh <= jg {
		goto dd
	}
	kL = aB
	kM = jh
	goto da
db:
	r6 = m.Env.PyObject_SetItem(m, o, jf, aB)
	a = m.M
	jg = r6
	goto dc
dd:
	ji = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ji {
		goto aF
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jj
	if jj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aF:
	dJ = 0
	bW = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[340])))
	r8 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[258])))
	r9 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[226])))
	sa = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[341])))
	aC = Fn9817(m, bW+834656, dJ, r7, dJ, r8, r9, sa)
	a = m.M
	if aC != 0 {
		goto de
	}
	kJ = dJ
	kK = 0
df:
	z = r
	A = 305
	B = J
	C = o
	D = kJ
	E = kK
	F = 0
	goto e
de:
	sb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	sc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sd = m.G9
	se = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[342])))
	if sc != sd {
		goto dg
	}
	sf = m.Env.PyDict_SetItem(m, o, jk, aC)
	a = m.M
	jl = sf
dh:
	jm = 0
	if jm <= jl {
		goto di
	}
	kJ = aC
	kK = jm
	goto df
dg:
	sg = m.Env.PyObject_SetItem(m, o, jk, aC)
	a = m.M
	jl = sg
	goto dh
di:
	jn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jn {
		goto aG
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jo
	if jo != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aG:
	dK = 0
	bX = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[343])))
	si = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[258])))
	sj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[226])))
	sk = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[344])))
	aD = Fn9817(m, bX+834672, dK, sh, dK, si, sj, sk)
	a = m.M
	if aD != 0 {
		goto dj
	}
	kH = dK
	kI = 0
dk:
	z = r
	A = 308
	B = J
	C = o
	D = kH
	E = kI
	F = 0
	goto e
dj:
	sl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	sm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sn = m.G9
	so = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[265])))
	if sm != sn {
		goto dl
	}
	sp = m.Env.PyDict_SetItem(m, o, jp, aD)
	a = m.M
	jq = sp
dm:
	jr = 0
	if jr <= jq {
		goto dn
	}
	kH = aD
	kI = jr
	goto dk
dl:
	sq = m.Env.PyObject_SetItem(m, o, jp, aD)
	a = m.M
	jq = sq
	goto dm
dn:
	js = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < js {
		goto aH
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jt
	if jt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aH:
	dL = 0
	bY = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[345])))
	ss = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[258])))
	st = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[226])))
	su = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[346])))
	aE = Fn9817(m, bY+834688, dL, sr, dL, ss, st, su)
	a = m.M
	if aE != 0 {
		goto do
	}
	kF = dL
	kG = 0
dp:
	z = r
	A = 311
	B = J
	C = o
	D = kF
	E = kG
	F = 0
	goto e
do:
	sv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	sw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sx = m.G9
	sy = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[347])))
	if sw != sx {
		goto dq
	}
	sz = m.Env.PyDict_SetItem(m, o, ju, aE)
	a = m.M
	jv = sz
dr:
	jw = 0
	if jw <= jv {
		goto ds
	}
	kF = aE
	kG = jw
	goto dp
dq:
	sA = m.Env.PyObject_SetItem(m, o, ju, aE)
	a = m.M
	jv = sA
	goto dr
ds:
	jx = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jx {
		goto aI
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jy
	if jy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aI:
	dM = 0
	bZ = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[348])))
	sC = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[258])))
	sD = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[226])))
	sE = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[349])))
	aF = Fn9817(m, bZ+834704, dM, sB, dM, sC, sD, sE)
	a = m.M
	if aF != 0 {
		goto dt
	}
	kD = dM
	kE = 0
du:
	z = r
	A = 316
	B = J
	C = o
	D = kD
	E = kE
	F = 0
	goto e
dt:
	sF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	sG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sH = m.G9
	sI = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[350])))
	if sG != sH {
		goto dv
	}
	sJ = m.Env.PyDict_SetItem(m, o, jz, aF)
	a = m.M
	jA = sJ
dw:
	jB = 0
	if jB <= jA {
		goto dx
	}
	kD = aF
	kE = jB
	goto du
dv:
	sK = m.Env.PyObject_SetItem(m, o, jz, aF)
	a = m.M
	jA = sK
	goto dw
dx:
	jC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jC {
		goto aJ
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jD
	if jD != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aJ:
	dN = 0
	b0 = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[351])))
	sM = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[258])))
	sN = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[226])))
	sO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[352])))
	aG = Fn9817(m, b0+834720, dN, sL, dN, sM, sN, sO)
	a = m.M
	if aG != 0 {
		goto dy
	}
	kB = dN
	kC = 0
dz:
	z = r
	A = 319
	B = J
	C = o
	D = kB
	E = kC
	F = 0
	goto e
dy:
	sP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	sQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sR = m.G9
	sS = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[353])))
	if sQ != sR {
		goto dA
	}
	sT = m.Env.PyDict_SetItem(m, o, jE, aG)
	a = m.M
	jF = sT
dB:
	jG = 0
	if jG <= jF {
		goto dC
	}
	kB = aG
	kC = jG
	goto dz
dA:
	sU = m.Env.PyObject_SetItem(m, o, jE, aG)
	a = m.M
	jF = sU
	goto dB
dC:
	jH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jH {
		goto aK
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jI
	if jI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aK:
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[337])))
	aR = Fn9820(m, J, sW, r, o)
	a = m.M
	if aR == 0 {
		dO = 0
		z = r
		A = cU
		B = J
		C = o
		D = dO
		E = dO
		F = dO
		goto e
	}
	sX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	jJ = 0
	jK = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[226])))
	sZ = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[337])))
	s0 = m.Env.PyDict_SetItem(m, sY, sZ, aR)
	a = m.M
	if !(jJ <= s0) {
		z = r
		A = cU
		B = J
		C = o
		D = aR
		E = jJ
		F = 0
		goto e
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jL {
		goto aL
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jM
	if jM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aL:
	jN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jN {
		goto aM
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jO
	if jO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	jP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jP {
		goto aN
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jQ
	if jQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	jR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jR {
		goto aO
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jS
	if jS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aO:
	s1 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[337])))
	aH = Fn9813(m, s2)
	a = m.M
	if aH == 0 {
		l = 1
		n = 323
		goto b
	}
	s3 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[249])))
	aI = Fn9813(m, s4)
	a = m.M
	if aI != 0 {
		goto dD
	}
	kv = aH
	kw = 324
	kx = 0
dE:
	ky = 0
	cd = kv
	ce = kw
	cf = ky
	cg = kx
	ch = ky
	goto B
dF:
	kz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kz {
		goto g
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kA
	if kA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto g
dD:
	s5 = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[354])))
	s6 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(s6)+72))
	if jU == 0 {
		goto dG
	}
	s7 = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, aI, jT)
	a = m.M
	aS = s7
dH:
	if aS != 0 {
		goto dI
	}
	jV = 0
	aU = aH
	aV = 324
	aW = aI
	aX = jV
	aY = jV
	goto h
dG:
	s8 = m.Env.PyObject_GetAttr(m, aI, jT)
	a = m.M
	aS = s8
	goto dH
dI:
	jW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jW {
		goto aP
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jX
	if jX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = aS
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aH
	I = m.Env.PyTuple_FromArray(m, p+48, int32(2))
	a = m.M
	if I == 0 {
		jY = 0
		cd = aH
		ce = 323
		cf = aS
		cg = jY
		ch = jY
		goto B
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jZ {
		goto aQ
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = j0
	if j0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aQ:
	j1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < j1 {
		goto aR
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j2
	if j2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aR:
	j3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < j3 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = j3 + 1
dJ:
	cV = 323
	K = Fn9814(m, I)
	a = m.M
	if K == 0 {
		cW = 0
		z = cW
		A = cV
		B = I
		C = I
		D = cW
		E = cW
		F = cW
		goto e
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < j4 {
		goto aS
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = j5
	if j5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aS:
	j6 = 0
	W = Fn9815(m, K)
	a = m.M
	if W == 0 {
		aU = K
		aV = cV
		aW = I
		aX = 0
		aY = j6
		goto h
	}
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[355])))
	s9 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[258])))
	T = Fn9816(m, W, K, j8, j8, s9)
	a = m.M
	if T == 0 {
		j9 = 0
		z = K
		A = cV
		B = I
		C = W
		D = j9
		E = j6
		F = j9
		goto e
	}
	if K == I {
		goto dK
	}
	ka = 0
	ta = m.G1
	tb = m.Env.PyDict_SetItemString(m, T, ta+106098, I)
	a = m.M
	if !(ka <= tb) {
		z = K
		A = cV
		B = I
		C = W
		D = T
		E = ka
		F = 0
		goto e
	}
dK:
	kb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kb {
		goto aT
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kc
	if kc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aT:
	dP = 0
	b1 = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[356])))
	td = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[258])))
	te = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[226])))
	tf = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[357])))
	aJ = Fn9817(m, b1+834736, dP, tc, dP, td, te, tf)
	a = m.M
	if aJ == 0 {
		aZ = K
		a0 = 326
		a1 = W
		a2 = T
		a3 = 0
		a4 = dP
		goto k
	}
	tg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	th = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ti = m.G9
	tj = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[358])))
	if th != ti {
		goto dL
	}
	tk = m.Env.PyDict_SetItem(m, T, kd, aJ)
	a = m.M
	ke = tk
dM:
	kf = 0
	if kf <= ke {
		goto dN
	}
	z = K
	A = 326
	B = aJ
	C = W
	D = T
	E = kf
	F = 0
	goto e
dL:
	tl = m.Env.PyObject_SetItem(m, T, kd, aJ)
	a = m.M
	ke = tl
	goto dM
dN:
	kg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kg {
		goto aU
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kh
	if kh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aU:
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[355])))
	aT = Fn9820(m, W, tn, K, T)
	a = m.M
	if aT == 0 {
		ki = 0
		aZ = K
		a0 = 323
		a1 = W
		a2 = T
		a3 = ki
		a4 = ki
		goto k
	}
	to = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	kj = 0
	kk = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[226])))
	tq = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[355])))
	tr = m.Env.PyDict_SetItem(m, tp, tq, aT)
	a = m.M
	if !(kj <= tr) {
		z = K
		A = 323
		B = aT
		C = W
		D = T
		E = kj
		F = 0
		goto e
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kl {
		goto aV
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = km
	if km != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aV:
	kn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kn {
		goto aW
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ko
	if ko != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aW:
	kp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kp {
		goto aX
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kq
	if kq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aX:
	kr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kr {
		goto aY
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ks
	if ks != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aY:
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		goto c
	}
	kt = 0
	ku = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[226])))
	tt = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[359])))
	tu = m.Env.PyDict_SetItem(m, ts, tt, bl)
	a = m.M
	if kt <= tu {
		goto dF
	}
	kv = bl
	kw = 1
	kx = kt
	goto dE
a3:
	tC = m.Env.PyErr_Occurred(m)
	a = m.M
	if tC != 0 {
		goto g
	}
	tD = m.G1
	tE = m.G3
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	m.Env.PyErr_SetString(m, tF, tD+23443)
	a = m.M
	goto g
a5:
	lh = 0
	goto a6
}
func Fn11726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, cK, b, aF, z, aG, ag, aH, ah, aI, ai, aJ, aj, cL, cM, ak int32
	var aK, al, aL, am, aM, A, cN, cO, cP, an, cQ, cR, aN, aO, ao, ap int32
	var cS, aq, ar, r, s, cT, cU, cV, cW, aP, cX, w, c, d, aQ, aR int32
	var cY, cZ, c0, aS, c1, aT, as, c2, aU, aV, c3, c4, c5, c6, aW, c7 int32
	var aX, c8, c9, e, da, aY, at, db, dc, B, aZ, a0, a1, a2, a3, dd int32
	var de, C, D, a4, a5, a6, a7, df, dg, E, dh, F, di, dj, j, a8 int32
	var a9, dk, dl, dm, ba, G, bb, au, bc, bd, be, bf, bg, dn, do, k int32
	var bh, bi, dp, dq, av, H, bj, aw, bk, bl, bm, bn, bo, dr, bp, ds int32
	var bq, dt, du, n, dv, br, dw, bs, dx, dy, dz, dA, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, dB, bC, dC, bD, ax, dD, bE, bF, dE, dF, dG int32
	var dH, bG, dI, bH, dJ, dK, ay, dL, bI, dM, bJ, az, bK, bL, bM, dN int32
	var bN, dO, bO, dP, dQ, aA, f, bP, dR, I, aB, dS, dT, J, bQ, bR int32
	var bS, bT, dU, dV, bU, K, bV, bW, bX, bY, o, dW, bZ, dX, b0, dY int32
	var dZ, p, b1, b2, b3, b4, d0, b5, d1, b6, d2, d3, l, b7, b8, b9 int32
	var d4, d5, ca, L, cb, aC, cc, cd, ce, cf, cg, ch, aD, d6, d7, N int32
	var ci, cj, ck, cl, cm, cn, co, cp, O, P, Q, R, cq, cr, S, T int32
	var U, t, u, g, h, i, cs, V, W, v, ct, cu, X, Y, cv, cw int32
	var q, Z, cx, cy, aa, cz, cA, ab, cB, cC, x, ac, d8, d9, ea, ad int32
	var cD, cE, ae, cF, cG, af, cH, cI, cJ, y int32
	var eb, ec int64
	var ed, ee, ef float64
	_, _ = cP, ea
	aE = 0
	cK = m.G0
	b = cK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aF = m.G1
	eb = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ec
	if l3 == aE {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto w
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 6877
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 30796
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, A+124823, b)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	cJ = m.G1
	Fn11585(m, cJ+6833, 74, cJ+1119)
	a = m.M
	y = 0
g:
	m.G0 = b + 96
	return y
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad == 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cD {
		goto f
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cE
	if cE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 6877
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 30796
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ac+124823, b+32)
	a = m.M
	goto e
W:
	x = s + 2
	goto d
X:
	x = s + 3
	goto d
Y:
	x = l2 + ap
	goto d
h:
	cX = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aQ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[362])))
	if d == aQ {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = m.G36
	if aR != cY {
		goto Z
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = cZ & 1
A:
	if as != 0 {
		goto z
	}
	c2 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[363])))
	if d == aU {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c3 = m.G36
	if aV != c3 {
		goto aa
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c4&-6 != 8 {
		goto ab
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = base.B2i32(c5 == 1)
C:
	if ax != 0 {
		goto B
	}
ab:
	dD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[364])))
	if d == bE {
		goto D
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dE = m.G36
	if bF != dE {
		goto ac
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dF&-6 != 8 {
		goto ad
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = base.B2i32(dG == 2)
E:
	if az != 0 {
		goto D
	}
ad:
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		o = bK
		goto o
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	o = bM
o:
	dW = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[365])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if b0 == 0 {
		goto ae
	}
	dY = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	p = dY
af:
	if p != 0 {
		goto ag
	}
	b8 = 100
ah:
	g = o
	h = 0
	i = b8
a:
	cs = m.G1
	Fn11585(m, cs+6833, i, cs+1119)
	a = m.M
	V = 0
	W = g
	v = h
F:
	if v == 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	if W == 0 {
		q = V
		goto q
	}
	X = V
	Y = W
ai:
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		q = X
		goto q
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		q = X
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	q = X
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z == 0 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cx {
		goto r
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cy
	if cy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto s
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		y = q
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cB {
		y = q
		goto g
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cC
	if cC != 0 {
		y = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	y = q
	goto g
G:
	aN = 3
	aO = l2 & aN
	if aO == aN {
		ar = l2
		goto aj
	}
	ao = b + 80 + l2<<2
	ap = 0
ak:
	cS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cS == 0 {
		goto Y
	}
	aq = ap + 1
	if aO^aq != 3 {
		ao = ao + 4
		ap = aq
		goto ak
	}
	ar = l2 + aq
aj:
	if uint32(l2) < 3 {
		goto h
	}
	r = b + 80 + ar<<2
	s = ar
al:
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	if cT == 0 {
		x = s
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cU != 0 {
		goto am
	}
	x = s + 1
	goto d
T:
	an = 0
	cQ = m.G1
	cR = Fn11713(m, l3, aG, b+64, an, b+80, l2, z, cQ+6877, an)
	a = m.M
	if cR < an {
		goto e
	}
	goto G
w:
	if l2 != 3 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aM + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	goto h
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = 0
	cL = m.G1
	cM = Fn11713(m, l3, aG, b+64, aj, b+80, l2, z, cL+6877, aj)
	a = m.M
	if cM < aj {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto G
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	goto x
U:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	goto y
am:
	cV = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cV == 0 {
		goto W
	}
	cW = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cW == 0 {
		goto X
	}
	aP = s + 4
	if aP != 3 {
		r = r + 16
		s = aP
		goto al
	}
	goto h
b:
	g = 0
	h = t
	i = u
	goto a
i:
	g = U
	h = S
	i = T
	goto a
H:
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		S = O
		T = Q
		U = R
		goto i
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cr
	if cr != 0 {
		S = O
		T = Q
		U = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	S = O
	T = Q
	U = R
	goto i
I:
	bP = m.G5
	if f == bP {
		o = bP
		goto o
	}
	dR = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if w != dR {
		goto at
	}
	if 1073741823 < I {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
au:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	J = m.Env.PyObject_VectorcallMethod(m, dT, b+64, int32(-2147483647), aB)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto J
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if J != 0 {
		goto av
	}
	g = f
	h = aB
	i = 96
	goto a
D:
	dN = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[367])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bO == 0 {
		goto aw
	}
	dP = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	aA = dP
ax:
	if aA != 0 {
		f = aA
		goto I
	}
	t = 0
	u = 91
	goto b
ac:
	dL = m.G35
	if bF != dL {
		goto ay
	}
	ef = *(*float64)(unsafe.Add(a, uint32(d)+8))
	az = base.F64_eq(ef, float64(2))
	goto E
B:
	dH = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[368])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bH == 0 {
		goto az
	}
	dJ = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	ay = dJ
aA:
	if ay != 0 {
		f = ay
		goto I
	}
	t = 0
	u = 89
	goto b
aa:
	dB = m.G35
	if aV != dB {
		goto aB
	}
	ee = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ax = base.F64_eq(ee, float64(1))
	goto C
z:
	c6 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[369])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if aX == 0 {
		goto aC
	}
	c8 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	e = c8
aD:
	if e != 0 {
		goto aE
	}
	t = 0
	u = 76
	goto b
Z:
	c0 = m.G35
	if aR == c0 {
		ed = *(*float64)(unsafe.Add(a, uint32(d)+8))
		as = base.F64_eq(ed, float64(0))
		goto A
	}
	aS = 0
	c1 = m.Env.PyObject_RichCompare(m, d, aQ, int32(2))
	a = m.M
	aT = Fn11724(m, c1)
	a = m.M
	if aS <= aT {
		as = aT
		goto A
	}
	t = aS
	u = 75
	goto b
aC:
	c9 = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	e = c9
	goto aD
aE:
	da = m.G5
	if e == da {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aY + 1
aF:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	B = m.Env.PyObject_VectorcallMethod(m, dc, b+64, int32(-2147483647), at)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto K
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if B != 0 {
		goto aG
	}
	g = at
	h = e
	i = 78
	goto a
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = 0
	D = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483646), C)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto L
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if D != 0 {
		goto aI
	}
	g = C
	h = e
	i = 79
	goto a
aG:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto j
aI:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto M
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	df = m.G5
	dg = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[372])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if w != df {
		goto aJ
	}
	if F == 0 {
		goto aK
	}
	di = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	j = di
aL:
	a8 = 81
	if j == 0 {
		g = C
		h = e
		i = a8
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a9 + 1
aM:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ba = 0
	G = m.Env.PyObject_VectorcallMethod(m, dm, b+64, int32(-2147483646), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto t
	}
	au = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		bd = au
		goto aN
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc
aN:
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if G == 0 {
		g = ba
		h = e
		i = a8
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg == 0 {
		bx = G
		goto N
	}
k:
	by = 0
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		V = bz
		W = by
		v = e
		goto F
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	V = bB
	W = by
	v = e
	goto F
N:
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto k
aJ:
	if F == 0 {
		goto aO
	}
	dn = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	k = dn
aP:
	bh = 83
	if k == 0 {
		g = C
		h = e
		i = bh
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bi + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	av = 0
	H = m.Env.PyObject_VectorcallMethod(m, dq, b+64, int32(-2147483646), av)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto u
	}
	aw = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		bl = aw
		goto aR
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk
aR:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if H == 0 {
		g = av
		h = e
		i = bh
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	dr = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[372])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bq == 0 {
		goto aS
	}
	dt = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	n = dt
aT:
	if n != 0 {
		goto aU
	}
	g = av
	h = e
	i = 86
	goto a
aK:
	dj = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	j = dj
	goto aL
aO:
	do = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	k = do
	goto aP
aS:
	du = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	n = du
	goto aT
aU:
	dv = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[375])))
	dw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dw)+76))
	if bs == 0 {
		goto aV
	}
	dx = m.G30
	dy = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, n, br, dx)
	a = m.M
	bt = dy
aW:
	bu = 0
	if bu <= bt {
		goto aX
	}
	O = e
	P = n
	Q = 86
	R = bu
	goto H
aV:
	dz = m.G30
	dA = m.Env.PyObject_SetAttr(m, n, br, dz)
	a = m.M
	bt = dA
	goto aW
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto k
	}
	bx = n
	goto N
aB:
	bC = 0
	dC = m.Env.PyObject_RichCompare(m, d, aU, int32(2))
	a = m.M
	bD = Fn11724(m, dC)
	a = m.M
	if bC <= bD {
		ax = bD
		goto C
	}
	t = bC
	u = 88
	goto b
az:
	dK = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	ay = dK
	goto aA
ay:
	bI = 0
	dM = m.Env.PyObject_RichCompare(m, d, bE, int32(2))
	a = m.M
	bJ = Fn11724(m, dM)
	a = m.M
	if bI <= bJ {
		az = bJ
		goto E
	}
	t = bI
	u = 90
	goto b
aw:
	dQ = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	aA = dQ
	goto ax
c:
	o = f
	goto o
at:
	if 1073741823 < I {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bU = 0
	K = m.Env.PyObject_VectorcallMethod(m, dV, b+64, int32(-2147483646), bU)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto P
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	if K != 0 {
		goto aZ
	}
	g = f
	h = bU
	i = 98
	goto a
av:
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
aZ:
	bX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bX {
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bY
	if bY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
ae:
	dZ = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	p = dZ
	goto af
l:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
a0:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = m.Env.PyObject_VectorcallMethod(m, d7, b+64, int32(-2147483647), aD)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto Q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if N != 0 {
		goto a1
	}
	g = o
	h = aD
	i = 102
	goto a
a2:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b9 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	ca = 0
	L = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483646), ca)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto v
	}
	aC = cb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		cd = aC
		goto a4
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto v
	}
	cd = cc
a4:
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if L == 0 {
		S = ca
		T = b7
		U = o
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto l
ag:
	b1 = 0
	b2 = m.Env.PySequence_Contains(m, p, d)
	a = m.M
	if !(b1 <= b2) {
		O = b1
		P = p
		Q = 100
		R = o
		goto H
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	if b2 != 1 {
		goto l
	}
	d0 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[365])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if b6 == 0 {
		goto a5
	}
	d2 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	l = d2
a6:
	b7 = 101
	if l != 0 {
		goto a2
	}
	b8 = b7
	goto ah
a5:
	d3 = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	l = d3
	goto a6
a1:
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ck {
		goto S
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cl
	if cl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		cp = cm
		goto a7
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	cp = co
a7:
	X = cp
	Y = o
	goto ai
}
func Fn12480(m *base.Module, l0 int32) int32 {
	a := m.M
	var j1, r, j2, cQ, j3, j4, j5, cR, cS, bS, b7, cT, cU, cV, cW, cX int32
	var cY, b8, j6, j7, j8, j9, b9, cZ, ca, c0, ka, c1, cb, kb, c2, kc int32
	var c3, c4, c5, c6, c7, c8, c9, cc, X, a6, da, db, cd, kd, ke, aX int32
	var bT, aI, kf, kg, dc, dd, kh, de, df, ce, a7, ki, kj, cf, bU, cg int32
	var ch, bV, bW, ci, cj, bX, ck, kk, kl, dg, dh, bY, km, bZ, di, dj int32
	var kn, dk, dl, cl, b0, dm, ko, dn, do, cm, cn, dp, dq, dr, ds, dt int32
	var co, b1, kp, kq, kr, du, a8, ks, dv, kt, dw, ku, dx, dy, kv, a9 int32
	var ba, dz, dA, dB, dC, dD, kw, dE, kx, ky, kz, dF, bb, dG, dH, dI int32
	var dJ, kA, kB, dK, kC, kD, kE, kF, cp, kG, kH, kI, kJ, cq, kK, kL int32
	var dL, kM, kN, kO, kP, kQ, kR, aJ, cr, kS, kT, kU, kV, b2, kW, dM int32
	var kX, kY, k, kZ, k0, dN, dO, dP, k1, k2, dQ, cs, dR, bc, k3, k4 int32
	var k5, k6, ac, k7, k8, ct, dS, k9, la, lb, dT, lc, ld, dU, dV, dW int32
	var dX, dY, bd, le, lf, lg, lh, ad, li, lj, cu, dZ, lk, ll, lm, d0 int32
	var ln, lo, d1, d2, d3, d4, d5, be, lp, lq, lr, ls, ai, lt, lu, lv int32
	var lw, d6, lx, ly, d7, d8, d9, ea, eb, bf, lz, lA, lB, lC, aj, lD int32
	var lE, lF, lG, ec, lH, lI, ed, ee, ef, eg, eh, bg, lJ, lK, lL, lM int32
	var ak, lN, lO, lP, lQ, ei, lR, lS, ej, ek, el, em, en, bh, lT, lU int32
	var lV, lW, al, lX, lY, lZ, l1, eo, l2, l3, ep, eq, er, es, et, l4 int32
	var l5, eu, l6, aK, l7, ev, ew, l8, l9, ma, ex, ey, ez, eA, mb, mc int32
	var aY, eB, eC, P, eD, eE, eF, eG, y, eH, eI, Q, b3, cv, eJ, md int32
	var me, q, eK, mf, mg, eL, eM, mh, mi, eN, eO, eP, mj, mk, eQ, cw int32
	var bi, ml, mm, mn, mo, am, mp, mq, mr, ms, eR, mt, mu, eS, eT, eU int32
	var eV, bj, mv, mw, mx, my, an, eW, mz, mA, mB, mC, eX, mD, mE, eY int32
	var eZ, e0, e1, bk, mF, mG, mH, mI, ao, e2, mJ, mK, mL, mM, e3, mN int32
	var mO, e4, e5, e6, e7, mP, mQ, aL, mR, e8, e9, mS, mT, mU, fa, fb int32
	var fc, fd, fe, ff, fg, fh, mV, mW, aZ, R, fi, fj, fk, fl, b4, o int32
	var fm, fn, fo, s, fp, cx, fq, mX, mY, c, fr, mZ, m0, fs, ft, m1 int32
	var m2, fu, fv, fw, m3, m4, fx, cy, bl, m5, m6, m7, m8, ae, m9, na int32
	var cz, fy, nb, nc, nd, fz, ne, nf, fA, fB, fC, fD, bm, ng, nh, ni int32
	var nj, ap, nk, nl, nm, nn, fE, no, np, fF, fG, fH, fI, bn, nq, nr int32
	var ns, nt, aq, nu, nv, nw, nx, fJ, ny, nz, fK, fL, fM, fN, bo, nA int32
	var nB, nC, nD, ar, nE, nF, nG, nH, fO, nI, nJ, fP, fQ, fR, fS, bp int32
	var nK, nL, nM, nN, as, nO, nP, nQ, nR, fT, nS, nT, fU, fV, fW, fX int32
	var bq, nU, nV, nW, nX, at, nY, nZ, n0, n1, fY, n2, n3, fZ, f0, f1 int32
	var f2, br, n4, n5, n6, n7, au, n8, n9, oa, ob, f3, oc, od, f4, f5 int32
	var f6, f7, bs, oe, of, og, oh, av, oi, oj, ok, ol, f8, om, on, f9 int32
	var ga, gb, gc, oo, op, aM, oq, gd, ge, or, os, ot, gf, gg, gh, gi int32
	var gj, gk, gl, gm, ou, ov, aN, ow, ox, a0, S, gn, gp, gq, gr, gs int32
	var cA, Y, gt, gu, gv, gw, aa, cB, gx, oy, oz, Z, gy, oA, oB, gz int32
	var gA, oC, oD, gB, gC, gD, oE, oF, gE, cC, gF, oG, oH, aO, oI, gG int32
	var gH, oJ, oK, oL, gI, gJ, gK, gL, gM, gN, gO, gP, oM, oN, a1, T int32
	var gQ, gR, gS, O, gT, gU, gV, W, gW, cD, gX, oO, oP, v, gY, oQ int32
	var oR, gZ, g0, oS, oT, g1, g2, g3, oU, oV, g4, cE, g5, bt, oW, oX int32
	var oY, oZ, af, o0, o1, cF, g6, o2, o3, o4, g7, o5, o6, g8, g9, ha int32
	var hb, hc, bu, o7, o8, o9, pa, aw, pb, pc, pd, pe, hd, pf, pg, he int32
	var hf, hg, hh, ph, pi, aP, hi, pj, hj, hk, pk, pl, pm, hl, hm, hn int32
	var ho, hp, hq, hr, hs, pn, po, a2, ht, hu, U, hv, hw, hx, t, hy int32
	var hz, w, hA, hB, hC, hD, pp, j, hE, pq, pr, hF, hG, ps, pt, hH int32
	var hI, hJ, pu, pv, hK, cG, hL, bv, pw, px, py, pz, ax, pA, pB, pC int32
	var pD, hM, pE, pF, hN, hO, hP, hQ, hR, bw, pG, pH, pI, pJ, ay, pK int32
	var pL, pM, pN, hS, pO, pP, hT, hU, hV, hW, hX, bx, pQ, pR, pS, pT int32
	var az, pU, pV, pW, pX, hY, pY, pZ, hZ, h0, h1, h2, h3, by, p0, p1 int32
	var p2, p3, aA, p4, p5, p6, p7, h4, p8, p9, h5, h6, h7, h8, h9, bz int32
	var qa, qb, qc, qd, aB, qe, qf, qg, qh, ia, qi, qj, ib, ic, id, ie int32
	var ig, bA, qk, ql, qm, qn, aC, qo, qp, qq, qr, ih, qs, qt, ii, ij int32
	var ik, il, qu, qv, aQ, im, qw, in, io, qx, qy, qz, ip, iq, ir, is int32
	var it, iu, iv, iw, qA, qB, a3, V, ix, iy, iz, b5, p, iA, iB, iC int32
	var u, iD, cH, iE, qC, qD, i, iF, qE, qF, iG, iH, iI, x, qG, qH int32
	var iJ, iK, iL, qI, qJ, iM, cI, iN, bB, qK, qL, qM, qN, ab, qO, qP int32
	var qQ, cJ, iO, qR, qS, qT, iP, qU, qV, iQ, iR, iS, iT, bC, qW, qX int32
	var qY, qZ, aD, q0, q1, q2, q3, iU, q4, q5, iV, iW, iX, iY, bD, q6 int32
	var q7, q8, q9, aE, ra, rb, rc, rd, iZ, re, rf, i0, i1, i2, i3, bE int32
	var rg, rh, ri, rj, aF, rk, rl, rm, rn, i4, ro, rp, i5, i6, i7, i8 int32
	var bF, rq, rr, rs, rt, ag, ru, rv, cK, i9, rw, rx, ry, ja, rz, rA int32
	var jb, jc, jd, je, bG, rB, rC, rD, rE, ah, rF, rG, cL, jf, rH, rI int32
	var rJ, jg, rK, rL, jh, ji, jj, jk, bH, rM, rN, rO, rP, aG, rQ, rR int32
	var rS, rT, jl, rU, rV, jm, jn, jo, rW, rX, aH, rY, jp, jq, jr, rZ int32
	var r0, r1, js, jt, ju, jv, jw, jx, jy, jz, a4, jA, jB, r2, r3, r4 int32
	var jC, jD, jE, jF, jG, jH, a5, jI, J, K, L, N, z, A, B, C int32
	var D, d, b, e, f, g, h, jJ, jK, E, F, G, H, I, jL, jM int32
	var bI, bJ, bK, bL, aR, aS, aT, aU, jN, jO, bM, bN, bO, bP, bQ, bR int32
	var jP, jQ, aV, aW, jR, jS, jT, r5, r6, r7, cM, cN, jU, jV, l, n int32
	var r8, jW, r9, sa, cO, jX, b6, sb, jY, jZ, sc, sd, se, sf, sg, sh int32
	var j0, cP int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ka, k7, li, lt, lD, lN, lX, l7, mp, mz, mJ, mR, m9, nk, nu, nE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nO, nY, n8, oi, oq, oI, o0, pb, pj, pA, pK, pU, p4, qe, qo, qw
	_, _, _, _, _, _, _, _, _ = qO, qP, q0, ra, rk, ru, rF, rQ, rY
	j1 = m.G0
	r = j1 - 256
	m.G0 = r
	j2 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[378])))
	if cQ == 0 {
		goto aX
	}
	if cQ != l0 {
		goto aY
	}
	cP = 0
n:
	m.G0 = r + 256
	return cP
aX:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cR {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cR + 1
aZ:
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[378]))) = l0
	bS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[379]))) = bS
	b7 = 0
	if bS != 0 {
		goto a0
	}
	l = b7
	n = 1
b:
	r8 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[378])))
	if jW == 0 {
		goto a1
	}
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[379])))
	if l^1|base.B2i32(sa == 0) != 0 {
		b6 = jW
		goto a2
	}
	cO = m.G1
	Fn12493(m, cO+20928, n, cO+874)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[378])))
	if jX == 0 {
		goto g
	}
	b6 = jX
a2:
	sb = m.G1
	*(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[378]))) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jY {
		goto g
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jZ
	if jZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
g:
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[378])))
	if sh != 0 {
		goto a3
	}
	j0 = -1
a4:
	cP = j0
	goto n
aY:
	j3 = m.G1
	j4 = m.G6
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	m.Env.PyErr_SetString(m, j5, j3+119252)
	a = m.M
	cP = -1
	goto n
a0:
	cT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cT {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cT + 1
a5:
	cU = m.G1
	cV = m.Env.PyImport_AddModuleRef(m, cU+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[380]))) = cV
	if cV == 0 {
		l = b7
		n = 1
		goto b
	}
	cW = m.G1
	cX = m.Env.PyImport_AddModuleRef(m, cW+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[381]))) = cX
	if cX == 0 {
		l = b7
		n = 1
		goto b
	}
	cY = 0
	b8 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[378])))
	j7 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[380])))
	j8 = m.Env.PyObject_SetAttrString(m, j6, b8+106005, j7)
	a = m.M
	if !(cY <= j8) {
		l = cY
		n = 1
		goto b
	}
	j9 = m.G7
	b9 = *(*int32)(unsafe.Add(a, uint32(j9)))
	if b9&-65536 == 51314688 {
		goto a6
	}
	cZ = 16
	*(*int32)(unsafe.Add(a, uint32(r+32))) = int32(uint32(b9) >> 24)
	*(*int32)(unsafe.Add(a, uint32(r+36))) = int32(uint32(b9)>>(uint(cZ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 64424509443
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ca + 20933
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = ca + 61814
	c0 = r + 48
	ka = m.Env.PyOS_snprintf(m, c0, int32(200), ca+92658, r+cZ)
	a = m.M
	c1 = 1
	cb = 0
	kb = m.Env.PyErr_WarnEx(m, cb, c0, c1)
	a = m.M
	if kb < cb {
		l = cb
		n = c1
		goto b
	}
a6:
	c2 = 0
	kc = m.G1
	c3 = m.Env.PyTuple_New(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[382]))) = c3
	if c3 == 0 {
		l = c2
		n = 1
		goto b
	}
	c4 = 0
	c5 = m.G1
	c6 = m.Env.PyBytes_FromStringAndSize(m, c5+125401, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[383]))) = c6
	if c6 == 0 {
		l = c4
		n = 1
		goto b
	}
	c7 = 0
	c8 = m.G1
	c9 = m.Env.PyUnicode_FromStringAndSize(m, c8+125401, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[384]))) = c9
	if c9 == 0 {
		l = c7
		n = 1
		goto b
	}
	cc = 0
	X = m.Env.PyBytes_FromStringAndSize(m, cc, int32(4158))
	a = m.M
	if X == cc {
		l = cc
		n = 1
		goto b
	}
	a6 = X + 16
	da = 0
	db = da
	cd = da
a7:
	kd = m.G1
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(kd+570560+cd))))
	aX = db
	bT = ke | 65280
	aI = cd + 1
a8:
	if bT&1 == 0 {
		goto a9
	}
	kf = m.G1
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(kf+570560+aI))))
	*(*uint8)(unsafe.Add(a, uint32(a6+aX))) = uint8(kg)
	dc = 1
	bV = aX + dc
	bW = aI + dc
ba:
	if 4158 <= uint32(bV) {
		goto bb
	}
	if bT&512 == 0 {
		db = bV
		cd = bW
		goto a7
	}
	aX = bV
	bT = int32(uint32(bT) >> 1)
	aI = bW
	goto a8
bb:
	if bW != 2213 {
		goto bc
	}
	ci = 0
	cj = ci
	bX = ci
	ck = ci
bd:
	kk = m.G1
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(kk+569952+bX))))
	dg = kl & 1023
	dh = 0
	bY = m.Env.PyUnicode_DecodeUTF8(m, a6+cj, dg, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = bY
	if bY == dh {
		bZ = bY
		goto o
	}
	if uint32(ck) < 13 {
		bZ = bY
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, r+48)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(r)+48))
	bZ = km
o:
	if bZ != 0 {
		goto be
	}
	di = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < di {
		goto p
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dj
	if dj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	l = 0
	n = 1
	goto b
a9:
	dd = aI + 2
	kh = m.G1
	de = kh + 570560 + aI
	df = int32(*(*int8)(unsafe.Add(a, uint32(de))))
	ce = df & 255
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(de+1))))
	if df <= -1 {
		goto bf
	}
	cf = dd
	bU = a7
	cg = ce
q:
	ch = bU + 3
	if ch == 0 {
		goto bg
	}
	base.MemoryCopy(m, a6+aX, a6+(aX-(cg+bU))+-3, ch)
bg:
	bV = ch + aX
	bW = cf
	goto ba
bf:
	if !(base.I32_extend8_s(a7) < 0) {
		cf = dd
		bU = a7 & 31
		cg = a7<<2&384 + ce
		goto q
	}
	ki = m.G1
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ki+570560+aI+2))))
	cf = aI + 3
	bU = kj
	cg = a7<<7&16256 + ce
	goto q
bc:
	r5 = m.G1
	r6 = m.G6
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	m.Env.PyErr_SetString(m, r7, r5+90949)
	a = m.M
	cM = 1
	cN = 0
	jU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jU {
		l = cN
		n = cM
		goto b
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jV
	if jV != 0 {
		l = cN
		n = cM
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	l = cN
	n = cM
	goto b
bh:
	cl = dk
	b0 = -80
bi:
	dm = m.G1
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(dm+570480+b0+80))))
	dn = ko & 127
	do = m.Env.PyBytes_FromStringAndSize(m, a6+cl, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm+1007444+b0+840))) = do
	if do != 0 {
		goto bj
	}
	cm = 1
	cn = 0
	dp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dp {
		l = cn
		n = cm
		goto b
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dq
	if dq != 0 {
		l = cn
		n = cm
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	l = cn
	n = cm
	goto b
be:
	kn = m.G1
	*(*int32)(unsafe.Add(a, uint32(kn+1007444+bX+236))) = bZ
	dk = cj + dg
	dl = ck + 1
	if dl != 131 {
		cj = dk
		bX = bX + 4
		ck = dl
		goto bd
	}
	goto bh
bk:
	ds = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ds {
		goto r
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dt
	if dt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	co = 236
bl:
	b1 = 1
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp+1007444+co)))
	kr = m.Env.PyObject_Hash(m, kq)
	a = m.M
	if kr == -1 {
		goto bm
	}
	du = co + 4
	if du == 840 {
		goto bn
	}
	co = du
	goto bl
bj:
	dr = b0 + 4
	if dr != 0 {
		cl = cl + dn
		b0 = dr
		goto bi
	}
	goto bk
bn:
	a8 = 0
	ks = m.G1
	dv = m.Env.PyLong_FromLong(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[385]))) = dv
	if dv == a8 {
		l = a8
		n = b1
		goto b
	}
	kt = m.G1
	dw = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[386]))) = dw
	if dw == 0 {
		l = a8
		n = b1
		goto b
	}
	ku = m.G1
	dx = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[387]))) = dx
	if dx == 0 {
		l = a8
		n = b1
		goto b
	}
	dy = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dy == 0 {
		goto i
	}
	kv = m.G1
	a9 = m.Env.PyUnicode_FromStringAndSize(m, kv+114226, int32(9))
	a = m.M
	if a9 == 0 {
		goto i
	}
	ba = m.Env.PyObject_GetItem(m, dy, a9)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dz {
		goto s
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dA
	if dA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
s:
	if ba == 0 {
		goto i
	}
	dB = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dC {
		goto t
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dD
	if dD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
t:
	if dB == -1 {
		goto i
	}
	kw = m.G1
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[388]))) = dB
bo:
	kz = m.G8
	*(*int32)(unsafe.Add(a, uint32(r))) = kz
	dF = 1
	bb = m.Env.PyTuple_Pack(m, dF, r)
	a = m.M
	if bb == 0 {
		goto bp
	}
	dG = m.G1
	dH = Fn12481(m, 0, dG+879232, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[389]))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dI {
		dK = dH
		goto bq
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dJ
	if dJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
br:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[389])))
	dK = kB
bq:
	if dK != 0 {
		goto u
	}
bp:
	kC = m.Env.PyErr_Occurred(m)
	a = m.M
	if kC == 0 {
		goto u
	}
	l = dF
	n = 1
	goto b
bm:
	l = 0
	n = b1
	goto b
i:
	dE = 1
	kx = m.G1
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[388]))) = dE
	ky = m.Env.PyErr_Occurred(m)
	a = m.M
	if ky == 0 {
		goto bo
	}
	l = dE
	n = 1
	goto b
u:
	kD = m.Env.PyErr_Occurred(m)
	a = m.M
	if kD != 0 {
		goto f
	}
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[390])))
	if kF == 0 {
		goto bs
	}
	cp = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[378])))
	kH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[391])))
	kI = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[392])))
	kJ = m.Env.PyObject_SetAttr(m, kG, kH, kI)
	a = m.M
	if kJ < 0 {
		goto f
	}
bs:
	cq = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cq == 0 {
		goto f
	}
	kK = m.G1
	kL = m.Env.PyDict_GetItemString(m, cq, kK+20933)
	a = m.M
	if kL != 0 {
		goto bt
	}
	dL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[378])))
	kN = m.Env.PyDict_SetItemString(m, cq, dL+20933, kM)
	a = m.M
	if kN < 0 {
		goto f
	}
bt:
	kO = Fn12482(m)
	a = m.M
	if kO < 0 {
		goto f
	}
	kP = Fn12483(m)
	a = m.M
	if kP < 0 {
		goto f
	}
	kQ = Fn12484(m)
	a = m.M
	if kQ < 0 {
		goto f
	}
	kR = Fn12485(m)
	a = m.M
	if kR < 0 {
		goto f
	}
	aJ = 1
	cr = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[379])))
	kT = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[393])))
	kU = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[394])))
	kV = m.Env.PyDict_SetItem(m, kS, kT, kU)
	a = m.M
	if 0 <= kV {
		goto bu
	}
	l = aJ
	n = 3
	goto b
f:
	jT = 1
	l = jT
	n = jT
	goto b
bu:
	b2 = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[382])))
	dM = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[395])))
	kX = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[396])))
	kY = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[397])))
	k = Fn12486(m, 0, kW, dM, dM, kX, kY)
	a = m.M
	if k == 0 {
		l = aJ
		n = 9
		goto b
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	k0 = m.G9
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[398])))
	dP = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[399])))
	if kZ != k0 {
		goto bv
	}
	k1 = m.Env.PyDict_SetItem(m, k, dP, dO)
	a = m.M
	dQ = k1
bw:
	cs = 0
	if cs <= dQ {
		goto bx
	}
	J = 12
	K = k
	L = cs
	N = 0
d:
	z = J
	A = K
	B = L
	C = N
	D = 0
c:
	d = z
	b = A
	e = B
	f = C
	g = D
	h = 0
a:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jJ {
		goto v
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = jK
	if jK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	if e == 0 {
		bI = d
		bJ = f
		bK = g
		bL = h
		goto k
	}
	E = d
	F = e
	G = f
	H = g
	I = h
e:
	jL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jL {
		bI = E
		bJ = G
		bK = H
		bL = I
		goto k
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jM
	if jM != 0 {
		bI = E
		bJ = G
		bK = H
		bL = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bI = E
	bJ = G
	bK = H
	bL = I
k:
	if bJ == 0 {
		bM = bI
		bN = bK
		bO = bL
		goto l
	}
	aR = bI
	aS = bJ
	aT = bK
	aU = bL
j:
	jN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jN {
		bM = aR
		bN = aT
		bO = aU
		goto l
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jO
	if jO != 0 {
		bM = aR
		bN = aT
		bO = aU
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	bM = aR
	bN = aT
	bO = aU
l:
	if bN == 0 {
		aV = bM
		aW = bO
		goto m
	}
	bP = bM
	bQ = bN
	bR = bO
w:
	jP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jP {
		aV = bP
		aW = bR
		goto m
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jQ
	if jQ != 0 {
		aV = bP
		aW = bR
		goto m
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	aV = bP
	aW = bR
m:
	if aW == 0 {
		l = aJ
		n = aV
		goto b
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jR {
		l = aJ
		n = aV
		goto b
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jS
	if jS != 0 {
		l = aJ
		n = aV
		goto b
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	l = aJ
	n = aV
	goto b
bv:
	k2 = m.Env.PyObject_SetItem(m, k, dP, dO)
	a = m.M
	dQ = k2
	goto bw
bx:
	dR = 14
	bc = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[400])))
	k4 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[396])))
	k5 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[379])))
	k6 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[401])))
	ac = Fn12487(m, bc+878720, k3, k4, k5, k6)
	a = m.M
	if ac == 0 {
		J = dR
		K = k
		L = cs
		N = 0
		goto d
	}
	k7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	k8 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = ct
	dS = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dS {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dS + 1
by:
	k9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	la = m.G9
	lb = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[403])))
	if k9 != la {
		goto bz
	}
	lc = m.Env.PyDict_SetItem(m, k, dT, ac)
	a = m.M
	dU = lc
bA:
	dV = 0
	if dV <= dU {
		goto bB
	}
	J = dR
	K = k
	L = ac
	N = dV
	goto d
bz:
	ld = m.Env.PyObject_SetItem(m, k, dT, ac)
	a = m.M
	dU = ld
	goto bA
bB:
	dW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dW {
		goto x
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dX
	if dX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	dY = 19
	bd = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[404])))
	lf = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[396])))
	lg = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[379])))
	lh = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[405])))
	ad = Fn12487(m, bd+878736, le, lf, lg, lh)
	a = m.M
	if ad == 0 {
		a5 = dY
		goto h
	}
	li = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	lj = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = cu
	dZ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dZ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dZ + 1
bC:
	lk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ll = m.G9
	lm = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[406])))
	if lk != ll {
		goto bD
	}
	ln = m.Env.PyDict_SetItem(m, k, d0, ad)
	a = m.M
	d1 = ln
bE:
	d2 = 0
	if d1 < d2 {
		J = dY
		K = k
		L = ad
		N = d2
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d3 {
		goto y
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d4
	if d4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	d5 = 23
	be = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[407])))
	lq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[396])))
	lr = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[379])))
	ls = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[408])))
	ai = Fn12487(m, be+878752, lp, lq, lr, ls)
	a = m.M
	if ai == 0 {
		a5 = d5
		goto h
	}
	lt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	lu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lv = m.G9
	lw = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[409])))
	if lu != lv {
		goto bF
	}
	lx = m.Env.PyDict_SetItem(m, k, d6, ai)
	a = m.M
	d7 = lx
bG:
	d8 = 0
	if d7 < d8 {
		J = d5
		K = k
		L = ai
		N = d8
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d9 {
		goto z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ea
	if ea != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
z:
	eb = 27
	bf = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[410])))
	lA = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[396])))
	lB = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[379])))
	lC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[411])))
	aj = Fn12487(m, bf+878768, lz, lA, lB, lC)
	a = m.M
	if aj == 0 {
		a5 = eb
		goto h
	}
	lD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lF = m.G9
	lG = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[412])))
	if lE != lF {
		goto bH
	}
	lH = m.Env.PyDict_SetItem(m, k, ec, aj)
	a = m.M
	ed = lH
bI:
	ee = 0
	if ed < ee {
		J = eb
		K = k
		L = aj
		N = ee
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ef {
		goto A
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eg
	if eg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	eh = 37
	bg = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[413])))
	lK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[396])))
	lL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[379])))
	lM = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[414])))
	ak = Fn12487(m, bg+878784, lJ, lK, lL, lM)
	a = m.M
	if ak == 0 {
		a5 = eh
		goto h
	}
	lN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lP = m.G9
	lQ = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[415])))
	if lO != lP {
		goto bJ
	}
	lR = m.Env.PyDict_SetItem(m, k, ei, ak)
	a = m.M
	ej = lR
bK:
	ek = 0
	if ej < ek {
		J = eh
		K = k
		L = ak
		N = ek
		goto d
	}
	el = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < el {
		goto B
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = em
	if em != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	en = 41
	bh = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[416])))
	lU = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[396])))
	lV = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[379])))
	lW = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[417])))
	al = Fn12487(m, bh+878800, lT, lU, lV, lW)
	a = m.M
	if al == 0 {
		a5 = en
		goto h
	}
	lX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lZ = m.G9
	l1 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[418])))
	if lY != lZ {
		goto bL
	}
	l2 = m.Env.PyDict_SetItem(m, k, eo, al)
	a = m.M
	ep = l2
bM:
	eq = 0
	if ep < eq {
		J = en
		K = k
		L = al
		N = eq
		goto d
	}
	er = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < er {
		goto C
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = es
	if es != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	et = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[382])))
	l5 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[395])))
	eu = 9
	l6 = m.G8
	aK = Fn12488(m, l6, l5, l4, k)
	a = m.M
	if aK == 0 {
		a5 = eu
		goto h
	}
	l7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	ev = 0
	ew = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[379])))
	l9 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[395])))
	ma = m.Env.PyDict_SetItem(m, l8, l9, aK)
	a = m.M
	if ma < ev {
		J = eu
		K = k
		L = aK
		N = ev
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ex {
		goto D
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ey
	if ey != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	ez = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ez {
		goto E
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eA
	if eA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[395])))
	aY = Fn12489(m, mc)
	a = m.M
	if aY != 0 {
		goto bN
	}
	l = aJ
	n = 46
	goto b
h:
	jI = 0
	J = a5
	K = k
	L = jI
	N = jI
	goto d
bD:
	lo = m.Env.PyObject_SetItem(m, k, d0, ad)
	a = m.M
	d1 = lo
	goto bE
bF:
	ly = m.Env.PyObject_SetItem(m, k, d6, ai)
	a = m.M
	d7 = ly
	goto bG
bH:
	lI = m.Env.PyObject_SetItem(m, k, ec, aj)
	a = m.M
	ed = lI
	goto bI
bJ:
	lS = m.Env.PyObject_SetItem(m, k, ei, ak)
	a = m.M
	ej = lS
	goto bK
bL:
	l3 = m.Env.PyObject_SetItem(m, k, eo, al)
	a = m.M
	ep = l3
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = aY
	eB = 46
	eC = 0
	P = m.Env.PyTuple_FromArray(m, r+48, int32(1))
	a = m.M
	if P == 0 {
		eD = 0
		z = eB
		A = aY
		B = eD
		C = eD
		D = eC
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eE {
		goto F
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eF
	if eF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	eG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eG {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eG + 1
bO:
	y = Fn12490(m, P)
	a = m.M
	if y == 0 {
		z = eB
		A = P
		B = P
		C = 0
		D = eC
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eH {
		goto G
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eI
	if eI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	Q = Fn12491(m, y)
	a = m.M
	if Q != 0 {
		goto bP
	}
	jE = 46
	jF = P
	jG = y
bQ:
	jH = 0
	E = jE
	F = jF
	G = jG
	H = jH
	I = jH
	goto e
bP:
	b3 = 46
	cv = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[419])))
	md = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[396])))
	me = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[420])))
	q = Fn12486(m, Q, y, eJ, eJ, md, me)
	a = m.M
	if q == 0 {
		J = b3
		K = Q
		L = P
		N = y
		goto d
	}
	if y == P {
		goto bR
	}
	eK = 0
	mf = m.G1
	mg = m.Env.PyDict_SetItemString(m, q, mf+106098, P)
	a = m.M
	if mg < eK {
		d = b3
		b = Q
		e = P
		f = y
		g = q
		h = eK
		goto a
	}
bR:
	eL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eL {
		goto H
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eM
	if eM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	mh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mi = m.G9
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[382])))
	eP = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[399])))
	if mh != mi {
		goto bS
	}
	mj = m.Env.PyDict_SetItem(m, q, eP, eO)
	a = m.M
	eQ = mj
bT:
	cw = 0
	if cw <= eQ {
		goto bU
	}
	z = 49
	A = Q
	B = cw
	C = y
	D = q
	goto c
bS:
	mk = m.Env.PyObject_SetItem(m, q, eP, eO)
	a = m.M
	eQ = mk
	goto bT
bU:
	bi = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[421])))
	mm = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[396])))
	mn = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[379])))
	mo = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[422])))
	am = Fn12487(m, bi+878816, ml, mm, mn, mo)
	a = m.M
	if am == 0 {
		d = 51
		b = Q
		e = cw
		f = y
		g = q
		h = 0
		goto a
	}
	mp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mr = m.G9
	ms = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[423])))
	if mq != mr {
		goto bV
	}
	mt = m.Env.PyDict_SetItem(m, q, eR, am)
	a = m.M
	eS = mt
bW:
	eT = 0
	if eT <= eS {
		goto bX
	}
	d = 51
	b = Q
	e = am
	f = y
	g = q
	h = eT
	goto a
bV:
	mu = m.Env.PyObject_SetItem(m, q, eR, am)
	a = m.M
	eS = mu
	goto bW
bX:
	eU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eU {
		goto I
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eV
	if eV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
I:
	bj = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[424])))
	mw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[396])))
	mx = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[379])))
	my = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[425])))
	an = Fn12487(m, bj+878832, mv, mw, mx, my)
	a = m.M
	if an == 0 {
		eW = 0
		d = 55
		b = Q
		e = eW
		f = y
		g = q
		h = eW
		goto a
	}
	mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mB = m.G9
	mC = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[426])))
	if mA != mB {
		goto bY
	}
	mD = m.Env.PyDict_SetItem(m, q, eX, an)
	a = m.M
	eY = mD
bZ:
	eZ = 0
	if eZ <= eY {
		goto b0
	}
	d = 55
	b = Q
	e = an
	f = y
	g = q
	h = eZ
	goto a
bY:
	mE = m.Env.PyObject_SetItem(m, q, eX, an)
	a = m.M
	eY = mE
	goto bZ
b0:
	e0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e0 {
		goto J
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e1
	if e1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	bk = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[427])))
	mG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[396])))
	mH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[379])))
	mI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[428])))
	ao = Fn12487(m, bk+878848, mF, mG, mH, mI)
	a = m.M
	if ao == 0 {
		e2 = 0
		d = 63
		b = Q
		e = e2
		f = y
		g = q
		h = e2
		goto a
	}
	mJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mL = m.G9
	mM = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[429])))
	if mK != mL {
		goto b1
	}
	mN = m.Env.PyDict_SetItem(m, q, e3, ao)
	a = m.M
	e4 = mN
b2:
	e5 = 0
	if e5 <= e4 {
		goto b3
	}
	d = 63
	b = Q
	e = ao
	f = y
	g = q
	h = e5
	goto a
b1:
	mO = m.Env.PyObject_SetItem(m, q, e3, ao)
	a = m.M
	e4 = mO
	goto b2
b3:
	e6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e6 {
		goto K
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e7
	if e7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
K:
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[419])))
	aL = Fn12488(m, Q, mQ, y, q)
	a = m.M
	if aL == 0 {
		z = b3
		A = Q
		B = 0
		C = y
		D = q
		goto c
	}
	mR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	e8 = 0
	e9 = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[379])))
	mT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[419])))
	mU = m.Env.PyDict_SetItem(m, mS, mT, aL)
	a = m.M
	if mU < e8 {
		d = b3
		b = Q
		e = aL
		f = y
		g = q
		h = e8
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fa {
		goto L
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fb
	if fb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
L:
	fc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fc {
		goto M
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fd
	if fd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	fe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fe {
		goto N
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ff
	if ff != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	fg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fg {
		goto O
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fh
	if fh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[395])))
	aZ = Fn12489(m, mW)
	a = m.M
	if aZ == 0 {
		l = 1
		n = 72
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = aZ
	R = m.Env.PyTuple_FromArray(m, r+48, int32(1))
	a = m.M
	if R == 0 {
		fi = 0
		aR = 72
		aS = aZ
		aT = fi
		aU = fi
		goto j
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fj {
		goto P
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fk
	if fk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
P:
	fl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fl {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fl + 1
b4:
	b4 = 72
	o = Fn12490(m, R)
	a = m.M
	if o == 0 {
		J = b4
		K = R
		L = 0
		N = R
		goto d
	}
	fm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fm {
		goto Q
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fn
	if fn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	fo = 0
	s = Fn12491(m, o)
	a = m.M
	if s == 0 {
		fp = 0
		d = b4
		b = R
		e = fp
		f = fp
		g = o
		h = fo
		goto a
	}
	cx = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[430])))
	mX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[396])))
	mY = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[431])))
	c = Fn12486(m, s, o, fq, fq, mX, mY)
	a = m.M
	if c == 0 {
		d = b4
		b = R
		e = 0
		f = s
		g = o
		h = fo
		goto a
	}
	if o == R {
		goto b5
	}
	fr = 0
	mZ = m.G1
	m0 = m.Env.PyDict_SetItemString(m, c, mZ+106098, R)
	a = m.M
	if m0 < fr {
		d = b4
		b = R
		e = c
		f = s
		g = o
		h = fr
		goto a
	}
b5:
	fs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fs {
		goto R
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ft
	if ft != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m2 = m.G9
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[382])))
	fw = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[399])))
	if m1 != m2 {
		goto b6
	}
	m3 = m.Env.PyDict_SetItem(m, c, fw, fv)
	a = m.M
	fx = m3
b7:
	cy = 0
	if cy <= fx {
		goto b8
	}
	E = 75
	F = c
	G = s
	H = o
	I = cy
	goto e
b6:
	m4 = m.Env.PyObject_SetItem(m, c, fw, fv)
	a = m.M
	fx = m4
	goto b7
b8:
	bl = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[432])))
	m6 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[396])))
	m7 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[379])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[433])))
	ae = Fn12487(m, bl+878864, m5, m6, m7, m8)
	a = m.M
	if ae == 0 {
		E = 77
		F = c
		G = s
		H = o
		I = cy
		goto e
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	na = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = cz
	fy = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fy {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fy + 1
b9:
	nb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nc = m.G9
	nd = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[435])))
	if nb != nc {
		goto ca
	}
	ne = m.Env.PyDict_SetItem(m, c, fz, ae)
	a = m.M
	fA = ne
cb:
	fB = 0
	if fB <= fA {
		goto cc
	}
	d = 77
	b = ae
	e = c
	f = s
	g = o
	h = fB
	goto a
ca:
	nf = m.Env.PyObject_SetItem(m, c, fz, ae)
	a = m.M
	fA = nf
	goto cb
cc:
	fC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fC {
		goto S
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fD
	if fD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	bm = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[436])))
	nh = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[396])))
	ni = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[379])))
	nj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[437])))
	ap = Fn12487(m, bm+878880, ng, nh, ni, nj)
	a = m.M
	if ap == 0 {
		E = 98
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	nk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	nl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nm = m.G9
	nn = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[438])))
	if nl != nm {
		goto cd
	}
	no = m.Env.PyDict_SetItem(m, c, fE, ap)
	a = m.M
	fF = no
ce:
	fG = 0
	if fG <= fF {
		goto cf
	}
	d = 98
	b = ap
	e = c
	f = s
	g = o
	h = fG
	goto a
cd:
	np = m.Env.PyObject_SetItem(m, c, fE, ap)
	a = m.M
	fF = np
	goto ce
cf:
	fH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fH {
		goto T
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fI
	if fI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	bn = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[439])))
	nr = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[396])))
	ns = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[379])))
	nt = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[440])))
	aq = Fn12487(m, bn+878896, nq, nr, ns, nt)
	a = m.M
	if aq == 0 {
		E = 102
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	nu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nw = m.G9
	nx = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[441])))
	if nv != nw {
		goto cg
	}
	ny = m.Env.PyDict_SetItem(m, c, fJ, aq)
	a = m.M
	fK = ny
ch:
	fL = 0
	if fL <= fK {
		goto ci
	}
	d = 102
	b = aq
	e = c
	f = s
	g = o
	h = fL
	goto a
cg:
	nz = m.Env.PyObject_SetItem(m, c, fJ, aq)
	a = m.M
	fK = nz
	goto ch
ci:
	fM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fM {
		goto U
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fN
	if fN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
U:
	bo = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[442])))
	nB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[396])))
	nC = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[379])))
	nD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[443])))
	ar = Fn12487(m, bo+878912, nA, nB, nC, nD)
	a = m.M
	if ar == 0 {
		E = 108
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	nE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nG = m.G9
	nH = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[444])))
	if nF != nG {
		goto cj
	}
	nI = m.Env.PyDict_SetItem(m, c, fO, ar)
	a = m.M
	fP = nI
ck:
	fQ = 0
	if fQ <= fP {
		goto cl
	}
	d = 108
	b = ar
	e = c
	f = s
	g = o
	h = fQ
	goto a
cj:
	nJ = m.Env.PyObject_SetItem(m, c, fO, ar)
	a = m.M
	fP = nJ
	goto ck
cl:
	fR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fR {
		goto V
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fS
	if fS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
V:
	bp = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[445])))
	nL = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[396])))
	nM = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[379])))
	nN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[446])))
	as = Fn12487(m, bp+878928, nK, nL, nM, nN)
	a = m.M
	if as == 0 {
		E = 116
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	nO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	nP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nQ = m.G9
	nR = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[447])))
	if nP != nQ {
		goto cm
	}
	nS = m.Env.PyDict_SetItem(m, c, fT, as)
	a = m.M
	fU = nS
cn:
	fV = 0
	if fV <= fU {
		goto co
	}
	d = 116
	b = as
	e = c
	f = s
	g = o
	h = fV
	goto a
cm:
	nT = m.Env.PyObject_SetItem(m, c, fT, as)
	a = m.M
	fU = nT
	goto cn
co:
	fW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fW {
		goto W
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fX
	if fX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	bq = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[448])))
	nV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[396])))
	nW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[379])))
	nX = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[449])))
	at = Fn12487(m, bq+878944, nU, nV, nW, nX)
	a = m.M
	if at == 0 {
		E = 125
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	nY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n0 = m.G9
	n1 = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[450])))
	if nZ != n0 {
		goto cp
	}
	n2 = m.Env.PyDict_SetItem(m, c, fY, at)
	a = m.M
	fZ = n2
cq:
	f0 = 0
	if f0 <= fZ {
		goto cr
	}
	d = 125
	b = at
	e = c
	f = s
	g = o
	h = f0
	goto a
cp:
	n3 = m.Env.PyObject_SetItem(m, c, fY, at)
	a = m.M
	fZ = n3
	goto cq
cr:
	f1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f1 {
		goto X
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f2
	if f2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
X:
	br = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[451])))
	n5 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[396])))
	n6 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[379])))
	n7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[452])))
	au = Fn12487(m, br+878960, n4, n5, n6, n7)
	a = m.M
	if au == 0 {
		E = 134
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	n8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oa = m.G9
	ob = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[453])))
	if n9 != oa {
		goto cs
	}
	oc = m.Env.PyDict_SetItem(m, c, f3, au)
	a = m.M
	f4 = oc
ct:
	f5 = 0
	if f5 <= f4 {
		goto cu
	}
	d = 134
	b = au
	e = c
	f = s
	g = o
	h = f5
	goto a
cs:
	od = m.Env.PyObject_SetItem(m, c, f3, au)
	a = m.M
	f4 = od
	goto ct
cu:
	f6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f6 {
		goto Y
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f7
	if f7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	bs = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[454])))
	of = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[396])))
	og = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[379])))
	oh = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[455])))
	av = Fn12487(m, bs+878976, oe, of, og, oh)
	a = m.M
	if av == 0 {
		E = 138
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	oi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ok = m.G9
	ol = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[456])))
	if oj != ok {
		goto cv
	}
	om = m.Env.PyDict_SetItem(m, c, f8, av)
	a = m.M
	f9 = om
cw:
	ga = 0
	if ga <= f9 {
		goto cx
	}
	d = 138
	b = av
	e = c
	f = s
	g = o
	h = ga
	goto a
cv:
	on = m.Env.PyObject_SetItem(m, c, f8, av)
	a = m.M
	f9 = on
	goto cw
cx:
	gb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gb {
		goto Z
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gc
	if gc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Z:
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[430])))
	aM = Fn12488(m, s, op, o, c)
	a = m.M
	if aM == 0 {
		E = 72
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	oq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	gd = 0
	ge = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[379])))
	os = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[430])))
	ot = m.Env.PyDict_SetItem(m, or, os, aM)
	a = m.M
	if !(gd <= ot) {
		d = 72
		b = aM
		e = c
		f = s
		g = o
		h = gd
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gf {
		goto aa
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gg
	if gg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aa:
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gh {
		goto ab
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gi
	if gi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	gj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gj {
		goto ac
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gk
	if gk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	gl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gl {
		goto ad
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gm
	if gm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[419])))
	aN = Fn12489(m, ov)
	a = m.M
	if aN == 0 {
		l = 1
		n = 148
		goto b
	}
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[430])))
	a0 = Fn12489(m, ox)
	a = m.M
	if a0 == 0 {
		bP = 148
		bQ = aN
		bR = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = aN
	S = m.Env.PyTuple_FromArray(m, r+48, int32(2))
	a = m.M
	if S == 0 {
		aR = 148
		aS = a0
		aT = aN
		aU = 0
		goto j
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gn {
		goto ae
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gp
	if gp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ae:
	gq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gq {
		goto af
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gr
	if gr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
af:
	gs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gs {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = gs + 1
cy:
	cA = 148
	Y = Fn12490(m, S)
	a = m.M
	if Y == 0 {
		gt = 0
		E = cA
		F = S
		G = S
		H = gt
		I = gt
		goto e
	}
	gu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gu {
		goto ag
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gv
	if gv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	gw = 0
	aa = Fn12491(m, Y)
	a = m.M
	if aa == 0 {
		E = cA
		F = S
		G = 0
		H = Y
		I = gw
		goto e
	}
	cB = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[457])))
	oy = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[396])))
	oz = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[458])))
	Z = Fn12486(m, aa, Y, gx, gx, oy, oz)
	a = m.M
	if Z == 0 {
		E = cA
		F = S
		G = aa
		H = Y
		I = gw
		goto e
	}
	if Y == S {
		goto cz
	}
	gy = 0
	oA = m.G1
	oB = m.Env.PyDict_SetItemString(m, Z, oA+106098, S)
	a = m.M
	if !(gy <= oB) {
		d = 148
		b = Z
		e = S
		f = aa
		g = Y
		h = gy
		goto a
	}
cz:
	gz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gz {
		goto ah
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gA
	if gA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	oC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	oD = m.G9
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[382])))
	gD = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[399])))
	if oC != oD {
		goto cA
	}
	oE = m.Env.PyDict_SetItem(m, Z, gD, gC)
	a = m.M
	gE = oE
cB:
	cC = 0
	if cC <= gE {
		goto cC
	}
	z = 169
	A = Z
	B = cC
	C = aa
	D = Y
	goto c
cA:
	oF = m.Env.PyObject_SetItem(m, Z, gD, gC)
	a = m.M
	gE = oF
	goto cB
cC:
	gF = 148
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[457])))
	aO = Fn12488(m, aa, oH, Y, Z)
	a = m.M
	if aO == 0 {
		z = gF
		A = Z
		B = cC
		C = aa
		D = Y
		goto c
	}
	oI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	gG = 0
	gH = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[379])))
	oK = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[457])))
	oL = m.Env.PyDict_SetItem(m, oJ, oK, aO)
	a = m.M
	if !(gG <= oL) {
		d = gF
		b = Z
		e = aO
		f = aa
		g = Y
		h = gG
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gI {
		goto ai
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gJ
	if gJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	gK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gK {
		goto aj
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gL
	if gL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aj:
	gM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gM {
		goto ak
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gN
	if gN != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ak:
	gO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gO {
		goto al
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gP
	if gP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
al:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[395])))
	a1 = Fn12489(m, oN)
	a = m.M
	if a1 == 0 {
		l = 1
		n = 172
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = a1
	T = m.Env.PyTuple_FromArray(m, r+48, int32(1))
	a = m.M
	if T == 0 {
		bP = 172
		bQ = a1
		bR = 0
		goto w
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gQ {
		goto am
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gR
	if gR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
am:
	gS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gS {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = gS + 1
cD:
	O = Fn12490(m, T)
	a = m.M
	if O == 0 {
		aR = 172
		aS = T
		aT = T
		aU = 0
		goto j
	}
	gT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gT {
		goto an
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gU
	if gU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	gV = 0
	W = Fn12491(m, O)
	a = m.M
	if W == 0 {
		gW = 0
		d = 172
		b = O
		e = gW
		f = T
		g = gW
		h = gV
		goto a
	}
	cD = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[459])))
	oO = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[396])))
	oP = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[460])))
	v = Fn12486(m, W, O, gX, gX, oO, oP)
	a = m.M
	if v == 0 {
		d = 172
		b = O
		e = 0
		f = T
		g = W
		h = gV
		goto a
	}
	if O == T {
		goto cE
	}
	gY = 0
	oQ = m.G1
	oR = m.Env.PyDict_SetItemString(m, v, oQ+106098, T)
	a = m.M
	if !(gY <= oR) {
		d = 172
		b = O
		e = v
		f = T
		g = W
		h = gY
		goto a
	}
cE:
	gZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gZ {
		goto ao
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g0
	if g0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ao:
	oS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	oT = m.G9
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[382])))
	g3 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[399])))
	if oS != oT {
		goto cF
	}
	oU = m.Env.PyDict_SetItem(m, v, g3, g2)
	a = m.M
	g4 = oU
cG:
	cE = 0
	if cE <= g4 {
		goto cH
	}
	z = 175
	A = O
	B = v
	C = cE
	D = W
	goto c
cF:
	oV = m.Env.PyObject_SetItem(m, v, g3, g2)
	a = m.M
	g4 = oV
	goto cG
cH:
	g5 = 177
	bt = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[461])))
	oX = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[396])))
	oY = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[379])))
	oZ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[462])))
	af = Fn12487(m, bt+878992, oW, oX, oY, oZ)
	a = m.M
	if af == 0 {
		z = g5
		A = O
		B = v
		C = cE
		D = W
		goto c
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	o1 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = cF
	g6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < g6 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = g6 + 1
cI:
	o2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	o3 = m.G9
	o4 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[463])))
	if o2 != o3 {
		goto cJ
	}
	o5 = m.Env.PyDict_SetItem(m, v, g7, af)
	a = m.M
	g8 = o5
cK:
	g9 = 0
	if g9 <= g8 {
		goto cL
	}
	d = g5
	b = O
	e = v
	f = af
	g = W
	h = g9
	goto a
cJ:
	o6 = m.Env.PyObject_SetItem(m, v, g7, af)
	a = m.M
	g8 = o6
	goto cK
cL:
	ha = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ha {
		goto ap
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hb
	if hb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ap:
	hc = 189
	bu = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[464])))
	o8 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[396])))
	o9 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[379])))
	pa = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[465])))
	aw = Fn12487(m, bu+879008, o7, o8, o9, pa)
	a = m.M
	if aw == 0 {
		z = hc
		A = O
		B = v
		C = 0
		D = W
		goto c
	}
	pb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	pc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	pd = m.G9
	pe = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[456])))
	if pc != pd {
		goto cM
	}
	pf = m.Env.PyDict_SetItem(m, v, hd, aw)
	a = m.M
	he = pf
cN:
	hf = 0
	if he < hf {
		d = hc
		b = O
		e = v
		f = aw
		g = W
		h = hf
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hg {
		goto aq
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hh
	if hh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aq:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[459])))
	aP = Fn12488(m, W, pi, O, v)
	a = m.M
	if aP != 0 {
		goto cO
	}
	hi = 0
	d = 172
	b = O
	e = v
	f = hi
	g = W
	h = hi
	goto a
cM:
	pg = m.Env.PyObject_SetItem(m, v, hd, aw)
	a = m.M
	he = pg
	goto cN
cO:
	pj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	hj = 0
	hk = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[379])))
	pl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[459])))
	pm = m.Env.PyDict_SetItem(m, pk, pl, aP)
	a = m.M
	if !(hj <= pm) {
		d = 172
		b = O
		e = v
		f = aP
		g = W
		h = hj
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hl {
		goto ar
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hm
	if hm != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ar:
	hn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hn {
		goto as
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ho
	if ho != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	hp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hp {
		goto at
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hq
	if hq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	hr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hr {
		goto au
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hs
	if hs != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
au:
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[395])))
	a2 = Fn12489(m, po)
	a = m.M
	if a2 == 0 {
		l = 1
		n = 199
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = a2
	ht = 199
	hu = 0
	U = m.Env.PyTuple_FromArray(m, r+48, int32(1))
	a = m.M
	if U == 0 {
		J = ht
		K = a2
		L = 0
		N = hu
		goto d
	}
	hv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hv {
		goto av
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hw
	if hw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
av:
	hx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hx {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hx + 1
cP:
	t = Fn12490(m, U)
	a = m.M
	if t == 0 {
		z = ht
		A = U
		B = 0
		C = hu
		D = U
		goto c
	}
	hy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hy {
		goto aw
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hz
	if hz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	w = Fn12491(m, t)
	a = m.M
	if w == 0 {
		hA = 0
		E = 199
		F = t
		G = hA
		H = U
		I = hA
		goto e
	}
	hB = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[466])))
	pp = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[396])))
	j = Fn12486(m, w, t, hD, hD, pp, hB)
	a = m.M
	if j == 0 {
		d = 199
		b = w
		e = t
		f = 0
		g = U
		h = hB
		goto a
	}
	if t == U {
		goto cQ
	}
	hE = 0
	pq = m.G1
	pr = m.Env.PyDict_SetItemString(m, j, pq+106098, U)
	a = m.M
	if !(hE <= pr) {
		d = 199
		b = w
		e = t
		f = j
		g = U
		h = hE
		goto a
	}
cQ:
	hF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hF {
		goto ax
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hG
	if hG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	ps = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pt = m.G9
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[382])))
	hJ = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[399])))
	if ps != pt {
		goto cR
	}
	pu = m.Env.PyDict_SetItem(m, j, hJ, hI)
	a = m.M
	hK = pu
cS:
	cG = 0
	if cG <= hK {
		goto cT
	}
	z = 201
	A = w
	B = t
	C = j
	D = cG
	goto c
cR:
	pv = m.Env.PyObject_SetItem(m, j, hJ, hI)
	a = m.M
	hK = pv
	goto cS
cT:
	hL = 203
	bv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[467])))
	px = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[396])))
	py = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[379])))
	pz = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[468])))
	ax = Fn12487(m, bv+879024, pw, px, py, pz)
	a = m.M
	if ax == 0 {
		z = hL
		A = w
		B = t
		C = j
		D = cG
		goto c
	}
	pA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	pB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pC = m.G9
	pD = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[469])))
	if pB != pC {
		goto cU
	}
	pE = m.Env.PyDict_SetItem(m, j, hM, ax)
	a = m.M
	hN = pE
cV:
	hO = 0
	if hO <= hN {
		goto cW
	}
	d = hL
	b = w
	e = t
	f = j
	g = ax
	h = hO
	goto a
cU:
	pF = m.Env.PyObject_SetItem(m, j, hM, ax)
	a = m.M
	hN = pF
	goto cV
cW:
	hP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hP {
		goto ay
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hQ
	if hQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ay:
	hR = 207
	bw = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[470])))
	pH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[396])))
	pI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[379])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[471])))
	ay = Fn12487(m, bw+879040, pG, pH, pI, pJ)
	a = m.M
	if ay == 0 {
		J = hR
		K = w
		L = t
		N = j
		goto d
	}
	pK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	pL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pM = m.G9
	pN = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[472])))
	if pL != pM {
		goto cX
	}
	pO = m.Env.PyDict_SetItem(m, j, hS, ay)
	a = m.M
	hT = pO
cY:
	hU = 0
	if hT < hU {
		d = hR
		b = w
		e = t
		f = j
		g = ay
		h = hU
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hV {
		goto az
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hW
	if hW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
az:
	hX = 215
	bx = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[473])))
	pR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[396])))
	pS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[379])))
	pT = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[474])))
	az = Fn12487(m, bx+879056, pQ, pR, pS, pT)
	a = m.M
	if az == 0 {
		J = hX
		K = w
		L = t
		N = j
		goto d
	}
	pU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	pV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pW = m.G9
	pX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[475])))
	if pV != pW {
		goto cZ
	}
	pY = m.Env.PyDict_SetItem(m, j, hY, az)
	a = m.M
	hZ = pY
c0:
	h0 = 0
	if hZ < h0 {
		d = hX
		b = w
		e = t
		f = j
		g = az
		h = h0
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h1 {
		goto aA
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h2
	if h2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aA:
	h3 = 219
	by = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[476])))
	p1 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[396])))
	p2 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[379])))
	p3 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[477])))
	aA = Fn12487(m, by+879072, p0, p1, p2, p3)
	a = m.M
	if aA == 0 {
		J = h3
		K = w
		L = t
		N = j
		goto d
	}
	p4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p6 = m.G9
	p7 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[478])))
	if p5 != p6 {
		goto c1
	}
	p8 = m.Env.PyDict_SetItem(m, j, h4, aA)
	a = m.M
	h5 = p8
c2:
	h6 = 0
	if h5 < h6 {
		d = h3
		b = w
		e = t
		f = j
		g = aA
		h = h6
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h7 {
		goto aB
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h8
	if h8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aB:
	h9 = 227
	bz = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[479])))
	qb = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[396])))
	qc = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[379])))
	qd = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[480])))
	aB = Fn12487(m, bz+879088, qa, qb, qc, qd)
	a = m.M
	if aB == 0 {
		J = h9
		K = w
		L = t
		N = j
		goto d
	}
	qe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	qf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qg = m.G9
	qh = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[481])))
	if qf != qg {
		goto c3
	}
	qi = m.Env.PyDict_SetItem(m, j, ia, aB)
	a = m.M
	ib = qi
c4:
	ic = 0
	if ib < ic {
		d = h9
		b = w
		e = t
		f = j
		g = aB
		h = ic
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < id {
		goto aC
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ie
	if ie != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aC:
	ig = 241
	bA = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[482])))
	ql = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[396])))
	qm = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[379])))
	qn = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[483])))
	aC = Fn12487(m, bA+879104, qk, ql, qm, qn)
	a = m.M
	if aC == 0 {
		J = ig
		K = w
		L = t
		N = j
		goto d
	}
	qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qq = m.G9
	qr = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[484])))
	if qp != qq {
		goto c5
	}
	qs = m.Env.PyDict_SetItem(m, j, ih, aC)
	a = m.M
	ii = qs
c6:
	ij = 0
	if ii < ij {
		d = ig
		b = w
		e = t
		f = j
		g = aC
		h = ij
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ik {
		goto aD
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = il
	if il != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aD:
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[466])))
	aQ = Fn12488(m, w, qv, t, j)
	a = m.M
	if aQ != 0 {
		goto c7
	}
	im = 0
	d = 199
	b = w
	e = t
	f = j
	g = im
	h = im
	goto a
cX:
	pP = m.Env.PyObject_SetItem(m, j, hS, ay)
	a = m.M
	hT = pP
	goto cY
cZ:
	pZ = m.Env.PyObject_SetItem(m, j, hY, az)
	a = m.M
	hZ = pZ
	goto c0
c1:
	p9 = m.Env.PyObject_SetItem(m, j, h4, aA)
	a = m.M
	h5 = p9
	goto c2
c3:
	qj = m.Env.PyObject_SetItem(m, j, ia, aB)
	a = m.M
	ib = qj
	goto c4
c5:
	qt = m.Env.PyObject_SetItem(m, j, ih, aC)
	a = m.M
	ii = qt
	goto c6
c7:
	qw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	in = 0
	io = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[379])))
	qy = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[466])))
	qz = m.Env.PyDict_SetItem(m, qx, qy, aQ)
	a = m.M
	if !(in <= qz) {
		d = 199
		b = w
		e = t
		f = j
		g = aQ
		h = in
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ip {
		goto aE
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iq
	if iq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aE:
	ir = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ir {
		goto aF
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = is
	if is != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aF:
	it = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < it {
		goto aG
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iu
	if iu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aG:
	iv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iv {
		goto aH
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iw
	if iw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[457])))
	a3 = Fn12489(m, qB)
	a = m.M
	if a3 == 0 {
		l = 1
		n = 253
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = a3
	V = m.Env.PyTuple_FromArray(m, r+48, int32(1))
	a = m.M
	if V == 0 {
		jE = 253
		jF = a3
		jG = 0
		goto bQ
	}
	ix = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ix {
		goto aI
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iy
	if iy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aI:
	iz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iz {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = iz + 1
c8:
	b5 = 253
	p = Fn12490(m, V)
	a = m.M
	if p == 0 {
		J = b5
		K = V
		L = V
		N = 0
		goto d
	}
	iA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iA {
		goto aJ
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iB
	if iB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aJ:
	iC = 0
	u = Fn12491(m, p)
	a = m.M
	if u == 0 {
		iD = 0
		d = b5
		b = V
		e = iD
		f = p
		g = iD
		h = iC
		goto a
	}
	cH = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[485])))
	qC = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[396])))
	qD = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[486])))
	i = Fn12486(m, u, p, iE, iE, qC, qD)
	a = m.M
	if i == 0 {
		d = b5
		b = V
		e = u
		f = p
		g = 0
		h = iC
		goto a
	}
	if p == V {
		goto c9
	}
	iF = 0
	qE = m.G1
	qF = m.Env.PyDict_SetItemString(m, i, qE+106098, V)
	a = m.M
	if qF < iF {
		d = b5
		b = V
		e = u
		f = p
		g = i
		h = iF
		goto a
	}
c9:
	iG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iG {
		goto aK
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iH
	if iH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aK:
	iI = 0
	x = m.Env.PyList_New(m, iI)
	a = m.M
	if x == 0 {
		E = 253
		F = u
		G = p
		H = i
		I = iI
		goto e
	}
	qG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qH = m.G9
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[487])))
	iL = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[399])))
	if qG != qH {
		goto da
	}
	qI = m.Env.PyDict_SetItem(m, i, iL, iK)
	a = m.M
	iM = qI
db:
	cI = 0
	if cI <= iM {
		goto dc
	}
	d = 270
	b = x
	e = u
	f = p
	g = i
	h = cI
	goto a
da:
	qJ = m.Env.PyObject_SetItem(m, i, iL, iK)
	a = m.M
	iM = qJ
	goto db
dc:
	iN = 272
	bB = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[488])))
	qL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[396])))
	qM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[379])))
	qN = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[489])))
	ab = Fn12487(m, bB+879120, qK, qL, qM, qN)
	a = m.M
	if ab == 0 {
		d = iN
		b = x
		e = u
		f = p
		g = i
		h = cI
		goto a
	}
	qO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	qP = m.Env.PyList_Append(m, x, ab)
	a = m.M
	qQ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = cJ
	iO = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < iO {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iO + 1
dd:
	qR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qS = m.G9
	qT = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[403])))
	if qR != qS {
		goto de
	}
	qU = m.Env.PyDict_SetItem(m, i, iP, ab)
	a = m.M
	iQ = qU
df:
	if 0 <= iQ {
		goto dg
	}
	d = iN
	b = x
	e = u
	f = p
	g = i
	h = ab
	goto a
de:
	qV = m.Env.PyObject_SetItem(m, i, iP, ab)
	a = m.M
	iQ = qV
	goto df
dg:
	iR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iR {
		goto aL
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iS
	if iS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	iT = 279
	bC = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[490])))
	qX = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[396])))
	qY = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[379])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[491])))
	aD = Fn12487(m, bC+879136, qW, qX, qY, qZ)
	a = m.M
	if aD == 0 {
		z = iT
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	q1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q2 = m.G9
	q3 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[492])))
	if q1 != q2 {
		goto dh
	}
	q4 = m.Env.PyDict_SetItem(m, i, iU, aD)
	a = m.M
	iV = q4
di:
	if iV < 0 {
		d = iT
		b = x
		e = u
		f = p
		g = i
		h = aD
		goto a
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iW {
		goto aM
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iX
	if iX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aM:
	iY = 297
	bD = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[493])))
	q7 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[396])))
	q8 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[379])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[494])))
	aE = Fn12487(m, bD+879152, q6, q7, q8, q9)
	a = m.M
	if aE == 0 {
		z = iY
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	ra = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rc = m.G9
	rd = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[495])))
	if rb != rc {
		goto dj
	}
	re = m.Env.PyDict_SetItem(m, i, iZ, aE)
	a = m.M
	i0 = re
dk:
	if i0 < 0 {
		d = iY
		b = x
		e = u
		f = p
		g = i
		h = aE
		goto a
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < i1 {
		goto aN
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = i2
	if i2 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	i3 = 313
	bE = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[496])))
	rh = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[396])))
	ri = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[379])))
	rj = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[497])))
	aF = Fn12487(m, bE+879168, rg, rh, ri, rj)
	a = m.M
	if aF == 0 {
		z = i3
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	rl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rm = m.G9
	rn = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[441])))
	if rl != rm {
		goto dl
	}
	ro = m.Env.PyDict_SetItem(m, i, i4, aF)
	a = m.M
	i5 = ro
dm:
	if i5 < 0 {
		d = i3
		b = x
		e = u
		f = p
		g = i
		h = aF
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < i6 {
		goto aO
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = i7
	if i7 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aO:
	i8 = 316
	bF = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[498])))
	rr = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[396])))
	rs = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[379])))
	rt = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[499])))
	ag = Fn12487(m, bF+879184, rq, rr, rs, rt)
	a = m.M
	if ag == 0 {
		z = i8
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	ru = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	rv = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = cK
	i9 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < i9 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = i9 + 1
dn:
	rw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rx = m.G9
	ry = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[500])))
	if rw != rx {
		goto do
	}
	rz = m.Env.PyDict_SetItem(m, i, ja, ag)
	a = m.M
	jb = rz
dp:
	if jb < 0 {
		d = i8
		b = x
		e = u
		f = p
		g = i
		h = ag
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jc {
		goto aP
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jd
	if jd != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aP:
	je = 332
	bG = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[501])))
	rC = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[396])))
	rD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[379])))
	rE = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[502])))
	ah = Fn12487(m, bG+879200, rB, rC, rD, rE)
	a = m.M
	if ah == 0 {
		z = je
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	rF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	rG = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = cL
	jf = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jf {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = jf + 1
dq:
	rH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rI = m.G9
	rJ = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[435])))
	if rH != rI {
		goto dr
	}
	rK = m.Env.PyDict_SetItem(m, i, jg, ah)
	a = m.M
	jh = rK
ds:
	if jh < 0 {
		d = je
		b = x
		e = u
		f = p
		g = i
		h = ah
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ji {
		goto aQ
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jj
	if jj != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aQ:
	jk = 336
	bH = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[503])))
	rN = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[396])))
	rO = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[379])))
	rP = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[504])))
	aG = Fn12487(m, bH+879216, rM, rN, rO, rP)
	a = m.M
	if aG == 0 {
		z = jk
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	rQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	rR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rS = m.G9
	rT = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[438])))
	if rR != rS {
		goto dt
	}
	rU = m.Env.PyDict_SetItem(m, i, jl, aG)
	a = m.M
	jm = rU
du:
	if jm < 0 {
		d = jk
		b = x
		e = u
		f = p
		g = i
		h = aG
		goto a
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jn {
		goto aR
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jo
	if jo != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aR:
	rW = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[485])))
	aH = Fn12488(m, u, rX, p, i)
	a = m.M
	if aH != 0 {
		goto dv
	}
	z = 253
	A = x
	B = u
	C = p
	D = i
	goto c
dh:
	q5 = m.Env.PyObject_SetItem(m, i, iU, aD)
	a = m.M
	iV = q5
	goto di
dj:
	rf = m.Env.PyObject_SetItem(m, i, iZ, aE)
	a = m.M
	i0 = rf
	goto dk
dl:
	rp = m.Env.PyObject_SetItem(m, i, i4, aF)
	a = m.M
	i5 = rp
	goto dm
do:
	rA = m.Env.PyObject_SetItem(m, i, ja, ag)
	a = m.M
	jb = rA
	goto dp
dr:
	rL = m.Env.PyObject_SetItem(m, i, jg, ah)
	a = m.M
	jh = rL
	goto ds
dt:
	rV = m.Env.PyObject_SetItem(m, i, jl, aG)
	a = m.M
	jm = rV
	goto du
dv:
	rY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	Fn12492(m, x, aH)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jp {
		goto aS
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jq
	if jq != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	jr = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[379])))
	r0 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[485])))
	r1 = m.Env.PyDict_SetItem(m, rZ, r0, aH)
	a = m.M
	if !(0 <= r1) {
		E = 253
		F = u
		G = p
		H = i
		I = aH
		goto e
	}
	js = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < js {
		goto aT
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jt
	if jt != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aT:
	ju = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ju {
		goto aU
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jv
	if jv != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aU:
	jw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jw {
		goto aV
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jx
	if jx != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aV:
	jy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jy {
		goto aW
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jz
	if jz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aW:
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		goto f
	}
	jA = 0
	jB = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[379])))
	r3 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[505])))
	r4 = m.Env.PyDict_SetItem(m, r2, r3, a4)
	a = m.M
	if !(jA <= r4) {
		aR = 1
		aS = a4
		aT = 0
		aU = jA
		goto j
	}
	jC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jC {
		goto g
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jD
	if jD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto g
a1:
	sc = m.Env.PyErr_Occurred(m)
	a = m.M
	if sc != 0 {
		goto g
	}
	sd = m.G1
	se = m.G3
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	m.Env.PyErr_SetString(m, sf, sd+20928)
	a = m.M
	goto g
a3:
	j0 = 0
	goto a4
}
