//go:build !arm64 && !amd64

package p36

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p35"
	"unsafe"
)

func Fn746(m *base.Module, l0 int32) int32 {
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
	eb = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[0]))) = l0
	cg = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[1]))) = cg
	cW = 0
	if cg != 0 {
		goto bI
	}
	d = cW
	e = 1
a:
	uo = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[0])))
	if mF == 0 {
		goto bJ
	}
	up = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[1])))
	if d^1|base.B2i32(uq == 0) != 0 {
		cV = mF
		goto bK
	}
	d9 = m.G1
	Fn764(m, d9+23776, e, d9+3943)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[0])))
	if mG == 0 {
		goto h
	}
	cV = mG
bK:
	ur = m.G1
	*(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[0]))) = 0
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
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[0])))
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
	m.Env.PyErr_SetString(m, mO, mM+120407)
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
	eg = m.Env.PyImport_AddModuleRef(m, ef+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[2]))) = eg
	if eg == 0 {
		d = cW
		e = 1
		goto a
	}
	eh = m.G1
	ei = m.Env.PyImport_AddModuleRef(m, eh+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[3]))) = ei
	if ei == 0 {
		d = cW
		e = 1
		goto a
	}
	ej = 0
	cX = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[0])))
	mQ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[2])))
	mR = m.Env.PyObject_SetAttrString(m, mP, cX+95811, mQ)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cZ + 23781
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cZ + 54375
	el = c + 48
	mT = m.Env.PyOS_snprintf(m, el, int32(200), cZ+72655, c+ek)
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
	*(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[4]))) = eo
	if eo == 0 {
		d = en
		e = 1
		goto a
	}
	ep = 0
	eq = m.G1
	er = m.Env.PyBytes_FromStringAndSize(m, eq+125320, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[5]))) = er
	if er == 0 {
		d = ep
		e = 1
		goto a
	}
	es = 0
	et = m.G1
	eu = m.Env.PyUnicode_FromStringAndSize(m, et+125320, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[6]))) = eu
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
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(mW+170640+c2))))
	aX = ew
	ch = mX | 65280
	aB = c2 + 1
bQ:
	if ch&1 == 0 {
		goto bR
	}
	mY = m.G1
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(mY+170640+aB))))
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
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(m3+170016+cl))))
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
	ez = m0 + 170640 + aB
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
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(m1+170640+aB+2))))
	c4 = aB + 3
	ci = m2
	c5 = by<<7&16256 + c3
	goto Y
bU:
	ul = m.G1
	um = m.G6
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	m.Env.PyErr_SetString(m, un, ul+71636)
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
	m7 = int32(*(*uint16)(unsafe.Add(a, uint32(eH+170560+co+72))))
	eI = m7 & 511
	eJ = m.Env.PyBytes_FromStringAndSize(m, bx+da, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH+957812+co+800))) = eJ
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
	*(*int32)(unsafe.Add(a, uint32(m6+957812+cl+192))) = cn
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
	m9 = *(*int32)(unsafe.Add(a, uint32(m8+957812+dd)))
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
	*(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[7]))) = eR
	if eR == cp {
		d = cp
		e = eP
		goto a
	}
	eS = 1
	nc = m.G1
	eT = m.Env.PyLong_FromLong(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[8]))) = eT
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
	eW = Fn747(m, 0, eV+778960, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[9]))) = eW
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
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[9])))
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
	nj = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[9])))
	e0 = Fn747(m, nj, de+779048, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[10]))) = e0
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
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[11])))
	if nm == 0 {
		goto b9
	}
	df = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[0])))
	no = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[12])))
	np = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[13])))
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
	ns = m.Env.PyDict_GetItemString(m, dg, nr+23781)
	a = m.M
	if ns != 0 {
		goto ca
	}
	e1 = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[0])))
	nu = m.Env.PyDict_SetItemString(m, dg, e1+23781, nt)
	a = m.M
	if nu < 0 {
		goto d
	}
ca:
	nv = Fn748(m)
	a = m.M
	if nv < 0 {
		goto d
	}
	nw = Fn749(m)
	a = m.M
	if nw < 0 {
		goto d
	}
	nx = Fn750(m)
	a = m.M
	if nx < 0 {
		goto d
	}
	ny = Fn751(m)
	a = m.M
	if ny < 0 {
		goto d
	}
	nz = Fn752(m)
	a = m.M
	if nz < 0 {
		goto d
	}
	Q = 1
	nA = Fn753(m)
	a = m.M
	if !(0 <= nA) {
		d = Q
		e = 1
		goto a
	}
	dh = 0
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[14])))
	aY = Fn754(m, nC, dh, dh)
	a = m.M
	if aY == 0 {
		d = Q
		e = 6
		goto a
	}
	e2 = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[1])))
	nE = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[14])))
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
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[15])))
	aZ = Fn754(m, nH, di, di)
	a = m.M
	if aZ == 0 {
		d = Q
		e = 7
		goto a
	}
	e5 = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[1])))
	nJ = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[15])))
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
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[16])))
	a0 = Fn754(m, nM, cq, cq)
	a = m.M
	if a0 == 0 {
		d = Q
		e = 8
		goto a
	}
	e8 = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[1])))
	nO = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[16])))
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
	uy = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = uy
	nQ = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[19])))
	A = Fn754(m, nR, c+48, 3)
	a = m.M
	if A == 0 {
		d = Q
		e = 9
		goto a
	}
	dk = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[18])))
	fc = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[20])))
	a1 = 9
	fd = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[17])))
	a2 = Fn755(m, A, fd)
	a = m.M
	if a2 == 0 {
		am = a1
		an = A
		ao = cq
		goto e
	}
	fe = 0
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[1])))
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
	a3 = Fn755(m, A, fc)
	a = m.M
	if a3 == 0 {
		ak = a1
		al = A
		goto f
	}
	fh = 0
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[1])))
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
	a4 = Fn755(m, A, fb)
	a = m.M
	if a4 == 0 {
		ak = a1
		al = A
		goto f
	}
	fk = 0
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[1])))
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
	n1 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[22])))
	aC = Fn754(m, n2, c+48, 1)
	a = m.M
	if aC == 0 {
		d = 1
		e = 10
		goto a
	}
	fq = 10
	n3 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[21])))
	a5 = Fn755(m, aC, fr)
	a = m.M
	if a5 == 0 {
		ak = fq
		al = aC
		goto f
	}
	fs = 0
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[1])))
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
	n7 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n8
	n9 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n9
	oa = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[26])))
	B = Fn754(m, oa, c+48, 3)
	a = m.M
	if B == 0 {
		d = 1
		e = 11
		goto a
	}
	dl = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[25])))
	fy = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[24])))
	a6 = 11
	fz = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[23])))
	a7 = Fn755(m, B, fz)
	a = m.M
	if a7 == 0 {
		ak = a6
		al = B
		goto f
	}
	fA = 0
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[1])))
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
	a8 = Fn755(m, B, fy)
	a = m.M
	if a8 == 0 {
		ak = a6
		al = B
		goto f
	}
	fD = 0
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[1])))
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
	a9 = Fn755(m, B, fx)
	a = m.M
	if a9 == 0 {
		ak = a6
		al = B
		goto f
	}
	fG = 0
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[1])))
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
	ok = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ol
	om = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[29])))
	L = Fn754(m, om, c+48, 2)
	a = m.M
	if L == 0 {
		d = 1
		e = 13
		goto a
	}
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[28])))
	cs = 13
	fN = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[27])))
	ba = Fn755(m, L, fN)
	a = m.M
	if ba == 0 {
		ak = cs
		al = L
		goto f
	}
	fO = 0
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[1])))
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
	bb = Fn755(m, L, fM)
	a = m.M
	if bb == 0 {
		ak = cs
		al = L
		goto f
	}
	fR = 0
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[1])))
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
	ot = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[30])))
	aD = Fn754(m, ou, c+48, 1)
	a = m.M
	if aD == 0 {
		d = 1
		e = 15
		goto a
	}
	fX = 15
	ov = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[22])))
	bc = Fn755(m, aD, fY)
	a = m.M
	if bc == 0 {
		ak = fX
		al = aD
		goto f
	}
	fZ = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[1])))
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
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[15])))
	ap = Fn756(m, oA)
	a = m.M
	if ap == 0 {
		goto ai
	}
	oB = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[31])))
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
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[12])))
	bA = Fn756(m, oG)
	a = m.M
	if bA == 0 {
		aO = 17
		aP = 0
		aQ = aE
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bA
	bd = Fn757(m, aE, c+52, -2147483647)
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
	oH = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[1])))
	oI = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[32])))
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
	oK = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[33])))
	oL = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[24])))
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
	oN = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[34])))
	oO = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[35])))
	oP = m.Env.PyDict_SetItem(m, J, oN, oO)
	a = m.M
	if oP < do {
		am = dn
		an = J
		ao = do
		goto e
	}
	bB = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[36])))
	oR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[37])))
	oS = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[1])))
	oT = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[38])))
	aq = Fn758(m, bB+778672, oQ, oR, oS, oT)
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
	oV = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[1])))
	oW = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[36])))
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
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[25])))
	aF = Fn756(m, oZ)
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
	o0 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[39])))
	o1 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[40])))
	o2 = m.Env.PyDict_SetItem(m, N, o0, o1)
	a = m.M
	if o2 < gn {
		cE = gn
		goto q
	}
	gq = 0
	gr = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[41])))
	o4 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[42])))
	o5 = m.Env.PyDict_SetItem(m, N, o3, o4)
	a = m.M
	if o5 < gq {
		cE = gq
		goto q
	}
	dp = 0
	gs = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[34])))
	o7 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[40])))
	o8 = m.Env.PyDict_SetItem(m, N, o6, o7)
	a = m.M
	if o8 < dp {
		cE = dp
		goto q
	}
	bD = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[43])))
	pa = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[37])))
	pb = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	pc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[44])))
	aG = Fn758(m, bD+778688, o9, pa, pb, pc)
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
	be = Fn757(m, aF, c+52, -2147483647)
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
	pe = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[1])))
	pf = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[43])))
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
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[25])))
	O = Fn756(m, pi)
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
	pj = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[39])))
	pk = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[45])))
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
	pm = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[41])))
	pn = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[42])))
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
	pp = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[34])))
	pq = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[45])))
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
	ps = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[43])))
	pt = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[37])))
	pu = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	pv = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[46])))
	aH = Fn758(m, bF+778704, ps, pt, pu, pv)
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
	bf = Fn757(m, O, c+52, -2147483647)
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
	px = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[1])))
	py = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[43])))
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
	pA = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[39])))
	pB = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[45])))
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
	pD = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[41])))
	pE = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[42])))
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
	pG = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[34])))
	pH = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[45])))
	pI = m.Env.PyDict_SetItem(m, H, pG, pH)
	a = m.M
	if pI < gS {
		goto ao
	}
	bH = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[43])))
	pK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[37])))
	pL = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[1])))
	pM = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[47])))
	ar = Fn758(m, bH+778720, pJ, pK, pL, pM)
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
	pO = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[1])))
	pP = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[43])))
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
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[20])))
	R = Fn756(m, pS)
	a = m.M
	if R == 0 {
		d = 1
		e = 102
		goto a
	}
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[22])))
	as = Fn756(m, pU)
	a = m.M
	if as == 0 {
		cz = 102
		cA = ds
		cB = R
		goto r
	}
	pV = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[48])))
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
	pZ = m.G27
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
	uf = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[1])))
	ug = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[49])))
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
	bh = Fn759(m, R, bg)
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
	f = Fn760(m, t)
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
	g = Fn761(m, f)
	a = m.M
	if g == 0 {
		dX = f
		dY = t
		goto x
	}
	cu = 102
	du = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[49])))
	p0 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[37])))
	p1 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[50])))
	b = Fn762(m, g, f, hf, hf, p0, p1)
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
	p3 = m.Env.PyDict_SetItemString(m, b, p2+96764, t)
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
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[25])))
	I = Fn756(m, p5)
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
	p6 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[51])))
	p7 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[42])))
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
	p9 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[52])))
	qa = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[53])))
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
	qc = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[54])))
	qd = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[35])))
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
	qf = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[55])))
	qg = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[42])))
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
	qi = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[34])))
	qj = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[56])))
	qk = m.Env.PyDict_SetItem(m, u, qi, qj)
	a = m.M
	if qk < dv {
		ah = dv
		ai = I
		aj = u
		goto g
	}
	bJ = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[57])))
	qm = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[37])))
	qn = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[1])))
	qo = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[58])))
	at = Fn758(m, bJ+778736, ql, qm, qn, qo)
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
	dw = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[59])))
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
	aJ = Fn757(m, I, c+52, -2147483647)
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
	qs = m.G16
	qt = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[60])))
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
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[25])))
	au = Fn756(m, qx)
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
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[28])))
	bL = Fn756(m, qz)
	a = m.M
	if bL == 0 {
		dV = hF
		goto y
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dy
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = qB
	aK = Fn757(m, bL, c+52, -2147483647)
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
	qC = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[51])))
	qD = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[42])))
	qE = m.Env.PyDict_SetItem(m, D, qC, qD)
	a = m.M
	if qE < hJ {
		aN = hJ
		goto k
	}
	hL = 0
	hM = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[52])))
	qG = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[53])))
	qH = m.Env.PyDict_SetItem(m, D, qF, qG)
	a = m.M
	if qH < hL {
		aN = hL
		goto k
	}
	hN = 0
	hO = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[54])))
	qJ = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[35])))
	qK = m.Env.PyDict_SetItem(m, D, qI, qJ)
	a = m.M
	if qK < hN {
		aN = hN
		goto k
	}
	hP = 0
	hQ = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[55])))
	qM = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[42])))
	qN = m.Env.PyDict_SetItem(m, D, qL, qM)
	a = m.M
	if qN < hP {
		aN = hP
		goto k
	}
	hR = 0
	hS = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[62])))
	qP = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[35])))
	qQ = m.Env.PyDict_SetItem(m, D, qO, qP)
	a = m.M
	if qQ < hR {
		aN = hR
		goto k
	}
	dz = 0
	hT = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[34])))
	qS = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[56])))
	qT = m.Env.PyDict_SetItem(m, D, qR, qS)
	a = m.M
	if qT < dz {
		aN = dz
		goto k
	}
	bM = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[57])))
	qV = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[37])))
	qW = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	qX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[63])))
	av = Fn758(m, bM+778752, qU, qV, qW, qX)
	a = m.M
	if av == 0 {
		aN = dz
		goto k
	}
	qY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	qZ = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[64])))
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
	bO = Fn757(m, aK, c+52, -2147483647)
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
	aL = Fn757(m, au, c+52, -2147483647)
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
	q1 = m.G16
	q2 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[60])))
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
	q5 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[51])))
	q6 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[42])))
	q7 = m.Env.PyDict_SetItem(m, i, q5, q6)
	a = m.M
	if q7 < ia {
		az = i
		aA = ia
		goto i
	}
	ic = 0
	id = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[52])))
	q9 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[53])))
	ra = m.Env.PyDict_SetItem(m, i, q8, q9)
	a = m.M
	if ra < ic {
		az = i
		aA = ic
		goto i
	}
	ie = 0
	ig = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[54])))
	rc = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[35])))
	rd = m.Env.PyDict_SetItem(m, i, rb, rc)
	a = m.M
	if rd < ie {
		az = i
		aA = ie
		goto i
	}
	ih = 0
	ii = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[55])))
	rf = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[42])))
	rg = m.Env.PyDict_SetItem(m, i, re, rf)
	a = m.M
	if rg < ih {
		az = i
		aA = ih
		goto i
	}
	ij = 0
	ik = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[62])))
	ri = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[35])))
	rj = m.Env.PyDict_SetItem(m, i, rh, ri)
	a = m.M
	if rj < ij {
		az = i
		aA = ij
		goto i
	}
	dE = 0
	il = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[34])))
	rl = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[56])))
	rm = m.Env.PyDict_SetItem(m, i, rk, rl)
	a = m.M
	if rm < dE {
		az = i
		aA = dE
		goto i
	}
	bP = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[57])))
	ro = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[37])))
	rp = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[1])))
	rq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[65])))
	P = Fn758(m, bP+778768, rn, ro, rp, rq)
	a = m.M
	if P == 0 {
		az = i
		aA = dE
		goto i
	}
	rr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	rs = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[64])))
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
	ru = m.G16
	rv = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[60])))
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
	ry = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[34])))
	rz = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[66])))
	rA = m.Env.PyDict_SetItem(m, aw, ry, rz)
	a = m.M
	if rA < iu {
		goto at
	}
	bR = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[67])))
	rC = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[37])))
	rD = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[1])))
	rE = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[68])))
	S = Fn758(m, bR+778784, rB, rC, rD, rE)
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
	rH = m.G16
	rI = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[69])))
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
	rL = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[33])))
	rM = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[66])))
	rN = m.Env.PyDict_SetItem(m, K, rL, rM)
	a = m.M
	if rN < iF {
		cw = K
		cx = iF
		goto s
	}
	dG = 0
	iH = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[34])))
	rP = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[45])))
	rQ = m.Env.PyDict_SetItem(m, K, rO, rP)
	a = m.M
	if rQ < dG {
		cw = K
		cx = dG
		goto s
	}
	bT = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[70])))
	rS = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[37])))
	rT = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[1])))
	rU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[71])))
	T = Fn758(m, bT+778800, rR, rS, rT, rU)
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
	rX = m.G16
	rY = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[72])))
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
	r1 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[34])))
	r2 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[56])))
	r3 = m.Env.PyDict_SetItem(m, ax, r1, r2)
	a = m.M
	if r3 < iP {
		goto aw
	}
	bV = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[73])))
	r5 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[37])))
	r6 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[1])))
	r7 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[74])))
	U = Fn758(m, bV+778816, r4, r5, r6, r7)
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
	sa = m.G16
	sb = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[75])))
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
	se = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[33])))
	sf = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[66])))
	sg = m.Env.PyDict_SetItem(m, E, se, sf)
	a = m.M
	if sg < i0 {
		ce = E
		cf = i0
		goto n
	}
	i2 = 0
	i3 = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[39])))
	si = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[45])))
	sj = m.Env.PyDict_SetItem(m, E, sh, si)
	a = m.M
	if sj < i2 {
		ce = E
		cf = i2
		goto n
	}
	dH = 0
	i4 = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[34])))
	sl = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[56])))
	sm = m.Env.PyDict_SetItem(m, E, sk, sl)
	a = m.M
	if sm < dH {
		ce = E
		cf = dH
		goto n
	}
	bX = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[76])))
	so = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[37])))
	sp = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[1])))
	sq = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[77])))
	V = Fn758(m, bX+778832, sn, so, sp, sq)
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
	st = m.G16
	su = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[78])))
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
	sx = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[52])))
	sy = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[40])))
	sz = m.Env.PyDict_SetItem(m, W, sx, sy)
	a = m.M
	if sz < jc {
		dU = jc
		goto z
	}
	dI = 0
	je = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[34])))
	sB = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[56])))
	sC = m.Env.PyDict_SetItem(m, W, sA, sB)
	a = m.M
	if sC < dI {
		dU = dI
		goto z
	}
	bZ = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[79])))
	sE = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[37])))
	sF = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[1])))
	sG = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[80])))
	X = Fn758(m, bZ+778848, sD, sE, sF, sG)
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
	sJ = m.G16
	sK = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[81])))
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
	sN = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[33])))
	sO = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[66])))
	sP = m.Env.PyDict_SetItem(m, F, sN, sO)
	a = m.M
	if sP < jo {
		cc = F
		cd = jo
		goto o
	}
	jq = 0
	jr = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[39])))
	sR = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[45])))
	sS = m.Env.PyDict_SetItem(m, F, sQ, sR)
	a = m.M
	if sS < jq {
		cc = F
		cd = jq
		goto o
	}
	dJ = 0
	js = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[34])))
	sU = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[56])))
	sV = m.Env.PyDict_SetItem(m, F, sT, sU)
	a = m.M
	if sV < dJ {
		cc = F
		cd = dJ
		goto o
	}
	b1 = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[82])))
	sX = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[37])))
	sY = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[1])))
	sZ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[83])))
	Y = Fn758(m, b1+778864, sW, sX, sY, sZ)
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
	s2 = m.G16
	s3 = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[84])))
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
	tm = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[85])))
	tn = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[37])))
	to = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[1])))
	tp = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[86])))
	ay = Fn758(m, b5+778896, tm, tn, to, tp)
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
	s6 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[33])))
	s7 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[66])))
	s8 = m.Env.PyDict_SetItem(m, Z, s6, s7)
	a = m.M
	if s8 < jA {
		dT = jA
		goto A
	}
	dK = 0
	jC = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[34])))
	ta = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[56])))
	tb = m.Env.PyDict_SetItem(m, Z, s9, ta)
	a = m.M
	if tb < dK {
		dT = dK
		goto A
	}
	b3 = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[87])))
	td = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[37])))
	te = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[1])))
	tf = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[88])))
	aa = Fn758(m, b3+778880, tc, td, te, tf)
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
	ti = m.G16
	tj = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[89])))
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
	ts = m.G16
	tt = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[90])))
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
	tw = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[34])))
	tx = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[91])))
	ty = m.Env.PyDict_SetItem(m, ab, tw, tx)
	a = m.M
	if ty < dL {
		dR = ab
		dS = dL
		goto B
	}
	b6 = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[92])))
	tA = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[37])))
	tB = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[1])))
	tC = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[93])))
	ac = Fn758(m, b6+778912, tz, tA, tB, tC)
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
	tF = m.G16
	tG = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[94])))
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
	tJ = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[95])))
	tK = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[96])))
	tL = m.Env.PyDict_SetItem(m, ad, tJ, tK)
	a = m.M
	if tL < j2 {
		dQ = j2
		goto C
	}
	dM = 0
	j4 = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[34])))
	tN = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[97])))
	tO = m.Env.PyDict_SetItem(m, ad, tM, tN)
	a = m.M
	if tO < dM {
		dQ = dM
		goto C
	}
	b8 = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[98])))
	tQ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[37])))
	tR = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[1])))
	tS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[99])))
	ae = Fn758(m, b8+778928, tP, tQ, tR, tS)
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
	tV = m.G16
	tW = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[100])))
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
	tZ = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[34])))
	t0 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[101])))
	t1 = m.Env.PyDict_SetItem(m, af, tZ, t0)
	a = m.M
	if t1 < dN {
		dO = af
		dP = dN
		goto D
	}
	ca = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[102])))
	t3 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[37])))
	t4 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[1])))
	t5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[103])))
	ag = Fn758(m, ca+778944, t2, t3, t4, t5)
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
	t8 = m.G16
	t9 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[14])))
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
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[49])))
	aM = Fn763(m, g, ud, f, b)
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
	ui = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[1])))
	uj = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[104])))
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
	m.Env.PyErr_SetString(m, uv, ut+23776)
	a = m.M
	goto h
bL:
	mJ = 0
	goto bM
}
func Fn5288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eJ, mN, b, eK, mO, mP, eL, mQ, mR, mS, o, eM, mT, bT, mU, mV int32
	var de, mW, mX, mY, eN, D, mZ, m0, m1, m2, m3, df, eO, eP, eQ, m4 int32
	var bU, eR, eS, eT, eU, m5, m6, eV, m7, m8, m9, aE, na, aF, eW, nb int32
	var nc, eX, eY, eZ, e0, e1, e2, e3, e4, e5, bV, e6, nd, dg, ne, bW int32
	var e7, e8, nf, ng, nh, cl, dh, aG, ni, e9, nj, fa, nk, nl, E, fb int32
	var di, aH, fc, fd, fe, nm, nn, dj, dk, ff, fg, fh, fi, fj, bX, bw int32
	var fk, B, fl, fm, fn, fo, bY, no, np, nq, nr, fp, fq, dl, fr, fs int32
	var ft, fu, fv, ns, nt, fw, nu, nv, nw, aI, nx, R, fx, ny, nz, fy int32
	var fz, fA, fB, fC, fD, fE, dm, fF, fG, bx, fH, nA, nB, fI, nC, nD int32
	var nE, p, nF, bZ, nG, nH, dn, nI, nJ, nK, fJ, F, nL, nM, nN, nO int32
	var nP, do, fK, fL, fM, nQ, b0, fN, fO, fP, fQ, nR, nS, fR, nT, nU int32
	var nV, aJ, dp, nW, nX, aK, fS, nY, nZ, S, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, n0, n1, f1, n2, n3, n4, aL, dq, f2, by, n5, n6, aM, f3 int32
	var n7, n8, bz, f4, f5, f6, f7, f8, f9, ga, gb, bA, bB, aN, gc, gd int32
	var ge, gf, bC, gg, gh, gi, cm, gj, gk, gl, n9, gm, oa, ob, gn, oc int32
	var od, oe, q, dr, of, b1, og, oh, ds, oi, oj, ok, G, ol, om, on int32
	var oo, op, dt, gp, gq, gr, oq, b2, gs, gt, gu, C, gv, aO, h, gw int32
	var or, os, gx, ot, ou, ov, j, du, gy, ow, gz, ox, oy, oz, oA, gA int32
	var oB, oC, gB, oD, gC, gD, gE, gF, aP, dv, gG, oE, oF, dw, dx, gH int32
	var gI, oG, cn, co, dy, dz, b3, gJ, oH, oI, gK, oJ, oK, oL, aQ, gL int32
	var gM, oM, oN, gN, gO, gP, dA, r, gQ, gR, oO, oP, gS, oQ, oR, oS int32
	var s, gT, oT, oU, gU, gV, gW, cp, gX, bD, oV, gY, bE, oW, dB, cq int32
	var cr, cs, gZ, ct, b4, k, dC, H, aR, T, z, oX, oY, g0, oZ, dD int32
	var g1, dE, g2, dF, g3, dG, g4, g5, o0, o1, o2, cu, g6, g7, g8, g9 int32
	var ha, t, hb, hc, o3, o4, dH, hd, dI, he, aS, hf, hg, hh, o5, o6 int32
	var U, hi, o7, o8, cv, hj, hk, hl, hm, hn, dJ, I, ho, hp, hq, o9 int32
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, pa, pb, hA, pc, pd, pe, aT int32
	var dK, hB, pf, pg, hC, hD, hE, ph, hF, pi, hG, pj, pk, pl, pm, hH int32
	var b5, hI, hJ, hK, pn, po, hL, pp, pq, pr, aU, dL, ps, pt, aV, hM int32
	var pu, pv, hN, hO, hP, hQ, hR, hS, hT, pw, px, hU, py, pz, pA, aW int32
	var hV, pB, pC, hW, hX, hY, hZ, h0, pD, h1, pE, u, h2, h3, b6, h4 int32
	var h5, h6, pF, h7, pG, h8, pH, pI, pJ, pK, h9, ia, ib, pL, pM, V int32
	var ic, pN, pO, id, ie, ig, ih, ii, dM, c, ij, pP, pQ, ik, pR, pS int32
	var pT, aX, il, im, pU, pV, in, io, ip, iq, ir, pW, pX, is, pY, pZ int32
	var p0, J, it, iu, p1, p2, iv, p3, p4, p5, K, iw, ix, cw, p6, iy int32
	var p7, iz, p8, p9, aY, bF, iA, iB, qa, aZ, iC, qb, qc, iD, iE, iF int32
	var iG, iH, iI, iJ, iK, iL, iM, iN, qd, qe, iO, qf, qg, qh, a0, iP int32
	var iQ, qi, qj, iR, iS, iT, iU, iV, qk, ql, iW, qm, qn, qo, L, iX int32
	var iY, iZ, qp, qq, i0, qr, qs, qt, N, qu, i1, qv, i2, qw, qx, a1 int32
	var bG, i3, i4, qy, a2, i5, qz, qA, i6, i7, i8, i9, ja, jb, jc, jd int32
	var je, jf, jg, qB, qC, jh, qD, qE, qF, a3, ji, jj, qG, qH, jk, jl int32
	var jm, jn, qI, W, jo, qJ, qK, jp, jq, jr, js, jt, ju, qL, qM, jv int32
	var qN, qO, qP, a4, jw, jx, qQ, qR, jy, jz, jA, jB, qS, a5, jC, qT int32
	var qU, jD, jE, jF, jG, jH, qV, qW, jI, qX, qY, qZ, a6, jJ, jK, q0 int32
	var q1, jL, jM, jN, jO, q2, X, jP, q3, q4, jQ, jR, jS, jT, jU, jV int32
	var q5, q6, jW, q7, q8, q9, a7, jX, ra, rb, jY, jZ, j0, j1, rc, rd int32
	var j2, re, j3, rf, rg, v, j4, rh, j5, ri, j6, rj, rk, a8, j7, j8 int32
	var j9, ka, dN, kb, rl, rm, Y, rn, ro, dO, dP, kc, kd, ke, kf, kg int32
	var dQ, b7, kh, b8, ki, kj, b9, kk, kl, km, rp, kn, rq, ko, rr, rs int32
	var a9, kp, bH, kq, kr, rt, Z, ks, ru, rv, kt, ku, kv, kw, kx, dR int32
	var ky, kz, kA, rw, kB, rx, ry, aa, dS, kC, rz, ca, kD, rA, rB, rC int32
	var dT, ba, kE, kF, kG, rD, rE, rF, kH, kI, kJ, kK, kL, rG, rH, kM int32
	var rI, rJ, rK, bb, kN, rL, rM, kO, kP, kQ, rN, rO, kR, dU, kS, kT int32
	var ab, rP, rQ, rR, cb, cx, kU, kV, dV, cy, cz, cA, cB, kW, kX, kY int32
	var kZ, k0, k1, k2, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, O, cc, cd, ce, d9, ea, eb, k3, k4, bc, k5, k6, cC, P, rS int32
	var Q, k7, k8, rT, rU, rV, ec, k9, rW, rX, la, lb, ed, lc, ld, rY int32
	var le, rZ, cD, lf, cf, ee, bI, r0, bd, lg, lh, li, lj, r1, r2, be int32
	var lk, r3, r4, cg, ll, lm, ln, lo, lp, cE, lq, lr, r5, ls, r6, ch int32
	var r7, lt, ef, eg, eh, lu, lv, lw, lx, ly, lz, lA, ei, lB, lC, lD int32
	var ac, bf, ad, lE, A, w, x, y, ci, lF, d, e, f, g, bg, bh int32
	var bi, bj, bk, cF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR int32
	var lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4, l5, l6, ej, ek, el, em int32
	var en, l7, l8, l9, ma, mb, mc, cG, md, me, eo, ep, eq, cj, er, es int32
	var et, eu, ev, ew, ex, ey, mf, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, mg, mh, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, mi, mj, cR, cS, cT, cU, cV, cW, cX, cY, cZ, bJ, bK, bL int32
	var ck, bM, bv, az, bN, aA, bO, c0, mk, ml, mm, mn, mo, mp, mq, r8 int32
	var ez, mr, ms, mt, eA, mu, mv, mw, mx, my, eB, eC, eD, eE, eF, eG int32
	var eH, eI, c1, c2, c3, c4, c5, c6, c7, c8, mz, mA, aB, bP, aC, bQ int32
	var bR, aD, bS, mB, mC, mD, mE, mF, mG, c9, da, db, dc, mH, mI, l int32
	var i, n, dd, mJ, mK, mL, mM int32
	_ = oz
	eJ = 0
	mN = m.G0
	b = mN - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mO = m.G16
	mP = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[105])))
	if eK == mO {
		goto bB
	}
	mQ = m.G35
	if eK != mQ {
		goto bC
	}
