//go:build !arm64 && !amd64

package p26

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p25"
	"unsafe"
)

func Fn1380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, c, d, e, f, n, o, g, b, h, i int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if j != 0 {
		goto c
	}
	k = Fn1377(m, l0)
	a = m.M
	if k != 0 {
		goto a
	}
c:
	l = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	if c == 0 {
		goto d
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+822756+e<<2+1036)))
	m.Env.X_Py_NewReference(m, f)
	a = m.M
	b = f
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
a:
	return 0
d:
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[1])))
	g = m.Env.X_PyObject_GC_New(m, o)
	a = m.M
	if g != 0 {
		b = g
		goto e
	}
	goto a
	goto a
}
func Fn3456(m *base.Module, l0 int32) int32 {
	a := m.M
	var lK, b, lL, dE, lM, lN, lO, dF, dG, cd, cM, dH, dI, dJ, dK, dL int32
	var dM, cN, lP, lQ, lR, lS, cO, dN, cP, dO, lT, dP, cQ, lU, dQ, lV int32
	var dR, dS, dT, dU, dV, dW, dX, cR, aa, bx, dY, dZ, cS, lW, lX, bd int32
	var ce, aQ, lY, lZ, d0, d1, l1, d2, d3, cT, by, l2, l3, cU, cf, cV int32
	var cW, cg, ch, cX, ci, cY, cZ, l4, l5, d4, d5, cj, l6, ck, d6, d7 int32
	var l7, d8, d9, l8, aN, ea, l9, eb, ma, ec, mb, ed, mc, ee, md, ef int32
	var me, eg, mf, eh, ei, ej, c0, mg, mh, mi, ek, mj, el, bz, em, en int32
	var eo, ep, mk, ml, eq, mm, mn, c1, mo, er, es, et, eu, ev, mp, mq int32
	var mr, c2, ms, mt, mu, mv, c3, mw, mx, ew, my, mz, aB, c4, mA, mB int32
	var mC, mD, mE, mF, mG, mH, mI, c5, be, c6, ex, mJ, mK, mL, ey, ez int32
	var eA, mM, eB, mN, aR, eC, mO, eD, bf, eE, mP, mQ, mR, eF, eG, eH int32
	var eI, eJ, mS, eK, mT, aS, eL, mU, eM, bg, eN, mV, mW, mX, eO, eP int32
	var eQ, eR, eS, mY, eT, mZ, aT, eU, m0, eV, bh, eW, m1, m2, m3, eX int32
	var eY, eZ, e0, e1, m4, e2, m5, aU, e3, m6, e4, bi, e5, m7, m8, m9 int32
	var e6, e7, e8, e9, fa, na, fb, nb, aV, fc, nc, nd, bj, fd, fe, ne int32
	var nf, ng, ff, fg, fh, fi, fj, nh, fk, ni, aW, fl, nj, nk, bk, fm int32
	var fn, nl, nm, nn, fo, fp, fq, fr, fs, no, ft, np, aX, fu, nq, fv int32
	var bl, fw, nr, ns, nt, fx, fy, fz, fA, fB, nu, fC, nv, aY, fD, nw int32
	var fE, bm, fF, nx, ny, nz, fG, fH, fI, fJ, fK, nA, fL, nB, aZ, fM int32
	var nC, fN, bn, fO, nD, nE, nF, fP, fQ, fR, fS, fT, nG, fU, nH, a0 int32
	var fV, nI, fW, bo, fX, nJ, nK, nL, fY, fZ, f0, f1, f2, nM, c7, nN int32
	var a1, f3, nO, f4, bp, f5, nP, nQ, nR, f6, f7, f8, f9, nS, nT, bq int32
	var ga, gb, L, gc, gd, ge, S, gf, gg, ab, a2, c8, gh, nU, nV, W int32
	var gi, nW, nX, gj, gk, af, gl, gm, nY, nZ, n0, gn, gp, n1, n2, n3 int32
	var n4, n5, n6, gq, n7, n8, gr, gs, gt, gu, n9, oa, a3, ob, gv, gw int32
	var oc, od, oe, gx, gy, gz, gA, gB, gC, gD, gE, of, og, br, N, gF int32
	var gG, gH, cl, T, gI, gJ, gK, ac, gL, c9, gM, oh, oi, X, gN, oj int32
	var ok, gO, gP, ag, gQ, da, gR, ol, om, on, gS, gT, oo, op, oq, or int32
	var os, ot, gU, ou, ov, gV, gW, gX, gY, ow, ox, a4, oy, gZ, g0, oz int32
	var oA, oB, g1, g2, g3, g4, g5, g6, g7, g8, oC, oD, bs, O, g9, ha int32
	var hb, hc, y, hd, he, hf, hg, B, hh, hi, hj, oE, n, hk, oF, oG int32
	var hl, hm, bA, aC, hn, ho, oH, oI, oJ, oK, oL, oM, hp, oN, oO, hq int32
	var hr, hs, ht, Y, hu, hv, oP, oQ, oR, oS, hw, oT, oU, oV, oW, db int32
	var oX, oY, oZ, o0, ad, hx, hy, o1, o2, o3, hz, hA, o4, o5, o6, hB int32
	var hC, o7, o8, o9, hD, hE, pa, pb, pc, dc, bB, pd, pe, pf, pg, ak int32
	var ph, hF, hG, hH, hI, hJ, hK, pi, pj, pk, hL, pl, pm, hM, hN, hO int32
	var hP, aO, hQ, hR, hS, pn, po, pp, dd, bC, pq, pr, ps, pt, aD, pu int32
	var bD, pv, pw, px, hT, py, pz, hU, hV, hW, hX, hY, hZ, aE, h0, h1 int32
	var h2, pA, pB, pC, de, bE, pD, pE, pF, pG, aF, pH, bF, pI, pJ, pK int32
	var h3, pL, pM, h4, h5, h6, h7, aG, h8, h9, ia, pN, pO, pP, df, ib int32
	var pQ, pR, pS, bG, pT, pU, pV, pW, aH, pX, bH, pY, pZ, p0, ic, p1 int32
	var p2, id, ie, ig, ih, ii, ij, p3, p4, a5, p5, ik, il, p6, p7, p8 int32
	var im, in, io, ip, iq, ir, is, it, p9, qa, bt, iu, dg, P, iv, iw int32
	var ix, v, iy, iz, iA, u, iB, dh, iC, qb, qc, d, iD, qd, qe, iE int32
	var iF, ae, C, iG, qf, qg, qh, qi, iH, qj, qk, ql, qm, iI, qn, qo int32
	var qp, qq, di, qr, qs, qt, qu, U, iJ, iK, qv, qw, qx, iL, iM, qy int32
	var qz, qA, iN, iO, qB, qC, qD, iP, iQ, qE, qF, qG, dj, bI, qH, qI int32
	var qJ, qK, al, qL, iR, iS, iT, iU, iV, iW, qM, qN, qO, iX, qP, qQ int32
	var iY, iZ, i0, i1, cm, aI, i2, i3, qR, qS, qT, dk, bJ, qU, qV, qW int32
	var qX, aJ, qY, bK, qZ, q0, q1, i4, q2, q3, i5, i6, i7, i8, bL, ah int32
	var i9, ja, q4, q5, q6, dl, jb, q7, q8, q9, bM, ra, rb, rc, rd, aK int32
	var re, bN, rf, rg, rh, jc, ri, rj, jd, je, jf, jg, rk, rl, a6, jh int32
	var rm, ji, jj, rn, ro, rp, jk, jl, jm, jn, jo, jp, jq, jr, rq, rr int32
	var bu, js, jt, Q, ju, jv, jw, D, jx, jy, J, dm, cn, dn, jz, rs int32
	var rt, A, jA, ru, rv, jB, jC, E, jD, jE, rw, rx, ry, rz, jF, rA int32
	var rB, rC, rD, jG, rE, rF, rG, rH, do, rI, rJ, rK, rL, V, jH, jI int32
	var rM, rN, rO, jJ, jK, rP, rQ, rR, jL, jM, rS, rT, rU, jN, jO, rV int32
	var rW, rX, jP, bO, rY, rZ, r0, r1, am, r2, jQ, jR, jS, jT, jU, jV int32
	var r3, r4, r5, jW, r6, r7, jX, jY, jZ, j0, ai, j1, j2, j3, r8, r9 int32
	var sa, dp, j4, sb, sc, sd, bP, se, sf, sg, sh, aL, si, bQ, sj, sk int32
	var sl, j5, sm, sn, j6, j7, j8, j9, so, sp, a7, ka, sq, kb, kc, sr int32
	var ss, st, kd, ke, kf, kg, kh, ki, kj, kk, su, sv, bv, R, kl, km int32
	var kn, co, x, dq, ko, kp, dr, z, ds, kq, sw, sx, w, kr, sy, sz int32
	var ks, kt, K, ku, aP, sA, sB, sC, sD, kv, sE, sF, sG, sH, dt, sI int32
	var sJ, sK, sL, Z, kw, kx, sM, sN, sO, ky, kz, sP, sQ, sR, kA, kB int32
	var sS, sT, sU, bR, sV, sW, sX, sY, an, sZ, kC, kD, kE, kF, kG, kH int32
	var s0, s1, s2, kI, s3, s4, kJ, kK, kL, kM, aj, kN, du, kO, s5, s6 int32
	var s7, kP, s8, s9, ta, bS, tb, tc, td, te, aM, tf, bT, tg, th, ti int32
	var kQ, tj, tk, kR, kS, kT, kU, tl, tm, a8, tn, kV, to, tp, tq, kW int32
	var kX, kY, kZ, k0, k1, k2, k3, bw, k4, k5, tr, ts, tt, k6, k7, k8 int32
	var k9, la, lb, cp, cq, a9, ba, cr, cs, ct, cu, lc, bU, bV, bW, bX int32
	var dv, dw, dx, ld, bY, bZ, b0, cv, cw, cx, cy, le, lf, lg, lh, cz int32
	var cA, cB, cC, li, lj, ao, ap, lk, F, G, H, I, ll, o, p, q int32
	var r, s, t, e, f, c, g, h, i, j, lm, ln, aq, ar, as, at int32
	var au, av, lo, lp, b1, b2, b3, b4, b5, aw, ax, ay, az, aA, lq, lr int32
	var b6, b7, b8, b9, cD, cE, cF, cG, ls, lt, ca, cb, cc, cH, cI, cJ int32
	var lu, lv, bb, bc, cK, lw, lx, ly, dy, dz, lz, lA, tu, tv, tw, dA int32
	var dB, lB, lC, lD, lE, k, l, tx, lF, ty, tz, dC, lG, cL, tA, lH int32
	var lI, tB, tC, tD, tE, tF, tG, lJ, dD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lT, ob, oy, ph, pu, pH, pX, p5, qL, qY, re, rm, r2, si, sq, sZ
	_, _ = tf, tn
	lK = m.G0
	b = lK - 256
	m.G0 = b
	lL = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[2])))
	if dE == 0 {
		goto bq
	}
	if dE != l0 {
		goto br
	}
	dD = 0
G:
	m.G0 = b + 256
	return dD
bq:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dF {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dF + 1
bs:
	dG = m.G1
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[2]))) = l0
	cd = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[3]))) = cd
	cM = 0
	if cd != 0 {
		goto bt
	}
	k = cM
	l = 1
a:
	tx = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[2])))
	if lF == 0 {
		goto bu
	}
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[3])))
	if k^1|base.B2i32(tz == 0) != 0 {
		cL = lF
		goto bv
	}
	dC = m.G1
	Fn3473(m, dC+39650, l, dC+2666)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[2])))
	if lG == 0 {
		goto g
	}
	cL = lG
bv:
	tA = m.G1
	*(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[2]))) = 0
	lH = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lH {
		goto g
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lI
	if lI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
g:
	tF = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[2])))
	if tG != 0 {
		goto bw
	}
	lJ = -1
bx:
	dD = lJ
	goto G
br:
	lM = m.G1
	lN = m.G6
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	m.Env.PyErr_SetString(m, lO, lM+91602)
	a = m.M
	dD = -1
	goto G
bt:
	dH = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dH {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dH + 1
by:
	dI = m.G1
	dJ = m.Env.PyImport_AddModuleRef(m, dI+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[4]))) = dJ
	if dJ == 0 {
		k = cM
		l = 1
		goto a
	}
	dK = m.G1
	dL = m.Env.PyImport_AddModuleRef(m, dK+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[5]))) = dL
	if dL == 0 {
		k = cM
		l = 1
		goto a
	}
	dM = 0
	cN = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[2])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[4])))
	lR = m.Env.PyObject_SetAttrString(m, lP, cN+76223, lQ)
	a = m.M
	if !(dM <= lR) {
		k = dM
		l = 1
		goto a
	}
	lS = m.G7
	cO = *(*int32)(unsafe.Add(a, uint32(lS)))
	if cO&-65536 == 51314688 {
		goto bz
	}
	dN = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cO) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cO)>>(uint(dN)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cP + 39655
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cP + 49329
	dO = b + 48
	lT = m.Env.PyOS_snprintf(m, dO, int32(200), cP+66380, b+dN)
	a = m.M
	dP = 1
	cQ = 0
	lU = m.Env.PyErr_WarnEx(m, cQ, dO, dP)
	a = m.M
	if lU < cQ {
		k = cQ
		l = dP
		goto a
	}
bz:
	dQ = 0
	lV = m.G1
	dR = m.Env.PyTuple_New(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[6]))) = dR
	if dR == 0 {
		k = dQ
		l = 1
		goto a
	}
	dS = 0
	dT = m.G1
	dU = m.Env.PyBytes_FromStringAndSize(m, dT+95378, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[7]))) = dU
	if dU == 0 {
		k = dS
		l = 1
		goto a
	}
	dV = 0
	dW = m.G1
	dX = m.Env.PyUnicode_FromStringAndSize(m, dW+95378, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[8]))) = dX
	if dX == 0 {
		k = dV
		l = 1
		goto a
	}
	cR = 0
	aa = m.Env.PyBytes_FromStringAndSize(m, cR, int32(8194))
	a = m.M
	if aa == cR {
		k = cR
		l = 1
		goto a
	}
	bx = aa + 16
	dY = 0
	dZ = dY
	cS = dY
bA:
	lW = m.G1
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(lW+198720+cS))))
	bd = dZ
	ce = lX | 65280
	aQ = cS + 1
bB:
	if ce&1 == 0 {
		goto bC
	}
	lY = m.G1
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(lY+198720+aQ))))
	*(*uint8)(unsafe.Add(a, uint32(bx+bd))) = uint8(lZ)
	d0 = 1
	cg = bd + d0
	ch = aQ + d0
bD:
	if 8194 <= uint32(cg) {
		goto bE
	}
	if ce&512 == 0 {
		dZ = cg
		cS = ch
		goto bA
	}
	bd = cg
	ce = int32(uint32(ce) >> 1)
	aQ = ch
	goto bB
bE:
	if ch != 2911 {
		goto bF
	}
	cX = 0
	ci = cX
	cY = cX
	cZ = cX
bG:
	l4 = m.G1
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(l4+198160+ci))))
	d4 = l5 & 1023
	d5 = 0
	cj = m.Env.PyUnicode_DecodeUTF8(m, bx+cY, d4, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	if cj == d5 {
		ck = cj
		goto H
	}
	if uint32(cZ) < 32 {
		ck = cj
		goto H
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ck = l6
H:
	if ck != 0 {
		goto bH
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d6 {
		goto r
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d7
	if d7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	k = 0
	l = 1
	goto a
bC:
	d1 = aQ + 2
	l1 = m.G1
	d2 = l1 + 198720 + aQ
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(d2))))
	cT = d3 & 255
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d2+1))))
	if d3 <= -1 {
		goto bI
	}
	cU = d1
	cf = by
	cV = cT
I:
	cW = cf + 3
	if cW == 0 {
		goto bJ
	}
	base.MemoryCopy(m, bx+bd, bx+(bd-(cV+cf))+-3, cW)
bJ:
	cg = cW + bd
	ch = cU
	goto bD
bI:
	if !(base.I32_extend8_s(by) < 0) {
		cU = d1
		cf = by & 31
		cV = by<<2&384 + cT
		goto I
	}
	l2 = m.G1
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+198720+aQ+2))))
	cU = aQ + 3
	cf = l3
	cV = by<<7&16256 + cT
	goto I
J:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	k = lD
	l = lE
	goto a
bF:
	tu = m.G1
	tv = m.G6
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	m.Env.PyErr_SetString(m, tw, tu+64509)
	a = m.M
	dA = 0
	dB = 1
	lB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lB {
		k = dA
		l = dB
		goto a
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lC
	if lC != 0 {
		k = dA
		l = dB
		goto a
	}
	lD = dA
	lE = dB
	goto J
bK:
	l8 = m.G1
	aN = bx + d8
	ea = m.Env.PyBytes_FromStringAndSize(m, aN, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[9]))) = ea
	if ea == 0 {
		goto h
	}
	l9 = m.G1
	eb = m.Env.PyBytes_FromStringAndSize(m, aN+78, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[10]))) = eb
	if eb == 0 {
		goto h
	}
	ma = m.G1
	ec = m.Env.PyBytes_FromStringAndSize(m, aN+142, int32(69))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[11]))) = ec
	if ec == 0 {
		goto h
	}
	mb = m.G1
	ed = m.Env.PyBytes_FromStringAndSize(m, aN+211, int32(61))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[12]))) = ed
	if ed == 0 {
		goto h
	}
	mc = m.G1
	ee = m.Env.PyBytes_FromStringAndSize(m, aN+272, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[13]))) = ee
	if ee == 0 {
		goto h
	}
	md = m.G1
	ef = m.Env.PyBytes_FromStringAndSize(m, aN+280, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[14]))) = ef
	if ef == 0 {
		goto h
	}
	me = m.G1
	eg = m.Env.PyBytes_FromStringAndSize(m, aN+314, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[15]))) = eg
	if eg == 0 {
		goto h
	}
	mf = m.G1
	eh = m.Env.PyBytes_FromStringAndSize(m, aN+337, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[16]))) = eh
	if eh == 0 {
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ei {
		goto K
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ej
	if ej != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	c0 = 180
bL:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg+842660+c0)))
	mi = m.Env.PyObject_Hash(m, mh)
	a = m.M
	if mi == -1 {
		goto r
	}
	ek = c0 + 4
	if ek != 760 {
		c0 = ek
		goto bL
	}
	mj = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = mj
	el = 1
	bz = m.Env.PyTuple_Pack(m, el, b)
	a = m.M
	if bz == 0 {
		goto bM
	}
	em = m.G1
	en = Fn3457(m, 0, em+685392, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[17]))) = en
	eo = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eo {
		eq = en
		goto bN
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ep
	if ep != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bO:
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[17])))
	eq = ml
bN:
	if eq != 0 {
		goto L
	}
bM:
	mm = m.Env.PyErr_Occurred(m)
	a = m.M
	if mm == 0 {
		goto L
	}
	k = 1
	l = el
	goto a
bH:
	l7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l7+842660+ci+180))) = ck
	d8 = cY + d4
	d9 = cZ + 1
	if d9 != 137 {
		ci = ci + 4
		cY = d8
		cZ = d9
		goto bG
	}
	goto bK
h:
	dy = 0
	dz = 1
	lz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lz {
		k = dy
		l = dz
		goto a
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lA
	if lA == 0 {
		lD = dy
		lE = dz
		goto J
	}
	k = dy
	l = dz
	goto a
L:
	mn = m.Env.PyErr_Occurred(m)
	a = m.M
	if mn != 0 {
		goto e
	}
	c1 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[17])))
	er = 0
	es = Fn3457(m, mo, c1+685480, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[18]))) = es
	if es == er {
		goto bP
	}
	et = m.G1
	eu = 0
	ev = Fn3457(m, eu, et+685500, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[19]))) = ev
	if ev != 0 {
		goto bQ
	}
bP:
	mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if mp != 0 {
		goto e
	}
bQ:
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[20])))
	if mr == 0 {
		goto bR
	}
	c2 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[2])))
	mt = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[21])))
	mu = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[22])))
	mv = m.Env.PyObject_SetAttr(m, ms, mt, mu)
	a = m.M
	if mv < 0 {
		goto e
	}
bR:
	c3 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if c3 == 0 {
		goto e
	}
	mw = m.G1
	mx = m.Env.PyDict_GetItemString(m, c3, mw+39655)
	a = m.M
	if mx != 0 {
		goto bS
	}
	ew = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[2])))
	mz = m.Env.PyDict_SetItemString(m, c3, ew+39655, my)
	a = m.M
	if mz < 0 {
		goto e
	}
bS:
	aB = m.G1
	c4 = m.G9
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[23]))) = c4
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[24]))) = c4
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[25]))) = c4
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[26]))) = aB + 843384
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[27]))) = aB + 843304
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[28]))) = aB + 843268
	mA = Fn3458(m)
	a = m.M
	if mA < 0 {
		goto e
	}
	mB = Fn3459(m)
	a = m.M
	if mB < 0 {
		goto e
	}
	mC = Fn3460(m)
	a = m.M
	if mC < 0 {
		goto e
	}
	mD = Fn3461(m)
	a = m.M
	if mD < 0 {
		goto e
	}
	mE = Fn3462(m)
	a = m.M
	if mE < 0 {
		goto e
	}
	mF = Fn3463(m)
	a = m.M
	if mF < 0 {
		goto e
	}
	mG = Fn3464(m)
	a = m.M
	if mG < 0 {
		goto e
	}
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[29])))
	c5 = 0
	be = Fn3465(m, mI, c5, c5)
	a = m.M
	if be == c5 {
		goto e
	}
	c6 = 0
	ex = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[3])))
	mK = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[29])))
	mL = m.Env.PyDict_SetItem(m, mJ, mK, be)
	a = m.M
	if c6 <= mL {
		goto bT
	}
	F = 1
	G = be
	H = 0
	I = c6
d:
	ll = 0
	o = ll
	p = F
	q = G
	r = H
	s = I
	t = ll
c:
	e = o
	f = p
	c = q
	g = r
	h = s
	i = t
	j = 0
b:
	lm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lm {
		goto M
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ln
	if ln != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if h == 0 {
		b1 = e
		b2 = f
		b3 = g
		b4 = i
		b5 = j
		goto s
	}
	aq = e
	ar = f
	as = g
	at = h
	au = i
	av = j
i:
	lo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lo {
		b1 = aq
		b2 = ar
		b3 = as
		b4 = au
		b5 = av
		goto s
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lp
	if lp != 0 {
		b1 = aq
		b2 = ar
		b3 = as
		b4 = au
		b5 = av
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	b1 = aq
	b2 = ar
	b3 = as
	b4 = au
	b5 = av
s:
	if b3 == 0 {
		b6 = b1
		b7 = b2
		b8 = b4
		b9 = b5
		goto t
	}
	aw = b1
	ax = b2
	ay = b3
	az = b4
	aA = b5
j:
	lq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lq {
		b6 = aw
		b7 = ax
		b8 = az
		b9 = aA
		goto t
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lr
	if lr != 0 {
		b6 = aw
		b7 = ax
		b8 = az
		b9 = aA
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	b6 = aw
	b7 = ax
	b8 = az
	b9 = aA
t:
	if b6 == 0 {
		ca = b7
		cb = b8
		cc = b9
		goto u
	}
	cD = b6
	cE = b7
	cF = b8
	cG = b9
bU:
	ls = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ls {
		ca = cE
		cb = cF
		cc = cG
		goto u
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = lt
	if lt != 0 {
		ca = cE
		cb = cF
		cc = cG
		goto u
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	ca = cE
	cb = cF
	cc = cG
u:
	if cb == 0 {
		bb = ca
		bc = cc
		goto v
	}
	cH = ca
	cI = cb
	cJ = cc
bV:
	lu = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lu {
		bb = cH
		bc = cJ
		goto v
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lv
	if lv != 0 {
		bb = cH
		bc = cJ
		goto v
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	bb = cH
	bc = cJ
v:
	cK = 1
	if bc == 0 {
		k = cK
		l = bb
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lw {
		k = cK
		l = bb
		goto a
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lx
	if lx != 0 {
		k = cK
		l = bb
		goto a
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	k = cK
	l = bb
	goto a
e:
	ly = 1
	k = ly
	l = ly
	goto a
bT:
	ey = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ey {
		goto N
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ez
	if ez != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
N:
	eA = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mM
	eB = 1
	mN = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[31])))
	aR = Fn3465(m, mN, b+48, eB)
	a = m.M
	if aR == 0 {
		k = eB
		l = 2
		goto a
	}
	eC = 2
	mO = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[30])))
	bf = Fn3466(m, aR, eD)
	a = m.M
	if bf == 0 {
		F = eC
		G = aR
		H = 0
		I = c6
		goto d
	}
	eE = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[3])))
	mR = m.Env.PyDict_SetItem(m, mQ, eD, bf)
	a = m.M
	if !(eE <= mR) {
		F = eC
		G = aR
		H = eE
		I = bf
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eF {
		goto O
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eG
	if eG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
O:
	eH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eH {
		goto P
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eI
	if eI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
P:
	eJ = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mS
	eK = 1
	mT = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[33])))
	aS = Fn3465(m, mT, b+48, eK)
	a = m.M
	if aS == 0 {
		k = eK
		l = 3
		goto a
	}
	eL = 3
	mU = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[32])))
	bg = Fn3466(m, aS, eM)
	a = m.M
	if bg == 0 {
		ao = eL
		ap = aS
		goto f
	}
	eN = 0
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[3])))
	mX = m.Env.PyDict_SetItem(m, mW, eM, bg)
	a = m.M
	if mX < eN {
		F = eL
		G = aS
		H = eN
		I = bg
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eO {
		goto Q
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eP
	if eP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
Q:
	eQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
R:
	eS = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mY
	eT = 1
	mZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[35])))
	aT = Fn3465(m, mZ, b+48, eT)
	a = m.M
	if aT != 0 {
		goto bW
	}
	k = eT
	l = 5
	goto a
f:
	lk = 0
	F = ao
	G = ap
	H = lk
	I = lk
	goto d
bW:
	eU = 5
	m0 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[34])))
	bh = Fn3466(m, aT, eV)
	a = m.M
	if bh == 0 {
		ao = eU
		ap = aT
		goto f
	}
	eW = 0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[3])))
	m3 = m.Env.PyDict_SetItem(m, m2, eV, bh)
	a = m.M
	if m3 < eW {
		F = eU
		G = aT
		H = eW
		I = bh
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eX {
		goto S
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eY
	if eY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
S:
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eZ {
		goto T
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e0
	if e0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
T:
	e1 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m4
	e2 = 1
	m5 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[37])))
	aU = Fn3465(m, m5, b+48, e2)
	a = m.M
	if aU == 0 {
		k = e2
		l = 6
		goto a
	}
	e3 = 6
	m6 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[36])))
	bi = Fn3466(m, aU, e4)
	a = m.M
	if bi == 0 {
		ao = e3
		ap = aU
		goto f
	}
	e5 = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[3])))
	m9 = m.Env.PyDict_SetItem(m, m8, e4, bi)
	a = m.M
	if m9 < e5 {
		F = e3
		G = aU
		H = e5
		I = bi
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e6 {
		goto U
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e7
	if e7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
U:
	e8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e8 {
		goto V
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e9
	if e9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
V:
	fa = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = na
	fb = 1
	nb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[39])))
	aV = Fn3465(m, nb, b+48, fb)
	a = m.M
	if aV == 0 {
		k = fb
		l = 7
		goto a
	}
	fc = 7
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[38])))
	bj = Fn3466(m, aV, nd)
	a = m.M
	if bj == 0 {
		ao = fc
		ap = aV
		goto f
	}
	fd = 0
	fe = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[3])))
	nf = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[40])))
	ng = m.Env.PyDict_SetItem(m, ne, nf, bj)
	a = m.M
	if ng < fd {
		F = fc
		G = aV
		H = fd
		I = bj
		goto d
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ff {
		goto W
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fg
	if fg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
W:
	fh = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fh {
		goto X
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fi
	if fi != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
X:
	fj = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nh
	fk = 1
	ni = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[39])))
	aW = Fn3465(m, ni, b+48, fk)
	a = m.M
	if aW == 0 {
		k = fk
		l = 8
		goto a
	}
	fl = 8
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[41])))
	bk = Fn3466(m, aW, nk)
	a = m.M
	if bk == 0 {
		ao = fl
		ap = aW
		goto f
	}
	fm = 0
	fn = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[3])))
	nm = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[42])))
	nn = m.Env.PyDict_SetItem(m, nl, nm, bk)
	a = m.M
	if nn < fm {
		F = fl
		G = aW
		H = fm
		I = bk
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fo {
		goto Y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fp
	if fp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
Y:
	fq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fq {
		goto Z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fr
	if fr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Z:
	fs = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = no
	ft = 1
	np = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[44])))
	aX = Fn3465(m, np, b+48, ft)
	a = m.M
	if aX == 0 {
		k = ft
		l = 9
		goto a
	}
	fu = 9
	nq = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[43])))
	bl = Fn3466(m, aX, fv)
	a = m.M
	if bl == 0 {
		ao = fu
		ap = aX
		goto f
	}
	fw = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[3])))
	nt = m.Env.PyDict_SetItem(m, ns, fv, bl)
	a = m.M
	if nt < fw {
		F = fu
		G = aX
		H = fw
		I = bl
		goto d
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fx {
		goto aa
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fy
	if fy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aa:
	fz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fz {
		goto ab
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fA
	if fA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ab:
	fB = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nu
	fC = 1
	nv = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[46])))
	aY = Fn3465(m, nv, b+48, fC)
	a = m.M
	if aY == 0 {
		k = fC
		l = 10
		goto a
	}
	fD = 10
	nw = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[45])))
	bm = Fn3466(m, aY, fE)
	a = m.M
	if bm == 0 {
		ao = fD
		ap = aY
		goto f
	}
	fF = 0
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[3])))
	nz = m.Env.PyDict_SetItem(m, ny, fE, bm)
	a = m.M
	if nz < fF {
		F = fD
		G = aY
		H = fF
		I = bm
		goto d
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fG {
		goto ac
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fH
	if fH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ac:
	fI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fI {
		goto ad
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fJ
	if fJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ad:
	fK = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nA
	fL = 1
	nB = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[48])))
	aZ = Fn3465(m, nB, b+48, fL)
	a = m.M
	if aZ == 0 {
		k = fL
		l = 11
		goto a
	}
	fM = 11
	nC = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[47])))
	bn = Fn3466(m, aZ, fN)
	a = m.M
	if bn == 0 {
		ao = fM
		ap = aZ
		goto f
	}
	fO = 0
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[3])))
	nF = m.Env.PyDict_SetItem(m, nE, fN, bn)
	a = m.M
	if nF < fO {
		F = fM
		G = aZ
		H = fO
		I = bn
		goto d
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fP {
		goto ae
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fQ
	if fQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ae:
	fR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fR {
		goto af
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fS
	if fS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
af:
	fT = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nG
	fU = 1
	nH = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[50])))
	a0 = Fn3465(m, nH, b+48, fU)
	a = m.M
	if a0 == 0 {
		k = fU
		l = 12
		goto a
	}
	fV = 12
	nI = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[49])))
	bo = Fn3466(m, a0, fW)
	a = m.M
	if bo == 0 {
		ao = fV
		ap = a0
		goto f
	}
	fX = 0
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[3])))
	nL = m.Env.PyDict_SetItem(m, nK, fW, bo)
	a = m.M
	if nL < fX {
		F = fV
		G = a0
		H = fX
		I = bo
		goto d
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fY {
		goto ag
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fZ
	if fZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ag:
	f0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f0 {
		goto ah
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = f1
	if f1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ah:
	f2 = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nM
	c7 = 1
	nN = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[52])))
	a1 = Fn3465(m, nN, b+48, c7)
	a = m.M
	if a1 == 0 {
		k = c7
		l = 13
		goto a
	}
	f3 = 13
	nO = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[51])))
	bp = Fn3466(m, a1, f4)
	a = m.M
	if bp == 0 {
		ao = f3
		ap = a1
		goto f
	}
	f5 = 0
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[3])))
	nR = m.Env.PyDict_SetItem(m, nQ, f4, bp)
	a = m.M
	if nR < f5 {
		F = f3
		G = a1
		H = f5
		I = bp
		goto d
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f6 {
		goto ai
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f7
	if f7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ai:
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f8 {
		goto aj
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f9
	if f9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aj:
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[47])))
	bq = Fn3467(m, nT)
	a = m.M
	if bq == 0 {
		k = c7
		l = 16
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	ga = 16
	gb = 0
	L = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if L != 0 {
		goto bX
	}
	cv = gb
	cw = ga
	cx = bq
	cy = 0
w:
	le = 0
	o = cv
	p = cw
	q = cx
	r = le
	s = cy
	t = le
	goto c
ak:
	lj = 0
	o = W
	p = a2
	q = ab
	r = S
	s = lj
	t = lj
	goto c
o:
	li = 0
	aq = cz
	ar = cA
	as = cB
	at = cC
	au = li
	av = li
	goto i
al:
	cz = T
	cA = 29
	cB = ac
	cC = X
	goto o
am:
	cz = 0
	cA = lf
	cB = lg
	cC = lh
	goto o
bX:
	gc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gc {
		goto an
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gd
	if gd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
an:
	ge = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ge {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ge + 1
bY:
	S = Fn3468(m, L)
	a = m.M
	if S == 0 {
		cv = gb
		cw = ga
		cx = L
		cy = L
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gf {
		goto ao
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gg
	if gg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ao:
	ab = Fn3469(m, S)
	a = m.M
	if ab == 0 {
		cz = 0
		cA = 16
		cB = S
		cC = L
		goto o
	}
	a2 = 16
	c8 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[53])))
	nU = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[54])))
	nV = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[55])))
	W = Fn3470(m, ab, S, gh, gh, nU, nV)
	a = m.M
	if W == 0 {
		F = a2
		G = ab
		H = S
		I = L
		goto d
	}
	if S == L {
		goto bZ
	}
	gi = 0
	nW = m.G1
	nX = m.Env.PyDict_SetItemString(m, W, nW+76538, L)
	a = m.M
	if nX < gi {
		o = W
		p = a2
		q = ab
		r = S
		s = L
		t = gi
		goto c
	}