bB:
	mR = Fn5253(m, l1, eL)
	a = m.M
	o = mR
bD:
	eM = 0
	if o != 0 {
		goto bE
	}
	di = 328
Y:
	aH = 0
	lP = aH
	lQ = aH
	lR = eM
	lS = di
	lT = aH
	lU = aH
	lV = aH
	lW = aH
	lX = aH
bF:
	bJ = lP
	bK = lQ
	bL = lR
	ck = lS
	bM = lT
	bv = 0
	az = lU
	bN = lV
	aA = lW
	bO = lX
k:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c0 == 0 {
		goto A
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < mk {
		goto A
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = ml
	if ml != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
A:
	if aA == 0 {
		goto B
	}
	mm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mm {
		goto B
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mn
	if mn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
B:
	if az == 0 {
		goto C
	}
	mo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < mo {
		goto C
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mp
	if mp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
C:
	mq = m.G1
	Fn5199(m, mq+68064, ck, mq+3164)
	a = m.M
	if bv != 0 {
		goto bG
	}
	eB = bJ
	eC = b
	eD = bK
	eE = 0
	eF = bL
	eG = bM
	eH = bN
	eI = bO
bH:
	if eF == 0 {
		aB = eB
		bP = eC
		aC = eD
		bQ = eI
		bR = eE
		aD = eG
		bS = eH
		goto l
	}
	c1 = eB
	c2 = eC
	c3 = eD
	c4 = eI
	c5 = eE
	c6 = eF
	c7 = eG
	c8 = eH
bI:
	mz = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < mz {
		aB = c1
		bP = c2
		aC = c3
		bQ = c4
		bR = c5
		aD = c7
		bS = c8
		goto l
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = mA
	if mA != 0 {
		aB = c1
		bP = c2
		aC = c3
		bQ = c4
		bR = c5
		aD = c7
		bS = c8
		goto l
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	aB = c1
	bP = c2
	aC = c3
	bQ = c4
	bR = c5
	aD = c7
	bS = c8
l:
	if aC == 0 {
		goto D
	}
	mB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mB {
		goto D
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mC
	if mC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	if aD == 0 {
		goto E
	}
	mD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < mD {
		goto E
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mE
	if mE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
E:
	if aB == 0 {
		goto F
	}
	mF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mF {
		goto F
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mG
	if mG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
F:
	if bS == 0 {
		l = bP
		i = bQ
		n = bR
		goto b
	}
	c9 = bP
	da = bQ
	db = bR
	dc = bS
bJ:
	mH = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < mH {
		l = c9
		i = da
		n = db
		goto b
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = mI
	if mI != 0 {
		l = c9
		i = da
		n = db
		goto b
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	l = c9
	i = da
	n = db
b:
	dd = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if dd == 0 {
		goto G
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < mJ {
		goto G
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = mK
	if mK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
G:
	if i == 0 {
		goto H
	}
	mL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mL {
		goto H
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mM
	if mM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	m.G0 = l + 32
	return n
bC:
	mS = m.Env.PyObject_GetItem(m, l1, eL)
	a = m.M
	o = mS
	goto bD
Z:
	if 1073741823 < ez {
		goto aa
	}
	my = ez + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = my
	if my != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aa:
	eB = mx
	eC = b
	eD = ms
	eE = mt
	eF = mu
	eG = mr
	eH = mv
	eI = mw
	goto bH
m:
	bJ = cS
	bK = cU
	bL = eM
	ck = cV
	bM = cR
	bv = cW
	az = cX
	bN = cY
	aA = cZ
	bO = cT
	goto k
h:
	mi = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mi {
		cR = bl
		cS = bm
		cT = bn
		cU = bo
		cV = bp
		cW = br
		cX = bs
		cY = bt
		cZ = bu
		goto m
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mj
	if mj != 0 {
		cR = bl
		cS = bm
		cT = bn
		cU = bo
		cV = bp
		cW = br
		cX = bs
		cY = bt
		cZ = bu
		goto m
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	cR = bl
	cS = bm
	cT = bn
	cU = bo
	cV = bp
	cW = br
	cX = bs
	cY = bt
	cZ = bu
	goto m
d:
	if au == 0 {
		cR = ap
		cS = aq
		cT = ar
		cU = as
		cV = at
		cW = av
		cX = aw
		cY = ax
		cZ = ay
		goto m
	}
	bl = ap
	bm = aq
	bn = ar
	bo = as
	bp = at
	bq = au
	br = av
	bs = aw
	bt = ax
	bu = ay
	goto h
g:
	mg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mg {
		ap = ae
		aq = af
		ar = ah
		as = ai
		at = aj
		au = ak
		av = al
		aw = am
		ax = an
		ay = ao
		goto d
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mh
	if mh != 0 {
		ap = ae
		aq = af
		ar = ah
		as = ai
		at = aj
		au = ak
		av = al
		aw = am
		ax = an
		ay = ao
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ap = ae
	aq = af
	ar = ah
	as = ai
	at = aj
	au = ak
	av = al
	aw = am
	ax = an
	ay = ao
	goto d
n:
	ae = cH
	af = cI
	ag = cJ
	ah = cK
	ai = cL
	aj = cM
	ak = cN
	al = cO
	am = 0
	an = cP
	ao = cQ
	goto g
I:
	mf = 0
	cH = er
	cI = es
	cJ = et
	cK = eu
	cL = ev
	cM = ew
	cN = mf
	cO = ex
	cP = ey
	cQ = mf
	goto n
J:
	cj = 0
	er = cj
	es = cj
	et = eo
	eu = cj
	ev = cj
	ew = ep
	ex = eq
	ey = cj
	goto I
ab:
	eo = md
	ep = me
	eq = 0
	goto J
ac:
	cG = 0
	bl = cG
	bm = cG
	bn = l7
	bo = cG
	bp = l8
	bq = l9
	br = cG
	bs = ma
	bt = mb
	bu = mc
	goto h
K:
	l7 = ej
	l8 = ek
	l9 = el
	ma = em
	mb = 0
	mc = en
	goto ac
ad:
	ej = 0
	ek = l3
	el = l4
	em = l5
	en = l6
	goto K
ae:
	l3 = lY
	l4 = l0
	l5 = lZ
	l6 = 0
	goto ad
af:
	ap = lG
	aq = lH
	ar = lI
	as = lJ
	at = lK
	au = lL
	av = lM
	aw = 0
	ax = lN
	ay = lO
	goto d
e:
	cF = 0
	lP = cF
	lQ = cF
	lR = cF
	lS = bg
	lT = cF
	lU = bh
	lV = bi
	lW = bj
	lX = bk
	goto bF
a:
	bg = d
	bh = e
	bi = 0
	bj = f
	bk = g
	goto e
i:
	lF = 0
	d = ci
	e = lF
	f = lF
	g = bY
	goto a
c:
	d = w
	e = 0
	f = x
	g = y
	goto a
f:
	Fn5183(m, bf)
	a = m.M
	lE = 345
	A = 0
	if ac == A {
		ap = A
		aq = A
		ar = A
		as = A
		at = lE
		au = ad
		av = C
		aw = h
		ax = A
		ay = aO
		goto d
	}
	ae = A
	af = A
	ag = ac
	ah = A
	ai = A
	aj = lE
	ak = ad
	al = C
	am = h
	an = A
	ao = aO
	goto g
ag:
	lD = 0
	ez = ly
	mr = lz
	ms = lA
	mt = ei
	eA = ei
	mu = lB
	mv = lD
	mw = lD
	mx = lC
	goto Z
ah:
	k5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k5 {
		goto ai
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k6
	if k6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC
	P = cC
L:
	rS = Fn5281(m, bc, k3, b+4, b+24, k4)
	a = m.M
	switch rS + 1 {
	case 0:
		ac = cC
		bf = P
		ad = bc
		goto f
	case 1:
		goto bK
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P == 0 {
		goto M
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < k7 {
		goto M
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = k8
	if k8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	rT = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(rT)+87)))
	if rU&17 != 0 {
		P = Q
		goto L
	}
	rV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if rV <= ec {
		goto bL
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < k9 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = k9 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ec + 1
	rW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(rW+ec<<2))) = Q
	P = Q
	goto L
aj:
	k3 = 0
	k4 = gF
	bc = aP
	goto ah
N:
	l3 = d9
	l4 = ea
	l5 = eb
	l6 = 0
	goto ad
j:
	ej = c
	ek = cc
	el = cd
	em = ce
	en = 0
	goto K
ak:
	O = 0
	if d2 == O {
		ap = O
		aq = O
		ar = d3
		as = O
		at = d4
		au = d5
		av = O
		aw = d6
		ax = d7
		ay = d8
		goto d
	}
	ae = O
	af = O
	ag = d2
	ah = d3
	ai = O
	aj = d4
	ak = d5
	al = O
	am = d6
	an = d7
	ao = d8
	goto g
O:
	d2 = dW
	d3 = dX
	d4 = dY
	d5 = dZ
	d6 = d0
	d7 = 0
	d8 = d1
	goto ak
bN:
	hz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pa = m.G16
	pb = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[105])))
	if hz == pa {
		goto bO
	}
	pc = m.G35
	if hz != pc {
		goto bP
	}
bO:
	pd = Fn5253(m, l1, hA)
	a = m.M
	aT = pd
bQ:
	if aT != 0 {
		goto bR
	}
	dK = 0
	d = 359
	e = dK
	f = dK
	g = dK
	goto a
al:
	hy = 0
	lG = hr
	lH = hs
	lI = hy
	lJ = ht
	lK = hu
	lL = hv
	lM = hw
	lN = hx
	lO = hy
	goto af
bS:
	fc = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fc {
		goto am
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fd
	if fd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
am:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fe
	nm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nn = m.G12
	if nm == nn {
		goto bT
	}
	fj = b + 16
	bX = E
	bw = fe
	fk = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw
	B = Fn5202(m, bX, fj, fk)
	a = m.M
	if bw == 0 {
		goto P
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fl {
		goto P
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fm
	if fm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
P:
	fn = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fn {
		goto an
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fo
	if fo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
an:
	bY = 0
	if B == bY {
		ci = fb
		goto i
	}
	no = m.G18
	if B == no {
		goto ao
	}
	np = m.G17
	if B == np {
		goto ao
	}
	nq = m.G5
	if B != nq {
		goto bV
	}
ao:
	nr = m.G18
	fr = base.B2i32(B == nr)
bW:
	fs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fs {
		goto ap
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ft
	if ft != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	if fr == 0 {
		goto bX
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fu {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fu + 1
bY:
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ns = m.G16
	nt = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[106])))
	if fv == ns {
		goto bZ
	}
	nu = m.G35
	if fv != nu {
		goto b0
	}
bZ:
	nv = Fn5253(m, l1, fw)
	a = m.M
	aI = nv
b1:
	if aI != 0 {
		goto b2
	}
	lY = 332
	lZ = 0
	goto ae
bE:
	mT = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[107])))
	mU = m.G5
	if bT != mU {
		goto b3
	}
	mV = m.G5
	if o != mV {
		goto o
	}
	bU = 1
p:
	eR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eR {
		goto aq
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eS
	if eS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	if bU == 0 {
		goto b4
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eT {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eT + 1
b5:
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m5 = m.G16
	m6 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[106])))
	if eU == m5 {
		goto b6
	}
	m7 = m.G35
	if eU != m7 {
		goto b7
	}
b6:
	m8 = Fn5253(m, l1, eV)
	a = m.M
	aE = m8
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	if aE != 0 {
		goto b9
	}
	lY = 329
	lZ = 0
	goto ae
ca:
	m4 = m.Env.PyUnicode_Equal(m, o, bT)
	a = m.M
	bU = base.B2i32(m4 != 0)
	goto p
o:
	eN = 328
	D = m.Env.PyObject_RichCompare(m, o, bT, int32(2))
	a = m.M
	if D == 0 {
		md = o
		me = eN
		goto ab
	}
	mZ = m.G18
	if D == mZ {
		goto ar
	}
	m0 = m.G17
	if D == m0 {
		goto ar
	}
	m1 = m.G5
	if D != m1 {
		goto cb
	}
ar:
	m2 = m.G18
	df = base.B2i32(D == m2)
cc:
	eO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eO {
		goto as
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eP
	if eP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	eQ = 0
	if eQ <= df {
		bU = df
		goto p
	}
	eo = o
	ep = eN
	eq = eQ
	goto J
b3:
	de = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mW = m.G10
	if de == mW {
		goto o
	}
	mX = m.G26
	if de != mX {
		goto cd
	}
	if o != bT {
		goto o
	}
	bU = 1
	goto p
cd:
	mY = m.G27
	if de != mY {
		goto o
	}
	if o != bT {
		goto ca
	}
	bU = 1
	goto p
cb:
	m3 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	df = m3
	goto cc
b4:
	e6 = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[108])))
	dg = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[109])))
	ne = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, nd, dg, ne)
	a = m.M
	if bW == 0 {
		goto ce
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < e7 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = e7 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bW
	aG = bW
cg:
	ni = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[110])))
	nj = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(nj)+72))
	if fa == 0 {
		goto ch
	}
	nk = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, aG, e9)
	a = m.M
	E = nk
ci:
	fb = 331
	if E != 0 {
		goto bS
	}
	di = fb
	goto Y
b7:
	m9 = m.Env.PyObject_GetItem(m, l1, eV)
	a = m.M
	aE = m9
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	na = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[111])))
	if aF != 0 {
		goto cj
	}
	e5 = l0
ck:
	bV = 0
	hr = bV
	hs = bV
	ht = bV
	hu = 329
	hv = e5
	hw = bV
	hx = bV
	goto al
cl:
	l = b
	i = 0
	n = eX
	goto b
cj:
	eW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eW {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eW + 1
cm:
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[112])))
	eX = m.Env.PyObject_VectorcallMethod(m, nc, b+12, int32(-2147483646), aF)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eY {
		goto at
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eZ
	if eZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
at:
	e0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e0 {
		goto au
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e1
	if e1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
au:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e3 {
		goto av
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e4
	if e4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
av:
	if eX != 0 {
		goto cl
	}
	e5 = e2
	goto ck
ce:
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto aw
	}
	nf = m.G22
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = m.Env.PyErr_GivenExceptionMatches(m, e8, ng)
	a = m.M
	if nh != 0 {
		goto cn
	}
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cl
	d = 331
	e = cl
	f = cl
	g = cl
	goto a
aw:
	dh = Fn5201(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dh
	if dh != 0 {
		aG = dh
		goto cg
	}
	di = 331
	goto Y
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
ch:
	nl = m.Env.PyObject_GetAttr(m, aG, e9)
	a = m.M
	E = nl
	goto ci
bT:
	dj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ff {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = ff + 1
co:
	fg = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fg {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fg + 1
cp:
	fh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fh {
		goto ax
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fi
	if fi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ax:
	fj = b + 12
	bX = dj
	bw = dk
	fk = 2
	goto bU
bV:
	fp = 0
	fq = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if fp <= fq {
		fr = fq
		goto bW
	}
	dl = 0
	dW = B
	dX = dl
	dY = 331
	dZ = dl
	d0 = fp
	d1 = dl
	goto O
bX:
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nA = m.G16
	nB = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[105])))
	if fH == nA {
		goto cq
	}
	nC = m.G35
	if fH != nC {
		goto cr
	}
cq:
	nD = Fn5253(m, l1, fI)
	a = m.M
	p = nD
cs:
	if p != 0 {
		goto ct
	}
	ci = 334
	goto i
b0:
	nw = m.Env.PyObject_GetItem(m, l1, fw)
	a = m.M
	aI = nw
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	nx = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	if R != 0 {
		goto cu
	}
	fF = l0
	fG = aI
cv:
	bx = 0
	lG = bx
	lH = bx
	lI = bx
	lJ = bx
	lK = 332
	lL = fF
	lM = bx
	lN = bx
	lO = fG
	goto af
cw:
	l = b
	i = 0
	n = fy
	goto b
cu:
	fx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fx {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fx + 1
cx:
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[112])))
	fy = m.Env.PyObject_VectorcallMethod(m, nz, b+12, int32(-2147483646), R)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fz {
		goto ay
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fA
	if fA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ay:
	fB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fB {
		goto az
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fC
	if fC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
az:
	fD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fD {
		goto aA
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fE
	if fE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aA:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dm
	if fy != 0 {
		goto cw
	}
	fF = dm
	fG = dm
	goto cv
cr:
	nE = m.Env.PyObject_GetItem(m, l1, fI)
	a = m.M
	p = nE
	goto cs
ct:
	nF = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[113])))
	nG = m.G5
	if bZ != nG {
		goto cy
	}
	nH = m.G5
	if p != nH {
		goto q
	}
	b0 = 1
r:
	fN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fN {
		goto aB
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fO
	if fO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aB:
	if b0 == 0 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	fP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fP {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fP + 1
cA:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nR = m.G16
	nS = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[114])))
	if fQ == nR {
		goto cB
	}
	nT = m.G35
	if fQ != nT {
		goto cC
	}
cB:
	nU = Fn5253(m, l1, fR)
	a = m.M
	aJ = nU
cD:
	dp = 337
	if aJ == 0 {
		ci = dp
		goto i
	}
	nW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nW
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	nX = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[111])))
	if aK == 0 {
		w = dp
		x = aJ
		y = bY
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fS {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fS + 1
cE:
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[112])))
	S = m.Env.PyObject_VectorcallMethod(m, nZ, b+12, int32(-2147483646), aK)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fT {
		goto aC
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fU
	if fU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fV {
		goto aD
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fW
	if fW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aD:
	fX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fX {
		goto aE
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fY
	if fY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aE:
	if S != 0 {
		goto cF
	}
	w = dp
	x = 0
	y = bY
	goto c
cG:
	nQ = m.Env.PyUnicode_Equal(m, p, bZ)
	a = m.M
	b0 = base.B2i32(nQ != 0)
	goto r
q:
	fJ = 334
	F = m.Env.PyObject_RichCompare(m, p, bZ, int32(2))
	a = m.M
	if F == 0 {
		md = p
		me = fJ
		goto ab
	}
	nL = m.G18
	if F == nL {
		goto aF
	}
	nM = m.G17
	if F == nM {
		goto aF
	}
	nN = m.G5
	if F != nN {
		goto cH
	}
aF:
	nO = m.G18
	do = base.B2i32(F == nO)
cI:
	fK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fK {
		goto aG
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fL
	if fL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aG:
	fM = 0
	if do < fM {
		eo = p
		ep = fJ
		eq = fM
		goto J
	}
	b0 = do
	goto r
cy:
	dn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nI = m.G10
	if dn == nI {
		goto q
	}
	nJ = m.G26
	if dn != nJ {
		goto cJ
	}
	if p != bZ {
		goto q
	}
	b0 = 1
	goto r
cJ:
	nK = m.G27
	if dn != nK {
		goto q
	}
	if p != bZ {
		goto cG
	}
	b0 = 1
	goto r
cH:
	nP = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	do = nP
	goto cI
cz:
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oa = m.G16
	ob = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[105])))
	if gm == oa {
		goto cK
	}
	oc = m.G35
	if gm != oc {
		goto cL
	}
cK:
	od = Fn5253(m, l1, gn)
	a = m.M
	q = od
cM:
	dr = 342
	if q == 0 {
		ci = dr
		goto i
	}
	of = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[115])))
	og = m.G5
	if b1 != og {
		goto cN
	}
	oh = m.G5
	if q != oh {
		goto s
	}
	b2 = 1
t:
	gs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gs {
		goto aH
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gt
	if gt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aH:
	if b2 == 0 {
		goto cO
	}
	gu = 0
	C = m.Env.PyList_New(m, gu)
	a = m.M
	if C != 0 {
		goto cP
	}
	gv = 0
	d = 343
	e = gu
	f = gv
	g = gv
	goto a
cC:
	nV = m.Env.PyObject_GetItem(m, l1, fR)
	a = m.M
	aJ = nV
	goto cD
cF:
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fZ {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fZ + 1
cQ:
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n0 = m.G16
	n1 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[116])))
	if f0 == n0 {
		goto cR
	}
	n2 = m.G35
	if f0 != n2 {
		goto cS
	}
cR:
	n3 = Fn5253(m, l1, f1)
	a = m.M
	aL = n3
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	dq = 338
	f2 = 0
	if aL != 0 {
		goto cU
	}
	by = 0
	cH = by
	cI = by
	cJ = S
	cK = by
	cL = by
	cM = dq
	cN = by
	cO = f2
	cP = by
	cQ = l0
	goto n
cS:
	n4 = m.Env.PyObject_GetItem(m, l1, f1)
	a = m.M
	aL = n4
	goto cT
cU:
	n5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	n6 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[111])))
	if aM != 0 {
		goto cV
	}
	gb = l0
cW:
	bA = 0
	cH = bA
	cI = bA
	cJ = S
	cK = bA
	cL = bA
	cM = dq
	cN = bA
	cO = f2
	cP = bA
	cQ = gb
	goto n
cX:
	bB = Fn5289(m, S, bz)
	a = m.M
	if bB != 0 {
		goto cY
	}
	aN = 0
	cH = aN
	cI = aN
	cJ = S
	cK = aN
	cL = aN
	cM = dq
	cN = bz
	cO = aN
	cP = aN
	cQ = aN
	goto n
cV:
	f3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f3 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = f3 + 1
cZ:
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[112])))
	bz = m.Env.PyObject_VectorcallMethod(m, n8, b+12, int32(-2147483646), aM)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f4 {
		goto aI
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f5
	if f5 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aI:
	f6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f6 {
		goto aJ
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f7
	if f7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aJ:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f9 {
		goto aK
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ga
	if ga != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aK:
	if bz != 0 {
		goto cX
	}
	gb = f8
	goto cW
cY:
	gc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gc {
		goto aL
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gd
	if gd != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aL:
	ge = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ge {
		goto aM
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gf
	if gf != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aM:
	bC = m.Env.PySet_New(m, bB)
	a = m.M
	if bC == 0 {
		gg = 0
		d = 336
		e = bB
		f = gg
		g = gg
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gh {
		goto aN
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gi
	if gi != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aN:
	cm = m.Env.PySequence_List(m, bC)
	a = m.M
	if cm == 0 {
		d9 = 335
		ea = bC
		eb = 0
		goto N
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gj {
		goto aO
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gk
	if gk != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aO:
	gl = 0
	n9 = m.Env.PyList_Sort(m, cm)
	a = m.M
	if !(n9 < gl) {
		l = b
		i = 0
		n = cm
		goto b
	}
	d = 335
	e = cm
	f = gl
	g = 0
	goto a
cL:
	oe = m.Env.PyObject_GetItem(m, l1, gn)
	a = m.M
	q = oe
	goto cM
c0:
	oq = m.Env.PyUnicode_Equal(m, q, b1)
	a = m.M
	b2 = base.B2i32(oq != 0)
	goto t
s:
	G = m.Env.PyObject_RichCompare(m, q, b1, int32(2))
	a = m.M
	if G != 0 {
		goto c1
	}
	d = dr
	e = q
	f = 0
	g = bY
	goto a
cN:
	ds = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oi = m.G10
	if ds == oi {
		goto s
	}
	oj = m.G26
	if ds != oj {
		goto c2
	}
	if q != b1 {
		goto s
	}
	b2 = 1
	goto t
c2:
	ok = m.G27
	if ds != ok {
		goto s
	}
	if q != b1 {
		goto c0
	}
	b2 = 1
	goto t
c1:
	ol = m.G18
	if G == ol {
		goto aP
	}
	om = m.G17
	if G == om {
		goto aP
	}
	on = m.G5
	if G != on {
		goto c3
	}
aP:
	oo = m.G18
	dt = base.B2i32(G == oo)
c4:
	gp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gp {
		goto aQ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gq
	if gq != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aQ:
	gr = 0
	if gr <= dt {
		b2 = dt
		goto t
	}
	d = dr
	e = q
	f = gr
	g = 0
	goto a
c3:
	op = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	dt = op
	goto c4
cO:
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oH = m.G16
	oI = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[105])))
	if gJ == oH {
		goto c5
	}
	oJ = m.G35
	if gJ != oJ {
		goto c6
	}
c5:
	oK = Fn5253(m, l1, gK)
	a = m.M
	aQ = oK
c7:
	gL = 351
	if aQ == 0 {
		ci = gL
		goto i
	}
	gM = 0
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[117])))
	gN = Fn5261(m, aQ, oN)
	a = m.M
	if gM <= gN {
		goto c8
	}
	d = gL
	e = aQ
	f = gM
	g = 0
	goto a
cP:
	aO = 0
	h = m.Env.PyList_New(m, aO)
	a = m.M
	if h == aO {
		ac = aO
		bf = aO
		ad = aO
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	or = m.G16
	os = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[118])))
	if gw == or {
		goto c9
	}
	ot = m.G35
	if gw != ot {
		goto da
	}
c9:
	ou = Fn5253(m, l1, gx)
	a = m.M
	j = ou
db:
	du = 0
	if j != 0 {
		goto dc
	}
	gy = 0
	ac = gy
	bf = du
	ad = gy
	goto f
da:
	ov = m.Env.PyObject_GetItem(m, l1, gx)
	a = m.M
	j = ov
	goto db
dc:
	ow = m.G5
	if j == ow {
		gz = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = gz + 23007
		ox = m.G4
		oy = *(*int32)(unsafe.Add(a, uint32(ox)))
		oz = m.Env.PyErr_Format(m, oy, gz+125025, b)
		a = m.M
		oA = m.G5
		ac = oA
		bf = du
		ad = 0
		goto f
	}
	gA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oB = m.G16
	oC = m.G1
	if gA == oB {
		goto dd
	}
	gB = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[119])))
	oD = m.G35
	if gA != oD {
		goto de
	}
dd:
	gC = m.Env.PyDict_Size(m, j)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(j)))
	if gD <= 1073741823 {
		goto df
	}
	dy = gC
	dz = 1
	b3 = j
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b3
	if b3 != 0 {
		k3 = dy
		k4 = dz
		bc = b3
		goto ah
	}
	ac = j
	bf = du
	ad = 0
	goto f
de:
	if gB == 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	gF = 0
	aP = m.Env.PyObject_VectorcallMethod(m, gB, b+12, int32(-2147483647), gF)
	a = m.M
	if aP != 0 {
		goto dh
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dv
	ac = j
	bf = dv
	ad = dv
	goto f
df:
	gE = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = gD + gE
	dy = gC
	dz = gE
	b3 = j
	goto aR
u:
	dy = cn
	dz = 0
	b3 = co
	goto aR
dg:
	oG = m.Env.PyObject_GetIter(m, j)
	a = m.M
	cn = 0
	co = oG
	goto u
dh:
	gG = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	oE = m.G13
	if gG == oE {
		goto aj
	}
	oF = m.G14
	if gG == oF {
		goto aj
	}
	dw = m.Env.PyObject_GetIter(m, aP)
	a = m.M
	dx = 0
	gH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gH {
		cn = dx
		co = dw
		goto u
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gI
	if gI != 0 {
		cn = dx
		co = dw
		goto u
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	cn = dx
	co = dw
	goto u
c6:
	oL = m.Env.PyObject_GetItem(m, l1, gK)
	a = m.M
	aQ = oL
	goto c7
c8:
	gO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gO {
		goto aS
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gP
	if gP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aS:
	if gN == 0 {
		goto bN
	}
	dA = 0
	r = m.Env.PyList_New(m, dA)
	a = m.M
	if r == 0 {
		gQ = 0
		d = 352
		e = gQ
		f = dA
		g = gQ
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oO = m.G16
	oP = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[118])))
	if gR == oO {
		goto di
	}
	oQ = m.G35
	if gR != oQ {
		goto dj
	}
di:
	oR = Fn5253(m, l1, gS)
	a = m.M
	s = oR
dk:
	if s != 0 {
		goto dl
	}
	gX = 0
dm:
	bD = 0
	bJ = bD
	bK = bD
	bL = bD
	ck = 353
	bM = bD
	bv = r
	az = gX
	bN = bD
	aA = dA
	bO = bD
	goto k
dj:
	oS = m.Env.PyObject_GetItem(m, l1, gS)
	a = m.M
	s = oS
	goto dk
v:
	dC = 0
	H = dC
	aR = ct
	T = dC
	z = dC
dn:
	if b4 != 0 {
		goto do
	}
	oX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	oY = m.G14
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if oX != oY {
		goto dp
	}
	if g0 <= aR {
		goto w
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(oZ+aR<<2)))
	g1 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if g1 < 1073741824 {
		dF = dD
		g3 = g1
		goto aT
	}
	dG = dD
aU:
	ha = aR + 1
	t = dG
dq:
	if T == 0 {
		goto Q
	}
	hb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hb {
		goto Q
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hc
	if hc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	o3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(o3)+87)))
	if o4&4 == 0 {
		goto dr
	}
	dH = 0
	hd = Fn5260(m, t, dH, dH)
	a = m.M
	if hd != 0 {
		aS = hd
		goto R
	}
	dI = 0
	bl = z
	bm = H
	bn = dI
	bo = t
	bp = 354
	bq = k
	br = r
	bs = dH
	bt = dI
	bu = dI
	goto h
aV:
	if 1073741823 < dB {
		ct = cq
		b4 = cr
		k = cs
		goto v
	}
	gZ = dB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gZ
	if gZ != 0 {
		ct = cq
		b4 = cr
		k = cs
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ct = cq
	b4 = cr
	k = cs
	goto v
ds:
	oV = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(oV)+112))
	if gY != 0 {
		goto dt
	}
	bE = 0
	bl = bE
	bm = bE
	bn = bE
	bo = bE
	bp = 353
	bq = cp
	br = r
	bs = s
	bt = bE
	bu = bE
	goto h
dl:
	gT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	oT = m.G14
	if gT == oT {
		goto du
	}
	oU = m.G13
	if gT != oU {
		goto dv
	}
du:
	gU = *(*int32)(unsafe.Add(a, uint32(s)))
	if gU <= 1073741823 {
		goto dw
	}
	ct = 0
	b4 = 0
	k = s
	goto v
dv:
	cp = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if cp != 0 {
		goto ds
	}
	gX = s
	goto dm
dw:
	gV = gU + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = gV
	gW = 0
	dB = gV
	cq = gW
	cr = gW
	cs = s
	goto aV
dt:
	oW = *(*int32)(unsafe.Add(a, uint32(s)))
	dB = oW
	cq = -1
	cr = gY
	cs = cp
	goto aV
dx:
	hr = cv
	hs = aS
	ht = t
	hu = 356
	hv = k
	hw = r
	hx = 0
	goto al
w:
	g6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g6 {
		goto aW
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g7
	if g7 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aW:
	g8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if g8 <= 1073741823 {
		goto dy
	}
	aB = H
	bP = b
	aC = T
	bQ = 0
	bR = r
	aD = z
	bS = 0
	goto l
do:
	g4 = m.T0[b4].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if g4 != 0 {
		ha = aR
		t = g4
		goto dq
	}
	g5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g5 == 0 {
		goto w
	}
	o0 = m.G25
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = Fn5256(m, g5, o1)
	a = m.M
	if o2 != 0 {
		goto dz
	}
	cu = 0
	bl = z
	bm = H
	bn = cu
	bo = T
	bp = 353
	bq = k
	br = r
	bs = cu
	bt = cu
	bu = cu
	goto h
aT:
	*(*int32)(unsafe.Add(a, uint32(dF))) = g3 + 1
	dG = dF
	goto aU
dp:
	if g0 <= aR {
		goto w
	}
	dE = *(*int32)(unsafe.Add(a, uint32(k+16+aR<<2)))
	g2 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < g2 {
		dG = dE
		goto aU
	}
	dF = dE
	g3 = g2
	goto aT
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
dy:
	g9 = g8 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = g9
	ly = g9
	lz = z
	lA = T
	ei = r
	lB = 0
	lC = H
	goto ag
R:
	if H == 0 {
		goto S
	}
	hf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hf {
		goto S
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hg
	if hg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	hh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hh {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hh + 1
dA:
	o5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	o6 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	if U != 0 {
		goto dB
	}
	dJ = l0
dC:
	I = 0
	ho = 355
	if dJ == I {
		ap = z
		aq = aS
		ar = I
		as = t
		at = ho
		au = k
		av = r
		aw = I
		ax = I
		ay = I
		goto d
	}
	ae = z
	af = aS
	ag = dJ
	ah = I
	ai = t
	aj = ho
	ak = k
	al = r
	am = I
	an = I
	ao = I
	goto g
dr:
	he = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < he {
		aS = t
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = he + 1
	aS = t
	goto R
dD:
	if z == 0 {
		goto T
	}
	hp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hp {
		goto T
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hq
	if hq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	o9 = m.Env.PyList_Extend(m, r, cv)
	a = m.M
	if o9 != -1 {
		H = aS
		aR = ha
		T = t
		z = cv
		goto dn
	}
	goto dx
dB:
	hi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hi {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hi + 1
dE:
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[112])))
	cv = m.Env.PyObject_VectorcallMethod(m, o8, b+12, int32(-2147483646), U)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hj {
		goto aX
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hk
	if hk != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aX:
	hl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hl {
		goto aY
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hm
	if hm != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aY:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hn
	if cv != 0 {
		goto dD
	}
	dJ = hn
	goto dC
bP:
	pe = m.Env.PyObject_GetItem(m, l1, hA)
	a = m.M
	aT = pe
	goto bQ
bR:
	hB = 0
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[120])))
	hC = Fn5261(m, aT, pg)
	a = m.M
	if !(hB <= hC) {
		d9 = 359
		ea = aT
		eb = hB
		goto N
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hD {
		goto aZ
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hE
	if hE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aZ:
	if hC == 0 {
		goto dF
	}
	ph = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[121])))
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(pi)+76))
	if hG == 0 {
		goto dG
	}
	pj = m.G18
	pk = m.T0[hG].(func(*base.Module, int32, int32, int32) int32)(m, l0, hF, pj)
	a = m.M
	hH = pk
dH:
	b5 = 0
	if b5 <= hH {
		goto dI
	}
	hI = 0
	d = 360
	e = hI
	f = b5
	g = hI
	goto a
dF:
	hT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pw = m.G16
	px = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[105])))
	if hT == pw {
		goto dJ
	}
	py = m.G35
	if hT != py {
		goto dK
	}
dJ:
	pz = Fn5253(m, l1, hU)
	a = m.M
	aW = pz
dL:
	if aW != 0 {
		goto dM
	}
	h2 = 0
dN:
	h3 = 0
	d = 363
	e = h2
	f = h3
	g = h3
	goto a
dG:
	pl = m.G18
	pm = m.Env.PyObject_SetAttr(m, l0, hF, pl)
	a = m.M
	hH = pm
	goto dH
dI:
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hJ {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hJ + 1
dO:
	hK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pn = m.G16
	po = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[106])))
	if hK == pn {
		goto dP
	}
	pp = m.G35
	if hK != pp {
		goto dQ
	}
dP:
	pq = Fn5253(m, l1, hL)
	a = m.M
	aU = pq
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	dL = 361
	if aU != 0 {
		goto dS
	}
	d = dL
	e = l0
	f = b5
	g = 0
	goto a
dQ:
	pr = m.Env.PyObject_GetItem(m, l1, hL)
	a = m.M
	aU = pr
	goto dR
dS:
	ps = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ps
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	pt = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[111])))
	if aV == 0 {
		d = dL
		e = l0
		f = b5
		g = 0
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hM {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = hM + 1
dT:
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[112])))
	hN = m.Env.PyObject_VectorcallMethod(m, pv, b+12, int32(-2147483646), aV)
	a = m.M
	Fn5183(m, l0)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hO {
		goto a0
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hP
	if hP != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a0:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hR {
		goto a1
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hS
	if hS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a1:
	if hN == 0 {
		d = dL
		e = hQ
		f = b5
		g = 0
		goto a
	}
	l = b
	i = 0
	n = hN
	goto b
dK:
	pA = m.Env.PyObject_GetItem(m, l1, hU)
	a = m.M
	aW = pA
	goto dL
x:
	ij = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pP = m.G16
	pQ = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[105])))
	if ij == pP {
		goto dU
	}
	pR = m.G35
	if ij != pR {
		goto dV
	}
dU:
	pS = Fn5253(m, l1, ik)
	a = m.M
	aX = pS
dW:
	if aX != 0 {
		goto dX
	}
	il = 0
	d = 367
	e = il
	f = il
	g = c
	goto a
dY:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b6 < 1073741824 {
		goto dZ
	}
	h4 = m.G5
	if u != h4 {
		goto U
	}
	c = h4
	goto x
dM:
	hV = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[122])))
	hW = Fn5261(m, aW, pC)
	a = m.M
	if !(hV <= hW) {
		d9 = 363
		ea = aW
		eb = hV
		goto N
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hX {
		goto a2
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hY
	if hY != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a2:
	if hW == 0 {
		c = 0
		goto x
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hZ {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hZ + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h0 = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pD
	h1 = 0
	pE = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[123])))
	u = m.Env.PyObject_VectorcallMethod(m, pE, b+12, int32(-2147483646), h1)
	a = m.M
	Fn5183(m, l1)
	a = m.M
	if u != 0 {
		goto dY
	}
	h2 = h1
	goto dN
U:
	pF = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[124])))
	pG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(pG)+76))
	if h8 == 0 {
		goto d1
	}
	pH = m.G18
	pI = m.T0[h8].(func(*base.Module, int32, int32, int32) int32)(m, l0, h7, pH)
	a = m.M
	h9 = pI
d2:
	ia = 0
	if ia <= h9 {
		goto d3
	}
	d = 364
	e = ia
	f = 0
	g = u
	goto a
dZ:
	*(*int32)(unsafe.Add(a, uint32(u))) = b6 + 1
	if b6 == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h5 = m.G5
	if u == h5 {
		c = h5
		goto x
	}
	goto U
a3:
	h6 = m.G5
	if u == h6 {
		c = h6
		goto x
	}
	goto U
d1:
	pJ = m.G18
	pK = m.Env.PyObject_SetAttr(m, l0, h7, pJ)
	a = m.M
	h9 = pK
	goto d2
d3:
	ib = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ib {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ib + 1
d4:
	pL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pL
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	pM = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	if V != 0 {
		goto d5
	}
	ii = l0
d6:
	dM = 0
	dW = ii
	dX = u
	dY = 365
	dZ = dM
	d0 = dM
	d1 = dM
	goto O
d5:
	ic = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ic {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ic + 1
d7:
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[112])))
	id = m.Env.PyObject_VectorcallMethod(m, pO, b+12, int32(-2147483646), V)
	a = m.M
	Fn5183(m, l0)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ie {
		goto a4
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ig
	if ig != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a4:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ih
	if id != 0 {
		l = b
		i = u
		n = id
		goto b
	}
	ii = ih
	goto d6
dV:
	pT = m.Env.PyObject_GetItem(m, l1, ik)
	a = m.M
	aX = pT
	goto dW
dX:
	im = 0
	pU = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[125])))
	in = Fn5261(m, aX, pV)
	a = m.M
	if !(im <= in) {
		cc = 367
		cd = aX
		ce = im
		goto j
	}
	io = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < io {
		goto a5
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ip
	if ip != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a5:
	if in == 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	iq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iq {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iq + 1
d9:
	ir = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pW = m.G16
	pX = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[106])))
	if ir == pW {
		goto ea
	}
	pY = m.G35
	if ir != pY {
		goto eb
	}
ea:
	pZ = Fn5253(m, l1, is)
	a = m.M
	J = pZ
ec:
	if J != 0 {
		goto ed
	}
	it = 0
	d = 368
	e = it
	f = it
	g = c
	goto a
a6:
	dW = kZ
	dX = c
	dY = k0
	dZ = 0
	d0 = k1
	d1 = k2
	goto O
d8:
	iN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qd = m.G16
	qe = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[105])))
	if iN == qd {
		goto ee
	}
	qf = m.G35
	if iN != qf {
		goto ef
	}
ee:
	qg = Fn5253(m, l1, iO)
	a = m.M
	a0 = qg
eg:
	if a0 != 0 {
		goto eh
	}
	iP = 0
	d = 370
	e = iP
	f = iP
	g = c
	goto a
eb:
	p0 = m.Env.PyObject_GetItem(m, l1, is)
	a = m.M
	J = p0
	goto ec
ed:
	iu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p1 = m.G16
	p2 = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[126])))
	if iu == p1 {
		goto ei
	}
	p3 = m.G35
	if iu != p3 {
		goto ej
	}
ei:
	p4 = Fn5253(m, l1, iv)
	a = m.M
	K = p4
ek:
	iw = 368
	ix = 0
	if K != 0 {
		goto el
	}
	cw = 0
	er = cw
	es = cw
	et = J
	eu = c
	ev = cw
	ew = iw
	ex = ix
	ey = cw
	goto I
ej:
	p5 = m.Env.PyObject_GetItem(m, l1, iv)
	a = m.M
	K = p5
	goto ek
el:
	p6 = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[127])))
	p7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(p7)+72))
	if iz == 0 {
		goto em
	}
	p8 = m.T0[iz].(func(*base.Module, int32, int32) int32)(m, K, iy)
	a = m.M
	aY = p8
en:
	if aY != 0 {
		goto eo
	}
	bF = 0
	ae = bF
	af = bF
	ag = J
	ah = c
	ai = bF
	aj = iw
	ak = bF
	al = ix
	am = K
	an = bF
	ao = bF
	goto g
em:
	p9 = m.Env.PyObject_GetAttr(m, K, iy)
	a = m.M
	aY = p9
	goto en
eo:
	iA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iA {
		goto a7
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iB
	if iB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	qa = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[111])))
	if aZ == 0 {
		iL = J
		iM = aY
		goto ep
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iC {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iC + 1
eq:
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[112])))
	iD = m.Env.PyObject_VectorcallMethod(m, qc, b+12, int32(-2147483646), aZ)
	a = m.M
	Fn5183(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	iE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iE {
		goto a8
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iF
	if iF != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a8:
	iG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iG {
		goto a9
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iH
	if iH != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a9:
	iI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iI {
		goto ba
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iJ
	if iJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ba:
	if iD != 0 {
		goto er
	}
	iK = 0
	iL = iK
	iM = iK
ep:
	kZ = iL
	k0 = 368
	k1 = 0
	k2 = iM
	goto a6
er:
	l = b
	i = c
	n = iD
	goto b
ef:
	qh = m.Env.PyObject_GetItem(m, l1, iO)
	a = m.M
	a0 = qh
	goto eg
eh:
	iQ = 0
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[128])))
	iR = Fn5261(m, a0, qj)
	a = m.M
	if !(iQ <= iR) {
		cc = 370
		cd = a0
		ce = iQ
		goto j
	}
	iS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iS {
		goto bb
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iT
	if iT != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bb:
	if iR == 0 {
		goto es
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iU {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iU + 1
et:
	iV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qk = m.G16
	ql = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[106])))
	if iV == qk {
		goto eu
	}
	qm = m.G35
	if iV != qm {
		goto ev
	}
eu:
	qn = Fn5253(m, l1, iW)
	a = m.M
	L = qn
ew:
	iX = 0
	iY = 371
	if L != 0 {
		goto ex
	}
	bg = iY
	bh = l0
	bi = iX
	bj = 0
	bk = c
	goto e
es:
	jg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qB = m.G16
	qC = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[105])))
	if jg == qB {
		goto ey
	}
	qD = m.G35
	if jg != qD {
		goto ez
	}
ey:
	qE = Fn5253(m, l1, jh)
	a = m.M
	a3 = qE
eA:
	if a3 != 0 {
		goto eB
	}
	ji = 0
	d = 373
	e = ji
	f = ji
	g = c
	goto a
ev:
	qo = m.Env.PyObject_GetItem(m, l1, iW)
	a = m.M
	L = qo
	goto ew
ex:
	iZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qp = m.G16
	qq = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[126])))
	if iZ == qp {
		goto eC
	}
	qr = m.G35
	if iZ != qr {
		goto eD
	}
eC:
	qs = Fn5253(m, l1, i0)
	a = m.M
	N = qs
eE:
	if N != 0 {
		goto eF
	}
	bg = iY
	bh = l0
	bi = iX
	bj = L
	bk = c
	goto e
eD:
	qt = m.Env.PyObject_GetItem(m, l1, i0)
	a = m.M
	N = qt
	goto eE
eF:
	qu = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[127])))
	qv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(qv)+72))
	if i2 == 0 {
		goto eG
	}
	qw = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, N, i1)
	a = m.M
	a1 = qw
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	if a1 != 0 {
		goto eI
	}
	bG = 0
	ae = bG
	af = bG
	ag = N
	ah = c
	ai = bG
	aj = 371
	ak = bG
	al = bG
	am = l0
	an = bG
	ao = L
	goto g
eG:
	qx = m.Env.PyObject_GetAttr(m, N, i1)
	a = m.M
	a1 = qx
	goto eH
eI:
	i3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < i3 {
		goto bc
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = i4
	if i4 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	qy = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[111])))
	if a2 != 0 {
		goto eJ
	}
	je = l0
	jf = L
eK:
	bg = 371
	bh = je
	bi = 0
	bj = jf
	bk = c
	goto e
eL:
	l = b
	i = c
	n = i6
	goto b
eJ:
	i5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < i5 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = i5 + 1
eM:
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[112])))
	i6 = m.Env.PyObject_VectorcallMethod(m, qA, b+12, int32(-2147483646), a2)
	a = m.M
	Fn5183(m, l0)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i7 {
		goto bd
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i8
	if i8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bd:
	i9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < i9 {
		goto be
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ja
	if ja != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
be:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jc {
		goto bf
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jd
	if jd != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bf:
	if i6 != 0 {
		goto eL
	}
	je = jb
	jf = 0
	goto eK
ez:
	qF = m.Env.PyObject_GetItem(m, l1, jh)
	a = m.M
	a3 = qF
	goto eA
eB:
	jj = 0
	qG = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[129])))
	jk = Fn5261(m, a3, qH)
	a = m.M
	if !(jj <= jk) {
		cc = 373
		cd = a3
		ce = jj
		goto j
	}
	jl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jl {
		goto bg
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jm
	if jm != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bg:
	if jk == 0 {
		goto eN
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jn {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jn + 1
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	qI = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	if W != 0 {
		goto eP
	}
	jt = l0
eQ:
	kW = jt
	kX = 374
	kY = 0
eR:
	kZ = kW
	k0 = kX
	k1 = kY
	k2 = 0
	goto a6
eN:
	ju = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qL = m.G16
	qM = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[105])))
	if ju == qL {
		goto eS
	}
	qN = m.G35
	if ju != qN {
		goto eT
	}
eS:
	qO = Fn5253(m, l1, jv)
	a = m.M
	a4 = qO
eU:
	if a4 != 0 {
		goto eV
	}
	jw = 0
	d = 376
	e = jw
	f = jw
	g = c
	goto a
eW:
	l = b
	i = c
	n = jp
	goto b
eP:
	jo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jo {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = jo + 1
eX:
	qJ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[130])))
	jp = m.Env.PyObject_VectorcallMethod(m, qK, b+12, int32(-2147483646), W)
	a = m.M
	Fn5183(m, l0)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jq {
		goto bh
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jr
	if jr != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bh:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = js
	if jp != 0 {
		goto eW
	}
	jt = js
	goto eQ
eT:
	qP = m.Env.PyObject_GetItem(m, l1, jv)
	a = m.M
	a4 = qP
	goto eU
eV:
	jx = 0
	qQ = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[131])))
	jy = Fn5261(m, a4, qR)
	a = m.M
	if !(jx <= jy) {
		cc = 376
		cd = a4
		ce = jx
		goto j
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jz {
		goto bi
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jA
	if jA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bi:
	if jy == 0 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	jB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jB {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jB + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	qS = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[111])))
	if a5 == 0 {
		goto e0
	}
	jC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jC {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = jC + 1
e1:
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[132])))
	jD = m.Env.PyObject_VectorcallMethod(m, qU, b+12, int32(-2147483646), a5)
	a = m.M
	Fn5183(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jE {
		goto bj
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jF
	if jF != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bj:
	if jD != 0 {
		goto e2
	}
e0:
	jG = 0
	d = 377
	e = jG
	f = jG
	g = c
	goto a
eY:
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qV = m.G16
	qW = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[105])))
	if jH == qV {
		goto e3
	}
	qX = m.G35
	if jH != qX {
		goto e4
	}
e3:
	qY = Fn5253(m, l1, jI)
	a = m.M
	a6 = qY
e5:
	if a6 != 0 {
		goto e6
	}
	jJ = 0
	d = 379
	e = jJ
	f = jJ
	g = c
	goto a
e2:
	l = b
	i = c
	n = jD
	goto b
e4:
	qZ = m.Env.PyObject_GetItem(m, l1, jI)
	a = m.M
	a6 = qZ
	goto e5
e6:
	jK = 0
	q0 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[133])))
	jL = Fn5261(m, a6, q1)
	a = m.M
	if !(jK <= jL) {
		cc = 379
		cd = a6
		ce = jK
		goto j
	}
	jM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jM {
		goto bk
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jN
	if jN != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bk:
	if jL == 0 {
		goto e7
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jO {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jO + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	q2 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	if X != 0 {
		goto e9
	}
	jU = l0
fa:
	kW = jU
	kX = 380
	kY = 0
	goto eR
e7:
	jV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q5 = m.G16
	q6 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[105])))
	if jV == q5 {
		goto fb
	}
	q7 = m.G35
	if jV != q7 {
		goto fc
	}
fb:
	q8 = Fn5253(m, l1, jW)
	a = m.M
	a7 = q8
fd:
	if a7 != 0 {
		goto fe
	}
	w = 382
	x = 0
	y = c
	goto c
ff:
	l = b
	i = c
	n = jQ
	goto b
e9:
	jP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jP {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = jP + 1
fg:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[134])))
	jQ = m.Env.PyObject_VectorcallMethod(m, q4, b+12, int32(-2147483646), X)
	a = m.M
	Fn5183(m, l0)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jR {
		goto bl
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jS
	if jS != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bl:
	jT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jT
	if jQ != 0 {
		goto ff
	}
	jU = jT
	goto fa
fc:
	q9 = m.Env.PyObject_GetItem(m, l1, jW)
	a = m.M
	a7 = q9
	goto fd
fe:
	jX = 0
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[135])))
	jY = Fn5261(m, a7, rb)
	a = m.M
	if jX <= jY {
		goto fh
	}
	cz = 382
	cA = a7
	cB = jX
V:
	ej = c
	ek = cz
	el = cA
	em = 0
	en = cB
	goto K
fh:
	jZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jZ {
		goto bm
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = j0
	if j0 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bm:
	j1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rc = m.G35
	rd = m.G16
	j2 = base.B2i32(j1 == rd) | base.B2i32(j1 == rc)
	if jY == 0 {
		goto fi
	}
	re = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[136])))
	if j2 == 0 {
		goto fj
	}
	rf = Fn5253(m, l1, j3)
	a = m.M
	v = rf
fk:
	j4 = 0
	if v != 0 {
		goto fl
	}
	w = 383
	x = j4
	y = c
	goto c
y:
	bg = kb
	bh = 0
	bi = v
	bj = cy
	bk = c
	goto e
bn:
	dV = 0
	er = dV
	es = dV
	et = l0
	eu = c
	ev = dV
	ew = 386
	ex = kp
	ey = v
	goto I
fi:
	rw = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[105])))
	if j2 == 0 {
		goto fm
	}
	rx = Fn5253(m, l1, kB)
	a = m.M
	aa = rx
fn:
	dS = 0
	kC = 388
	if aa == dS {
		w = kC
		x = dS
		y = c
		goto c
	}
	rz = m.G1
	ca = m.Env.PyObject_Repr(m, aa)
	a = m.M
	if ca != 0 {
		goto fo
	}
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kD
	cz = 388
	cA = aa
	cB = kD
	goto V
fj:
	rg = m.Env.PyObject_GetItem(m, l1, j3)
	a = m.M
	v = rg
	goto fk
fl:
	rh = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[107])))
	ri = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(ri)+72))
	if j6 == 0 {
		goto fp
	}
	rj = m.T0[j6].(func(*base.Module, int32, int32) int32)(m, l0, j5)
	a = m.M
	a8 = rj
fq:
	if a8 != 0 {
		goto fr
	}
	bg = 384
	bh = 0
	bi = v
	bj = j4
	bk = c
	goto e
fp:
	rk = m.Env.PyObject_GetAttr(m, l0, j5)
	a = m.M
	a8 = rk
	goto fq
fr:
	j7 = 0
	j8 = m.Env.PySequence_Contains(m, a8, v)
	a = m.M
	if !(j7 <= j8) {
		l7 = c
		l8 = 384
		l9 = a8
		ma = 0
		mb = v
		mc = j7
		goto ac
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < j9 {
		goto bo
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ka
	if ka != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bo:
	if j8 != 0 {
		goto fs
	}
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dN
	kb = 385
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[137])))
	Y = Fn5192(m, rm)
	a = m.M
	if Y == dN {
		cy = dN
		goto y
	}
	rn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ro = m.G12
	if rn == ro {
		goto ft
	}
	kg = b + 16
	dQ = 0
	b7 = Y
	kh = -2147483647
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dQ
	b8 = Fn5202(m, b7, kg, kh)
	a = m.M
	Fn5183(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ki = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ki {
		goto bp
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = kj
	if kj != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bp:
	b9 = 0
	if b8 == b9 {
		cy = b9
		goto y
	}
	Fn5250(m, b8)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kk {
		cy = b9
		goto y
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kl
	if kl != 0 {
		cy = b9
		goto y
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	bg = kb
	bh = 0
	bi = v
	bj = b9
	bk = c
	goto e
fs:
	km = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < km {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = km + 1
fv:
	rp = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[107])))
	rq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(rq)+72))
	if ko == 0 {
		goto fw
	}
	rr = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, l0, kn)
	a = m.M
	a9 = rr
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	kp = 0
	if a9 == kp {
		goto bn
	}
	bH = Fn5262(m, a9, v)
	a = m.M
	if bH == 0 {
		goto bn
	}
	kq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kq {
		goto bq
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kr
	if kr != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	rt = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	if Z != 0 {
		goto fy
	}
	ky = l0
	kz = bH
fz:
	kA = 0
	d2 = ky
	d3 = c
	d4 = 386
	d5 = kA
	d6 = kA
	d7 = v
	d8 = kz
	goto ak
ft:
	dO = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	kc = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < kc {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = kc + 1
fA:
	kd = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < kd {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = kd + 1
fB:
	ke = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ke {
		goto br
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kf
	if kf != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
br:
	kg = b + 12
	dQ = dP
	b7 = dO
	kh = 2
	goto fu
fw:
	rs = m.Env.PyObject_GetAttr(m, l0, kn)
	a = m.M
	a9 = rs
	goto fx
fC:
	c9 = b
	da = c
	db = kt
	dc = v
	goto bJ
fy:
	ks = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ks {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ks + 1
fD:
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[112])))
	kt = m.Env.PyObject_VectorcallMethod(m, rv, b+12, int32(-2147483646), Z)
	a = m.M
	Fn5183(m, l0)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ku {
		goto bs
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = kv
	if kv != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bs:
	kw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kw {
		goto bt
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kx
	if kx != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bt:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dR
	if kt != 0 {
		goto fC
	}
	ky = dR
	kz = dR
	goto fz
fm:
	ry = m.Env.PyObject_GetItem(m, l1, kB)
	a = m.M
	aa = ry
	goto fn
fo:
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[138])))
	rB = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	rC = m.G27
	if rB != rC {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ca
	ba = ca
fF:
	kE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kE {
		goto bu
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kF
	if kF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bu:
	kG = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rD
	rE = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	rF = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	kI = Fn5278(m, b+12, 3, rF+65, kH<<25>>31+int32(uint32(kH)>>2)&7)
	a = m.M
	if kI == 0 {
		w = kC
		x = dS
		y = c
		goto c
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kJ {
		goto bv
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kK
	if kK != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kI
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	kL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rG = m.G16
	rH = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[105])))
	if kL == rG {
		goto fG
	}
	rI = m.G35
	if kL != rI {
		goto fH
	}
fG:
	rJ = Fn5253(m, l1, kM)
	a = m.M
	bb = rJ
fI:
	if bb != 0 {
		goto fJ
	}
	w = 389
	x = 0
	y = c
	goto c
fE:
	dT = Fn5241(m, ca, rA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dT
	if dT != 0 {
		ba = dT
		goto fF
	}
	cz = 388
	cA = aa
	cB = 0
	goto V
fH:
	rK = m.Env.PyObject_GetItem(m, l1, kM)
	a = m.M
	bb = rK
	goto fI
fJ:
	kN = 0
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[141])))
	kO = Fn5261(m, bb, rM)
	a = m.M
	if !(kN <= kO) {
		cz = 389
		cA = bb
		cB = kN
		goto V
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kP {
		goto bw
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kQ
	if kQ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bw:
	if kO == 0 {
		goto z
	}
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[142])))
	kR = Fn5279(m, b+28, rO)
	a = m.M
	if kR != 0 {
		goto fK
	}
	w = 390
	x = 0
	y = c
	goto c
z:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	rP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = rP
	rQ = m.G15
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	cb = Fn5202(m, rR, b+8, -2147483647)
	a = m.M
	Fn5183(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	cx = 394
	if cb == ab {
		w = cx
		x = ab
		y = c
		goto c
	}
	Fn5250(m, cb)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kU {
		w = cx
		x = ab
		y = c
		goto c
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kV
	if kV != 0 {
		w = cx
		x = ab
		y = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	w = cx
	x = ab
	y = c
	goto c
fK:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < kS {
		goto z
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = kT
	if kT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	goto z
bK:
	la = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < la {
		goto bx
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lb
	if lb != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bx:
	Fn5183(m, P)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ed {
		ld = ed
		goto fL
	}
	lc = ed + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = lc
	ld = lc
fL:
	rY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= rY {
		goto fM
	}
	le = 0
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	lt = rZ
	ef = le
	eg = le
	eh = ld
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lt
	if 1073741823 < eh {
		goto by
	}
	lu = eh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lu
	if lu != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
by:
	lv = *(*int32)(unsafe.Add(a, uint32(C)))
	if lv <= 1073741823 {
		goto fO
	}
	lw = 0
	c1 = lw
	c2 = b
	c3 = eg
	c4 = 0
	c5 = C
	c6 = h
	c7 = ef
	c8 = lw
	goto bI
fP:
	ac = cC
	bf = Q
	ad = bc
	goto f
bL:
	rX = m.Env.PyList_Append(m, h, Q)
	a = m.M
	if rX == 0 {
		P = Q
		goto L
	}
	goto fP
fM:
	cD = 0
	lf = cD
	cf = cD
	ee = cD
	bI = cD
fQ:
	r0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(r0+ee)))
	lg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lg {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = lg + 1
fR:
	if cf == 0 {
		goto W
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lh {
		goto W
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = li
	if li != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
W:
	lj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lj {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lj + 1
fS:
	r1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	r2 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[111])))
	if be == 0 {
		lp = l0
		goto fT
	}
	lk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lk {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = lk + 1
fU:
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[112])))
	cg = m.Env.PyObject_VectorcallMethod(m, r4, b+12, int32(-2147483646), be)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ll {
		goto bz
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = lm
	if lm != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bz:
	ln = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ln {
		goto bA
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lo
	if lo != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bA:
	if cg != 0 {
		goto fV
	}
	lp = 0
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lp
	cE = 0
	bJ = cE
	bK = bd
	bL = h
	ck = 347
	bM = bI
	bv = C
	az = h
	bN = cE
	aA = cE
	bO = cE
	goto k
fW:
	r7 = *(*int32)(unsafe.Add(a, uint32(h)))
	lt = 0
	ef = cg
	eg = bd
	eh = r7
	goto fN
fX:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ch
	bJ = ch
	bK = bd
	bL = h
	ck = 348
	bM = cg
	bv = C
	az = h
	bN = ch
	aA = ch
	bO = ch
	goto k
fV:
	if bI == 0 {
		goto X
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < lq {
		goto X
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = lr
	if lr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
X:
	r5 = m.Env.PyList_Extend(m, C, cg)
	a = m.M
	if r5 == -1 {
		goto fX
	}
	ls = lf + 1
	r6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if r6 <= ls {
		goto fW
	}
	lf = ls
	cf = bd
	ee = ee + 4
	bI = cg
	goto fQ
fO:
	lx = lv + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = lx
	ly = lx
	lz = ef
	lA = eg
	ei = C
	lB = h
	lC = 0
	goto ag
bG:
	r8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	ez = r8
	mr = bM
	ms = bK
	mt = 0
	eA = bv
	mu = bL
	mv = bN
	mw = bO
	mx = bJ
	goto Z
}
func Fn8092(m *base.Module, l0 int32) int32 {
	a := m.M
	var pr, b, gx, bI, ps, pt, e, gy, gz, es, a2, ae, pu, et, aL, pv int32
	var gA, eu, gB, ev, gC, pw, di, E, F, gD, px, ew, py, bJ, gE, gF int32
	var pz, pA, pB, gG, P, gH, gI, gJ, gK, pC, pD, pE, pF, i, ex, gL int32
	var gM, gN, pG, pH, gO, gP, dj, gQ, pI, ey, dk, gR, pJ, gS, ez, gT int32
	var gU, bK, pK, pL, pM, pN, gV, gW, pO, pP, pQ, dl, gX, dm, gY, eA int32
	var gZ, g0, g1, eB, g2, bL, bM, bN, g3, g4, G, g5, g6, pR, g7, pS int32
	var dn, aM, pT, a3, pU, bO, pV, pW, g8, g9, ha, hb, hc, hd, aN, aO int32
	var aP, he, pX, eC, pY, bP, hf, hg, pZ, p0, p1, hh, Y, p2, p3, eD int32
	var eE, hi, hj, hk, hl, hm, hn, a4, bQ, p4, ho, hp, hq, hr, hs, ht int32
	var do, hu, hv, hw, hx, hy, hz, hA, eF, eG, eH, dp, hB, hC, p5, p6 int32
	var p7, p8, p9, bR, bS, eI, eJ, eK, hD, hE, bT, bU, bV, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, eL, qa, eM, hO, aQ, af, qb, hP, qc, qd int32
	var qe, qf, qg, eN, hQ, eO, hR, qh, hS, eP, hT, qi, qj, eQ, eR, hU int32
	var hV, dq, hW, hX, hY, dr, hZ, h0, h1, h2, h3, h4, h5, qk, eS, ql int32
	var bW, h6, h7, qm, qn, qo, h8, Z, qp, h9, qq, ia, qr, qs, Q, ds int32
	var ib, ic, id, qt, eT, qu, bX, ie, ig, qv, qw, qx, ih, a5, qy, qz int32
	var eU, eV, ii, ij, ik, il, a6, im, bY, in, c, io, ip, iq, ir, is int32
	var it, eW, qA, qB, qC, qD, iu, iv, iw, ix, eX, qE, qF, J, iy, iz int32
	var qG, qH, qI, iA, iB, iC, qJ, eY, dt, iD, g, iE, du, iF, qK, qL int32
	var qM, dv, iG, dw, qN, j, iH, qO, iI, iJ, a7, qP, qQ, iK, iL, iM int32
	var iN, iO, qR, eZ, qS, bZ, iP, iQ, qT, qU, qV, iR, aa, qW, iS, qX int32
	var iT, qY, qZ, R, iU, iV, iW, q0, e0, q1, b0, iX, iY, q2, q3, q4 int32
	var iZ, a8, q5, q6, e1, e2, i0, i1, i2, i3, b1, i4, a9, i5, f, i6 int32
	var i7, i8, i9, ja, jb, e3, jc, jd, q7, q8, q9, ra, je, jf, jg, jh int32
	var e4, rb, rc, K, rd, re, rf, ji, jj, jk, e5, rg, e6, dx, jl, n int32
	var jm, dy, jn, rh, ri, rj, e7, rk, q, k, e8, jo, rl, rm, jp, jq int32
	var dz, jr, rn, e9, dA, js, ro, jt, fa, ju, jv, b2, rp, rq, rr, rs int32
	var fb, jw, jx, jy, rt, ru, rv, dB, jz, dC, jA, fc, jB, jC, fd, jD int32
	var jE, b3, b4, b5, jF, jG, H, jH, jI, rw, jJ, rx, dD, aR, ry, ba int32
	var rz, b6, jK, rA, rB, jL, jM, jN, jO, jP, jQ, ab, ac, ad, fe, rC int32
	var rD, rE, rF, jR, jS, rG, rH, ag, rI, jT, rJ, jU, rK, rL, S, jV int32
	var jW, rM, rN, b7, ff, rO, rP, fg, fh, jX, jY, jZ, j0, fi, j1, b8 int32
	var j2, o, j3, j4, j5, j6, dE, rQ, rR, rS, rT, j7, j8, b9, j9, aS int32
	var ka, rU, rV, ah, rW, kb, rX, kc, rY, rZ, T, kd, ke, r0, r1, ca int32
	var cb, r2, r3, fj, fk, kf, kg, kh, ki, cc, kj, fl, kk, ai, kl, km int32
	var kn, ko, cd, fm, d, kp, kq, r4, r5, r6, r7, kr, ks, kt, r8, r9 int32
	var aj, ku, ce, sa, sb, N, kv, sc, sd, kw, kx, ky, kz, se, fn, dF int32
	var kA, ak, kB, cf, kC, kD, kE, kF, dG, sf, sg, al, sh, kG, si, kH int32
	var sj, sk, U, kI, kJ, sl, sm, cg, fo, kK, kL, kM, kN, kO, kP, kQ int32
	var sn, so, fp, fq, kR, kS, kT, kU, fr, kV, ch, kW, p, kX, kY, kZ int32
	var k0, k1, ci, sp, sq, sr, ss, k2, k3, k4, k5, aT, k6, st, su, am int32
	var sv, k7, sw, k8, sx, sy, V, k9, la, sz, sA, cj, sB, sC, fs, ft int32
	var lb, lc, ld, le, fu, ck, lf, lg, an, lh, li, lj, lk, cl, fv, h int32
	var ll, lm, sD, sE, sF, sG, ln, lo, lp, sH, sI, ao, lq, fw, sJ, sK int32
	var O, lr, sL, sM, ls, lt, lu, cm, sN, dH, fx, lv, ap, lw, fy, lx int32
	var ly, lz, lA, dI, sO, sP, bb, sQ, sR, cn, co, lB, lC, dJ, lD, lE int32
	var lF, L, lG, lH, fz, fA, fB, cp, cq, cr, lI, lJ, lK, lL, lM, lN int32
	var lO, fC, lP, lQ, lR, lS, lT, lU, lV, fD, lW, lX, lY, bc, lZ, cs int32
	var l1, l2, sS, sT, sU, bd, sV, sW, aq, l3, l4, l5, l6, l7, l8, l9 int32
	var ma, mb, mc, md, me, sX, sY, sZ, mf, mg, mh, mi, mj, mk, ml, be int32
	var mm, s0, s1, ar, s2, s3, fE, fF, mn, mo, mp, mq, ct, mr, fG, ms int32
	var mt, mu, mv, cu, cv, dK, fH, fI, mw, mx, s4, s5, s6, s7, s8, my int32
	var W, fJ, fK, mz, fL, fM, fN, fO, fP, fQ, dL, dM, dN, dO, dP, dQ int32
	var fR, fS, aU, mA, s9, cw, ta, tb, tc, td, te, l, mB, mC, mD, tf int32
	var tg, mE, mF, dR, mG, th, fT, dS, mH, ti, mI, fU, mJ, cx, mK, mL int32
	var mM, dT, mN, mO, aV, mP, cy, tj, tk, tl, tm, fV, mQ, mR, mS, tn int32
	var to, tp, dU, mT, dV, mU, fW, mV, mW, mX, fX, mY, cz, cA, cB, mZ int32
	var m0, I, m1, m2, tq, m3, tr, dW, bf, ts, bg, tt, cC, m4, tu, tv int32
	var m5, m6, m7, m8, m9, na, nb, B, C, D, fY, tw, tx, ty, tz, nc int32
	var nd, ne, nf, tA, tB, cD, ng, tC, tD, tE, bh, nh, ni, tF, tG, as int32
	var fZ, nj, nk, tH, tI, tJ, nl, nm, nn, no, np, nq, bi, nr, tK, tL int32
	var at, tM, tN, f0, f1, ns, nt, nu, nv, nw, nx, f2, cE, ny, nz, nA int32
	var f3, f4, f5, nB, nC, tO, tP, tQ, tR, tS, f6, f7, f8, f9, ga, gb int32
	var X, gc, gd, nD, ge, gf, gg, gh, dX, nE, nF, nG, nH, nI, nJ, nK int32
	var nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0 int32
	var n1, n2, n3, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, n4, n5 int32
	var dY, n6, n7, n8, n9, oa, ob, oc, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, od, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, oe, of, og, oh, oi, oj, ok, ol, om, on, oo int32
	var op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var oB, oC, au, av, aw, ax, ay, az, aA, aB, aC, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, oD, oE, c8, c9, da, db, dc, dd, de, df, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO int32
	var oP, oQ, oR, gs, oS, bE, bF, bG, bH, oT, eg, oU, oV, oW, oX, oY int32
	var oZ, aW, eh, ei, ej, ek, el, em, en, eo, o0, o1, o2, o3, o4, o5 int32
	var o6, o7, o8, ep, eq, er, o9, aX, aY, aZ, a0, a1, gt, r, s, t int32
	var u, v, w, x, y, z, A, pa, aD, dg, aE, aF, aG, dh, aH, aI int32
	var aJ, aK, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po int32
	var pp, pq int32
	var gu int64
	var tT, tU, gv, tV, tW, gw float64
	_, _, _, _, _, _, _, _, _, _, _, _ = pN, pQ, p9, qM, qP, rj, rs, rv, s8, tm, tp, tS
	pr = m.G0
	b = pr - 208
	m.G0 = b
	gx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gx {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gx + 1
cn:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	e = m.Env.PyObject_VectorcallMethod(m, pt, b+176, int32(-2147483647), bI)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gy {
		goto ao
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gz
	if gz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ao:
	if e != 0 {
		goto co
	}
	o7 = bI
	o8 = 301
cp:
	ep = 0
	eq = o7
	er = o8
t:
	o9 = 0
	aX = ep
	aY = eq
	aZ = er
	a0 = o9
	a1 = o9
f:
	gt = 0
	r = aX
	s = b
	t = gt
	u = aY
	v = e
	w = aZ
	x = gt
	y = gt
	z = a0
	A = a1
a:
	pa = m.G1
	Fn7921(m, pa+27941, w, pa+2740)
	a = m.M
	aD = r
	dg = s
	aE = t
	aF = u
	aG = v
	dh = 0
	aH = x
	aI = y
	aJ = z
	aK = A
k:
	if aG == 0 {
		goto u
	}
	pb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < pb {
		goto u
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = pc
	if pc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	if aD == 0 {
		goto v
	}
	pd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < pd {
		goto v
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = pe
	if pe != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
v:
	if aK == 0 {
		goto w
	}
	pf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < pf {
		goto w
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = pg
	if pg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
w:
	if aJ == 0 {
		goto x
	}
	ph = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ph {
		goto x
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pi
	if pi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	if aF == 0 {
		goto y
	}
	pj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < pj {
		goto y
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = pk
	if pk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
y:
	if aI == 0 {
		goto z
	}
	pl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pl {
		goto z
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = pm
	if pm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
z:
	if aH == 0 {
		goto A
	}
	pn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < pn {
		goto A
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = po
	if po != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
A:
	if aE == 0 {
		goto B
	}
	pp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < pp {
		goto B
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = pq
	if pq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	m.G0 = dg + 208
	return dh
co:
	es = b + 176 | 4
	a2 = b + 180
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	et = pu
cq:
	aL = *(*int32)(unsafe.Add(a, uint32(et)))
	if aL == 0 {
		goto cr
	}
	pv = m.G5
	if aL != pv {
		goto cs
	}
cr:
	gA = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if gA != 0 {
		et = gA
		goto cq
	}
	eu = 0
	di = eu
	E = eu
	F = eu
ct:
	gD = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[144])))
	ew = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[145])))
	py = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, px, ew, py)
	a = m.M
	if bJ == 0 {
		goto cu
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gE {
		P = bJ
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gE + 1
	P = bJ
ap:
	gH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+52))
	gJ = *(*int32)(unsafe.Add(a, uint32(gH)+56))
	if gJ == 0 {
		goto aq
	}
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	if gK == 0 {
		goto aq
	}
	pC = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, P, e)
	a = m.M
	i = pC
ar:
	if i != 0 {
		goto cv
	}
	ex = 0
	bS = P
	eI = ex
	eJ = ex
	eK = ex
as:
	hD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hD {
		goto at
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hE
	if hE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
at:
	bT = eI
	bU = eJ
	bV = eK
cw:
	if bV == 0 {
		goto C
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hF {
		goto C
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hG
	if hG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
C:
	if bU == 0 {
		goto D
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hH {
		goto D
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hI
	if hI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
D:
	if bT == 0 {
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hJ {
		goto b
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hK
	if hK == 0 {
		hN = bT
		goto au
	}
b:
	eL = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	qa = m.G36
	eM = 0
	hO = 303
	if eL == eM {
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	af = *(*int32)(unsafe.Add(a, uint32(qa)))
	if aQ != af {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = 0
	dq = eL
cy:
	hW = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < hW {
		goto F
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = hX
	if hX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
F:
	hY = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	dr = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = di
	if dr == 0 {
		goto G
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hZ {
		goto G
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = h0
	if h0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
G:
	if F == 0 {
		goto H
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < h1 {
		goto H
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = h2
	if h2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	if E == 0 {
		goto I
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h3 {
		goto I
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h4
	if h4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	h5 = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[144])))
	eS = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[146])))
	ql = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, qk, eS, ql)
	a = m.M
	if bW == 0 {
		goto cz
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < h6 {
		Z = bW
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = h6 + 1
	Z = bW
av:
	qp = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[147])))
	qq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(qq)+72))
	if ia == 0 {
		goto cA
	}
	qr = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, Z, h9)
	a = m.M
	Q = qr
cB:
	if Q != 0 {
		goto cC
	}
	ds = 0
	dL = Z
	dM = 309
	dN = ds
	dO = ds
	dP = ds
	dQ = ds
J:
	fR = 0
	dZ = dL
	d0 = dM
	d1 = fR
	d2 = dN
	d3 = dO
	d4 = dP
	d5 = dQ
	d6 = fR
	d7 = fR
cD:
	oD = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < oD {
		c8 = d0
		c9 = d1
		da = d2
		db = d3
		dc = d4
		dd = d5
		de = d6
		df = d7
		goto K
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = oE
	if oE != 0 {
		c8 = d0
		c9 = d1
		da = d2
		db = d3
		dc = d4
		dd = d5
		de = d6
		df = d7
		goto K
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	c8 = d0
	c9 = d1
	da = d2
	db = d3
	dc = d4
	dd = d5
	de = d6
	df = d7
K:
	if dd == 0 {
		goto cE
	}
	d8 = c9
	d9 = dc
	ea = c8
	eb = da
	ec = dd
	ed = db
	ee = de
	ef = df
cF:
	oF = 0
	oG = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < oG {
		r = d8
		s = b
		t = oF
		u = d9
		v = e
		w = ea
		x = eb
		y = ed
		z = ee
		A = ef
		goto a
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = oH
	if oH == 0 {
		eh = d8
		ei = d9
		ej = ea
		ek = eb
		el = ec
		em = ed
		en = ee
		eo = ef
		goto l
	}
	r = d8
	s = b
	t = oF
	u = d9
	v = e
	w = ea
	x = eb
	y = ed
	z = ee
	A = ef
	goto a
cs:
	gB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gB {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gB + 1
cG:
	ev = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < gC {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = gC + 1
cH:
	pw = m.Env.PyException_GetTraceback(m, aL)
	a = m.M
	di = aL
	E = pw
	F = ev
	goto ct
aw:
	r = o0
	s = b
	t = 0
	u = o1
	v = e
	w = o2
	x = o3
	y = o4
	z = o5
	A = o6
	goto a
l:
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	o0 = eh
	o1 = ei
	o2 = ej
	o3 = ek
	o4 = em
	o5 = en
	o6 = eo
	goto aw
L:
	oT = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	eg = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = di
	if eg == 0 {
		goto M
	}
	oU = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < oU {
		goto M
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = oV
	if oV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
M:
	if F == 0 {
		goto N
	}
	oW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < oW {
		goto N
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = oX
	if oX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	if E == 0 {
		aX = bE
		aY = bI
		aZ = bF
		a0 = bG
		a1 = bH
		goto f
	}
	oY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < oY {
		aX = bE
		aY = bI
		aZ = bF
		a0 = bG
		a1 = bH
		goto f
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = oZ
	aW = 0
	if oZ != 0 {
		r = bE
		s = b
		t = aW
		u = aW
		v = e
		w = bF
		x = aW
		y = aW
		z = bG
		A = bH
		goto a
	}
	eh = bE
	ei = aW
	ej = bF
	ek = aW
	el = E
	em = aW
	en = bG
	eo = bH
	goto l
cu:
	gF = m.Env.PyErr_Occurred(m)
	a = m.M
	if gF == 0 {
		goto cI
	}
	pz = m.G22
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_GivenExceptionMatches(m, gF, pA)
	a = m.M
	if pB == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	gG = Fn7926(m, ew)
	a = m.M
	if gG == 0 {
		goto b
	}
	P = gG
	goto ap
aq:
	if gI == 0 {
		goto cJ
	}
	pD = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	if pD != 0 {
		pE = Fn7924(m, P, e)
		a = m.M
		i = pE
		goto ar
	}
cJ:
	pF = Fn7925(m, P, e)
	a = m.M
	i = pF
	goto ar
au:
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
	goto b
m:
	hL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hL {
		goto b
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hM
	if hM != 0 {
		goto b
	}
	hN = i
	goto au
cv:
	gL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gL {
		goto ax
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gM
	if gM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	gN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	pG = m.G13
	if gN == pG {
		goto cK
	}
	pH = m.G14
	if gN != pH {
		goto cL
	}
	gO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gO != 3 {
		bK = gO
		goto ay
	}
	gP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gQ {
		ey = gP
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = gQ + 1
	pI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ey = pI
cM:
	dk = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < gR {
		gS = ey
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = gR + 1
	pJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gS = pJ
cN:
	ez = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(ez)))
	if gT <= 1073741823 {
		g0 = dj
		g1 = gT
		eB = ez
		g2 = dk
		goto az
	}
	bL = dj
	bM = ez
	bN = dk
aA:
	g3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g3 {
		aN = bL
		aO = bM
		aP = bN
		goto n
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g4
	if g4 == 0 {
		ha = bL
		hb = i
		hc = bM
		hd = bN
		goto aB
	}
	aN = bL
	aO = bM
	aP = bN
n:
	he = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[144])))
	eC = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[148])))
	pY = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, pX, eC, pY)
	a = m.M
	if bP == 0 {
		goto cO
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hf {
		Y = bP
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hf + 1
	Y = bP
aC:
	p2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p3 = m.G12
	if p2 == p3 {
		goto cP
	}
	hm = -2147483644
	hn = es
	a4 = 0
	bQ = Y
cQ:
	p4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = p4
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a4
	ho = Fn7914(m, bQ, hn, hm)
	a = m.M
	if a4 == 0 {
		goto O
	}
	hp = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hp {
		goto O
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hq
	if hq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
O:
	hr = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hr {
		goto aD
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hs
	if hs != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aD:
	if ho == 0 {
		goto P
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	do = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = di
	if do == 0 {
		goto Q
	}
	hu = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < hu {
		goto Q
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = hv
	if hv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
Q:
	if F == 0 {
		goto R
	}
	hw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hw {
		goto R
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hx
	if hx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	hy = 0
	if E == hy {
		goto S
	}
	hz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hz {
		goto S
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hA
	if hA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	eF = 0
	aD = aN
	dg = b
	aE = hy
	aF = eF
	aG = e
	dh = ho
	aH = eF
	aI = eF
	aJ = aO
	aK = aP
	goto k
T:
	hB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hB {
		goto aE
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hC
	if hC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aE:
	p5 = Fn7931(m)
	a = m.M
	if p5 != 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eH
	p6 = m.G1
	p7 = m.G9
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = m.Env.PyErr_Format(m, p8, p6+53039, b+160)
	a = m.M
cR:
	bR = 0
	if aM == bR {
		bT = bR
		bU = bR
		bV = dp
		goto cw
	}
	bS = aM
	eI = bR
	eJ = bR
	eK = dp
	goto as
aB:
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
	aN = ha
	aO = hc
	aP = hd
	goto n
cL:
	G = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if G == 0 {
		goto m
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g5 {
		goto aF
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g6
	if g6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aF:
	pR = m.G1
	g7 = 0
	pS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(pS)+112))
	aM = m.T0[dn].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if aM != 0 {
		goto cS
	}
	eG = 0
	eH = pR + 27635
	dp = g7
	goto T
az:
	*(*int32)(unsafe.Add(a, uint32(eB))) = g1 + 1
	bL = g0
	bM = eB
	bN = g2
	goto aA
cT:
	dl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gX {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gX + 1
cU:
	dm = *(*int32)(unsafe.Add(a, uint32(i)+20))
	gY = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gY {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gY + 1
cV:
	eA = *(*int32)(unsafe.Add(a, uint32(i)+24))
	gZ = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741824 <= gZ {
		bL = dl
		bM = eA
		bN = dm
		goto aA
	}
	g0 = dl
	g1 = gZ
	eB = eA
	g2 = dm
	goto az
ay:
	if bK < 4 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 3
	pK = m.G1
	pL = m.G9
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = m.Env.PyErr_Format(m, pM, pK+124945, b+128)
	a = m.M
	goto m
cK:
	gU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gU == 3 {
		goto cT
	}
	bK = gU
	goto ay
cW:
	if bK < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bK
	gV = m.G1
	if bK == 1 {
		goto cX
	}
	gW = 27635
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gV + gW
	pO = m.G9
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = m.Env.PyErr_Format(m, pP, gV+53039, b+144)
	a = m.M
	goto m
cX:
	gW = 125320
	goto cY
cS:
	pT = m.G1
	a3 = m.T0[dn].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if a3 == 0 {
		eG = 1
		eH = pT + 125320
		dp = g7
		goto T
	}
	pU = m.G1
	bO = m.T0[dn].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if bO == 0 {
		eG = 2
		eH = pU + 27635
		dp = a3
		goto T
	}
	pV = m.T0[dn].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	pW = Fn8074(m, pV, 3)
	a = m.M
	if !(0 <= pW) {
		bS = aM
		eI = G
		eJ = bO
		eK = a3
		goto as
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < g8 {
		aN = aM
		aO = bO
		aP = a3
		goto n
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = g9
	if g9 != 0 {
		aN = aM
		aO = bO
		aP = a3
		goto n
	}
	ha = aM
	hb = G
	hc = bO
	hd = a3
	goto aB
P:
	bE = aN
	bF = 307
	bG = aO
	bH = aP
	goto L
cO:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		goto cZ
	}
	pZ = m.G22
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = m.Env.PyErr_GivenExceptionMatches(m, hg, p0)
	a = m.M
	if p1 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	hh = Fn7926(m, eC)
	a = m.M
	if hh == 0 {
		goto P
	}
	Y = hh
	goto aC
cP:
	eD = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < hi {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = hi + 1
c0:
	hj = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < hj {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = hj + 1
c1:
	hk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hk {
		goto aG
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hl
	if hl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aG:
	hm = 5
	hn = b + 176
	a4 = eE
	bQ = eD
	goto cQ
E:
	oS = 0
	bE = oS
	bF = hO
	bG = eM
	bH = oS
	goto L
cx:
	qb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(qb)+84))
	if hP&67108864 == 0 {
		goto c2
	}
	qc = Fn8064(m, aQ, af)
	a = m.M
	eQ = qc
aH:
	eR = 0
	if eQ == eR {
		bE = eR
		bF = hO
		bG = eM
		bH = eR
		goto L
	}
aI:
	hU = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = hV
	if hU == hV {
		goto F
	}
	dq = hU
	goto cy
c2:
	qd = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+84))
	if -1 < qe {
		goto o
	}
	if -1 < hP {
		goto o
	}
	qf = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if qf&1073741824 == 0 {
		goto o
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if qg&64 == 0 {
		goto o
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aQ)+172))
	if eN == 0 {
		goto c3
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	if hQ < 1 {
		goto E
	}
	eO = eN + 16
	hR = hQ
c4:
	qh = *(*int32)(unsafe.Add(a, uint32(eO)))
	if qh == af {
		goto aI
	}
	hS = hR + -1
	if hS == 0 {
		goto E
	}
	eO = eO + 4
	hR = hS
	goto c4
o:
	qj = m.Env.PyErr_GivenExceptionMatches(m, aQ, af)
	a = m.M
	eQ = qj
	goto aH
c3:
	eP = aQ
c5:
	if eP == 0 {
		goto c6
	}
	hT = *(*int32)(unsafe.Add(a, uint32(eP)+128))
	if hT != af {
		eP = hT
		goto c5
	}
	goto aI
c6:
	qi = m.G24
	eQ = base.B2i32(af == qi)
	goto aH
aJ:
	gs = 0
	aX = oQ
	aY = gs
	aZ = oR
	a0 = gs
	a1 = gs
	goto f
aK:
	oQ = 0
	oR = 309
	goto aJ
cz:
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 == 0 {
		goto c7
	}
	qm = m.G22
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = m.Env.PyErr_GivenExceptionMatches(m, h7, qn)
	a = m.M
	if qo == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c7:
	h8 = Fn7926(m, eS)
	a = m.M
	if h8 == 0 {
		goto aK
	}
	Z = h8
	goto av
cA:
	qs = m.Env.PyObject_GetAttr(m, Z, h9)
	a = m.M
	Q = qs
	goto cB
aL:
	r = oI
	s = b
	t = oJ
	u = oN
	v = e
	w = oK
	x = oL
	y = oM
	z = oO
	A = oP
	goto a
cE:
	oI = c9
	oJ = 0
	oK = c8
	oL = da
	oM = db
	oN = dc
	oO = de
	oP = df
	goto aL
c:
	if au == 0 {
		c8 = av
		c9 = aw
		da = ax
		db = ay
		dc = az
		dd = aA
		de = aB
		df = aC
		goto K
	}
	dZ = au
	d0 = av
	d1 = aw
	d2 = ax
	d3 = ay
	d4 = az
	d5 = aA
	d6 = aB
	d7 = aC
	goto cD
p:
	oB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < oB {
		au = bu
		av = bv
		aw = bw
		ax = bx
		ay = bz
		az = bA
		aA = bB
		aB = bC
		aC = bD
		goto c
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = oC
	if oC != 0 {
		au = bu
		av = bv
		aw = bw
		ax = bx
		ay = bz
		az = bA
		aA = bB
		aB = bC
		aC = bD
		goto c
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	au = bu
	av = bv
	aw = bw
	ax = bx
	ay = bz
	az = bA
	aA = bB
	aB = bC
	aC = bD
	goto c
q:
	if c2 == 0 {
		au = cY
		av = cZ
		aw = c0
		ax = c1
		ay = c3
		az = c4
		aA = c5
		aB = c6
		aC = c7
		goto c
	}
	bu = cY
	bv = cZ
	bw = c0
	bx = c1
	by = c2
	bz = c3
	bA = c4
	bB = c5
	bC = c6
	bD = c7
	goto p
aM:
	cY = os
	cZ = ot
	c0 = or
	c1 = ou
	c2 = ov
	c3 = ow
	c4 = oz
	c5 = oA
	c6 = oy
	c7 = ox
	goto q
aN:
	m.Env.X_Py_Dealloc(m, oq)
	a = m.M
	or = og
	os = oh
	ot = oi
	ou = oj
	ov = ok
	ow = ol
	ox = om
	oy = on
	oz = op
	oA = oo
	goto aM
r:
	oe = *(*int32)(unsafe.Add(a, uint32(bt)))
	if oe <= 1073741823 {
		goto c8
	}
	cY = bj
	cZ = bk
	c0 = bl
	c1 = bm
	c2 = bn
	c3 = bo
	c4 = bs
	c5 = br
	c6 = bq
	c7 = bp
	goto q
U:
	od = 0
	bj = od
	bk = gi
	bl = gj
	bm = gk
	bn = gl
	bo = gm
	bp = gn
	bq = gp
	br = od
	bs = gq
	bt = gr
	goto r
g:
	gi = cQ
	gj = cR
	gk = cS
	gl = 0
	gm = cT
	gn = cU
	gp = cV
	gq = cW
	gr = cX
	goto U
aO:
	oc = 0
	cQ = n6
	cR = n7
	cS = oc
	cT = oc
	cU = n8
	cV = n9
	cW = oa
	cX = ob
	goto g
aP:
	dY = 0
	n6 = 309
	n7 = dY
	n8 = dY
	n9 = dY
	oa = dY
	ob = Q
	goto aO
V:
	n4 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if n4 <= 1073741823 {
		goto c9
	}
	or = cF
	os = cG
	ot = cH
	ou = cJ
	ov = cK
	ow = cL
	ox = cM
	oy = cN
	oz = cO
	oA = cI
	goto aM
aQ:
	n3 = 0
	cF = n3
	cG = nU
	cH = nV
	cI = nW
	cJ = nX
	cK = nY
	cL = nZ
	cM = n3
	cN = n0
	cO = n1
	cP = n2
	goto V
aR:
	nU = nM
	nV = nN
	nW = nO
	nX = nP
	nY = nQ
	nZ = nR
	n0 = 0
	n1 = nS
	n2 = nT
	goto aQ
aS:
	nM = nE
	nN = nG
	nO = nH
	nP = nI
	nQ = nJ
	nR = nK
	nS = nF
	nT = nL
	goto aR
W:
	dX = 0
	nE = dX
	nF = ge
	nG = gf
	nH = gg
	nI = dX
	nJ = dX
	nK = dX
	nL = gh
	goto aS
X:
	nD = 0
	nE = nD
	nF = c
	nG = gc
	nH = gd
	nI = j
	nJ = nD
	nK = g
	nL = l
	goto aS
aT:
	X = 0
	if gb == X {
		au = f6
		av = f8
		aw = X
		ax = f9
		ay = ga
		az = f7
		aA = X
		aB = X
		aC = X
		goto c
	}
	bj = f6
	bk = f8
	bl = X
	bm = f9
	bn = X
	bo = ga
	bp = X
	bq = X
	br = X
	bs = f7
	bt = gb
	goto r
Y:
	nB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nB {
		goto aU
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nC
	if nC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aU:
	tO = Fn7931(m)
	a = m.M
	if tO != 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f5
	tP = m.G1
	tQ = m.G9
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tS = m.Env.PyErr_Format(m, tR, tP+53039, b+112)
	a = m.M
da:
	f6 = bf
	f7 = c
	f8 = 312
	f9 = j
	ga = g
	gb = f4
	goto aT
h:
	fY = 0
	Fn7887(m, fY)
	a = m.M
	Fn7887(m, fY)
	a = m.M
	Fn7887(m, fY)
	a = m.M
	tw = m.G18
	if j == tw {
		goto aV
	}
	tx = m.G17
	if j == tx {
		goto aV
	}
	ty = m.G5
	if j != ty {
		goto db
	}
aV:
	tz = m.G18
	ne = base.B2i32(j == tz)
dc:
	if ne == 0 {
		goto dd
	}
	nf = 314
	tA = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[149])))
	cD = Fn7913(m, j, tB, 2)
	a = m.M
	if cD == 0 {
		o0 = B
		o1 = c
		o2 = nf
		o3 = j
		o4 = g
		o5 = C
		o6 = D
		goto aw
	}
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ng
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = tD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cD
	tE = m.G26
	bh = Fn7914(m, tE, b+180, -2147483646)
	a = m.M
	nh = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < nh {
		goto aW
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ni
	if ni != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aW:
	if bh == 0 {
		r = B
		s = b
		t = ng
		u = c
		v = e
		w = nf
		x = j
		y = g
		z = C
		A = D
		goto a
	}
	tF = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[151])))
	as = Fn8094(m, bh, tG, 255)
	a = m.M
	if as != 0 {
		goto de
	}
	fZ = 0
	cF = B
	cG = fZ
	cH = 314
	cI = fZ
	cJ = j
	cK = fZ
	cL = g
	cM = D
	cN = C
	cO = c
	cP = bh
	goto V
aX:
	m.Env.X_Py_Dealloc(m, m9)
	a = m.M
	B = m8
	C = na
	D = nb
	goto h
df:
	m1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < m1 {
		goto aY
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = m2
	if m2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aY:
	tq = m.G1
	m3 = 0
	tr = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(tr)+112))
	bf = m.T0[dW].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if bf != 0 {
		goto dg
	}
	f3 = 0
	f4 = m3
	f5 = tq + 27635
	goto Y
aZ:
	gc = 312
	gd = 0
	goto X
dh:
	I = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if I != 0 {
		goto df
	}
	goto aZ
Z:
	mZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mZ {
		B = cz
		C = cA
		D = cB
		goto h
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = m0
	if m0 == 0 {
		m8 = cz
		m9 = l
		na = cA
		nb = cB
		goto aX
	}
	B = cz
	C = cA
	D = cB
	goto h
a0:
	*(*int32)(unsafe.Add(a, uint32(fX))) = mX + 1
	cz = mW
	cA = fX
	cB = mY
	goto Z
di:
	dU = *(*int32)(unsafe.Add(a, uint32(l)+16))
	mT = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < mT {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = mT + 1
dj:
	dV = *(*int32)(unsafe.Add(a, uint32(l)+20))
	mU = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < mU {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = mU + 1
dk:
	fW = *(*int32)(unsafe.Add(a, uint32(l)+24))
	mV = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741824 <= mV {
		cz = dU
		cA = fW
		cB = dV
		goto Z
	}
	mW = dU
	mX = mV
	fX = fW
	mY = dV
	goto a0
a1:
	if cy < 4 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	tj = m.G1
	tk = m.G9
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	tm = m.Env.PyErr_Format(m, tl, tj+124945, b+80)
	a = m.M
	goto aZ
dm:
	mP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if mP == 3 {
		goto di
	}
	cy = mP
	goto a1
aa:
	mK = 312
	mL = m.G1
	Fn7921(m, mL+33647, mK, mL+2740)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if mM <= 1073741823 {
		goto dn
	}
	dT = 0
	r = dT
	s = b
	t = dT
	u = c
	v = e
	w = mK
	x = j
	y = g
	z = dT
	A = dT
	goto a
a2:
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = g
	mA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mA {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = mA + 1
do:
	s9 = m.G2
	cw = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[152])))
	tb = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[153])))
	tc = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[154])))
	td = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[155])))
	te = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[156])))
	l = Fn8067(m, ta, s9+4293, tb, aU, tc, td, te)
	a = m.M
	if l == 0 {
		cx = aU
		goto aa
	}
	mB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mB {
		goto a3
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mC
	if mC != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a3:
	mD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	tf = m.G13
	if mD == tf {
		goto dm
	}
	tg = m.G14
	if mD != tg {
		goto dh
	}
	mE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if mE != 3 {
		cy = mE
		goto a1
	}
	mF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < mG {
		fT = mF
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = mG + 1
	th = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fT = th
dp:
	dS = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < mH {
		mI = fT
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = mH + 1
	ti = *(*int32)(unsafe.Add(a, uint32(l)+12))
	mI = ti
dq:
	fU = *(*int32)(unsafe.Add(a, uint32(mI)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(fU)))
	if mJ <= 1073741823 {
		mW = dR
		mX = mJ
		fX = fU
		mY = dS
		goto a0
	}
	cz = dR
	cA = fU
	cB = dS
	goto Z
ab:
	ep = fS
	eq = c
	er = 319
	goto t
cC:
	ib = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ib {
		goto a4
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ic
	if ic != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a4:
	id = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[144])))
	eT = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[157])))
	qu = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, qt, eT, qu)
	a = m.M
	if bX == 0 {
		goto dr
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ie {
		a5 = bX
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ie + 1
	a5 = bX
a5:
	qy = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	qz = m.G12
	if qy == qz {
		goto ds
	}
	a6 = 0
	im = a2
	bY = Q
	in = -2147483646
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6
	c = Fn7914(m, bY, im, in)
	a = m.M
	if a6 == 0 {
		goto ac
	}
	io = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < io {
		goto ac
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ip
	if ip != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ac:
	iq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iq {
		goto a6
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ir
	if ir != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a6:
	is = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < is {
		goto a7
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = it
	if it != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
a7:
	eW = 0
	if c != 0 {
		goto du
	}
	oQ = eW
	oR = 309
	goto aJ
dr:
	ig = m.Env.PyErr_Occurred(m)
	a = m.M
	if ig == 0 {
		goto dv
	}
	qv = m.G22
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	qx = m.Env.PyErr_GivenExceptionMatches(m, ig, qw)
	a = m.M
	if qx == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dv:
	ih = Fn7926(m, eT)
	a = m.M
	if ih == 0 {
		goto aP
	}
	a5 = ih
	goto a5
ds:
	eU = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < ii {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = ii + 1
dw:
	ij = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < ij {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = ij + 1
dx:
	ik = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ik {
		goto a8
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = il
	if il != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a8:
	a6 = eV
	im = b + 176
	bY = eU
	in = 3
	goto dt
du:
	qA = m.G18
	if c == qA {
		goto a9
	}
	qB = m.G17
	if c == qB {
		goto a9
	}
	qC = m.G5
	if c != qC {
		goto dy
	}
a9:
	qD = m.G18
	iw = base.B2i32(c == qD)
dz:
	if iw == 0 {
		goto dA
	}
	ix = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ix {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ix + 1
dB:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eX
	qE = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	J = m.Env.PyObject_VectorcallMethod(m, qF, b+176, int32(-2147483647), eX)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iy {
		goto ba
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iz
	if iz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ba:
	if J != 0 {
		goto dC
	}
	ep = eX
	eq = c
	er = 311
	goto t
bb:
	fQ = 0
	dL = R
	dM = 319
	dN = fQ
	dO = fQ
	dP = c
	dQ = fQ
	goto J
ad:
	aX = fN
	aY = f
	aZ = fO
	a0 = 0
	a1 = fP
	goto f
ae:
	fN = fL
	fO = fM
	fP = 0
	goto ad
af:
	mz = 0
	cQ = fJ
	cR = fK
	cS = q
	cT = n
	cU = mz
	cV = mz
	cW = f
	cX = k
	goto g
ag:
	mw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < mw {
		goto bc
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mx
	if mx != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bc:
	s4 = Fn7931(m)
	a = m.M
	if s4 != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fH
	s5 = m.G1
	s6 = m.G9
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = m.Env.PyErr_Format(m, s7, s5+53039, b+48)
	a = m.M
dD:
	my = 322
	W = 0
	if aR == W {
		au = dK
		av = my
		aw = W
		ax = q
		ay = n
		az = f
		aA = W
		aB = W
		aC = W
		goto c
	}
	cF = W
	cG = dK
	cH = my
	cI = W
	cJ = q
	cK = W
	cL = n
	cM = W
	cN = W
	cO = f
	cP = aR
	goto V
i:
	oI = ac
	oJ = cu
	oK = cv
	oL = q
	oM = n
	oN = f
	oO = ab
	oP = ad
	goto aL
ah:
	mm = 327
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[148])))
	ar = Fn7908(m, s1)
	a = m.M
	if ar == 0 {
		cu = be
		cv = mm
		goto i
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	s3 = m.G12
	if s2 == s3 {
		goto dE
	}
	ct = ar
	mr = es
	fG = 0
	ms = -2147483644
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fG
	mt = Fn7914(m, ct, mr, ms)
	a = m.M
	Fn7887(m, fG)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < mu {
		goto bd
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = mv
	if mv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bd:
	if mt == 0 {
		cu = be
		cv = mm
		goto i
	}
	Fn7887(m, 0)
	a = m.M
	aD = ac
	dg = b
	aE = be
	aF = f
	aG = e
	dh = mt
	aH = q
	aI = n
	aJ = ab
	aK = ad
	goto k
dG:
	mj = m.G5
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	if 1073741823 < mk {
		be = mj
		goto ah
	}
	ml = m.G5
	*(*int32)(unsafe.Add(a, uint32(ml))) = mk + 1
	be = ml
	goto ah
dH:
	md = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < md {
		goto be
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = me
	if me != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
be:
	sX = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	sY = m.G10
	if sX != sY {
		goto dI
	}
	tT = *(*float64)(unsafe.Add(a, uint32(aq)+8))
	gv = tT
dJ:
	if base.F64_ne(gv, float64(-1)) != 0 {
		goto bf
	}
	sZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if sZ == 0 {
		goto bf
	}
	mf = 0
	bu = mf
	bv = 324
	bw = ac
	bx = q
	by = aq
	bz = n
	bA = f
	bB = mf
	bC = ab
	bD = ad
	goto p
bg:
	mc = 0
	bj = l3
	bk = l4
	bl = l5
	bm = l6
	bn = mc
	bo = l7
	bp = l8
	bq = l9
	br = mc
	bs = ma
	bt = mb
	goto r
bh:
	if l1 == 0 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = q
	l2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l2
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = sT
	sU = m.G26
	bd = Fn7914(m, sU, b+180, -2147483646)
	a = m.M
	if bd != 0 {
		goto dK
	}
	cu = l2
	cv = 324
	goto i
bi:
	cs = 0
	nM = cs
	nN = 329
	nO = cs
	nP = cs
	nQ = cs
	nR = cs
	nS = f
	nT = lZ
	goto aR
bj:
	fN = 0
	fO = 329
	fP = dE
	goto ad
bk:
	bc = 0
	bu = bc
	bv = lW
	bw = lX
	bx = bc
	by = lY
	bz = bc
	bA = d
	bB = bc
	bC = bc
	bD = bc
	goto p
bl:
	fD = 0
	bu = lP
	bv = lQ
	bw = lR
	bx = fD
	by = lS
	bz = fD
	bA = lT
	bB = fD
	bC = lU
	bD = lV
	goto p
bm:
	fC = 0
	aD = fC
	dg = b
	aE = lK
	aF = lL
	aG = e
	dh = lM
	aH = lN
	aI = lO
	aJ = fC
	aK = fC
	goto k
bn:
	ge = d
	gf = 333
	gg = 0
	gh = lJ
	goto W
j:
	lI = 0
	aX = lI
	aY = cp
	aZ = cq
	a0 = lI
	a1 = cr
	goto f
dy:
	iu = 0
	iv = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if iu <= iv {
		iw = iv
		goto dz
	}
	cp = c
	cq = 310
	cr = iu
	goto j
dA:
	iO = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[144])))
	eZ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[146])))
	qS = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, qR, eZ, qS)
	a = m.M
	if bZ == 0 {
		goto dL
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iP {
		aa = bZ
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iP + 1
	aa = bZ
bo:
	qW = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[147])))
	qX = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(qX)+72))
	if iT == 0 {
		goto dM
	}
	qY = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, aa, iS)
	a = m.M
	R = qY
dN:
	if R != 0 {
		goto dO
	}
	ge = c
	gf = 319
	gg = 0
	gh = aa
	goto W
dC:
	qG = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qH = m.G14
	if qG != qH {
		goto bp
	}
	qI = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, J)
	a = m.M
	if qI == 0 {
		goto bp
	}
	iA = *(*int32)(unsafe.Add(a, uint32(J)))
	if iA <= 1073741823 {
		goto dP
	}
	g = J
ai:
	iE = 0
	du = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if iE < du {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = du
	iF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iF + 27635
	qK = m.G9
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	qM = m.Env.PyErr_Format(m, qL, iF+53039, b+64)
	a = m.M
	dv = 0
	cQ = 311
	cR = iE
	cS = dv
	cT = dv
	cU = dv
	cV = dv
	cW = c
	cX = g
	goto g
bq:
	if 1073741823 < eY {
		g = dt
		goto ai
	}
	iD = eY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iD
	if iD != 0 {
		g = dt
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = dt
	goto ai
bp:
	iC = m.Env.PySequence_List(m, J)
	a = m.M
	if iC != 0 {
		goto dR
	}
	ge = c
	gf = 311
	gg = 0
	gh = J
	goto W
dP:
	iB = iA + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = iB
	eY = iB
	dt = J
	goto bq
dR:
	qJ = *(*int32)(unsafe.Add(a, uint32(J)))
	eY = qJ
	dt = iC
	goto bq
dQ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = du + -1
	iG = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[159])))
	qN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = *(*int32)(unsafe.Add(a, uint32(qN+du<<2+-4)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[160])))
	if iH < 1 {
		goto dS
	}
	qO = *(*int32)(unsafe.Add(a, uint32(dw)+16))
	if qO == 24 {
		iI = m.G1
		iJ = iH + -1
		*(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[160]))) = iJ
		a7 = *(*int32)(unsafe.Add(a, uint32(iI+1023236+iJ<<2)+3376))
		gu = 0
		*(*int64)(unsafe.Add(a, uint32(a7)+16)) = gu
		*(*int64)(unsafe.Add(a, uint32(a7)+8)) = gu
		*(*int64)(unsafe.Add(a, uint32(a7))) = gu
		qP = m.Env.PyObject_Init(m, a7, dw)
		a = m.M
		m.Env.PyObject_GC_Track(m, a7)
		a = m.M
		aU = a7
		goto a2
	}
dS:
	qQ = *(*int32)(unsafe.Add(a, uint32(dw)+152))
	iK = m.T0[qQ].(func(*base.Module, int32, int32) int32)(m, dw, 0)
	a = m.M
	if iK != 0 {
		aU = iK
		goto a2
	}
	iL = m.G5
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < iM {
		cx = iL
		goto aa
	}
	iN = m.G5
	*(*int32)(unsafe.Add(a, uint32(iN))) = iM + 1
	cx = iN
	goto aa
dL:
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto dT
	}
	qT = m.G22
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	qV = m.Env.PyErr_GivenExceptionMatches(m, iQ, qU)
	a = m.M
	if qV == 0 {
		fS = eW
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dT:
	iR = Fn7926(m, eZ)
	a = m.M
	if iR == 0 {
		fS = eW
		goto ab
	}
	aa = iR
	goto bo
dM:
	qZ = m.Env.PyObject_GetAttr(m, aa, iS)
	a = m.M
	R = qZ
	goto dN
dO:
	iU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iU {
		goto br
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iV
	if iV != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
br:
	iW = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[144])))
	e0 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[161])))
	q1 = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, q0, e0, q1)
	a = m.M
	if b0 == 0 {
		goto dU
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iX {
		a8 = b0
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = iX + 1
	a8 = b0
bs:
	q5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	q6 = m.G12
	if q5 == q6 {
		goto dV
	}
	b1 = R
	i4 = a2
	a9 = 0
	i5 = -2147483646
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a9
	f = Fn7914(m, b1, i4, i5)
	a = m.M
	if a9 == 0 {
		goto aj
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < i6 {
		goto aj
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = i7
	if i7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aj:
	i8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < i8 {
		goto bt
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = i9
	if i9 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bt:
	ja = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ja {
		goto bu
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jb
	if jb != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bu:
	e3 = 0
	if f == e3 {
		fS = e3
		goto ab
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jc {
		goto bv
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jd
	if jd != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bv:
	q7 = m.G18
	if f == q7 {
		goto bw
	}
	q8 = m.G17
	if f == q8 {
		goto bw
	}
	q9 = m.G5
	if f != q9 {
		goto dX
	}
bw:
	ra = m.G18
	jg = base.B2i32(f == ra)
dY:
	if jg == 0 {
		goto dZ
	}
	jh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jh {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = jh + 1
d0:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[158])))
	K = m.Env.PyObject_VectorcallMethod(m, rc, b+176, int32(-2147483647), e4)
	a = m.M
	Fn7887(m, f)
	a = m.M
	if K != 0 {
		goto d1
	}
	fL = e4
	fM = 321
	goto ae
dU:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto d2
	}
	q2 = m.G22
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_GivenExceptionMatches(m, iY, q3)
	a = m.M
	if q4 == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	iZ = Fn7926(m, e0)
	a = m.M
	if iZ == 0 {
		goto bb
	}
	a8 = iZ
	goto bs
dV:
	e1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < i0 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = i0 + 1
d3:
	i1 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < i1 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = i1 + 1
d4:
	i2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i2 {
		goto bx
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = i3
	if i3 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bx:
	b1 = e1
	i4 = b + 176
	a9 = e2
	i5 = 3
	goto dW
dX:
	je = 0
	jf = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if je <= jf {
		jg = jf
		goto dY
	}
	fN = 0
	fO = 320
	fP = je
	goto ad
dZ:
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[146])))
	ag = Fn7908(m, rH)
	a = m.M
	if ag != 0 {
		goto d5
	}
	fL = e3
	fM = 329
	goto ae
d1:
	rd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	re = m.G14
	if rd != re {
		goto by
	}
	rf = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, K)
	a = m.M
	if rf == 0 {
		goto by
	}
	ji = *(*int32)(unsafe.Add(a, uint32(K)))
	if ji <= 1073741823 {
		goto d6
	}
	n = K
ak:
	jm = 0
	dy = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jm < dy {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dy
	jn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jn + 27635
	rh = m.G9
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = m.Env.PyErr_Format(m, ri, jn+53039, b)
	a = m.M
	e7 = 0
	dL = n
	dM = 321
	dN = e7
	dO = e7
	dP = f
	dQ = e7
	goto J
bz:
	if 1073741823 < e6 {
		n = dx
		goto ak
	}
	jl = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jl
	if jl != 0 {
		n = dx
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	n = dx
	goto ak
by:
	jk = m.Env.PySequence_List(m, K)
	a = m.M
	if jk != 0 {
		goto d8
	}
	e5 = 0
	n6 = 321
	n7 = e5
	n8 = e5
	n9 = e5
	oa = f
	ob = K
	goto aO
d6:
	jj = ji + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = jj
	e6 = jj
	dx = K
	goto bz
d8:
	rg = *(*int32)(unsafe.Add(a, uint32(K)))
	e6 = rg
	dx = jk
	goto bz
d7:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dy + -1
	rk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	q = *(*int32)(unsafe.Add(a, uint32(rk+dy<<2+-4)))
	k = Fn8093(m, n)
	a = m.M
	if k == 0 {
		e8 = 0
		r = jm
		s = b
		t = e8
		u = f
		v = e
		w = 322
		x = q
		y = n
		z = e8
		A = e8
		goto a
	}
	jo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	rl = m.G13
	if jo == rl {
		goto d9
	}
	rm = m.G14
	if jo != rm {
		goto ea
	}
	jp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jp != 3 {
		b2 = jp
		goto bA
	}
	jq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < jr {
		e9 = jq
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = jr + 1
	rn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e9 = rn
eb:
	dA = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	js = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < js {
		jt = e9
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = js + 1
	ro = *(*int32)(unsafe.Add(a, uint32(k)+12))
	jt = ro
ec:
	fa = *(*int32)(unsafe.Add(a, uint32(jt)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(fa)))
	if ju <= 1073741823 {
		jC = ju
		fd = fa
		jD = dz
		jE = dA
		goto bB
	}
	b3 = fa
	b4 = dz
	b5 = dA
bC:
	jF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jF {
		ab = b3
		ac = b4
		ad = b5
		goto s
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jG
	if jG == 0 {
		jN = k
		jO = b3
		jP = b4
		jQ = b5
		goto bD
	}
	ab = b3
	ac = b4
	ad = b5
s:
	fe = 0
	Fn7887(m, fe)
	a = m.M
	Fn7887(m, fe)
	a = m.M
	Fn7887(m, fe)
	a = m.M
	rC = m.G18
	if q == rC {
		goto bE
	}
	rD = m.G17
	if q == rD {
		goto bE
	}
	rE = m.G5
	if q != rE {
		goto ed
	}
bE:
	rF = m.G18
	l1 = base.B2i32(q == rF)
	goto bh
bD:
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
	ab = jO
	ac = jP
	ad = jQ
	goto s
ee:
	jH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jH {
		goto bF
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jI
	if jI != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bF:
	rw = m.G1
	jJ = 0
	rx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(rx)+112))
	aR = m.T0[dD].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if aR != 0 {
		goto ef
	}
	dK = jJ
	fH = rw + 27635
	fI = 0
	goto ag
bG:
	fJ = 322
	fK = 0
	goto af
ea:
	H = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if H != 0 {
		goto ee
	}
	goto bG
bB:
	*(*int32)(unsafe.Add(a, uint32(fd))) = jC + 1
	b3 = fd
	b4 = jD
	b5 = jE
	goto bC
eg:
	dB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	jz = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < jz {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = jz + 1
eh:
	dC = *(*int32)(unsafe.Add(a, uint32(k)+20))
	jA = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < jA {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = jA + 1
ei:
	fc = *(*int32)(unsafe.Add(a, uint32(k)+24))
	jB = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741824 <= jB {
		b3 = fc
		b4 = dB
		b5 = dC
		goto bC
	}
	jC = jB
	fd = fc
	jD = dB
	jE = dC
	goto bB
bA:
	if b2 < 4 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	rp = m.G1
	rq = m.G9
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	rs = m.Env.PyErr_Format(m, rr, rp+124945, b+16)
	a = m.M
	goto bG
d9:
	jv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jv == 3 {
		goto eg
	}
	b2 = jv
	goto bA
ej:
	fb = 0
	jw = 322
	if b2 < fb {
		fJ = jw
		fK = fb
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b2
	jx = m.G1
	if b2 == 1 {
		goto ek
	}
	jy = 27635
el:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jx + jy
	rt = m.G9
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	rv = m.Env.PyErr_Format(m, ru, jx+53039, b+32)
	a = m.M
	fJ = jw
	fK = fb
	goto af
ek:
	jy = 125320
	goto el
ef:
	ry = m.G1
	ba = m.T0[dD].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if ba == 0 {
		dK = jJ
		fH = ry + 125320
		fI = 1
		goto ag
	}
	rz = m.G1
	b6 = m.T0[dD].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if b6 == 0 {
		dK = ba
		fH = rz + 27635
		fI = 2
		goto ag
	}
	jK = 0
	rA = m.T0[dD].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	rB = Fn8074(m, rA, 3)
	a = m.M
	if !(jK <= rB) {
		nU = ba
		nV = 322
		nW = H
		nX = q
		nY = b6
		nZ = n
		n0 = jK
		n1 = f
		n2 = aR
		goto aQ
	}
	jL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jL {
		ab = b6
		ac = aR
		ad = ba
		goto s
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jM
	if jM != 0 {
		ab = b6
		ac = aR
		ad = ba
		goto s
	}
	jN = H
	jO = b6
	jP = aR
	jQ = ba
	goto bD
ed:
	jR = 0
	jS = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if jR <= jS {
		l1 = jS
		goto bh
	}
	cu = jR
	cv = 323
	goto i
d5:
	rI = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[147])))
	rJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(rJ)+72))
	if jU == 0 {
		goto em
	}
	rK = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, ag, jT)
	a = m.M
	S = rK
en:
	if S == 0 {
		lZ = ag
		goto bi
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jV {
		goto bH
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jW
	if jW != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bH:
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[162])))
	b7 = Fn7908(m, rN)
	a = m.M
	if b7 != 0 {
		goto eo
	}
	ff = 0
	kK = ff
	kL = f
	kM = 329
	kN = S
	kO = ff
	kP = ff
ep:
	kQ = 0
	d8 = kK
	d9 = kL
	ea = kM
	eb = kQ
	ec = kN
	ed = kQ
	ee = kO
	ef = kP
	goto cF
em:
	rL = m.Env.PyObject_GetAttr(m, ag, jT)
	a = m.M
	S = rL
	goto en
eq:
	sn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	so = m.G12
	if sn == so {
		goto er
	}
	fr = 0
	kV = a2
	ch = U
	kW = -2147483646
es:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cg
	p = Fn7914(m, ch, kV, kW)
	a = m.M
	Fn7887(m, fr)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kX {
		goto bI
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kY
	if kY != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bI:
	kZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kZ {
		goto bJ
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = k0
	if k0 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bJ:
	k1 = 333
	ci = 0
	if p == ci {
		cp = d
		cq = k1
		cr = ci
		goto j
	}
	sp = m.G18
	if p == sp {
		goto bK
	}
	sq = m.G17
	if p == sq {
		goto bK
	}
	sr = m.G5
	if p != sr {
		goto et
	}
bK:
	ss = m.G18
	k5 = base.B2i32(p == ss)
eu:
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if k5 != 0 {
		goto ev
	}
	if 1073741823 < aT {
		goto bL
	}
	k6 = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = k6
	if k6 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bL:
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[146])))
	am = Fn7908(m, su)
	a = m.M
	if am == 0 {
		cp = d
		cq = k1
		cr = ci
		goto j
	}
	sv = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[147])))
	sw = *(*int32)(unsafe.Add(a, uint32(am)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(sw)+72))
	if k8 == 0 {
		goto ew
	}
	sx = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, am, k7)
	a = m.M
	V = sx