bZ:
	gj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gj {
		goto ap
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gk
	if gk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ap:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		goto ak
	}
	gl = 0
	gm = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[56])))
	nZ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[57])))
	n0 = m.Env.PyDict_SetItem(m, af, nY, nZ)
	a = m.M
	if n0 < gl {
		o = W
		p = a2
		q = ab
		r = S
		s = af
		t = gl
		goto c
	}
	gn = 0
	gp = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[58])))
	n2 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[59])))
	n3 = m.Env.PyDict_SetItem(m, af, n1, n2)
	a = m.M
	if n3 < gn {
		o = W
		p = a2
		q = ab
		r = S
		s = af
		t = gn
		goto c
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	n5 = m.G9
	n6 = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[60])))
	if n4 != n5 {
		goto b0
	}
	n7 = m.Env.PyDict_SetItem(m, W, gq, af)
	a = m.M
	gr = n7
b1:
	gs = 0
	if gr < gs {
		o = W
		p = a2
		q = ab
		r = S
		s = af
		t = gs
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gt {
		goto aq
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gu
	if gu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aq:
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[53])))
	a3 = Fn3471(m, ab, oa, S, W)
	a = m.M
	if a3 == 0 {
		goto ak
	}
	ob = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	gv = 0
	gw = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[3])))
	od = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[53])))
	oe = m.Env.PyDict_SetItem(m, oc, od, a3)
	a = m.M
	if oe < gv {
		o = W
		p = a2
		q = ab
		r = S
		s = a3
		t = gv
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gx {
		goto ar
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gy
	if gy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ar:
	gz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gz {
		goto as
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gA
	if gA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	gB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gB {
		goto at
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gC
	if gC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	gD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gD {
		goto au
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gE
	if gE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[47])))
	br = Fn3467(m, og)
	a = m.M
	if br != 0 {
		goto b2
	}
	k = 1
	l = 29
	goto a
b0:
	n8 = m.Env.PyObject_SetItem(m, W, gq, af)
	a = m.M
	gr = n8
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	N = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if N != 0 {
		goto b3
	}
	k6 = 29
	k7 = br
	k8 = 0
b4:
	k9 = 0
	aw = k9
	ax = k6
	ay = k7
	az = k9
	aA = k8
	goto j
l:
	e = B
	f = 72
	c = n
	g = bZ
	h = y
	i = b0
	j = 0
	goto b
m:
	e = B
	f = 72
	c = n
	g = Y
	h = y
	i = ad
	j = bY
	goto b
av:
	e = B
	f = 84
	c = n
	g = ld
	h = y
	i = 0
	j = aO
	goto b
x:
	e = B
	f = 87
	c = n
	g = dw
	h = y
	i = dx
	j = 0
	goto b
y:
	e = B
	f = 94
	c = n
	g = dv
	h = y
	i = 0
	j = aG
	goto b
n:
	e = bU
	f = 107
	c = v
	g = bV
	h = bW
	i = bX
	j = 0
	goto b
p:
	lc = 0
	o = lc
	p = cr
	q = cs
	r = lc
	s = ct
	t = cu
	goto c
k:
	e = a9
	f = 256
	c = J
	g = A
	h = ba
	i = D
	j = 0
	goto b
q:
	e = cp
	f = 305
	c = J
	g = A
	h = cq
	i = D
	j = 0
	goto b
b5:
	la = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < la {
		goto g
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = lb
	if lb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto g
b3:
	gF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gF {
		goto aw
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gG
	if gG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aw:
	gH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gH {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gH + 1
b6:
	cl = 29
	T = Fn3468(m, N)
	a = m.M
	if T == 0 {
		F = cl
		G = N
		H = N
		I = 0
		goto d
	}
	gI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gI {
		goto ax
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gJ
	if gJ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	gK = 0
	ac = Fn3469(m, T)
	a = m.M
	if ac == 0 {
		gL = 0
		o = T
		p = cl
		q = N
		r = gL
		s = gL
		t = gK
		goto c
	}
	c9 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[61])))
	oh = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[54])))
	oi = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[62])))
	X = Fn3470(m, ac, T, gM, gM, oh, oi)
	a = m.M
	if X == 0 {
		o = T
		p = cl
		q = N
		r = ac
		s = 0
		t = gK
		goto c
	}
	if T == N {
		goto b7
	}
	gN = 0
	oj = m.G1
	ok = m.Env.PyDict_SetItemString(m, X, oj+76538, N)
	a = m.M
	if ok < gN {
		o = T
		p = cl
		q = N
		r = ac
		s = X
		t = gN
		goto c
	}
b7:
	gO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gO {
		goto ay
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gP
	if gP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		goto al
	}
	gQ = 0
	da = 29
	gR = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[63])))
	om = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[64])))
	on = m.Env.PyDict_SetItem(m, ag, ol, om)
	a = m.M
	if on < gQ {
		o = T
		p = da
		q = ag
		r = ac
		s = X
		t = gQ
		goto c
	}
	gS = 0
	gT = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[65])))
	op = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[66])))
	oq = m.Env.PyDict_SetItem(m, ag, oo, op)
	a = m.M
	if oq < gS {
		o = T
		p = da
		q = ag
		r = ac
		s = X
		t = gS
		goto c
	}
	or = *(*int32)(unsafe.Add(a, uint32(X)+4))
	os = m.G9
	ot = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[60])))
	if or != os {
		goto b8
	}
	ou = m.Env.PyDict_SetItem(m, X, gU, ag)
	a = m.M
	gV = ou
b9:
	gW = 0
	if gV < gW {
		o = T
		p = da
		q = ag
		r = ac
		s = X
		t = gW
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gX {
		goto az
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gY
	if gY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[61])))
	a4 = Fn3471(m, ac, ox, T, X)
	a = m.M
	if a4 == 0 {
		goto al
	}
	oy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	gZ = 0
	g0 = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[3])))
	oA = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[61])))
	oB = m.Env.PyDict_SetItem(m, oz, oA, a4)
	a = m.M
	if gZ <= oB {
		goto ca
	}
	o = T
	p = 29
	q = a4
	r = ac
	s = X
	t = gZ
	goto c
b8:
	ov = m.Env.PyObject_SetItem(m, X, gU, ag)
	a = m.M
	gV = ov
	goto b9
ca:
	g1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g1 {
		goto aA
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = g2
	if g2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aA:
	g3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g3 {
		goto aB
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g4
	if g4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aB:
	g5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g5 {
		goto aC
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g6
	if g6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	g7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g7 {
		goto aD
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g8
	if g8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aD:
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[43])))
	bs = Fn3467(m, oD)
	a = m.M
	if bs == 0 {
		k = 1
		l = 69
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs
	O = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if O == 0 {
		g9 = 0
		cD = bs
		cE = 69
		cF = g9
		cG = g9
		goto bU
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ha {
		goto aE
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hb
	if hb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aE:
	hc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hc {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = hc + 1
cb:
	y = Fn3468(m, O)
	a = m.M
	if y == 0 {
		hd = 0
		aw = O
		ax = 69
		ay = O
		az = hd
		aA = hd
		goto j
	}
	he = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < he {
		goto aF
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hf
	if hf != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	hg = 69
	B = Fn3469(m, y)
	a = m.M
	if B == 0 {
		lf = hg
		lg = O
		lh = y
		goto am
	}
	hh = 0
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[38])))
	oE = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[54])))
	n = Fn3470(m, B, y, hj, hj, oE, hh)
	a = m.M
	if n == 0 {
		aq = B
		ar = hg
		as = O
		at = y
		au = hh
		av = 0
		goto i
	}
	if y == O {
		goto cc
	}
	hk = 0
	oF = m.G1
	oG = m.Env.PyDict_SetItemString(m, n, oF+76538, O)
	a = m.M
	if !(hk <= oG) {
		o = B
		p = 69
		q = n
		r = O
		s = y
		t = hk
		goto c
	}
cc:
	hl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hl {
		goto aG
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hm
	if hm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aG:
	bA = 69
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		cv = B
		cw = bA
		cx = n
		cy = y
		goto w
	}
	hn = 0
	ho = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[67])))
	oI = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[40])))
	oJ = m.Env.PyDict_SetItem(m, aC, oH, oI)
	a = m.M
	if oJ < hn {
		o = B
		p = bA
		q = n
		r = aC
		s = y
		t = hn
		goto c
	}
	oK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oL = m.G9
	oM = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[60])))
	if oK != oL {
		goto cd
	}
	oN = m.Env.PyDict_SetItem(m, n, hp, aC)
	a = m.M
	hq = oN
ce:
	hr = 0
	if hq < hr {
		o = B
		p = bA
		q = n
		r = aC
		s = y
		t = hr
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hs {
		goto aH
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ht
	if ht != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aH:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y != 0 {
		goto cf
	}
	hu = 0
	bZ = hu
	b0 = hu
	goto l
cd:
	oO = m.Env.PyObject_SetItem(m, n, hp, aC)
	a = m.M
	hq = oO
	goto ce
cf:
	hv = 0
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[68])))
	oR = m.G5
	oS = m.Env.PyDict_SetItem(m, Y, oQ, oR)
	a = m.M
	if oS < hv {
		bZ = Y
		b0 = hv
		goto l
	}
	hw = 0
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[69])))
	oV = m.G5
	oW = m.Env.PyDict_SetItem(m, Y, oU, oV)
	a = m.M
	if oW < hw {
		bZ = Y
		b0 = hw
		goto l
	}
	db = 0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[70])))
	oZ = m.G12
	o0 = m.Env.PyDict_SetItem(m, Y, oY, oZ)
	a = m.M
	if o0 < db {
		bZ = Y
		b0 = db
		goto l
	}
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		bZ = Y
		b0 = db
		goto l
	}
	hx = 0
	hy = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[63])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[71])))
	o3 = m.Env.PyDict_SetItem(m, ad, o1, o2)
	a = m.M
	if o3 < hx {
		bY = hx
		goto m
	}
	hz = 0
	hA = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[68])))
	o5 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[72])))
	o6 = m.Env.PyDict_SetItem(m, ad, o4, o5)
	a = m.M
	if o6 < hz {
		bY = hz
		goto m
	}
	hB = 0
	hC = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[69])))
	o8 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[72])))
	o9 = m.Env.PyDict_SetItem(m, ad, o7, o8)
	a = m.M
	if o9 < hB {
		bY = hB
		goto m
	}
	hD = 0
	hE = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[70])))
	pb = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[73])))
	pc = m.Env.PyDict_SetItem(m, ad, pa, pb)
	a = m.M
	if pc < hD {
		bY = hD
		goto m
	}
	dc = 0
	bB = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[74])))
	pe = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[54])))
	pf = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3])))
	pg = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[75])))
	ak = Fn3472(m, bB+685216, dc, pd, pe, pf, pg)
	a = m.M
	if ak == dc {
		bY = dc
		goto m
	}
	ph = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = Y
	hF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hF {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hF + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = ad
	hG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hG {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = hG + 1
ch:
	hH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hH {
		goto aI
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hI
	if hI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aI:
	hJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hJ {
		goto aJ
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hK
	if hK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aJ:
	pi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pj = m.G9
	pk = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[76])))
	if pi != pj {
		goto ci
	}
	pl = m.Env.PyDict_SetItem(m, n, hL, ak)
	a = m.M
	hM = pl
cj:
	hN = 0
	if hN <= hM {
		goto ck
	}
	e = B
	f = 72
	c = n
	g = hN
	h = y
	i = 0
	j = ak
	goto b
ci:
	pm = m.Env.PyObject_SetItem(m, n, hL, ak)
	a = m.M
	hM = pm
	goto cj
ck:
	hO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hO {
		goto aK
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hP
	if hP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aK:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		goto cl
	}
	hQ = 0
	hW = hQ
	hX = hQ
cm:
	e = B
	f = 84
	c = n
	g = hW
	h = y
	i = hX
	j = 0
	goto b
cn:
	hY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hY {
		goto aL
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hZ
	if hZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aL:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE != 0 {
		goto co
	}
	h0 = 0
	dw = h0
	dx = h0
	goto x
cl:
	hR = 0
	hS = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[77])))
	po = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[78])))
	pp = m.Env.PyDict_SetItem(m, aO, pn, po)
	a = m.M
	if pp < hR {
		ld = hR
		goto av
	}
	dd = 0
	bC = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[79])))
	pr = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[54])))
	ps = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[3])))
	pt = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[80])))
	aD = Fn3472(m, bC+685232, dd, pq, pr, ps, pt)
	a = m.M
	if aD == dd {
		ld = dd
		goto av
	}
	pu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = aO
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bD {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bD + 1
	if bD == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bD
	if bD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
z:
	pv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pw = m.G9
	px = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[81])))
	if pv != pw {
		goto cp
	}
	py = m.Env.PyDict_SetItem(m, n, hT, aD)
	a = m.M
	hU = py
cq:
	hV = 0
	if hV <= hU {
		goto cn
	}
	hW = hV
	hX = aD
	goto cm
cp:
	pz = m.Env.PyObject_SetItem(m, n, hT, aD)
	a = m.M
	hU = pz
	goto cq
co:
	h1 = 0
	h2 = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[77])))
	pB = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[36])))
	pC = m.Env.PyDict_SetItem(m, aE, pA, pB)
	a = m.M
	if pC < h1 {
		dw = h1
		dx = aE
		goto x
	}
	de = 0
	bE = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[82])))
	pE = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[54])))
	pF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[3])))
	pG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[83])))
	aF = Fn3472(m, bE+685248, de, pD, pE, pF, pG)
	a = m.M
	if aF == de {
		dw = de
		dx = aE
		goto x
	}
	pH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = aE
	bF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bF {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bF + 1
	if bF == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bF
	if bF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	pI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pJ = m.G9
	pK = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[84])))
	if pI != pJ {
		goto cr
	}
	pL = m.Env.PyDict_SetItem(m, n, h3, aF)
	a = m.M
	h4 = pL
cs:
	h5 = 0
	if h5 <= h4 {
		goto ct
	}
	e = B
	f = 87
	c = n
	g = h5
	h = y
	i = 0
	j = aF
	goto b
cr:
	pM = m.Env.PyObject_SetItem(m, n, h3, aF)
	a = m.M
	h4 = pM
	goto cs
ct:
	h6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h6 {
		goto aM
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = h7
	if h7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aM:
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG != 0 {
		goto cu
	}
	h8 = 0
	ig = h8
	ih = h8
cv:
	e = B
	f = 94
	c = n
	g = ig
	h = y
	i = ih
	j = 0
	goto b
cw:
	ii = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ii {
		goto aN
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ij
	if ij != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aN:
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[38])))
	a5 = Fn3471(m, B, p4, y, n)
	a = m.M
	if a5 == 0 {
		cv = B
		cw = bA
		cx = n
		cy = y
		goto w
	}
	p5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	ik = 0
	il = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[3])))
	p7 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[38])))
	p8 = m.Env.PyDict_SetItem(m, p6, p7, a5)
	a = m.M
	if p8 < ik {
		o = B
		p = bA
		q = n
		r = ik
		s = y
		t = a5
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < im {
		goto aO
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = in
	if in != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aO:
	io = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < io {
		goto aP
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ip
	if ip != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aP:
	iq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iq {
		goto aQ
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ir
	if ir != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aQ:
	is = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < is {
		goto aR
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = it
	if it != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aR:
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[38])))
	bt = Fn3467(m, qa)
	a = m.M
	if bt != 0 {
		goto cx
	}
	k = 1
	l = 107
	goto a
cu:
	h9 = 0
	ia = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[85])))
	pO = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[49])))
	pP = m.Env.PyDict_SetItem(m, aG, pN, pO)
	a = m.M
	if pP < h9 {
		dv = h9
		goto y
	}
	df = 0
	ib = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[77])))
	pR = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[86])))
	pS = m.Env.PyDict_SetItem(m, aG, pQ, pR)
	a = m.M
	if pS < df {
		dv = df
		goto y
	}
	bG = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[87])))
	pU = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[54])))
	pV = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[3])))
	pW = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[88])))
	aH = Fn3472(m, bG+685264, 8, pT, pU, pV, pW)
	a = m.M
	if aH == 0 {
		dv = df
		goto y
	}
	pX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+76)) = aG
	bH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bH {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bH + 1
	if bH == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bH
	if bH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	pY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pZ = m.G9
	p0 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[89])))
	if pY != pZ {
		goto cy
	}
	p1 = m.Env.PyDict_SetItem(m, n, ic, aH)
	a = m.M
	id = p1
cz:
	ie = 0
	if ie <= id {
		goto cw
	}
	ig = ie
	ih = aH
	goto cv
cy:
	p2 = m.Env.PyObject_SetItem(m, n, ic, aH)
	a = m.M
	id = p2
	goto cz
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	iu = 107
	dg = 0
	P = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if P == dg {
		lf = iu
		lg = dg
		lh = bt
		goto am
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iv {
		goto aS
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iw
	if iw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aS:
	ix = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ix {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ix + 1
cA:
	v = Fn3468(m, P)
	a = m.M
	if v == 0 {
		cz = P
		cA = iu
		cB = dg
		cC = P
		goto o
	}
	iy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iy {
		goto aT
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iz
	if iz != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aT:
	iA = 0
	u = Fn3469(m, v)
	a = m.M
	if u == 0 {
		iB = 0
		bU = P
		bV = iA
		bW = iB
		bX = iB
		goto n
	}
	dh = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[90])))
	qb = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[54])))
	qc = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[91])))
	d = Fn3470(m, u, v, iC, iC, qb, qc)
	a = m.M
	if d == 0 {
		bU = P
		bV = iA
		bW = u
		bX = 0
		goto n
	}
	if v == P {
		goto cB
	}
	iD = 0
	qd = m.G1
	qe = m.Env.PyDict_SetItemString(m, d, qd+76538, P)
	a = m.M
	if qe < iD {
		bU = P
		bV = iD
		bW = u
		bX = d
		goto n
	}
cB:
	iE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iE {
		goto aU
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iF
	if iF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aU:
	ae = 142
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		cr = ae
		cs = v
		ct = u
		cu = d
		goto p
	}
	iG = 0
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[68])))
	qh = m.G5
	qi = m.Env.PyDict_SetItem(m, C, qg, qh)
	a = m.M
	if qi < iG {
		o = C
		p = ae
		q = v
		r = iG
		s = u
		t = d
		goto c
	}
	iH = 0
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[92])))
	ql = m.G5
	qm = m.Env.PyDict_SetItem(m, C, qk, ql)
	a = m.M
	if qm < iH {
		o = C
		p = ae
		q = v
		r = iH
		s = u
		t = d
		goto c
	}
	iI = 0
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[69])))
	qp = m.G5
	qq = m.Env.PyDict_SetItem(m, C, qo, qp)
	a = m.M
	if qq < iI {
		o = C
		p = ae
		q = v
		r = iI
		s = u
		t = d
		goto c
	}
	di = 0
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[70])))
	qt = m.G12
	qu = m.Env.PyDict_SetItem(m, C, qs, qt)
	a = m.M
	if qu < di {
		o = C
		p = ae
		q = v
		r = di
		s = u
		t = d
		goto c
	}
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		o = C
		p = ae
		q = v
		r = di
		s = u
		t = d
		goto c
	}
	iJ = 0
	iK = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[68])))
	qw = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[93])))
	qx = m.Env.PyDict_SetItem(m, U, qv, qw)
	a = m.M
	if qx < iJ {
		e = C
		f = ae
		c = v
		g = iJ
		h = u
		i = d
		j = U
		goto b
	}
	iL = 0
	iM = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[92])))
	qz = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[94])))
	qA = m.Env.PyDict_SetItem(m, U, qy, qz)
	a = m.M
	if qA < iL {
		e = C
		f = ae
		c = v
		g = iL
		h = u
		i = d
		j = U
		goto b
	}
	iN = 0
	iO = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[69])))
	qC = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[95])))
	qD = m.Env.PyDict_SetItem(m, U, qB, qC)
	a = m.M
	if qD < iN {
		e = C
		f = ae
		c = v
		g = iN
		h = u
		i = d
		j = U
		goto b
	}
	iP = 0
	iQ = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[70])))
	qF = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[96])))
	qG = m.Env.PyDict_SetItem(m, U, qE, qF)
	a = m.M
	if qG < iP {
		e = C
		f = ae
		c = v
		g = iP
		h = u
		i = d
		j = U
		goto b
	}
	dj = 0
	bI = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[97])))
	qI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[54])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[3])))
	qK = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[98])))
	al = Fn3472(m, bI+685280, dj, qH, qI, qJ, qK)
	a = m.M
	if al == dj {
		e = C
		f = ae
		c = v
		g = dj
		h = u
		i = d
		j = U
		goto b
	}
	qL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = C
	iR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iR {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = iR + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = U
	iS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iS {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = iS + 1
cD:
	iT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iT {
		goto aV
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iU
	if iU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aV:
	iV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iV {
		goto aW
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iW
	if iW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aW:
	qM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qN = m.G9
	qO = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[76])))
	if qM != qN {
		goto cE
	}
	qP = m.Env.PyDict_SetItem(m, d, iX, al)
	a = m.M
	iY = qP
cF:
	iZ = 0
	if iZ <= iY {
		goto cG
	}
	o = iZ
	p = ae
	q = v
	r = al
	s = u
	t = d
	goto c
cE:
	qQ = m.Env.PyObject_SetItem(m, d, iX, al)
	a = m.M
	iY = qQ
	goto cF
cG:
	i0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i0 {
		goto aX
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i1
	if i1 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	cm = 199
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		cr = cm
		cs = v
		ct = u
		cu = d
		goto p
	}
	i2 = 0
	i3 = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[77])))
	qS = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[78])))
	qT = m.Env.PyDict_SetItem(m, aI, qR, qS)
	a = m.M
	if qT < i2 {
		o = i2
		p = cm
		q = v
		r = aI
		s = u
		t = d
		goto c
	}
	dk = 0
	bJ = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[99])))
	qV = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[54])))
	qW = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[3])))
	qX = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[100])))
	aJ = Fn3472(m, bJ+685296, dk, qU, qV, qW, qX)
	a = m.M
	if aJ == dk {
		o = dk
		p = cm
		q = v
		r = aI
		s = u
		t = d
		goto c
	}
	qY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = aI
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bK {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bK + 1
	if bK == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bK
	if bK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
C:
	qZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q0 = m.G9
	q1 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[81])))
	if qZ != q0 {
		goto cH
	}
	q2 = m.Env.PyDict_SetItem(m, d, i4, aJ)
	a = m.M
	i5 = q2
cI:
	i6 = 0
	if i6 <= i5 {
		goto cJ
	}
	e = 0
	f = cm
	c = v
	g = i6
	h = u
	i = d
	j = aJ
	goto b
cH:
	q3 = m.Env.PyObject_SetItem(m, d, i4, aJ)
	a = m.M
	i5 = q3
	goto cI
cJ:
	i7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i7 {
		goto aY
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i8
	if i8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aY:
	bL = 204
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		cr = bL
		cs = v
		ct = u
		cu = d
		goto p
	}
	i9 = 0
	ja = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[85])))
	q5 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[49])))
	q6 = m.Env.PyDict_SetItem(m, ah, q4, q5)
	a = m.M
	if !(i9 <= q6) {
		e = 0
		f = bL
		c = v
		g = i9
		h = u
		i = d
		j = ah
		goto b
	}
	dl = 0
	jb = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[77])))
	q8 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[101])))
	q9 = m.Env.PyDict_SetItem(m, ah, q7, q8)
	a = m.M
	if !(dl <= q9) {
		e = 0
		f = bL
		c = v
		g = dl
		h = u
		i = d
		j = ah
		goto b
	}
	bM = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[102])))
	rb = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[54])))
	rc = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[3])))
	rd = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[103])))
	aK = Fn3472(m, bM+685312, 8, ra, rb, rc, rd)
	a = m.M
	if aK == 0 {
		e = 0
		f = bL
		c = v
		g = dl
		h = u
		i = d
		j = ah
		goto b
	}
	re = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = ah
	bN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bN {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bN + 1
	if bN == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bN
	if bN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	rf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rg = m.G9
	rh = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[89])))
	if rf != rg {
		goto cK
	}
	ri = m.Env.PyDict_SetItem(m, d, jc, aK)
	a = m.M
	jd = ri
cL:
	je = 0
	if je <= jd {
		goto cM
	}
	o = je
	p = bL
	q = v
	r = aK
	s = u
	t = d
	goto c
cK:
	rj = m.Env.PyObject_SetItem(m, d, jc, aK)
	a = m.M
	jd = rj
	goto cL
cM:
	jf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jf {
		goto aZ
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jg
	if jg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aZ:
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[90])))
	a6 = Fn3471(m, u, rl, v, d)
	a = m.M
	if a6 == 0 {
		jh = 0
		bU = jh
		bV = jh
		bW = u
		bX = d
		goto n
	}
	rm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	ji = 0
	jj = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[3])))
	ro = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[90])))
	rp = m.Env.PyDict_SetItem(m, rn, ro, a6)
	a = m.M
	if rp < ji {
		bU = ji
		bV = a6
		bW = u
		bX = d
		goto n
	}
	jk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jk {
		goto a0
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jl
	if jl != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a0:
	jm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jm {
		goto a1
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jn
	if jn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	jo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jo {
		goto a2
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jp
	if jp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a2:
	jq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jq {
		goto a3
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jr
	if jr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a3:
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[38])))
	bu = Fn3467(m, rr)
	a = m.M
	if bu == 0 {
		k = 1
		l = 224
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu
	js = 224
	jt = 0
	Q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Q == 0 {
		F = js
		G = bu
		H = jt
		I = 0
		goto d
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ju {
		goto a4
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jv
	if jv != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a4:
	jw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jw {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = jw + 1
cN:
	D = Fn3468(m, Q)
	a = m.M
	if D == 0 {
		F = js
		G = Q
		H = jt
		I = Q
		goto d
	}
	jx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jx {
		goto a5
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jy
	if jy != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a5:
	J = Fn3469(m, D)
	a = m.M
	if J == 0 {
		dm = 0
		aq = dm
		ar = 224
		as = dm
		at = Q
		au = D
		av = dm
		goto i
	}
	cn = 224
	dn = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[41])))
	rs = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[54])))
	rt = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[104])))
	A = Fn3470(m, J, D, jz, jz, rs, rt)
	a = m.M
	if A == 0 {
		cr = cn
		cs = J
		ct = Q
		cu = D
		goto p
	}
	if D == Q {
		goto cO
	}
	jA = 0
	ru = m.G1
	rv = m.Env.PyDict_SetItemString(m, A, ru+76538, Q)
	a = m.M
	if rv < jA {
		o = jA
		p = cn
		q = J
		r = A
		s = Q
		t = D
		goto c
	}
cO:
	jB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jB {
		goto a6
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jC
	if jC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a6:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		jD = 0
		a9 = jD
		ba = jD
		goto k
	}
	jE = 0
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[105])))
	ry = m.G5
	rz = m.Env.PyDict_SetItem(m, E, rx, ry)
	a = m.M
	if rz < jE {
		a9 = jE
		ba = E
		goto k
	}
	jF = 0
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[68])))
	rC = m.G5
	rD = m.Env.PyDict_SetItem(m, E, rB, rC)
	a = m.M
	if rD < jF {
		a9 = jF
		ba = E
		goto k
	}
	jG = 0
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[69])))
	rG = m.G5
	rH = m.Env.PyDict_SetItem(m, E, rF, rG)
	a = m.M
	if rH < jG {
		a9 = jG
		ba = E
		goto k
	}
	do = 0
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[70])))
	rK = m.G12
	rL = m.Env.PyDict_SetItem(m, E, rJ, rK)
	a = m.M
	if rL < do {
		a9 = do
		ba = E
		goto k
	}
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		a9 = do
		ba = E
		goto k
	}
	jH = 0
	jI = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[105])))
	rN = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[106])))
	rO = m.Env.PyDict_SetItem(m, V, rM, rN)
	a = m.M
	if !(jH <= rO) {
		e = jH
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	jJ = 0
	jK = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[68])))
	rQ = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[93])))
	rR = m.Env.PyDict_SetItem(m, V, rP, rQ)
	a = m.M
	if !(jJ <= rR) {
		e = jJ
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	jL = 0
	jM = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[69])))
	rT = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[95])))
	rU = m.Env.PyDict_SetItem(m, V, rS, rT)
	a = m.M
	if !(jL <= rU) {
		e = jL
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	jN = 0
	jO = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[70])))
	rW = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[107])))
	rX = m.Env.PyDict_SetItem(m, V, rV, rW)
	a = m.M
	if !(jN <= rX) {
		e = jN
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	jP = 0
	bO = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[108])))
	rZ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[54])))
	r0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[3])))
	r1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[109])))
	am = Fn3472(m, bO+685328, jP, rY, rZ, r0, r1)
	a = m.M
	if am == 0 {
		e = jP
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	r2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+68)) = E
	jQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jQ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = jQ + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = V
	jR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jR {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = jR + 1
cQ:
	jS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jS {
		goto a7
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jT
	if jT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a7:
	jU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jU {
		goto a8
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jV
	if jV != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a8:
	r3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	r4 = m.G9
	r5 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[76])))
	if r3 != r4 {
		goto cR
	}
	r6 = m.Env.PyDict_SetItem(m, A, jW, am)
	a = m.M
	jX = r6
cS:
	jY = 0
	if jY <= jX {
		goto cT
	}
	a9 = am
	ba = jY
	goto k
cR:
	r7 = m.Env.PyObject_SetItem(m, A, jW, am)
	a = m.M
	jX = r7
	goto cS
cT:
	jZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jZ {
		goto a9
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = j0
	if j0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a9:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		j1 = 0
		cp = j1
		cq = j1
		goto q
	}
	j2 = 0
	j3 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[85])))
	r9 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[49])))
	sa = m.Env.PyDict_SetItem(m, ai, r8, r9)
	a = m.M
	if sa < j2 {
		cp = ai
		cq = j2
		goto q
	}
	dp = 0
	j4 = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[77])))
	sc = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[86])))
	sd = m.Env.PyDict_SetItem(m, ai, sb, sc)
	a = m.M
	if sd < dp {
		cp = ai
		cq = dp
		goto q
	}
	bP = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[110])))
	sf = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[54])))
	sg = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[3])))
	sh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[111])))
	aL = Fn3472(m, bP+685344, 8, se, sf, sg, sh)
	a = m.M
	if aL == 0 {
		cp = ai
		cq = dp
		goto q
	}
	si = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = ai
	bQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bQ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ + 1
	if bQ == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	sj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	sk = m.G9
	sl = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[89])))
	if sj != sk {
		goto cU
	}
	sm = m.Env.PyDict_SetItem(m, A, j5, aL)
	a = m.M
	j6 = sm
cV:
	j7 = 0
	if j7 <= j6 {
		goto cW
	}
	e = 0
	f = 305
	c = J
	g = A
	h = j7
	i = D
	j = aL
	goto b
cU:
	sn = m.Env.PyObject_SetItem(m, A, j5, aL)
	a = m.M
	j6 = sn
	goto cV
cW:
	j8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < j8 {
		goto ba
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = j9
	if j9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ba:
	so = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[41])))
	a7 = Fn3471(m, J, sp, D, A)
	a = m.M
	if a7 == 0 {
		ka = 0
		o = ka
		p = cn
		q = J
		r = A
		s = ka
		t = D
		goto c
	}
	sq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	kb = 0
	kc = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[3])))
	ss = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[41])))
	st = m.Env.PyDict_SetItem(m, sr, ss, a7)
	a = m.M
	if !(kb <= st) {
		e = 0
		f = cn
		c = J
		g = A
		h = kb
		i = D
		j = a7
		goto b
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kd {
		goto bb
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ke
	if ke != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bb:
	kf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kf {
		goto bc
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kg
	if kg != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bc:
	kh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kh {
		goto bd
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ki
	if ki != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bd:
	kj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kj {
		goto be
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kk
	if kk != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
be:
	su = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[38])))
	bv = Fn3467(m, sv)
	a = m.M
	if bv == 0 {
		k = 1
		l = 323
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	R = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if R == 0 {
		cH = 323
		cI = bv
		cJ = 0
		goto bV
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kl {
		goto bf
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = km
	if km != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bf:
	kn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kn {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = kn + 1
cX:
	co = 323
	x = Fn3468(m, R)
	a = m.M
	if x == 0 {
		dq = 0
		o = dq
		p = co
		q = R
		r = dq
		s = dq
		t = R
		goto c
	}
	ko = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ko {
		goto bg
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kp
	if kp != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bg:
	dr = 0
	z = Fn3469(m, x)
	a = m.M
	if z == dr {
		F = co
		G = R
		H = x
		I = dr
		goto d
	}
	ds = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[112])))
	sw = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[54])))
	sx = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[113])))
	w = Fn3470(m, z, x, kq, kq, sw, sx)
	a = m.M
	if w == 0 {
		o = 0
		p = co
		q = R
		r = x
		s = dr
		t = z
		goto c
	}
	if x == R {
		goto cY
	}
	kr = 0
	sy = m.G1
	sz = m.Env.PyDict_SetItemString(m, w, sy+76538, R)
	a = m.M
	if !(kr <= sz) {
		e = 0
		f = co
		c = R
		g = x
		h = kr
		i = z
		j = w
		goto b
	}
cY:
	ks = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ks {
		goto bh
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kt
	if kt != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bh:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		aw = 0
		ax = 361
		ay = x
		az = z
		aA = w
		goto j
	}
	ku = 0
	aP = 361
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[68])))
	sC = m.G5
	sD = m.Env.PyDict_SetItem(m, K, sB, sC)
	a = m.M
	if !(ku <= sD) {
		e = 0
		f = aP
		c = K
		g = x
		h = ku
		i = z
		j = w
		goto b
	}
	kv = 0
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[69])))
	sG = m.G5
	sH = m.Env.PyDict_SetItem(m, K, sF, sG)
	a = m.M
	if !(kv <= sH) {
		e = 0
		f = aP
		c = K
		g = x
		h = kv
		i = z
		j = w
		goto b
	}
	dt = 0
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[70])))
	sK = m.G12
	sL = m.Env.PyDict_SetItem(m, K, sJ, sK)
	a = m.M
	if !(dt <= sL) {
		e = 0
		f = aP
		c = K
		g = x
		h = dt
		i = z
		j = w
		goto b
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		e = 0
		f = aP
		c = K
		g = x
		h = dt
		i = z
		j = w
		goto b
	}
	kw = 0
	kx = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[68])))
	sN = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[93])))
	sO = m.Env.PyDict_SetItem(m, Z, sM, sN)
	a = m.M
	if sO < kw {
		e = Z
		f = aP
		c = K
		g = x
		h = kw
		i = z
		j = w
		goto b
	}
	ky = 0
	kz = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[69])))
	sQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[95])))
	sR = m.Env.PyDict_SetItem(m, Z, sP, sQ)
	a = m.M
	if sR < ky {
		e = Z
		f = aP
		c = K
		g = x
		h = ky
		i = z
		j = w
		goto b
	}
	kA = 0
	kB = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[70])))
	sT = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[114])))
	sU = m.Env.PyDict_SetItem(m, Z, sS, sT)
	a = m.M
	if sU < kA {
		e = Z
		f = aP
		c = K
		g = x
		h = kA
		i = z
		j = w
		goto b
	}
	bR = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[115])))
	sW = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[54])))
	sX = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[3])))
	sY = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[116])))
	an = Fn3472(m, bR+685360, 0, sV, sW, sX, sY)
	a = m.M
	if an == 0 {
		e = Z
		f = aP
		c = K
		g = x
		h = 0
		i = z
		j = w
		goto b
	}
	sZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = K
	kC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kC {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = kC + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = Z
	kD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kD {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = kD + 1
c0:
	kE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kE {
		goto bi
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kF
	if kF != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bi:
	kG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kG {
		goto bj
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kH
	if kH != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bj:
	s0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	s1 = m.G9
	s2 = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[76])))
	if s0 != s1 {
		goto c1
	}
	s3 = m.Env.PyDict_SetItem(m, w, kI, an)
	a = m.M
	kJ = s3
c2:
	kK = 0
	if kK <= kJ {
		goto c3
	}
	aq = kK
	ar = 361
	as = x
	at = an
	au = z
	av = w
	goto i
c1:
	s4 = m.Env.PyObject_SetItem(m, w, kI, an)
	a = m.M
	kJ = s4
	goto c2
c3:
	kL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kL {
		goto bk
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kM
	if kM != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bk:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		aw = 0
		ax = 408
		ay = x
		az = z
		aA = w
		goto j
	}
	kN = 0
	du = 408
	kO = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[85])))
	s6 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[49])))
	s7 = m.Env.PyDict_SetItem(m, aj, s5, s6)
	a = m.M
	if s7 < kN {
		aq = kN
		ar = du
		as = x
		at = aj
		au = z
		av = w
		goto i
	}
	kP = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[77])))
	s9 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[86])))
	ta = m.Env.PyDict_SetItem(m, aj, s8, s9)
	a = m.M
	if !(0 <= ta) {
		aq = 0
		ar = du
		as = x
		at = aj
		au = z
		av = w
		goto i
	}
	bS = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[117])))
	tc = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[54])))
	td = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[3])))
	te = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[118])))
	aM = Fn3472(m, bS+685376, 8, tb, tc, td, te)
	a = m.M
	if aM == 0 {
		aq = 0
		ar = du
		as = x
		at = aj
		au = z
		av = w
		goto i
	}
	tf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+76)) = aj
	bT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bT {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT + 1
	if bT == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT
	if bT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	tg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	th = m.G9
	ti = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[89])))
	if tg != th {
		goto c4
	}
	tj = m.Env.PyDict_SetItem(m, w, kQ, aM)
	a = m.M
	kR = tj
c5:
	if 0 <= kR {
		goto c6
	}
	aw = aM
	ax = 408
	ay = x
	az = z
	aA = w
	goto j
c4:
	tk = m.Env.PyObject_SetItem(m, w, kQ, aM)
	a = m.M
	kR = tk
	goto c5
c6:
	kS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kS {
		goto bl
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kT
	if kT != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bl:
	kU = 323
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[112])))
	a8 = Fn3471(m, z, tm, x, w)
	a = m.M
	if a8 == 0 {
		aw = 0
		ax = kU
		ay = x
		az = z
		aA = w
		goto j
	}
	tn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	kV = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[3])))
	tp = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[112])))
	tq = m.Env.PyDict_SetItem(m, to, tp, a8)
	a = m.M
	if tq < 0 {
		aw = a8
		ax = kU
		ay = x
		az = z
		aA = w
		goto j
	}
	kW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kW {
		goto bm
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kX
	if kX != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bm:
	kY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kY {
		goto bn
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kZ
	if kZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bn:
	k0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < k0 {
		goto bo
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = k1
	if k1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bo:
	k2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < k2 {
		goto bp
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = k3
	if k3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bp:
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		goto e
	}
	k4 = 0
	k5 = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[3])))
	ts = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[119])))
	tt = m.Env.PyDict_SetItem(m, tr, ts, bw)
	a = m.M
	if k4 <= tt {
		goto b5
	}
	k6 = 1
	k7 = bw
	k8 = k4
	goto b4
bu:
	tB = m.Env.PyErr_Occurred(m)
	a = m.M
	if tB != 0 {
		goto g
	}
	tC = m.G1
	tD = m.G3
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	m.Env.PyErr_SetString(m, tE, tC+39650)
	a = m.M
	goto g
bw:
	lJ = 0
	goto bx
}
func Fn5446(m *base.Module, l0 int32) int32 {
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
	dP = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[120])))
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
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[120]))) = l0
	b7 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[121]))) = b7
	cA = 0
	if b7 != 0 {
		goto a8
	}
	c = cA
	d = 1
a:
	t7 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[120])))
	if kH == 0 {
		goto a9
	}
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[121])))
	if c^1|base.B2i32(t9 == 0) != 0 {
		cz = kH
		goto ba
	}
	dN = m.G1
	Fn5477(m, dN+67021, d, dN+3391)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[120])))
	if kI == 0 {
		goto g
	}
	cz = kI
ba:
	ua = m.G1
	*(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[120]))) = 0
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
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[120])))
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
	m.Env.PyErr_SetString(m, kQ, kO+94157)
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
	dU = m.Env.PyImport_AddModuleRef(m, dT+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[122]))) = dU
	if dU == 0 {
		c = cA
		d = 1
		goto a
	}
	dV = m.G1
	dW = m.Env.PyImport_AddModuleRef(m, dV+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[123]))) = dW
	if dW == 0 {
		c = cA
		d = 1
		goto a
	}
	dX = 0
	cB = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[120])))
	kS = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[122])))
	kT = m.Env.PyObject_SetAttrString(m, kR, cB+76223, kS)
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cD + 67026
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cD + 49329
	dZ = e + 48
	kV = m.Env.PyOS_snprintf(m, dZ, int32(200), cD+66380, e+dY)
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
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[124]))) = d2
	if d2 == 0 {
		c = d1
		d = 1
		goto a
	}
	d3 = 0
	d4 = m.G1
	d5 = m.Env.PyBytes_FromStringAndSize(m, d4+95378, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[125]))) = d5
	if d5 == 0 {
		c = d3
		d = 1
		goto a
	}
	d6 = 0
	d7 = m.G1
	d8 = m.Env.PyUnicode_FromStringAndSize(m, d7+95378, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[126]))) = d8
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
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(kY+271760+cG))))
	aI = ea
	b8 = kZ | 65280
	ah = cG + 1
bg:
	if b8&1 == 0 {
		goto bh
	}
	k0 = m.G1
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(k0+271760+ah))))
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
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(k5+270688+cc))))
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
	ed = k2 + 271760 + ah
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
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(k3+271760+ah+2))))
	cI = ah + 3
	b9 = k4
	cJ = bj<<7&16256 + cH
	goto u
bk:
	t4 = m.G1
	t5 = m.G6
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	m.Env.PyErr_SetString(m, t6, t4+64509)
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
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(el+271600+cf+156))))
	em = k9 & 511
	en = m.Env.PyBytes_FromStringAndSize(m, bi+cO, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el+858884+cf+1492))) = en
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
	*(*int32)(unsafe.Add(a, uint32(k8+858884+cc+436))) = ce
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
	lb = *(*int32)(unsafe.Add(a, uint32(la+858884+cR)))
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
	*(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[127]))) = ev
	if ev == aJ {
		c = aJ
		d = et
		goto a
	}
	cg = 1
	le = m.G1
	ew = m.Env.PyLong_FromLong(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[128]))) = ew
	if ew == 0 {
		c = aJ
		d = cg
		goto a
	}
	lf = m.G1
	ex = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[129]))) = ex
	if ex == 0 {
		c = aJ
		d = cg
		goto a
	}
	lg = m.G1
	ey = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[130]))) = ey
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
	bk = m.Env.PyUnicode_FromStringAndSize(m, lh+82819, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[131]))) = eC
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
	eI = Fn5447(m, 0, eH+717520, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[132]))) = eI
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
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[131]))) = eF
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
	eN = Fn5447(m, eL, eM+717608, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[133]))) = eN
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
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[134])))
	if lv == 0 {
		goto bC
	}
	cT = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[120])))
	lx = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[135])))
	ly = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[136])))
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
	lB = m.Env.PyDict_GetItemString(m, cU, lA+67026)
	a = m.M
	if lB != 0 {
		goto bD
	}
	eO = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[120])))
	lD = m.Env.PyDict_SetItemString(m, cU, eO+67026, lC)
	a = m.M
	if lD < 0 {
		goto c
	}
bD:
	lE = Fn5448(m)
	a = m.M
	if lE < 0 {
		goto c
	}
	lF = Fn5449(m)
	a = m.M
	if lF < 0 {
		goto c
	}
	lG = Fn5450(m)
	a = m.M
	if lG < 0 {
		goto c
	}
	lH = Fn5451(m)
	a = m.M
	if lH < 0 {
		goto c
	}
	lI = Fn5452(m)
	a = m.M
	if lI < 0 {
		goto c
	}
	lJ = Fn5453(m)
	a = m.M
	if lJ < 0 {
		goto c
	}
	lK = Fn5454(m)
	a = m.M
	if lK < 0 {
		goto c
	}
	lL = Fn5455(m)
	a = m.M
	if lL < 0 {
		goto c
	}
	lM = Fn5456(m)
	a = m.M
	if lM < 0 {
		goto c
	}
	lN = Fn5457(m)
	a = m.M
	if lN < 0 {
		goto c
	}
	lO = Fn5458(m)
	a = m.M
	if lO < 0 {
		goto c
	}
	lP = Fn5459(m)
	a = m.M
	if lP < 0 {
		goto c
	}
	lQ = Fn5460(m)
	a = m.M
	if lQ < 0 {
		goto c
	}
	lR = Fn5461(m)
	a = m.M
	if lR < 0 {
		goto c
	}
	lS = Fn5462(m)
	a = m.M
	if lS < 0 {
		goto c
	}
	lT = Fn5463(m)
	a = m.M
	if lT < 0 {
		goto c
	}
	lU = Fn5464(m)
	a = m.M
	if lU < 0 {
		goto c
	}
	lV = Fn5465(m)
	a = m.M
	if lV < 0 {
		goto c
	}
	f = 1
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[137])))
	aK = Fn5466(m, lX)
	a = m.M
	if aK != 0 {
		goto bE
	}
	c = f
	d = 3
	goto a
bA:
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[132])))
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
	lY = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[121])))
	lZ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[137])))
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
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[138])))
	aL = Fn5466(m, l3)
	a = m.M
	if aL == 0 {
		c = f
		d = 4
		goto a
	}
	eT = 0
	eU = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[121])))
	l5 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[138])))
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
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[139])))
	aM = Fn5466(m, l8)
	a = m.M
	if aM == 0 {
		c = f
		d = 5
		goto a
	}
	eX = 0
	eY = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[121])))
	ma = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[139])))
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
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[140])))
	aN = Fn5466(m, md)
	a = m.M
	if aN == 0 {
		c = f
		d = 6
		goto a
	}
	e1 = 0
	e2 = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[121])))
	mf = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[140])))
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
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[141])))
	aO = Fn5466(m, mi)
	a = m.M
	if aO == 0 {
		c = f
		d = 7
		goto a
	}
	e5 = 0
	e6 = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[121])))
	mk = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[141])))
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
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[142])))
	aP = Fn5466(m, mn)
	a = m.M
	if aP == 0 {
		c = f
		d = 8
		goto a
	}
	e9 = 0
	fa = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[121])))
	mp = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[142])))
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
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[143])))
	aQ = Fn5466(m, ms)
	a = m.M
	if aQ == 0 {
		c = f
		d = 9
		goto a
	}
	fd = 0
	fe = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[121])))
	mu = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[143])))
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
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[144])))
	aR = Fn5466(m, mx)
	a = m.M
	if aR == 0 {
		c = f
		d = 10
		goto a
	}
	fh = 0
	fi = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[121])))
	mz = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[144])))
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
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[145])))
	aS = Fn5466(m, mC)
	a = m.M
	if aS == 0 {
		c = f
		d = 11
		goto a
	}
	fl = 0
	fm = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[121])))
	mE = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[145])))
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
	mG = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = mJ
	aT = Fn5467(m, e+48)
	a = m.M
	if aT == 0 {
		c = f
		d = 14
		goto a
	}
	fp = 0
	fq = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[121])))
	mL = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[150])))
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
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[151])))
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
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[152])))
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
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[153])))
	mX = m.G11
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
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[154])))
	m1 = m.G11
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
	fx = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[146])))
	m3 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[121])))
	m4 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[155])))
	O = Fn5468(m, ci+717008, cV, fx, cV, fx, m3, m4)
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
	m6 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[121])))
	m7 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[146])))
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
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[151])))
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
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[152])))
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
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[153])))
	nj = m.G11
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
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[154])))
	nn = m.G11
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
	np = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[147])))
	nq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[146])))
	nr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[121])))
	ns = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[156])))
	P = Fn5468(m, bq+717024, cj, np, cj, nq, nr, ns)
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
	nu = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[121])))
	nv = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[147])))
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
	nx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[157])))
	ny = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[146])))
	nz = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[121])))
	nA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[158])))
	Q = Fn5468(m, bs+717040, fK, nx, fK, ny, nz, nA)
	a = m.M
	if Q == 0 {
		c = f
		d = 90
		goto a
	}
	nB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	nC = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = cW
	fL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fL {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fL + 1
bK:
	fM = 0
	fN = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[121])))
	nE = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[157])))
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
	nG = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[160])))
	nH = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[146])))
	nI = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[121])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[161])))
	R = Fn5468(m, bt+717056, fQ, nG, fQ, nH, nI, nJ)
	a = m.M
	if R == 0 {
		c = f
		d = 135
		goto a
	}
	nK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	nL = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = cX
	fR = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fR {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fR + 1
bL:
	fS = 0
	fT = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[121])))
	nN = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[160])))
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
	nP = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[162])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[146])))
	nR = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[121])))
	nS = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[163])))
	S = Fn5468(m, bu+717072, fW, nP, fW, nQ, nR, nS)
	a = m.M
	if S == 0 {
		c = f
		d = 141
		goto a
	}
	nT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	nU = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cY
	fX = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fX {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fX + 1
bM:
	fY = 0
	fZ = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[121])))
	nW = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[162])))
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
	nY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[164])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[146])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[121])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[165])))
	T = Fn5468(m, bv+717088, f2, nY, f2, nZ, n0, n1)
	a = m.M
	if T == 0 {
		c = f
		d = 155
		goto a
	}
	n2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	n3 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = cZ
	f3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < f3 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = f3 + 1
bN:
	f4 = 0
	f5 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[121])))
	n5 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[164])))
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
	n7 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[166])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[146])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[121])))
	oa = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[167])))
	ai = Fn5468(m, bw+717104, c0, n7, c0, n8, n9, oa)
	a = m.M
	if ai == 0 {
		c = f
		d = 164
		goto a
	}
	ob = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	f8 = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[121])))
	od = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[166])))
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
	of = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[168])))
	og = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[146])))
	oh = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[121])))
	oi = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[169])))
	aj = Fn5468(m, bx+717120, c1, of, c1, og, oh, oi)
	a = m.M
	if aj == 0 {
		c = f
		d = 198
		goto a
	}
	oj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	gb = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[121])))
	ol = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[168])))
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
	on = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[170])))
	oo = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[146])))
	op = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[121])))
	oq = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[171])))
	U = Fn5468(m, by+717136, ge, on, ge, oo, op, oq)
	a = m.M
	if U == 0 {
		c = f
		d = 203
		goto a
	}
	or = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	os = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = c2
	gf = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gf {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gf + 1
bO:
	gg = 0
	gh = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[121])))
	ou = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[170])))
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
	ow = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[172])))
	ox = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[146])))
	oy = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[121])))
	oz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[173])))
	ak = Fn5468(m, bz+717152, c3, ow, c3, ox, oy, oz)
	a = m.M
	if ak == 0 {
		c = f
		d = 214
		goto a
	}
	oA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	gk = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[121])))
	oC = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[172])))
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
	oE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[174])))
	oF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[146])))
	oG = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[121])))
	oH = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[175])))
	al = Fn5468(m, bA+717168, c4, oE, c4, oF, oG, oH)
	a = m.M
	if al == 0 {
		c = f
		d = 225
		goto a
	}
	oI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	gn = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[121])))
	oK = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[174])))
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
	oM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[176])))
	oN = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[146])))
	oO = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[121])))
	oP = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[177])))
	am = Fn5468(m, bB+717184, c5, oM, c5, oN, oO, oP)
	a = m.M
	if am == 0 {
		c = f
		d = 236
		goto a
	}
	oQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	gr = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[121])))
	oS = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[176])))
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
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[139])))
	V = Fn5469(m, oV)
	a = m.M
	if V == 0 {
		c = f
		d = 242
		goto a
	}
	oW = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[178])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = dg
	hC = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hC {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hC + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = at
	a3 = Fn5470(m, a2, e+52, -2147483647)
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
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = o1
	aV = Fn5470(m, aU, e+52, -2147483647)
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
	o2 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[121])))
	o3 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[181])))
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
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[139])))
	W = Fn5469(m, o6)
	a = m.M
	if W == 0 {
		c = f
		d = 243
		goto a
	}
	o7 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[178])))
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
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = pc
	aX = Fn5470(m, aW, e+52, -2147483647)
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
	pd = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[121])))
	pe = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[183])))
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
	pg = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[184])))
	ph = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[146])))
	pi = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[121])))
	pj = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[185])))
	an = Fn5468(m, bC+717200, c6, pg, c6, ph, pi, pj)
	a = m.M
	if an == 0 {
		c = f
		d = 245
		goto a
	}
	pk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	gO = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[121])))
	pm = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[184])))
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
	po = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[186])))
	pp = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[146])))
	pq = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[121])))
	pr = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[187])))
	ao = Fn5468(m, bD+717216, c7, po, c7, pp, pq, pr)
	a = m.M
	if ao == 0 {
		c = f
		d = 252
		goto a
	}
	ps = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	gR = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[121])))
	pu = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[186])))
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
	pw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[188])))
	px = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[146])))
	py = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[121])))
	pz = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[189])))
	ap = Fn5468(m, bE+717232, c8, pw, c8, px, py, pz)
	a = m.M
	if ap == 0 {
		c = f
		d = 255
		goto a
	}
	pA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	gU = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[121])))
	pC = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[188])))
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
	pE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[148])))
	pF = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[146])))
	pG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[121])))
	pH = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[190])))
	aq = Fn5468(m, bF+717248, c9, pE, c9, pF, pG, pH)
	a = m.M
	if aq == 0 {
		c = f
		d = 261
		goto a
	}
	pI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	gX = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[121])))
	pK = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[148])))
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
	pM = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[121])))
	pN = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[191])))
	pO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[192])))
	pP = m.Env.PyDict_SetItem(m, pM, pN, pO)
	a = m.M
	if !(0 <= pP) {
		c = f
		d = 274
		goto a
	}
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[138])))
	X = Fn5469(m, pR)
	a = m.M
	if X == 0 {
		c = f
		d = 275
		goto a
	}
	pS = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[193])))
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
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[138])))
	aY = Fn5469(m, pX)
	a = m.M
	if aY == 0 {
		dd = 275
		de = 0
		df = H
		goto X
	}
	g4 = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[194])))
	pZ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[127])))
	aZ = Fn5471(m, aY, pY, pZ)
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
	a0 = Fn5472(m, H, aZ)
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
	p0 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[121])))
	p1 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[195])))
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
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[196])))
	a1 = Fn5470(m, p4, e+52, -2147483648)
	a = m.M
	if a1 == 0 {
		c = f
		d = 276
		goto a
	}
	hg = 0
	hh = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[121])))
	p6 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[197])))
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
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[153])))
	qa = m.G11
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
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[154])))
	qe = m.G11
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
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[198])))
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
	qk = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[149])))
	ql = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[146])))
	qm = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[121])))
	qn = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[199])))
	Y = Fn5468(m, bG+717264, cl, qk, cl, ql, qm, qn)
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
	qp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[121])))
	qq = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[149])))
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
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[141])))
	I = Fn5469(m, qt)
	a = m.M
	if I == 0 {
		c = f
		d = cm
		goto a
	}
	qu = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[200])))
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
	qy = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = qy
	as = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[201])))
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
	qz = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[202])))
	qA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[146])))
	qB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[121])))
	qC = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[203])))
	at = Fn5468(m, bI+717280, dc, qz, dc, qA, qB, qC)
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
	qF = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[121])))
	qG = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[202])))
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
	qI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[124])))
	hM = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[204])))
	qJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[146])))
	qK = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[205])))
	b = Fn5473(m, hL, qI, hM, hM, qJ, qK)
	a = m.M
	if b == 0 {
		c = f
		d = 343
		goto a
	}
	bJ = m.G1
	hN = 0
	qL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[206])))
	qM = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[146])))
	qN = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[121])))
	qO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[207])))
	J = Fn5468(m, bJ+717296, hN, qL, hN, qM, qN, qO)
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
	dh = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[208])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[209])))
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
	qW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[210])))
	qX = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[146])))
	qY = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[121])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[211])))
	a4 = Fn5468(m, bK+717312, 1, qW, hV, qX, qY, qZ)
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
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[212])))
	au = Fn5470(m, q2, e+52, -2147483647)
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
	hZ = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[213])))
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
	q8 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[214])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[146])))
	ra = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[121])))
	rb = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[215])))
	a5 = Fn5468(m, bL+717328, 1, q8, h5, q9, ra, rb)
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
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[212])))
	av = Fn5470(m, re, e+52, -2147483647)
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
	h9 = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[216])))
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
	rk = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[217])))
	rl = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[146])))
	rm = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[121])))
	rn = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[218])))
	a6 = Fn5468(m, bM+717344, 1, rk, ig, rl, rm, rn)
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
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[212])))
	aw = Fn5470(m, rq, e+52, -2147483647)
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
	ik = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[219])))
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
	rw = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[220])))
	rx = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[146])))
	ry = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[121])))
	rz = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[221])))
	a7 = Fn5468(m, bN+717360, 1, rw, iq, rx, ry, rz)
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
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[212])))
	ax = Fn5470(m, rC, e+52, -2147483647)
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
	iu = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[222])))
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
	rI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[223])))
	rJ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[146])))
	rK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[121])))
	rL = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[224])))
	K = Fn5468(m, bO+717376, di, rI, di, rJ, rK, rL)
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
	dj = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[225])))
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
	iA = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[178])))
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
	rT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[226])))
	rU = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[146])))
	rV = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[121])))
	rW = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[227])))
	Z = Fn5468(m, bP+717392, dk, rT, dk, rU, rV, rW)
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
	iF = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[228])))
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
	r3 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[229])))
	r4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[146])))
	r5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[121])))
	r6 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[230])))
	aa = Fn5468(m, bQ+717408, dl, r3, dl, r4, r5, r6)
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
	iK = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[231])))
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
	sd = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[232])))
	se = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[146])))
	sf = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[121])))
	sg = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[233])))
	ab = Fn5468(m, bR+717424, dm, sd, dm, se, sf, sg)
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
	iP = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[234])))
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
	sn = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[235])))
	so = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[146])))
	sp = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[121])))
	sq = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[236])))
	ac = Fn5468(m, bS+717440, dn, sn, dn, so, sp, sq)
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
	iU = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[237])))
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
	sx = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[238])))
	sy = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[146])))
	sz = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[121])))
	sA = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[239])))
	ad = Fn5468(m, bT+717456, do, sx, do, sy, sz, sA)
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
	iZ = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[240])))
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
	sH = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[241])))
	sI = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[146])))
	sJ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[121])))
	sK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[242])))
	L = Fn5468(m, bU+717472, dp, sH, dp, sI, sJ, sK)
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
	dq = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[159])))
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
	i5 = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[243])))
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
	sS = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[124])))
	sT = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[204])))
	sU = m.G8
	ay = Fn5474(m, sU, sT, sS, b)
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
	sW = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[121])))
	sX = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[204])))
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
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[204])))
	a8 = Fn5469(m, s0)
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
	k = Fn5475(m, w)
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
	v = Fn5476(m, k)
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
	jo = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[244])))
	s1 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[146])))
	s2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[245])))
	j = Fn5473(m, v, k, jo, jo, s1, s2)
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
	s4 = m.Env.PyDict_SetItemString(m, j, s3+76538, w)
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
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[138])))
	ae = Fn5469(m, s6)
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
	js = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[246])))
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
	jw = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[213])))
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
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a9
	az = Fn5470(m, tg, e+52, -2147483647)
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
	jD = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[213])))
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
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[143])))
	af = Fn5469(m, tn)
	a = m.M
	if af == dv {
		bd = du
		be = dv
		goto i
	}
	to = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[247])))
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
	jM = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[219])))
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
	tx = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[248])))
	ty = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[146])))
	tz = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[121])))
	tA = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[249])))
	ba = Fn5468(m, bW+717488, 1, tx, dx, ty, tz, tA)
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
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[212])))
	aA = Fn5470(m, tD, e+52, -2147483647)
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
	jU = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[216])))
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
	tJ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[250])))
	tK = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[146])))
	tL = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[121])))
	tM = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[251])))
	bb = Fn5468(m, bX+717504, 1, tJ, dz, tK, tL, tM)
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
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[212])))
	aB = Fn5470(m, tP, e+52, -2147483647)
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
	j2 = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[222])))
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
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[244])))
	aC = Fn5474(m, v, tW, k, j)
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
	tY = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[121])))
	tZ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[244])))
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
	t1 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[121])))
	t2 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[252])))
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
	m.Env.PyErr_SetString(m, ue, uc+67021)
	a = m.M
	goto g