ex:
	if V == 0 {
		lJ = am
		goto bn
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < k9 {
		goto bM
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = la
	if la != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bM:
	sz = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[163])))
	cj = Fn7908(m, sA)
	a = m.M
	if cj != 0 {
		goto ey
	}
	lW = 333
	lX = 0
	lY = V
	goto bk
eo:
	rO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	rP = m.G12
	if rO == rP {
		goto ez
	}
	fi = 0
	j1 = a2
	b8 = S
	j2 = -2147483646
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b7
	o = Fn7914(m, b8, j1, j2)
	a = m.M
	Fn7887(m, fi)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < j3 {
		goto bN
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = j4
	if j4 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bN:
	j5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < j5 {
		goto bO
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = j6
	if j6 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bO:
	dE = 0
	if o == dE {
		goto bj
	}
	rQ = m.G18
	if o == rQ {
		goto bP
	}
	rR = m.G17
	if o == rR {
		goto bP
	}
	rS = m.G5
	if o != rS {
		goto eB
	}
bP:
	rT = m.G18
	j9 = base.B2i32(o == rT)
eC:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if j9 != 0 {
		goto eD
	}
	if 1073741823 < aS {
		goto bQ
	}
	ka = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ka
	if ka != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bQ:
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[146])))
	ah = Fn7908(m, rV)
	a = m.M
	if ah == 0 {
		goto bj
	}
	rW = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[147])))
	rX = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(rX)+72))
	if kc == 0 {
		goto eE
	}
	rY = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, ah, kb)
	a = m.M
	T = rY
eF:
	if T == 0 {
		lZ = ah
		goto bi
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kd {
		goto bR
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ke
	if ke != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bR:
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[164])))
	ca = Fn7908(m, r1)
	a = m.M
	if ca != 0 {
		goto eG
	}
	cb = 0
	cQ = 329
	cR = cb
	cS = cb
	cT = cb
	cU = cb
	cV = cb
	cW = f
	cX = T
	goto g