bb:
	kL = 0
	goto bc
}
func Fn5954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var sf, b, sg, jk, jl, sh, si, sj, sk, jm, sl, jn, gD, jo, aQ, jp int32
	var sm, sn, aR, gE, so, aS, jq, sp, sq, ab, jr, js, gF, jt, gG, ju int32
	var sr, b6, aT, ss, gH, aU, st, jv, gI, jw, gJ, jx, su, ac, q, r int32
	var jy, gK, jz, sv, jA, sw, sx, sy, sz, sA, jB, b7, jC, jD, jE, sB int32
	var gL, sC, aV, jF, sD, sE, cO, jG, jH, el, em, jI, en, jJ, jK, jL int32
	var jM, jN, eo, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, ep int32
	var j0, j1, j2, j3, j4, sF, e, j5, d, gM, cP, gN, sG, sH, j6, sI int32
	var sJ, gO, sK, sL, j7, sM, j8, sN, sO, sP, sQ, b8, j9, ka, kb, kc int32
	var eq, gP, sR, sS, sT, kd, ke, sU, sV, w, kf, kg, er, kh, sW, sX int32
	var ki, kj, kk, es, cQ, sY, kl, cR, sZ, et, gQ, eu, ev, km, x, ew int32
	var cS, kn, ad, ae, aW, s0, s1, ko, s2, gR, kp, gS, kq, gT, kr, gU int32
	var ks, kt, s3, s4, s5, gV, ku, kv, s6, s7, s8, s9, kw, kx, ky, kz int32
	var kA, ta, tb, af, tc, td, gW, gX, kB, kC, kD, kE, gY, cT, kF, kG int32
	var ex, kH, kI, kJ, kK, te, tf, ey, kL, kM, kN, aX, gZ, b9, ez, kO int32
	var kP, g0, cU, tg, th, i, kQ, ti, tj, kR, kS, kT, eA, tk, kU, aY int32
	var g1, s, eB, eC, eD, g, t, R, aZ, tl, tm, kV, tn, g2, kW, g3 int32
	var kX, g4, kY, g5, kZ, k0, to, tp, tq, ca, k1, k2, k3, tr, ts, a0 int32
	var k4, tt, tu, eE, k5, k6, k7, k8, k9, la, K, eF, lb, tv, tw, lc int32
	var ld, le, ag, eG, a1, tx, lf, g6, y, eH, lg, a2, cV, cW, ty, tz int32
	var lh, tA, g7, li, g8, lj, g9, lk, ha, ll, lm, tB, tC, tD, ln, lo int32
	var lp, hb, j, lq, lr, tE, tF, ls, lt, eI, lu, tG, lv, hc, lw, lx int32
	var cX, tH, tI, tJ, tK, hd, ly, lz, tL, tM, tN, eJ, lA, he, lB, lC int32
	var hf, lD, cY, cZ, lE, lF, C, lG, lH, tO, hg, cb, c0, lI, tP, tQ int32
	var lJ, lK, lL, lM, lN, cc, a3, tR, eK, lO, lP, lQ, tS, lR, lS, tT int32
	var tU, tV, lT, lU, lV, lW, c1, c2, lX, cd, ce, cf, cg, ch, ci, cj int32
	var c3, D, lY, lZ, hh, l3, l4, l5, a4, eL, l6, l7, tW, tX, c4, c5 int32
	var l8, l9, hi, hj, ma, mb, a5, ah, eM, eN, eO, mc, md, me, mf, mg int32
	var mh, mi, mj, tY, tZ, eP, mk, ml, mm, a6, hk, c6, mn, mo, mp, mq int32
	var mr, t0, t1, ms, hl, t2, mt, mu, t3, t4, t5, t6, t7, t8, t9, ua int32
	var mv, mw, ub, S, mx, my, hm, hn, mz, mA, mB, c7, l, mC, mD, uc int32
	var ud, mE, mF, eQ, mG, ue, mH, ho, mI, mJ, c8, uf, ug, uh, ui, hp int32
	var mK, mL, uj, uk, ul, eR, mM, hq, mN, mO, mP, hr, c9, da, mQ, mR int32
	var E, mS, mT, um, hs, a7, db, mU, un, uo, mV, mW, mX, mY, mZ, L int32
	var N, m0, m1, m2, m3, m4, T, ht, m5, m6, up, hu, uq, hv, m7, m8 int32
	var eS, hw, m9, c, dc, hx, ur, us, na, ut, uu, hy, uv, uw, nb, ux int32
	var nc, uy, uz, uA, uB, ck, nd, ne, nf, ng, eT, hz, uC, uD, uE, nh int32
	var ni, uF, uG, z, nj, nk, nl, uH, uI, nm, nn, no, np, nq, eU, dd int32
	var uJ, nr, de, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, uK, hA, eV int32
	var eW, eX, nC, F, eY, df, nD, ai, a8, aj, uL, uM, nE, uN, hB, nF int32
	var hC, nG, nH, hD, hE, nI, nJ, uO, uP, uQ, nK, nL, nM, uR, uS, uT int32
	var uU, nN, nO, nP, nQ, nR, uV, uW, ak, uX, uY, hF, hG, nS, nT, nU int32
	var nV, hH, dg, nW, nX, eZ, nY, nZ, n0, n1, uZ, u0, e0, n2, n3, n4 int32
	var a9, hI, cl, U, n5, n6, hJ, dh, u1, u2, h, n7, u3, u4, n8, n9 int32
	var oa, e1, u5, ob, hK, n, hL, e2, oc, e3, f, e4, p, e5, V, ba int32
	var O, u6, u7, od, u8, hM, oe, hN, of, og, hO, hP, oh, oi, u9, va int32
	var vb, oj, ok, ol, vc, vd, bb, om, ve, vf, e6, on, oo, op, hQ, oq int32
	var or, e7, e8, os, vg, vh, ot, ou, ov, e9, al, vi, ow, hR, u, fa int32
	var hS, bc, cm, cn, co, vj, vk, ox, vl, hT, oy, hU, oz, hV, oA, hW int32
	var oB, oC, vm, vn, vo, hX, oD, oE, oF, oG, k, oH, vp, vq, oI, oJ int32
	var fb, oK, vr, hY, fc, oL, vs, oM, hZ, oN, oO, di, vt, vu, vv, vw int32
	var h0, oP, oQ, vx, vy, vz, fd, oR, fe, oS, h1, oT, h2, oU, oV, oW int32
	var dj, dk, dl, oX, oY, A, oZ, o0, vA, vB, ff, cp, o1, vC, cq, vD int32
	var dm, o2, vE, vF, o3, o4, o5, o6, o7, o8, bd, cr, cs, vG, dn, h3 int32
	var h4, h5, o9, pa, vH, vI, vJ, vK, vL, pb, fg, pc, pd, pe, pf, am int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, do, v, pg, ph, pi, vM, vN int32
	var dp, dq, pj, pk, h6, h7, pl, pm, fh, an, be, fi, B, pn, po, pp int32
	var pq, pr, ps, pt, pu, pv, ao, pw, px, py, pz, vO, vP, dr, ds, pA int32
	var pB, h8, h9, pC, pD, bf, ap, fj, fk, fl, pE, pF, pG, pH, pI, pJ int32
	var pK, pL, vQ, vR, fm, pM, pN, pO, bg, ia, dt, ib, pP, pQ, pR, pS int32
	var pT, vS, vT, pU, ic, vU, pV, pW, vV, vW, vX, vY, vZ, v0, v1, v2 int32
	var pX, pY, v3, W, pZ, p0, id, ie, o, p1, p2, v4, v5, p3, p4, fn int32
	var p5, v6, p6, ig, p7, p8, du, v7, v8, v9, wa, ih, p9, qa, wb, wc int32
	var wd, fo, qb, ii, qc, qd, ij, qe, dv, dw, qf, qg, G, qh, qi, we int32
	var ik, bh, dx, qj, wf, wg, qk, ql, qm, qn, qo, I, P, qp, qq, qr int32
	var qs, qt, wh, wi, dy, dz, qu, qv, il, im, qw, qx, aq, fp, fq, bi int32
	var in, qy, qz, qA, qB, qC, Q, qD, qE, qF, qG, wj, io, wk, ip, qH int32
	var qI, fr, iq, qJ, qK, qL, wl, qM, qN, wm, wn, wo, qO, qP, qQ, fs int32
	var qR, ft, fu, fv, fw, ir, dA, is, it, iu, iv, qS, qT, qU, qV, dB int32
	var qW, qX, qY, qZ, q0, J, fx, fy, dC, bj, q1, q2, q3, wp, q4, q5 int32
	var wq, wr, ws, fz, q6, q7, q8, q9, fA, fB, fC, fD, iw, ix, iy, dD int32
	var iz, iA, ra, rb, iB, iC, dE, iD, iE, iF, rc, rd, re, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, cC, rf, dF, rg, rh, ri, rj, rk, rl, rm, rn int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, ro, rp, rq, rr, rs, rt, ru int32
	var rv, rw, rx, ry, rz, iO, H, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, rA, rB, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, rC, rD, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var gd, by, rE, rF, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int32
	var i1, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, rG, rH int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, rI, rJ, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, rK, rL, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var dV, rM, rN, rO, rP, gs, i2, i3, i4, i5, i6, X, Y, Z, aa, dW int32
	var dX, dY, dZ, d0, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji int32
	var jj, rQ, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, rR, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, rS, rT, bV, bW, bX, bY, bZ, b0, b1, b2, b3, rU, rV, rW, rX int32
	var rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, b4, b5 int32
	var wt, wu, wv float64
	var ww, wx, sb, sc, wy, wz, sd, se int64
	_, _, _, _, _, _, _, _, _, _, _, _ = tK, tN, tV, ui, ul, vw, vz, vL, wa, wd, wo, ws
	sf = m.G0
	b = sf - 208
	m.G0 = b
	sg = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[253])))
	if l0 == jk {
		goto cu
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sh = m.G34
	if jl != sh {
		goto cv
	}
	si = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if si&-6 != 8 {
		goto aG
	}
	sj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gD = base.B2i32(sj == 1)
aH:
	if gD == 0 {
		goto aG
	}
cu:
	jo = 0
	aQ = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if aQ != 0 {
		goto cw
	}
	jp = 0
	X = jo
	Y = jp
	Z = 545
	aa = jp
a:
	dW = X
	dX = Y
	dY = Z
	dZ = aa
	d0 = 0
l:
	i7 = dW
	i8 = dX
	i9 = dY
	ja = dZ
	jb = d0
	jc = 0
aI:
	jd = i7
	je = i8
	jf = i9
	jg = ja
	jh = jb
	ji = 0
	jj = jc
aJ:
	rQ = 0
	d1 = rQ
	d2 = b
	d3 = jd
	d4 = je
	d5 = jf
	d6 = jg
	d7 = jh
	d8 = rQ
	d9 = ji
	ea = jj
m:
	rR = m.G1
	Fn5816(m, rR+7591, d5, rR+2650)
	a = m.M
	eb = d1
	ec = d2
	ed = 0
	ee = d3
	ef = d4
	eg = d6
	eh = d7
	ei = d8
	ej = d9
	ek = ea
F:
	if ef == 0 {
		bV = eb
		bW = ec
		bX = ed
		bY = ee
		bZ = eg
		b0 = eh
		b1 = ei
		b2 = ej
		b3 = ek
		goto G
	}
	gt = eb
	gu = ec
	gv = ed
	gw = ee
	gx = ef
	gy = eg
	gz = eh
	gA = ei
	gB = ej
	gC = ek
cx:
	rS = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < rS {
		bV = gt
		bW = gu
		bX = gv
		bY = gw
		bZ = gy
		b0 = gz
		b1 = gA
		b2 = gB
		b3 = gC
		goto G
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = rT
	if rT != 0 {
		bV = gt
		bW = gu
		bX = gv
		bY = gw
		bZ = gy
		b0 = gz
		b1 = gA
		b2 = gB
		b3 = gC
		goto G
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
	bV = gt
	bW = gu
	bX = gv
	bY = gw
	bZ = gy
	b0 = gz
	b1 = gA
	b2 = gB
	b3 = gC
G:
	if bZ == 0 {
		goto H
	}
	rU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < rU {
		goto H
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = rV
	if rV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
H:
	if bY == 0 {
		goto I
	}
	rW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < rW {
		goto I
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = rX
	if rX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
I:
	if b0 == 0 {
		goto J
	}
	rY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < rY {
		goto J
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = rZ
	if rZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
J:
	if b3 == 0 {
		goto K
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < r0 {
		goto K
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = r1
	if r1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
K:
	if b2 == 0 {
		goto L
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < r2 {
		goto L
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = r3
	if r3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
L:
	if bV == 0 {
		goto M
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < r4 {
		goto M
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = r5
	if r5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
M:
	if b1 == 0 {
		b4 = bW
		b5 = bX
		goto b
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < r6 {
		b4 = bW
		b5 = bX
		goto b
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = r7
	if r7 != 0 {
		b4 = bW
		b5 = bX
		goto b
	}
	r8 = bW
	r9 = bX
	sa = b1
cy:
	m.Env.X_Py_Dealloc(m, sa)
	a = m.M
	b4 = r8
	b5 = r9
b:
	m.G0 = b4 + 208
	return b5
N:
	X = 0
	Y = i4
	Z = i5
	aa = i6
	goto a
O:
	i4 = i2
	i5 = i3
	i6 = 0
	goto N
aK:
	gs = 0
	gt = gs
	gu = b
	gv = rO
	gw = ab
	gx = aQ
	gy = aR
	gz = rP
	gA = gs
	gB = gs
	gC = gs
	goto cx
aG:
	b6 = b + 196
	aT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ss = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	gH = ss
cz:
	aU = *(*int32)(unsafe.Add(a, uint32(gH)))
	if aU == 0 {
		goto cA
	}
	st = m.G5
	if aU != st {
		goto cB
	}
cA:
	jv = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	if jv != 0 {
		gH = jv
		goto cz
	}
	gI = 0
	ac = gI
	q = gI
	r = gI
cC:
	jy = m.Env.PyObject_Size(m, l1)
	a = m.M
	if jy != -1 {
		goto cD
	}
	gK = 0
	jz = *(*int32)(unsafe.Add(a, uint32(aT)+88))
	if jz == gK {
		jA = gK
		goto cE
	}
	sv = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	jA = sv
cE:
	sw = m.G4
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.G10
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	sA = Fn5851(m, jA, sz, sx)
	a = m.M
	if sA != 0 {
		goto cF
	}
	el = 552
	em = gK
P:
	jI = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	en = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = ac
	if en == 0 {
		goto Q
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < jJ {
		goto Q
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = jK
	if jK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
Q:
	if q == 0 {
		goto R
	}
	jL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jL {
		goto R
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jM
	if jM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	if r != 0 {
		goto cG
	}
S:
	H = 0
	dG = H
	dH = H
	dI = H
	dJ = H
	dK = el
	dL = H
	dM = em
	dN = H
	dO = 0
	dP = H
	dQ = H
	dR = H
	dS = H
	dT = H
	dU = H
T:
	if dM == 0 {
		bk = dG
		bl = dH
		bm = dI
		bn = dJ
		bo = dK
		bp = dL
		bq = dN
		br = dO
		bs = dP
		bt = dQ
		bu = dR
		bv = dS
		bw = dT
		bx = dU
		goto c
	}
	fN = dG
	fO = dH
	fP = dI
	fQ = dJ
	fR = dK
	fS = dL
	fT = dM
	fU = dN
	fV = dO
	fW = dP
	fX = dQ
	fY = dR
	fZ = dS
	f0 = dT
	f1 = dU
cH:
	rA = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < rA {
		bk = fN
		bl = fO
		bm = fP
		bn = fQ
		bo = fR
		bp = fS
		bq = fU
		br = fV
		bs = fW
		bt = fX
		bu = fY
		bv = fZ
		bw = f0
		bx = f1
		goto c
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = rB
	if rB != 0 {
		bk = fN
		bl = fO
		bm = fP
		bn = fQ
		bo = fR
		bp = fS
		bq = fU
		br = fV
		bs = fW
		bt = fX
		bu = fY
		bv = fZ
		bw = f0
		bx = f1
		goto c
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	bk = fN
	bl = fO
	bm = fP
	bn = fQ
	bo = fR
	bp = fS
	bq = fU
	br = fV
	bs = fW
	bt = fX
	bu = fY
	bv = fZ
	bw = f0
	bx = f1
c:
	if bm == 0 {
		f2 = bk
		f3 = bl
		f4 = bn
		f5 = bo
		f6 = bp
		f7 = bq
		f8 = br
		f9 = bs
		ga = bt
		gb = bu
		gc = bv
		gd = bw
		by = bx
		goto U
	}
	ar = bk
	as = bl
	at = bm
	au = bn
	av = bo
	aw = bp
	ax = bq
	ay = br
	az = bs
	aA = bt
	aB = bu
	aC = bv
	aD = bw
	aE = bx
d:
	rC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < rC {
		f2 = ar
		f3 = as
		f4 = au
		f5 = av
		f6 = aw
		f7 = ax
		f8 = ay
		f9 = az
		ga = aA
		gb = aB
		gc = aC
		gd = aD
		by = aE
		goto U
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = rD
	if rD != 0 {
		f2 = ar
		f3 = as
		f4 = au
		f5 = av
		f6 = aw
		f7 = ax
		f8 = ay
		f9 = az
		ga = aA
		gb = aB
		gc = aC
		gd = aD
		by = aE
		goto U
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	f2 = ar
	f3 = as
	f4 = au
	f5 = av
	f6 = aw
	f7 = ax
	f8 = ay
	f9 = az
	ga = aA
	gb = aB
	gc = aC
	gd = aD
	by = aE
U:
	if by == 0 {
		goto V
	}
	rE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < rE {
		goto V
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = rF
	if rF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
V:
	iP = f2
	iQ = f3
	iR = b
	iS = ga
	iT = f4
	iU = f5
	iV = f6
	iW = f7
	iX = f8
	iY = f9
	iZ = gb
	i0 = gc
	i1 = gd
cI:
	if iV == 0 {
		bz = iP
		bA = iQ
		bB = iR
		bC = iS
		bD = iT
		bE = iU
		bF = iW
		bG = iX
		bH = iY
		bI = iZ
		bJ = i0
		bK = i1
		goto W
	}
	ge = iP
	gf = iQ
	gg = iR
	gh = iS
	gi = iT
	gj = iU
	gk = iV
	gl = iW
	gm = iX
	gn = iY
	gp = iZ
	gq = i0
	gr = i1
cJ:
	rG = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < rG {
		bz = ge
		bA = gf
		bB = gg
		bC = gh
		bD = gi
		bE = gj
		bF = gl
		bG = gm
		bH = gn
		bI = gp
		bJ = gq
		bK = gr
		goto W
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = rH
	if rH != 0 {
		bz = ge
		bA = gf
		bB = gg
		bC = gh
		bD = gi
		bE = gj
		bF = gl
		bG = gm
		bH = gn
		bI = gp
		bJ = gq
		bK = gr
		goto W
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	bz = ge
	bA = gf
	bB = gg
	bC = gh
	bD = gi
	bE = gj
	bF = gl
	bG = gm
	bH = gn
	bI = gp
	bJ = gq
	bK = gr
W:
	if bK == 0 {
		cD = bz
		cE = bA
		cF = bB
		cG = bC
		cH = bD
		cI = bE
		cJ = bF
		cK = bG
		cL = bH
		cM = bI
		cN = bJ
		goto n
	}
	rI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < rI {
		cD = bz
		cE = bA
		cF = bB
		cG = bC
		cH = bD
		cI = bE
		cJ = bF
		cK = bG
		cL = bH
		cM = bI
		cN = bJ
		goto n
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = rJ
	if rJ != 0 {
		cD = bz
		cE = bA
		cF = bB
		cG = bC
		cH = bD
		cI = bE
		cJ = bF
		cK = bG
		cL = bH
		cM = bI
		cN = bJ
		goto n
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	cD = bz
	cE = bA
	cF = bB
	cG = bC
	cH = bD
	cI = bE
	cJ = bF
	cK = bG
	cL = bH
	cM = bI
	cN = bJ
n:
	if cE == 0 {
		bL = cD
		bM = cF
		bN = cG
		bO = cH
		bP = cI
		bQ = cJ
		bR = cK
		bS = cL
		bT = cM
		bU = cN
		goto X
	}
	aF = cD
	aG = cE
	aH = cF
	aI = cG
	aJ = cH
	aK = cI
	aL = cJ
	aM = cK
	aN = cL
	aO = cM
	aP = cN
e:
	rK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < rK {
		bL = aF
		bM = aH
		bN = aI
		bO = aJ
		bP = aK
		bQ = aL
		bR = aM
		bS = aN
		bT = aO
		bU = aP
		goto X
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = rL
	if rL != 0 {
		bL = aF
		bM = aH
		bN = aI
		bO = aJ
		bP = aK
		bQ = aL
		bR = aM
		bS = aN
		bT = aO
		bU = aP
		goto X
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	bL = aF
	bM = aH
	bN = aI
	bO = aJ
	bP = aK
	bQ = aL
	bR = aM
	bS = aN
	bT = aO
	bU = aP
X:
	dV = 0
	if bR == dV {
		d1 = bL
		d2 = bM
		d3 = bN
		d4 = bO
		d5 = bP
		d6 = dV
		d7 = bQ
		d8 = bS
		d9 = bT
		ea = bU
		goto m
	}
	rM = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < rM {
		d1 = bL
		d2 = bM
		d3 = bN
		d4 = bO
		d5 = bP
		d6 = dV
		d7 = bQ
		d8 = bS
		d9 = bT
		ea = bU
		goto m
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = rN
	if rN != 0 {
		d1 = bL
		d2 = bM
		d3 = bN
		d4 = bO
		d5 = bP
		d6 = dV
		d7 = bQ
		d8 = bS
		d9 = bT
		ea = bU
		goto m
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	d1 = bL
	d2 = bM
	d3 = bN
	d4 = bO
	d5 = bP
	d6 = dV
	d7 = bQ
	d8 = bS
	d9 = bT
	ea = bU
	goto m
cv:
	sk = m.G33
	if jl == sk {
		wt = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		gD = base.F64_eq(wt, float64(1))
		goto aH
	}
	jm = 0
	sl = m.Env.PyObject_RichCompare(m, l0, jk, int32(2))
	a = m.M
	jn = Fn5919(m, sl)
	a = m.M
	if jm <= jn {
		gD = jn
		goto aH
	}
	i2 = jm
	i3 = 544
	goto O
cw:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[254])))
	aR = Fn5815(m, sn, b+196, -2147483648)
	a = m.M
	if aR == 0 {
		X = jo
		Y = aQ
		Z = 546
		aa = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aQ
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gE
	so = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[255])))
	if aS == gE {
		goto cK
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jq {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = jq + 1
cL:
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[256])))
	ab = m.Env.PyObject_Vectorcall(m, sq, b+192|4, int32(-2147483647), aS)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jr {
		goto aL
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = js
	if js != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aL:
	if ab != 0 {
		goto cM
	}
cK:
	X = gE
	Y = aQ
	Z = 547
	aa = aR
	goto a
cM:
	if ab != aR {
		goto cN
	}
	gF = 0
	jt = m.Env.PyList_New(m, gF)
	a = m.M
	if jt != 0 {
		rO = jt
		rP = gF
		goto aK
	}
	dW = ab
	dX = aQ
	dY = 548
	dZ = aR
	d0 = gF
	goto l
cN:
	gG = m.Env.PyList_New(m, int32(1))
	a = m.M
	if gG == 0 {
		dW = ab
		dX = aQ
		dY = 548
		dZ = aR
		d0 = 0
		goto l
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ju {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ju + 1
cO:
	sr = *(*int32)(unsafe.Add(a, uint32(gG)+12))
	*(*int32)(unsafe.Add(a, uint32(sr))) = ab
	rO = gG
	rP = 0
	goto aK
cB:
	jw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jw {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = jw + 1
cP:
	gJ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < jx {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = jx + 1
cQ:
	su = m.Env.PyException_GetTraceback(m, aU)
	a = m.M
	ac = aU
	q = gJ
	r = su
	goto cC
f:
	sF = m.G5
	e = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if l2 != sF {
		goto cR
	}
	if e != 0 {
		goto cS
	}
	i2 = 0
	i3 = 561
	goto O
cG:
	j3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < j3 {
		goto S
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = j4
	if j4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto S
cF:
	ep = *(*int32)(unsafe.Add(a, uint32(aT)+88))
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+88)) = j0
	if ep == j0 {
		goto Y
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < j1 {
		goto Y
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = j2
	if j2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
Y:
	Fn5812(m, aT, q, ac, r)
	a = m.M
	goto f
cT:
	if q == 0 {
		goto Z
	}
	jU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jU {
		goto Z
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jV
	if jV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	if ac == 0 {
		goto aa
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jW {
		goto aa
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jX
	if jX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	if r == 0 {
		goto f
	}
	jY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jY {
		goto f
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jZ
	if jZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
cU:
	jN = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = ac
	if eo == 0 {
		goto ab
	}
	jO = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jO {
		goto ab
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = jP
	if jP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
ab:
	if q == 0 {
		goto ac
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jQ {
		goto ac
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jR
	if jR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	if r == 0 {
		b4 = b
		b5 = cO
		goto b
	}
	jS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jS {
		b4 = b
		b5 = cO
		goto b
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jT
	if jT == 0 {
		r8 = b
		r9 = cO
		sa = r
		goto cy
	}
	b4 = b
	b5 = cO
	goto b
cD:
	jB = 556
	b7 = m.Env.PyLong_FromSsize_t(m, jy)
	a = m.M
	if b7 == 0 {
		el = jB
		em = 0
		goto P
	}
	jC = Fn5951(m, l0, b7)
	a = m.M
	if jC < 0 {
		el = jB
		em = b7
		goto P
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jD {
		goto aM
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jE
	if jE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aM:
	if jC == 0 {
		goto cT
	}
	sB = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sB
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gL
	sC = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[257])))
	if aV == gL {
		goto cV
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jF {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = jF + 1
cW:
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[258])))
	cO = m.Env.PyObject_Vectorcall(m, sE, b+192|4, int32(-2147483647), aV)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jG {
		goto aN
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jH
	if jH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aN:
	if cO != 0 {
		goto cU
	}
cV:
	el = 557
	em = gL
	goto P
aO:
	iO = 0
	fN = rp
	fO = iO
	fP = rq
	fQ = e
	fR = rr
	fS = rs
	fT = rt
	fU = ru
	fV = iO
	fW = rv
	fX = rw
	fY = rx
	fZ = ry
	f0 = iO
	f1 = rz
	goto cH
o:
	ro = 0
	rp = fE
	rq = fF
	rr = fG
	rs = ro
	rt = fH
	ru = fI
	rv = fJ
	rw = fK
	rx = fL
	ry = fM
	rz = ro
	goto aO
aP:
	fE = rg
	fF = 0
	fG = rh
	fH = ri
	fI = rj
	fJ = rk
	fK = rl
	fL = rm
	fM = rn
	goto o
aQ:
	dF = 0
	rg = dF
	rh = gM
	ri = d
	rj = dF
	rk = dF
	rl = rf
	rm = dF
	rn = dF
	goto aP
aR:
	rf = 0
	goto aQ
ad:
	cC = 0
	dG = cC
	dH = iG
	dI = iH
	dJ = e
	dK = iI
	dL = iJ
	dM = iK
	dN = cC
	dO = iL
	dP = cC
	dQ = cC
	dR = cC
	dS = cC
	dT = iM
	dU = iN
	goto T
aS:
	iF = 0
	rc = 562
	if dE == iF {
		goto ae
	}
	rd = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < rd {
		goto ae
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = re
	if re != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	iG = iB
	iH = iC
	iI = rc
	iJ = x
	iK = d
	iL = iF
	iM = iD
	iN = iE
	goto ad
af:
	ra = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < ra {
		goto aT
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = rb
	if rb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
aT:
	iB = iw
	iC = iy
	dE = ix
	iD = iz
	iE = iA
	goto aS
ag:
	if ae == 0 {
		iB = fA
		iC = fB
		dE = ad
		iD = fC
		iE = fD
		goto aS
	}
	iw = fA
	ix = ad
	iy = fB
	dD = ae
	iz = fC
	iA = fD
	goto af
aU:
	fA = q7
	fB = 0
	fC = q8
	fD = q9
	goto ag
p:
	q6 = 0
	fA = fz
	fB = l
	fC = q6
	fD = q6
	goto ag
aV:
	q2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < q2 {
		goto aW
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = q3
	if q3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aW:
	wp = Fn5945(m)
	a = m.M
	if wp != 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q1
	q4 = m.G1
	if a7 != 0 {
		goto cY
	}
	q5 = 24961
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q4 + q5
	wq = m.G24
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	ws = m.Env.PyErr_Format(m, wr, q4+48057, b+32)
	a = m.M
cX:
	q7 = 0
	q8 = 0
	q9 = a7
	goto aU
q:
	bj = 0
	Fn5798(m, bj)
	a = m.M
	eb = bj
	ec = b
	ed = dC
	ee = dC
	ef = e
	eg = bj
	eh = bj
	ei = bj
	ej = bj
	ek = bj
	goto F
r:
	X = fx
	Y = e
	Z = fy
	aa = 0
	goto a
ah:
	J = 0
	ar = J
	as = J
	at = c
	au = e
	av = 579
	aw = J
	ax = J
	ay = J
	az = J
	aA = J
	aB = J
	aC = J
	aD = J
	aE = J
	goto d
s:
	nD = 0
	ai = nD
	a8 = eY
	aj = nD
c0:
	if df != 0 {
		goto c1
	}
	uL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	uM = m.G30
	nE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uL != uM {
		goto c2
	}
	if nE <= a8 {
		goto t
	}
	uN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(uN+a8<<2)))
	nF = *(*int32)(unsafe.Add(a, uint32(hB)))
	if nF < 1073741824 {
		nH = nF
		hD = hB
		goto aX
	}
	hE = hB
aY:
	o = hE
	p1 = a8 + 1
c3:
	p2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v4 = m.G31
	if p2 == v4 {
		goto c4
	}
	v5 = m.G30
	if p2 != v5 {
		goto c5
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p3 != 2 {
		du = p3
		goto aZ
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(p4)))
	p5 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < p5 {
		p6 = p4
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = p5 + 1
	v6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p6 = v6
c6:
	ig = *(*int32)(unsafe.Add(a, uint32(p6)+4))
	p7 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if p7 <= 1073741823 {
		qd = p7
		ij = ig
		qe = fn
		goto a0
	}
	dv = ig
	dw = fn
a1:
	qf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < qf {
		I = dv
		P = dw
		goto u
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = qg
	if qg == 0 {
		qm = dv
		qn = o
		qo = dw
		goto a2
	}
	I = dv
	P = dw
u:
	if aj == 0 {
		goto ai
	}
	qp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < qp {
		goto ai
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = qq
	if qq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ai:
	if ai == 0 {
		goto aj
	}
	qr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < qr {
		goto aj
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = qs
	if qs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aj:
	qt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < qt {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = qt + 1
c7:
	wh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	wi = m.G21
	if wh == wi {
		goto c8
	}
	aq = 0
	fp = -2147483647
	fq = b6
	bi = l2
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aq
	in = Fn5815(m, bi, fq, fp)
	a = m.M
	if aq == 0 {
		goto al
	}
	qy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < qy {
		goto al
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = qz
	if qz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
al:
	qA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < qA {
		goto a3
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = qB
	if qB != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a3:
	qC = 0
	if in != 0 {
		goto c9
	}
	qD = 0
da:
	qE = 0
	ir = qE
	dA = I
	is = qD
	it = P
	iu = qE
	iv = qC
a4:
	qS = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < qS {
		goto a5
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = qT
	if qT != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
a5:
	qU = ir
	qV = is
	dB = it
	qW = iu
	qX = iv
db:
	qY = 0
	if dB == qY {
		goto am
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < qZ {
		goto am
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = q0
	if q0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
am:
	iG = qU
	iH = c
	iI = 579
	iJ = F
	iK = qV
	iL = qY
	iM = qW
	iN = qX
	goto ad
a6:
	if 1073741823 < hA {
		F = eV
		eY = eW
		df = eX
		goto s
	}
	nC = hA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nC
	if nC != 0 {
		F = eV
		eY = eW
		df = eX
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	F = eV
	eY = eW
	df = eX
	goto s
dc:
	uK = *(*int32)(unsafe.Add(a, uint32(z)))
	hA = uK
	eV = eU
	eW = -1
	eX = nr
	goto a6
a7:
	rp = ns
	rq = nt
	rr = nu
	rs = nv
	rt = nw
	ru = nx
	rv = ny
	rw = nz
	rx = nA
	ry = nB
	rz = 0
	goto aO
cR:
	if e != 0 {
		goto dd
	}
	i2 = 0
	i3 = 578
	goto O
cS:
	j5 = 0
	d = m.Env.PyList_New(m, j5)
	a = m.M
	if d == 0 {
		i4 = e
		i5 = 562
		i6 = j5
		goto N
	}
	gM = 562
	cP = m.Env.PyNumber_Negative(m, l0)
	a = m.M
	if cP == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cP
	gN = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = sG
	sH = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sH
	j6 = b + 192 | 4
	sI = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[261])))
	sJ = m.G62
	gO = *(*int32)(unsafe.Add(a, uint32(sJ)+4))
	if sI != gO {
		goto de
	}
	j7 = 24
df:
	sM = m.G62
	j8 = *(*int32)(unsafe.Add(a, uint32(sM+j7)))
	if j8 == 0 {
		goto a8
	}
	sN = m.G62
	sO = m.T0[j8].(func(*base.Module, int32, int32, int32, int32) int32)(m, sN, j6, -2147483645, 0)
	a = m.M
	b8 = sO
dg:
	j9 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < j9 {
		goto a9
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ka
	if ka != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
a9:
	if b8 == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	kb = b + 196
	kc = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[262])))
	gP = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	sR = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[261])))
	if gP != sR {
		goto dh
	}
	kd = 24
di:
	ke = *(*int32)(unsafe.Add(a, uint32(eq+kd)))
	if ke == 0 {
		goto ba
	}
	sU = m.T0[ke].(func(*base.Module, int32, int32, int32, int32) int32)(m, eq, kb, -2147483646, 0)
	a = m.M
	w = sU
dj:
	kf = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kf {
		goto bb
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kg
	if kg != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bb:
	er = 0
	if w == er {
		rf = er
		goto aQ
	}
	kh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	sW = m.G30
	if kh == sW {
		goto dk
	}
	sX = m.G31
	if kh != sX {
		goto dl
	}
dk:
	ki = *(*int32)(unsafe.Add(a, uint32(w)))
	if ki <= 1073741823 {
		goto dm
	}
	x = w
	ew = 0
	cS = 0
an:
	kn = 0
	ad = kn
	ae = kn
	aW = ew
dn:
	if cS != 0 {
		goto do
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	s1 = m.G30
	ko = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if s0 != s1 {
		goto dp
	}
	if ko <= aW {
		goto v
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(s2+aW<<2)))
	kp = *(*int32)(unsafe.Add(a, uint32(gR)))
	if kp < 1073741824 {
		gT = gR
		kr = kp
		goto bc
	}
	gU = gR
bd:
	l = gU
	mC = aW + 1
dq:
	mD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	uc = m.G31
	if mD == uc {
		goto dr
	}
	ud = m.G30
	if mD != ud {
		goto ds
	}
	mE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if mE != 2 {
		c8 = mE
		goto be
	}
	mF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < mG {
		mH = mF
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = mG + 1
	ue = *(*int32)(unsafe.Add(a, uint32(l)+12))
	mH = ue
dt:
	ho = *(*int32)(unsafe.Add(a, uint32(mH)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(ho)))
	if mI <= 1073741823 {
		mO = mI
		mP = eQ
		hr = ho
		goto bf
	}
	c9 = eQ
	da = ho
bg:
	mQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mQ {
		L = c9
		N = da
		goto w
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mR
	if mR == 0 {
		mX = c9
		mY = l
		mZ = da
		goto bh
	}
	L = c9
	N = da
w:
	if ad == 0 {
		goto ao
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < m0 {
		goto ao
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = m1
	if m1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ao:
	if ae == 0 {
		goto ap
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < m2 {
		goto ap
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = m3
	if m3 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ap:
	m4 = 0
	T = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if T != 0 {
		goto du
	}
	ht = 0
	iw = ht
	ix = L
	iy = ht
	dD = N
	iz = ht
	iA = m4
	goto af
a8:
	sP = m.G62
	sQ = m.Env.PyObject_VectorcallDict(m, sP, j6, int32(-2147483645), int32(0))
	a = m.M
	b8 = sQ
	goto dg
de:
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+85)))
	if sK&8 == 0 {
		goto a8
	}
	sL = *(*int32)(unsafe.Add(a, uint32(gO)+28))
	j7 = sL
	goto df
ba:
	sV = m.Env.PyObject_VectorcallDict(m, eq, kb, int32(-2147483646), int32(0))
	a = m.M
	w = sV
	goto dj
dh:
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+85)))
	if sS&8 == 0 {
		goto ba
	}
	sT = *(*int32)(unsafe.Add(a, uint32(gP)+28))
	kd = sT
	goto di
bi:
	if 1073741823 < gQ {
		x = et
		ew = eu
		cS = ev
		goto an
	}
	km = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = km
	if km != 0 {
		x = et
		ew = eu
		cS = ev
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = et
	ew = eu
	cS = ev
	goto an
dl:
	es = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if es != 0 {
		goto dv
	}
	cQ = 0
	fE = cQ
	fF = w
	fG = gM
	fH = d
	fI = cQ
	fJ = cQ
	fK = er
	fL = cQ
	fM = cQ
	goto o
dm:
	kj = ki + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = kj
	kk = 0
	et = w
	gQ = kj
	eu = kk
	ev = kk
	goto bi
dv:
	sY = *(*int32)(unsafe.Add(a, uint32(es)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(sY)+112))
	if kl == 0 {
		cR = 0
		ns = cR
		nt = w
		nu = gM
		nv = es
		nw = d
		nx = cR
		ny = cR
		nz = er
		nA = cR
		nB = cR
		goto a7
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(w)))
	et = es
	gQ = sZ
	eu = -1
	ev = kl
	goto bi
v:
	ku = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ku {
		goto bj
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kv
	if kv != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bj:
	Fn5798(m, ae)
	a = m.M
	Fn5798(m, ad)
	a = m.M
	s6 = m.G12
	if d == s6 {
		goto bk
	}
	s7 = m.G11
	if d == s7 {
		goto bk
	}
	s8 = m.G5
	if d != s8 {
		goto dw
	}
bk:
	s9 = m.G12
	ky = base.B2i32(d == s9)
dx:
	if ky != 0 {
		goto dy
	}
	kz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kz {
		dC = d
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kz + 1
	dC = d
	goto q
do:
	ks = m.T0[cS].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if ks != 0 {
		l = ks
		mC = aW
		goto dq
	}
	kt = m.Env.PyErr_Occurred(m)
	a = m.M
	if kt == 0 {
		goto v
	}
	s3 = m.G25
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = Fn5842(m, kt, s4)
	a = m.M
	if s5 != 0 {
		goto dz
	}
	gV = 0
	q7 = gV
	q8 = gV
	q9 = gV
	goto aU
bc:
	*(*int32)(unsafe.Add(a, uint32(gT))) = kr + 1
	gU = gT
	goto bd
dp:
	if ko <= aW {
		goto v
	}
	gS = *(*int32)(unsafe.Add(a, uint32(x+16+aW<<2)))
	kq = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < kq {
		gU = gS
		goto bd
	}
	gT = gS
	kr = kq
	goto bc
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
dw:
	kw = 0
	kx = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if kw <= kx {
		ky = kx
		goto dx
	}
	X = d
	Y = e
	Z = 563
	aa = kw
	goto a
dy:
	kA = 565
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[263])))
	af = Fn5813(m, tb)
	a = m.M
	if af == 0 {
		fx = d
		fy = kA
		goto r
	}
	tc = *(*int32)(unsafe.Add(a, uint32(af)+4))
	td = m.G21
	if tc == td {
		goto dA
	}
	gY = 0
	cT = af
	kF = -2147483647
	kG = b6
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gY
	ex = Fn5815(m, cT, kG, kF)
	a = m.M
	Fn5798(m, gY)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kH {
		goto bl
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = kI
	if kI != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bl:
	if ex == 0 {
		fx = d
		fy = kA
		goto r
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kJ {
		goto bm
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = kK
	if kK != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
bm:
	te = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if te == 0 {
		goto dC
	}
	tf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(tf)))
	kL = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < kL {
		aX = ey
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = kL + 1
	aX = ey
bn:
	gZ = 0
	b9 = Fn5902(m, aX, gZ, gZ)
	a = m.M
	if b9 != 0 {
		goto dD
	}
	ez = 0
	rg = ez
	rh = 566
	ri = aX
	rj = ez
	rk = ez
	rl = d
	rm = ez
	rn = gZ
	goto aP
dA:
	gW = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < kB {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(gX))) = kB + 1
dE:
	kC = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < kC {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = kC + 1
dF:
	kD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kD {
		goto bo
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kE
	if kE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bo:
	gY = gX
	cT = gW
	kF = 2
	kG = b + 192
	goto dB
dC:
	kM = 0
	kN = Fn5906(m, d, kM)
	a = m.M
	if kN != 0 {
		aX = kN
		goto bn
	}
	X = d
	Y = e
	Z = 566
	aa = kM
	goto a
dD:
	kO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kO {
		goto bp
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kP
	if kP != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bp:
	g0 = 0
	cU = m.Env.PyNumber_Negative(m, l0)
	a = m.M
	if cU == 0 {
		dW = d
		dX = e
		dY = 567
		dZ = g0
		d0 = b9
		goto l
	}
	tg = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[264])))
	i = Fn5813(m, th)
	a = m.M
	if i == 0 {
		i7 = d
		i8 = e
		i9 = 568
		ja = g0
		jb = b9
		jc = cU
		goto aI
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ti = m.G30
	if kQ == ti {
		goto dG
	}
	tj = m.G31
	if kQ != tj {
		goto dH
	}
dG:
	kR = 0
	kS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kS {
		g1 = kR
		s = e
		eB = kR
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kS + 1
	kT = 0
	g1 = kT
	s = e
	eB = kT
bq:
	eC = 0
	eD = g1
	g = cU
	t = b9
aq:
	R = eC
	aZ = eD
dI:
	if eB != 0 {
		goto dJ
	}
	tl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	tm = m.G30
	kV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if tl != tm {
		goto dK
	}
	if kV <= aZ {
		goto x
	}
	tn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(tn+aZ<<2)))
	kW = *(*int32)(unsafe.Add(a, uint32(g2)))
	if kW < 1073741824 {
		g4 = g2
		kY = kW
		goto br
	}
	g5 = g2
bs:
	c3 = aZ + 1
	D = g5
dL:
	if R == 0 {
		goto ar
	}
	lY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lY {
		goto ar
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lZ
	if lZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ar:
	hh = 0
	l3 = Fn5913(m, t, D)
	a = m.M
	if hh <= l3 {
		goto dM
	}
	hm = 570
	hn = hh
bt:
	mz = hm
	mA = t
	mB = hn
dN:
	c7 = 0
	bk = D
	bl = c7
	bm = s
	bn = e
	bo = mz
	bp = c7
	bq = mA
	br = c7
	bs = mB
	bt = d
	bu = i
	bv = g
	bw = c7
	bx = c7
	goto c
dH:
	eA = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if eA == 0 {
		jd = d
		je = e
		jf = 569
		jg = g0
		jh = b9
		ji = i
		jj = cU
		goto aJ
	}
	tk = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(tk)+112))
	if kU != 0 {
		g1 = -1
		s = eA
		eB = kU
		goto bq
	}
	aY = 0
	ar = aY
	as = aY
	at = eA
	au = e
	av = 569
	aw = aY
	ax = b9
	ay = aY
	az = aY
	aA = d
	aB = i
	aC = cU
	aD = aY
	aE = aY
	goto d
dO:
	l4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < l4 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l4 + 1
dP:
	l5 = 571
	a4 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a4 != 0 {
		goto dQ
	}
	eL = 0
	bk = D
	bl = i
	bm = s
	bn = e
	bo = l5
	bp = eL
	bq = t
	br = eL
	bs = hh
	bt = d
	bu = i
	bv = g
	bw = eL
	bx = eL
	goto c
x:
	k1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < k1 {
		goto bu
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = k2
	if k2 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bu:
	k3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k3 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k3 + 1
dR:
	tr = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = tr
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	ts = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[265])))
	if a0 == 0 {
		k7 = d
		goto dS
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < k4 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = k4 + 1
dT:
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[266])))
	eE = m.Env.PyObject_VectorcallMethod(m, tu, b+192, int32(-2147483647), a0)
	a = m.M
	Fn5798(m, d)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < k5 {
		goto bv
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = k6
	if k6 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bv:
	if eE != 0 {
		goto dU
	}
	k7 = 0
dS:
	k8 = 0
	cD = R
	cE = k7
	cF = b
	cG = d
	cH = e
	cI = 574
	cJ = t
	cK = k8
	cL = k8
	cM = i
	cN = g
	goto n
dJ:
	kZ = m.T0[eB].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if kZ != 0 {
		c3 = aZ
		D = kZ
		goto dL
	}
	k0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k0 == 0 {
		goto x
	}
	to = m.G25
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	tq = Fn5842(m, k0, tp)
	a = m.M
	if tq != 0 {
		goto dV
	}
	ca = 0
	ar = R
	as = ca
	at = s
	au = e
	av = 569
	aw = ca
	ax = t
	ay = ca
	az = ca
	aA = d
	aB = i
	aC = g
	aD = ca
	aE = ca
	goto d
br:
	*(*int32)(unsafe.Add(a, uint32(g4))) = kY + 1
	g5 = g4
	goto bs
dK:
	if kV <= aZ {
		goto x
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(s+16+aZ<<2)))
	kX = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < kX {
		g5 = g3
		goto bs
	}
	g4 = g3
	kY = kX
	goto br
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
dU:
	k9 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < k9 {
		goto bw
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = la
	if la != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bw:
	K = 0
	eF = m.Env.PyList_New(m, K)
	a = m.M
	if eF == K {
		cd = K
		ce = K
		cf = K
		cg = K
		ch = K
		ci = K
		cj = K
		goto g
	}
	lb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tv = m.G30
	if lb == tv {
		goto dW
	}
	tw = m.G31
	if lb != tw {
		goto dX
	}
dW:
	lc = 0
	ld = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ld {
		g6 = lc
		y = d
		eH = lc
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ld + 1
	le = 0
	g6 = le
	y = d
	eH = le
bx:
	lg = 0
	a2 = g6
	cV = lg
	cW = lg
dY:
	if eH != 0 {
		goto dZ
	}
	ty = *(*int32)(unsafe.Add(a, uint32(y)+4))
	tz = m.G30
	lh = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ty != tz {
		goto d0
	}
	if lh <= a2 {
		goto y
	}
	tA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(tA+a2<<2)))
	li = *(*int32)(unsafe.Add(a, uint32(g7)))
	if li < 1073741824 {
		g9 = g7
		lk = li
		goto by
	}
	ha = g7
bz:
	j = ha
	lq = a2 + 1
d1:
	lr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tE = m.G31
	if lr == tE {
		goto d2
	}
	tF = m.G30
	if lr != tF {
		goto d3
	}
	ls = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ls != 2 {
		cX = ls
		goto bA
	}
	lt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < lu {
		lv = lt
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = lu + 1
	tG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	lv = tG
d4:
	hc = *(*int32)(unsafe.Add(a, uint32(lv)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(hc)))
	if lw <= 1073741823 {
		lC = lw
		hf = hc
		lD = eI
		goto bB
	}
	cY = hc
	cZ = eI
bC:
	lE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lE {
		cc = cY
		a3 = cZ
		goto z
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lF
	if lF == 0 {
		lL = j
		lM = cY
		lN = cZ
		goto bD
	}
	cc = cY
	a3 = cZ
z:
	Fn5798(m, cW)
	a = m.M
	Fn5798(m, cV)
	a = m.M
	tR = Fn5952(m, eF, a3)
	a = m.M
	if tR == 0 {
		a2 = lq
		cV = cc
		cW = a3
		goto dY
	}
	eK = 0
	cd = eK
	ce = eK
	cf = y
	cg = cc
	ch = a3
	ci = eK
	cj = eK
g:
	Fn5798(m, ch)
	a = m.M
	Fn5798(m, cg)
	a = m.M
	dG = R
	dH = cd
	dI = eF
	dJ = e
	dK = 575
	dL = ce
	dM = cf
	dN = t
	dO = K
	dP = 0
	dQ = d
	dR = i
	dS = g
	dT = ci
	dU = cj
	goto T
dX:
	ag = 0
	eG = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if eG == ag {
		cd = ag
		ce = ag
		cf = ag
		cg = ag
		ch = ag
		ci = ag
		cj = ag
		goto g
	}
	a1 = 0
	tx = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(tx)+112))
	if lf == a1 {
		cd = a1
		ce = a1
		cf = eG
		cg = a1
		ch = a1
		ci = a1
		cj = a1
		goto g
	}
	g6 = -1
	y = eG
	eH = lf
	goto bx
h:
	lX = 0
	cd = c1
	ce = lX
	cf = y
	cg = cV
	ch = cW
	ci = c2
	cj = lX
	goto g
bE:
	cd = lU
	ce = lV
	cf = y
	cg = cV
	ch = cW
	ci = lW
	cj = cb
	goto g
bF:
	lP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lP {
		goto bG
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lQ
	if lQ != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bG:
	tS = Fn5945(m)
	a = m.M
	if tS != 0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lO
	lR = m.G1
	if cb != 0 {
		goto d6
	}
	lS = 24961
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lR + lS
	tT = m.G24
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	tV = m.Env.PyErr_Format(m, tU, lR+48057, b+80)
	a = m.M
d5:
	lT = 0
	lU = 0
	lV = lT
	lW = lT
	goto bE
y:
	lo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lo {
		goto bH
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lp
	if lp != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bH:
	Fn5798(m, cW)
	a = m.M
	Fn5798(m, cV)
	a = m.M
	hb = 0
	Fn5798(m, hb)
	a = m.M
	eb = R
	ec = b
	ed = eF
	ee = d
	ef = e
	eg = hb
	eh = t
	ei = hb
	ej = i
	ek = g
	goto F
dZ:
	ll = m.T0[eH].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ll != 0 {
		j = ll
		lq = a2
		goto d1
	}
	lm = m.Env.PyErr_Occurred(m)
	a = m.M
	if lm == 0 {
		goto y
	}
	tB = m.G25
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = Fn5842(m, lm, tC)
	a = m.M
	if tD != 0 {
		goto d8
	}
	ln = 0
	c1 = ln
	c2 = ln
	goto h
by:
	*(*int32)(unsafe.Add(a, uint32(g9))) = lk + 1
	ha = g9
	goto bz
d0:
	if lh <= a2 {
		goto y
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(y+16+a2<<2)))
	lj = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < lj {
		ha = g8
		goto bz
	}
	g9 = g8
	lk = lj
	goto by
d8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
bD:
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
	cc = lM
	a3 = lN
	goto z
d3:
	C = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if C != 0 {
		goto d9
	}
	c1 = j
	c2 = 0
	goto h
bB:
	*(*int32)(unsafe.Add(a, uint32(hf))) = lC + 1
	cY = hf
	cZ = lD
	goto bC
ea:
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	lA = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < lA {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = lA + 1
eb:
	he = *(*int32)(unsafe.Add(a, uint32(j)+20))
	lB = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741824 <= lB {
		cY = he
		cZ = eJ
		goto bC
	}
	lC = lB
	hf = he
	lD = eJ
	goto bB
bA:
	if cX < 3 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	tH = m.G1
	tI = m.G24
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = m.Env.PyErr_Format(m, tJ, tH+94881, b+48)
	a = m.M
	c1 = j
	c2 = 0
	goto h
d2:
	lx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lx == 2 {
		goto ea
	}
	cX = lx
	goto bA
ec:
	hd = 0
	if cX < hd {
		c1 = j
		c2 = hd
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cX
	ly = m.G1
	if cX == 1 {
		goto ed
	}
	lz = 24961
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ly + lz
	tL = m.G24
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = m.Env.PyErr_Format(m, tM, ly+48057, b+64)
	a = m.M
	c1 = j
	c2 = hd
	goto h
ed:
	lz = 95378
	goto ee
d9:
	lG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lG {
		goto bI
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lH
	if lH != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bI:
	tO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(tO)+112))
	cb = m.T0[hg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if cb == 0 {
		lO = 0
		goto bF
	}
	c0 = m.T0[hg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if c0 == 0 {
		lO = 1
		goto bF
	}
	lI = 0
	tP = m.T0[hg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	tQ = Fn5944(m, tP, 2)
	a = m.M
	if !(lI <= tQ) {
		lU = lI
		lV = c0
		lW = C
		goto bE
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lJ {
		cc = c0
		a3 = cb
		goto z
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lK
	if lK != 0 {
		cc = c0
		a3 = cb
		goto z
	}
	lL = C
	lM = c0
	lN = cb
	goto bD
d6:
	lS = 95378
	goto d7
dM:
	if l3 == 0 {
		R = D
		aZ = c3
		goto dI
	}
	goto dO
dQ:
	l6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < l6 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = l6 + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = D
	l7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l7 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l7 + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = g
	tW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	tX = m.G21
	if tW == tX {
		goto eh
	}
	a5 = i
	ah = 0
	eM = -2147483646
	eN = b6
as:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ah
	eO = Fn5815(m, a5, eN, eM)
	a = m.M
	if ah == 0 {
		goto at
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mc {
		goto at
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = md
	if md != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
at:
	me = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < me {
		goto bJ
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = mf
	if mf != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bJ:
	mg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < mg {
		goto bK
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mh
	if mh != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bK:
	if eO != 0 {
		goto ei
	}
	hm = l5
	hn = 0
	goto bt
eh:
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l8 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < l8 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = l8 + 1
ej:
	l9 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < l9 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = l9 + 1
ek:
	hi = 3
	hj = b + 192
	ma = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ma {
		a5 = c4
		ah = c5
		eM = hi
		eN = hj
		goto as
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mb
	if mb != 0 {
		a5 = c4
		ah = c5
		eM = hi
		eN = hj
		goto as
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a5 = c4
	ah = c5
	eM = hi
	eN = hj
	goto as
ei:
	mi = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < mi {
		goto bL
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = mj
	if mj != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bL:
	tY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if tY == 0 {
		goto el
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(tZ)))
	mk = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < mk {
		a6 = eP
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = mk + 1
	a6 = eP
bM:
	hk = 0
	c6 = Fn5902(m, a6, hk, hk)
	a = m.M
	if c6 != 0 {
		goto em
	}
	fE = D
	fF = s
	fG = 572
	fH = a6
	fI = t
	fJ = hk
	fK = d
	fL = i
	fM = g
	goto o
el:
	ml = 0
	mm = Fn5906(m, d, ml)
	a = m.M
	if mm != 0 {
		a6 = mm
		goto bM
	}
	hm = 572
	hn = ml
	goto bt
em:
	mn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < mn {
		goto bN
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = mo
	if mo != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bN:
	mp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < mp {
		goto bO
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = mq
	if mq != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bO:
	mr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t0 = m.G34
	t1 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[253])))
	if mr != t0 {
		goto en
	}
	hl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hl&1 == 0 {
		goto eo
	}
	t2 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	S = t2
i:
	if S != 0 {
		goto ep
	}
	mz = 573
	mA = c6
	mB = 0
	goto dN
eq:
	mv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if mt != 0 {
		goto er
	}
	mw = mv
es:
	ub = m.Env.PyLong_FromLong(m, mw+-1)
	a = m.M
	S = ub
	goto i
en:
	t8 = m.G33
	if mr != t8 {
		goto et
	}
	wu = *(*float64)(unsafe.Add(a, uint32(g)+8))
	t9 = m.Env.PyFloat_FromDouble(m, base.F64_add(wu, float64(-1)))
	a = m.M
	S = t9
	goto i
eo:
	mt = hl & 2
	mu = int32(uint32(hl) >> 3)
	if mu == 1 {
		goto eq
	}
	if mu != 2 {
		goto eu
	}
	ww = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	wx = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	sb = ww<<30 | wx
	if mt != 0 {
		goto ev
	}
	sc = sb
ew:
	t3 = m.Env.PyLong_FromLongLong(m, sc+-1)
	a = m.M
	S = t3
	goto i
eu:
	t4 = m.G34
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+48))
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+4))
	t7 = m.T0[t6].(func(*base.Module, int32, int32) int32)(m, g, ms)
	a = m.M
	S = t7
	goto i
ev:
	sc = 0 - sb
	goto ew
et:
	ua = m.Env.PyNumber_InPlaceSubtract(m, g, ms)
	a = m.M
	S = ua
	goto i
er:
	mw = 0 - mv
	goto es
ep:
	mx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mx {
		eC = D
		eD = c3
		g = S
		t = c6
		goto aq
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = my
	if my != 0 {
		eC = D
		eD = c3
		g = S
		t = c6
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	eC = D
	eD = c3
	g = S
	t = c6
	goto aq
bh:
	m.Env.X_Py_Dealloc(m, mY)
	a = m.M
	L = mX
	N = mZ
	goto w
ds:
	E = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if E != 0 {
		goto ex
	}
	fz = 0
	goto p
bf:
	*(*int32)(unsafe.Add(a, uint32(hr))) = mO + 1
	c9 = mP
	da = hr
	goto bg
ey:
	eR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	mM = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < mM {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = mM + 1
ez:
	hq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	mN = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741824 <= mN {
		c9 = eR
		da = hq
		goto bg
	}
	mO = mN
	mP = eR
	hr = hq
	goto bf
be:
	if c8 < 3 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	uf = m.G1
	ug = m.G24
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	ui = m.Env.PyErr_Format(m, uh, uf+94881, b)
	a = m.M
	fz = 0
	goto p
dr:
	mJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if mJ == 2 {
		goto ey
	}
	c8 = mJ
	goto be
eA:
	hp = 0
	if c8 < hp {
		fz = hp
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c8
	mK = m.G1
	if c8 == 1 {
		goto eB
	}
	mL = 24961
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mK + mL
	uj = m.G24
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	ul = m.Env.PyErr_Format(m, uk, mK+48057, b+16)
	a = m.M
	fz = hp
	goto p
eB:
	mL = 95378
	goto eC
ex:
	mS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mS {
		goto bP
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mT
	if mT != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bP:
	um = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(um)+112))
	a7 = m.T0[hs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if a7 == 0 {
		q1 = 0
		goto aV
	}
	db = m.T0[hs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if db == 0 {
		q1 = 1
		goto aV
	}
	mU = 0
	un = m.T0[hs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	uo = Fn5944(m, un, 2)
	a = m.M
	if !(mU <= uo) {
		fA = db
		fB = mU
		fC = E
		fD = a7
		goto ag
	}
	mV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mV {
		L = a7
		N = db
		goto w
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mW
	if mW != 0 {
		L = a7
		N = db
		goto w
	}
	mX = a7
	mY = E
	mZ = db
	goto bh
du:
	m5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < m5 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = m5 + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = N
	m6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < m6 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = m6 + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = L
	up = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if up <= hu {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hu + 1
	uq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(uq+hu<<2))) = T
	eS = 0
au:
	hw = 0
	if eS == hw {
		ad = L
		ae = N
		aW = mC
		goto dn
	}
	iw = hw
	ix = L
	iy = T
	dD = N
	iz = hw
	iA = m4
	goto af
eF:
	hv = m.Env.PyList_Append(m, d, T)
	a = m.M
	m7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < m7 {
		eS = hv
		goto au
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = m8
	if m8 != 0 {
		eS = hv
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	eS = hv
	goto au
dd:
	m9 = 0
	c = m.Env.PyList_New(m, m9)
	a = m.M
	if c == 0 {
		i4 = e
		i5 = 579
		i6 = m9
		goto N
	}
	dc = m.Env.PyNumber_Negative(m, l0)
	a = m.M
	if dc == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dc
	hx = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ur
	us = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = us
	na = b + 192 | 4
	ut = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[261])))
	uu = m.G62
	hy = *(*int32)(unsafe.Add(a, uint32(uu)+4))
	if ut != hy {
		goto eG
	}
	nb = 24
eH:
	ux = m.G62
	nc = *(*int32)(unsafe.Add(a, uint32(ux+nb)))
	if nc == 0 {
		goto bQ
	}
	uy = m.G62
	uz = m.T0[nc].(func(*base.Module, int32, int32, int32, int32) int32)(m, uy, na, -2147483645, 0)
	a = m.M
	ck = uz
eI:
	nd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < nd {
		goto bR
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = ne
	if ne != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bR:
	if ck == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	nf = b + 196
	ng = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[262])))
	hz = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[261])))
	if hz != uC {
		goto eJ
	}
	nh = 24
eK:
	ni = *(*int32)(unsafe.Add(a, uint32(eT+nh)))
	if ni == 0 {
		goto bS
	}
	uF = m.T0[ni].(func(*base.Module, int32, int32, int32, int32) int32)(m, eT, nf, -2147483646, 0)
	a = m.M
	z = uF
eL:
	nj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < nj {
		goto bT
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = nk
	if nk != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bT:
	if z == 0 {
		goto ah
	}
	nl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	uH = m.G30
	if nl == uH {
		goto eM
	}
	uI = m.G31
	if nl != uI {
		goto eN
	}
eM:
	nm = *(*int32)(unsafe.Add(a, uint32(z)))
	if nm <= 1073741823 {
		goto eO
	}
	F = z
	eY = 0
	df = 0
	goto s
bQ:
	uA = m.G62
	uB = m.Env.PyObject_VectorcallDict(m, uA, na, int32(-2147483645), int32(0))
	a = m.M
	ck = uB
	goto eI
eG:
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+85)))
	if uv&8 == 0 {
		goto bQ
	}
	uw = *(*int32)(unsafe.Add(a, uint32(hy)+28))
	nb = uw
	goto eH
bS:
	uG = m.Env.PyObject_VectorcallDict(m, eT, nf, int32(-2147483646), int32(0))
	a = m.M
	z = uG
	goto eL
eJ:
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+85)))
	if uD&8 == 0 {
		goto bS
	}
	uE = *(*int32)(unsafe.Add(a, uint32(hz)+28))
	nh = uE
	goto eK
eN:
	np = 579
	nq = 0
	eU = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if eU != 0 {
		goto eP
	}
	dd = 0
	fE = dd
	fF = c
	fG = np
	fH = z
	fI = dd
	fJ = dd
	fK = nq
	fL = dd
	fM = dd
	goto o
eO:
	nn = nm + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = nn
	no = 0
	hA = nn
	eV = z
	eW = no
	eX = no
	goto a6
eP:
	uJ = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(uJ)+112))
	if nr != 0 {
		goto dc
	}
	de = 0
	ns = de
	nt = c
	nu = np
	nv = eU
	nw = z
	nx = de
	ny = de
	nz = nq
	nA = de
	nB = de
	goto a7
av:
	if ai == 0 {
		qU = ft
		qV = fu
		dB = aj
		qW = fv
		qX = fw
		goto db
	}
	ir = ft
	dA = ai
	is = fu
	it = aj
	iu = fv
	iv = fw
	goto a4
A:
	qR = 0
	ft = fs
	fu = o
	fv = qR
	fw = qR
	goto av
bU:
	qQ = 0
	ft = qO
	fu = qQ
	fv = qP
	fw = qQ
	goto av
eQ:
	qK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qK {
		goto bV
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qL
	if qL != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bV:
	wl = Fn5945(m)
	a = m.M
	if wl != 0 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = qJ
	qM = m.G1
	if bh != 0 {
		goto eS
	}
	qN = 24961
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qM + qN
	wm = m.G24
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	wo = m.Env.PyErr_Format(m, wn, qM+48057, b+128)
	a = m.M
eR:
	qO = bh
	qP = 0
	goto bU
t:
	nL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < nL {
		goto bW
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = nM
	if nM != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bW:
	Fn5798(m, ai)
	a = m.M
	Fn5798(m, aj)
	a = m.M
	uR = m.G12
	if c == uR {
		goto bX
	}
	uS = m.G11
	if c == uS {
		goto bX
	}
	uT = m.G5
	if c != uT {
		goto eU
	}
bX:
	uU = m.G12
	nP = base.B2i32(c == uU)
eV:
	if nP != 0 {
		goto eW
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nQ {
		dC = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = nQ + 1
	dC = c
	goto q
c1:
	nI = m.T0[df].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if nI != 0 {
		o = nI
		p1 = a8
		goto c3
	}
	nJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if nJ == 0 {
		goto t
	}
	uO = m.G25
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = Fn5842(m, nJ, uP)
	a = m.M
	if uQ != 0 {
		goto eX
	}
	nK = 0
	qO = nK
	qP = nK
	goto bU
aX:
	*(*int32)(unsafe.Add(a, uint32(hD))) = nH + 1
	hE = hD
	goto aY
c2:
	if nE <= a8 {
		goto t
	}
	hC = *(*int32)(unsafe.Add(a, uint32(F+16+a8<<2)))
	nG = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < nG {
		hE = hC
		goto aY
	}
	nH = nG
	hD = hC
	goto aX
eX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
eU:
	nN = 0
	nO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if nN <= nO {
		nP = nO
		goto eV
	}
	X = c
	Y = e
	Z = 580
	aa = nN
	goto a
eW:
	nR = 582
	uV = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[263])))
	ak = Fn5813(m, uW)
	a = m.M
	if ak == 0 {
		fx = c
		fy = nR
		goto r
	}
	uX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	uY = m.G21
	if uX == uY {
		goto eY
	}
	hH = 0
	dg = ak
	nW = -2147483647
	nX = b6
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hH
	eZ = Fn5815(m, dg, nX, nW)
	a = m.M
	Fn5798(m, hH)
	a = m.M
	nY = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < nY {
		goto bY
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = nZ
	if nZ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bY:
	if eZ == 0 {
		fx = c
		fy = nR
		goto r
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < n0 {
		goto bZ
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = n1
	if n1 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
bZ:
	uZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uZ == 0 {
		goto e0
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(u0)))
	n2 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < n2 {
		a9 = e0
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = n2 + 1
	a9 = e0
b0:
	hI = 0
	cl = Fn5902(m, a9, hI, hI)
	a = m.M
	if cl != 0 {
		goto e1
	}
	U = 0
	ar = U
	as = U
	at = a9
	au = e
	av = 583
	aw = U
	ax = U
	ay = hI
	az = U
	aA = c
	aB = U
	aC = U
	aD = U
	aE = U
	goto d
eY:
	hF = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	nS = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < nS {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = nS + 1
e2:
	nT = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < nT {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = nT + 1
e3:
	nU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < nU {
		goto b1
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = nV
	if nV != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b1:
	hH = hG
	dg = hF
	nW = 2
	nX = b + 192
	goto eZ
e0:
	n3 = 0
	n4 = Fn5906(m, c, n3)
	a = m.M
	if n4 != 0 {
		a9 = n4
		goto b0
	}
	X = c
	Y = e
	Z = 583
	aa = n3
	goto a
e1:
	n5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < n5 {
		goto b2
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = n6
	if n6 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
b2:
	hJ = 0
	dh = m.Env.PyNumber_Negative(m, l0)
	a = m.M
	if dh == 0 {
		dW = c
		dX = e
		dY = 584
		dZ = hJ
		d0 = cl
		goto l
	}
	u1 = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[264])))
	h = Fn5813(m, u2)
	a = m.M
	if h == 0 {
		i7 = c
		i8 = e
		i9 = 585
		ja = hJ
		jb = cl
		jc = dh
		goto aI
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u3 = m.G30
	if n7 == u3 {
		goto e4
	}
	u4 = m.G31
	if n7 != u4 {
		goto e5
	}
e4:
	n8 = 0
	n9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n9 {
		n = e
		hL = n8
		e2 = n8
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n9 + 1
	oa = 0
	n = e
	hL = oa
	e2 = oa
b3:
	oc = 0
	e3 = oc
	f = dh
	e4 = hL
	p = cl
	e5 = oc
aw:
	V = e3
	ba = e4
	O = e5
e6:
	if e2 != 0 {
		goto e7
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	u7 = m.G30
	od = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if u6 != u7 {
		goto e8
	}
	if od <= ba {
		goto B
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(u8+ba<<2)))
	oe = *(*int32)(unsafe.Add(a, uint32(hM)))
	if oe < 1073741824 {
		og = oe
		hO = hM
		goto b4
	}
	hP = hM
b5:
	do = ba + 1
	v = hP
e9:
	if V == 0 {
		goto ax
	}
	pg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pg {
		goto ax
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ph
	if ph != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	pi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pi {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = pi + 1
fa:
	vM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	vN = m.G21
	if vM == vN {
		goto fb
	}
	fh = -2147483647
	an = 0
	be = l2
	fi = b6
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = an
	B = Fn5815(m, be, fi, fh)
	a = m.M
	if an == 0 {
		goto az
	}
	pn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < pn {
		goto az
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = po
	if po != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
az:
	pp = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < pp {
		goto b6
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = pq
	if pq != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
b6:
	if B != 0 {
		goto fc
	}
	aF = v
	aG = n
	aH = b
	aI = c
	aJ = e
	aK = 587
	aL = p
	aM = 0
	aN = O
	aO = h
	aP = f
	goto e
e5:
	e1 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if e1 == 0 {
		jd = c
		je = e
		jf = 586
		jg = hJ
		jh = cl
		ji = h
		jj = dh
		goto aJ
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(u5)+112))
	if ob != 0 {
		n = e1
		hL = -1
		e2 = ob
		goto b3
	}
	hK = 0
	aF = hK
	aG = e1
	aH = b
	aI = c
	aJ = e
	aK = 586
	aL = cl
	aM = hK
	aN = hK
	aO = h
	aP = dh
	goto e
fd:
	aF = v
	aG = n
	aH = b
	aI = c
	aJ = e
	aK = id
	aL = p
	aM = ie
	aN = B
	aO = h
	aP = f
	goto e
aA:
	goto fd
fe:
	pv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pv {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = pv + 1
ff:
	ao = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ao != 0 {
		goto fg
	}
	pw = 0
	ge = v
	gf = n
	gg = b
	gh = c
	gi = e
	gj = 589
	gk = h
	gl = p
	gm = pw
	gn = B
	gp = h
	gq = f
	gr = pw
	goto cJ
B:
	oj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oj {
		goto b7
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ok
	if ok != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b7:
	ol = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ol {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ol + 1
fh:
	vc = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = vc
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	vd = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[265])))
	if bb == 0 {
		op = c
		goto fi
	}
	om = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < om {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = om + 1
fj:
	ve = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[266])))
	e6 = m.Env.PyObject_VectorcallMethod(m, vf, b+192, int32(-2147483647), bb)
	a = m.M
	Fn5798(m, c)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < on {
		goto b8
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = oo
	if oo != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
b8:
	if e6 != 0 {
		goto fk
	}
	op = 0
fi:
	hQ = 0
	iP = V
	iQ = hQ
	iR = b
	iS = c
	iT = e
	iU = 592
	iV = op
	iW = p
	iX = hQ
	iY = O
	iZ = h
	i0 = f
	i1 = hQ
	goto cI
e7:
	oh = m.T0[e2].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if oh != 0 {
		do = ba
		v = oh
		goto e9
	}
	oi = m.Env.PyErr_Occurred(m)
	a = m.M
	if oi == 0 {
		goto B
	}
	u9 = m.G25
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	vb = Fn5842(m, oi, va)
	a = m.M
	if vb != 0 {
		goto fl
	}
	aF = V
	aG = n
	aH = b
	aI = c
	aJ = e
	aK = 586
	aL = p
	aM = 0
	aN = O
	aO = h
	aP = f
	goto e
b4:
	*(*int32)(unsafe.Add(a, uint32(hO))) = og + 1
	hP = hO
	goto b5
e8:
	if od <= ba {
		goto B
	}
	hN = *(*int32)(unsafe.Add(a, uint32(n+16+ba<<2)))
	of = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < of {
		hP = hN
		goto b5
	}
	og = of
	hO = hN
	goto b4
fl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
fk:
	oq = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < oq {
		goto b9
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = or
	if or != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
b9:
	e7 = 0
	e8 = m.Env.PyList_New(m, e7)
	a = m.M
	if e8 == e7 {
		goto ca
	}
	os = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vg = m.G30
	if os == vg {
		goto fm
	}
	vh = m.G31
	if os != vh {
		goto fn
	}
fm:
	ot = 0
	ou = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ou {
		hR = ot
		u = c
		fa = ot
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ou + 1
	ov = 0
	hR = ov
	u = c
	fa = ov
cb:
	hS = 0
	bc = hR
	cm = hS
	cn = hS
	co = hS
fo:
	if fa != 0 {
		goto fp
	}
	vj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	vk = m.G30
	ox = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if vj != vk {
		goto fq
	}
	if ox <= bc {
		goto C
	}
	vl = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(vl+bc<<2)))
	oy = *(*int32)(unsafe.Add(a, uint32(hT)))
	if oy < 1073741824 {
		hV = hT
		oA = oy
		goto cc
	}
	hW = hT
cd:
	oG = bc + 1
	k = hW
fr:
	oH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vp = m.G31
	if oH == vp {
		goto fs
	}
	vq = m.G30
	if oH != vq {
		goto ft
	}
	oI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if oI != 3 {
		di = oI
		goto ce
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oK = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < oK {
		hY = oJ
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = oK + 1
	vr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hY = vr
fu:
	fc = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < oL {
		oM = hY
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = oL + 1
	vs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	oM = vs
fv:
	hZ = *(*int32)(unsafe.Add(a, uint32(oM)+8))
	oN = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if oN <= 1073741823 {
		h2 = hZ
		oU = oN
		oV = fb
		oW = fc
		goto cf
	}
	dj = hZ
	dk = fb
	dl = fc
cg:
	oX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oX {
		bd = dj
		cr = dk
		cs = dl
		goto D
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oY
	if oY == 0 {
		o5 = dj
		o6 = k
		o7 = dk
		o8 = dl
		goto ch
	}
	bd = dj
	cr = dk
	cs = dl
D:
	Fn5798(m, cn)
	a = m.M
	Fn5798(m, co)
	a = m.M
	Fn5798(m, cm)
	a = m.M
	vG = Fn5952(m, e8, bd)
	a = m.M
	if vG == 0 {
		bc = oG
		cm = bd
		cn = cr
		co = cs
		goto fo
	}
	dn = 0
	ct = u
	cu = dn
	cv = dn
	cw = cs
	cx = dn
	cy = bd
	cz = cr
	cA = dn
	cB = dn
j:
	Fn5798(m, cy)
	a = m.M
	Fn5798(m, cz)
	a = m.M
	Fn5798(m, cw)
	a = m.M
	dG = V
	dH = e8
	dI = ct
	dJ = e
	dK = 593
	dL = cu
	dM = cv
	dN = p
	dO = cx
	dP = O
	dQ = c
	dR = h
	dS = f
	dT = cA
	dU = cB
	goto T
ca:
	am = 0
	ct = am
	cu = am
	cv = am
	cw = am
	cx = e7
	cy = am
	cz = am
	cA = am
	cB = am
	goto j
fn:
	e9 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e9 == 0 {
		goto ca
	}
	al = 0
	vi = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(vi)+112))
	if ow == al {
		ct = e9
		cu = al
		cv = al
		cw = al
		cx = e7
		cy = al
		cz = al
		cA = al
		cB = al
		goto j
	}
	hR = -1
	u = e9
	fa = ow
	goto cb
ci:
	pf = 0
	ct = u
	cu = pc
	cv = pf
	cw = co
	cx = pd
	cy = cm
	cz = cn
	cA = pe
	cB = pf
	goto j
E:
	pc = k
	pd = fg
	pe = 0
	goto ci
aB:
	o9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < o9 {
		goto cj
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = pa
	if pa != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cj:
	vH = Fn5945(m)
	a = m.M
	if vH != 0 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h3
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h4
	vI = m.G1
	vJ = m.G24
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vL = m.Env.PyErr_Format(m, vK, vI+48057, b+176)
	a = m.M
fw:
	pb = 0
	ct = u
	cu = pb
	cv = h5
	cw = co
	cx = 0
	cy = cm
	cz = cn
	cA = cp
	cB = pb
	goto j
C:
	oD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oD {
		goto ck
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = oE
	if oE != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ck:
	Fn5798(m, cm)
	a = m.M
	Fn5798(m, cn)
	a = m.M
	Fn5798(m, co)
	a = m.M
	oF = 0
	Fn5798(m, oF)
	a = m.M
	eb = V
	ec = b
	ed = e8
	ee = c
	ef = e
	eg = oF
	eh = p
	ei = O
	ej = h
	ek = f
	goto F
fp:
	oB = m.T0[fa].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if oB != 0 {
		oG = bc
		k = oB
		goto fr
	}
	oC = m.Env.PyErr_Occurred(m)
	a = m.M
	if oC == 0 {
		goto C
	}
	vm = m.G25
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = Fn5842(m, oC, vn)
	a = m.M
	if vo != 0 {
		goto fx
	}
	hX = 0
	pc = hX
	pd = hX
	pe = hX
	goto ci
cc:
	*(*int32)(unsafe.Add(a, uint32(hV))) = oA + 1
	hW = hV
	goto cd
fq:
	if ox <= bc {
		goto C
	}
	hU = *(*int32)(unsafe.Add(a, uint32(u+16+bc<<2)))
	oz = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < oz {
		hW = hU
		goto cd
	}
	hV = hU
	oA = oz
	goto cc
fx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ch:
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
	bd = o5
	cr = o7
	cs = o8
	goto D
ft:
	A = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if A != 0 {
		goto fy
	}
	fg = 0
	goto E
cf:
	*(*int32)(unsafe.Add(a, uint32(h2))) = oU + 1
	dj = h2
	dk = oV
	dl = oW
	goto cg
fz:
	fd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	oR = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < oR {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = oR + 1
fA:
	fe = *(*int32)(unsafe.Add(a, uint32(k)+20))
	oS = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < oS {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = oS + 1
fB:
	h1 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	oT = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741824 <= oT {
		dj = h1
		dk = fd
		dl = fe
		goto cg
	}
	h2 = h1
	oU = oT
	oV = fd
	oW = fe
	goto cf
ce:
	if di < 4 {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	vt = m.G1
	vu = m.G24
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	vw = m.Env.PyErr_Format(m, vv, vt+94881, b+144)
	a = m.M
	fg = 0
	goto E
fs:
	oO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if oO == 3 {
		goto fz
	}
	di = oO
	goto ce
fC:
	h0 = 0
	if di < h0 {
		fg = h0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = di
	oP = m.G1
	if di == 1 {
		goto fD
	}
	oQ = 24961
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oP + oQ
	vx = m.G24
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	vz = m.Env.PyErr_Format(m, vy, oP+48057, b+160)
	a = m.M
	fg = h0
	goto E
fD:
	oQ = 95378
	goto fE
fy:
	oZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oZ {
		goto cl
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = o0
	if o0 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cl:
	vA = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(vB)+112))
	cp = m.T0[ff].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if cp == 0 {
		o1 = 0
		h3 = o1
		h4 = vA + 24961
		h5 = o1
		goto aB
	}
	vC = m.G1
	cq = m.T0[ff].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if cq == 0 {
		h3 = 1
		h4 = vC + 95378
		h5 = 0
		goto aB
	}
	vD = m.G1
	dm = m.T0[ff].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if dm == 0 {
		h3 = 2
		h4 = vD + 24961
		h5 = cq
		goto aB
	}
	o2 = 0
	vE = m.T0[ff].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	vF = Fn5944(m, vE, 3)
	a = m.M
	if !(o2 <= vF) {
		ct = u
		cu = o2
		cv = cq
		cw = co
		cx = A
		cy = cm
		cz = cn
		cA = cp
		cB = dm
		goto j
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < o3 {
		bd = dm
		cr = cp
		cs = cq
		goto D
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = o4
	if o4 != 0 {
		bd = dm
		cr = cp
		cs = cq
		goto D
	}
	o5 = dm
	o6 = A
	o7 = cp
	o8 = cq
	goto ch
fb:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	pj = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < pj {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = pj + 1
fF:
	pk = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < pk {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = pk + 1
fG:
	h6 = 2
	h7 = b + 192
	pl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pl {
		fh = h6
		an = dq
		be = dp
		fi = h7
		goto ay
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = pm
	if pm != 0 {
		fh = h6
		an = dq
		be = dp
		fi = h7
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	fh = h6
	an = dq
	be = dp
	fi = h7
	goto ay
fc:
	if O == 0 {
		goto aC
	}
	pr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pr {
		goto aC
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ps
	if ps != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	pt = 0
	pu = Fn5913(m, p, B)
	a = m.M
	if !(pt <= pu) {
		id = 588
		ie = pt
		goto aA
	}
	if pu == 0 {
		V = v
		ba = do
		O = B
		goto e6
	}
	goto fe
fg:
	px = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < px {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = px + 1
fH:
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = B
	py = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < py {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = py + 1
fI:
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = f
	pz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pz {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = pz + 1
fJ:
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = v
	vO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	vP = m.G21
	if vO == vP {
		goto fK
	}
	bf = h
	ap = 0
	fj = -2147483646
	fk = b6
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ap
	fl = Fn5815(m, bf, fk, fj)
	a = m.M
	if ap == 0 {
		goto aE
	}
	pE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < pE {
		goto aE
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = pF
	if pF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aE:
	pG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pG {
		goto cm
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pH
	if pH != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cm:
	pI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pI {
		goto cn
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pJ
	if pJ != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cn:
	if fl != 0 {
		goto fL
	}
	id = 589
	ie = 0
	goto aA
fK:
	dr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < pA {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = pA + 1
fM:
	pB = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < pB {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = pB + 1
fN:
	h8 = 3
	h9 = b + 192
	pC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pC {
		bf = dr
		ap = ds
		fj = h8
		fk = h9
		goto aD
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = pD
	if pD != 0 {
		bf = dr
		ap = ds
		fj = h8
		fk = h9
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bf = dr
	ap = ds
	fj = h8
	fk = h9
	goto aD
fL:
	pK = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < pK {
		goto co
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = pL
	if pL != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
co:
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if vQ == 0 {
		goto fO
	}
	vR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(vR)))
	pM = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < pM {
		bg = fm
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = pM + 1
	bg = fm
cp:
	ia = 0
	dt = Fn5902(m, bg, ia, ia)
	a = m.M
	if dt != 0 {
		goto fP
	}
	ib = 0
	ar = v
	as = n
	at = bg
	au = e
	av = 590
	aw = ib
	ax = p
	ay = ia
	az = B
	aA = c
	aB = h
	aC = f
	aD = ib
	aE = ib
	goto d
fO:
	pN = 0
	pO = Fn5906(m, c, pN)
	a = m.M
	if pO != 0 {
		bg = pO
		goto cp
	}
	id = 590
	ie = pN
	goto aA
fP:
	pP = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pP {
		goto cq
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = pQ
	if pQ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cq:
	pR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < pR {
		goto cr
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = pS
	if pS != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cr:
	pT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	vS = m.G34
	vT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[253])))
	if pT != vS {
		goto fQ
	}
	ic = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ic&1 == 0 {
		goto fR
	}
	vU = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	W = vU
k:
	if W != 0 {
		goto fS
	}
	aF = v
	aG = n
	aH = b
	aI = c
	aJ = e
	aK = 591
	aL = dt
	aM = 0
	aN = B
	aO = h
	aP = f
	goto e
fT:
	pX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if pV != 0 {
		goto fU
	}
	pY = pX
fV:
	v3 = m.Env.PyLong_FromLong(m, pY+-1)
	a = m.M
	W = v3
	goto k
fQ:
	v0 = m.G33
	if pT != v0 {
		goto fW
	}
	wv = *(*float64)(unsafe.Add(a, uint32(f)+8))
	v1 = m.Env.PyFloat_FromDouble(m, base.F64_add(wv, float64(-1)))
	a = m.M
	W = v1
	goto k
fR:
	pV = ic & 2
	pW = int32(uint32(ic) >> 3)
	if pW == 1 {
		goto fT
	}
	if pW != 2 {
		goto fX
	}
	wy = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	wz = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	sd = wy<<30 | wz
	if pV != 0 {
		goto fY
	}
	se = sd
fZ:
	vV = m.Env.PyLong_FromLongLong(m, se+-1)
	a = m.M
	W = vV
	goto k
fX:
	vW = m.G34
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+48))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+4))
	vZ = m.T0[vY].(func(*base.Module, int32, int32) int32)(m, f, pU)
	a = m.M
	W = vZ
	goto k
fY:
	se = 0 - sd
	goto fZ
fW:
	v2 = m.Env.PyNumber_InPlaceSubtract(m, f, pU)
	a = m.M
	W = v2
	goto k
fU:
	pY = 0 - pX
	goto fV
fS:
	pZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < pZ {
		e3 = v
		f = W
		e4 = do
		p = dt
		e5 = B
		goto aw
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p0
	if p0 != 0 {
		e3 = v
		f = W
		e4 = do
		p = dt
		e5 = B
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e3 = v
	f = W
	e4 = do
	p = dt
	e5 = B
	goto aw
cs:
	goto eQ
a2:
	m.Env.X_Py_Dealloc(m, qn)
	a = m.M
	I = qm
	P = qo
	goto u
c5:
	G = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if G != 0 {
		goto f0
	}
	fs = 0
	goto A
a0:
	*(*int32)(unsafe.Add(a, uint32(ij))) = qd + 1
	dv = ij
	dw = qe
	goto a1
f1:
	fo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	qb = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < qb {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = qb + 1
f2:
	ii = *(*int32)(unsafe.Add(a, uint32(o)+20))
	qc = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741824 <= qc {
		dv = ii
		dw = fo
		goto a1
	}
	qd = qc
	ij = ii
	qe = fo
	goto a0
aZ:
	if du < 3 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	v7 = m.G1
	v8 = m.G24
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = m.Env.PyErr_Format(m, v9, v7+94881, b+96)
	a = m.M
	fs = 0
	goto A
c4:
	p8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p8 == 2 {
		goto f1
	}
	du = p8
	goto aZ
f3:
	ih = 0
	if du < ih {
		fs = ih
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = du
	p9 = m.G1
	if du == 1 {
		goto f4
	}
	qa = 24961
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p9 + qa
	wb = m.G24
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	wd = m.Env.PyErr_Format(m, wc, p9+48057, b+112)
	a = m.M
	fs = ih
	goto A
f4:
	qa = 95378
	goto f5
f0:
	qh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < qh {
		goto ct
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = qi
	if qi != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ct:
	we = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(we)+112))
	bh = m.T0[ik].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if bh == 0 {
		qJ = 0
		goto cs
	}
	dx = m.T0[ik].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if dx == 0 {
		qJ = 1
		goto cs
	}
	qj = 0
	wf = m.T0[ik].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	wg = Fn5944(m, wf, 2)
	a = m.M
	if !(qj <= wg) {
		ft = bh
		fu = qj
		fv = dx
		fw = G
		goto av
	}
	qk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qk {
		I = dx
		P = bh
		goto u
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ql
	if ql != 0 {
		I = dx
		P = bh
		goto u
	}
	qm = dx
	qn = G
	qo = bh
	goto a2
c8:
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	qu = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < qu {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = qu + 1
f6:
	qv = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < qv {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = qv + 1
f7:
	il = 2
	im = b + 192
	qw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < qw {
		aq = dz
		fp = il
		fq = im
		bi = dy
		goto ak
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = qx
	if qx != 0 {
		aq = dz
		fp = il
		fq = im
		bi = dy
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	aq = dz
	fp = il
	fq = im
	bi = dy
	goto ak
f8:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = in
	qF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < qF {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = qF + 1
f9:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = P
	qG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qG {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = qG + 1
ga:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = I
	wj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	io = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if wj <= io {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = io + 1
	wk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(wk+io<<2))) = Q
	fr = 0
aF:
	iq = 0
	if fr == iq {
		ai = I
		a8 = p1
		aj = P
		goto c0
	}
	ir = Q
	dA = I
	is = iq
	it = P
	iu = iq
	iv = qC
	goto a4
c9:
	Q = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Q != 0 {
		goto f8
	}
	qD = in
	goto da
gb:
	ip = m.Env.PyList_Append(m, c, Q)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < qH {
		fr = ip
		goto aF
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = qI
	if qI != 0 {
		fr = ip
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	fr = ip
	goto aF
eS:
	qN = 95378
	goto eT
cY:
	q5 = 95378
	goto cZ
ae:
	iG = iB
	iH = iC
	iI = rc
	iJ = x
	iK = d
	iL = iF
	iM = iD
	iN = iE
	goto ad
}
func Fn10564(m *base.Module, l0 int32) int32 {
	a := m.M
	var nR, b, nS, fA, nT, nU, nV, fB, fC, di, dV, fD, fE, fF, fG, fH int32
	var fI, dW, nW, nX, nY, nZ, dX, fJ, dY, fK, n0, fL, dZ, n1, fM, n2 int32
	var fN, fO, fP, fQ, fR, fS, fT, d0, K, ch, fU, fV, d1, n3, n4, bN int32
	var dj, ba, n5, n6, fW, fX, n7, fY, fZ, d2, ci, n8, n9, d3, dk, d4 int32
	var d5, dl, dm, d6, dn, d7, d8, oa, ob, f0, f1, do, oc, dp, f2, f3 int32
	var od, f4, f5, oe, aP, f6, of, f7, og, f8, oh, f9, oi, ga, oj, gb int32
	var ok, gc, ol, gd, ge, gf, d9, om, on, oo, gg, op, oq, gh, cj, gi int32
	var gj, gk, gl, or, os, gm, ot, ou, ov, ow, ea, ox, oy, oz, oA, eb int32
	var oB, oC, gn, oD, oE, oF, oG, oH, oI, bb, ec, oJ, oK, bO, gp, oL int32
	var oM, oN, gq, gr, dq, oO, oP, bP, gs, oQ, oR, oS, gt, gu, ed, oT int32
	var oU, L, ee, gv, gw, bQ, gx, bR, gy, oV, oW, oX, gz, gA, bS, gB int32
	var oY, oZ, o0, gC, gD, bT, gE, o1, o2, o3, gF, gG, gH, gI, gJ, o4 int32
	var o5, bc, gK, o6, gL, bU, gM, o7, o8, o9, gN, gO, gP, gQ, pa, pb int32
	var aQ, pc, gR, pd, gS, pe, pf, bV, gT, gU, pg, ph, bW, gV, gW, ef int32
	var gX, pi, pj, pk, gY, gZ, pl, pm, bX, pn, bY, g0, g1, eg, g2, po int32
	var pp, pq, g3, g4, pr, ps, aR, pt, g5, pu, g6, pv, pw, ah, g7, g8 int32
	var bZ, ck, px, py, aS, pz, g9, pA, ha, pB, pC, aT, hb, hc, pD, pE int32
	var b0, b1, hd, he, hf, hg, s, hh, hi, hj, hk, hl, g, cl, hm, hn int32
	var ho, k, eh, hp, pF, pG, f, hq, pH, pI, hr, hs, ei, aJ, pJ, pK int32
	var aU, ht, pL, hu, pM, hv, pN, pO, ai, hw, hx, N, hy, hz, pP, pQ int32
	var pR, hA, hB, pS, pT, pU, ej, hC, pV, pW, pX, cm, pY, pZ, p0, p1 int32
	var bd, p2, cn, be, hD, hE, hF, hG, p3, p4, p5, hH, p6, p7, hI, hJ int32
	var hK, hL, dr, co, p8, p9, aV, qa, hM, qb, hN, qc, qd, bf, hO, hP int32
	var aj, hQ, hR, qe, qf, qg, ek, hS, qh, qi, qj, cp, qk, ql, qm, qn int32
	var bg, qo, cq, bh, hT, hU, hV, hW, qp, qq, qr, hX, qs, qt, hY, hZ int32
	var h0, h1, qu, qv, bi, el, qw, h2, h3, qx, qy, qz, h4, h5, h6, h7 int32
	var h8, h9, ia, ib, qA, qB, aW, qC, ic, qD, id, qE, qF, ak, ie, ig int32
	var qG, qH, aX, qI, ih, qJ, ii, qK, qL, aY, ij, ik, qM, qN, b2, b3 int32
	var em, il, im, in, io, t, ip, iq, ir, is, it, ds, i, dt, iu, iv int32
	var en, o, eo, iw, qO, qP, l, ix, qQ, qR, iy, iz, aK, ep, qS, qT int32
	var aZ, iA, qU, iB, qV, iC, qW, qX, R, iD, iE, A, iF, iG, qY, qZ int32
	var q0, iH, iI, q1, q2, q3, iJ, iK, q4, q5, q6, eq, iL, q7, q8, q9 int32
	var cr, ra, rb, rc, rd, bj, re, cs, bk, iM, iN, iO, iP, rf, rg, rh int32
	var iQ, ri, rj, iR, iS, iT, iU, rk, rl, bl, rm, iV, iW, rn, ro, rp int32
	var iX, iY, iZ, i0, i1, i2, i3, i4, rq, rr, aB, er, i5, rs, rt, a0 int32
	var ru, rv, b4, rw, b5, i6, i7, b6, i8, i9, ja, jb, b7, jc, jd, je int32
	var jf, jg, jh, u, ji, jj, jk, p, ct, jl, jm, v, jn, jo, jp, rx int32
	var n, jq, ry, rz, jr, js, b8, O, jt, ju, rA, rB, rC, jv, jw, rD int32
	var rE, rF, es, jx, rG, rH, rI, cu, rJ, rK, rL, rM, aL, rN, cv, rO int32
	var rP, rQ, jy, rR, rS, jz, jA, jB, jC, et, aM, jD, jE, rT, rU, rV int32
	var eu, jF, rW, rX, rY, cw, rZ, r0, r1, r2, aN, r3, cx, r4, r5, r6 int32
	var jG, r7, r8, jH, jI, jJ, jK, r9, sa, bm, sb, jL, jM, sc, sd, se int32
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, sf, sg, cy, b9, jW, jX, du int32
	var jY, sh, si, sj, jZ, j0, sk, sl, aC, j1, sm, sn, a1, so, sp, ca int32
	var sq, cb, j2, j3, cc, j4, j5, j6, j7, cd, j8, j9, ka, kb, w, kc int32
	var kd, ke, kf, dv, q, ce, kg, kh, x, ev, ki, kj, sr, r, kk, ss int32
	var st, kl, km, J, kn, dw, ko, su, sv, sw, kp, kq, sx, sy, sz, kr int32
	var ks, sA, sB, sC, kt, ku, sD, sE, sF, cz, sG, sH, sI, sJ, aO, sK int32
	var cA, sL, sM, sN, kv, sO, sP, kw, kx, ky, kz, kA, sQ, sR, bn, sS int32
	var kB, kC, sT, sU, sV, kD, kE, kF, kG, kH, kI, kJ, kK, kL, sW, sX int32
	var cB, cf, kM, kN, ew, kO, sY, sZ, s0, kP, kQ, s1, s2, a2, s3, kR int32
	var s4, kS, s5, s6, bo, kT, kU, y, kV, kW, kX, h, cC, kY, kZ, j int32
	var ex, k0, s7, s8, e, k1, k2, k3, s9, ta, k4, k5, bp, dx, tb, tc int32
	var a3, td, k6, te, k7, tf, tg, aD, ey, k8, k9, P, la, lb, th, ti int32
	var tj, lc, ld, tk, tl, tm, le, lf, tn, to, tp, ez, lg, tq, tr, ts int32
	var cD, tt, tu, tv, tw, S, tx, eA, ty, tz, lh, tA, tB, li, tC, tD int32
	var cE, bq, lj, lk, ll, lm, tE, tF, tG, ln, tH, tI, lo, lp, lq, lr int32
	var ls, eB, tJ, tK, a4, tL, lt, tM, lu, tN, tO, aE, lv, lw, eC, Q int32
	var lx, ly, lz, lA, lB, lC, eD, lD, lE, tP, tQ, tR, lF, lG, tS, tT int32
	var tU, lH, lI, tV, tW, tX, eE, lJ, tY, tZ, t0, cF, t1, t2, t3, t4 int32
	var T, t5, eF, t6, t7, lK, t8, t9, lL, ua, ub, cG, br, lM, lN, lO int32
	var lP, lQ, uc, ud, ue, lR, uf, ug, lS, lT, lU, lV, eG, dy, uh, ui int32
	var a5, uj, lW, uk, lX, ul, um, bs, lY, lZ, a6, l1, l2, l3, un, uo int32
	var up, cH, uq, ur, us, ut, bt, uu, cI, cJ, l4, l5, l6, l7, l8, uv int32
	var uw, bu, l9, ma, ux, uy, uz, mb, uA, uB, mc, md, me, mf, uC, uD int32
	var bv, mg, uE, mh, mi, uF, uG, uH, mj, mk, ml, mm, mn, mo, mp, mq int32
	var cg, mr, ms, uI, uJ, uK, mt, mu, mv, mw, eH, mx, my, mz, cK, mA int32
	var mB, mC, mD, eI, cL, mE, dz, dA, mF, eJ, eK, mG, mH, mI, mJ, mK int32
	var mL, eL, eM, U, V, W, X, Y, Z, mM, mN, mO, mP, mQ, mR, mS int32
	var mT, eN, eO, eP, eQ, dB, bw, bx, by, cM, eR, eS, eT, eU, eV, eW int32
	var dC, dD, dE, dF, dG, dH, dI, mU, aF, aG, aH, aI, eX, cN, cO, cP int32
	var cQ, cR, cS, aa, ab, ac, ad, ae, af, ag, mV, cT, cU, cV, cW, cX int32
	var mW, eY, eZ, e0, e1, e2, e3, e4, mX, cY, cZ, c0, c1, c2, dJ, dK int32
	var mY, e5, e6, e7, e8, e9, mZ, m0, fa, m1, m2, m3, al, am, an, ao int32
	var ap, aq, ar, m4, m5, m6, m7, m8, fb, fc, fd, fe, dL, m9, na, nb int32
	var nc, ff, fg, fh, fi, fj, fk, nd, ne, nf, ng, nh, dM, a7, a8, a9 int32
	var ni, nj, nk, nl, fl, fm, fn, fo, fp, fq, fr, fs, nm, z, B, C int32
	var D, E, F, G, H, I, nn, no, ft, as, at, au, av, aw, ax, ay int32
	var az, aA, np, nq, c3, c4, c5, c6, c7, c8, c9, da, bz, bA, bB, bC int32
	var bD, bE, bF, bG, nr, ns, db, dc, dd, de, df, dg, dh, dN, dO, dP int32
	var dQ, dR, dS, dT, nt, nu, bH, bI, bJ, bK, bL, bM, nv, nw, nx, ny int32
	var nz, nA, nB, nC, nD, nE, nF, fu, fv, nG, nH, uL, uM, uN, fw, fx int32
	var nI, nJ, nK, nL, c, d, uO, nM, uP, uQ, fy, nN, dU, uR, nO, nP int32
	var uS, uT, uU, uV, uW, uX, nQ, fz int32
	var uY int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n0, p2, qo, qw, re, rm, rN, r3, sb, sK, sS, tx, t5, uu, uE
	nR = m.G0
	b = nR - 256
	m.G0 = b
	nS = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[267])))
	if fA == 0 {
		goto b5
	}
	if fA != l0 {
		goto b6
	}
	fz = 0
W:
	m.G0 = b + 256
	return fz
b5:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fB {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fB + 1
b7:
	fC = m.G1
	*(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[267]))) = l0
	di = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[268]))) = di
	dV = 0
	if di != 0 {
		goto b8
	}
	c = dV
	d = 1
a:
	uO = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[267])))
	if nM == 0 {
		goto b9
	}
	uP = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[268])))
	if c^1|base.B2i32(uQ == 0) != 0 {
		dU = nM
		goto ca
	}
	fy = m.G1
	Fn10582(m, fy+40292, d, fy+2732)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[267])))
	if nN == 0 {
		goto h
	}
	dU = nN
ca:
	uR = m.G1
	*(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[267]))) = 0
	nO = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < nO {
		goto h
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = nP
	if nP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
h:
	uW = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[267])))
	if uX != 0 {
		goto cb
	}
	nQ = -1
cc:
	fz = nQ
	goto W
b6:
	nT = m.G1
	nU = m.G6
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	m.Env.PyErr_SetString(m, nV, nT+91756)
	a = m.M
	fz = -1
	goto W
b8:
	fD = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < fD {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = fD + 1
cd:
	fE = m.G1
	fF = m.Env.PyImport_AddModuleRef(m, fE+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[269]))) = fF
	if fF == 0 {
		c = dV
		d = 1
		goto a
	}
	fG = m.G1
	fH = m.Env.PyImport_AddModuleRef(m, fG+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[270]))) = fH
	if fH == 0 {
		c = dV
		d = 1
		goto a
	}
	fI = 0
	dW = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[267])))
	nX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[269])))
	nY = m.Env.PyObject_SetAttrString(m, nW, dW+76223, nX)
	a = m.M
	if !(fI <= nY) {
		c = fI
		d = 1
		goto a
	}
	nZ = m.G7
	dX = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if dX&-65536 == 51314688 {
		goto ce
	}
	fJ = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dX) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dX)>>(uint(fJ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dY + 40297
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dY + 49329
	fK = b + 48
	n0 = m.Env.PyOS_snprintf(m, fK, int32(200), dY+66380, b+fJ)
	a = m.M
	fL = 1
	dZ = 0
	n1 = m.Env.PyErr_WarnEx(m, dZ, fK, fL)
	a = m.M
	if n1 < dZ {
		c = dZ
		d = fL
		goto a
	}
ce:
	fM = 0
	n2 = m.G1
	fN = m.Env.PyTuple_New(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[271]))) = fN
	if fN == 0 {
		c = fM
		d = 1
		goto a
	}
	fO = 0
	fP = m.G1
	fQ = m.Env.PyBytes_FromStringAndSize(m, fP+95378, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[272]))) = fQ
	if fQ == 0 {
		c = fO
		d = 1
		goto a
	}
	fR = 0
	fS = m.G1
	fT = m.Env.PyUnicode_FromStringAndSize(m, fS+95378, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[273]))) = fT
	if fT == 0 {
		c = fR
		d = 1
		goto a
	}
	d0 = 0
	K = m.Env.PyBytes_FromStringAndSize(m, d0, int32(1633))
	a = m.M
	if K == d0 {
		c = d0
		d = 1
		goto a
	}
	ch = K + 16
	fU = 0
	fV = fU
	d1 = fU
cf:
	n3 = m.G1
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(n3+583408+d1))))
	bN = fV
	dj = n4 | 65280
	ba = d1 + 1
cg:
	if dj&1 == 0 {
		goto ch
	}
	n5 = m.G1
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n5+583408+ba))))
	*(*uint8)(unsafe.Add(a, uint32(ch+bN))) = uint8(n6)
	fW = 1
	dl = bN + fW
	dm = ba + fW
ci:
	if 1633 <= uint32(dl) {
		goto cj
	}
	if dj&512 == 0 {
		fV = dl
		d1 = dm
		goto cf
	}
	bN = dl
	dj = int32(uint32(dj) >> 1)
	ba = dm
	goto cg
cj:
	if dm != 1068 {
		goto ck
	}
	d6 = 0
	dn = d6
	d7 = d6
	d8 = d6
cl:
	oa = m.G1
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(oa+583056+dn))))
	f0 = ob & 511
	f1 = 0
	do = m.Env.PyUnicode_DecodeUTF8(m, ch+d7, f0, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = do
	if do == f1 {
		dp = do
		goto X
	}
	if uint32(d8) < 18 {
		dp = do
		goto X
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dp = oc
X:
	if dp != 0 {
		goto cm
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f2 {
		goto v
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f3
	if f3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	c = 0
	d = 1
	goto a
ch:
	fX = ba + 2
	n7 = m.G1
	fY = n7 + 583408 + ba
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(fY))))
	d2 = fZ & 255
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(fY+1))))
	if fZ <= -1 {
		goto cn
	}
	d3 = fX
	dk = ci
	d4 = d2
Y:
	d5 = dk + 3
	if d5 == 0 {
		goto co
	}
	base.MemoryCopy(m, ch+bN, ch+(bN-(d4+dk))+-3, d5)
co:
	dl = d5 + bN
	dm = d3
	goto ci
cn:
	if !(base.I32_extend8_s(ci) < 0) {
		d3 = fX
		dk = ci & 31
		d4 = ci<<2&384 + d2
		goto Y
	}
	n8 = m.G1
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(n8+583408+ba+2))))
	d3 = ba + 3
	dk = n9
	d4 = ci<<7&16256 + d2
	goto Y
Z:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = nK
	d = nL
	goto a
ck:
	uL = m.G1
	uM = m.G6
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	m.Env.PyErr_SetString(m, uN, uL+64509)
	a = m.M
	fw = 1
	fx = 0
	nI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < nI {
		c = fx
		d = fw
		goto a
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = nJ
	if nJ != 0 {
		c = fx
		d = fw
		goto a
	}
	nK = fx
	nL = fw
	goto Z
cp:
	oe = m.G1
	aP = ch + f4
	f6 = m.Env.PyBytes_FromStringAndSize(m, aP, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[274]))) = f6
	if f6 == 0 {
		goto i
	}
	of = m.G1
	f7 = m.Env.PyBytes_FromStringAndSize(m, aP+9, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[275]))) = f7
	if f7 == 0 {
		goto i
	}
	og = m.G1
	f8 = m.Env.PyBytes_FromStringAndSize(m, aP+20, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[276]))) = f8
	if f8 == 0 {
		goto i
	}
	oh = m.G1
	f9 = m.Env.PyBytes_FromStringAndSize(m, aP+27, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[277]))) = f9
	if f9 == 0 {
		goto i
	}
	oi = m.G1
	ga = m.Env.PyBytes_FromStringAndSize(m, aP+52, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[278]))) = ga
	if ga == 0 {
		goto i
	}
	oj = m.G1
	gb = m.Env.PyBytes_FromStringAndSize(m, aP+57, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[279]))) = gb
	if gb == 0 {
		goto i
	}
	ok = m.G1
	gc = m.Env.PyBytes_FromStringAndSize(m, aP+77, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[280]))) = gc
	if gc == 0 {
		goto i
	}
	ol = m.G1
	gd = m.Env.PyBytes_FromStringAndSize(m, aP+155, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[281]))) = gd
	if gd == 0 {
		goto i
	}
	ge = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ge {
		goto aa
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gf
	if gf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aa:
	d9 = 128
cq:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om+927652+d9)))
	oo = m.Env.PyObject_Hash(m, on)
	a = m.M
	if oo == -1 {
		goto v
	}
	gg = d9 + 4
	if gg != 508 {
		d9 = gg
		goto cq
	}
	op = m.Env.PyErr_Occurred(m)
	a = m.M
	if op != 0 {
		goto f
	}
	oq = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = oq
	gh = 1
	cj = m.Env.PyTuple_Pack(m, gh, b)
	a = m.M
	if cj == 0 {
		goto cr
	}
	gi = m.G1
	gj = Fn10565(m, 0, gi+793664, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[282]))) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gk {
		gm = gj
		goto cs
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gl
	if gl != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
ct:
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[282])))
	gm = os
cs:
	if gm != 0 {
		goto ab
	}
cr:
	ot = m.Env.PyErr_Occurred(m)
	a = m.M
	if ot == 0 {
		goto ab
	}
	c = gh
	d = 1
	goto a
cm:
	od = m.G1
	*(*int32)(unsafe.Add(a, uint32(od+927652+dn+128))) = dp
	f4 = d7 + f0
	f5 = d8 + 1
	if f5 != 87 {
		dn = dn + 4
		d7 = f4
		d8 = f5
		goto cl
	}
	goto cp
i:
	fu = 1
	fv = 0
	nG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < nG {
		c = fv
		d = fu
		goto a
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = nH
	if nH == 0 {
		nK = fv
		nL = fu
		goto Z
	}
	c = fv
	d = fu
	goto a
f:
	nF = 1
	c = nF
	d = nF
	goto a
ab:
	ou = m.Env.PyErr_Occurred(m)
	a = m.M
	if ou != 0 {
		goto f
	}
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[283])))
	if ow == 0 {
		goto cu
	}
	ea = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[267])))
	oy = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[284])))
	oz = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[285])))
	oA = m.Env.PyObject_SetAttr(m, ox, oy, oz)
	a = m.M
	if oA < 0 {
		goto f
	}