ez:
	fg = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(S)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < jX {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = jX + 1
eH:
	jY = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < jY {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = jY + 1
eI:
	jZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jZ {
		goto bS
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = j0
	if j0 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bS:
	fi = fh
	j1 = b + 176
	b8 = fg
	j2 = 3
	goto eA
eB:
	j7 = 0
	j8 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if j7 <= j8 {
		j9 = j8
		goto eC
	}
	b9 = 0
	au = o
	av = 329
	aw = j7
	ax = b9
	ay = b9
	az = f
	aA = b9
	aB = b9
	aC = b9
	goto c
d:
	kp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kp {
		goto bT
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kq
	if kq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bT:
	r4 = m.G18
	if d == r4 {
		goto bU
	}
	r5 = m.G17
	if d == r5 {
		goto bU
	}
	r6 = m.G5
	if d != r6 {
		goto eJ
	}
bU:
	r7 = m.G18
	kt = base.B2i32(d == r7)
eK:
	if kt == 0 {
		goto eL
	}
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[148])))
	aj = Fn7908(m, r9)
	a = m.M
	if aj != 0 {
		goto eM
	}
	cp = d
	cq = 331
	cr = dE
	goto j
bV:
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	d = fm
	goto d
eE:
	rZ = m.Env.PyObject_GetAttr(m, ah, kb)
	a = m.M
	T = rZ
	goto eF
eD:
	if 1073741823 < aS {
		d = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aS + 1
	if aS == 1073741823 {
		d = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS == 0 {
		fm = o
		goto bV
	}
	d = o
	goto d
eG:
	r2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	r3 = m.G12
	if r2 == r3 {
		goto eN
	}
	cc = T
	kj = a2
	fl = 0
	kk = -2147483646
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ca
	ai = Fn7914(m, cc, kj, kk)
	a = m.M
	Fn7887(m, fl)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kl {
		goto bW
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = km
	if km != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bW:
	kn = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < kn {
		goto bX
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ko
	if ko != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bX:
	if ai != 0 {
		goto eP
	}
	fL = 0
	fM = 329
	goto ae
eN:
	fj = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(T)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < kf {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = kf + 1
eQ:
	kg = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < kg {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = kg + 1
eR:
	kh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kh {
		goto bY
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ki
	if ki != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bY:
	cc = fj
	kj = b + 176
	fl = fk
	kk = 3
	goto eO
eP:
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cd {
		d = ai
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cd + 1
	if cd == 1073741823 {
		d = ai
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cd
	if cd != 0 {
		d = ai
		goto d
	}
	fm = ai
	goto bV
eJ:
	kr = 0
	ks = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if kr <= ks {
		kt = ks
		goto eK
	}
	ep = kr
	eq = d
	er = 330
	goto t
eL:
	sf = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[146])))
	al = Fn7908(m, sg)
	a = m.M
	if al != 0 {
		goto eS
	}
	cp = d
	cq = 333
	cr = dE
	goto j
eM:
	ku = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ku {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ku + 1
eT:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[158])))
	N = m.Env.PyObject_VectorcallMethod(m, sb, b+176, int32(-2147483647), ce)
	a = m.M
	Fn7887(m, d)
	a = m.M
	kv = 331
	if N == ce {
		lW = kv
		lX = ce
		lY = aj
		goto bk
	}
	sc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	sd = m.G13
	if sc != sd {
		goto eU
	}
	kw = *(*int32)(unsafe.Add(a, uint32(N)))
	if kw <= 1073741823 {
		goto eV
	}
	ak = N
al:
	kB = Fn7960(m, aj, ak)
	a = m.M
	if kB != 0 {
		goto eW
	}
	cf = 0
	gi = 331
	gj = cf
	gk = cf
	gl = aj
	gm = cf
	gn = cf
	gp = cf
	gq = d
	gr = ak
	goto U
bZ:
	if 1073741823 < fn {
		ak = dF
		goto al
	}
	kA = fn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kA
	if kA != 0 {
		ak = dF
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ak = dF
	goto al
eU:
	ky = m.Env.PySequence_Tuple(m, N)
	a = m.M
	if ky != 0 {
		goto eX
	}
	kz = 0
	lP = N
	lQ = kv
	lR = ce
	lS = aj
	lT = d
	lU = kz
	lV = kz
	goto bl
eV:
	kx = kw + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = kx
	fn = kx
	dF = N
	goto bZ
eX:
	se = *(*int32)(unsafe.Add(a, uint32(N)))
	fn = se
	dF = ky
	goto bZ
eW:
	kC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kC {
		goto b0
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kD
	if kD != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
b0:
	kE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kE {
		goto b1
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kF
	if kF != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b1:
	dG = 0
	Fn7887(m, dG)
	a = m.M
	lK = dG
	lL = d
	lM = kB
	lN = dG
	lO = dG
	goto bm
eS:
	sh = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[147])))
	si = *(*int32)(unsafe.Add(a, uint32(al)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(si)+72))
	if kH == 0 {
		goto eY
	}
	sj = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, al, kG)
	a = m.M
	U = sj
eZ:
	if U == 0 {
		lJ = al
		goto bn
	}
	kI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kI {
		goto b2
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kJ
	if kJ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b2:
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[165])))
	cg = Fn7908(m, sm)
	a = m.M
	if cg != 0 {
		goto eq
	}
	fo = 0
	kK = fo
	kL = d
	kM = 333
	kN = U
	kO = fo
	kP = fo
	goto ep
eY:
	sk = m.Env.PyObject_GetAttr(m, al, kG)
	a = m.M
	U = sk
	goto eZ
er:
	fp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(U)+12))
	kR = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < kR {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = kR + 1
e0:
	kS = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < kS {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = kS + 1
e1:
	kT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kT {
		goto b3
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kU
	if kU != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b3:
	fr = fq
	kV = b + 176
	ch = fp
	kW = 3
	goto es
et:
	k2 = 0
	k3 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if k2 <= k3 {
		k5 = k3
		goto eu
	}
	k4 = 0
	f6 = k2
	f7 = d
	f8 = 333
	f9 = k4
	ga = k4
	gb = p
	goto aT
e:
	ll = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ll {
		goto b4
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lm
	if lm != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b4:
	sD = m.G18
	if h == sD {
		goto b5
	}
	sE = m.G17
	if h == sE {
		goto b5
	}
	sF = m.G5
	if h != sF {
		goto e2
	}
b5:
	sG = m.G18
	lp = base.B2i32(h == sG)
e3:
	if lp == 0 {
		goto e4
	}
	sH = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[166])))
	ao = Fn7908(m, sI)
	a = m.M
	if ao != 0 {
		goto e5
	}
	fz = 0
	fA = 335
	fB = ci
b6:
	aX = fz
	aY = h
	aZ = fA
	a0 = 0
	a1 = fB
	goto f
b7:
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	h = fv
	goto e
ew:
	sy = m.Env.PyObject_GetAttr(m, am, k7)
	a = m.M
	V = sy
	goto ex
ev:
	if 1073741823 < aT {
		h = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT + 1
	if aT == 1073741823 {
		h = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT == 0 {
		fv = p
		goto b7
	}
	h = p
	goto e
ey:
	sB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	sC = m.G12
	if sB == sC {
		goto e6
	}
	fu = 0
	ck = V
	lf = a2
	lg = -2147483646
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cj
	an = Fn7914(m, ck, lf, lg)
	a = m.M
	Fn7887(m, fu)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lh {
		goto b8
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = li
	if li != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b8:
	lj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lj {
		goto b9
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = lk
	if lk != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
b9:
	if an != 0 {
		goto e8
	}
	o7 = d
	o8 = 333
	goto cp
e6:
	fs = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(V)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < lb {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = lb + 1
e9:
	lc = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < lc {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = lc + 1
fa:
	ld = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ld {
		goto ca
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = le
	if le != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ca:
	fu = ft
	ck = fs
	lf = b + 176
	lg = 3
	goto e7
e8:
	cl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cl {
		h = an
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cl + 1
	if cl == 1073741823 {
		h = an
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cl
	if cl != 0 {
		h = an
		goto e
	}
	fv = an
	goto b7
cb:
	fz = lG
	fA = lH
	fB = 0
	goto b6
e2:
	ln = 0
	lo = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ln <= lo {
		lp = lo
		goto e3
	}
	lG = ln
	lH = 334
	goto cb
e4:
	sO = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[167])))
	bb = Fn7908(m, sP)
	a = m.M
	if bb != 0 {
		goto fb
	}
	fz = 0
	fA = 337
	fB = ci
	goto b6
e5:
	lq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lq {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lq + 1
fc:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[158])))
	O = m.Env.PyObject_VectorcallMethod(m, sK, b+176, int32(-2147483647), fw)
	a = m.M
	Fn7887(m, h)
	a = m.M
	if O == 0 {
		lr = 0
		dL = ao
		dM = 335
		dN = lr
		dO = lr
		dP = h
		dQ = fw
		goto J
	}
	sL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	sM = m.G13
	if sL != sM {
		goto fd
	}
	ls = *(*int32)(unsafe.Add(a, uint32(O)))
	if ls <= 1073741823 {
		goto fe
	}
	ap = O
am:
	lw = Fn7960(m, ao, ap)
	a = m.M
	if lw != 0 {
		goto ff
	}
	fy = 0
	lP = ao
	lQ = 335
	lR = fy
	lS = ap
	lT = h
	lU = fy
	lV = fy
	goto bl
cc:
	if 1073741823 < fx {
		ap = dH
		goto am
	}
	lv = fx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lv
	if lv != 0 {
		ap = dH
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ap = dH
	goto am
fd:
	lu = m.Env.PySequence_Tuple(m, O)
	a = m.M
	if lu != 0 {
		goto fg
	}
	cm = 0
	l3 = ao
	l4 = 335
	l5 = cm
	l6 = cm
	l7 = cm
	l8 = cm
	l9 = cm
	ma = h
	mb = O
	goto bg
fe:
	lt = ls + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = lt
	dH = O
	fx = lt
	goto cc
fg:
	sN = *(*int32)(unsafe.Add(a, uint32(O)))
	dH = lu
	fx = sN
	goto cc
ff:
	lx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < lx {
		goto cd
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ly
	if ly != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cd:
	lz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lz {
		goto ce
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lA
	if lA != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ce:
	dI = 0
	Fn7887(m, dI)
	a = m.M
	lK = dI
	lL = h
	lM = lw
	lN = dI
	lO = dI
	goto bm
fb:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[168])))
	cn = Fn7960(m, bb, sR)
	a = m.M
	if cn == 0 {
		co = 0
		cQ = 337
		cR = co
		cS = co
		cT = co
		cU = co
		cV = co
		cW = h
		cX = bb
		goto g
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lB {
		goto cf
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lC
	if lC != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cf:
	dJ = 0
	Fn7959(m, cn, dJ, dJ, dJ)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(cn)))
	if !(lD <= 1073741823) {
		lG = dJ
		lH = 337
		goto cb
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = lE
	lF = 337
	L = 0
	if lE == L {
		eh = L
		ei = h
		ej = lF
		ek = L
		el = cn
		em = L
		en = L
		eo = L
		goto l
	}
	r = L
	s = b
	t = L
	u = h
	v = e
	w = lF
	x = L
	y = L
	z = L
	A = L
	goto a
dK:
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[151])))
	aq = Fn8094(m, bd, sW, 255)
	a = m.M
	if aq != 0 {
		goto dH
	}
	l3 = 0
	l4 = 324
	l5 = ac
	l6 = q
	l7 = n
	l8 = ad
	l9 = ab
	ma = f
	mb = bd
	goto bg
dI:
	tU = m.Env.PyFloat_AsDouble(m, aq)
	a = m.M
	gv = tU
	goto dJ
bf:
	mg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mg {
		goto cg
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = mh
	if mh != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cg:
	mi = m.Env.PyFloat_FromDouble(m, gv)
	a = m.M
	if mi != 0 {
		be = mi
		goto ah
	}
	cu = 0
	cv = 324
	goto i
dE:
	fE = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	mn = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < mn {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = mn + 1
fh:
	mo = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < mo {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = mo + 1
fi:
	mp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mp {
		goto ch
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mq
	if mq != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ch:
	ct = fE
	mr = b + 176
	fG = fF
	ms = 5
	goto dF
dn:
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = mN
	mO = 312
	aV = 0
	if mN != 0 {
		r = aV
		s = b
		t = aV
		u = c
		v = e
		w = mO
		x = j
		y = g
		z = aV
		A = aV
		goto a
	}
	eh = aV
	ei = c
	ej = mO
	ek = j
	el = cx
	em = g
	en = aV
	eo = aV
	goto l
dl:
	fV = 0
	mQ = 312
	if cy < fV {
		gc = mQ
		gd = fV
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	mR = m.G1
	if cy == 1 {
		goto fj
	}
	mS = 27635
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mR + mS
	tn = m.G9
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = m.Env.PyErr_Format(m, to, mR+53039, b+96)
	a = m.M
	gc = mQ
	gd = fV
	goto X
fj:
	mS = 125320
	goto fk
dg:
	ts = m.G1
	bg = m.T0[dW].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if bg == 0 {
		f3 = 1
		f4 = m3
		f5 = ts + 125320
		goto Y
	}
	tt = m.G1
	cC = m.T0[dW].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if cC == 0 {
		f3 = 2
		f4 = bg
		f5 = tt + 27635
		goto Y
	}
	m4 = 0
	tu = m.T0[dW].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	tv = Fn8074(m, tu, 3)
	a = m.M
	if !(m4 <= tv) {
		m5 = 0
		bj = bf
		bk = 312
		bl = m4
		bm = j
		bn = cC
		bo = g
		bp = m5
		bq = m5
		br = I
		bs = c
		bt = bg
		goto r
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < m6 {
		B = bf
		C = cC
		D = bg
		goto h
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = m7
	if m7 != 0 {
		B = bf
		C = cC
		D = bg
		goto h
	}
	m8 = bf
	m9 = I
	na = cC
	nb = bg
	goto aX
db:
	nc = 0
	nd = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if nc <= nd {
		ne = nd
		goto dc
	}
	r = B
	s = b
	t = nc
	u = c
	v = e
	w = 313
	x = j
	y = g
	z = C
	A = D
	goto a
an:
	nr = 317
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[148])))
	at = Fn7908(m, tL)
	a = m.M
	if at == 0 {
		r = B
		s = b
		t = bi
		u = c
		v = e
		w = nr
		x = j
		y = g
		z = C
		A = D
		goto a
	}
	tM = *(*int32)(unsafe.Add(a, uint32(at)+4))
	tN = m.G12
	if tM == tN {
		goto fl
	}
	nw = -2147483644
	nx = es
	f2 = 0
	cE = at
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f2
	ny = Fn7914(m, cE, nx, nw)
	a = m.M
	Fn7887(m, f2)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < nz {
		goto ci
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = nA
	if nA != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
ci:
	if ny == 0 {
		r = B
		s = b
		t = bi
		u = c
		v = e
		w = nr
		x = j
		y = g
		z = C
		A = D
		goto a
	}
	Fn7887(m, 0)
	a = m.M
	aD = B
	dg = b
	aE = bi
	aF = c
	aG = e
	dh = ny
	aH = j
	aI = g
	aJ = C
	aK = D
	goto k
dd:
	no = m.G5
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < np {
		bi = no
		goto an
	}
	nq = m.G5
	*(*int32)(unsafe.Add(a, uint32(nq))) = np + 1
	bi = nq
	goto an
de:
	nj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < nj {
		goto cj
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = nk
	if nk != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cj:
	tH = *(*int32)(unsafe.Add(a, uint32(as)+4))
	tI = m.G10
	if tH != tI {
		goto fn
	}
	tV = *(*float64)(unsafe.Add(a, uint32(as)+8))
	gw = tV
fo:
	if base.F64_ne(gw, float64(-1)) != 0 {
		goto ck
	}
	tJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if tJ == 0 {
		goto ck
	}
	gi = 314
	gj = B
	gk = j
	gl = 0
	gm = g
	gn = D
	gp = C
	gq = c
	gr = as
	goto U
fn:
	tW = m.Env.PyFloat_AsDouble(m, as)
	a = m.M
	gw = tW
	goto fo
ck:
	nl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < nl {
		goto cl
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = nm
	if nm != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cl:
	nn = m.Env.PyFloat_FromDouble(m, gw)
	a = m.M
	if nn != 0 {
		bi = nn
		goto an
	}
	r = B
	s = b
	t = 0
	u = c
	v = e
	w = 314
	x = j
	y = g
	z = C
	A = D
	goto a
fl:
	f0 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	ns = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < ns {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = ns + 1
fp:
	nt = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < nt {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = nt + 1
fq:
	nu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < nu {
		goto cm
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = nv
	if nv != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cm:
	nw = 5
	nx = b + 176
	f2 = f1
	cE = f0
	goto fm
c9:
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = n5
	if n5 != 0 {
		cY = cG
		cZ = cH
		c0 = cF
		c1 = cJ
		c2 = cK
		c3 = cL
		c4 = cO
		c5 = cI
		c6 = cN
		c7 = cM
		goto q
	}
	og = cF
	oh = cG
	oi = cH
	oj = cJ
	ok = cK
	ol = cL
	om = cM
	on = cN
	oo = cI
	op = cO
	oq = cP
	goto aN
c8:
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = of
	if of != 0 {
		cY = bj
		cZ = bk
		c0 = bl
		c1 = bm
		c2 = bn
		c3 = bo
		c4 = bs
		c5 = br
		c6 = bq
		c7 = bp
		goto q
	}
	og = bl
	oh = bj
	oi = bk
	oj = bm
	ok = bn
	ol = bo
	om = bp
	on = bq
	oo = br
	op = bs
	oq = bt
	goto aN
}
func Fn10472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, cU, b, cV, as, at, aR, cW, cX, A, X, cY, cZ, c0, Y, aS int32
	var c, c1, aT, aU, aV, Z, c2, c3, c4, aW, aX, au, aa, c5, av, B int32
	var c6, aY, aw, aZ, ax, a0, c7, F, g, h, a1, c8, a2, a3, c9, da int32
	var d, a4, a5, db, dc, dd, de, a6, a7, a8, a9, ay, ba, bb, df, dg int32
	var dh, di, dj, dk, dl, i, bc, dm, dn, do, bd, be, az, dp, dq, dr int32
	var bf, bg, bh, bi, bj, bk, bl, bm, ds, aA, dt, P, bn, bo, du, dv int32
	var dw, bp, aB, q, Q, dx, dy, ab, ac, bq, br, bs, bt, G, bu, R int32
	var bv, dz, dA, f, bw, bx, by, bz, bA, bB, bC, bD, dB, dC, dD, dE int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, aC, bN, dF, dG, r, dH, dI int32
	var ad, aD, bO, bP, bQ, bR, bS, H, aE, bT, bU, dJ, s, bV, I, bW int32
	var bX, bY, bZ, b0, b1, ae, b2, b3, af, ag, b4, aF, aG, b5, ah, ai int32
	var b6, b7, e, t, b8, dK, C, u, dL, b9, dM, dN, dO, dP, dQ, aH int32
	var ca, cb, aI, dR, cc, aJ, cd, dS, dT, aK, aj, dU, aL, dV, S, ce int32
	var cf, dW, dX, dY, cg, j, dZ, d0, aM, aN, ch, ci, cj, ck, J, D int32
	var cl, cm, cn, d1, E, co, T, cp, cq, cr, cs, ct, cu, ak, aO, aP int32
	var cv, cw, v, w, K, L, N, cx, al, cy, cz, cA, cB, U, cC, cD int32
	var k, l, n, o, am, cE, cF, x, y, z, V, an, cG, cH, ao, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, p, ap, cR, cS, cT, W int32
	var d2 int64
	var d3, d4, d5, aq, d6, d7, d8, ar, O float64
	_, _, _ = c0, c4, dj
	aQ = 0
	cU = m.G0
	b = cU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	cV = m.G1
	d2 = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d2
	if l3 == aQ {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto b
	}
	if as == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z + 85656
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z + 125320
	c2 = m.G15
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Z+124861, b+16)
	a = m.M
b:
	cT = m.G1
	Fn10282(m, cT+85638, 299, cT+2765)
	a = m.M
	W = 0
f:
	m.G0 = b + 96
	return W
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ap == 0 {
		W = p
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cR {
		W = p
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cS
	if cS != 0 {
		W = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	W = p
	goto f
af:
	au = b + 76
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	av = c5
ag:
	B = *(*int32)(unsafe.Add(a, uint32(av)))
	if B == 0 {
		goto ah
	}
	c6 = m.G5
	if B != c6 {
		goto ai
	}
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aY != 0 {
		av = aY
		goto ag
	}
	aw = 0
	F = aw
	g = aw
	h = aw
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+87)))
	if c8&16 == 0 {
		az = a1
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
ak:
	a3 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	d = m.Env.PyObject_VectorcallMethod(m, da, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if d != 0 {
		goto al
	}
	e = 306
d:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	dK = m.G9
	if b8 == t {
		v = t
		w = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	u = *(*int32)(unsafe.Add(a, uint32(dK)))
	if C == u {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dL)+84))
	if b9&67108864 == 0 {
		goto am
	}
	dM = Fn10430(m, C, u)
	a = m.M
	aK = dM
D:
	if aK == 0 {
		v = t
		w = e
		goto a
	}
i:
	aj = m.G1
	Fn10282(m, aj+85638, e, aj+2765)
	a = m.M
	Fn10427(m, aa, b+92, b+88, b+84)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[172])))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[173])))
	dV = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aL, dV)
	a = m.M
	if S == 0 {
		goto an
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		j = S
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ce + 1
	j = S
E:
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d0 = m.G12
	if dZ == d0 {
		goto ao
	}
	J = j
	D = 0
	cl = au
	cm = -2147483648
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	cn = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d1
	E = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[175])))
	if E != 0 {
		goto aq
	}
	K = D
	L = J
	N = 311
F:
	cx = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = F
	if al == 0 {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto j
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cz
	if cz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cA {
		goto k
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	if cB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	U = 0
	if h == U {
		k = U
		l = K
		n = L
		o = N
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		k = U
		l = K
		n = L
		o = N
		goto e
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		k = U
		l = K
		n = L
		o = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = U
	l = K
	n = L
	o = N
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		x = k
		y = l
		z = n
		V = o
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cE {
		x = k
		y = l
		z = n
		V = o
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cF
	if cF != 0 {
		x = k
		y = l
		z = n
		V = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	x = k
	y = l
	z = n
	V = o
g:
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if an == 0 {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cH
	if cH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cI {
		goto m
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ
	if cJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		goto n
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cL
	if cL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if z == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	cQ = m.G1
	Fn10282(m, cQ+85638, V, cQ+2765)
	a = m.M
	p = 0
	goto c
ar:
	if A == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c1 = m.G5
	if c != c1 {
		goto af
	}
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		p = aT
		goto c
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	p = aV
	goto c
z:
	if l2 != 1 {
		goto ae
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	c = Y
	goto q
A:
	cW = m.G1
	cX = Fn10416(m, l3, l1+l2<<2, b+72, b+68, l2, as, cW+85656)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cX < 0 {
		goto ar
	}
	if l2 != 0 {
		c = A
		goto q
	}
	if A != 0 {
		c = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 85656
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X + 125320
	cY = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, X+124861, b+48)
	a = m.M
	goto b
ad:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aR + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	goto A
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ + 1
au:
	ax = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a0 + 1
av:
	c7 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	F = B
	g = ax
	h = c7
	goto aj
G:
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b6 {
		e = ai
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7
	if b7 != 0 {
		e = ai
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = ai
	goto d
r:
	if g == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if F == 0 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto u
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	bm = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[172])))
	aA = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[176])))
	dt = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aA, dt)
	a = m.M
	if P == bl {
		goto aw
	}
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bn + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	q = P
ay:
	Q = m.Env.PyFloat_FromDouble(m, O)
	a = m.M
	if Q != 0 {
		goto az
	}
	af = 0
	ag = 313
v:
	b4 = 0
	k = b4
	l = af
	n = b4
	o = ag
	goto e
B:
	dp = m.G10
	if az != dp {
		goto aA
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ar = d6
H:
	if base.F64_ne(ar, float64(-1)) != 0 {
		O = ar
		goto r
	}
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		O = float64(-1)
		goto r
	}
	e = 309
	goto d
al:
	db = m.G18
	if d == db {
		goto I
	}
	dc = m.G17
	if d == dc {
		goto I
	}
	dd = m.G5
	if d != dd {
		goto aB
	}
I:
	de = m.G18
	a7 = base.B2i32(d == de)
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a7 == 0 {
		az = ay
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if ba == 0 {
		goto aD
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if bb != 0 {
		goto aE
	}
aD:
	df = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	dg = m.G1
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+65850, b)
	a = m.M
	e = 307
	goto d
aB:
	a6 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto aC
	}
	ah = d
	ai = 306
	goto G
aE:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[177])))
	i = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, dl)
	a = m.M
	if i == 0 {
		e = 307
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dm = m.G10
	if bc != dm {
		goto aF
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	aq = d3
K:
	if base.F64_ne(aq, float64(-1)) != 0 {
		goto L
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto L
	}
	ah = i
	ai = 307
	goto G
aF:
	dn = m.G26
	if bc == dn {
		d4 = m.Env.PyLong_AsDouble(m, i)
		a = m.M
		aq = d4
		goto K
	}
	d5 = Fn10465(m, i)
	a = m.M
	aq = d5
	goto K
L:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto M
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	O = base.F64_div(aq, float64(100))
	goto r
aA:
	dq = m.G26
	if az == dq {
		d7 = m.Env.PyLong_AsDouble(m, c)
		a = m.M
		ar = d7
		goto H
	}
	d8 = Fn10465(m, c)
	a = m.M
	ar = d8
	goto H
w:
	b5 = 0
	x = aF
	y = b5
	z = b5
	V = aG
	goto g
aG:
	dB = m.G18
	if f == dB {
		goto N
	}
	dC = m.G17
	if f == dC {
		goto N
	}
	dD = m.G5
	if f != dD {
		goto aH
	}
N:
	dE = m.G18
	bG = base.B2i32(f == dE)
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	if bG == bJ {
		goto aJ
	}
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		p = bK
		goto c
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	p = bM
	goto c
P:
	aF = bD
	aG = 313
	goto w
aw:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto Q
	}
	du = m.G22
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bo, dv)
	a = m.M
	if dw != 0 {
		goto aK
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	bD = bp
	goto P
Q:
	aB = Fn10285(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	if aB != 0 {
		q = aB
		goto ay
	}
	aF = 0
	aG = 313
	goto w
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
az:
	dx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dy = m.G12
	if dx == dy {
		goto aL
	}
	G = 0
	bu = -2147483646
	R = q
	bv = au
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	f = Fn10275(m, R, bv, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	if G == 0 {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto x
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < by {
		goto R
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bz
	if bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bA {
		goto S
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bB
	if bB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	if f != 0 {
		goto aG
	}
	bD = bC
	goto P
aL:
	ab = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bq {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bq + 1
aN:
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < br {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = br + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto T
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	G = ab
	bu = 3
	R = ac
	bv = b + 72
	goto aM
aH:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bE <= bF {
		bG = bF
		goto aI
	}
	af = bE
	ag = 313
	goto v
aJ:
	if base.F64_ge(O, float64(0)) == 0 {
		goto U
	}
	if base.F64_le(O, float64(1)) == 0 {
		goto U
	}
	aC = m.Env.PyFloat_FromDouble(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if aC != 0 {
		p = aC
		goto c
	}
	af = 0
	ag = 316
	goto v
U:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[173])))
	r = Fn10268(m, dG)
	a = m.M
	if r == 0 {
		aF = bN
		aG = 318
		goto w
	}
	dH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dI = m.G12
	if dH == dI {
		goto aP
	}
	bS = -2147483648
	H = r
	aE = 0
	bT = au
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	bU = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dJ
	s = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	if s != 0 {
		goto aR
	}
	b0 = H
aS:
	b1 = 0
	k = b0
	l = b1
	n = b1
	o = 318
	goto e
aP:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	aD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO + 1
aT:
	bP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bP + 1
aU:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		goto V
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	bS = 1
	H = aD
	aE = ad
	bT = b + 72
	goto aQ
aV:
	ae = 0
	Fn10320(m, I, ae, ae, ae)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	af = ae
	ag = 318
	goto v
aR:
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bV {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bV + 1
aW:
	I = m.Env.PyObject_Vectorcall(m, H, bT, bS, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	Fn10248(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto X
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto Y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	if I != 0 {
		goto aV
	}
	b0 = 0
	goto aS
a:
	K = 0
	L = v
	N = w
	goto F
am:
	dN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+84))
	if -1 < dO {
		goto h
	}
	if -1 < b9 {
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if dP&1073741824 == 0 {
		goto h
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if dQ&64 == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if aH == 0 {
		goto aX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if ca < 1 {
		v = t
		w = e
		goto a
	}
	cb = ca
	aI = aH + 16
aY:
	dR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dR == u {
		goto i
	}
	cc = cb + -1
	if cc == 0 {
		v = t
		w = e
		goto a
	}
	cb = cc
	aI = aI + 4
	goto aY
h:
	dT = m.Env.PyErr_GivenExceptionMatches(m, C, u)
	a = m.M
	aK = dT
	goto D
aX:
	aJ = C
aZ:
	if aJ == 0 {
		goto a0
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	if cd != u {
		aJ = cd
		goto aZ
	}
	goto i
a0:
	dS = m.G24
	aK = base.B2i32(u == dS)
	goto D
Z:
	v = t
	w = 311
	goto a
an:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto a1
	}
	dW = m.G22
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, cf, dX)
	a = m.M
	if dY == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	cg = Fn10285(m, aL)
	a = m.M
	if cg == 0 {
		goto Z
	}
	j = cg
	goto E
ao:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ch {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ch + 1
a2:
	ci = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ci {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ci + 1
a3:
	cj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	J = aM
	D = aN
	cl = b + 72
	cm = 1
	goto ap
aq:
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = co + 1
a4:
	T = m.Env.PyObject_Vectorcall(m, J, cl, cm, E)
	a = m.M
	if D == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	cr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cr {
		goto ab
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cs
	if cs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	ct = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ct {
		goto ac
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cu
	if cu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	ak = 0
	if T == 0 {
		K = 0
		L = ak
		N = 311
		goto F
	}
	aO = 0
	Fn10320(m, T, aO, aO, aO)
	a = m.M
	aP = 311
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		v = ak
		w = aP
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		v = ak
		w = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	v = ak
	w = aP
	goto a
}
func Fn11216(m *base.Module, l0 int32) int32 {
	a := m.M
	var kI, b, kJ, dT, kK, kL, kM, dU, dV, ct, cN, dW, dX, dY, dZ, d0 int32
	var d1, cO, kN, kO, kP, kQ, cP, d2, cQ, d3, kR, d4, cR, kS, d5, kT int32
	var d6, d7, d8, d9, ea, eb, ec, cS, W, bz, ed, ee, cT, kU, kV, a8 int32
	var cu, aN, kW, kX, ef, eg, kY, eh, ei, cU, bA, kZ, k0, cV, cv, cW int32
	var cX, cw, cx, cY, cZ, cy, c0, k1, k2, ej, ek, cz, k3, cA, el, em int32
	var k4, en, eo, c1, cB, ep, k5, eq, er, c2, c3, es, et, eu, ev, ew int32
	var c4, ex, ey, k6, k7, k8, ez, k9, eA, la, lb, eB, bB, eC, eD, eE int32
	var eF, lc, ld, c5, le, lf, lg, eG, eH, eI, lh, li, lj, lk, c6, ll int32
	var lm, ln, lo, c7, lp, lq, eJ, lr, ls, ao, c8, lt, lu, lv, lw, lx int32
	var ly, lz, lA, lB, c9, a9, eK, eL, lC, lD, lE, eM, eN, ap, lF, lG int32
	var lH, lI, lJ, lK, lL, ba, aG, lM, lN, lO, lP, lQ, lR, da, eO, bb int32
	var lS, lT, lU, eP, eQ, eR, eS, eT, eU, lV, eV, lW, aO, eW, lX, eX int32
	var bc, eY, lY, lZ, l1, eZ, e0, e1, e2, e3, l2, bC, l3, aP, e4, l4 int32
	var e5, bd, e6, l5, l6, l7, e7, e8, e9, fa, l8, l9, aj, ma, mb, mc int32
	var md, fb, fc, fd, fe, ff, fg, fh, me, mf, aQ, fi, mg, fj, be, fk int32
	var mh, mi, mj, fl, fm, fn, fo, fp, mk, ml, aR, fq, mm, fr, bf, fs int32
	var mn, mo, mp, ft, fu, fv, fw, fx, mq, mr, aS, fy, ms, fz, bg, fA int32
	var mt, mu, mv, fB, fC, fD, fE, fF, mw, mx, aT, fG, my, fH, bh, fI int32
	var mz, mA, mB, fJ, fK, fL, fM, mC, mD, ak, bi, bD, mE, mF, aU, mG int32
	var bj, aV, aW, aX, aY, bk, fN, fO, fP, fQ, mH, bl, fR, fS, bm, fT int32
	var fU, fV, fW, db, fX, mI, mJ, mK, fY, fZ, mL, mM, bn, N, f0, f1 int32
	var f2, H, f3, f4, f5, dc, al, S, f6, f7, f8, mN, O, f9, mO, mP int32
	var ga, gb, X, gc, gd, mQ, mR, mS, ge, gf, mT, mU, mV, gg, gh, mW int32
	var mX, mY, mZ, m0, m1, gi, m2, m3, gj, gk, gl, gm, dd, m4, m5, aZ int32
	var m6, gn, gp, m7, m8, m9, gq, gr, gs, gt, gu, gv, gw, gx, na, nb int32
	var bo, de, gy, B, gz, gA, gB, I, gC, gD, gE, P, gF, aq, nc, nd int32
	var ne, nf, Y, gG, gH, ng, T, nh, ni, gI, gJ, ar, gK, nj, nk, nl int32
	var nm, nn, no, gL, np, nq, gM, gN, gO, nr, ns, df, a0, nt, gP, nu int32
	var nv, nw, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, dg, nx, ny, nz int32
	var nA, nB, nC, bp, Q, g0, g1, g2, cC, q, dh, g3, g4, di, w, g5 int32
	var g6, g7, nD, o, g8, nE, nF, g9, ha, nG, nH, hb, hc, hd, nI, nJ int32
	var he, dj, Z, hf, cD, hg, nK, nL, nM, hh, hi, nN, nO, nP, hj, nQ int32
	var nR, nS, bE, nT, nU, nV, nW, as, nX, bF, nY, nZ, n0, hk, n1, n2 int32
	var hl, hm, hn, dk, at, ho, n3, n4, n5, bG, n6, n7, n8, n9, au, oa int32
	var bH, ob, oc, od, hp, oe, of, hq, hr, hs, ht, av, hu, hv, og, oh int32
	var oi, bI, oj, ok, ol, om, aw, on, bJ, oo, op, oq, hw, or, os, hx int32
	var hy, hz, hA, dl, ot, ou, a1, ov, hB, ow, ox, oy, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, am, oz, oA, ad, oB, oC, a2, hK, hL, oD, oE, bq int32
	var a3, hM, hN, hO, hP, hQ, hR, oF, oG, br, bs, hS, hT, hU, hV, bt int32
	var hW, hX, hY, hZ, h0, h1, h2, h3, dm, h4, oH, oI, oJ, h5, h6, oK int32
	var oL, bu, oM, oN, R, h7, h8, h9, cE, h, ia, ib, ic, id, p, ie int32
	var ig, oO, c, oP, oQ, ih, ii, oR, oS, ij, ik, il, oT, oU, im, dn int32
	var aa, cF, in, oV, oW, oX, io, oY, oZ, o0, ip, o1, o2, o3, bK, o4 int32
	var o5, o6, o7, ax, o8, bL, o9, pa, pb, iq, pc, pd, ir, is, it, iu int32
	var ay, iv, iw, pe, pf, pg, bM, ph, pi, pj, pk, az, pl, bN, pm, pn int32
	var po, ix, pp, pq, iy, iz, iA, ab, iB, iC, pr, ps, pt, ac, do, iD int32
	var pu, pv, pw, iE, px, py, pz, bO, pA, pB, pC, pD, an, pE, iF, iG int32
	var iH, iI, iJ, iK, pF, pG, pH, iL, pI, pJ, iM, iN, iO, dp, aA, iP int32
	var pK, pL, pM, bP, pN, pO, pP, pQ, aB, pR, bQ, pS, pT, pU, iQ, pV int32
	var pW, iR, iS, iT, iU, aC, dq, iV, iW, pX, pY, pZ, bR, p0, p1, p2 int32
	var p3, aD, p4, bS, p5, p6, p7, iX, p8, p9, iY, iZ, i0, dr, i1, qa int32
	var qb, a4, qc, i2, qd, qe, qf, i3, i4, i5, i6, i7, i8, i9, ja, ae int32
	var jb, ds, jc, qg, qh, qi, dt, jd, qj, qk, ql, bT, qm, qn, qo, qp int32
	var aH, qq, bU, je, jf, qr, qs, qt, jg, jh, af, ji, du, jj, qu, qv int32
	var qw, dv, jk, qx, qy, qz, bV, qA, qB, qC, qD, aI, qE, bW, jl, jm int32
	var qF, qG, qH, jn, jo, ag, jp, dw, jq, qI, qJ, qK, dx, jr, qL, qM int32
	var qN, bX, qO, qP, qQ, qR, aJ, qS, bY, js, jt, qT, qU, qV, ju, jv int32
	var U, jw, bZ, jx, qW, qX, qY, jy, jz, qZ, q0, q1, jA, jB, q2, q3 int32
	var q4, dy, jC, q5, q6, q7, b0, q8, q9, ra, rb, aE, rc, rd, dz, jD int32
	var b1, jE, jF, re, rf, rg, jG, jH, V, jI, b2, jJ, rh, ri, rj, jK int32
	var jL, rk, rl, rm, jM, jN, rn, ro, rp, dA, jO, rq, rr, rs, b3, rt int32
	var ru, rv, rw, aK, rx, b4, jP, jQ, ry, rz, rA, jR, jS, bv, jT, jU int32
	var rB, rC, rD, jV, jW, ah, jX, dB, jY, rE, rF, rG, dC, jZ, rH, rI int32
	var rJ, b5, rK, rL, rM, rN, aL, rO, b6, j0, j1, rP, rQ, rR, j2, j3 int32
	var ai, j4, dD, j5, rS, rT, rU, dE, j6, rV, rW, rX, b7, rY, rZ, r0 int32
	var r1, aM, r2, b8, j7, j8, r3, r4, r5, j9, ka, bw, kb, kc, r6, r7 int32
	var r8, kd, ke, J, K, L, kf, dF, dG, dH, dI, cG, cH, cI, cJ, cK int32
	var dJ, dK, dL, dM, kg, kh, ki, kj, bx, by, kk, b9, ca, cb, cc, kl int32
	var i, j, g, k, l, n, km, kn, r, s, t, u, v, ko, kp, cd int32
	var ce, cf, cg, dN, C, D, E, F, G, kq, kr, ch, ci, cj, ck, cl int32
	var cm, cn, co, ks, kt, cp, cq, cr, cs, x, y, z, A, ku, kv, a5 int32
	var a6, a7, cL, kw, kx, ky, r9, sa, sb, dO, dP, kz, kA, kB, kC, d int32
	var e, f, sc, kD, sd, se, dQ, kE, cM, sf, kF, kG, sg, sh, si, sj int32
	var aF, sk, sl, kH, dR, dS int32
	var sm, sn, so, sp, sq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kR, m6, nt, nX, oa, on, ov, o8, pl, pE, pR, p4, qc, qq, qE, qS
	_, _, _, _ = rc, rx, rO, r2
	kI = m.G0
	b = kI - 256
	m.G0 = b
	kJ = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[180])))
	if dT == 0 {
		goto bj
	}
	if dT != l0 {
		goto bk
	}
	dR = 0
	dS = b
H:
	m.G0 = dS + 256
	return dR
bj:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dU {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dU + 1
bl:
	dV = m.G1
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[180]))) = l0
	ct = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[181]))) = ct
	cN = 0
	if ct != 0 {
		goto bm
	}
	d = b
	e = cN
	f = 1
a:
	sc = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[180])))
	if kD == 0 {
		goto bn
	}
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[181])))
	if e^1|base.B2i32(se == 0) != 0 {
		cM = kD
		goto bo
	}
	dQ = m.G1
	Fn11235(m, dQ+18413, f, dQ+1772)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[180])))
	if kE == 0 {
		aF = d
		goto h
	}
	cM = kE
bo:
	sf = m.G1
	*(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[180]))) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kF {
		aF = d
		goto h
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kG
	if kG != 0 {
		aF = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	aF = d
h:
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[180])))
	if sl != 0 {
		goto bp
	}
	kH = -1
bq:
	dR = kH
	dS = aF
	goto H
bk:
	kK = m.G1
	kL = m.G6
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	m.Env.PyErr_SetString(m, kM, kK+119246)
	a = m.M
	dR = -1
	dS = b
	goto H
bm:
	dW = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dW {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dW + 1
br:
	dX = m.G1
	dY = m.Env.PyImport_AddModuleRef(m, dX+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[182]))) = dY
	if dY == 0 {
		d = b
		e = cN
		f = 1
		goto a
	}
	dZ = m.G1
	d0 = m.Env.PyImport_AddModuleRef(m, dZ+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[183]))) = d0
	if d0 == 0 {
		d = b
		e = cN
		f = 1
		goto a
	}
	d1 = 0
	cO = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[180])))
	kO = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[182])))
	kP = m.Env.PyObject_SetAttrString(m, kN, cO+95811, kO)
	a = m.M
	if !(d1 <= kP) {
		d = b
		e = d1
		f = 1
		goto a
	}
	kQ = m.G7
	cP = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if cP&-65536 == 51314688 {
		goto bs
	}
	d2 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cP) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cP)>>(uint(d2)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cQ + 18418
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cQ + 54375
	d3 = b + 48
	kR = m.Env.PyOS_snprintf(m, d3, int32(200), cQ+72655, b+d2)
	a = m.M
	d4 = 1
	cR = 0
	kS = m.Env.PyErr_WarnEx(m, cR, d3, d4)
	a = m.M
	if kS < cR {
		d = b
		e = cR
		f = d4
		goto a
	}
bs:
	d5 = 0
	kT = m.G1
	d6 = m.Env.PyTuple_New(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[184]))) = d6
	if d6 == 0 {
		d = b
		e = d5
		f = 1
		goto a
	}
	d7 = 0
	d8 = m.G1
	d9 = m.Env.PyBytes_FromStringAndSize(m, d8+125320, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[185]))) = d9
	if d9 == 0 {
		d = b
		e = d7
		f = 1
		goto a
	}
	ea = 0
	eb = m.G1
	ec = m.Env.PyUnicode_FromStringAndSize(m, eb+125320, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[186]))) = ec
	if ec == 0 {
		d = b
		e = ea
		f = 1
		goto a
	}
	cS = 0
	W = m.Env.PyBytes_FromStringAndSize(m, cS, int32(2421))
	a = m.M
	if W == cS {
		d = b
		e = cS
		f = 1
		goto a
	}
	bz = W + 16
	ed = 0
	ee = ed
	cT = ed
bt:
	kU = m.G1
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(kU+743552+cT))))
	a8 = ee
	cu = kV | 65280
	aN = cT + 1
bu:
	if cu&1 == 0 {
		goto bv
	}
	kW = m.G1
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(kW+743552+aN))))
	*(*uint8)(unsafe.Add(a, uint32(bz+a8))) = uint8(kX)
	ef = 1
	cw = a8 + ef
	cx = aN + ef
bw:
	if 2421 <= uint32(cw) {
		goto bx
	}
	if cu&512 == 0 {
		ee = cw
		cT = cx
		goto bt
	}
	a8 = cw
	cu = int32(uint32(cu) >> 1)
	aN = cx
	goto bu
bx:
	if cx != 1719 {
		goto by
	}
	cY = 0
	cZ = cY
	cy = cY
	c0 = cY
bz:
	k1 = m.G1
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(k1+742800+cy))))
	ej = k2 & 63
	ek = 0
	cz = m.Env.PyUnicode_DecodeUTF8(m, bz+cZ, ej, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cz
	if cz == ek {
		cA = cz
		goto I
	}
	if uint32(c0) < 34 {
		cA = cz
		goto I
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cA = k3
I:
	if cA != 0 {
		goto bA
	}
	el = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < el {
		goto J
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = em
	if em != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	d = b
	e = 0
	f = 1
	goto a
bv:
	eg = aN + 2
	kY = m.G1
	eh = kY + 743552 + aN
	ei = int32(*(*int8)(unsafe.Add(a, uint32(eh))))
	cU = ei & 255
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(eh+1))))
	if ei <= -1 {
		goto bB
	}
	cV = eg
	cv = bA
	cW = cU
K:
	cX = cv + 3
	if cX == 0 {
		goto bC
	}
	base.MemoryCopy(m, bz+a8, bz+(a8-(cW+cv))+-3, cX)
bC:
	cw = cX + a8
	cx = cV
	goto bw
bB:
	if !(base.I32_extend8_s(bA) < 0) {
		cV = eg
		cv = bA & 31
		cW = bA<<2&384 + cU
		goto K
	}
	kZ = m.G1
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(kZ+743552+aN+2))))
	cV = aN + 3
	cv = k0
	cW = bA<<7&16256 + cU
	goto K
L:
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	d = b
	e = kB
	f = kC
	goto a
by:
	r9 = m.G1
	sa = m.G6
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	m.Env.PyErr_SetString(m, sb, r9+71636)
	a = m.M
	dO = 0
	dP = 1
	kz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kz {
		d = b
		e = dO
		f = dP
		goto a
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kA
	if kA != 0 {
		d = b
		e = dO
		f = dP
		goto a
	}
	kB = dO
	kC = dP
	goto L
bD:
	c1 = en
	cB = -72
bE:
	ep = m.G1
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(ep+743472+cB+72))))
	eq = k5 & 127
	er = m.Env.PyBytes_FromStringAndSize(m, bz+c1, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ep+1060628+cB+952))) = er
	if er != 0 {
		goto bF
	}
	c2 = 0
	c3 = 1
	es = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < es {
		d = b
		e = c2
		f = c3
		goto a
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = et
	if et == 0 {
		kB = c2
		kC = c3
		goto L
	}
	d = b
	e = c2
	f = c3
	goto a
bA:
	k4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k4+1060628+cy+216))) = cA
	en = cZ + ej
	eo = c0 + 1
	if eo != 166 {
		cZ = en
		cy = cy + 4
		c0 = eo
		goto bz
	}
	goto bD
bG:
	ev = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ev {
		goto M
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ew
	if ew != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	c4 = 216
bH:
	ex = 0
	ey = 1
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6+1060628+c4)))
	k8 = m.Env.PyObject_Hash(m, k7)
	a = m.M
	if k8 == -1 {
		d = b
		e = ex
		f = ey
		goto a
	}
	ez = c4 + 4
	if ez != 952 {
		c4 = ez
		goto bH
	}
	k9 = m.G1
	eA = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[187]))) = eA
	if eA == 0 {
		d = b
		e = ex
		f = ey
		goto a
	}
	la = m.Env.PyErr_Occurred(m)
	a = m.M
	if la != 0 {
		goto g
	}
	lb = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = lb
	eB = 1
	bB = m.Env.PyTuple_Pack(m, eB, b)
	a = m.M
	if bB == 0 {
		goto bI
	}
	eC = m.G1
	eD = Fn11217(m, 0, eC+935320, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[188]))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eE {
		c5 = eD
		goto bJ
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eF
	if eF != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bK:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[188])))
	c5 = ld
bJ:
	if c5 != 0 {
		eG = c5
		goto N
	}
bI:
	le = m.Env.PyErr_Occurred(m)
	a = m.M
	if le == 0 {
		goto bL
	}
	d = b
	e = 1
	f = eB
	goto a
bF:
	eu = cB + 4
	if eu != 0 {
		c1 = c1 + eq
		cB = eu
		goto bE
	}
	goto bG
g:
	ky = 1
	d = b
	e = ky
	f = ky
	goto a
N:
	eH = m.G1
	eI = Fn11217(m, eG, eH+935400, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[189]))) = eI
	if eI != 0 {
		goto bM
	}
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh != 0 {
		goto g
	}
bM:
	li = m.Env.PyErr_Occurred(m)
	a = m.M
	if li != 0 {
		goto g
	}
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[190])))
	if lk == 0 {
		goto bN
	}
	c6 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[180])))
	lm = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[191])))
	ln = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[192])))
	lo = m.Env.PyObject_SetAttr(m, ll, lm, ln)
	a = m.M
	if lo < 0 {
		goto g
	}
bN:
	c7 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if c7 == 0 {
		goto g
	}
	lp = m.G1
	lq = m.Env.PyDict_GetItemString(m, c7, lp+18418)
	a = m.M
	if lq != 0 {
		goto bO
	}
	eJ = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[180])))
	ls = m.Env.PyDict_SetItemString(m, c7, eJ+18418, lr)
	a = m.M
	if ls < 0 {
		goto g
	}
bO:
	ao = m.G1
	c8 = m.G16
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[193]))) = c8
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[194]))) = c8
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[195]))) = c8
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[196]))) = ao + 1061504
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[197]))) = ao + 1061392
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[198]))) = ao + 1061344
	lt = Fn11218(m)
	a = m.M
	if lt < 0 {
		goto g
	}
	lu = Fn11219(m)
	a = m.M
	if lu < 0 {
		goto g
	}
	lv = Fn11220(m)
	a = m.M
	if lv < 0 {
		goto g
	}
	lw = Fn11221(m)
	a = m.M
	if lw < 0 {
		goto g
	}
	lx = Fn11222(m)
	a = m.M
	if lx < 0 {
		goto g
	}
	ly = Fn11223(m)
	a = m.M
	if ly < 0 {
		goto g
	}
	lz = Fn11224(m)
	a = m.M
	if lz < 0 {
		goto g
	}
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[199])))
	c9 = 0
	a9 = Fn11225(m, lB, c9, c9)
	a = m.M
	if a9 == c9 {
		goto g
	}
	eK = 0
	eL = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[181])))
	lD = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[199])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, a9)
	a = m.M
	if eK <= lE {
		goto bP
	}
	b9 = 1
	ca = a9
	cb = eK
	cc = 0
k:
	kl = 0
	i = kl
	j = b9
	g = ca
	k = cb
	l = cc
	n = kl
b:
	km = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < km {
		goto O
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kn
	if kn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if i == 0 {
		cd = j
		ce = k
		cf = l
		cg = n
		goto n
	}
	r = i
	s = j
	t = k
	u = l
	v = n
c:
	ko = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ko {
		cd = s
		ce = t
		cf = u
		cg = v
		goto n
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kp
	if kp != 0 {
		cd = s
		ce = t
		cf = u
		cg = v
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	cd = s
	ce = t
	cf = u
	cg = v
n:
	dN = 0
	if cg == dN {
		ch = cd
		ci = dN
		cj = ce
		ck = cf
		goto o
	}
	C = cd
	D = dN
	E = ce
	F = cf
	G = cg
f:
	kq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kq {
		ch = C
		ci = D
		cj = E
		ck = F
		goto o
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kr
	if kr != 0 {
		ch = C
		ci = D
		cj = E
		ck = F
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ch = C
	ci = D
	cj = E
	ck = F
o:
	if ck == 0 {
		cp = b
		cq = ch
		cr = ci
		cs = cj
		goto p
	}
	cl = ch
	cm = ci
	cn = cj
	co = ck
P:
	ks = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ks {
		cp = b
		cq = cl
		cr = cm
		cs = cn
		goto p
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kt
	if kt != 0 {
		cp = b
		cq = cl
		cr = cm
		cs = cn
		goto p
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	cp = b
	cq = cl
	cr = cm
	cs = cn
p:
	if cs == 0 {
		a5 = cp
		a6 = cq
		a7 = cr
		goto q
	}
	x = cp
	y = cq
	z = cr
	A = cs
d:
	ku = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ku {
		a5 = x
		a6 = y
		a7 = z
		goto q
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kv
	if kv != 0 {
		a5 = x
		a6 = y
		a7 = z
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	a5 = x
	a6 = y
	a7 = z
q:
	cL = 1
	if a7 == 0 {
		d = a5
		e = cL
		f = a6
		goto a
	}
	kw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kw {
		d = a5
		e = cL
		f = a6
		goto a
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kx
	if kx != 0 {
		d = a5
		e = cL
		f = a6
		goto a
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	d = a5
	e = cL
	f = a6
	goto a
bL:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[188])))
	eG = lg
	goto N
bP:
	eM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eM {
		goto Q
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eN
	if eN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Q:
	ap = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lF
	lG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lH
	sm = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = sm
	lI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lJ
	sn = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = sn
	lK = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[208])))
	ba = Fn11225(m, lL, b+48, 10)
	a = m.M
	if ba == 0 {
		d = b
		e = 1
		f = 2
		goto a
	}
	aG = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lO
	so = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = so
	lP = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lQ
	sp = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = sp
	lR = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lR
	da = 0
bQ:
	eO = *(*int32)(unsafe.Add(a, uint32(b+48+da)))
	bb = Fn11226(m, ba, eO)
	a = m.M
	if bb == 0 {
		goto R
	}
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[181])))
	lU = m.Env.PyDict_SetItem(m, lT, eO, bb)
	a = m.M
	if lU < 0 {
		goto R
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eP {
		goto S
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eQ
	if eQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
S:
	eR = da + 4
	if eR != 40 {
		da = eR
		goto bQ
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eS {
		goto T
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eT
	if eT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
T:
	eU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lV
	eV = 1
	lW = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[210])))
	aO = Fn11225(m, lW, b+48, eV)
	a = m.M
	if aO != 0 {
		goto bR
	}
	d = b
	e = eV
	f = 4
	goto a
j:
	kk = 0
	b9 = bx
	ca = by
	cb = kk
	cc = kk
	goto k
U:
	b9 = kh
	ca = ki
	cb = kj
	cc = 0
	goto k
r:
	kg = 0
	i = kg
	j = dJ
	g = dK
	k = dL
	l = kg
	n = dM
	goto b
l:
	i = cG
	j = cH
	g = cI
	k = cJ
	l = cK
	n = 0
	goto b
s:
	cG = dF
	cH = dG
	cI = dH
	cJ = 0
	cK = dI
	goto l
m:
	dg = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[181])))
	ny = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[211])))
	nz = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[212])))
	nA = m.Env.PyDict_SetItem(m, nx, ny, nz)
	a = m.M
	if 0 <= nA {
		goto bS
	}
	d = b
	e = bC
	f = 25
	goto a
bT:
	bk = Fn11228(m, aU, bj)
	a = m.M
	if bk != 0 {
		goto bU
	}
	i = aU
	j = bD
	g = ak
	k = bi
	l = 0
	n = bj
	goto b
i:
	cG = aV
	cH = aW
	cI = aX
	cJ = aY
	cK = 0
	goto l
V:
	ff = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ff {
		goto W
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fg
	if fg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	if fe == 0 {
		goto m
	}
	fh = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[214])))
	aQ = Fn11225(m, mf, b+48, 1)
	a = m.M
	if aQ != 0 {
		goto bV
	}
	d = b
	e = 1
	f = 8
	goto a
R:
	fd = 0
	cG = bb
	cH = 2
	cI = ba
	cJ = fd
	cK = fd
	goto l
bR:
	eW = 4
	lX = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[209])))
	bc = Fn11226(m, aO, eX)
	a = m.M
	if bc == 0 {
		bx = eW
		by = aO
		goto j
	}
	eY = 0
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[181])))
	l1 = m.Env.PyDict_SetItem(m, lZ, eX, bc)
	a = m.M
	if l1 < eY {
		aV = bc
		aW = eW
		aX = aO
		aY = eY
		goto i
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eZ {
		goto X
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e0
	if e0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
X:
	e1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e1 {
		goto Y
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e2
	if e2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Y:
	e3 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	bC = 1
	l3 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[216])))
	aP = Fn11225(m, l3, b+48, bC)
	a = m.M
	if aP == 0 {
		d = b
		e = bC
		f = 5
		goto a
	}
	e4 = 5
	l4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[215])))
	bd = Fn11226(m, aP, e5)
	a = m.M
	if bd == 0 {
		bx = e4
		by = aP
		goto j
	}
	e6 = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[181])))
	l7 = m.Env.PyDict_SetItem(m, l6, e5, bd)
	a = m.M
	if l7 < e6 {
		aV = bd
		aW = e4
		aX = aP
		aY = e6
		goto i
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e7 {
		goto Z
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e8
	if e8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
Z:
	e9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e9 {
		goto aa
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fa
	if fa != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[200])))
	aj = Fn11227(m, l9)
	a = m.M
	if aj == 0 {
		d = b
		e = bC
		f = 7
		goto a
	}
	ma = m.G18
	if aj == ma {
		goto ab
	}
	mb = m.G17
	if aj == mb {
		goto ab
	}
	mc = m.G5
	if aj != mc {
		goto bW
	}
ab:
	md = m.G18
	fe = base.B2i32(aj == md)
	goto V
bW:
	fb = 0
	fc = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if fb <= fc {
		fe = fc
		goto V
	}
	b9 = 7
	ca = aj
	cb = fb
	cc = 0
	goto k
bV:
	fi = 8
	mg = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[213])))
	be = Fn11226(m, aQ, fj)
	a = m.M
	if be == 0 {
		bx = fi
		by = aQ
		goto j
	}
	fk = 0
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[181])))
	mj = m.Env.PyDict_SetItem(m, mi, fj, be)
	a = m.M
	if mj < fk {
		aV = be
		aW = fi
		aX = aQ
		aY = fk
		goto i
	}
	fl = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fl {
		goto ac
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fm
	if fm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ac:
	fn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fn {
		goto ad
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fo
	if fo != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ad:
	fp = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[218])))
	aR = Fn11225(m, ml, b+48, 1)
	a = m.M
	if aR == 0 {
		d = b
		e = 1
		f = 10
		goto a
	}
	fq = 10
	mm = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[217])))
	bf = Fn11226(m, aR, fr)
	a = m.M
	if bf == 0 {
		bx = fq
		by = aR
		goto j
	}
	fs = 0
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[181])))
	mp = m.Env.PyDict_SetItem(m, mo, fr, bf)
	a = m.M
	if mp < fs {
		aV = bf
		aW = fq
		aX = aR
		aY = fs
		goto i
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ft {
		goto ae
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fu
	if fu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ae:
	fv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fv {
		goto af
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fw
	if fw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
af:
	fx = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[220])))
	aS = Fn11225(m, mr, b+48, 1)
	a = m.M
	if aS == 0 {
		d = b
		e = 1
		f = 11
		goto a
	}
	fy = 11
	ms = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[219])))
	bg = Fn11226(m, aS, fz)
	a = m.M
	if bg == 0 {
		bx = fy
		by = aS
		goto j
	}
	fA = 0
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[181])))
	mv = m.Env.PyDict_SetItem(m, mu, fz, bg)
	a = m.M
	if mv < fA {
		aV = bg
		aW = fy
		aX = aS
		aY = fA
		goto i
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fB {
		goto ag
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fC
	if fC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ag:
	fD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fD {
		goto ah
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fE
	if fE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ah:
	fF = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[222])))
	aT = Fn11225(m, mx, b+48, 1)
	a = m.M
	if aT == 0 {
		d = b
		e = 1
		f = 12
		goto a
	}
	fG = 12
	my = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[221])))
	bh = Fn11226(m, aT, fH)
	a = m.M
	if bh == 0 {
		bx = fG
		by = aT
		goto j
	}
	fI = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[181])))
	mB = m.Env.PyDict_SetItem(m, mA, fH, bh)
	a = m.M
	if mB < fI {
		aV = bh
		aW = fG
		aX = aT
		aY = fI
		goto i
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fJ {
		goto ai
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fK
	if fK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ai:
	fL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fL {
		goto aj
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fM
	if fM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aj:
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[206])))
	ak = Fn11227(m, mD)
	a = m.M
	if ak == 0 {
		d = b
		e = 1
		f = 14
		goto a
	}
	bi = 0
	bD = 14
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[207])))
	aU = Fn11227(m, mF)
	a = m.M
	if aU == bi {
		kh = bD
		ki = ak
		kj = bi
		goto U
	}
	mG = m.G1
	sq = *(*int64)(unsafe.Add(a, uint32(mG)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sq
	bj = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bj != 0 {
		goto bT
	}
	aV = aU
	aW = bD
	aX = ak
	aY = bi
	goto i
bU:
	fN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fN {
		goto ak
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fO
	if fO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ak:
	fP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fP {
		goto al
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fQ
	if fQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
al:
	mH = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bl == 0 {
		b9 = bD
		ca = ak
		cb = bi
		cc = bk
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fR {
		goto am
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fS
	if fS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
am:
	bm = Fn11228(m, ak, bl)
	a = m.M
	if bm == 0 {
		dJ = bD
		dK = ak
		dL = bi
		dM = bl
		goto r
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fT {
		goto an
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fU
	if fU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
an:
	fV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fV {
		goto ao
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fW
	if fW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ao:
	db = 0
	fX = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[181])))
	mJ = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[224])))
	mK = m.Env.PyDict_SetItem(m, mI, mJ, bm)
	a = m.M
	if !(db <= mK) {
		cl = 14
		cm = 0
		cn = db
		co = bm
		goto P
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fY {
		goto ap
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fZ
	if fZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ap:
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[213])))
	bn = Fn11227(m, mM)
	a = m.M
	if bn == 0 {
		d = b
		e = 1
		f = 16
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bn
	N = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if N == 0 {
		cl = 16
		cm = 0
		cn = db
		co = bn
		goto P
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < f0 {
		goto aq
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = f1
	if f1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aq:
	f2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f2 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = f2 + 1
bX:
	H = Fn11229(m, N)
	a = m.M
	if H == 0 {
		f3 = 0
		C = 16
		D = f3
		E = f3
		F = N
		G = N
		goto f
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f4 {
		goto ar
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f5
	if f5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	dc = 0
	al = 16
	S = Fn11230(m, dc, H)
	a = m.M
	if S == dc {
		dJ = al
		dK = H
		dL = dc
		dM = N
		goto r
	}
	f6 = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[225])))
	mN = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[226])))
	O = Fn11231(m, S, H, f8, f8, f6, mN)
	a = m.M
	if O == 0 {
		i = 0
		j = al
		g = H
		k = f6
		l = S
		n = N
		goto b
	}
	if H == N {
		goto bY
	}
	f9 = 0
	mO = m.G1
	mP = m.Env.PyDict_SetItemString(m, O, mO+96764, N)
	a = m.M
	if mP < f9 {
		i = O
		j = al
		g = H
		k = f9
		l = S
		n = N
		goto b
	}
bY:
	ga = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ga {
		goto as
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gb
	if gb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
as:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		dF = O
		dG = al
		dH = H
		dI = S
		goto s
	}
	gc = 0
	gd = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[227])))
	mR = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[224])))
	mS = m.Env.PyDict_SetItem(m, X, mQ, mR)
	a = m.M
	if mS < gc {
		i = O
		j = al
		g = H
		k = gc
		l = S
		n = X
		goto b
	}
	ge = 0
	gf = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[228])))
	mU = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[229])))
	mV = m.Env.PyDict_SetItem(m, X, mT, mU)
	a = m.M
	if mV < ge {
		i = O
		j = al
		g = H
		k = ge
		l = S
		n = X
		goto b
	}
	gg = 0
	gh = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[230])))
	mX = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[229])))
	mY = m.Env.PyDict_SetItem(m, X, mW, mX)
	a = m.M
	if mY < gg {
		i = O
		j = al
		g = H
		k = gg
		l = S
		n = X
		goto b
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m0 = m.G16
	m1 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[231])))
	if mZ != m0 {
		goto bZ
	}
	m2 = m.Env.PyDict_SetItem(m, O, gi, X)
	a = m.M
	gj = m2
b0:
	gk = 0
	if gj < gk {
		i = O
		j = al
		g = H
		k = gk
		l = S
		n = X
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gl {
		goto at
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gm
	if gm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	dd = 0
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[225])))
	aZ = Fn11232(m, S, m5, H, O, dd)
	a = m.M
	if aZ == dd {
		cG = O
		cH = al
		cI = H
		cJ = dd
		cK = S
		goto l
	}
	m6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	gn = 0
	gp = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[181])))
	m8 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[225])))
	m9 = m.Env.PyDict_SetItem(m, m7, m8, aZ)
	a = m.M
	if m9 < gn {
		i = O
		j = al
		g = H
		k = gn
		l = S
		n = aZ
		goto b
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gq {
		goto au
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gr
	if gr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
au:
	gs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gs {
		goto av
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gt
	if gt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
av:
	gu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gu {
		goto aw
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gv
	if gv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	gw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gw {
		goto ax
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gx
	if gx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ax:
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[225])))
	bo = Fn11227(m, nb)
	a = m.M
	if bo != 0 {
		goto b1
	}
	d = b
	e = 1
	f = 21
	goto a
bZ:
	m3 = m.Env.PyObject_SetItem(m, O, gi, X)
	a = m.M
	gj = m3
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	de = 0
	gy = 21
	B = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if B == de {
		kh = gy
		ki = bo
		kj = de
		goto U
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gz {
		goto ay
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gA
	if gA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ay:
	gB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gB {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gB + 1
b2:
	I = Fn11229(m, B)
	a = m.M
	if I == 0 {
		gC = 0
		i = gC
		j = gy
		g = B
		k = de
		l = B
		n = gC
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gD {
		goto az
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gE
	if gE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		gF = 0
		r = I
		s = 21
		t = gF
		u = B
		v = gF
		goto c
	}
	aq = 21
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[232])))
	ne = m.G17
	nf = m.Env.PyDict_SetItem(m, P, nd, ne)
	a = m.M
	if nf < 0 {
		dF = I
		dG = aq
		dH = P
		dI = B
		goto s
	}
	Y = Fn11233(m, I, P)
	a = m.M
	if Y == 0 {
		dF = I
		dG = aq
		dH = P
		dI = B
		goto s
	}
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[233])))
	ng = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[226])))
	T = Fn11231(m, Y, I, gH, gH, P, ng)
	a = m.M
	if T == 0 {
		i = I
		j = aq
		g = P
		k = 0
		l = B
		n = Y
		goto b
	}
	if I == B {
		goto b3
	}
	nh = m.G1
	ni = m.Env.PyDict_SetItemString(m, T, nh+96764, B)
	a = m.M
	if ni < 0 {
		i = I
		j = aq
		g = P
		k = T
		l = B
		n = Y
		goto b
	}
b3:
	gI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gI {
		goto aA
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gJ
	if gJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		i = I
		j = aq
		g = P
		k = T
		l = 0
		n = Y
		goto b
	}
	gK = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[234])))
	nk = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[235])))
	nl = m.Env.PyDict_SetItem(m, ar, nj, nk)
	a = m.M
	if nl < 0 {
		i = I
		j = aq
		g = P
		k = T
		l = ar
		n = Y
		goto b
	}
	nm = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nn = m.G16
	no = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[231])))
	if nm != nn {
		goto b4
	}
	np = m.Env.PyDict_SetItem(m, T, gL, ar)
	a = m.M
	gM = np
b5:
	if gM < 0 {
		i = I
		j = aq
		g = P
		k = T
		l = ar
		n = Y
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gN {
		goto aB
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gO
	if gO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ns
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = df
	a0 = m.Env.PyObject_VectorcallDict(m, Y, b+48|4, int32(-2147483645), P)
	a = m.M
	if a0 == df {
		i = I
		j = aq
		g = P
		k = T
		l = df
		n = Y
		goto b
	}
	nt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	gP = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[181])))
	nv = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[233])))
	nw = m.Env.PyDict_SetItem(m, nu, nv, a0)
	a = m.M
	if 0 <= nw {
		goto b6
	}
	i = I
	j = aq
	g = P
	k = T
	l = a0
	n = Y
	goto b
b4:
	nq = m.Env.PyObject_SetItem(m, T, gL, ar)
	a = m.M
	gM = nq
	goto b5