cu:
	eb = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eb == 0 {
		goto f
	}
	oB = m.G1
	oC = m.Env.PyDict_GetItemString(m, eb, oB+40297)
	a = m.M
	if oC != 0 {
		goto cv
	}
	gn = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[267])))
	oE = m.Env.PyDict_SetItemString(m, eb, gn+40297, oD)
	a = m.M
	if oE < 0 {
		goto f
	}
cv:
	oF = Fn10566(m)
	a = m.M
	if oF < 0 {
		goto f
	}
	oG = Fn10567(m)
	a = m.M
	if oG < 0 {
		goto f
	}
	oH = Fn10568(m)
	a = m.M
	if oH < 0 {
		goto f
	}
	oI = Fn10569(m)
	a = m.M
	if oI < 0 {
		goto f
	}
	bb = 1
	ec = 0
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[286])))
	bO = Fn10570(m, oK, ec, ec)
	a = m.M
	if bO == 0 {
		c = bb
		d = 4
		goto a
	}
	gp = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[268])))
	oM = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[286])))
	oN = m.Env.PyDict_SetItem(m, oL, oM, bO)
	a = m.M
	if 0 <= oN {
		goto cw
	}
	a7 = bO
	a8 = 4
	a9 = ec
k:
	ni = a7
	nj = a8
	nk = a9
	nl = 0