b6:
	gQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gQ {
		goto aC
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gR
	if gR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aC:
	gS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gS {
		goto aD
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gT
	if gT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aD:
	gU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gU {
		goto aE
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gV
	if gV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	gW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gW {
		goto aF
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gX
	if gX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aF:
	gY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gY {
		goto m
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gZ
	if gZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto m
bS:
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[215])))
	bp = Fn11227(m, nC)
	a = m.M
	if bp == 0 {
		d = b
		e = bC
		f = 28
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp
	Q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Q != 0 {
		goto b7
	}
	hW = bp
	hX = 28
	hY = 0
b8:
	hZ = 0
	r = hW
	s = hX
	t = hZ
	u = hZ
	v = hY
	goto c
e:
	kf = 0
	C = J
	D = K
	E = kf
	F = kf
	G = L
	goto f
b9:
	h0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < h0 {
		goto aG
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h1
	if h1 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aG:
	h2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < h2 {
		goto aH
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = h3
	if h3 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aH:
	dm = 0
	h4 = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[181])))
	oI = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[236])))
	oJ = m.Env.PyDict_SetItem(m, oH, oI, bt)
	a = m.M
	if dm <= oJ {
		goto ca
	}
	x = b
	y = 47
	z = dm
	A = bt
	goto d
b7:
	g0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g0 {
		goto aI
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g1
	if g1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aI:
	g2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g2 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = g2 + 1
cb:
	cC = 28
	q = Fn11229(m, Q)
	a = m.M
	if q == 0 {
		dh = 0
		i = Q
		j = cC
		g = Q
		k = dh
		l = dh
		n = dh
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g3 {
		goto aJ
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g4
	if g4 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	di = 0
	w = Fn11230(m, di, q)
	a = m.M
	if w == di {
		dJ = cC
		dK = Q
		dL = di
		dM = q
		goto r
	}
	g5 = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[237])))
	nD = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[226])))
	o = Fn11231(m, w, q, g7, g7, g5, nD)
	a = m.M
	if o == 0 {
		i = w
		j = cC
		g = Q
		k = 0
		l = g5
		n = q
		goto b
	}
	if q == Q {
		goto cc
	}
	g8 = 0
	nE = m.G1
	nF = m.Env.PyDict_SetItemString(m, o, nE+96764, Q)
	a = m.M
	if nF < g8 {
		i = w
		j = cC
		g = Q
		k = o
		l = g8
		n = q
		goto b
	}
cc:
	g9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g9 {
		goto aK
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ha
	if ha != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	nG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nH = m.G16
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[238])))
	hd = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[239])))
	if nG != nH {
		goto cd
	}
	nI = m.Env.PyDict_SetItem(m, o, hd, hc)
	a = m.M
	he = nI
ce:
	dj = 0
	if dj <= he {
		goto cf
	}
	r = w
	s = 29
	t = o
	u = dj
	v = q
	goto c
cd:
	nJ = m.Env.PyObject_SetItem(m, o, hd, hc)
	a = m.M
	he = nJ
	goto ce
cf:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		r = w
		s = 31
		t = o
		u = dj
		v = q
		goto c
	}
	hf = 0
	cD = 31
	hg = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[240])))
	nL = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[241])))
	nM = m.Env.PyDict_SetItem(m, Z, nK, nL)
	a = m.M
	if nM < hf {
		i = w
		j = cD
		g = Z
		k = o
		l = hf
		n = q
		goto b
	}
	hh = 0
	hi = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[227])))
	nO = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[242])))
	nP = m.Env.PyDict_SetItem(m, Z, nN, nO)
	a = m.M
	if nP < hh {
		i = w
		j = cD
		g = Z
		k = o
		l = hh
		n = q
		goto b
	}
	hj = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[243])))
	nR = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[244])))
	nS = m.Env.PyDict_SetItem(m, Z, nQ, nR)
	a = m.M
	if !(0 <= nS) {
		i = w
		j = cD
		g = Z
		k = o
		l = 0
		n = q
		goto b
	}
	bE = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[245])))
	nU = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[226])))
	nV = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[181])))
	nW = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[246])))
	as = Fn11234(m, bE+935080, nT, nU, nV, nW)
	a = m.M
	if as == 0 {
		i = w
		j = cD
		g = Z
		k = o
		l = 0
		n = q
		goto b
	}
	nX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = Z
	bF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bF {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bF + 1
	if bF == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	nY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nZ = m.G16
	n0 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[247])))
	if nY != nZ {
		goto cg
	}
	n1 = m.Env.PyDict_SetItem(m, o, hk, as)
	a = m.M
	hl = n1
ch:
	if 0 <= hl {
		goto ci
	}
	r = w
	s = 31
	t = o
	u = as
	v = q
	goto c
cg:
	n2 = m.Env.PyObject_SetItem(m, o, hk, as)
	a = m.M
	hl = n2
	goto ch
ci:
	hm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hm {
		goto aL
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hn
	if hn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aL:
	dk = 35
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		r = w
		s = dk
		t = o
		u = 0
		v = q
		goto c
	}
	ho = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[243])))
	n4 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[248])))
	n5 = m.Env.PyDict_SetItem(m, at, n3, n4)
	a = m.M
	if n5 < 0 {
		r = w
		s = dk
		t = o
		u = at
		v = q
		goto c
	}
	bG = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[249])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[226])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[181])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[250])))
	au = Fn11234(m, bG+935096, n6, n7, n8, n9)
	a = m.M
	if au == 0 {
		r = w
		s = dk
		t = o
		u = at
		v = q
		goto c
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = at
	bH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bH {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bH + 1
	if bH == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bH
	if bH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	ob = *(*int32)(unsafe.Add(a, uint32(o)+4))
	oc = m.G16
	od = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[251])))
	if ob != oc {
		goto cj
	}
	oe = m.Env.PyDict_SetItem(m, o, hp, au)
	a = m.M
	hq = oe
ck:
	hr = 0
	if hr <= hq {
		goto cl
	}
	i = w
	j = 35
	g = au
	k = o
	l = hr
	n = q
	goto b
cj:
	of = m.Env.PyObject_SetItem(m, o, hp, au)
	a = m.M
	hq = of
	goto ck
cl:
	hs = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hs {
		goto aM
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ht
	if ht != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aM:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		r = w
		s = 41
		t = o
		u = 0
		v = q
		goto c
	}
	hu = 41
	hv = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[243])))
	oh = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[252])))
	oi = m.Env.PyDict_SetItem(m, av, og, oh)
	a = m.M
	if !(0 <= oi) {
		i = w
		j = hu
		g = av
		k = o
		l = 0
		n = q
		goto b
	}
	bI = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[253])))
	ok = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[226])))
	ol = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[181])))
	om = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[254])))
	aw = Fn11234(m, bI+935112, oj, ok, ol, om)
	a = m.M
	if aw == 0 {
		i = w
		j = hu
		g = av
		k = o
		l = 0
		n = q
		goto b
	}
	on = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = av
	bJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bJ {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bJ + 1
	if bJ == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
v:
	oo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	op = m.G16
	oq = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[255])))
	if oo != op {
		goto cm
	}
	or = m.Env.PyDict_SetItem(m, o, hw, aw)
	a = m.M
	hx = or
cn:
	if 0 <= hx {
		goto co
	}
	r = w
	s = 41
	t = o
	u = aw
	v = q
	goto c
cm:
	os = m.Env.PyObject_SetItem(m, o, hw, aw)
	a = m.M
	hx = os
	goto cn
co:
	hy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hy {
		goto aN
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hz
	if hz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aN:
	hA = 28
	dl = 0
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[237])))
	a1 = Fn11232(m, w, ou, q, o, dl)
	a = m.M
	if a1 == dl {
		r = w
		s = hA
		t = o
		u = dl
		v = q
		goto c
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	hB = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[181])))
	ox = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[237])))
	oy = m.Env.PyDict_SetItem(m, ow, ox, a1)
	a = m.M
	if !(0 <= oy) {
		r = w
		s = hA
		t = o
		u = a1
		v = q
		goto c
	}
	hC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hC {
		goto aO
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hD
	if hD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aO:
	hE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hE {
		goto aP
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hF
	if hF != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	hG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hG {
		goto aQ
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hH
	if hH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aQ:
	hI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hI {
		goto aR
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hJ
	if hJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aR:
	am = 1
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[207])))
	ad = Fn11227(m, oA)
	a = m.M
	if ad == 0 {
		d = b
		e = am
		f = 47
		goto a
	}
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[205])))
	a2 = Fn11227(m, oC)
	a = m.M
	if a2 == 0 {
		J = 47
		K = 0
		L = ad
		goto e
	}
	hK = 47
	hL = 0
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[201])))
	bq = Fn11227(m, oE)
	a = m.M
	if bq == 0 {
		r = a2
		s = hK
		t = 0
		u = hL
		v = ad
		goto c
	}
	a3 = Fn11228(m, a2, bq)
	a = m.M
	if a3 == 0 {
		r = a2
		s = hK
		t = bq
		u = hL
		v = ad
		goto c
	}
	hM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hM {
		goto aS
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hN
	if hN != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aS:
	hO = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hO {
		goto aT
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hP
	if hP != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aT:
	hQ = 0
	hR = 47
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[237])))
	br = Fn11227(m, oG)
	a = m.M
	if br == 0 {
		C = hR
		D = hQ
		E = 0
		F = a3
		G = ad
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	bs = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bs == 0 {
		C = hR
		D = hQ
		E = br
		F = a3
		G = ad
		goto f
	}
	hS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hS {
		goto aU
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hT
	if hT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aU:
	hU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hU {
		goto aV
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hV
	if hV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aV:
	bt = Fn11228(m, ad, bs)
	a = m.M
	if bt != 0 {
		goto b9
	}
	hW = bs
	hX = 47
	hY = ad
	goto b8
ca:
	h5 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < h5 {
		goto aW
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = h6
	if h6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aW:
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[215])))
	bu = Fn11227(m, oL)
	a = m.M
	if bu == 0 {
		d = b
		e = am
		f = 50
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu
	oM = m.G9
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oN
	R = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if R == 0 {
		x = b
		y = 50
		z = dm
		A = bu
		goto d
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h7 {
		goto aX
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h8
	if h8 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aX:
	h9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h9 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = h9 + 1
cp:
	cE = 50
	h = Fn11229(m, R)
	a = m.M
	if h == 0 {
		ia = 0
		r = R
		s = cE
		t = R
		u = ia
		v = ia
		goto c
	}
	ib = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ib {
		goto aY
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ic
	if ic != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aY:
	id = 0
	p = Fn11230(m, id, h)
	a = m.M
	if p == 0 {
		r = R
		s = cE
		t = 0
		u = id
		v = h
		goto c
	}
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[256])))
	oO = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[226])))
	c = Fn11231(m, p, h, ig, ig, 0, oO)
	a = m.M
	if c == 0 {
		r = R
		s = cE
		t = p
		u = 0
		v = h
		goto c
	}
	if h == R {
		goto cq
	}
	oP = m.G1
	oQ = m.Env.PyDict_SetItemString(m, c, oP+96764, R)
	a = m.M
	if oQ < 0 {
		r = R
		s = cE
		t = p
		u = c
		v = h
		goto c
	}
cq:
	ih = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ih {
		goto aZ
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ii
	if ii != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	oR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oS = m.G16
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[257])))
	il = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[239])))
	if oR != oS {
		goto cr
	}
	oT = m.Env.PyDict_SetItem(m, c, il, ik)
	a = m.M
	im = oT
cs:
	dn = 0
	if dn <= im {
		goto ct
	}
	C = 51
	D = dn
	E = p
	F = c
	G = h
	goto f
cr:
	oU = m.Env.PyObject_SetItem(m, c, il, ik)
	a = m.M
	im = oU
	goto cs
ct:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		C = 53
		D = dn
		E = p
		F = c
		G = h
		goto f
	}
	cF = 53
	in = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[258])))
	oW = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[259])))
	oX = m.Env.PyDict_SetItem(m, aa, oV, oW)
	a = m.M
	if oX < 0 {
		r = aa
		s = cF
		t = p
		u = c
		v = h
		goto c
	}
	io = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[260])))
	oZ = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[261])))
	o0 = m.Env.PyDict_SetItem(m, aa, oY, oZ)
	a = m.M
	if o0 < 0 {
		r = aa
		s = cF
		t = p
		u = c
		v = h
		goto c
	}
	ip = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[243])))
	o2 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[244])))
	o3 = m.Env.PyDict_SetItem(m, aa, o1, o2)
	a = m.M
	if o3 < 0 {
		r = aa
		s = cF
		t = p
		u = c
		v = h
		goto c
	}
	bK = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[262])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[226])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[181])))
	o7 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[263])))
	ax = Fn11234(m, bK+935128, o4, o5, o6, o7)
	a = m.M
	if ax == 0 {
		r = aa
		s = cF
		t = p
		u = c
		v = h
		goto c
	}
	o8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = aa
	bL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bL {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bL + 1
	if bL == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
w:
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pa = m.G16
	pb = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[247])))
	if o9 != pa {
		goto cu
	}
	pc = m.Env.PyDict_SetItem(m, c, iq, ax)
	a = m.M
	ir = pc
cv:
	is = 0
	if is <= ir {
		goto cw
	}
	i = is
	j = 53
	g = ax
	k = p
	l = c
	n = h
	goto b
cu:
	pd = m.Env.PyObject_SetItem(m, c, iq, ax)
	a = m.M
	ir = pd
	goto cv
cw:
	it = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < it {
		goto a0
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iu
	if iu != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a0:
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		C = 58
		D = 0
		E = p
		F = c
		G = h
		goto f
	}
	iv = 58
	iw = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[243])))
	pf = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[264])))
	pg = m.Env.PyDict_SetItem(m, ay, pe, pf)
	a = m.M
	if !(0 <= pg) {
		i = 0
		j = iv
		g = ay
		k = p
		l = c
		n = h
		goto b
	}
	bM = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[265])))
	pi = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[226])))
	pj = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[181])))
	pk = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[266])))
	az = Fn11234(m, bM+935144, ph, pi, pj, pk)
	a = m.M
	if az == 0 {
		i = 0
		j = iv
		g = ay
		k = p
		l = c
		n = h
		goto b
	}
	pl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ay
	bN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bN {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN + 1
	if bN == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN
	if bN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
x:
	pm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pn = m.G16
	po = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[258])))
	if pm != pn {
		goto cx
	}
	pp = m.Env.PyDict_SetItem(m, c, ix, az)
	a = m.M
	iy = pp
cy:
	if 0 <= iy {
		goto cz
	}
	r = az
	s = 58
	t = p
	u = c
	v = h
	goto c
cx:
	pq = m.Env.PyObject_SetItem(m, c, ix, az)
	a = m.M
	iy = pq
	goto cy
cz:
	iz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iz {
		goto a1
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iA
	if iA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a1:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		C = 67
		D = 0
		E = p
		F = c
		G = h
		goto f
	}
	iB = 67
	iC = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[267])))
	ps = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[187])))
	pt = m.Env.PyDict_SetItem(m, ab, pr, ps)
	a = m.M
	if pt < 0 {
		r = ab
		s = iB
		t = p
		u = c
		v = h
		goto c
	}
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		r = ab
		s = iB
		t = p
		u = c
		v = h
		goto c
	}
	do = 67
	iD = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[267])))
	pv = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[268])))
	pw = m.Env.PyDict_SetItem(m, ac, pu, pv)
	a = m.M
	if pw < 0 {
		i = ab
		j = do
		g = ac
		k = p
		l = c
		n = h
		goto b
	}
	iE = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[243])))
	py = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[229])))
	pz = m.Env.PyDict_SetItem(m, ac, px, py)
	a = m.M
	if pz < 0 {
		i = ab
		j = do
		g = ac
		k = p
		l = c
		n = h
		goto b
	}
	bO = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[269])))
	pB = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[226])))
	pC = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[181])))
	pD = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[270])))
	an = Fn11234(m, bO+935160, pA, pB, pC, pD)
	a = m.M
	if an == 0 {
		i = ab
		j = do
		g = ac
		k = p
		l = c
		n = h
		goto b
	}
	pE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = ab
	iF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iF {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = iF + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = ac
	iG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iG {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = iG + 1
cB:
	iH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iH {
		goto a2
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iI
	if iI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a2:
	iJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iJ {
		goto a3
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iK
	if iK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a3:
	pF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pG = m.G16
	pH = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[199])))
	if pF != pG {
		goto cC
	}
	pI = m.Env.PyDict_SetItem(m, c, iL, an)
	a = m.M
	iM = pI
cD:
	if 0 <= iM {
		goto cE
	}
	C = 67
	D = an
	E = p
	F = c
	G = h
	goto f
cC:
	pJ = m.Env.PyObject_SetItem(m, c, iL, an)
	a = m.M
	iM = pJ
	goto cD
cE:
	iN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iN {
		goto a4
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iO
	if iO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a4:
	dp = 70
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		C = dp
		D = 0
		E = p
		F = c
		G = h
		goto f
	}
	iP = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[243])))
	pL = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[229])))
	pM = m.Env.PyDict_SetItem(m, aA, pK, pL)
	a = m.M
	if pM < 0 {
		C = dp
		D = aA
		E = p
		F = c
		G = h
		goto f
	}
	bP = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[271])))
	pO = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[226])))
	pP = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[181])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[272])))
	aB = Fn11234(m, bP+935176, pN, pO, pP, pQ)
	a = m.M
	if aB == 0 {
		C = dp
		D = aA
		E = p
		F = c
		G = h
		goto f
	}
	pR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = aA
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bQ {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bQ + 1
	if bQ == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bQ
	if bQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
y:
	pS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pT = m.G16
	pU = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[273])))
	if pS != pT {
		goto cF
	}
	pV = m.Env.PyDict_SetItem(m, c, iQ, aB)
	a = m.M
	iR = pV
cG:
	iS = 0
	if iS <= iR {
		goto cH
	}
	i = iS
	j = 70
	g = aB
	k = p
	l = c
	n = h
	goto b
cF:
	pW = m.Env.PyObject_SetItem(m, c, iQ, aB)
	a = m.M
	iR = pW
	goto cG
cH:
	iT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iT {
		goto a5
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iU
	if iU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a5:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		C = 78
		D = 0
		E = p
		F = c
		G = h
		goto f
	}
	dq = 0
	iV = 78
	iW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[243])))
	pY = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[252])))
	pZ = m.Env.PyDict_SetItem(m, aC, pX, pY)
	a = m.M
	if pZ < dq {
		i = dq
		j = iV
		g = aC
		k = p
		l = c
		n = h
		goto b
	}
	bR = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[274])))
	p1 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[226])))
	p2 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[181])))
	p3 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[275])))
	aD = Fn11234(m, bR+935192, p0, p1, p2, p3)
	a = m.M
	if aD == 0 {
		i = dq
		j = iV
		g = aC
		k = p
		l = c
		n = h
		goto b
	}
	p4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = aC
	bS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bS {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS + 1
	if bS == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS
	if bS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
z:
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p6 = m.G16
	p7 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[255])))
	if p5 != p6 {
		goto cI
	}
	p8 = m.Env.PyDict_SetItem(m, c, iX, aD)
	a = m.M
	iY = p8
cJ:
	if 0 <= iY {
		goto cK
	}
	C = 78
	D = aD
	E = p
	F = c
	G = h
	goto f
cI:
	p9 = m.Env.PyObject_SetItem(m, c, iX, aD)
	a = m.M
	iY = p9
	goto cJ
cK:
	iZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iZ {
		goto a6
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = i0
	if i0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a6:
	dr = 0
	i1 = 50
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[256])))
	a4 = Fn11232(m, p, qb, h, c, dr)
	a = m.M
	if a4 == dr {
		C = i1
		D = dr
		E = p
		F = c
		G = h
		goto f
	}
	qc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	i2 = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[181])))
	qe = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[256])))
	qf = m.Env.PyDict_SetItem(m, qd, qe, a4)
	a = m.M
	if !(0 <= qf) {
		C = i1
		D = a4
		E = p
		F = c
		G = h
		goto f
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < i3 {
		goto a7
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = i4
	if i4 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a7:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i5 {
		goto a8
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i6
	if i6 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a8:
	i7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i7 {
		goto a9
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i8
	if i8 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a9:
	i9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i9 {
		goto ba
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ja
	if ja != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ba:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		d = b
		e = am
		f = 82
		goto a
	}
	jb = 0
	ds = 82
	jc = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[258])))
	qh = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[264])))
	qi = m.Env.PyDict_SetItem(m, ae, qg, qh)
	a = m.M
	if qi < jb {
		J = ds
		K = jb
		L = ae
		goto e
	}
	dt = 0
	jd = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[243])))
	qk = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[229])))
	ql = m.Env.PyDict_SetItem(m, ae, qj, qk)
	a = m.M
	if ql < dt {
		J = ds
		K = dt
		L = ae
		goto e
	}
	bT = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[276])))
	qn = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[226])))
	qo = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[181])))
	qp = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[277])))
	aH = Fn11234(m, bT+935208, qm, qn, qo, qp)
	a = m.M
	if aH == 0 {
		J = ds
		K = dt
		L = ae
		goto e
	}
	qq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+76)) = ae
	bU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bU {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bU + 1
	if bU == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bU
	if bU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	je = 0
	jf = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[181])))
	qs = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[276])))
	qt = m.Env.PyDict_SetItem(m, qr, qs, aH)
	a = m.M
	if !(je <= qt) {
		x = b
		y = 82
		z = je
		A = aH
		goto d
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jg {
		goto bb
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jh
	if jh != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bb:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		d = b
		e = am
		f = 86
		goto a
	}
	ji = 0
	du = 86
	jj = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[278])))
	qv = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[279])))
	qw = m.Env.PyDict_SetItem(m, af, qu, qv)
	a = m.M
	if qw < ji {
		x = b
		y = du
		z = ji
		A = af
		goto d
	}
	dv = 0
	jk = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[243])))
	qy = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[229])))
	qz = m.Env.PyDict_SetItem(m, af, qx, qy)
	a = m.M
	if qz < dv {
		x = b
		y = du
		z = dv
		A = af
		goto d
	}
	bV = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[280])))
	qB = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[226])))
	qC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[181])))
	qD = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[281])))
	aI = Fn11234(m, bV+935224, qA, qB, qC, qD)
	a = m.M
	if aI == 0 {
		x = b
		y = du
		z = dv
		A = af
		goto d
	}
	qE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+76)) = af
	bW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bW {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bW + 1
	if bW == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bW
	if bW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	jl = 0
	jm = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[181])))
	qG = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[280])))
	qH = m.Env.PyDict_SetItem(m, qF, qG, aI)
	a = m.M
	if !(jl <= qH) {
		J = 86
		K = jl
		L = aI
		goto e
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jn {
		goto bc
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jo
	if jo != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bc:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		d = b
		e = am
		f = 90
		goto a
	}
	jp = 0
	dw = 90
	jq = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[278])))
	qJ = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[279])))
	qK = m.Env.PyDict_SetItem(m, ag, qI, qJ)
	a = m.M
	if qK < jp {
		J = dw
		K = jp
		L = ag
		goto e
	}
	dx = 0
	jr = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[243])))
	qM = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[229])))
	qN = m.Env.PyDict_SetItem(m, ag, qL, qM)
	a = m.M
	if qN < dx {
		J = dw
		K = dx
		L = ag
		goto e
	}
	bX = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[282])))
	qP = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[226])))
	qQ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[181])))
	qR = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[283])))
	aJ = Fn11234(m, bX+935240, qO, qP, qQ, qR)
	a = m.M
	if aJ == 0 {
		J = dw
		K = dx
		L = ag
		goto e
	}
	qS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = ag
	bY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bY {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bY + 1
	if bY == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bY
	if bY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
C:
	js = 0
	jt = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[181])))
	qU = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[282])))
	qV = m.Env.PyDict_SetItem(m, qT, qU, aJ)
	a = m.M
	if !(js <= qV) {
		x = b
		y = 90
		z = js
		A = aJ
		goto d
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ju {
		goto bd
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jv
	if jv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bd:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		d = b
		e = am
		f = 99
		goto a
	}
	jw = 0
	bZ = 99
	jx = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[258])))
	qX = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[284])))
	qY = m.Env.PyDict_SetItem(m, U, qW, qX)
	a = m.M
	if qY < jw {
		x = b
		y = bZ
		z = jw
		A = U
		goto d
	}
	jy = 0
	jz = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[285])))
	q0 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[286])))
	q1 = m.Env.PyDict_SetItem(m, U, qZ, q0)
	a = m.M
	if q1 < jy {
		x = b
		y = bZ
		z = jy
		A = U
		goto d
	}
	jA = 0
	jB = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[227])))
	q3 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[287])))
	q4 = m.Env.PyDict_SetItem(m, U, q2, q3)
	a = m.M
	if q4 < jA {
		x = b
		y = bZ
		z = jA
		A = U
		goto d
	}
	dy = 0
	jC = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[243])))
	q6 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[288])))
	q7 = m.Env.PyDict_SetItem(m, U, q5, q6)
	a = m.M
	if q7 < dy {
		x = b
		y = bZ
		z = dy
		A = U
		goto d
	}
	b0 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[289])))
	q9 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[226])))
	ra = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[181])))
	rb = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[290])))
	aE = Fn11234(m, b0+935256, q8, q9, ra, rb)
	a = m.M
	if aE == 0 {
		x = b
		y = bZ
		z = dy
		A = U
		goto d
	}
	rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	rd = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(aE)+64)) = dz
	jD = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < jD {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = jD + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = U
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b1 + 1
	if b1 == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	jE = 0
	jF = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[181])))
	rf = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[289])))
	rg = m.Env.PyDict_SetItem(m, re, rf, aE)
	a = m.M
	if !(jE <= rg) {
		J = 99
		K = jE
		L = aE
		goto e
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jG {
		goto be
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jH
	if jH != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
be:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		d = b
		e = am
		f = 119
		goto a
	}
	jI = 0
	b2 = 119
	jJ = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[240])))
	ri = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[241])))
	rj = m.Env.PyDict_SetItem(m, V, rh, ri)
	a = m.M
	if rj < jI {
		J = b2
		K = jI
		L = V
		goto e
	}
	jK = 0
	jL = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[285])))
	rl = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[286])))
	rm = m.Env.PyDict_SetItem(m, V, rk, rl)
	a = m.M
	if rm < jK {
		J = b2
		K = jK
		L = V
		goto e
	}
	jM = 0
	jN = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[227])))
	ro = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[248])))
	rp = m.Env.PyDict_SetItem(m, V, rn, ro)
	a = m.M
	if rp < jM {
		J = b2
		K = jM
		L = V
		goto e
	}
	dA = 0
	jO = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[243])))
	rr = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[279])))
	rs = m.Env.PyDict_SetItem(m, V, rq, rr)
	a = m.M
	if rs < dA {
		J = b2
		K = dA
		L = V
		goto e
	}
	b3 = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[292])))
	ru = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[226])))
	rv = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[181])))
	rw = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[293])))
	aK = Fn11234(m, b3+935272, rt, ru, rv, rw)
	a = m.M
	if aK == 0 {
		J = b2
		K = dA
		L = V
		goto e
	}
	rx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = V
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b4 + 1
	if b4 == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b4
	if b4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	jP = 0
	jQ = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[181])))
	rz = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[292])))
	rA = m.Env.PyDict_SetItem(m, ry, rz, aK)
	a = m.M
	if !(jP <= rA) {
		x = b
		y = 119
		z = jP
		A = aK
		goto d
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jR {
		goto bf
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jS
	if jS != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bf:
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv == 0 {
		d = b
		e = am
		f = 136
		goto a
	}
	jT = 0
	jU = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[181])))
	rC = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[294])))
	rD = m.Env.PyDict_SetItem(m, rB, rC, bv)
	a = m.M
	if !(jT <= rD) {
		x = b
		y = 136
		z = jT
		A = bv
		goto d
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jV {
		goto bg
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jW
	if jW != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bg:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		d = b
		e = am
		f = 139
		goto a
	}
	jX = 0
	dB = 139
	jY = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[295])))
	rF = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[296])))
	rG = m.Env.PyDict_SetItem(m, ah, rE, rF)
	a = m.M
	if rG < jX {
		x = b
		y = dB
		z = jX
		A = ah
		goto d
	}
	dC = 0
	jZ = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[243])))
	rI = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[229])))
	rJ = m.Env.PyDict_SetItem(m, ah, rH, rI)
	a = m.M
	if rJ < dC {
		x = b
		y = dB
		z = dC
		A = ah
		goto d
	}
	b5 = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[297])))
	rL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[226])))
	rM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[181])))
	rN = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[298])))
	aL = Fn11234(m, b5+935288, rK, rL, rM, rN)
	a = m.M
	if aL == 0 {
		x = b
		y = dB
		z = dC
		A = ah
		goto d
	}
	rO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = ah
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b6 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b6 + 1
	if b6 == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b6
	if b6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
F:
	j0 = 0
	j1 = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[181])))
	rQ = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[297])))
	rR = m.Env.PyDict_SetItem(m, rP, rQ, aL)
	a = m.M
	if !(j0 <= rR) {
		J = 139
		K = j0
		L = aL
		goto e
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < j2 {
		goto bh
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = j3
	if j3 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bh:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		d = b
		e = am
		f = 149
		goto a
	}
	j4 = 0
	dD = 149
	j5 = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[295])))
	rT = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[296])))
	rU = m.Env.PyDict_SetItem(m, ai, rS, rT)
	a = m.M
	if rU < j4 {
		J = dD
		K = j4
		L = ai
		goto e
	}
	dE = 0
	j6 = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[243])))
	rW = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[229])))
	rX = m.Env.PyDict_SetItem(m, ai, rV, rW)
	a = m.M
	if rX < dE {
		J = dD
		K = dE
		L = ai
		goto e
	}
	b7 = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[299])))
	rZ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[226])))
	r0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[181])))
	r1 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[300])))
	aM = Fn11234(m, b7+935304, rY, rZ, r0, r1)
	a = m.M
	if aM == 0 {
		J = dD
		K = dE
		L = ai
		goto e
	}
	r2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+76)) = ai
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b8 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b8 + 1
	if b8 == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b8
	if b8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
G:
	j7 = 0
	j8 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[181])))
	r4 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[299])))
	r5 = m.Env.PyDict_SetItem(m, r3, r4, aM)
	a = m.M
	if !(j7 <= r5) {
		x = b
		y = 149
		z = j7
		A = aM
		goto d
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < j9 {
		goto bi
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ka
	if ka != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bi:
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		goto g
	}
	kb = 0
	kc = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[181])))
	r7 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[301])))
	r8 = m.Env.PyDict_SetItem(m, r6, r7, bw)
	a = m.M
	if !(kb <= r8) {
		x = b
		y = 1
		z = kb
		A = bw
		goto d
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kd {
		aF = b
		goto h
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ke
	if ke != 0 {
		aF = b
		goto h
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aF = b
	goto h
bn:
	sg = m.Env.PyErr_Occurred(m)
	a = m.M
	if sg != 0 {
		aF = d
		goto h
	}
	sh = m.G1
	si = m.G3
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	m.Env.PyErr_SetString(m, sj, sh+18413)
	a = m.M
	aF = d
	goto h
bp:
	kH = 0
	goto bq
}