cx:
	fl = 0
	fm = ni
	fn = nj
	fo = fl
	fp = nk
	fq = nl
	fr = fl
	fs = fl
ac:
	nm = 0
	z = fm
	B = fn
	C = fo
	D = fp
	E = fq
	F = nm
	G = fr
	H = nm
	I = fs
b:
	nn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nn {
		goto ad
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = no
	if no != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	ft = 0
	if F == ft {
		c3 = B
		c4 = C
		c5 = D
		c6 = E
		c7 = G
		c8 = H
		c9 = ft
		da = I
		goto w
	}
	as = B
	at = C
	au = D
	av = E
	aw = F
	ax = G
	ay = H
	az = ft
	aA = I
j:
	np = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < np {
		c3 = as
		c4 = at
		c5 = au
		c6 = av
		c7 = ax
		c8 = ay
		c9 = az
		da = aA
		goto w
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = nq
	if nq != 0 {
		c3 = as
		c4 = at
		c5 = au
		c6 = av
		c7 = ax
		c8 = ay
		c9 = az
		da = aA
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	c3 = as
	c4 = at
	c5 = au
	c6 = av
	c7 = ax
	c8 = ay
	c9 = az
	da = aA
w:
	if c8 == 0 {
		db = c3
		dc = c4
		dd = c5
		de = c6
		df = c7
		dg = c9
		dh = da
		goto x
	}
	bz = c3
	bA = c4
	bB = c5
	bC = c6
	bD = c7
	bE = c8
	bF = c9
	bG = da
r:
	nr = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < nr {
		db = bz
		dc = bA
		dd = bB
		de = bC
		df = bD
		dg = bF
		dh = bG
		goto x
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ns
	if ns != 0 {
		db = bz
		dc = bA
		dd = bB
		de = bC
		df = bD
		dg = bF
		dh = bG
		goto x
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	db = bz
	dc = bA
	dd = bB
	de = bC
	df = bD
	dg = bF
	dh = bG
x:
	if df == 0 {
		bH = db
		bI = dc
		bJ = dd
		bK = de
		bL = dg
		bM = dh
		goto y
	}
	dN = db
	dO = dc
	dP = dd
	dQ = de
	dR = df
	dS = dg
	dT = dh
cy:
	nt = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nt {
		bH = dN
		bI = dO
		bJ = dP
		bK = dQ
		bL = dS
		bM = dT
		goto y
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = nu
	if nu != 0 {
		bH = dN
		bI = dO
		bJ = dP
		bK = dQ
		bL = dS
		bM = dT
		goto y
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	bH = dN
	bI = dO
	bJ = dP
	bK = dQ
	bL = dS
	bM = dT
y:
	if bM == 0 {
		goto z
	}
	nv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < nv {
		goto z
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = nw
	if nw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
z:
	if bI == 0 {
		goto A
	}
	nx = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < nx {
		goto A
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ny
	if ny != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
A:
	if bK == 0 {
		goto B
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < nz {
		goto B
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = nA
	if nA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
B:
	if bJ == 0 {
		goto C
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < nB {
		goto C
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = nC
	if nC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
C:
	if bL == 0 {
		c = bb
		d = bH
		goto a
	}
	nD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < nD {
		c = bb
		d = bH
		goto a
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = nE
	if nE != 0 {
		c = bb
		d = bH
		goto a
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	c = bb
	d = bH
	goto a
cw:
	gq = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gq {
		goto ae
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gr
	if gr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ae:
	dq = 0
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[287])))
	bP = Fn10570(m, oP, dq, dq)
	a = m.M
	if bP == 0 {
		c = bb
		d = 5
		goto a
	}
	gs = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[268])))
	oR = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[287])))
	oS = m.Env.PyDict_SetItem(m, oQ, oR, bP)
	a = m.M
	if !(0 <= oS) {
		a7 = bP
		a8 = 5
		a9 = dq
		goto k
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gt {
		goto af
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gu
	if gu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
af:
	ed = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oT
	uY = *(*int64)(unsafe.Add(a, uint32(ed)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = uY
	oU = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[290])))
	L = Fn10570(m, oU, b+48, 3)
	a = m.M
	if L == 0 {
		c = bb
		d = 6
		goto a
	}
	ee = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[291])))
	gw = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[289])))
	bQ = 6
	gx = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[288])))
	bR = Fn10571(m, L, gx)
	a = m.M
	if bR == 0 {
		a7 = L
		a8 = bQ
		a9 = dq
		goto k
	}
	gy = 0
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[268])))
	oX = m.Env.PyDict_SetItem(m, oW, gx, bR)
	a = m.M
	if oX < gy {
		fh = L
		fi = bQ
		fj = gy
		fk = bR
		goto D
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gz {
		goto ag
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gA
	if gA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ag:
	bS = Fn10571(m, L, gw)
	a = m.M
	if bS == 0 {
		ff = L
		fg = bQ
		goto E
	}
	gB = 0
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[268])))
	o0 = m.Env.PyDict_SetItem(m, oZ, gw, bS)
	a = m.M
	if o0 < gB {
		fh = L
		fi = bQ
		fj = gB
		fk = bS
		goto D
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gC {
		goto ah
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gD
	if gD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ah:
	bT = Fn10571(m, L, gv)
	a = m.M
	if bT == 0 {
		ff = L
		fg = bQ
		goto E
	}
	gE = 0
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[268])))
	o3 = m.Env.PyDict_SetItem(m, o2, gv, bT)
	a = m.M
	if o3 < gE {
		m9 = L
		na = bQ
		nb = gE
		nc = bT
		goto ai
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gF {
		goto aj
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gG
	if gG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aj:
	gH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gH {
		goto ak
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gI
	if gI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	gJ = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[293])))
	bc = Fn10570(m, o5, b+48, 1)
	a = m.M
	if bc != 0 {
		goto cz
	}
	c = 1
	d = 8
	goto a
al:
	dM = 0
	z = nd
	B = ne
	C = dM
	D = nf
	E = ng
	F = nh
	G = dM
	H = dM
	I = dM
	goto b
D:
	nd = fh
	ne = fi
	nf = fj
	ng = 0
	nh = fk
	goto al
E:
	a7 = ff
	a8 = fg
	a9 = 0
	goto k
ai:
	nd = m9
	ne = na
	nf = 0
	ng = nb
	nh = nc
	goto al
cz:
	gK = 8
	o6 = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[292])))
	bU = Fn10571(m, bc, gL)
	a = m.M
	if bU == 0 {
		ff = bc
		fg = gK
		goto E
	}
	gM = 0
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[268])))
	o9 = m.Env.PyDict_SetItem(m, o8, gL, bU)
	a = m.M
	if o9 < gM {
		m9 = bc
		na = gK
		nb = gM
		nc = bU
		goto ai
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gN {
		goto am
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gO
	if gO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
am:
	gP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gP {
		goto an
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gQ
	if gQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
an:
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[287])))
	aQ = Fn10572(m, pb)
	a = m.M
	if aQ == 0 {
		goto ao
	}
	pc = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[294])))
	pd = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(pd)+72))
	if gS == 0 {
		goto cA
	}
	pe = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, aQ, gR)
	a = m.M
	bV = pe
cB:
	if bV != 0 {
		goto cC
	}
	bw = 10
	bx = aQ
	by = 0
l:
	cM = 0
	bz = bw
	bA = cM
	bB = cM
	bC = cM
	bD = cM
	bE = bx
	bF = by
	bG = cM
	goto r
ao:
	c = 1
	d = 10
	goto a
cA:
	pf = m.Env.PyObject_GetAttr(m, aQ, gR)
	a = m.M
	bV = pf
	goto cB
F:
	dL = 0
	dN = fc
	dO = dL
	dP = dL
	dQ = dL
	dR = fd
	dS = dL
	dT = fe
	goto cy
ap:
	fb = 0
	fm = m5
	fn = m6
	fo = fb
	fp = m7
	fq = fb
	fr = m8
	fs = fb
	goto ac
e:
	m4 = 0
	z = al
	B = am
	C = an
	D = ao
	E = ap
	F = aq
	G = m4
	H = ar
	I = m4
	goto b
aq:
	al = g
	am = m1
	an = 0
	ao = m2
	ap = m3
	aq = f
	ar = k
	goto e
ar:
	fa = 0
	al = g
	am = m0
	an = fa
	ao = fa
	ap = fa
	aq = f
	ar = k
	goto e
G:
	mZ = 0
	al = e5
	am = e6
	an = mZ
	ao = mZ
	ap = e7
	aq = e8
	ar = e9
	goto e
s:
	mY = 0
	z = g
	B = co
	C = mY
	D = dJ
	E = dK
	F = f
	G = mY
	H = k
	I = bf
	goto b
m:
	c2 = 0
	z = cY
	B = cZ
	C = c2
	D = c0
	E = c2
	F = c2
	G = c2
	H = c1
	I = c2
	goto b
H:
	mX = 0
	z = eY
	B = eZ
	C = e0
	D = e1
	E = e2
	F = mX
	G = e3
	H = e4
	I = mX
	goto b
n:
	mW = 0
	eY = cT
	eZ = cU
	e0 = mW
	e1 = cV
	e2 = mW
	e3 = cW
	e4 = cX
	goto H
c:
	mV = 0
	as = aa
	at = ab
	au = mV
	av = ac
	aw = ad
	ax = ae
	ay = af
	az = mV
	aA = ag
	goto j
o:
	aa = cN
	ab = 0
	ac = cO
	ad = cP
	ae = cQ
	af = cR
	ag = cS
	goto c
g:
	eX = 0
	aa = aF
	ab = eX
	ac = eX
	ad = aG
	ae = aH
	af = aI
	ag = eX
	goto c
t:
	mU = 0
	z = dC
	B = dD
	C = mU
	D = dE
	E = dF
	F = dG
	G = dH
	H = dI
	I = mU
	goto b
I:
	dC = eR
	dD = eS
	dE = eT
	dF = 0
	dG = eU
	dH = eV
	dI = eW
	goto t
cC:
	gT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gT {
		goto as
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gU
	if gU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ph
	bW = Fn10573(m, bV, b+52, -2147483647)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gV {
		goto at
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gW
	if gW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
at:
	if bW == 0 {
		goto ao
	}
	ef = 0
	gX = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[268])))
	pj = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[295])))
	pk = m.Env.PyDict_SetItem(m, pi, pj, bW)
	a = m.M
	if !(ef <= pk) {
		a7 = bW
		a8 = 10
		a9 = ef
		goto k
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gY {
		goto au
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gZ
	if gZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
au:
	pl = m.G20
	pm = m.G30
	bX = Fn10574(m, pm, pl)
	a = m.M
	if bX == 0 {
		c = 1
		d = 12
		goto a
	}
	pn = m.G20
	bY = m.Env.PyNumber_Or(m, bX, pn)
	a = m.M
	if bY == 0 {
		a7 = bX
		a8 = 12
		a9 = ef
		goto k
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g0 {
		goto av
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = g1
	if g1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
av:
	eg = 0
	g2 = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[268])))
	pp = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[296])))
	pq = m.Env.PyDict_SetItem(m, po, pp, bY)
	a = m.M
	if !(eg <= pq) {
		fc = 12
		fd = bY
		fe = eg
		goto F
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < g3 {
		goto aw
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = g4
	if g4 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aw:
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[286])))
	aR = Fn10572(m, ps)
	a = m.M
	if aR == 0 {
		c = 1
		d = 15
		goto a
	}
	pt = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[297])))
	pu = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(pu)+72))
	if g6 == 0 {
		goto cD
	}
	pv = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, aR, g5)
	a = m.M
	ah = pv
cE:
	if ah != 0 {
		goto cF
	}
	fc = 15
	fd = aR
	fe = eg
	goto F
cD:
	pw = m.Env.PyObject_GetAttr(m, aR, g5)
	a = m.M
	ah = pw
	goto cE
cF:
	g7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g7 {
		goto ax
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g8
	if g8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ax:
	bZ = 0
	ck = 15
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[287])))
	aS = Fn10572(m, py)
	a = m.M
	if aS == bZ {
		a7 = ah
		a8 = ck
		a9 = bZ
		goto k
	}
	pz = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[298])))
	pA = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(pA)+72))
	if ha == 0 {
		goto cG
	}
	pB = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, aS, g9)
	a = m.M
	aT = pB
cH:
	if aT == 0 {
		m5 = ah
		m6 = ck
		m7 = bZ
		m8 = aS
		goto ap
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hb {
		goto ay
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hc
	if hc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ay:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[295])))
	b0 = Fn10572(m, pE)
	a = m.M
	if b0 == 0 {
		fh = ah
		fi = ck
		fj = bZ
		fk = aT
		goto D
	}
	b1 = Fn10574(m, aT, b0)
	a = m.M
	if b1 != 0 {
		goto cI
	}
	lx = ah
	ly = ck
	lz = bZ
	lA = 0
	lB = aT
	lC = b0
cJ:
	eD = 0
	z = lx
	B = ly
	C = eD
	D = lz
	E = lA
	F = lB
	G = lC
	H = eD
	I = eD
	goto b
cG:
	pC = m.Env.PyObject_GetAttr(m, aS, g9)
	a = m.M
	aT = pC
	goto cH
J:
	dB = 0
	bz = eN
	bA = dB
	bB = dB
	bC = dB
	bD = eO
	bE = eP
	bF = eQ
	bG = dB
	goto r
az:
	cT = mR
	cU = 63
	cV = 0
	cW = mS
	cX = mT
	goto n
aA:
	aF = 63
	aG = mP
	aH = 0
	aI = mQ
	goto g
aB:
	dC = v
	dD = 63
	dE = 0
	dF = mN
	dG = mO
	dH = n
	dI = p
	goto t
aC:
	cT = v
	cU = mM
	cV = 0
	cW = n
	cX = p
	goto n
d:
	dC = U
	dD = V
	dE = 0
	dF = W
	dG = X
	dH = Y
	dI = Z
	goto t
K:
	eY = v
	eZ = et
	e0 = eM
	e1 = 0
	e2 = aM
	e3 = n
	e4 = p
	goto H
aD:
	eL = 0
	z = J
	B = dw
	C = kt
	D = eL
	E = eL
	F = x
	G = r
	H = q
	I = eL
	goto b
aE:
	mL = 0
	as = 108
	at = mG
	au = mL
	av = mH
	aw = h
	ax = mI
	ay = mJ
	az = mL
	aA = mK
	goto j
L:
	mG = 0
	mH = e
	mI = j
	mJ = eJ
	mK = eK
	goto aE
u:
	mF = 0
	aa = dz
	ab = mF
	ac = e
	ad = h
	ae = j
	af = dA
	ag = mF
	goto c
p:
	mE = 0
	as = bp
	at = mE
	au = P
	av = e
	aw = h
	ax = j
	ay = cL
	az = mE
	aA = aD
	goto j
M:
	dz = eI
	dA = 0
	goto u
aF:
	aa = mB
	ab = mC
	ac = e
	ad = h
	ae = j
	af = mD
	ag = 0
	goto c
cK:
	lD = 0
	lE = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[299])))
	tQ = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[295])))
	tR = m.Env.PyDict_SetItem(m, Q, tP, tQ)
	a = m.M
	if tR < lD {
		cK = lD
		goto q
	}
	lF = 0
	lG = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[300])))
	tT = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[301])))
	tU = m.Env.PyDict_SetItem(m, Q, tS, tT)
	a = m.M
	if tU < lF {
		cK = lF
		goto q
	}
	lH = 0
	lI = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[302])))
	tW = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[303])))
	tX = m.Env.PyDict_SetItem(m, Q, tV, tW)
	a = m.M
	if tX < lH {
		cK = lH
		goto q
	}
	eE = 0
	lJ = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[304])))
	tZ = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[305])))
	t0 = m.Env.PyDict_SetItem(m, Q, tY, tZ)
	a = m.M
	if t0 < eE {
		cK = eE
		goto q
	}
	cF = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[306])))
	t2 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[307])))
	t3 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[268])))
	t4 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[308])))
	T = Fn10578(m, cF+793632, t1, t2, t3, t4)
	a = m.M
	if T == 0 {
		cK = eE
		goto q
	}
	t5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	eF = 0
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[309])))
	lK = m.Env.PyObject_CallObject(m, t7, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = lK
	if lK != 0 {
		goto cL
	}
	z = aE
	B = eC
	C = Q
	D = T
	E = e
	F = h
	G = j
	H = 0
	I = eF
	goto b
cI:
	hd = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hd {
		goto aG
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = he
	if he != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aG:
	hf = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hf {
		goto aH
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hg
	if hg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	s = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if s == 0 {
		cY = ah
		cZ = ck
		c0 = bZ
		c1 = b1
		goto m
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hh {
		goto aI
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hi
	if hi != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aI:
	hj = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hj {
		goto aJ
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hk
	if hk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aJ:
	hl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hl {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hl + 1
cM:
	g = Fn10575(m, s)
	a = m.M
	if g == 0 {
		cl = 0
		bz = 15
		bA = cl
		bB = cl
		bC = cl
		bD = s
		bE = s
		bF = cl
		bG = cl
		goto r
	}
	hm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hm {
		goto aK
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hn
	if hn != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	ho = 0
	k = Fn10576(m, g)
	a = m.M
	if k == 0 {
		m5 = g
		m6 = 15
		m7 = ho
		m8 = s
		goto ap
	}
	eh = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[310])))
	pF = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[307])))
	pG = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[311])))
	f = Fn10577(m, k, g, hp, hp, pF, pG)
	a = m.M
	if f == 0 {
		cT = g
		cU = 15
		cV = ho
		cW = s
		cX = k
		goto n
	}
	if g == s {
		goto cN
	}
	hq = 0
	pH = m.G1
	pI = m.Env.PyDict_SetItemString(m, f, pH+76538, s)
	a = m.M
	if !(hq <= pI) {
		eR = g
		eS = 15
		eT = hq
		eU = f
		eV = s
		eW = k
		goto I
	}
cN:
	hr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hr {
		goto aL
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hs
	if hs != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aL:
	ei = 0
	aJ = 20
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[286])))
	aU = Fn10572(m, pK)
	a = m.M
	if aU == 0 {
		ht = 0
		al = g
		am = aJ
		an = ht
		ao = ei
		ap = ht
		aq = f
		ar = k
		goto e
	}
	pL = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[312])))
	pM = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(pM)+72))
	if hv == 0 {
		goto cO
	}
	pN = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, aU, hu)
	a = m.M
	ai = pN
cP:
	if ai != 0 {
		goto cQ
	}
	al = g
	am = aJ
	an = aU
	ao = ei
	ap = 0
	aq = f
	ar = k
	goto e
cO:
	pO = m.Env.PyObject_GetAttr(m, aU, hu)
	a = m.M
	ai = pO
	goto cP
cQ:
	hw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hw {
		goto aM
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hx
	if hx != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aM:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		m1 = aJ
		m2 = ei
		m3 = ai
		goto aq
	}
	hy = 0
	hz = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[299])))
	pQ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[295])))
	pR = m.Env.PyDict_SetItem(m, N, pP, pQ)
	a = m.M
	if pR < hy {
		al = g
		am = aJ
		an = N
		ao = hy
		ap = ai
		aq = f
		ar = k
		goto e
	}
	hA = 0
	hB = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[313])))
	pT = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[314])))
	pU = m.Env.PyDict_SetItem(m, N, pS, pT)
	a = m.M
	if pU < hA {
		al = g
		am = aJ
		an = N
		ao = hA
		ap = ai
		aq = f
		ar = k
		goto e
	}
	ej = 0
	hC = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[304])))
	pW = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[315])))
	pX = m.Env.PyDict_SetItem(m, N, pV, pW)
	a = m.M
	if pX < ej {
		al = g
		am = aJ
		an = N
		ao = ej
		ap = ai
		aq = f
		ar = k
		goto e
	}
	cm = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[316])))
	pZ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[307])))
	p0 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[268])))
	p1 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[317])))
	bd = Fn10578(m, cm+793520, pY, pZ, p0, p1)
	a = m.M
	if bd == 0 {
		al = g
		am = aJ
		an = N
		ao = ej
		ap = ai
		aq = f
		ar = k
		goto e
	}
	p2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = N
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cn + 1
	if cn == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cn
	if cn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd
	be = Fn10573(m, ai, b+52, -2147483647)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hD {
		goto aN
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hE
	if hE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aN:
	hF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hF {
		goto aO
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hG
	if hG != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	if be == 0 {
		m0 = aJ
		goto ar
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p4 = m.G9
	p5 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[318])))
	if p3 != p4 {
		goto cR
	}
	p6 = m.Env.PyDict_SetItem(m, f, hH, be)
	a = m.M
	hI = p6
cS:
	hJ = 0
	if hI < hJ {
		U = g
		V = aJ
		W = hJ
		X = f
		Y = be
		Z = k
		goto d
	}
	hK = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hK {
		goto aP
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hL
	if hL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aP:
	dr = 0
	co = 34
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[286])))
	aV = Fn10572(m, p9)
	a = m.M
	if aV == dr {
		e5 = g
		e6 = co
		e7 = dr
		e8 = f
		e9 = k
		goto G
	}
	qa = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[312])))
	qb = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(qb)+72))
	if hN == 0 {
		goto cT
	}
	qc = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, aV, hM)
	a = m.M
	bf = qc
cU:
	if bf == 0 {
		m1 = co
		m2 = aV
		m3 = dr
		goto aq
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hO {
		goto aQ
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hP
	if hP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aQ:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj != 0 {
		goto cV
	}
	dJ = 0
	dK = dr
	goto s
cR:
	p7 = m.Env.PyObject_SetItem(m, f, hH, be)
	a = m.M
	hI = p7
	goto cS
cT:
	qd = m.Env.PyObject_GetAttr(m, aV, hM)
	a = m.M
	bf = qd
	goto cU
cV:
	hQ = 0
	hR = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[299])))
	qf = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[295])))
	qg = m.Env.PyDict_SetItem(m, aj, qe, qf)
	a = m.M
	if qg < hQ {
		dJ = aj
		dK = hQ
		goto s
	}
	ek = 0
	hS = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[304])))
	qi = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[319])))
	qj = m.Env.PyDict_SetItem(m, aj, qh, qi)
	a = m.M
	if qj < ek {
		dJ = aj
		dK = ek
		goto s
	}
	cp = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[320])))
	ql = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[307])))
	qm = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[268])))
	qn = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[321])))
	bg = Fn10578(m, cp+793536, qk, ql, qm, qn)
	a = m.M
	if bg == 0 {
		dJ = aj
		dK = ek
		goto s
	}
	qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = aj
	cq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cq {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq + 1
	if cq == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq
	if cq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	bh = Fn10573(m, bf, b+52, -2147483647)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hT {
		goto aR
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hU
	if hU != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aR:
	hV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hV {
		goto aS
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hW
	if hW != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aS:
	if bh == 0 {
		m0 = co
		goto ar
	}
	qp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qq = m.G9
	qr = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[322])))
	if qp != qq {
		goto cW
	}
	qs = m.Env.PyDict_SetItem(m, f, hX, bh)
	a = m.M
	hY = qs
cX:
	hZ = 0
	if hY < hZ {
		U = g
		V = co
		W = hZ
		X = f
		Y = bh
		Z = k
		goto d
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < h0 {
		goto aT
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = h1
	if h1 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aT:
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[310])))
	bi = Fn10579(m, k, qv, g, f)
	a = m.M
	if bi != 0 {
		goto cY
	}
	el = 0
	al = g
	am = 15
	an = el
	ao = el
	ap = el
	aq = f
	ar = k
	goto e
cW:
	qt = m.Env.PyObject_SetItem(m, f, hX, bh)
	a = m.M
	hY = qt
	goto cX
cY:
	qw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	h2 = 0
	h3 = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[268])))
	qy = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[310])))
	qz = m.Env.PyDict_SetItem(m, qx, qy, bi)
	a = m.M
	if !(h2 <= qz) {
		dC = g
		dD = 15
		dE = 0
		dF = h2
		dG = f
		dH = bi
		dI = k
		goto t
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < h4 {
		goto aU
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = h5
	if h5 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aU:
	h6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h6 {
		goto aV
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h7
	if h7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aV:
	h8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h8 {
		goto aW
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h9
	if h9 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aW:
	ia = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ia {
		goto aX
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ib
	if ib != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aX:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[286])))
	aW = Fn10572(m, qB)
	a = m.M
	if aW == 0 {
		c = 1
		d = 46
		goto a
	}
	qC = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[297])))
	qD = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	id = *(*int32)(unsafe.Add(a, uint32(qD)+72))
	if id == 0 {
		goto cZ
	}
	qE = m.T0[id].(func(*base.Module, int32, int32) int32)(m, aW, ic)
	a = m.M
	ak = qE
c0:
	if ak != 0 {
		goto c1
	}
	a7 = aW
	a8 = 46
	a9 = 0
	goto k
cZ:
	qF = m.Env.PyObject_GetAttr(m, aW, ic)
	a = m.M
	ak = qF
	goto c0
c1:
	ie = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ie {
		goto aY
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ig
	if ig != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aY:
	qG = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[287])))
	aX = Fn10572(m, qH)
	a = m.M
	if aX == 0 {
		bw = 46
		bx = ak
		by = 0
		goto l
	}
	qI = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[298])))
	qJ = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(qJ)+72))
	if ii == 0 {
		goto c2
	}
	qK = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, aX, ih)
	a = m.M
	aY = qK
c3:
	if aY != 0 {
		goto c4
	}
	cY = aX
	cZ = 46
	c0 = 0
	c1 = ak
	goto m
c2:
	qL = m.Env.PyObject_GetAttr(m, aX, ih)
	a = m.M
	aY = qL
	goto c3
c4:
	ij = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ij {
		goto aZ
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ik
	if ik != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aZ:
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[295])))
	b2 = Fn10572(m, qN)
	a = m.M
	if b2 == 0 {
		aF = 46
		aG = aY
		aH = 0
		aI = ak
		goto g
	}
	b3 = Fn10574(m, aY, b2)
	a = m.M
	if b3 == 0 {
		em = 0
		al = b2
		am = 46
		an = em
		ao = em
		ap = em
		aq = aY
		ar = ak
		goto e
	}
	il = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < il {
		goto a0
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = im
	if im != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a0:
	in = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < in {
		goto a1
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = io
	if io != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	t = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if t == 0 {
		eN = 46
		eO = b3
		eP = ak
		eQ = 0
		goto J
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ip {
		goto a2
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iq
	if iq != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a2:
	ir = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ir {
		goto a3
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = is
	if is != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
a3:
	it = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < it {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = it + 1
c5:
	ds = 46
	i = Fn10575(m, t)
	a = m.M
	if i == 0 {
		dt = 0
		fm = t
		fn = ds
		fo = dt
		fp = dt
		fq = dt
		fr = t
		fs = dt
		goto ac
	}
	iu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iu {
		goto a4
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iv
	if iv != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a4:
	en = 0
	o = Fn10576(m, i)
	a = m.M
	if o == en {
		cY = t
		cZ = ds
		c0 = en
		c1 = i
		goto m
	}
	eo = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[323])))
	qO = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[307])))
	qP = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[324])))
	l = Fn10577(m, o, i, iw, iw, qO, qP)
	a = m.M
	if l == 0 {
		cT = t
		cU = ds
		cV = en
		cW = o
		cX = i
		goto n
	}
	if i == t {
		goto c6
	}
	ix = 0
	qQ = m.G1
	qR = m.Env.PyDict_SetItemString(m, l, qQ+76538, t)
	a = m.M
	if qR < ix {
		U = t
		V = ds
		W = ix
		X = l
		Y = o
		Z = i
		goto d
	}
c6:
	iy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iy {
		goto a5
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iz
	if iz != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a5:
	aK = 51
	ep = 0
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[286])))
	aZ = Fn10572(m, qT)
	a = m.M
	if aZ == 0 {
		iA = 0
		aa = aK
		ab = iA
		ac = iA
		ad = l
		ae = o
		af = i
		ag = ep
		goto c
	}
	qU = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[312])))
	qV = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(qV)+72))
	if iC == 0 {
		goto c7
	}
	qW = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, aZ, iB)
	a = m.M
	R = qW
c8:
	if R != 0 {
		goto c9
	}
	aa = aK
	ab = aZ
	ac = 0
	ad = l
	ae = o
	af = i
	ag = ep
	goto c
c7:
	qX = m.Env.PyObject_GetAttr(m, aZ, iB)
	a = m.M
	R = qX
	goto c8
c9:
	iD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iD {
		goto a6
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iE
	if iE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a6:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		cN = aK
		cO = R
		cP = l
		cQ = o
		cR = i
		cS = ep
		goto o
	}
	iF = 0
	iG = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[299])))
	qZ = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[295])))
	q0 = m.Env.PyDict_SetItem(m, A, qY, qZ)
	a = m.M
	if q0 < iF {
		aa = aK
		ab = A
		ac = R
		ad = l
		ae = o
		af = i
		ag = iF
		goto c
	}
	iH = 0
	iI = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[313])))
	q2 = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[314])))
	q3 = m.Env.PyDict_SetItem(m, A, q1, q2)
	a = m.M
	if q3 < iH {
		aa = aK
		ab = A
		ac = R
		ad = l
		ae = o
		af = i
		ag = iH
		goto c
	}
	iJ = 0
	iK = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[325])))
	q5 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[314])))
	q6 = m.Env.PyDict_SetItem(m, A, q4, q5)
	a = m.M
	if q6 < iJ {
		aa = aK
		ab = A
		ac = R
		ad = l
		ae = o
		af = i
		ag = iJ
		goto c
	}
	eq = 0
	iL = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[304])))
	q8 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[305])))
	q9 = m.Env.PyDict_SetItem(m, A, q7, q8)
	a = m.M
	if q9 < eq {
		aa = aK
		ab = A
		ac = R
		ad = l
		ae = o
		af = i
		ag = eq
		goto c
	}
	cr = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[326])))
	rb = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[307])))
	rc = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[268])))
	rd = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[327])))
	bj = Fn10578(m, cr+793552, ra, rb, rc, rd)
	a = m.M
	if bj == 0 {
		aa = aK
		ab = A
		ac = R
		ad = l
		ae = o
		af = i
		ag = eq
		goto c
	}
	re = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+76)) = A
	cs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cs {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cs + 1
	if cs == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	bk = Fn10573(m, R, b+52, -2147483647)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iM {
		goto a7
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iN
	if iN != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a7:
	iO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iO {
		goto a8
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iP
	if iP != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a8:
	if bk == 0 {
		aF = aK
		aG = l
		aH = o
		aI = i
		goto g
	}
	rf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	rg = m.G9
	rh = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[328])))
	if rf != rg {
		goto da
	}
	ri = m.Env.PyDict_SetItem(m, l, iQ, bk)
	a = m.M
	iR = ri
db:
	iS = 0
	if iS <= iR {
		goto dc
	}
	eR = bk
	eS = 51
	eT = iS
	eU = l
	eV = o
	eW = i
	goto I
da:
	rj = m.Env.PyObject_SetItem(m, l, iQ, bk)
	a = m.M
	iR = rj
	goto db
dc:
	iT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iT {
		goto a9
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iU
	if iU != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a9:
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[323])))
	bl = Fn10579(m, o, rl, i, l)
	a = m.M
	if bl == 0 {
		aF = 46
		aG = l
		aH = o
		aI = i
		goto g
	}
	rm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	iV = 0
	iW = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[268])))
	ro = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[323])))
	rp = m.Env.PyDict_SetItem(m, rn, ro, bl)
	a = m.M
	if !(iV <= rp) {
		eR = bl
		eS = 46
		eT = iV
		eU = l
		eV = o
		eW = i
		goto I
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iX {
		goto ba
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iY
	if iY != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ba:
	iZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iZ {
		goto bb
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i0
	if i0 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bb:
	i1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i1 {
		goto bc
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i2
	if i2 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bc:
	i3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i3 {
		goto bd
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = i4
	if i4 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bd:
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[310])))
	aB = Fn10572(m, rr)
	a = m.M
	if aB == 0 {
		c = 1
		d = 63
		goto a
	}
	er = 0
	i5 = 63
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[289])))
	a0 = Fn10572(m, rt)
	a = m.M
	if a0 == er {
		bw = i5
		bx = aB
		by = er
		goto l
	}
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[296])))
	b4 = Fn10572(m, rv)
	a = m.M
	if b4 == 0 {
		eN = i5
		eO = a0
		eP = aB
		eQ = er
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	rw = m.G20
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rw
	b5 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if b5 == 0 {
		aF = 63
		aG = b4
		aH = a0
		aI = aB
		goto g
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i6 {
		goto be
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = i7
	if i7 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
be:
	b6 = Fn10574(m, a0, b5)
	a = m.M
	if b6 == 0 {
		mR = b5
		mS = a0
		mT = aB
		goto az
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i8 {
		goto bf
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = i9
	if i9 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bf:
	ja = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ja {
		goto bg
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jb
	if jb != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bg:
	b7 = Fn10574(m, aB, b6)
	a = m.M
	if b7 == 0 {
		mP = b6
		mQ = aB
		goto aA
	}
	jc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jc {
		goto bh
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jd
	if jd != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bh:
	je = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < je {
		goto bi
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jf
	if jf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b7
	jg = 0
	jh = 63
	u = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if u == 0 {
		ni = b7
		nj = jh
		nk = 0
		nl = jg
		goto cx
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ji {
		goto bj
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jj
	if jj != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bj:
	jk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jk {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = jk + 1
dd:
	p = Fn10575(m, u)
	a = m.M
	if p == 0 {
		ct = 0
		z = u
		B = jh
		C = ct
		D = ct
		E = jg
		F = u
		G = ct
		H = ct
		I = ct
		goto b
	}
	jl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jl {
		goto bk
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jm
	if jm != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bk:
	v = Fn10576(m, p)
	a = m.M
	if v == 0 {
		mP = u
		mQ = p
		goto aA
	}
	jn = 0
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[329])))
	rx = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[307])))
	n = Fn10577(m, v, p, jp, jp, rx, jn)
	a = m.M
	if n == 0 {
		e5 = v
		e6 = 63
		e7 = jn
		e8 = u
		e9 = p
		goto G
	}
	if p == u {
		goto de
	}
	jq = 0
	ry = m.G1
	rz = m.Env.PyDict_SetItemString(m, n, ry+76538, u)
	a = m.M
	if rz < jq {
		mN = jq
		mO = u
		goto aB
	}
de:
	jr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jr {
		goto bl
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = js
	if js != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bl:
	b8 = 64
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		mM = b8
		goto aC
	}
	jt = 0
	ju = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[299])))
	rB = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[330])))
	rC = m.Env.PyDict_SetItem(m, O, rA, rB)
	a = m.M
	if rC < jt {
		U = v
		V = b8
		W = jt
		X = O
		Y = n
		Z = p
		goto d
	}
	jv = 0
	jw = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[313])))
	rE = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[314])))
	rF = m.Env.PyDict_SetItem(m, O, rD, rE)
	a = m.M
	if rF < jv {
		U = v
		V = b8
		W = jv
		X = O
		Y = n
		Z = p
		goto d
	}
	es = 0
	jx = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[304])))
	rH = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[315])))
	rI = m.Env.PyDict_SetItem(m, O, rG, rH)
	a = m.M
	if rI < es {
		U = v
		V = b8
		W = es
		X = O
		Y = n
		Z = p
		goto d
	}
	cu = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[331])))
	rK = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[307])))
	rL = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[268])))
	rM = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[332])))
	aL = Fn10578(m, cu+793568, rJ, rK, rL, rM)
	a = m.M
	if aL == 0 {
		U = v
		V = b8
		W = es
		X = O
		Y = n
		Z = p
		goto d
	}
	rN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = O
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cv {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cv + 1
	if cv == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cv
	if cv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	rO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	rP = m.G9
	rQ = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[318])))
	if rO != rP {
		goto df
	}
	rR = m.Env.PyDict_SetItem(m, n, jy, aL)
	a = m.M
	jz = rR
dg:
	jA = 0
	if jA <= jz {
		goto dh
	}
	eY = v
	eZ = b8
	e0 = jA
	e1 = 0
	e2 = aL
	e3 = n
	e4 = p
	goto H
df:
	rS = m.Env.PyObject_SetItem(m, n, jy, aL)
	a = m.M
	jz = rS
	goto dg
dh:
	jB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jB {
		goto bm
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jC
	if jC != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bm:
	et = 80
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		mM = et
		goto aC
	}
	jD = 0
	jE = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[299])))
	rU = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[330])))
	rV = m.Env.PyDict_SetItem(m, aM, rT, rU)
	a = m.M
	if rV < jD {
		eM = jD
		goto K
	}
	eu = 0
	jF = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[304])))
	rX = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[319])))
	rY = m.Env.PyDict_SetItem(m, aM, rW, rX)
	a = m.M
	if rY < eu {
		eM = eu
		goto K
	}
	cw = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[333])))
	r0 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[307])))
	r1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[268])))
	r2 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[334])))
	aN = Fn10578(m, cw+793584, rZ, r0, r1, r2)
	a = m.M
	if aN == 0 {
		eM = eu
		goto K
	}
	r3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+76)) = aM
	cx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cx {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cx + 1
	if cx == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cx
	if cx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
R:
	r4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	r5 = m.G9
	r6 = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[322])))
	if r4 != r5 {
		goto di
	}
	r7 = m.Env.PyDict_SetItem(m, n, jG, aN)
	a = m.M
	jH = r7
dj:
	jI = 0
	if jH < jI {
		U = v
		V = et
		W = jI
		X = aN
		Y = n
		Z = p
		goto d
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jJ {
		goto bn
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jK
	if jK != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bn:
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[329])))
	bm = Fn10579(m, v, sa, p, n)
	a = m.M
	if bm == 0 {
		mR = v
		mS = n
		mT = p
		goto az
	}
	sb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	jL = 0
	jM = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[268])))
	sd = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[329])))
	se = m.Env.PyDict_SetItem(m, sc, sd, bm)
	a = m.M
	if se < jL {
		mN = jL
		mO = bm
		goto aB
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jN {
		goto bo
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jO
	if jO != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bo:
	jP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jP {
		goto bp
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jQ
	if jQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bp:
	jR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jR {
		goto bq
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jS
	if jS != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bq:
	jT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jT {
		goto br
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jU
	if jU != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
br:
	jV = 85
	sf = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[329])))
	cy = Fn10572(m, sg)
	a = m.M
	if cy != 0 {
		goto dk
	}
	c = 1
	d = jV
	goto a
di:
	r8 = m.Env.PyObject_SetItem(m, n, jG, aN)
	a = m.M
	jH = r8
	goto dj
dk:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	b9 = Fn10573(m, cy, b+52, -2147483648)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jW {
		goto bs
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jX
	if jX != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bs:
	if b9 == 0 {
		c = 1
		d = jV
		goto a
	}
	du = 0
	jY = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[268])))
	si = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[335])))
	sj = m.Env.PyDict_SetItem(m, sh, si, b9)
	a = m.M
	if !(du <= sj) {
		bw = 85
		bx = b9
		by = du
		goto l
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jZ {
		goto bt
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = j0
	if j0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bt:
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[323])))
	aC = Fn10572(m, sl)
	a = m.M
	if aC == 0 {
		c = 1
		d = 88
		goto a
	}
	j1 = 88
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[291])))
	a1 = Fn10572(m, sn)
	a = m.M
	if a1 == 0 {
		bw = j1
		bx = aC
		by = du
		goto l
	}
	so = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[296])))
	ca = Fn10572(m, sp)
	a = m.M
	if ca == 0 {
		eN = j1
		eO = a1
		eP = aC
		eQ = du
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca
	sq = m.G20
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sq
	cb = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if cb == 0 {
		cT = ca
		cU = 88
		cV = 0
		cW = a1
		cX = aC
		goto n
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < j2 {
		goto bu
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = j3
	if j3 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bu:
	cc = Fn10574(m, a1, cb)
	a = m.M
	if cc == 0 {
		aF = 88
		aG = cb
		aH = a1
		aI = aC
		goto g
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < j4 {
		goto bv
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = j5
	if j5 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bv:
	j6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < j6 {
		goto bw
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = j7
	if j7 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bw:
	cd = Fn10574(m, aC, cc)
	a = m.M
	if cd == 0 {
		cY = cc
		cZ = 88
		c0 = 0
		c1 = aC
		goto m
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < j8 {
		goto bx
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = j9
	if j9 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bx:
	ka = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ka {
		goto by
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = kb
	if kb != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cd
	w = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if w == 0 {
		kc = 0
		aF = 88
		aG = cd
		aH = kc
		aI = kc
		goto g
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < kd {
		goto bz
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ke
	if ke != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bz:
	kf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kf {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = kf + 1
dl:
	dv = 88
	q = Fn10575(m, w)
	a = m.M
	if q == 0 {
		ce = 0
		z = w
		B = dv
		C = ce
		D = ce
		E = ce
		F = w
		G = ce
		H = ce
		I = ce
		goto b
	}
	kg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kg {
		goto bA
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kh
	if kh != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bA:
	x = Fn10576(m, q)
	a = m.M
	if x == 0 {
		cY = w
		cZ = dv
		c0 = 0
		c1 = q
		goto m
	}
	ev = 0
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[336])))
	sr = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[307])))
	r = Fn10577(m, x, q, kj, kj, sr, ev)
	a = m.M
	if r == ev {
		e5 = w
		e6 = dv
		e7 = ev
		e8 = x
		e9 = q
		goto G
	}
	if q == w {
		goto dm
	}
	kk = 0
	ss = m.G1
	st = m.Env.PyDict_SetItemString(m, r, ss+76538, w)
	a = m.M
	if st < kk {
		U = w
		V = dv
		W = kk
		X = x
		Y = r
		Z = q
		goto d
	}
dm:
	kl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kl {
		goto bB
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = km
	if km != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bB:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		aF = 89
		aG = x
		aH = r
		aI = q
		goto g
	}
	kn = 0
	dw = 89
	ko = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[299])))
	sv = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[337])))
	sw = m.Env.PyDict_SetItem(m, J, su, sv)
	a = m.M
	if sw < kn {
		U = J
		V = dw
		W = kn
		X = x
		Y = r
		Z = q
		goto d
	}
	kp = 0
	kq = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[313])))
	sy = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[314])))
	sz = m.Env.PyDict_SetItem(m, J, sx, sy)
	a = m.M
	if sz < kp {
		U = J
		V = dw
		W = kp
		X = x
		Y = r
		Z = q
		goto d
	}
	kr = 0
	ks = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[325])))
	sB = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[296])))
	sC = m.Env.PyDict_SetItem(m, J, sA, sB)
	a = m.M
	if sC < kr {
		U = J
		V = dw
		W = kr
		X = x
		Y = r
		Z = q
		goto d
	}
	kt = 0
	ku = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[304])))
	sE = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[305])))
	sF = m.Env.PyDict_SetItem(m, J, sD, sE)
	a = m.M
	if sF < kt {
		goto aD
	}
	cz = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[338])))
	sH = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[307])))
	sI = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[268])))
	sJ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[339])))
	aO = Fn10578(m, cz+793600, sG, sH, sI, sJ)
	a = m.M
	if aO == 0 {
		goto aD
	}
	sK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = J
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cA + 1
	if cA == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cA
	if cA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	sL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	sM = m.G9
	sN = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[328])))
	if sL != sM {
		goto dn
	}
	sO = m.Env.PyDict_SetItem(m, r, kv, aO)
	a = m.M
	kw = sO
do:
	kx = 0
	if kx <= kw {
		goto dp
	}
	aa = 89
	ab = 0
	ac = aO
	ad = x
	ae = r
	af = q
	ag = kx
	goto c
dn:
	sP = m.Env.PyObject_SetItem(m, r, kv, aO)
	a = m.M
	kw = sP
	goto do
dp:
	ky = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ky {
		goto bC
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = kz
	if kz != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bC:
	kA = 88
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[336])))
	bn = Fn10579(m, x, sR, q, r)
	a = m.M
	if bn == 0 {
		aF = kA
		aG = x
		aH = r
		aI = q
		goto g
	}
	sS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	kB = 0
	kC = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[268])))
	sU = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[336])))
	sV = m.Env.PyDict_SetItem(m, sT, sU, bn)
	a = m.M
	if sV < kB {
		cN = kA
		cO = bn
		cP = x
		cQ = r
		cR = q
		cS = kB
		goto o
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kD {
		goto bD
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = kE
	if kE != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bD:
	kF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kF {
		goto bE
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kG
	if kG != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bE:
	kH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kH {
		goto bF
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kI
	if kI != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bF:
	kJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kJ {
		goto bG
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kK
	if kK != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bG:
	kL = 105
	sW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[336])))
	cB = Fn10572(m, sX)
	a = m.M
	if cB == 0 {
		c = 1
		d = kL
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	cf = Fn10573(m, cB, b+52, -2147483648)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kM {
		goto bH
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kN
	if kN != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bH:
	if cf == 0 {
		c = 1
		d = kL
		goto a
	}
	ew = 0
	kO = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[268])))
	sZ = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[340])))
	s0 = m.Env.PyDict_SetItem(m, sY, sZ, cf)
	a = m.M
	if !(ew <= s0) {
		bw = 105
		bx = cf
		by = ew
		goto l
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < kP {
		goto bI
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = kQ
	if kQ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bI:
	s1 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[286])))
	a2 = Fn10572(m, s2)
	a = m.M
	if a2 == 0 {
		c = 1
		d = 108
		goto a
	}
	s3 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[297])))
	s4 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(s4)+72))
	if kS == 0 {
		goto dq
	}
	s5 = m.T0[kS].(func(*base.Module, int32, int32) int32)(m, a2, kR)
	a = m.M
	bo = s5
dr:
	if bo != 0 {
		goto ds
	}
	bw = 108
	bx = a2
	by = ew
	goto l
dq:
	s6 = m.Env.PyObject_GetAttr(m, a2, kR)
	a = m.M
	bo = s6
	goto dr
ds:
	kT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kT {
		goto bJ
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kU
	if kU != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if y == 0 {
		fc = 108
		fd = bo
		fe = 0
		goto F
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kV {
		goto bK
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kW
	if kW != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bK:
	kX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kX {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kX + 1
dt:
	h = Fn10575(m, y)
	a = m.M
	if h == 0 {
		cC = 0
		bz = 108
		bA = cC
		bB = cC
		bC = cC
		bD = y
		bE = y
		bF = cC
		bG = cC
		goto r
	}
	kY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kY {
		goto bL
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kZ
	if kZ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bL:
	j = Fn10576(m, h)
	a = m.M
	if j != 0 {
		goto du
	}
	k1 = 0
dv:
	k2 = 0
	mG = k2
	mH = k2
	mI = k1
	mJ = y
	mK = 0
	goto aE
dw:
	if h == y {
		goto dx
	}
	k3 = 0
	s9 = m.G1
	ta = m.Env.PyDict_SetItemString(m, e, s9+76538, y)
	a = m.M
	if ta < k3 {
		eJ = y
		eK = k3
		goto L
	}
dx:
	k4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < k4 {
		goto bM
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = k5
	if k5 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bM:
	bp = 117
	dx = 0
	tb = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[286])))
	a3 = Fn10572(m, tc)
	a = m.M
	if a3 == dx {
		dz = bp
		dA = dx
		goto u
	}
	td = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[312])))
	te = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(te)+72))
	if k7 == 0 {
		goto dy
	}
	tf = m.T0[k7].(func(*base.Module, int32, int32) int32)(m, a3, k6)
	a = m.M
	aD = tf
dz:
	if aD != 0 {
		goto dA
	}
	ey = 0
	as = bp
	at = ey
	au = a3
	av = e
	aw = h
	ax = j
	ay = dx
	az = ey
	aA = ey
	goto j
du:
	ex = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[341])))
	s7 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[307])))
	s8 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[342])))
	e = Fn10577(m, j, h, k0, k0, s7, s8)
	a = m.M
	if e != 0 {
		goto dw
	}
	k1 = j
	goto dv
dy:
	tg = m.Env.PyObject_GetAttr(m, a3, k6)
	a = m.M
	aD = tg
	goto dz
dA:
	k8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < k8 {
		goto bN
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = k9
	if k9 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bN:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		cN = bp
		cO = e
		cP = h
		cQ = j
		cR = dx
		cS = aD
		goto o
	}
	la = 0
	lb = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[299])))
	ti = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[295])))
	tj = m.Env.PyDict_SetItem(m, P, th, ti)
	a = m.M
	if tj < la {
		cL = la
		goto p
	}
	lc = 0
	ld = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[300])))
	tl = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[301])))
	tm = m.Env.PyDict_SetItem(m, P, tk, tl)
	a = m.M
	if tm < lc {
		cL = lc
		goto p
	}
	le = 0
	lf = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[343])))
	to = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[344])))
	tp = m.Env.PyDict_SetItem(m, P, tn, to)
	a = m.M
	if tp < le {
		cL = le
		goto p
	}
	ez = 0
	lg = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[304])))
	tr = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[292])))
	ts = m.Env.PyDict_SetItem(m, P, tq, tr)
	a = m.M
	if ts < ez {
		cL = ez
		goto p
	}
	cD = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[345])))
	tu = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[307])))
	tv = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[268])))
	tw = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[346])))
	S = Fn10578(m, cD+793616, tt, tu, tv, tw)
	a = m.M
	if S == 0 {
		cL = ez
		goto p
	}
	tx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	eA = 0
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[309])))
	lh = m.Env.PyObject_CallObject(m, tz, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = lh
	if lh == 0 {
		as = bp
		at = S
		au = P
		av = e
		aw = h
		ax = j
		ay = eA
		az = 0
		aA = aD
		goto j
	}
	tA = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[335])))
	li = Fn10572(m, tB)
	a = m.M
	if li == 0 {
		as = 122
		at = S
		au = P
		av = e
		aw = h
		ax = j
		ay = eA
		az = 0
		aA = aD
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = P
	tC = *(*int32)(unsafe.Add(a, uint32(S)+56))
	*(*int32)(unsafe.Add(a, uint32(tC)+8)) = li
	tD = m.G2
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = tD + 5820
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cE + 1
	if cE == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cE
	if cE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	bq = Fn10573(m, aD, b+52, -2147483647)
	a = m.M
	lj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < lj {
		goto bO
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = lk
	if lk != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bO:
	ll = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ll {
		goto bP
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lm
	if lm != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bP:
	if bq == 0 {
		eI = bp
		goto M
	}
	tE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tF = m.G9
	tG = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[347])))
	if tE != tF {
		goto dB
	}
	tH = m.Env.PyDict_SetItem(m, e, ln, bq)
	a = m.M
	lo = tH
dC:
	lp = 0
	if lo < lp {
		cN = bp
		cO = e
		cP = h
		cQ = j
		cR = bq
		cS = lp
		goto o
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lq {
		goto bQ
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lr
	if lr != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bQ:
	ls = 145
	eB = 0
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[286])))
	a4 = Fn10572(m, tK)
	a = m.M
	if a4 == eB {
		dz = ls
		dA = eB
		goto u
	}
	tL = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[312])))
	tM = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(tM)+72))
	if lu == 0 {
		goto dD
	}
	tN = m.T0[lu].(func(*base.Module, int32, int32) int32)(m, a4, lt)
	a = m.M
	aE = tN
dE:
	if aE == 0 {
		mB = ls
		mC = a4
		mD = eB
		goto aF
	}
	lv = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lv {
		goto bR
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lw
	if lw != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bR:
	eC = 145
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q != 0 {
		goto cK
	}
	lx = aE
	ly = eC
	lz = 0
	lA = e
	lB = h
	lC = j
	goto cJ
dB:
	tI = m.Env.PyObject_SetItem(m, e, ln, bq)
	a = m.M
	lo = tI
	goto dC
dD:
	tO = m.Env.PyObject_GetAttr(m, a4, lt)
	a = m.M
	aE = tO
	goto dE
q:
	mA = 0
	z = aE
	B = eC
	C = Q
	D = mA
	E = e
	F = h
	G = j
	H = mA
	I = cK
	goto b
cL:
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[340])))
	lL = Fn10572(m, t9)
	a = m.M
	if lL == 0 {
		z = aE
		B = 150
		C = Q
		D = T
		E = e
		F = h
		G = j
		H = 0
		I = eF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = Q
	ua = *(*int32)(unsafe.Add(a, uint32(T)+56))
	*(*int32)(unsafe.Add(a, uint32(ua)+8)) = lL
	ub = m.G2
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = ub + 5821
	cG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cG + 1
	if cG == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cG
	if cG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	br = Fn10573(m, aE, b+52, -2147483647)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < lM {
		goto bS
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = lN
	if lN != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bS:
	lO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lO {
		goto bT
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lP
	if lP != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bT:
	lQ = 145
	if br == 0 {
		eI = lQ
		goto M
	}
	uc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ud = m.G9
	ue = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[348])))
	if uc != ud {
		goto dF
	}
	uf = m.Env.PyDict_SetItem(m, e, lR, br)
	a = m.M
	lS = uf
dG:
	lT = 0
	if lS < lT {
		cN = lQ
		cO = e
		cP = h
		cQ = j
		cR = br
		cS = lT
		goto o
	}
	lU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lU {
		goto bU
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = lV
	if lV != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bU:
	eG = 171
	dy = 0
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[286])))
	a5 = Fn10572(m, ui)
	a = m.M
	if a5 == dy {
		dz = eG
		dA = dy
		goto u
	}
	uj = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[312])))
	uk = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(uk)+72))
	if lX == 0 {
		goto dH
	}
	ul = m.T0[lX].(func(*base.Module, int32, int32) int32)(m, a5, lW)
	a = m.M
	bs = ul
dI:
	if bs == 0 {
		mB = eG
		mC = a5
		mD = dy
		goto aF
	}
	lY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lY {
		goto bV
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lZ
	if lZ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bV:
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 != 0 {
		goto dJ
	}
	l1 = 0
	mx = l1
	my = dy
	mz = l1
dK:
	as = 170
	at = mx
	au = 0
	av = e
	aw = h
	ax = j
	ay = my
	az = bs
	aA = mz
	goto j
dF:
	ug = m.Env.PyObject_SetItem(m, e, lR, br)
	a = m.M
	lS = ug
	goto dG
dH:
	um = m.Env.PyObject_GetAttr(m, a5, lW)
	a = m.M
	bs = um
	goto dI
dJ:
	l2 = 0
	l3 = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[304])))
	uo = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[349])))
	up = m.Env.PyDict_SetItem(m, a6, un, uo)
	a = m.M
	if up < l2 {
		goto bW
	}
	cH = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[350])))
	ur = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[307])))
	us = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[268])))
	ut = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[351])))
	bt = Fn10578(m, cH+793648, uq, ur, us, ut)
	a = m.M
	if bt == 0 {
		goto bW
	}
	uu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = a6
	cI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cI {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cI + 1
	if cI == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cI
	if cI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	cJ = Fn10573(m, bs, b+52, -2147483647)
	a = m.M
	l4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < l4 {
		goto bX
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = l5
	if l5 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bX:
	l6 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < l6 {
		goto bY
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = l7
	if l7 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bY:
	if cJ == 0 {
		eI = eG
		goto M
	}
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l8
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ
	bu = Fn10573(m, uw, b+52, -2147483647)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < l9 {
		goto bZ
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ma
	if ma != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bZ:
	if bu != 0 {
		goto dL
	}
	mv = l8
	mw = 0
dM:
	eH = 0
	as = 170
	at = eH
	au = eH
	av = e
	aw = h
	ax = j
	ay = mv
	az = eH
	aA = mw
	goto j
bW:
	mx = a6
	my = l2
	mz = 0
	goto dK
dL:
	ux = *(*int32)(unsafe.Add(a, uint32(e)+4))
	uy = m.G9
	uz = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[353])))
	if ux != uy {
		goto dN
	}
	uA = m.Env.PyDict_SetItem(m, e, mb, bu)
	a = m.M
	mc = uA
dO:
	md = 0
	if md <= mc {
		goto dP
	}
	mv = bu
	mw = md
	goto dM
dN:
	uB = m.Env.PyObject_SetItem(m, e, mb, bu)
	a = m.M
	mc = uB
	goto dO
dP:
	me = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < me {
		goto b0
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mf
	if mf != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
b0:
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[341])))
	bv = Fn10579(m, j, uD, h, e)
	a = m.M
	if bv == 0 {
		mg = 0
		eJ = mg
		eK = mg
		goto L
	}
	uE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	mh = 0
	mi = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[268])))
	uG = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[341])))
	uH = m.Env.PyDict_SetItem(m, uF, uG, bv)
	a = m.M
	if uH < mh {
		eJ = bv
		eK = mh
		goto L
	}
	mj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mj {
		goto b1
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mk
	if mk != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
b1:
	ml = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ml {
		goto b2
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mm
	if mm != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b2:
	mn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < mn {
		goto b3
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mo
	if mo != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
b3:
	mp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mp {
		goto b4
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mq
	if mq != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b4:
	cg = m.Env.PyDict_New(m)
	a = m.M
	if cg == 0 {
		goto f
	}
	mr = 0
	ms = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[268])))
	uJ = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[354])))
	uK = m.Env.PyDict_SetItem(m, uI, uJ, cg)
	a = m.M
	if !(mr <= uK) {
		aF = 1
		aG = cg
		aH = 0
		aI = mr
		goto g
	}
	mt = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < mt {
		goto h
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = mu
	if mu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto h
b9:
	uS = m.Env.PyErr_Occurred(m)
	a = m.M
	if uS != 0 {
		goto h
	}
	uT = m.G1
	uU = m.G3
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	m.Env.PyErr_SetString(m, uV, uT+40292)
	a = m.M
	goto h
cb:
	nQ = 0
	goto cc
}
