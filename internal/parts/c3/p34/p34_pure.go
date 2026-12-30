//go:build !arm64 && !amd64

package p34

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p33"
	"unsafe"
)

func Fn2624(m *base.Module, l0 int32) int32 {
	a := m.M
	var nT, d, nU, eU, nV, nW, nX, eV, eW, c1, dE, eX, eY, eZ, e0, e1 int32
	var e2, dF, nY, nZ, n0, n1, dG, e3, dH, e4, n2, e5, dI, n3, e6, n4 int32
	var e7, e8, e9, fa, fb, fc, fd, dJ, al, cd, fe, ff, dK, n5, n6, bR int32
	var c2, bw, n7, n8, fg, fh, n9, fi, fj, dL, ce, oa, ob, dM, c3, dN int32
	var dO, c4, c5, dP, c6, dQ, dR, oc, od, fk, fl, c7, oe, c8, fm, fn int32
	var of, fo, fp, og, c9, fq, oh, fr, oi, fs, oj, ft, fu, fv, dS, fw int32
	var ok, ol, om, fx, aK, on, fy, aV, oo, fz, op, fA, oq, fB, or, fC int32
	var os, fD, ot, fE, ou, fF, ov, fG, ow, fH, ox, oy, fI, cf, fJ, fK int32
	var fL, fM, oz, oA, fN, oB, oC, oD, oE, dT, oF, oG, oH, oI, dU, oJ int32
	var oK, fO, oL, oM, oN, oO, oP, oQ, dV, oR, bS, oS, oT, bx, fP, oU int32
	var fQ, bT, da, fR, oV, oW, oX, fS, fT, fU, fV, fW, dW, oY, oZ, o0 int32
	var o1, o2, o3, Q, fX, db, u, fY, fZ, dX, v, dY, f0, o4, o5, t int32
	var f1, o6, o7, f2, f3, f4, E, bU, am, f5, f6, o8, o9, pa, f7, f8 int32
	var pb, pc, pd, f9, ga, pe, pf, pg, ph, pi, pj, gb, pk, pl, gc, gd int32
	var ge, gf, aN, gg, dZ, pm, pn, po, pp, an, gh, gi, pq, pr, ps, gj int32
	var gk, pt, pu, pv, gl, gm, pw, px, py, gn, gp, pz, pA, pB, d0, gq int32
	var pC, pD, pE, cg, pF, pG, pH, pI, aO, pJ, pK, gr, gs, gt, gu, gv int32
	var gw, pL, pM, pN, gx, pO, pP, gy, gz, gA, gB, bi, gC, gD, gE, pQ int32
	var pR, pS, ch, pT, pU, pV, pW, ba, pX, ci, pY, pZ, p0, gF, p1, p2 int32
	var gG, gH, gI, gJ, gK, gL, p3, p4, bj, p5, gM, gN, gO, gP, p6, p7 int32
	var p8, gQ, gR, gS, gT, gU, gV, gW, gX, p9, qa, bV, R, gY, gZ, g0 int32
	var g1, dc, w, g2, g3, d1, F, d2, g4, qb, qc, A, g5, qd, qe, g6 int32
	var g7, g8, ao, ap, g9, dd, ha, qf, qg, qh, hb, hc, qi, qj, qk, d3 int32
	var hd, ql, qm, qn, cj, qo, qp, qq, qr, aW, qs, qt, ck, qu, qv, qw int32
	var he, qx, qy, hf, hg, hh, hi, qz, qA, bk, qB, hj, hk, hl, hm, qC int32
	var qD, qE, hn, ho, hp, hq, hr, hs, ht, hu, qF, qG, bW, S, hv, hw int32
	var hx, de, x, hy, hz, d4, G, d5, hA, qH, qI, B, hB, qJ, qK, hC int32
	var hD, hE, aq, ar, hF, df, hG, qL, qM, qN, hH, hI, qO, qP, qQ, d6 int32
	var hJ, qR, qS, qT, cl, qU, qV, qW, qX, aX, qY, qZ, cm, q0, q1, q2 int32
	var hK, q3, q4, hL, hM, hN, hO, q5, q6, bl, q7, hP, hQ, hR, hS, q8 int32
	var q9, ra, hT, hU, hV, hW, hX, hY, hZ, h0, rb, rc, bX, T, h1, h2 int32
	var h3, d7, ag, h4, h5, h6, aL, d8, h7, rd, re, aj, h8, rf, rg, h9 int32
	var ia, d9, dg, bm, as, ib, ic, rh, ri, rj, id, ie, rk, rl, rm, ea int32
	var ig, rn, ro, rp, cn, rq, rr, rs, rt, aY, ru, rv, co, rw, rx, ry int32
	var ih, rz, rA, ii, ij, ik, il, rB, rC, bn, im, rD, in, io, ip, iq int32
	var rE, rF, rG, ir, is, it, iu, iv, iw, ix, iy, rH, rI, bY, H, iz int32
	var iA, iB, ah, iC, iD, bZ, iE, aM, dh, eb, iF, rJ, rK, ak, iG, iH int32
	var rL, rM, iI, iJ, di, bo, at, iK, iL, rN, rO, rP, iM, iN, rQ, rR int32
	var rS, ec, iO, rT, rU, rV, cp, rW, rX, rY, rZ, aZ, r0, r1, cq, r2 int32
	var r3, r4, iP, r5, r6, iQ, iR, iS, iT, r7, r8, bp, iU, iV, iW, iX int32
	var iY, iZ, r9, i0, i1, i2, i3, sa, sb, sc, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, sd, se, b0, jc, jd, I, ed, je, jf, jg, U, jh, ji, jj int32
	var au, dj, cr, ee, jk, sf, sg, ai, jl, jm, sh, si, jn, jo, dk, bb int32
	var a0, jp, jq, sj, sk, sl, jr, js, sm, sn, so, ef, jt, sp, sq, sr int32
	var cs, ss, st, su, sv, a1, sw, sx, ct, sy, sz, sA, ju, sB, sC, jv int32
	var jw, jx, jy, sD, sE, bq, jz, jA, jB, jC, jD, sF, jE, jF, jG, jH int32
	var sG, sH, sI, jI, jJ, jK, jL, jM, jN, jO, jP, sJ, sK, b1, V, eg int32
	var jQ, jR, jS, dl, y, jT, jU, eh, J, ei, jV, sL, sM, C, jW, sN int32
	var sO, jX, jY, jZ, av, b2, aw, j0, j1, sP, sQ, sR, j2, j3, sS, sT int32
	var sU, ej, j4, sV, sW, sX, cu, sY, sZ, s0, s1, a2, s2, s3, cv, s4 int32
	var s5, s6, j5, s7, s8, j6, j7, j8, j9, s9, ta, br, tb, ka, kb, kc int32
	var kd, tc, td, te, ke, kf, kg, kh, ki, kj, kk, kl, tf, tg, b3, W int32
	var km, kn, ko, kp, dm, z, kq, kr, ek, K, el, ks, th, ti, D, kt int32
	var tj, tk, ku, kv, kw, ax, ay, kx, dn, ky, tl, tm, tn, kz, kA, to int32
	var tp, tq, em, kB, tr, ts, tt, cw, tu, tv, tw, tx, a3, ty, tz, cx int32
	var tA, tB, tC, kC, tD, tE, kD, kE, kF, kG, tF, tG, bs, tH, kH, kI int32
	var kJ, kK, tI, tJ, tK, kL, kM, kN, kO, kP, kQ, kR, kS, tL, tM, L int32
	var kT, az, en, kU, kV, a4, kW, kX, do, kY, kZ, tN, bc, k0, tO, tP int32
	var k1, k2, tQ, tR, by, tS, k3, k4, tT, tU, tV, k5, k6, k7, k8, k9 int32
	var la, lb, lc, tW, tX, N, ld, le, aA, lf, lg, lh, a5, dp, eo, li int32
	var tY, tZ, bd, lj, t0, t1, lk, ll, t2, t3, bz, t4, lm, ln, t5, t6 int32
	var t7, lo, lp, lq, lr, ls, lt, lu, lv, t8, t9, O, lw, aB, ep, lx int32
	var ly, a6, lz, dq, eq, lA, ua, ub, be, lB, uc, ud, lC, lD, ue, uf int32
	var bA, lE, ug, lF, lG, uh, ui, uj, lH, lI, lJ, lK, lL, lM, lN, lO int32
	var uk, ul, b4, X, lP, lQ, lR, dr, aC, lS, lT, er, a7, es, lU, um int32
	var un, bf, lV, uo, up, lW, lX, uq, ur, bB, us, lY, lZ, ut, uu, uv int32
	var l1, l2, l3, l4, l5, l6, l7, l8, uw, ux, b5, Y, l9, ma, mb, et int32
	var aD, mc, md, me, a8, eu, mf, uy, uz, bg, mg, uA, uB, mh, mi, mj int32
	var uC, uD, bC, uE, mk, ml, uF, uG, uH, mm, mn, mo, mp, mq, mr, ms int32
	var mt, uI, uJ, b6, P, mu, mv, mw, aE, mx, my, ev, cy, a9, ew, mz int32
	var uK, uL, bh, mA, uM, uN, mB, mC, uO, uP, bD, uQ, mD, mE, uR, uS int32
	var uT, mF, mG, mH, mI, mJ, mK, mL, mM, b7, mN, mO, uU, uV, uW, mP int32
	var mQ, ex, ey, ez, eA, mR, cz, cA, cB, cC, mS, ds, mT, mU, cD, cE int32
	var cF, cG, cH, cI, mV, b8, b9, mW, mX, mY, mZ, m0, m1, ca, cb, m2 int32
	var eB, m3, bE, bF, bG, bH, bI, bJ, bK, eC, eD, eE, eF, m4, m5, eG int32
	var eH, m6, m7, eI, dt, du, dv, dw, dx, m8, m9, na, nb, nc, nd, eJ int32
	var ne, bL, bM, bN, bO, bP, nf, cc, eK, eL, dy, dz, dA, dB, dC, ng int32
	var nh, ni, nj, nk, nl, nm, nn, no, np, nq, eM, eN, aP, aQ, aR, aS int32
	var aT, aU, nr, l, k, n, o, p, q, r, s, ns, nt, Z, aa, ab int32
	var ac, ad, ae, af, nu, nv, cJ, cK, cL, cM, cN, cO, e, f, g, h int32
	var i, j, nw, nx, cP, cQ, cR, cS, cT, aF, aG, aH, aI, aJ, ny, nz int32
	var cU, cV, bQ, cW, nA, nB, bt, bu, bv, nC, nD, cX, cY, cZ, c0, nE int32
	var nF, nG, eO, eP, nH, nI, uX, uY, uZ, eQ, eR, nJ, nK, nL, nM, nN int32
	var b, c, u0, nO, u1, u2, eS, nP, dD, u3, nQ, nR, u4, u5, u6, u7 int32
	var u8, u9, nS, eT int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n2, pJ, pK, pX, p5, qs, qt, qB, qY, qZ, q7, ru, rv, rD, r0, r1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r9, sw, sx, sF, s2, s3, tb, ty, tz, tH, tS, t4, ug, us, uE, uQ
	nT = m.G0
	d = nT - 256
	m.G0 = d
	nU = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[0])))
	if eU == 0 {
		goto b8
	}
	if eU != l0 {
		goto b9
	}
	eT = 0
K:
	m.G0 = d + 256
	return eT
b8:
	eV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eV {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eV + 1
ca:
	eW = m.G1
	*(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[0]))) = l0
	c1 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[1]))) = c1
	dE = 0
	if c1 != 0 {
		goto cb
	}
	b = dE
	c = 1
a:
	u0 = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[0])))
	if nO == 0 {
		goto cc
	}
	u1 = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[1])))
	if b^1|base.B2i32(u2 == 0) != 0 {
		dD = nO
		goto cd
	}
	eS = m.G1
	Fn2639(m, eS+17461, c, eS+1655)
	a = m.M
	nP = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[0])))
	if nP == 0 {
		goto h
	}
	dD = nP
cd:
	u3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[0]))) = 0
	nQ = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < nQ {
		goto h
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = nR
	if nR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
h:
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[0])))
	if u9 != 0 {
		goto ce
	}
	nS = -1
cf:
	eT = nS
	goto K
b9:
	nV = m.G1
	nW = m.G6
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	m.Env.PyErr_SetString(m, nX, nV+98929)
	a = m.M
	eT = -1
	goto K
cb:
	eX = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eX {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eX + 1
cg:
	eY = m.G1
	eZ = m.Env.PyImport_AddModuleRef(m, eY+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[2]))) = eZ
	if eZ == 0 {
		b = dE
		c = 1
		goto a
	}
	e0 = m.G1
	e1 = m.Env.PyImport_AddModuleRef(m, e0+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[3]))) = e1
	if e1 == 0 {
		b = dE
		c = 1
		goto a
	}
	e2 = 0
	dF = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[0])))
	nZ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[2])))
	n0 = m.Env.PyObject_SetAttrString(m, nY, dF+82552, nZ)
	a = m.M
	if !(e2 <= n0) {
		b = e2
		c = 1
		goto a
	}
	n1 = m.G7
	dG = *(*int32)(unsafe.Add(a, uint32(n1)))
	if dG&-65536 == 51314688 {
		goto ch
	}
	e3 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(dG) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(dG)>>(uint(e3)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	dH = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dH + 17466
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dH + 45249
	e4 = d + 48
	n2 = m.Env.PyOS_snprintf(m, e4, int32(200), dH+66868, d+e3)
	a = m.M
	e5 = 1
	dI = 0
	n3 = m.Env.PyErr_WarnEx(m, dI, e4, e5)
	a = m.M
	if n3 < dI {
		b = dI
		c = e5
		goto a
	}
ch:
	e6 = 0
	n4 = m.G1
	e7 = m.Env.PyTuple_New(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[4]))) = e7
	if e7 == 0 {
		b = e6
		c = 1
		goto a
	}
	e8 = 0
	e9 = m.G1
	fa = m.Env.PyBytes_FromStringAndSize(m, e9+102944, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[5]))) = fa
	if fa == 0 {
		b = e8
		c = 1
		goto a
	}
	fb = 0
	fc = m.G1
	fd = m.Env.PyUnicode_FromStringAndSize(m, fc+102944, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[6]))) = fd
	if fd == 0 {
		b = fb
		c = 1
		goto a
	}
	dJ = 0
	al = m.Env.PyBytes_FromStringAndSize(m, dJ, int32(3240))
	a = m.M
	if al == dJ {
		b = dJ
		c = 1
		goto a
	}
	cd = al + 16
	fe = 0
	ff = fe
	dK = fe
ci:
	n5 = m.G1
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n5+193104+dK))))
	bR = ff
	c2 = n6 | 65280
	bw = dK + 1
cj:
	if c2&1 == 0 {
		goto ck
	}
	n7 = m.G1
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7+193104+bw))))
	*(*uint8)(unsafe.Add(a, uint32(cd+bR))) = uint8(n8)
	fg = 1
	c4 = bR + fg
	c5 = bw + fg
cl:
	if 3240 <= uint32(c4) {
		goto cm
	}
	if c2&512 == 0 {
		ff = c4
		dK = c5
		goto ci
	}
	bR = c4
	c2 = int32(uint32(c2) >> 1)
	bw = c5
	goto cj
cm:
	if c5 != 1490 {
		goto cn
	}
	dP = 0
	c6 = dP
	dQ = dP
	dR = dP
co:
	oc = m.G1
	od = int32(*(*uint16)(unsafe.Add(a, uint32(oc+192768+c6))))
	fk = od & 1023
	fl = 0
	c7 = m.Env.PyUnicode_DecodeUTF8(m, cd+dQ, fk, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c7
	if c7 == fl {
		c8 = c7
		goto L
	}
	if uint32(dR) < 23 {
		c8 = c7
		goto L
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	oe = *(*int32)(unsafe.Add(a, uint32(d)+48))
	c8 = oe
L:
	if c8 != 0 {
		goto cp
	}
	fm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fm {
		goto M
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fn
	if fn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	nN = 1
cq:
	b = 0
	c = nN
	goto a
ck:
	fh = bw + 2
	n9 = m.G1
	fi = n9 + 193104 + bw
	fj = int32(*(*int8)(unsafe.Add(a, uint32(fi))))
	dL = fj & 255
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(fi+1))))
	if fj <= -1 {
		goto cr
	}
	dM = fh
	c3 = ce
	dN = dL
N:
	dO = c3 + 3
	if dO == 0 {
		goto cs
	}
	base.MemoryCopy(m, cd+bR, cd+(bR-(dN+c3))+-3, dO)
cs:
	c4 = dO + bR
	c5 = dM
	goto cl
cr:
	if !(base.I32_extend8_s(ce) < 0) {
		dM = fh
		c3 = ce & 31
		dN = ce<<2&384 + dL
		goto N
	}
	oa = m.G1
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(oa+193104+bw+2))))
	dM = bw + 3
	c3 = ob
	dN = ce<<7&16256 + dL
	goto N
O:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	b = nL
	c = nM
	goto a
cn:
	uX = m.G1
	uY = m.G6
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	m.Env.PyErr_SetString(m, uZ, uX+66037)
	a = m.M
	eQ = 1
	eR = 0
	nJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < nJ {
		b = eR
		c = eQ
		goto a
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = nK
	if nK != 0 {
		b = eR
		c = eQ
		goto a
	}
	nL = eR
	nM = eQ
	goto O
ct:
	og = m.G1
	c9 = cd + fo
	fq = m.Env.PyBytes_FromStringAndSize(m, c9, int32(84))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[7]))) = fq
	if fq == 0 {
		goto p
	}
	oh = m.G1
	fr = m.Env.PyBytes_FromStringAndSize(m, c9+84, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[8]))) = fr
	if fr == 0 {
		goto p
	}
	oi = m.G1
	fs = m.Env.PyBytes_FromStringAndSize(m, c9+184, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[9]))) = fs
	if fs == 0 {
		goto p
	}
	oj = m.G1
	ft = m.Env.PyBytes_FromStringAndSize(m, c9+218, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[10]))) = ft
	if ft == 0 {
		goto p
	}
	fu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fu {
		goto P
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fv
	if fv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	dS = 156
cu:
	fw = 1
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok+882852+dS)))
	om = m.Env.PyObject_Hash(m, ol)
	a = m.M
	if om == -1 {
		nN = fw
		goto cq
	}
	fx = dS + 4
	if fx != 504 {
		dS = fx
		goto cu
	}
	aK = 0
	on = m.G1
	fy = m.Env.PyLong_FromLong(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[11]))) = fy
	if fy == aK {
		b = aK
		c = fw
		goto a
	}
	aV = 1
	oo = m.G1
	fz = m.Env.PyLong_FromLong(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[12]))) = fz
	if fz == 0 {
		b = aK
		c = aV
		goto a
	}
	op = m.G1
	fA = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[13]))) = fA
	if fA == 0 {
		b = aK
		c = aV
		goto a
	}
	oq = m.G1
	fB = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[14]))) = fB
	if fB == 0 {
		b = aK
		c = aV
		goto a
	}
	or = m.G1
	fC = m.Env.PyLong_FromLong(m, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[15]))) = fC
	if fC == 0 {
		b = aK
		c = aV
		goto a
	}
	os = m.G1
	fD = m.Env.PyLong_FromLong(m, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[16]))) = fD
	if fD == 0 {
		b = aK
		c = aV
		goto a
	}
	ot = m.G1
	fE = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[17]))) = fE
	if fE == 0 {
		b = aK
		c = aV
		goto a
	}
	ou = m.G1
	fF = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[18]))) = fF
	if fF == 0 {
		b = aK
		c = aV
		goto a
	}
	ov = m.G1
	fG = m.Env.PyLong_FromLong(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[19]))) = fG
	if fG == 0 {
		b = aK
		c = aV
		goto a
	}
	ow = m.G1
	fH = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[20]))) = fH
	if fH == 0 {
		b = aK
		c = aV
		goto a
	}
	ox = m.Env.PyErr_Occurred(m)
	a = m.M
	if ox != 0 {
		goto e
	}
	oy = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = oy
	fI = 1
	cf = m.Env.PyTuple_Pack(m, fI, d)
	a = m.M
	if cf == 0 {
		goto cv
	}
	fJ = m.G1
	fK = Fn2625(m, 0, fJ+711184, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[21]))) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fL {
		fN = fK
		goto cw
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = fM
	if fM != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
cx:
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[21])))
	fN = oA
cw:
	if fN != 0 {
		goto Q
	}
cv:
	oB = m.Env.PyErr_Occurred(m)
	a = m.M
	if oB == 0 {
		goto Q
	}
	b = fI
	c = 1
	goto a
cp:
	of = m.G1
	*(*int32)(unsafe.Add(a, uint32(of+882852+c6+156))) = c8
	fo = dQ + fk
	fp = dR + 1
	if fp != 83 {
		c6 = c6 + 4
		dQ = fo
		dR = fp
		goto co
	}
	goto ct
p:
	eO = 1
	eP = 0
	nH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < nH {
		b = eP
		c = eO
		goto a
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = nI
	if nI == 0 {
		nL = eP
		nM = eO
		goto O
	}
	b = eP
	c = eO
	goto a
e:
	nG = 1
	b = nG
	c = nG
	goto a
Q:
	oC = m.Env.PyErr_Occurred(m)
	a = m.M
	if oC != 0 {
		goto e
	}
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[22])))
	if oE == 0 {
		goto cy
	}
	dT = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[0])))
	oG = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[23])))
	oH = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[24])))
	oI = m.Env.PyObject_SetAttr(m, oF, oG, oH)
	a = m.M
	if oI < 0 {
		goto e
	}
cy:
	dU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dU == 0 {
		goto e
	}
	oJ = m.G1
	oK = m.Env.PyDict_GetItemString(m, dU, oJ+17466)
	a = m.M
	if oK != 0 {
		goto cz
	}
	fO = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[0])))
	oM = m.Env.PyDict_SetItemString(m, dU, fO+17466, oL)
	a = m.M
	if oM < 0 {
		goto e
	}
cz:
	oN = Fn2626(m)
	a = m.M
	if oN < 0 {
		goto e
	}
	oO = Fn2627(m)
	a = m.M
	if oO < 0 {
		goto e
	}
	oP = Fn2628(m)
	a = m.M
	if oP < 0 {
		goto e
	}
	oQ = Fn2629(m)
	a = m.M
	if oQ < 0 {
		goto e
	}
	dV = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = oR
	bS = 1
	oS = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[26])))
	oT = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[27])))
	bx = Fn2630(m, oS, d+48, oT)
	a = m.M
	if bx == 0 {
		b = bS
		c = 5
		goto a
	}
	fP = 5
	oU = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[25])))
	bT = Fn2631(m, bx, fQ)
	a = m.M
	if bT != 0 {
		goto cA
	}
	da = 0
	aP = fP
	aQ = bx
	aR = da
	aS = da
	aT = da
	aU = da
f:
	nr = 0
	l = aP
	k = aQ
	n = nr
	o = aR
	p = aS
	q = aT
	r = aU
	s = nr
c:
	ns = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ns {
		goto R
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = nt
	if nt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if q == 0 {
		cJ = l
		cK = n
		cL = o
		cM = p
		cN = r
		cO = s
		goto u
	}
	Z = l
	aa = n
	ab = o
	ac = p
	ad = q
	ae = r
	af = s
d:
	nu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < nu {
		cJ = Z
		cK = aa
		cL = ab
		cM = ac
		cN = ae
		cO = af
		goto u
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = nv
	if nv != 0 {
		cJ = Z
		cK = aa
		cL = ab
		cM = ac
		cN = ae
		cO = af
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	cJ = Z
	cK = aa
	cL = ab
	cM = ac
	cN = ae
	cO = af
u:
	if cL == 0 {
		cP = cJ
		cQ = cK
		cR = cM
		cS = cN
		cT = cO
		goto v
	}
	e = cJ
	f = cK
	g = cL
	h = cM
	i = cN
	j = cO
b:
	nw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nw {
		cP = e
		cQ = f
		cR = h
		cS = i
		cT = j
		goto v
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nx
	if nx != 0 {
		cP = e
		cQ = f
		cR = h
		cS = i
		cT = j
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cP = e
	cQ = f
	cR = h
	cS = i
	cT = j
v:
	if cR == 0 {
		cU = cP
		cV = cQ
		bQ = cS
		cW = cT
		goto w
	}
	aF = cP
	aG = cQ
	aH = cR
	aI = cS
	aJ = cT
g:
	ny = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ny {
		cU = aF
		cV = aG
		bQ = aI
		cW = aJ
		goto w
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = nz
	if nz != 0 {
		cU = aF
		cV = aG
		bQ = aI
		cW = aJ
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	cU = aF
	cV = aG
	bQ = aI
	cW = aJ
w:
	if bQ == 0 {
		goto x
	}
	nA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < nA {
		goto x
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = nB
	if nB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
x:
	if cW == 0 {
		cX = cU
		cY = cV
		goto y
	}
	bt = cU
	bu = cV
	bv = cW
n:
	nC = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nC {
		cX = bt
		cY = bu
		goto y
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = nD
	if nD != 0 {
		cX = bt
		cY = bu
		goto y
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	cX = bt
	cY = bu
y:
	if cY == 0 {
		b = bS
		c = cX
		goto a
	}
	cZ = cX
	c0 = cY
S:
	nE = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < nE {
		b = bS
		c = cZ
		goto a
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = nF
	if nF != 0 {
		b = bS
		c = cZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	b = bS
	c = cZ
	goto a
cA:
	fR = 0
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[1])))
	oX = m.Env.PyDict_SetItem(m, oW, fQ, bT)
	a = m.M
	if !(fR <= oX) {
		fS = 0
		aP = fP
		aQ = bx
		aR = fR
		aS = fS
		aT = bT
		aU = fS
		goto f
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fT {
		goto T
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fU
	if fU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
T:
	fV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fV {
		goto U
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fW
	if fW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
U:
	dW = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[1])))
	oZ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[28])))
	o0 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[29])))
	o1 = m.Env.PyDict_SetItem(m, oY, oZ, o0)
	a = m.M
	if !(0 <= o1) {
		b = bS
		c = 7
		goto a
	}
	o2 = m.G45
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = o3
	Q = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if Q == 0 {
		b = 1
		c = 23
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fX {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fX + 1
cB:
	db = 23
	u = Fn2632(m, Q)
	a = m.M
	if u == 0 {
		nq = db
		eM = Q
		goto V
	}
	fY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fY {
		goto W
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fZ
	if fZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	dX = 0
	v = Fn2633(m, u)
	a = m.M
	if v == dX {
		nl = db
		nm = Q
		nn = u
		no = dX
		goto X
	}
	dY = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[30])))
	o4 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[31])))
	o5 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[32])))
	t = Fn2634(m, v, u, f0, f0, o4, o5)
	a = m.M
	if t == 0 {
		ng = db
		nh = Q
		ni = u
		nj = v
		nk = dX
		goto Y
	}
	if u == Q {
		goto cC
	}
	f1 = 0
	o6 = m.G1
	o7 = m.Env.PyDict_SetItemString(m, t, o6+83084, Q)
	a = m.M
	if o7 < f1 {
		aP = db
		aQ = Q
		aR = u
		aS = t
		aT = v
		aU = f1
		goto f
	}
cC:
	f2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f2 {
		goto Z
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f3
	if f3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	f4 = 0
	E = m.Env.PyList_New(m, f4)
	a = m.M
	if E != 0 {
		goto cD
	}
	bL = 23
	bM = u
	bN = t
	bO = v
	bP = f4
j:
	nf = 0
	Z = bL
	aa = nf
	ab = bM
	ac = bN
	ad = bO
	ae = bP
	af = nf
	goto d
V:
	eN = 0
	aP = nq
	aQ = eM
	aR = eN
	aS = eN
	aT = eM
	aU = eN
	goto f
X:
	np = 0
	aP = nl
	aQ = nm
	aR = nn
	aS = np
	aT = np
	aU = no
	goto f
Y:
	aP = ng
	aQ = nh
	aR = ni
	aS = 0
	aT = nj
	aU = nk
	goto f
q:
	aP = dy
	aQ = dz
	aR = dA
	aS = dB
	aT = dC
	aU = 0
	goto f
z:
	l = 39
	k = E
	n = 0
	o = u
	p = t
	q = v
	r = eK
	s = eL
	goto c
k:
	l = 39
	k = E
	n = cc
	o = u
	p = t
	q = v
	r = aN
	s = an
	goto c
aa:
	l = 47
	k = E
	n = bi
	o = u
	p = t
	q = v
	r = gD
	s = 0
	goto c
cD:
	bU = 23
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		dy = bU
		dz = E
		dA = u
		dB = t
		dC = v
		goto q
	}
	f5 = 0
	f6 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[33])))
	o9 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[34])))
	pa = m.Env.PyDict_SetItem(m, am, o8, o9)
	a = m.M
	if !(f5 <= pa) {
		l = bU
		k = E
		n = 0
		o = u
		p = t
		q = v
		r = am
		s = f5
		goto c
	}
	f7 = 0
	f8 = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[35])))
	pc = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[36])))
	pd = m.Env.PyDict_SetItem(m, am, pb, pc)
	a = m.M
	if !(f7 <= pd) {
		l = bU
		k = E
		n = 0
		o = u
		p = t
		q = v
		r = am
		s = f7
		goto c
	}
	f9 = 0
	ga = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[37])))
	pf = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[36])))
	pg = m.Env.PyDict_SetItem(m, am, pe, pf)
	a = m.M
	if !(f9 <= pg) {
		l = bU
		k = E
		n = 0
		o = u
		p = t
		q = v
		r = am
		s = f9
		goto c
	}
	ph = *(*int32)(unsafe.Add(a, uint32(t)+4))
	pi = m.G9
	pj = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[38])))
	if ph != pi {
		goto cE
	}
	pk = m.Env.PyDict_SetItem(m, t, gb, am)
	a = m.M
	gc = pk
cF:
	gd = 0
	if gd <= gc {
		goto cG
	}
	l = bU
	k = E
	n = 0
	o = u
	p = t
	q = v
	r = am
	s = gd
	goto c
cE:
	pl = m.Env.PyObject_SetItem(m, t, gb, am)
	a = m.M
	gc = pl
	goto cF
cG:
	ge = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ge {
		goto ab
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gf
	if gf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		gg = 0
		eK = gg
		eL = gg
		goto z
	}
	dZ = 0
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[37])))
	po = m.G5
	pp = m.Env.PyDict_SetItem(m, aN, pn, po)
	a = m.M
	if pp < dZ {
		eK = aN
		eL = dZ
		goto z
	}
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		eK = aN
		eL = dZ
		goto z
	}
	gh = 0
	gi = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[33])))
	pr = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[34])))
	ps = m.Env.PyDict_SetItem(m, an, pq, pr)
	a = m.M
	if ps < gh {
		cc = gh
		goto k
	}
	gj = 0
	gk = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[35])))
	pu = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[36])))
	pv = m.Env.PyDict_SetItem(m, an, pt, pu)
	a = m.M
	if pv < gj {
		cc = gj
		goto k
	}
	gl = 0
	gm = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[37])))
	px = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[39])))
	py = m.Env.PyDict_SetItem(m, an, pw, px)
	a = m.M
	if py < gl {
		cc = gl
		goto k
	}
	gn = 0
	gp = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[40])))
	pA = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[41])))
	pB = m.Env.PyDict_SetItem(m, an, pz, pA)
	a = m.M
	if pB < gn {
		cc = gn
		goto k
	}
	d0 = 0
	gq = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[42])))
	pD = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[43])))
	pE = m.Env.PyDict_SetItem(m, an, pC, pD)
	a = m.M
	if pE < d0 {
		cc = d0
		goto k
	}
	cg = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[44])))
	pG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[31])))
	pH = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[1])))
	pI = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[45])))
	aO = Fn2635(m, cg+711040, pF, pG, pH, pI)
	a = m.M
	if aO == 0 {
		cc = d0
		goto k
	}
	pJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	pK = m.Env.PyList_Append(m, E, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+68)) = aN
	gr = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gr {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gr + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = an
	gs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gs {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = gs + 1
cI:
	gt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gt {
		goto ac
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gu
	if gu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ac:
	gv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gv {
		goto ad
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gw
	if gw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ad:
	pL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	pM = m.G9
	pN = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[46])))
	if pL != pM {
		goto cJ
	}
	pO = m.Env.PyDict_SetItem(m, t, gx, aO)
	a = m.M
	gy = pO
cK:
	gz = 0
	if gz <= gy {
		goto cL
	}
	l = 39
	k = E
	n = aO
	o = u
	p = t
	q = v
	r = gz
	s = 0
	goto c
cJ:
	pP = m.Env.PyObject_SetItem(m, t, gx, aO)
	a = m.M
	gy = pP
	goto cK
cL:
	gA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gA {
		goto ae
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gB
	if gB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ae:
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi != 0 {
		goto cM
	}
	gC = 0
	gI = gC
	gJ = gC
cN:
	l = 47
	k = E
	n = 0
	o = u
	p = t
	q = v
	r = gI
	s = gJ
	goto c
cO:
	gK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gK {
		goto af
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gL
	if gL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
af:
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[30])))
	bj = Fn2636(m, v, p4, u, t)
	a = m.M
	if bj == 0 {
		dy = bU
		dz = E
		dA = u
		dB = t
		dC = v
		goto q
	}
	p5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	Fn2637(m, E, bj)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gM {
		goto ag
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gN
	if gN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	gO = 0
	gP = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[1])))
	p7 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[30])))
	p8 = m.Env.PyDict_SetItem(m, p6, p7, bj)
	a = m.M
	if gO <= p8 {
		goto cP
	}
	Z = 23
	aa = 0
	ab = u
	ac = t
	ad = v
	ae = gO
	af = bj
	goto d
cM:
	gD = 0
	gE = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[42])))
	pR = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[34])))
	pS = m.Env.PyDict_SetItem(m, bi, pQ, pR)
	a = m.M
	if pS < gD {
		goto aa
	}
	ch = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[47])))
	pU = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[31])))
	pV = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[1])))
	pW = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[48])))
	ba = Fn2635(m, ch+711056, pT, pU, pV, pW)
	a = m.M
	if ba == 0 {
		goto aa
	}
	pX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+76)) = bi
	ci = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ci {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ci + 1
	if ci == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ci
	if ci != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
A:
	pY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	pZ = m.G9
	p0 = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[49])))
	if pY != pZ {
		goto cQ
	}
	p1 = m.Env.PyDict_SetItem(m, t, gF, ba)
	a = m.M
	gG = p1
cR:
	gH = 0
	if gH <= gG {
		goto cO
	}
	gI = gH
	gJ = ba
	goto cN
cQ:
	p2 = m.Env.PyObject_SetItem(m, t, gF, ba)
	a = m.M
	gG = p2
	goto cR
cP:
	gQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gQ {
		goto ah
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gR
	if gR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ah:
	gS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gS {
		goto ai
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gT
	if gT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	gU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gU {
		goto aj
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gV
	if gV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	gW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gW {
		goto ak
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gX
	if gX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ak:
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[30])))
	bV = Fn2638(m, qa)
	a = m.M
	if bV == 0 {
		b = 1
		c = 57
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bV
	R = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if R != 0 {
		goto cS
	}
	gY = 0
	cz = 57
	cA = gY
	cB = bV
	cC = gY
r:
	mS = 0
	e = cz
	f = cA
	g = cB
	h = mS
	i = mS
	j = cC
	goto b
al:
	ne = 0
	bL = nd
	bM = eJ
	bN = ne
	bO = eJ
	bP = ne
	goto j
am:
	bL = m9
	bM = 0
	bN = na
	bO = nb
	bP = nc
	goto j
s:
	m8 = 0
	Z = dt
	aa = m8
	ab = du
	ac = dv
	ad = dw
	ae = m8
	af = dx
	goto d
an:
	eI = 0
	aF = m6
	aG = eI
	aH = m7
	aI = eI
	aJ = eI
	goto g
ao:
	eH = 0
	e = m5
	f = eH
	g = eG
	h = eG
	i = eH
	j = eH
	goto b
B:
	m4 = 0
	e = eC
	f = m4
	g = eD
	h = m4
	i = eE
	j = eF
	goto b
i:
	l = bE
	k = bF
	n = bG
	o = bH
	p = bI
	q = bJ
	r = 0
	s = bK
	goto c
ap:
	m3 = 0
	aF = m2
	aG = m3
	aH = eB
	aI = m3
	aJ = eB
	goto g
l:
	l = 74
	k = aj
	n = ag
	o = ca
	p = bm
	q = cb
	r = 0
	s = aL
	goto c
aq:
	bE = mW
	bF = mX
	bG = mY
	bH = mZ
	bI = 0
	bJ = m0
	bK = m1
	goto i
m:
	l = 81
	k = ah
	n = aM
	o = b8
	p = b9
	q = ak
	r = 0
	s = bo
	goto c
o:
	mV = 0
	l = cD
	k = cE
	n = cF
	o = cG
	p = cH
	q = cI
	r = mV
	s = mV
	goto c
ar:
	l = 88
	k = au
	n = bb
	o = ai
	p = mT
	q = U
	r = mU
	s = 0
	goto c
t:
	l = 88
	k = au
	n = bb
	o = ai
	p = ds
	q = U
	r = 0
	s = a0
	goto c
cS:
	gZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gZ {
		goto as
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = g0
	if g0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
as:
	g1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g1 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = g1 + 1
cT:
	dc = 57
	w = Fn2632(m, R)
	a = m.M
	if w == 0 {
		nd = dc
		eJ = R
		goto al
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g2 {
		goto at
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g3
	if g3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	d1 = 0
	F = Fn2633(m, w)
	a = m.M
	if F == d1 {
		m9 = dc
		na = w
		nb = R
		nc = d1
		goto am
	}
	d2 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[50])))
	qb = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[31])))
	qc = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[51])))
	A = Fn2634(m, F, w, g4, g4, qb, qc)
	a = m.M
	if A == 0 {
		bL = dc
		bM = F
		bN = w
		bO = R
		bP = d1
		goto j
	}
	if w == R {
		goto cU
	}
	g5 = 0
	qd = m.G1
	qe = m.Env.PyDict_SetItemString(m, A, qd+83084, R)
	a = m.M
	if !(g5 <= qe) {
		Z = dc
		aa = 0
		ab = F
		ac = w
		ad = R
		ae = g5
		af = A
		goto d
	}
cU:
	g6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g6 {
		goto au
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g7
	if g7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	g8 = 0
	ao = m.Env.PyList_New(m, g8)
	a = m.M
	if ao == 0 {
		e = 57
		f = g8
		g = F
		h = w
		i = 0
		j = A
		goto b
	}
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		dt = 60
		du = F
		dv = w
		dw = ao
		dx = A
		goto s
	}
	g9 = 0
	dd = 60
	ha = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[33])))
	qg = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[34])))
	qh = m.Env.PyDict_SetItem(m, ap, qf, qg)
	a = m.M
	if !(g9 <= qh) {
		l = dd
		k = ap
		n = 0
		o = F
		p = w
		q = ao
		r = g9
		s = A
		goto c
	}
	hb = 0
	hc = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[40])))
	qj = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[41])))
	qk = m.Env.PyDict_SetItem(m, ap, qi, qj)
	a = m.M
	if !(hb <= qk) {
		l = dd
		k = ap
		n = 0
		o = F
		p = w
		q = ao
		r = hb
		s = A
		goto c
	}
	d3 = 0
	hd = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[42])))
	qm = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[43])))
	qn = m.Env.PyDict_SetItem(m, ap, ql, qm)
	a = m.M
	if !(d3 <= qn) {
		l = dd
		k = ap
		n = 0
		o = F
		p = w
		q = ao
		r = d3
		s = A
		goto c
	}
	cj = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[52])))
	qp = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[31])))
	qq = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[1])))
	qr = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[53])))
	aW = Fn2635(m, cj+711072, qo, qp, qq, qr)
	a = m.M
	if aW == 0 {
		l = dd
		k = ap
		n = 0
		o = F
		p = w
		q = ao
		r = d3
		s = A
		goto c
	}
	qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	qt = m.Env.PyList_Append(m, ao, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = ap
	ck = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ck {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck + 1
	if ck == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck
	if ck != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
C:
	qu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	qv = m.G9
	qw = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[46])))
	if qu != qv {
		goto cV
	}
	qx = m.Env.PyDict_SetItem(m, A, he, aW)
	a = m.M
	hf = qx
cW:
	hg = 0
	if hg <= hf {
		goto cX
	}
	Z = 60
	aa = aW
	ab = F
	ac = w
	ad = ao
	ae = hg
	af = A
	goto d
cV:
	qy = m.Env.PyObject_SetItem(m, A, he, aW)
	a = m.M
	hf = qy
	goto cW
cX:
	hh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hh {
		goto av
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hi
	if hi != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
av:
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[50])))
	bk = Fn2636(m, F, qA, w, A)
	a = m.M
	if bk == 0 {
		dt = 57
		du = F
		dv = w
		dw = ao
		dx = A
		goto s
	}
	qB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	Fn2637(m, ao, bk)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hj {
		goto aw
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hk
	if hk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	hl = 0
	hm = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[1])))
	qD = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[50])))
	qE = m.Env.PyDict_SetItem(m, qC, qD, bk)
	a = m.M
	if !(hl <= qE) {
		e = 57
		f = bk
		g = F
		h = w
		i = hl
		j = A
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hn {
		goto ax
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ho
	if ho != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ax:
	hp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hp {
		goto ay
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hq
	if hq != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	hr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hr {
		goto az
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hs
	if hs != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
az:
	ht = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ht {
		goto aA
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hu
	if hu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	qF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[30])))
	bW = Fn2638(m, qG)
	a = m.M
	if bW == 0 {
		b = 1
		c = 64
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bW
	S = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if S == 0 {
		m6 = 64
		m7 = bW
		goto an
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hv {
		goto aB
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hw
	if hw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aB:
	hx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hx {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hx + 1
cY:
	de = 64
	x = Fn2632(m, S)
	a = m.M
	if x == 0 {
		m5 = de
		eG = S
		goto ao
	}
	hy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hy {
		goto aC
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hz
	if hz != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	d4 = 0
	G = Fn2633(m, x)
	a = m.M
	if G == d4 {
		eC = de
		eD = S
		eE = d4
		eF = x
		goto B
	}
	d5 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[54])))
	qH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[31])))
	qI = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[55])))
	B = Fn2634(m, G, x, hA, hA, qH, qI)
	a = m.M
	if B == 0 {
		e = de
		f = 0
		g = S
		h = G
		i = d4
		j = x
		goto b
	}
	if x == S {
		goto cZ
	}
	hB = 0
	qJ = m.G1
	qK = m.Env.PyDict_SetItemString(m, B, qJ+83084, S)
	a = m.M
	if qK < hB {
		e = de
		f = B
		g = S
		h = G
		i = hB
		j = x
		goto b
	}
cZ:
	hC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hC {
		goto aD
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hD
	if hD != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aD:
	hE = 0
	aq = m.Env.PyList_New(m, hE)
	a = m.M
	if aq == 0 {
		aF = 64
		aG = B
		aH = G
		aI = hE
		aJ = x
		goto g
	}
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		e = 67
		f = B
		g = aq
		h = G
		i = 0
		j = x
		goto b
	}
	hF = 0
	df = 67
	hG = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[33])))
	qM = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[34])))
	qN = m.Env.PyDict_SetItem(m, ar, qL, qM)
	a = m.M
	if qN < hF {
		Z = df
		aa = B
		ab = aq
		ac = G
		ad = ar
		ae = hF
		af = x
		goto d
	}
	hH = 0
	hI = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[40])))
	qP = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[41])))
	qQ = m.Env.PyDict_SetItem(m, ar, qO, qP)
	a = m.M
	if qQ < hH {
		Z = df
		aa = B
		ab = aq
		ac = G
		ad = ar
		ae = hH
		af = x
		goto d
	}
	d6 = 0
	hJ = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[42])))
	qS = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[43])))
	qT = m.Env.PyDict_SetItem(m, ar, qR, qS)
	a = m.M
	if qT < d6 {
		Z = df
		aa = B
		ab = aq
		ac = G
		ad = ar
		ae = d6
		af = x
		goto d
	}
	cl = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[56])))
	qV = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[31])))
	qW = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[1])))
	qX = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[57])))
	aX = Fn2635(m, cl+711088, qU, qV, qW, qX)
	a = m.M
	if aX == 0 {
		Z = df
		aa = B
		ab = aq
		ac = G
		ad = ar
		ae = d6
		af = x
		goto d
	}
	qY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	qZ = m.Env.PyList_Append(m, aq, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = ar
	cm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cm {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cm + 1
	if cm == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cm
	if cm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	q0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	q1 = m.G9
	q2 = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[46])))
	if q0 != q1 {
		goto c0
	}
	q3 = m.Env.PyDict_SetItem(m, B, hK, aX)
	a = m.M
	hL = q3
c1:
	hM = 0
	if hM <= hL {
		goto c2
	}
	bE = 67
	bF = aX
	bG = B
	bH = aq
	bI = G
	bJ = hM
	bK = x
	goto i
c0:
	q4 = m.Env.PyObject_SetItem(m, B, hK, aX)
	a = m.M
	hL = q4
	goto c1
c2:
	hN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hN {
		goto aE
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hO
	if hO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aE:
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[54])))
	bl = Fn2636(m, G, q6, x, B)
	a = m.M
	if bl == 0 {
		e = 64
		f = B
		g = aq
		h = G
		i = 0
		j = x
		goto b
	}
	q7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	Fn2637(m, aq, bl)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hP {
		goto aF
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hQ
	if hQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aF:
	hR = 0
	hS = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[1])))
	q9 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[54])))
	ra = m.Env.PyDict_SetItem(m, q8, q9, bl)
	a = m.M
	if !(hR <= ra) {
		bE = 64
		bF = bl
		bG = B
		bH = 0
		bI = G
		bJ = hR
		bK = x
		goto i
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hT {
		goto aG
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hU
	if hU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aG:
	hV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hV {
		goto aH
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hW
	if hW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aH:
	hX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hX {
		goto aI
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hY
	if hY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	hZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hZ {
		goto aJ
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = h0
	if h0 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[30])))
	bX = Fn2638(m, rc)
	a = m.M
	if bX == 0 {
		b = 1
		c = 71
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bX
	T = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if T == 0 {
		bt = 71
		bu = 0
		bv = bX
		goto n
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h1 {
		goto aK
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h2
	if h2 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aK:
	h3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h3 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = h3 + 1
c3:
	d7 = 71
	ag = Fn2632(m, T)
	a = m.M
	if ag == 0 {
		m2 = d7
		eB = T
		goto ap
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h4 {
		goto aL
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h5
	if h5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aL:
	h6 = 0
	aL = Fn2633(m, ag)
	a = m.M
	if aL == 0 {
		aF = d7
		aG = ag
		aH = T
		aI = h6
		aJ = 0
		goto g
	}
	d8 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[58])))
	rd = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[31])))
	re = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[59])))
	aj = Fn2634(m, aL, ag, h7, h7, rd, re)
	a = m.M
	if aj == 0 {
		aF = d7
		aG = ag
		aH = T
		aI = h6
		aJ = aL
		goto g
	}
	if ag == T {
		goto c4
	}
	h8 = 0
	rf = m.G1
	rg = m.Env.PyDict_SetItemString(m, aj, rf+83084, T)
	a = m.M
	if !(h8 <= rg) {
		bE = 71
		bF = aj
		bG = ag
		bH = 0
		bI = T
		bJ = h8
		bK = aL
		goto i
	}
c4:
	h9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h9 {
		goto aM
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ia
	if ia != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aM:
	d9 = 71
	dg = 0
	bm = m.Env.PyList_New(m, dg)
	a = m.M
	if bm == dg {
		iU = d9
		iV = aj
		iW = ag
		iX = dg
		iY = aL
		goto aN
	}
	as = m.Env.PyDict_New(m)
	a = m.M
	if as != 0 {
		goto c5
	}
	ca = 0
	cb = dg
	goto l
c6:
	sF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	Fn2637(m, bb, bq)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jE {
		goto aO
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jF
	if jF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aO:
	jG = 0
	jH = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[1])))
	sH = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[60])))
	sI = m.Env.PyDict_SetItem(m, sG, sH, bq)
	a = m.M
	if sI < jG {
		aP = cr
		aQ = au
		aR = ai
		aS = bq
		aT = U
		aU = jG
		goto f
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jI {
		goto aP
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jJ
	if jJ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aP:
	jK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jK {
		goto aQ
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jL
	if jL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aQ:
	jM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jM {
		goto aR
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jN
	if jN != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aR:
	jO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jO {
		goto aS
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jP
	if jP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[30])))
	b1 = Fn2638(m, sK)
	a = m.M
	if b1 != 0 {
		goto c7
	}
	b = 1
	c = 92
	goto a
aT:
	cD = jz
	cE = jA
	cF = jB
	cG = jC
	cH = 0
	cI = jD
	goto o
c8:
	r9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	Fn2637(m, bo, bp)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < i0 {
		goto aU
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = i1
	if i1 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aU:
	i2 = 0
	i3 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[1])))
	sb = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[61])))
	sc = m.Env.PyDict_SetItem(m, sa, sb, bp)
	a = m.M
	if sc < i2 {
		cD = bZ
		cE = ah
		cF = aM
		cG = bp
		cH = i2
		cI = ak
		goto o
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < i4 {
		goto aV
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = i5
	if i5 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aV:
	i6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < i6 {
		goto aW
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = i7
	if i7 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aW:
	i8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < i8 {
		goto aX
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = i9
	if i9 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aX:
	ja = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ja {
		goto aY
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jb
	if jb != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aY:
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[30])))
	b0 = Fn2638(m, se)
	a = m.M
	if b0 != 0 {
		goto c9
	}
	b = 1
	c = 85
	goto a
aN:
	iZ = 0
	bE = iU
	bF = iV
	bG = iW
	bH = iZ
	bI = iZ
	bJ = iX
	bK = iY
	goto i
c5:
	ib = 0
	ic = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[33])))
	ri = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[34])))
	rj = m.Env.PyDict_SetItem(m, as, rh, ri)
	a = m.M
	if rj < ib {
		ca = as
		cb = ib
		goto l
	}
	id = 0
	ie = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[40])))
	rl = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[41])))
	rm = m.Env.PyDict_SetItem(m, as, rk, rl)
	a = m.M
	if rm < id {
		ca = as
		cb = id
		goto l
	}
	ea = 0
	ig = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[42])))
	ro = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[43])))
	rp = m.Env.PyDict_SetItem(m, as, rn, ro)
	a = m.M
	if rp < ea {
		ca = as
		cb = ea
		goto l
	}
	cn = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[62])))
	rr = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[31])))
	rs = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[1])))
	rt = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[63])))
	aY = Fn2635(m, cn+711104, rq, rr, rs, rt)
	a = m.M
	if aY == 0 {
		ca = as
		cb = ea
		goto l
	}
	ru = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	rv = m.Env.PyList_Append(m, bm, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = as
	co = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < co {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = co + 1
	if co == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = co
	if co != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
E:
	rw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	rx = m.G9
	ry = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[46])))
	if rw != rx {
		goto da
	}
	rz = m.Env.PyDict_SetItem(m, aj, ih, aY)
	a = m.M
	ii = rz
db:
	ij = 0
	if ij <= ii {
		goto dc
	}
	ca = ij
	cb = aY
	goto l
da:
	rA = m.Env.PyObject_SetItem(m, aj, ih, aY)
	a = m.M
	ii = rA
	goto db
dc:
	ik = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ik {
		goto aZ
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = il
	if il != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aZ:
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[58])))
	bn = Fn2636(m, aL, rC, ag, aj)
	a = m.M
	if bn == 0 {
		im = 0
		bE = d9
		bF = aj
		bG = ag
		bH = im
		bI = bm
		bJ = im
		bK = aL
		goto i
	}
	rD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	Fn2637(m, bm, bn)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < in {
		goto a0
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = io
	if io != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a0:
	ip = 0
	iq = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[1])))
	rF = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[58])))
	rG = m.Env.PyDict_SetItem(m, rE, rF, bn)
	a = m.M
	if rG < ip {
		mW = d9
		mX = aj
		mY = ag
		mZ = ip
		m0 = bn
		m1 = aL
		goto aq
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ir {
		goto a1
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = is
	if is != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a1:
	it = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < it {
		goto a2
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iu
	if iu != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a2:
	iv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iv {
		goto a3
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iw
	if iw != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a3:
	ix = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ix {
		goto a4
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iy
	if iy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a4:
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[30])))
	bY = Fn2638(m, rI)
	a = m.M
	if bY == 0 {
		b = 1
		c = 78
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bY
	H = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if H == 0 {
		cZ = 78
		c0 = bY
		goto S
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iz {
		goto a5
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iA
	if iA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
a5:
	iB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iB {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = iB + 1
dd:
	ah = Fn2632(m, H)
	a = m.M
	if ah == 0 {
		bt = 78
		bu = H
		bv = H
		goto n
	}
	iC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iC {
		goto a6
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iD
	if iD != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a6:
	bZ = 78
	iE = 0
	aM = Fn2633(m, ah)
	a = m.M
	if aM == 0 {
		dh = 0
		l = bZ
		k = ah
		n = dh
		o = iE
		p = dh
		q = dh
		r = dh
		s = H
		goto c
	}
	eb = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[61])))
	rJ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[31])))
	rK = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[64])))
	ak = Fn2634(m, aM, ah, iF, iF, rJ, rK)
	a = m.M
	if ak == 0 {
		iG = 0
		bE = bZ
		bF = ah
		bG = aM
		bH = iE
		bI = iG
		bJ = iG
		bK = H
		goto i
	}
	if ah == H {
		goto de
	}
	iH = 0
	rL = m.G1
	rM = m.Env.PyDict_SetItemString(m, ak, rL+83084, H)
	a = m.M
	if rM < iH {
		mW = bZ
		mX = ah
		mY = aM
		mZ = iH
		m0 = ak
		m1 = H
		goto aq
	}
de:
	iI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iI {
		goto a7
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iJ
	if iJ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a7:
	di = 0
	bo = m.Env.PyList_New(m, di)
	a = m.M
	if bo == di {
		jz = bZ
		jA = ah
		jB = aM
		jC = di
		jD = ak
		goto aT
	}
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		b8 = di
		b9 = 0
		goto m
	}
	iK = 0
	iL = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[33])))
	rO = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[34])))
	rP = m.Env.PyDict_SetItem(m, at, rN, rO)
	a = m.M
	if rP < iK {
		b8 = iK
		b9 = at
		goto m
	}
	iM = 0
	iN = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[40])))
	rR = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[41])))
	rS = m.Env.PyDict_SetItem(m, at, rQ, rR)
	a = m.M
	if rS < iM {
		b8 = iM
		b9 = at
		goto m
	}
	ec = 0
	iO = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[42])))
	rU = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[43])))
	rV = m.Env.PyDict_SetItem(m, at, rT, rU)
	a = m.M
	if rV < ec {
		b8 = ec
		b9 = at
		goto m
	}
	cp = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[65])))
	rX = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[31])))
	rY = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[1])))
	rZ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[66])))
	aZ = Fn2635(m, cp+711120, rW, rX, rY, rZ)
	a = m.M
	if aZ == 0 {
		b8 = ec
		b9 = at
		goto m
	}
	r0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	r1 = m.Env.PyList_Append(m, bo, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = at
	cq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cq {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cq + 1
	if cq == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cq
	if cq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
F:
	r2 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	r3 = m.G9
	r4 = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[46])))
	if r2 != r3 {
		goto df
	}
	r5 = m.Env.PyDict_SetItem(m, ak, iP, aZ)
	a = m.M
	iQ = r5
dg:
	iR = 0
	if iR <= iQ {
		goto dh
	}
	b8 = aZ
	b9 = iR
	goto m
df:
	r6 = m.Env.PyObject_SetItem(m, ak, iP, aZ)
	a = m.M
	iQ = r6
	goto dg
dh:
	iS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iS {
		goto a8
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iT
	if iT != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a8:
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[61])))
	bp = Fn2636(m, aM, r8, ah, ak)
	a = m.M
	if bp != 0 {
		goto c8
	}
	iU = bZ
	iV = ah
	iW = aM
	iX = ak
	iY = bo
	goto aN
c9:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b0
	jc = 85
	jd = 0
	I = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if I == 0 {
		ed = 0
		aP = jc
		aQ = b0
		aR = jd
		aS = ed
		aT = ed
		aU = ed
		goto f
	}
	je = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < je {
		goto a9
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jf
	if jf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
a9:
	jg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jg {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = jg + 1
di:
	U = Fn2632(m, I)
	a = m.M
	if U == 0 {
		jh = 0
		cD = jc
		cE = I
		cF = I
		cG = jd
		cH = jh
		cI = jh
		goto o
	}
	ji = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ji {
		goto ba
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jj
	if jj != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ba:
	au = Fn2633(m, U)
	a = m.M
	if au == 0 {
		dj = 0
		Z = 85
		aa = I
		ab = dj
		ac = dj
		ad = U
		ae = dj
		af = dj
		goto d
	}
	cr = 85
	ee = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[60])))
	sf = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[31])))
	sg = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[67])))
	ai = Fn2634(m, au, U, jk, jk, sf, sg)
	a = m.M
	if ai == 0 {
		jl = 0
		cD = cr
		cE = au
		cF = I
		cG = jl
		cH = jl
		cI = U
		goto o
	}
	if U == I {
		goto dj
	}
	jm = 0
	sh = m.G1
	si = m.Env.PyDict_SetItemString(m, ai, sh+83084, I)
	a = m.M
	if si < jm {
		cD = cr
		cE = au
		cF = I
		cG = ai
		cH = jm
		cI = U
		goto o
	}
dj:
	jn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jn {
		goto bb
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jo
	if jo != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bb:
	dk = 0
	bb = m.Env.PyList_New(m, dk)
	a = m.M
	if bb == dk {
		dy = cr
		dz = au
		dA = ai
		dB = dk
		dC = U
		goto q
	}
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		mT = dk
		mU = 0
		goto ar
	}
	jp = 0
	jq = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[33])))
	sk = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[34])))
	sl = m.Env.PyDict_SetItem(m, a0, sj, sk)
	a = m.M
	if sl < jp {
		ds = jp
		goto t
	}
	jr = 0
	js = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[40])))
	sn = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[41])))
	so = m.Env.PyDict_SetItem(m, a0, sm, sn)
	a = m.M
	if so < jr {
		ds = jr
		goto t
	}
	ef = 0
	jt = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[42])))
	sq = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[43])))
	sr = m.Env.PyDict_SetItem(m, a0, sp, sq)
	a = m.M
	if sr < ef {
		ds = ef
		goto t
	}
	cs = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[68])))
	st = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[31])))
	su = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[1])))
	sv = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[69])))
	a1 = Fn2635(m, cs+711136, ss, st, su, sv)
	a = m.M
	if a1 == 0 {
		ds = ef
		goto t
	}
	sw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	sx = m.Env.PyList_Append(m, bb, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+76)) = a0
	ct = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ct {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ct + 1
	if ct == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ct
	if ct != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
G:
	sy = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	sz = m.G9
	sA = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[46])))
	if sy != sz {
		goto dk
	}
	sB = m.Env.PyDict_SetItem(m, ai, ju, a1)
	a = m.M
	jv = sB
dl:
	jw = 0
	if jw <= jv {
		goto dm
	}
	mT = a1
	mU = jw
	goto ar
dk:
	sC = m.Env.PyObject_SetItem(m, ai, ju, a1)
	a = m.M
	jv = sC
	goto dl
dm:
	jx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jx {
		goto bc
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jy
	if jy != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bc:
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[60])))
	bq = Fn2636(m, au, sE, U, ai)
	a = m.M
	if bq != 0 {
		goto c6
	}
	jz = cr
	jA = au
	jB = bb
	jC = ai
	jD = U
	goto aT
c7:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b1
	V = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if V == 0 {
		eg = 0
		bL = 92
		bM = eg
		bN = eg
		bO = b1
		bP = eg
		goto j
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jQ {
		goto bd
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jR
	if jR != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bd:
	jS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jS {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = jS + 1
dn:
	dl = 92
	y = Fn2632(m, V)
	a = m.M
	if y == 0 {
		nq = dl
		eM = V
		goto V
	}
	jT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jT {
		goto be
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jU
	if jU != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
be:
	eh = 0
	J = Fn2633(m, y)
	a = m.M
	if J == eh {
		nl = dl
		nm = V
		nn = y
		no = eh
		goto X
	}
	ei = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[70])))
	sL = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[31])))
	sM = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[71])))
	C = Fn2634(m, J, y, jV, jV, sL, sM)
	a = m.M
	if C == 0 {
		ng = dl
		nh = V
		ni = y
		nj = J
		nk = eh
		goto Y
	}
	if y == V {
		goto do
	}
	jW = 0
	sN = m.G1
	sO = m.Env.PyDict_SetItemString(m, C, sN+83084, V)
	a = m.M
	if sO < jW {
		aP = dl
		aQ = V
		aR = y
		aS = C
		aT = J
		aU = jW
		goto f
	}
do:
	jX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jX {
		goto bf
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jY
	if jY != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bf:
	jZ = 0
	av = m.Env.PyList_New(m, jZ)
	a = m.M
	if av == 0 {
		bL = 92
		bM = y
		bN = C
		bO = J
		bP = jZ
		goto j
	}
	b2 = 95
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		dy = b2
		dz = av
		dA = y
		dB = C
		dC = J
		goto q
	}
	j0 = 0
	j1 = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[33])))
	sQ = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[34])))
	sR = m.Env.PyDict_SetItem(m, aw, sP, sQ)
	a = m.M
	if !(j0 <= sR) {
		l = b2
		k = av
		n = aw
		o = y
		p = C
		q = J
		r = j0
		s = 0
		goto c
	}
	j2 = 0
	j3 = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[40])))
	sT = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[41])))
	sU = m.Env.PyDict_SetItem(m, aw, sS, sT)
	a = m.M
	if !(j2 <= sU) {
		l = b2
		k = av
		n = aw
		o = y
		p = C
		q = J
		r = j2
		s = 0
		goto c
	}
	ej = 0
	j4 = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[42])))
	sW = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[43])))
	sX = m.Env.PyDict_SetItem(m, aw, sV, sW)
	a = m.M
	if !(ej <= sX) {
		l = b2
		k = av
		n = aw
		o = y
		p = C
		q = J
		r = ej
		s = 0
		goto c
	}
	cu = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[72])))
	sZ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[31])))
	s0 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[1])))
	s1 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[73])))
	a2 = Fn2635(m, cu+711152, sY, sZ, s0, s1)
	a = m.M
	if a2 == 0 {
		l = b2
		k = av
		n = aw
		o = y
		p = C
		q = J
		r = ej
		s = 0
		goto c
	}
	s2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	s3 = m.Env.PyList_Append(m, av, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+76)) = aw
	cv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cv {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cv + 1
	if cv == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cv
	if cv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
H:
	s4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	s5 = m.G9
	s6 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[46])))
	if s4 != s5 {
		goto dp
	}
	s7 = m.Env.PyDict_SetItem(m, C, j5, a2)
	a = m.M
	j6 = s7
dq:
	j7 = 0
	if j7 <= j6 {
		goto dr
	}
	l = b2
	k = av
	n = 0
	o = y
	p = C
	q = J
	r = j7
	s = a2
	goto c
dp:
	s8 = m.Env.PyObject_SetItem(m, C, j5, a2)
	a = m.M
	j6 = s8
	goto dq
dr:
	j8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < j8 {
		goto bg
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = j9
	if j9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bg:
	s9 = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[70])))
	br = Fn2636(m, J, ta, y, C)
	a = m.M
	if br == 0 {
		aP = 92
		aQ = av
		aR = y
		aS = C
		aT = J
		aU = 0
		goto f
	}
	tb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	Fn2637(m, av, br)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ka {
		goto bh
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kb
	if kb != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bh:
	kc = 0
	kd = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[1])))
	td = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[70])))
	te = m.Env.PyDict_SetItem(m, tc, td, br)
	a = m.M
	if !(kc <= te) {
		Z = 92
		aa = 0
		ab = y
		ac = C
		ad = J
		ae = kc
		af = br
		goto d
	}
	ke = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ke {
		goto bi
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kf
	if kf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bi:
	kg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kg {
		goto bj
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kh
	if kh != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bj:
	ki = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ki {
		goto bk
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kj
	if kj != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bk:
	kk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kk {
		goto bl
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kl
	if kl != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bl:
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[30])))
	b3 = Fn2638(m, tg)
	a = m.M
	if b3 == 0 {
		b = 1
		c = 99
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b3
	W = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if W == 0 {
		km = 0
		cz = 99
		cA = km
		cB = b3
		cC = km
		goto r
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kn {
		goto bm
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ko
	if ko != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bm:
	kp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kp {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = kp + 1
ds:
	dm = 99
	z = Fn2632(m, W)
	a = m.M
	if z == 0 {
		nd = dm
		eJ = W
		goto al
	}
	kq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kq {
		goto bn
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kr
	if kr != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bn:
	ek = 0
	K = Fn2633(m, z)
	a = m.M
	if K == ek {
		m9 = dm
		na = z
		nb = W
		nc = ek
		goto am
	}
	el = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[74])))
	th = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[31])))
	ti = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[75])))
	D = Fn2634(m, K, z, ks, ks, th, ti)
	a = m.M
	if D == 0 {
		bL = dm
		bM = K
		bN = z
		bO = W
		bP = ek
		goto j
	}
	if z == W {
		goto dt
	}
	kt = 0
	tj = m.G1
	tk = m.Env.PyDict_SetItemString(m, D, tj+83084, W)
	a = m.M
	if !(kt <= tk) {
		Z = dm
		aa = 0
		ab = K
		ac = z
		ad = W
		ae = kt
		af = D
		goto d
	}
dt:
	ku = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ku {
		goto bo
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kv
	if kv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bo:
	kw = 0
	ax = m.Env.PyList_New(m, kw)
	a = m.M
	if ax == 0 {
		e = 99
		f = kw
		g = K
		h = z
		i = 0
		j = D
		goto b
	}
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		dt = 102
		du = K
		dv = z
		dw = ax
		dx = D
		goto s
	}
	kx = 0
	dn = 102
	ky = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[33])))
	tm = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[34])))
	tn = m.Env.PyDict_SetItem(m, ay, tl, tm)
	a = m.M
	if !(kx <= tn) {
		l = dn
		k = ay
		n = 0
		o = K
		p = z
		q = ax
		r = kx
		s = D
		goto c
	}
	kz = 0
	kA = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[40])))
	tp = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[41])))
	tq = m.Env.PyDict_SetItem(m, ay, to, tp)
	a = m.M
	if !(kz <= tq) {
		l = dn
		k = ay
		n = 0
		o = K
		p = z
		q = ax
		r = kz
		s = D
		goto c
	}
	em = 0
	kB = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[42])))
	ts = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[43])))
	tt = m.Env.PyDict_SetItem(m, ay, tr, ts)
	a = m.M
	if !(em <= tt) {
		l = dn
		k = ay
		n = 0
		o = K
		p = z
		q = ax
		r = em
		s = D
		goto c
	}
	cw = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[76])))
	tv = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[31])))
	tw = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[1])))
	tx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[77])))
	a3 = Fn2635(m, cw+711168, tu, tv, tw, tx)
	a = m.M
	if a3 == 0 {
		l = dn
		k = ay
		n = 0
		o = K
		p = z
		q = ax
		r = em
		s = D
		goto c
	}
	ty = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	tz = m.Env.PyList_Append(m, ax, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+76)) = ay
	cx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cx {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cx + 1
	if cx == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cx
	if cx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
I:
	tA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	tB = m.G9
	tC = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[46])))
	if tA != tB {
		goto du
	}
	tD = m.Env.PyDict_SetItem(m, D, kC, a3)
	a = m.M
	kD = tD
dv:
	kE = 0
	if kE <= kD {
		goto dw
	}
	Z = 102
	aa = a3
	ab = K
	ac = z
	ad = ax
	ae = kE
	af = D
	goto d
du:
	tE = m.Env.PyObject_SetItem(m, D, kC, a3)
	a = m.M
	kD = tE
	goto dv
dw:
	kF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kF {
		goto bp
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kG
	if kG != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bp:
	tF = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[74])))
	bs = Fn2636(m, K, tG, z, D)
	a = m.M
	if bs == 0 {
		dt = 99
		du = K
		dv = z
		dw = ax
		dx = D
		goto s
	}
	tH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	Fn2637(m, ax, bs)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kH {
		goto bq
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kI
	if kI != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bq:
	kJ = 0
	kK = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[1])))
	tJ = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[74])))
	tK = m.Env.PyDict_SetItem(m, tI, tJ, bs)
	a = m.M
	if !(kJ <= tK) {
		e = 99
		f = bs
		g = K
		h = z
		i = kJ
		j = D
		goto b
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kL {
		goto br
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kM
	if kM != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
br:
	kN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kN {
		goto bs
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kO
	if kO != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bs:
	kP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kP {
		goto bt
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kQ
	if kQ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bt:
	kR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kR {
		goto bu
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kS
	if kS != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bu:
	tL = m.G54
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = tM
	L = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if L == 0 {
		b = 1
		c = 106
		goto a
	}
	kT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kT {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = kT + 1
dx:
	az = Fn2632(m, L)
	a = m.M
	if az == 0 {
		en = 0
		e = 106
		f = en
		g = L
		h = L
		i = en
		j = en
		goto b
	}
	kU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kU {
		goto bv
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kV
	if kV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bv:
	a4 = Fn2633(m, az)
	a = m.M
	if a4 == 0 {
		kW = 0
		aF = 106
		aG = kW
		aH = L
		aI = kW
		aJ = az
		goto g
	}
	kX = 0
	do = 106
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[78])))
	tN = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[31])))
	bc = Fn2634(m, a4, az, kZ, kZ, tN, kX)
	a = m.M
	if bc == 0 {
		e = do
		f = 0
		g = a4
		h = L
		i = kX
		j = az
		goto b
	}
	if az == L {
		goto dy
	}
	k0 = 0
	tO = m.G1
	tP = m.Env.PyDict_SetItemString(m, bc, tO+83084, L)
	a = m.M
	if tP < k0 {
		e = do
		f = bc
		g = a4
		h = L
		i = k0
		j = az
		goto b
	}
dy:
	k1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < k1 {
		goto bw
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = k2
	if k2 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bw:
	tQ = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[78])))
	by = Fn2636(m, a4, tR, az, bc)
	a = m.M
	if by == 0 {
		cz = do
		cA = bc
		cB = a4
		cC = az
		goto r
	}
	tS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	k3 = 0
	k4 = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[1])))
	tU = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[78])))
	tV = m.Env.PyDict_SetItem(m, tT, tU, by)
	a = m.M
	if tV < k3 {
		e = do
		f = bc
		g = a4
		h = by
		i = k3
		j = az
		goto b
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < k5 {
		goto bx
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = k6
	if k6 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bx:
	k7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < k7 {
		goto by
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = k8
	if k8 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
by:
	k9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < k9 {
		goto bz
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = la
	if la != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bz:
	lb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lb {
		goto bA
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lc
	if lc != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bA:
	tW = m.G54
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = tX
	N = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if N == 0 {
		b = 1
		c = 110
		goto a
	}
	ld = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ld {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ld + 1
dz:
	le = 0
	aA = Fn2632(m, N)
	a = m.M
	if aA == 0 {
		lf = 0
		e = 110
		f = lf
		g = N
		h = lf
		i = le
		j = N
		goto b
	}
	lg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lg {
		goto bB
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lh
	if lh != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bB:
	a5 = Fn2633(m, aA)
	a = m.M
	if a5 == 0 {
		bt = 110
		bu = aA
		bv = N
		goto n
	}
	dp = 110
	eo = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[79])))
	tY = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[31])))
	tZ = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[80])))
	bd = Fn2634(m, a5, aA, li, li, tY, tZ)
	a = m.M
	if bd == 0 {
		e = dp
		f = aA
		g = a5
		h = 0
		i = le
		j = N
		goto b
	}
	if aA == N {
		goto dA
	}
	lj = 0
	t0 = m.G1
	t1 = m.Env.PyDict_SetItemString(m, bd, t0+83084, N)
	a = m.M
	if t1 < lj {
		e = dp
		f = aA
		g = a5
		h = bd
		i = lj
		j = N
		goto b
	}
dA:
	lk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lk {
		goto bC
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ll
	if ll != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bC:
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[79])))
	bz = Fn2636(m, a5, t3, aA, bd)
	a = m.M
	if bz == 0 {
		ex = dp
		ey = aA
		ez = a5
		eA = bd
		goto J
	}
	t4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	lm = 0
	ln = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[1])))
	t6 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[79])))
	t7 = m.Env.PyDict_SetItem(m, t5, t6, bz)
	a = m.M
	if t7 < lm {
		e = dp
		f = aA
		g = a5
		h = bd
		i = lm
		j = bz
		goto b
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lo {
		goto bD
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = lp
	if lp != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bD:
	lq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lq {
		goto bE
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lr
	if lr != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bE:
	ls = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ls {
		goto bF
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lt
	if lt != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bF:
	lu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lu {
		goto bG
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lv
	if lv != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bG:
	t8 = m.G49
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = t9
	O = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if O != 0 {
		goto dB
	}
	b = 1
	c = 117
	goto a
J:
	mR = 0
	e = ex
	f = ey
	g = ez
	h = eA
	i = mR
	j = mR
	goto b
dB:
	lw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lw {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = lw + 1
dC:
	aB = Fn2632(m, O)
	a = m.M
	if aB == 0 {
		ep = 0
		e = 117
		f = O
		g = O
		h = ep
		i = ep
		j = ep
		goto b
	}
	lx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lx {
		goto bH
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ly
	if ly != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bH:
	a6 = Fn2633(m, aB)
	a = m.M
	if a6 == 0 {
		lz = 0
		aF = 117
		aG = O
		aH = aB
		aI = lz
		aJ = lz
		goto g
	}
	dq = 117
	eq = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[81])))
	ua = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[31])))
	ub = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[82])))
	be = Fn2634(m, a6, aB, lA, lA, ua, ub)
	a = m.M
	if be == 0 {
		ex = dq
		ey = O
		ez = a6
		eA = aB
		goto J
	}
	if aB == O {
		goto dD
	}
	lB = 0
	uc = m.G1
	ud = m.Env.PyDict_SetItemString(m, be, uc+83084, O)
	a = m.M
	if ud < lB {
		e = dq
		f = O
		g = a6
		h = aB
		i = lB
		j = be
		goto b
	}
dD:
	lC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lC {
		goto bI
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lD
	if lD != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bI:
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[81])))
	bA = Fn2636(m, a6, uf, aB, be)
	a = m.M
	if bA == 0 {
		lE = 0
		e = dq
		f = lE
		g = a6
		h = aB
		i = lE
		j = be
		goto b
	}
	ug = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	lF = 0
	lG = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[1])))
	ui = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[81])))
	uj = m.Env.PyDict_SetItem(m, uh, ui, bA)
	a = m.M
	if uj < lF {
		e = dq
		f = bA
		g = a6
		h = aB
		i = lF
		j = be
		goto b
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < lH {
		goto bJ
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = lI
	if lI != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bJ:
	lJ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lJ {
		goto bK
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lK
	if lK != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bK:
	lL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lL {
		goto bL
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lM
	if lM != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bL:
	lN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lN {
		goto bM
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lO
	if lO != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bM:
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[81])))
	b4 = Fn2638(m, ul)
	a = m.M
	if b4 == 0 {
		b = 1
		c = 121
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b4
	X = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if X == 0 {
		m6 = 121
		m7 = b4
		goto an
	}
	lP = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lP {
		goto bN
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lQ
	if lQ != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bN:
	lR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lR {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = lR + 1
dE:
	dr = 121
	aC = Fn2632(m, X)
	a = m.M
	if aC == 0 {
		m5 = dr
		eG = X
		goto ao
	}
	lS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lS {
		goto bO
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lT
	if lT != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bO:
	er = 0
	a7 = Fn2633(m, aC)
	a = m.M
	if a7 == er {
		eC = dr
		eD = X
		eE = er
		eF = aC
		goto B
	}
	es = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[83])))
	um = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[31])))
	un = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[84])))
	bf = Fn2634(m, a7, aC, lU, lU, um, un)
	a = m.M
	if bf == 0 {
		e = dr
		f = 0
		g = X
		h = a7
		i = er
		j = aC
		goto b
	}
	if aC == X {
		goto dF
	}
	lV = 0
	uo = m.G1
	up = m.Env.PyDict_SetItemString(m, bf, uo+83084, X)
	a = m.M
	if up < lV {
		e = dr
		f = bf
		g = X
		h = a7
		i = lV
		j = aC
		goto b
	}
dF:
	lW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lW {
		goto bP
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lX
	if lX != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bP:
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[83])))
	bB = Fn2636(m, a7, ur, aC, bf)
	a = m.M
	if bB == 0 {
		aF = 121
		aG = bf
		aH = a7
		aI = 0
		aJ = aC
		goto g
	}
	us = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	lY = 0
	lZ = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[1])))
	uu = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[83])))
	uv = m.Env.PyDict_SetItem(m, ut, uu, bB)
	a = m.M
	if !(lY <= uv) {
		e = 121
		f = bf
		g = bB
		h = a7
		i = lY
		j = aC
		goto b
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < l1 {
		goto bQ
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = l2
	if l2 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bQ:
	l3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < l3 {
		goto bR
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = l4
	if l4 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bR:
	l5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < l5 {
		goto bS
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = l6
	if l6 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bS:
	l7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < l7 {
		goto bT
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = l8
	if l8 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bT:
	uw = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[81])))
	b5 = Fn2638(m, ux)
	a = m.M
	if b5 == 0 {
		b = 1
		c = 125
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b5
	Y = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if Y == 0 {
		bt = 125
		bu = 0
		bv = b5
		goto n
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < l9 {
		goto bU
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ma
	if ma != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bU:
	mb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mb {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = mb + 1
dG:
	et = 125
	aD = Fn2632(m, Y)
	a = m.M
	if aD == 0 {
		m2 = et
		eB = Y
		goto ap
	}
	mc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mc {
		goto bV
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = md
	if md != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bV:
	me = 0
	a8 = Fn2633(m, aD)
	a = m.M
	if a8 == 0 {
		aF = et
		aG = aD
		aH = Y
		aI = me
		aJ = 0
		goto g
	}
	eu = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[85])))
	uy = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[31])))
	uz = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[86])))
	bg = Fn2634(m, a8, aD, mf, mf, uy, uz)
	a = m.M
	if bg == 0 {
		aF = et
		aG = aD
		aH = Y
		aI = me
		aJ = a8
		goto g
	}
	if aD == Y {
		goto dH
	}
	mg = 0
	uA = m.G1
	uB = m.Env.PyDict_SetItemString(m, bg, uA+83084, Y)
	a = m.M
	if !(mg <= uB) {
		e = 125
		f = aD
		g = bg
		h = Y
		i = mg
		j = a8
		goto b
	}
dH:
	mh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mh {
		goto bW
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = mi
	if mi != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bW:
	mj = 125
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[85])))
	bC = Fn2636(m, a8, uD, aD, bg)
	a = m.M
	if bC == 0 {
		cz = mj
		cA = aD
		cB = bg
		cC = a8
		goto r
	}
	uE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	mk = 0
	ml = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[1])))
	uG = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[85])))
	uH = m.Env.PyDict_SetItem(m, uF, uG, bC)
	a = m.M
	if uH < mk {
		e = mj
		f = aD
		g = bg
		h = bC
		i = mk
		j = a8
		goto b
	}
	mm = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < mm {
		goto bX
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = mn
	if mn != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bX:
	mo = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mo {
		goto bY
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mp
	if mp != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bY:
	mq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < mq {
		goto bZ
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = mr
	if mr != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bZ:
	ms = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ms {
		goto b0
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mt
	if mt != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b0:
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[81])))
	b6 = Fn2638(m, uJ)
	a = m.M
	if b6 == 0 {
		b = 1
		c = 129
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b6
	P = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if P == 0 {
		cZ = 129
		c0 = b6
		goto S
	}
	mu = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < mu {
		goto b1
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = mv
	if mv != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
b1:
	mw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mw {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = mw + 1
dI:
	aE = Fn2632(m, P)
	a = m.M
	if aE == 0 {
		bt = 129
		bu = P
		bv = P
		goto n
	}
	mx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mx {
		goto b2
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = my
	if my != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b2:
	ev = 0
	cy = 129
	a9 = Fn2633(m, aE)
	a = m.M
	if a9 == ev {
		eC = cy
		eD = aE
		eE = ev
		eF = P
		goto B
	}
	ew = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[87])))
	uK = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[31])))
	uL = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[88])))
	bh = Fn2634(m, a9, aE, mz, mz, uK, uL)
	a = m.M
	if bh == 0 {
		e = cy
		f = a9
		g = aE
		h = 0
		i = ev
		j = P
		goto b
	}
	if aE == P {
		goto dJ
	}
	mA = 0
	uM = m.G1
	uN = m.Env.PyDict_SetItemString(m, bh, uM+83084, P)
	a = m.M
	if uN < mA {
		e = cy
		f = a9
		g = aE
		h = bh
		i = mA
		j = P
		goto b
	}
dJ:
	mB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mB {
		goto b3
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mC
	if mC != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b3:
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[87])))
	bD = Fn2636(m, a9, uP, aE, bh)
	a = m.M
	if bD == 0 {
		ex = cy
		ey = a9
		ez = aE
		eA = bh
		goto J
	}
	uQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	mD = 0
	mE = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[1])))
	uS = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[87])))
	uT = m.Env.PyDict_SetItem(m, uR, uS, bD)
	a = m.M
	if uT < mD {
		e = cy
		f = a9
		g = aE
		h = bh
		i = mD
		j = bD
		goto b
	}
	mF = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mF {
		goto b4
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = mG
	if mG != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
b4:
	mH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mH {
		goto b5
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mI
	if mI != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
b5:
	mJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < mJ {
		goto b6
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = mK
	if mK != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
b6:
	mL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < mL {
		goto b7
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = mM
	if mM != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b7:
	b7 = m.Env.PyDict_New(m)
	a = m.M
	if b7 == 0 {
		goto e
	}
	mN = 0
	mO = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[1])))
	uV = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[89])))
	uW = m.Env.PyDict_SetItem(m, uU, uV, b7)
	a = m.M
	if !(mN <= uW) {
		cz = 1
		cA = mN
		cB = b7
		cC = 0
		goto r
	}
	mP = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mP {
		goto h
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mQ
	if mQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto h
cc:
	u4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if u4 != 0 {
		goto h
	}
	u5 = m.G1
	u6 = m.G3
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	m.Env.PyErr_SetString(m, u7, u5+17461)
	a = m.M
	goto h
ce:
	nS = 0
	goto cf
}
func Fn7165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dQ, mq, b, d, mr, ms, dR, mt, mu, mv, co, dS, mw, mx, dT, my int32
	var mz, mA, E, mB, bg, mC, mD, cp, mE, mF, mG, mH, dU, dV, dW, dX int32
	var F, mI, mJ, mK, mL, mM, cq, dY, dZ, d0, mN, d1, d2, cr, mO, d3 int32
	var mP, mQ, d4, aa, d5, d6, bh, d7, mR, mS, bZ, d8, d9, ea, eb, ec int32
	var ed, mT, mU, s, mV, ee, cs, mW, ef, mX, mY, G, eg, ct, eh, mZ int32
	var m0, ei, m1, m2, m3, ab, ej, ek, m4, m5, cu, cv, el, em, en, eo int32
	var ep, eq, aF, b0, m6, ac, er, cw, es, et, eu, ev, ew, ex, cx, ey int32
	var ez, eA, eB, m7, m8, eC, m9, na, H, eD, nb, eE, cy, nc, eF, nd int32
	var ne, eG, cz, eH, eI, cA, eJ, nf, ng, eK, nh, ni, nj, ad, nk, nl int32
	var ae, eL, eM, nm, eN, cB, nn, eO, no, np, eP, eQ, eR, eS, nq, eT int32
	var cC, nr, eU, ns, nt, P, bi, nu, nv, t, b1, eV, eW, eX, nw, nx int32
	var aG, eY, cD, eZ, e0, e1, u, cE, e2, e3, e4, e5, ny, nz, Q, e6 int32
	var cF, e7, e8, e9, fa, fb, fc, nA, nB, aH, fd, fe, ff, fg, nC, fh int32
	var nD, aI, aJ, fi, fj, nE, nF, R, fk, fl, cG, cH, aK, fm, nG, nH int32
	var fn, nI, fo, fp, b2, fq, fr, nJ, nK, v, nL, nM, nN, nO, fs, ft int32
	var cI, fu, nP, e, nQ, bj, nR, nS, cJ, nT, nU, nV, nW, fv, fw, I int32
	var nX, nY, nZ, n0, n1, cK, fx, fy, fz, fA, fB, n2, n3, fC, fD, fE int32
	var fF, fG, n4, fH, cL, n5, fI, n6, n7, g, cM, n8, n9, oa, ob, fJ int32
	var fK, fL, fM, fN, oc, fO, cN, od, fP, oe, of, h, og, oh, oi, oj int32
	var fQ, fR, fS, fT, fU, ok, fV, cO, ol, fW, om, on, i, oo, op, oq int32
	var or, fX, fY, fZ, f0, f1, b3, f2, os, ot, ou, f3, bk, f4, f5, f6 int32
	var f7, cP, f8, f9, ov, ga, ow, ox, gb, oy, gc, cQ, oz, gd, oA, oB int32
	var j, oC, oD, oE, oF, ge, gf, gg, gh, gi, oG, oH, oI, gj, oJ, gk int32
	var cR, oK, gl, oL, oM, oN, oO, gm, oP, gn, cS, oQ, gp, oR, oS, af int32
	var oT, oU, gq, gr, gs, oV, gt, cT, oW, gu, oX, oY, ag, oZ, o0, gv int32
	var gw, gx, gy, o1, gz, ah, o2, gA, cU, o3, gB, o4, o5, ai, gC, gD int32
	var gE, gF, gG, gH, aL, o6, o7, o8, o9, gI, pa, gJ, cV, pb, gK, pc int32
	var pd, aj, pe, pf, gL, gM, gN, pg, gO, cW, ph, gP, pi, pj, ak, pk int32
	var pl, cX, gQ, gR, bl, gS, pm, gT, pn, po, al, gU, pp, pq, bm, gV int32
	var gW, gX, gY, gZ, g0, pr, am, ps, g1, pt, pu, pv, g2, g3, aM, g4 int32
	var pw, px, py, bn, g5, g6, g7, g8, g9, ha, cY, hb, hc, b4, hd, he int32
	var cZ, hf, pz, k, hg, hh, pA, pB, hi, hj, pC, pD, hk, hl, hm, pE int32
	var pF, pG, hn, ho, hp, b5, hq, pH, pI, pJ, hr, bo, hs, ht, hu, hv int32
	var c0, hw, hx, aN, hy, pK, b6, pL, hz, pM, hA, pN, pO, aO, pP, pQ int32
	var bp, hB, hC, hD, hE, hF, hG, c1, hH, hI, aP, hJ, pR, pS, pT, bq int32
	var hK, hL, hM, hN, hO, hP, c2, hQ, hR, b7, hS, hT, hU, pU, aQ, pV int32
	var pW, pX, pY, aR, hV, pZ, b8, p0, hW, p1, hX, p2, p3, aS, p4, p5 int32
	var br, hY, hZ, h0, h1, h2, h3, c3, h4, h5, aT, h6, p6, p7, p8, bs int32
	var h7, h8, h9, ia, ib, ic, c4, id, ie, b9, ig, ih, ii, ij, J, ca int32
	var p9, qa, qb, an, ik, qc, qd, bt, il, im, in, io, ip, iq, ir, qe int32
	var c5, c6, is, it, iu, qf, c7, qg, bu, iv, iw, qh, qi, qj, ix, qk int32
	var ql, qm, ao, iy, qn, qo, bv, iz, iA, iB, iC, iD, iE, qp, c8, c9 int32
	var iF, iG, iH, qq, da, qr, bw, iI, iJ, qs, qt, qu, iK, l, qv, iL int32
	var db, qw, iM, qx, qy, K, iN, qz, qA, iO, qB, qC, qD, ap, iP, iQ int32
	var qE, qF, dc, dd, iR, iS, iT, iU, iV, aq, aU, iW, qG, ar, iX, S int32
	var iY, iZ, i0, i1, i2, i3, i4, i5, de, i6, i7, i8, i9, ja, qH, qI int32
	var cb, jb, jc, jd, je, df, jf, qJ, qK, jg, qL, qM, qN, as, jh, qO int32
	var ji, jj, jk, qP, jl, dg, qQ, jm, qR, qS, at, qT, jn, qU, qV, qW int32
	var jo, jp, qX, qY, qZ, q0, q1, q2, q3, q4, q5, aV, jq, q6, cc, q7 int32
	var jr, q8, js, q9, ra, aW, rb, rc, bx, jt, ju, jv, jw, jx, jy, dh int32
	var jz, jA, aX, jB, rd, re, rf, by, jC, jD, jE, jF, jG, jH, di, jI int32
	var jJ, cd, jK, jL, n, rg, jM, dj, rh, jN, ri, rj, L, jO, jP, rk int32
	var rl, jQ, rm, rn, ro, au, jR, jS, rp, rq, dk, dl, jT, jU, jV, jW int32
	var aY, jX, av, jY, rr, aw, jZ, T, j0, j1, j2, j3, j4, j5, j6, j7 int32
	var dm, j8, j9, ka, kb, kc, kd, rs, rt, ce, ke, kf, kg, kh, dn, ki int32
	var ru, rv, kj, rw, rx, ry, ax, do, rz, kk, kl, km, rA, kn, dp, rB int32
	var ko, rC, rD, ay, rE, dq, rF, rG, rH, kp, kq, rI, kr, dr, rJ, ks int32
	var rK, rL, N, rM, kt, rN, ku, rO, rP, az, kv, kw, rQ, rR, w, kx int32
	var ky, rS, rT, rU, rV, kz, kA, ds, dt, du, dv, kB, kC, kD, rW, rX int32
	var rY, rZ, kE, r0, kF, o, r1, r2, kG, kH, kI, r3, cf, dw, kJ, U int32
	var r4, kK, r5, r6, r7, kL, kM, r8, r9, sa, sb, sc, aZ, kN, sd, cg int32
	var se, kO, sf, kP, sg, sh, a0, si, sj, bz, kQ, kR, kS, kT, kU, kV int32
	var dx, kW, kX, a1, kY, sk, sl, sm, bA, kZ, k0, k1, k2, k3, k4, dy int32
	var k5, k6, ch, k7, k8, dz, dA, k9, la, lb, sn, so, sp, sq, sr, lc int32
	var dB, ss, ld, st, su, aA, sv, f, le, lf, lg, sw, lh, sx, sy, sz int32
	var sA, sB, sC, sD, sE, li, lj, lk, ll, lm, sF, sG, O, ln, sH, lo int32
	var dC, sI, lp, sJ, sK, lq, lr, ls, lt, sL, lu, dD, sM, lv, sN, sO int32
	var p, dE, sP, sQ, sR, sS, lw, lx, ly, lz, lA, sT, lB, dF, sU, lC int32
	var sV, sW, q, sX, sY, sZ, s0, lD, lE, lF, lG, lH, s1, lI, dG, s2 int32
	var lJ, s3, s4, r, s5, s6, s7, s8, lK, lL, lM, lN, lO, a2, lP, s9 int32
	var ci, ta, lQ, tb, lR, tc, td, a3, te, tf, bB, lS, lT, lU, lV, lW int32
	var lX, dH, lY, lZ, V, l3, l4, tg, a4, a5, l5, dI, dJ, aB, aC, aD int32
	var dK, dL, dM, dN, dO, l6, a6, a7, a8, aE, bC, bD, bE, l7, l8, l9 int32
	var ma, mb, mc, md, bF, bG, bH, bI, bJ, bK, x, y, z, dP, bL, bM int32
	var bN, bO, bP, bQ, me, mf, bR, bS, bT, bU, bV, cj, ck, cl, cm, cn int32
	var mg, mh, A, B, C, D, W, X, Y, Z, mi, mj, a9, ba, bb, bW int32
	var bX, bY, mk, ml, bc, bd, be, bf, mm, mn, c, th, mo, ti, mp int32
	_ = sA
	dQ = 0
	mq = m.G0
	b = mq - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dQ
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch mr {
	case 0:
		goto ca
	case 1:
		goto cb
	case 2:
		goto cc
	case 3:
		goto cd
	case 4:
		goto ce
	case 5:
		goto cf
	case 6:
		goto cg
	case 7:
		goto ch
	case 8:
		goto ci
	case 9:
		goto cj
	case 10:
		goto ck
	case 11:
		goto cl
	case 12:
		goto cm
	case 13:
		goto cn
	case 14:
		goto co
	case 15:
		goto cp
	default:
		mp = dQ
	}
cq:
	m.G0 = b + 32
	return mp
c:
	ti = *(*int32)(unsafe.Add(a, uint32(b)+28))
	mp = ti
	goto cq
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7027(m, l0)
	a = m.M
	goto c
a:
	th = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if th == 0 {
		goto n
	}
	mo = m.G1
	Fn7158(m)
	a = m.M
	Fn7016(m, mo+39564, c, mo+1873)
	a = m.M
	goto n
o:
	mm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mm {
		c = be
		goto a
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mn
	if mn != 0 {
		c = be
		goto a
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	c = be
	goto a
k:
	if bd == 0 {
		c = bc
		goto a
	}
	be = bc
	bf = bd
	goto o
y:
	mk = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < mk {
		bc = bX
		bd = bY
		goto k
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ml
	if ml != 0 {
		bc = bX
		bd = bY
		goto k
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	bc = bX
	bd = bY
	goto k
l:
	if a9 == 0 {
		bc = ba
		bd = bb
		goto k
	}
	bW = a9
	bX = ba
	bY = bb
	goto y
h:
	mi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mi {
		a9 = X
		ba = Y
		bb = Z
		goto l
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = mj
	if mj != 0 {
		a9 = X
		ba = Y
		bb = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	a9 = X
	ba = Y
	bb = Z
	goto l
e:
	if A == 0 {
		a9 = B
		ba = C
		bb = D
		goto l
	}
	W = A
	X = B
	Y = C
	Z = D
	goto h
R:
	mg = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < mg {
		A = cj
		B = ck
		C = cl
		D = cm
		goto e
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = mh
	if mh != 0 {
		A = cj
		B = ck
		C = cl
		D = cm
		goto e
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	A = cj
	B = ck
	C = cl
	D = cm
	goto e
p:
	if bV == 0 {
		A = bR
		B = bS
		C = bT
		D = bU
		goto e
	}
	cj = bR
	ck = bS
	cl = bT
	cm = bU
	cn = bV
	goto R
z:
	me = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < me {
		bR = bL
		bS = bM
		bT = bN
		bU = bO
		bV = bQ
		goto p
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mf
	if mf != 0 {
		bR = bL
		bS = bM
		bT = bN
		bU = bO
		bV = bQ
		goto p
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	bR = bL
	bS = bM
	bT = bN
	bU = bO
	bV = bQ
	goto p
d:
	dP = 0
	bL = dP
	bM = dP
	bN = x
	bO = y
	bP = z
	bQ = dP
	goto z
q:
	if bJ == 0 {
		bR = bF
		bS = bG
		bT = bH
		bU = bI
		bV = bK
		goto p
	}
	bL = bF
	bM = bG
	bN = bH
	bO = bI
	bP = bJ
	bQ = bK
	goto z
S:
	md = 0
	bF = md
	bG = md
	bH = l9
	bI = ma
	bJ = mb
	bK = mc
	goto q
m:
	l7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < l7 {
		goto T
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = l8
	if l8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
T:
	l9 = bC
	ma = bD
	mb = bE
	mc = 0
	goto S
i:
	aE = a6
	bC = a7
	bD = 0
	bE = a8
	goto m
A:
	l6 = 0
	bL = dL
	bM = l6
	bN = dM
	bO = dN
	bP = dO
	bQ = l6
	goto z
g:
	dK = 0
	bF = dK
	bG = dK
	bH = aB
	bI = dK
	bJ = aC
	bK = aD
	goto q
B:
	aB = 121
	aC = dI
	aD = dJ
	goto g
j:
	l5 = 0
	W = a4
	X = l5
	Y = a5
	Z = l5
	goto h
b:
	l3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < l4 {
		goto n
	}
	tg = m.G5
	*(*int32)(unsafe.Add(a, uint32(tg))) = l4 + 1
	goto n
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto b
U:
	la = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < la {
		goto V
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lb
	if lb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	if k9 == 0 {
		goto W
	}
	sn = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(d)+20))
	sp = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[91])))
	sq = m.Env.PySet_Add(m, so, sp)
	a = m.M
	if sq != -1 {
		goto W
	}
	c = 119
	goto a
C:
	aB = 124
	aC = dz
	aD = dA
	goto g
cr:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ch == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < k7 {
		goto D
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = k8
	if k8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	goto c
cs:
	Fn7037(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	goto c
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	kY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kY {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = kY + 1
ct:
	sk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sk
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	bA = m.Env.PyObject_VectorcallMethod(m, sm, b+16, int32(-2147483646), int32(0))
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kZ {
		goto Y
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = k0
	if k0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Y:
	k1 = 150
	if bA == 0 {
		c = k1
		goto a
	}
	k2 = Fn7157(m, l0, bA, b+28)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < k3 {
		goto Z
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = k4
	if k4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
Z:
	if k2 == 1 {
		goto cr
	}
	if k2 != 0 {
		c = k1
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k5 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < k5 {
		goto b
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = k6
	if k6 == 0 {
		V = dy
		goto f
	}
	goto b
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	kN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kN {
		cg = aZ
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kN + 1
	sd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cg = sd
cu:
	se = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[93])))
	sf = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(sf)+72))
	if kP == 0 {
		goto cv
	}
	sg = m.T0[kP].(func(*base.Module, int32, int32) int32)(m, cg, kO)
	a = m.M
	a0 = sg
cw:
	if a0 != 0 {
		goto cx
	}
	a6 = aZ
	a7 = 149
	a8 = do
	goto i
ab:
	kC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kC {
		goto ac
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kD
	if kD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	if kB == 0 {
		goto cy
	}
	rW = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	rY = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[94])))
	rZ = m.Env.PyObject_DelItem(m, rX, rY)
	a = m.M
	if 0 <= rZ {
		goto r
	}
	c = 144
	goto a
ad:
	if ds == 0 {
		goto cz
	}
	aE = ds
	bC = dt
	bD = du
	bE = dv
	goto m
E:
	rg = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[93])))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	rh = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(rh)+72))
	if jN == 0 {
		goto cA
	}
	ri = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, dj, jM)
	a = m.M
	L = ri
cB:
	jO = 139
	if L == 0 {
		a4 = n
		a5 = jO
		goto j
	}
	jP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	rk = m.G9
	rl = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[95])))
	if jP == rk {
		goto cC
	}
	rm = m.G33
	if jP != rm {
		goto cD
	}
cC:
	rn = Fn7156(m, L, jQ)
	a = m.M
	au = rn
cE:
	if au != 0 {
		goto cF
	}
	W = n
	X = 0
	Y = jO
	Z = L
	goto h
cG:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cd == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jK = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jK {
		goto F
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jL
	if jL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 10
	goto c
cH:
	Fn7037(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 9
	goto c
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	jB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jB {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = jB + 1
cI:
	rd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rd
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	by = m.Env.PyObject_VectorcallMethod(m, rf, b+16, int32(-2147483646), int32(0))
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jC {
		goto af
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jD
	if jD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
af:
	jE = 163
	if by == 0 {
		c = jE
		goto a
	}
	jF = Fn7157(m, l0, by, b+28)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jG {
		goto ag
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jH
	if jH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ag:
	if jF == 1 {
		goto cG
	}
	if jF != 0 {
		c = jE
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jI = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < jI {
		goto b
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = jJ
	if jJ == 0 {
		V = di
		goto f
	}
	goto b
G:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c8
	iF = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < iF {
		goto ah
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = iG
	if iG != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
ah:
	iH = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[96])))
	da = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[97])))
	qr = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, qq, da, qr)
	a = m.M
	if bw == 0 {
		goto cJ
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iI {
		l = bw
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = iI + 1
	l = bw
ai:
	qv = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[93])))
	db = *(*int32)(unsafe.Add(a, uint32(d)+36))
	qw = *(*int32)(unsafe.Add(a, uint32(db)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(qw)+72))
	if iM == 0 {
		goto cK
	}
	qx = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, db, iL)
	a = m.M
	K = qx
cL:
	if K != 0 {
		goto cM
	}
	be = 155
	bf = l
	goto o
cN:
	if 1073741823 < ca {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ca + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	qk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ql = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ql
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qk
	qm = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[98])))
	if ao != 0 {
		goto cP
	}
	iB = J
cQ:
	bc = 153
	bd = iB
	goto k
H:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c5
	is = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < is {
		goto aj
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = it
	if it != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aj:
	iu = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[96])))
	c7 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[97])))
	qg = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, qf, c7, qg)
	a = m.M
	if bu == 0 {
		goto cR
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iv {
		n = bu
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = iv + 1
	n = bu
	goto E
ak:
	J = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(J)))
	if ij != 0 {
		goto cN
	}
	if 1073741823 < ca {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ca + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	p9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qa = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = qa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p9
	qb = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[98])))
	if an == 0 {
		in = J
		goto cT
	}
	ik = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ik {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ik + 1
cU:
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[99])))
	bt = m.Env.PyObject_VectorcallMethod(m, qd, b+16, int32(-2147483646), an)
	a = m.M
	Fn6988(m, J)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < il {
		goto al
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = im
	if im != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
al:
	if bt != 0 {
		goto cV
	}
	in = 0
cT:
	io = 0
	A = in
	B = io
	C = 137
	D = io
	goto e
cW:
	ii = m.Env.PyObject_IsTrue(m, aQ)
	a = m.M
	if 0 <= ii {
		ij = ii
		goto ak
	}
	c = 135
	goto a
cX:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b9 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ig {
		goto I
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ih
	if ih != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto c
cY:
	Fn7037(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
am:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	h6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < h6 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = h6 + 1
cZ:
	p6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p6
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	bs = m.Env.PyObject_VectorcallMethod(m, p8, b+16, int32(-2147483646), int32(0))
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < h7 {
		goto an
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = h8
	if h8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
an:
	h9 = 134
	if bs == 0 {
		c = h9
		goto a
	}
	ia = Fn7157(m, l0, bs, b+28)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ib {
		goto ao
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ic
	if ic != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ao:
	if ia == 1 {
		goto cX
	}
	if ia != 0 {
		c = h9
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	id = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < id {
		goto b
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = ie
	if ie == 0 {
		V = c4
		goto f
	}
	goto b
c0:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+36))
	hV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hV {
		b8 = aR
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hV + 1
	pZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b8 = pZ
c1:
	p0 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[93])))
	p1 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(p1)+72))
	if hX == 0 {
		goto c2
	}
	p2 = m.T0[hX].(func(*base.Module, int32, int32) int32)(m, b8, hW)
	a = m.M
	aS = p2
c3:
	if aS != 0 {
		goto c4
	}
	x = 133
	y = 0
	z = aR
	goto d
ap:
	pV = m.G23
	if aQ == pV {
		goto aq
	}
	pW = m.G24
	if aQ == pW {
		goto aq
	}
	pX = m.G5
	if aQ != pX {
		goto cW
	}
aq:
	pY = m.G23
	ij = base.B2i32(aQ == pY)
	goto ak
ar:
	if hU == 0 {
		goto c0
	}
	pU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aQ = pU
	goto ap
c5:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b7 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hS {
		goto J
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hT
	if hT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 15
	goto c
c6:
	Fn7037(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 14
	goto c
as:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	hJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hJ {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = hJ + 1
c7:
	pR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pR
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	bq = m.Env.PyObject_VectorcallMethod(m, pT, b+16, int32(-2147483646), int32(0))
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hK {
		goto at
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hL
	if hL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
at:
	hM = 177
	if bq == 0 {
		c = hM
		goto a
	}
	hN = Fn7157(m, l0, bq, b+28)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hO {
		goto au
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hP
	if hP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
au:
	if hN == 1 {
		goto c5
	}
	if hN != 0 {
		c = hM
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hQ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hQ {
		goto b
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = hR
	if hR == 0 {
		V = c2
		goto f
	}
	goto b
c8:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hf = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hf {
		k = cZ
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hf + 1
	pz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	k = pz
c9:
	hg = 0
	hh = 172
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[100])))
	hi = Fn7168(m, k, pB)
	a = m.M
	if hg <= hi {
		goto da
	}
	A = k
	B = hg
	C = hh
	D = 0
	goto e
K:
	ps = m.G1
	g1 = 0
	pt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	pu = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[101])))
	pv = m.Env.PyObject_SetItem(m, pt, pu, am)
	a = m.M
	if g1 <= pv {
		goto db
	}
	A = am
	B = g1
	C = 169
	D = 0
	goto e
av:
	ov = m.G1
	ga = 127
	ow = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ox = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[102])))
	gb = Fn7168(m, ow, ox)
	a = m.M
	if gb < 0 {
		c = ga
		goto a
	}
	if gb == 0 {
		goto dc
	}
	oy = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[103])))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	oz = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(oz)+72))
	if gd == 0 {
		goto dd
	}
	oA = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, cQ, gc)
	a = m.M
	j = oA
de:
	if j == 0 {
		c = ga
		goto a
	}
	oC = m.G23
	if j == oC {
		goto aw
	}
	oD = m.G24
	if j == oD {
		goto aw
	}
	oE = m.G5
	if j != oE {
		goto df
	}
aw:
	oF = m.G23
	gg = base.B2i32(j == oF)
dg:
	gh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gh {
		goto ax
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gi
	if gi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	if gg == 0 {
		goto dh
	}
dc:
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	oI = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[102])))
	gj = Fn7168(m, oH, oI)
	a = m.M
	if 0 <= gj {
		goto di
	}
	c = 164
	goto a
s:
	n4 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[104])))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	n5 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(n5)+72))
	if fI == 0 {
		goto dj
	}
	n6 = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, cL, fH)
	a = m.M
	g = n6
dk:
	cM = 124
	if g == 0 {
		c = cM
		goto a
	}
	n8 = m.G23
	if g == n8 {
		goto ay
	}
	n9 = m.G24
	if g == n9 {
		goto ay
	}
	oa = m.G5
	if g != oa {
		goto dl
	}
ay:
	ob = m.G23
	fL = base.B2i32(g == ob)
dm:
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fM {
		goto az
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fN
	if fN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
az:
	if fL != 0 {
		goto aA
	}
	oc = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[105])))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	od = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if fP == 0 {
		goto dn
	}
	oe = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, cN, fO)
	a = m.M
	h = oe
do:
	if h == 0 {
		c = cM
		goto a
	}
	og = m.G23
	if h == og {
		goto aB
	}
	oh = m.G24
	if h == oh {
		goto aB
	}
	oi = m.G5
	if h != oi {
		goto dp
	}
aB:
	oj = m.G23
	fS = base.B2i32(h == oj)
dq:
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fT {
		goto aC
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fU
	if fU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aC:
	if fS != 0 {
		goto aA
	}
	ok = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[106])))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ol = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(ol)+72))
	if fW == 0 {
		goto dr
	}
	om = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, cO, fV)
	a = m.M
	i = om
ds:
	if i == 0 {
		c = cM
		goto a
	}
	oo = m.G23
	if i == oo {
		goto aD
	}
	op = m.G24
	if i == op {
		goto aD
	}
	oq = m.G5
	if i != oq {
		goto dt
	}
aD:
	or = m.G23
	fZ = base.B2i32(i == or)
du:
	f0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f0 {
		goto aE
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f1
	if f1 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aE:
	if fZ == 0 {
		goto av
	}
aA:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	f2 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < f2 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = f2 + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	os = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = os
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[92])))
	f3 = 0
	bk = m.Env.PyObject_VectorcallMethod(m, ou, b+16, int32(-2147483646), f3)
	a = m.M
	Fn6988(m, b3)
	a = m.M
	f4 = 126
	if bk == f3 {
		c = f4
		goto a
	}
	f5 = Fn7157(m, l0, bk, b+28)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f6 {
		goto aF
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f7
	if f7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aF:
	if f5 == 1 {
		goto dw
	}
	if f5 != 0 {
		c = f4
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f8 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < f8 {
		goto b
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = f9
	if f9 != 0 {
		goto b
	}
	V = cP
	goto f
t:
	fF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fF {
		goto s
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fG
	if fG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto s
aG:
	if fA != 0 {
		goto t
	}
	fB = 0
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[107])))
	fC = Fn7168(m, e, n3)
	a = m.M
	if fB <= fC {
		goto dx
	}
	aB = 123
	aC = e
	aD = fB
	goto g
u:
	fw = 123
	I = m.Env.PyObject_RichCompare(m, e, bj, int32(2))
	a = m.M
	if I != 0 {
		goto dy
	}
	aB = fw
	aC = e
	aD = 0
	goto g
dz:
	if 1073741823 < b1 {
		c = bi
		goto a
	}
	fv = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fv
	if fv != 0 {
		c = bi
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = bi
	goto a
dA:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fu = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fu {
		e = cI
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fu + 1
	nP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e = nP
dB:
	nQ = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[102])))
	nR = m.G5
	if bj != nR {
		goto dC
	}
	nS = m.G5
	if e != nS {
		goto u
	}
	goto t
v:
	mN = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[93])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	mO = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(mO)+76))
	if d3 == 0 {
		goto dD
	}
	mP = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, cr, d1, d2)
	a = m.M
	d4 = mP
dE:
	if 0 <= d4 {
		goto dF
	}
	c = 111
	goto a
aH:
	if d0 == 0 {
		goto dA
	}
	goto v
w:
	dX = 108
	F = m.Env.PyObject_RichCompare(m, E, bg, int32(2))
	a = m.M
	if F == 0 {
		c = dX
		goto a
	}
	mI = m.G23
	if F == mI {
		goto aI
	}
	mJ = m.G24
	if F == mJ {
		goto aI
	}
	mK = m.G5
	if F != mK {
		goto dG
	}
aI:
	mL = m.G23
	cq = base.B2i32(F == mL)
dH:
	dY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dY {
		goto aJ
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dZ
	if dZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aJ:
	if cq < 0 {
		c = dX
		goto a
	}
	d0 = cq
	goto aH
cp:
	if l2 != 0 {
		goto b
	}
	c = 177
	goto a
co:
	if l2 != 0 {
		goto as
	}
	c = 176
	goto a
cn:
	if l2 != 0 {
		goto b
	}
	c = 173
	goto a
cm:
	if l2 != 0 {
		goto b
	}
	c = 171
	goto a
cl:
	if l2 != 0 {
		goto dI
	}
	c = 169
	goto a
ck:
	if l2 != 0 {
		goto b
	}
	c = 163
	goto a
cj:
	if l2 != 0 {
		goto ae
	}
	c = 162
	goto a
ci:
	if l2 != 0 {
		goto dJ
	}
	c = 153
	goto a
ch:
	if l2 != 0 {
		goto b
	}
	c = 150
	goto a
cg:
	if l2 != 0 {
		goto X
	}
	c = 149
	goto a
cf:
	if l2 != 0 {
		goto dK
	}
	c = 137
	goto a
ce:
	if l2 != 0 {
		goto b
	}
	c = 134
	goto a
cd:
	if l2 != 0 {
		goto am
	}
	c = 133
	goto a
cc:
	if l2 != 0 {
		goto b
	}
	c = 126
	goto a
cb:
	if l2 != 0 {
		goto b
	}
	c = 122
	goto a
ca:
	ms = m.G5
	if l2 == ms {
		goto dL
	}
	dR = 106
	if l2 == 0 {
		c = dR
		goto a
	}
	mt = m.G1
	mu = m.G15
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	m.Env.PyErr_SetString(m, mv, mt+56199)
	a = m.M
	c = dR
	goto a
dL:
	co = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(co)+4))
	mw = m.G9
	mx = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[90])))
	if dS == mw {
		goto dM
	}
	my = m.G33
	if dS != my {
		goto dN
	}
dM:
	mz = Fn7156(m, co, dT)
	a = m.M
	E = mz
dO:
	if E != 0 {
		goto dP
	}
	c = 107
	goto a
dN:
	mA = m.Env.PyObject_GetItem(m, co, dT)
	a = m.M
	E = mA
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = E
	mB = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[108])))
	mC = m.G5
	if bg != mC {
		goto dQ
	}
	mD = m.G5
	if E != mD {
		goto w
	}
	goto v
dQ:
	cp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	mE = m.G22
	if cp == mE {
		goto w
	}
	mF = m.G25
	if cp != mF {
		goto dR
	}
	if E == bg {
		goto v
	}
	goto w
dR:
	mG = m.G11
	if cp != mG {
		goto w
	}
	if E == bg {
		goto v
	}
	mH = m.Env.PyUnicode_Equal(m, E, bg)
	a = m.M
	d0 = base.B2i32(mH != 0)
	goto aH
dK:
	dU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dU {
		c5 = l2
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dU + 1
	c5 = l2
	goto H
dJ:
	dV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dV {
		c8 = l2
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dV + 1
	c8 = l2
	goto G
dI:
	dW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dW {
		am = l2
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dW + 1
	am = l2
	goto K
dG:
	mM = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	cq = mM
	goto dH
dD:
	mQ = m.Env.PyObject_SetAttr(m, cr, d1, d2)
	a = m.M
	d4 = mQ
	goto dE
dF:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d5 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = d5 + 1
dS:
	d6 = 0
	bh = m.Env.PyList_New(m, d6)
	a = m.M
	if bh == 0 {
		x = 112
		y = d6
		z = aa
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	d7 = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	bZ = m.Env.PyObject_VectorcallMethod(m, mS, b+16, int32(-2147483645), int32(0))
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d8 {
		goto aK
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d9
	if d9 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	ea = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ea {
		goto aL
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eb
	if eb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aL:
	if bZ == 0 {
		c = 112
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ec {
		goto aM
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ed
	if ed != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aM:
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[110])))
	s = Fn7005(m, mU)
	a = m.M
	if s == 0 {
		c = 113
		goto a
	}
	mV = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[93])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+36))
	mW = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if ef == 0 {
		goto dT
	}
	mX = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, cs, ee)
	a = m.M
	G = mX
dU:
	eg = 113
	ct = 0
	if G == ct {
		x = eg
		y = ct
		z = s
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	mZ = m.G9
	m0 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[95])))
	if eh == mZ {
		goto dV
	}
	m1 = m.G33
	if eh != m1 {
		goto dW
	}
dV:
	m2 = Fn7156(m, G, ei)
	a = m.M
	ab = m2
dX:
	if ab == 0 {
		dL = G
		dM = eg
		dN = ct
		dO = s
		goto A
	}
	ej = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ej {
		goto aN
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	if ek != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aN:
	m4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m5 = m.G28
	if m4 == m5 {
		goto dY
	}
	ep = -2147483648
	eq = b + 20
	aF = s
	b0 = 0
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b0
	m6 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[111])))
	if ac == 0 {
		ey = ab
		ez = aF
		eA = b0
		goto d0
	}
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < er {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = er + 1
d1:
	cw = m.Env.PyObject_Vectorcall(m, aF, eq, ep, ac)
	a = m.M
	Fn6988(m, b0)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < es {
		goto aO
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = et
	if et != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aO:
	eu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eu {
		goto aP
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ev
	if ev != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aP:
	ew = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ew {
		goto aQ
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ex
	if ex != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aQ:
	if cw != 0 {
		goto d2
	}
	cx = 0
	ey = cx
	ez = cx
	eA = cx
d0:
	eB = 0
	bF = eB
	bG = ey
	bH = 113
	bI = eB
	bJ = ez
	bK = eA
	goto q
dT:
	mY = m.Env.PyObject_GetAttr(m, cs, ee)
	a = m.M
	G = mY
	goto dU
dW:
	m3 = m.Env.PyObject_GetItem(m, G, ei)
	a = m.M
	ab = m3
	goto dX
dY:
	cu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+12))
	el = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < el {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = el + 1
d3:
	em = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < em {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = em + 1
d4:
	en = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < en {
		goto aR
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eo
	if eo != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aR:
	ep = 1
	eq = b + 16
	aF = cu
	b0 = cv
	goto dZ
d2:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cw
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[112])))
	eC = m.Env.PySequence_Contains(m, cw, m8)
	a = m.M
	if !(0 <= eC) {
		c = 114
		goto a
	}
	m9 = m.G24
	na = m.G23
	if eC == 1 {
		goto d5
	}
	H = m9
d6:
	eD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eD {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eD + 1
d7:
	nb = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[104])))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+36))
	nc = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(nc)+76))
	if eF == 0 {
		goto d8
	}
	nd = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, cy, eE, H)
	a = m.M
	eG = nd
d9:
	cz = 0
	if cz <= eG {
		goto ea
	}
	a6 = H
	a7 = 114
	a8 = cz
	goto i
d5:
	H = na
	goto d6
d8:
	ne = m.Env.PyObject_SetAttr(m, cy, eE, H)
	a = m.M
	eG = ne
	goto d9
ea:
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eH {
		goto aS
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eI
	if eI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aS:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eJ = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	nf = m.G9
	ng = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[113])))
	if eJ == nf {
		goto eb
	}
	nh = m.G33
	if eJ != nh {
		goto ec
	}
eb:
	ni = Fn7156(m, cA, eK)
	a = m.M
	ad = ni
ed:
	if ad != 0 {
		goto ee
	}
	c = 115
	goto a
ec:
	nj = m.Env.PyObject_GetItem(m, cA, eK)
	a = m.M
	ad = nj
	goto ed
ee:
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[114])))
	ae = Fn7166(m, ad, nl)
	a = m.M
	if ae == 0 {
		a6 = ad
		a7 = 115
		a8 = cz
		goto i
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eL {
		goto aT
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eM
	if eM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aT:
	nm = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[105])))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	nn = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(nn)+76))
	if eO == 0 {
		goto ef
	}
	no = m.T0[eO].(func(*base.Module, int32, int32, int32) int32)(m, cB, eN, ae)
	a = m.M
	eP = no
eg:
	eQ = 0
	if eQ <= eP {
		goto eh
	}
	x = 115
	y = eQ
	z = ae
	goto d
ef:
	np = m.Env.PyObject_SetAttr(m, cB, eN, ae)
	a = m.M
	eP = np
	goto eg
eh:
	eR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eR {
		goto aU
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eS
	if eS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aU:
	nq = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[115])))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nr = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if eU == 0 {
		goto ei
	}
	ns = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, cC, eT)
	a = m.M
	P = ns
ej:
	bi = 116
	if P == 0 {
		c = bi
		goto a
	}
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[116])))
	t = Fn7051(m, P, nv)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if t == 0 {
		goto dz
	}
	if 1073741823 < b1 {
		goto aV
	}
	eV = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eV
	if eV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aV:
	eW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eW {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eW + 1
ek:
	eX = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	aG = m.Env.PyObject_VectorcallMethod(m, nx, b+16, int32(-2147483646), int32(0))
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eY {
		goto L
	}
	cD = eY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		e0 = cD
		goto el
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eZ {
		goto L
	}
	e0 = eZ
el:
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e1
	if e1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if aG == 0 {
		c = bi
		goto a
	}
	u = Fn7167(m, aG)
	a = m.M
	if u != 0 {
		goto em
	}
	cE = 0
	cj = cE
	ck = cE
	cl = 116
	cm = cE
	cn = aG
	goto R
ei:
	nt = m.Env.PyObject_GetAttr(m, cC, eT)
	a = m.M
	P = nt
	goto ej
em:
	e2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e2 {
		goto aW
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e3
	if e3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aW:
	e4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e4 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e4 + 1
en:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e5
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Q = m.Env.PyObject_VectorcallMethod(m, nz, b+16, int32(-2147483647), e5)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e6 {
		goto M
	}
	cF = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		e8 = cF
		goto eo
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e7 {
		goto M
	}
	e8 = e7
eo:
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	if e9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	fa = 116
	if Q == 0 {
		c = fa
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fb {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fb + 1
ep:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	nA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[120])))
	aH = m.Env.PyObject_VectorcallMethod(m, nB, b+16, int32(-2147483647), fc)
	a = m.M
	Fn6988(m, Q)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fd {
		goto aX
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fe
	if fe != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aX:
	if aH == 0 {
		c = fa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH
	ff = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ff {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ff + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	fg = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nC
	fh = 0
	nD = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[118])))
	aI = m.Env.PyObject_VectorcallMethod(m, nD, b+16, int32(-2147483646), fh)
	a = m.M
	Fn6988(m, aH)
	a = m.M
	if aI == 0 {
		c = 117
		goto a
	}
	aJ = Fn7167(m, aI)
	a = m.M
	if aJ == 0 {
		x = 117
		y = fh
		z = aI
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fi {
		goto aY
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fj
	if fj != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aY:
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[122])))
	R = m.Env.PyNumber_Add(m, aJ, nF)
	a = m.M
	if R == 0 {
		a4 = aJ
		a5 = 117
		goto j
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fk {
		goto aZ
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fl
	if fl != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aZ:
	cG = 117
	cH = 0
	aK = m.Env.PySet_New(m, cH)
	a = m.M
	if aK == cH {
		x = cG
		y = cH
		z = R
		goto d
	}
	fm = 0
	nG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	nH = m.Env.PySet_Add(m, aK, nG)
	a = m.M
	if nH < fm {
		dL = aK
		dM = cG
		dN = fm
		dO = R
		goto A
	}
	fn = 0
	nI = m.Env.PySet_Add(m, aK, R)
	a = m.M
	if nI < fn {
		dL = aK
		dM = cG
		dN = fn
		dO = R
		goto A
	}
	fo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fo {
		goto a0
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fp
	if fp != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aK
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fq {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fq + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	fr = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[124])))
	v = m.Env.PyObject_VectorcallMethod(m, nK, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn6988(m, b2)
	a = m.M
	if v == 0 {
		c = 118
		goto a
	}
	nL = m.G23
	if v == nL {
		goto a1
	}
	nM = m.G24
	if v == nM {
		goto a1
	}
	nN = m.G5
	if v != nN {
		goto es
	}
a1:
	nO = m.G23
	k9 = base.B2i32(v == nO)
	goto U
es:
	fs = 0
	ft = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if fs <= ft {
		k9 = ft
		goto U
	}
	A = v
	B = fs
	C = 118
	D = 0
	goto e
dC:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nT = m.G22
	if cJ == nT {
		goto u
	}
	nU = m.G25
	if cJ != nU {
		goto et
	}
	if e == bj {
		goto t
	}
	goto u
et:
	nV = m.G11
	if cJ != nV {
		goto u
	}
	if e == bj {
		goto t
	}
	nW = m.Env.PyUnicode_Equal(m, e, bj)
	a = m.M
	fA = base.B2i32(nW != 0)
	goto aG
dy:
	nX = m.G23
	if I == nX {
		goto a2
	}
	nY = m.G24
	if I == nY {
		goto a2
	}
	nZ = m.G5
	if I != nZ {
		goto eu
	}
a2:
	n0 = m.G23
	cK = base.B2i32(I == n0)
ev:
	fx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fx {
		goto a3
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fy
	if fy != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a3:
	fz = 0
	if cK < fz {
		aB = fw
		aC = e
		aD = fz
		goto g
	}
	fA = cK
	goto aG
eu:
	n1 = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cK = n1
	goto ev
dx:
	fD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fD {
		goto a4
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fE
	if fE != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a4:
	if fC == 0 {
		goto av
	}
	goto s
dj:
	n7 = m.Env.PyObject_GetAttr(m, cL, fH)
	a = m.M
	g = n7
	goto dk
dl:
	fJ = 0
	fK = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if fK < fJ {
		dz = g
		dA = fJ
		goto C
	}
	fL = fK
	goto dm
dn:
	of = m.Env.PyObject_GetAttr(m, cN, fO)
	a = m.M
	h = of
	goto do
dp:
	fQ = 0
	fR = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if fR < fQ {
		dz = h
		dA = fQ
		goto C
	}
	fS = fR
	goto dq
dr:
	on = m.Env.PyObject_GetAttr(m, cO, fV)
	a = m.M
	i = on
	goto ds
dt:
	fX = 0
	fY = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if fY < fX {
		dz = i
		dA = fX
		goto C
	}
	fZ = fY
	goto du
dw:
	Fn7037(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
di:
	if gj == 0 {
		goto c8
	}
	pa = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[115])))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	pb = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if gK == 0 {
		goto ew
	}
	pc = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, cV, gJ)
	a = m.M
	aj = pc
ex:
	if aj != 0 {
		goto ey
	}
	c = 166
	goto a
dh:
	oJ = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[103])))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+36))
	oK = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(oK)+76))
	if gl == 0 {
		goto ez
	}
	oL = m.G23
	oM = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, cR, gk, oL)
	a = m.M
	gm = oM
eA:
	if 0 <= gm {
		goto eB
	}
	c = 128
	goto a
dd:
	oB = m.Env.PyObject_GetAttr(m, cQ, gc)
	a = m.M
	j = oB
	goto de
df:
	ge = 0
	gf = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ge <= gf {
		gg = gf
		goto dg
	}
	aB = 127
	aC = j
	aD = ge
	goto g
ez:
	oN = m.G23
	oO = m.Env.PyObject_SetAttr(m, cR, gk, oN)
	a = m.M
	gm = oO
	goto eA
eB:
	oP = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[115])))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	oQ = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if gp == 0 {
		goto eC
	}
	oR = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, cS, gn)
	a = m.M
	af = oR
eD:
	if af != 0 {
		goto eE
	}
	c = 129
	goto a
eC:
	oS = m.Env.PyObject_GetAttr(m, cS, gn)
	a = m.M
	af = oS
	goto eD
eE:
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[125])))
	gq = Fn7051(m, af, oU)
	a = m.M
	if gq == 0 {
		x = 129
		y = 0
		z = af
		goto d
	}
	gr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gr {
		goto a5
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gs
	if gs != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gq
	oV = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[115])))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	oW = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if gu == 0 {
		goto eF
	}
	oX = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, cT, gt)
	a = m.M
	ag = oX
eG:
	if ag != 0 {
		goto eH
	}
	c = 130
	goto a
eF:
	oY = m.Env.PyObject_GetAttr(m, cT, gt)
	a = m.M
	ag = oY
	goto eG
eH:
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[126])))
	gv = Fn7051(m, ag, o0)
	a = m.M
	if gv == 0 {
		a6 = ag
		a7 = 130
		a8 = 0
		goto i
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gw {
		goto a6
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gx
	if gx != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = gv
	gy = 131
	o1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gz = m.Env.PyObject_Size(m, o1)
	a = m.M
	if gz == -1 {
		c = gy
		goto a
	}
	ah = m.Env.PyLong_FromSsize_t(m, gz)
	a = m.M
	if ah == 0 {
		c = gy
		goto a
	}
	o2 = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[127])))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	o3 = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(o3)+72))
	if gB == 0 {
		goto eI
	}
	o4 = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, cU, gA)
	a = m.M
	ai = o4
eJ:
	if ai != 0 {
		goto eK
	}
	x = 131
	y = 0
	z = ah
	goto d
eI:
	o5 = m.Env.PyObject_GetAttr(m, cU, gA)
	a = m.M
	ai = o5
	goto eJ
eK:
	gC = 0
	gD = Fn7169(m, ah, ai)
	a = m.M
	if !(gC <= gD) {
		aE = ai
		bC = 131
		bD = gC
		bE = ah
		goto m
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gE {
		goto a7
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gF
	if gF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a7:
	gG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gG {
		goto a8
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gH
	if gH != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a8:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if gD == 0 {
		aQ = aL
		goto ap
	}
	o6 = m.G23
	if aL == o6 {
		goto a9
	}
	o7 = m.G24
	if aL == o7 {
		goto a9
	}
	o8 = m.G5
	if aL != o8 {
		goto eL
	}
a9:
	o9 = m.G23
	hU = base.B2i32(aL == o9)
	goto ar
eL:
	gI = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	if 0 <= gI {
		hU = gI
		goto ar
	}
	c = 131
	goto a
ew:
	pd = m.Env.PyObject_GetAttr(m, cV, gJ)
	a = m.M
	aj = pd
	goto ex
ey:
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[125])))
	gL = Fn7051(m, aj, pf)
	a = m.M
	if gL == 0 {
		a4 = aj
		a5 = 166
		goto j
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gM {
		goto ba
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gN
	if gN != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gL
	pg = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[115])))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ph = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(ph)+72))
	if gP == 0 {
		goto eM
	}
	pi = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, cW, gO)
	a = m.M
	ak = pi
eN:
	if ak != 0 {
		goto eO
	}
	c = 167
	goto a
eM:
	pj = m.Env.PyObject_GetAttr(m, cW, gO)
	a = m.M
	ak = pj
	goto eN
eO:
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[126])))
	cX = Fn7051(m, ak, pl)
	a = m.M
	if cX == 0 {
		bW = ak
		bX = 167
		bY = 0
		goto y
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gQ {
		goto bb
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gR
	if gR != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cX
	bl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gS = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gS {
		gT = cX
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gS + 1
	pm = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gT = pm
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bl
	pn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pn
	po = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[98])))
	if al == 0 {
		gX = bl
		goto eQ
	}
	gU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gU {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gU + 1
eR:
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[99])))
	bm = m.Env.PyObject_VectorcallMethod(m, pq, b+16, int32(-2147483646), al)
	a = m.M
	Fn6988(m, bl)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gV {
		goto bc
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gW
	if gW != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bc:
	if bm != 0 {
		goto eS
	}
	gX = 0
eQ:
	a9 = gX
	ba = 169
	bb = 0
	goto l
eS:
	gY = Fn7157(m, l0, bm, b+28)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gZ {
		goto bd
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g0
	if g0 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bd:
	if gY == 1 {
		goto eT
	}
	if gY != 0 {
		c = 169
		goto a
	}
	pr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	am = pr
	goto K
eT:
	Fn7037(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 11
	goto c
db:
	g2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g2 {
		goto be
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g3
	if g3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
be:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	g4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g4 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = g4 + 1
eU:
	pw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pw
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	bn = m.Env.PyObject_VectorcallMethod(m, py, b+16, int32(-2147483646), int32(0))
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g5 {
		goto bf
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = g6
	if g6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bf:
	g7 = 171
	if bn == 0 {
		c = g7
		goto a
	}
	g8 = Fn7157(m, l0, bn, b+28)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g9 {
		goto bg
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ha
	if ha != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bg:
	if g8 == 1 {
		goto eV
	}
	if g8 != 0 {
		c = g7
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hb = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hb {
		goto b
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hc
	if hc == 0 {
		V = cY
		goto f
	}
	goto b
eV:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b4 == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hd {
		goto N
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = he
	if he != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 12
	goto c
da:
	if hi != 0 {
		goto eW
	}
	hj = 0
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[128])))
	hk = Fn7168(m, k, pD)
	a = m.M
	if hj <= hk {
		goto eX
	}
	A = k
	B = hj
	C = hh
	D = 0
	goto e
eY:
	if hn == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	hy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hy {
		b6 = aN
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hy + 1
	pK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b6 = pK
eZ:
	pL = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[93])))
	pM = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(pM)+72))
	if hA == 0 {
		goto e0
	}
	pN = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, b6, hz)
	a = m.M
	aO = pN
e1:
	if aO != 0 {
		goto e2
	}
	be = 176
	bf = aN
	goto o
x:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	hq = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hq {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = hq + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b5
	pH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pH
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[92])))
	hr = 0
	bo = m.Env.PyObject_VectorcallMethod(m, pJ, b+16, int32(-2147483646), hr)
	a = m.M
	Fn6988(m, b5)
	a = m.M
	hs = 173
	if bo == hr {
		c = hs
		goto a
	}
	ht = Fn7157(m, l0, bo, b+28)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hu {
		goto bh
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hv
	if hv != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bh:
	if ht == 1 {
		goto e4
	}
	if ht != 0 {
		c = hs
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hw = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hw {
		goto b
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hx
	if hx == 0 {
		V = c0
		goto f
	}
	goto b
eW:
	ho = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ho {
		goto x
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hp
	if hp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto x
eX:
	hl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hl {
		goto bi
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hm
	if hm != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bi:
	if hk != 0 {
		goto x
	}
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	pG = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[107])))
	hn = Fn7168(m, pF, pG)
	a = m.M
	if 0 <= hn {
		goto eY
	}
	c = 174
	goto a
e4:
	Fn7037(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 13
	goto c
e0:
	pO = m.Env.PyObject_GetAttr(m, b6, hz)
	a = m.M
	aO = pO
	goto e1
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	bp = m.Env.PyObject_VectorcallMethod(m, pQ, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn6988(m, aN)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hB {
		goto bj
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hC
	if hC != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bj:
	hD = 176
	if bp == 0 {
		c = hD
		goto a
	}
	hE = Fn7157(m, l0, bp, b+28)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hF {
		goto bk
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hG
	if hG != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bk:
	if hE == 1 {
		goto c6
	}
	if hE != 0 {
		c = hD
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hH = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < hH {
		goto bl
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = hI
	if hI != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto as
c2:
	p3 = m.Env.PyObject_GetAttr(m, b8, hW)
	a = m.M
	aS = p3
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	br = m.Env.PyObject_VectorcallMethod(m, p5, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn6988(m, aR)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hY {
		goto bm
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hZ
	if hZ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bm:
	h0 = 133
	if br == 0 {
		c = h0
		goto a
	}
	h1 = Fn7157(m, l0, br, b+28)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h2 {
		goto bn
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h3
	if h3 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bn:
	if h1 == 1 {
		goto cY
	}
	if h1 != 0 {
		c = h0
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < h4 {
		goto bo
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = h5
	if h5 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto am
cV:
	ip = Fn7157(m, l0, bt, b+28)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iq {
		goto bp
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ir
	if ir != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bp:
	if ip == 1 {
		goto e5
	}
	if ip != 0 {
		c = 137
		goto a
	}
	qe = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c5 = qe
	goto H
e5:
	Fn7037(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto c
cR:
	iw = m.Env.PyErr_Occurred(m)
	a = m.M
	if iw == 0 {
		goto bq
	}
	qh = m.G17
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_GivenExceptionMatches(m, iw, qi)
	a = m.M
	if qj != 0 {
		goto e6
	}
	c = 139
	goto a
bq:
	ix = Fn7019(m, c7)
	a = m.M
	if ix != 0 {
		n = ix
		goto E
	}
	c = 139
	goto a
e6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bq
e7:
	iC = Fn7157(m, l0, bv, b+28)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iD {
		goto br
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iE
	if iE != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
br:
	if iC == 1 {
		goto e8
	}
	if iC == 0 {
		goto e9
	}
	c = 153
	goto a
cP:
	iy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iy {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = iy + 1
fa:
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[99])))
	bv = m.Env.PyObject_VectorcallMethod(m, qo, b+16, int32(-2147483646), ao)
	a = m.M
	Fn6988(m, J)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iz {
		goto bs
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iA
	if iA != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bs:
	if bv != 0 {
		goto e7
	}
	iB = 0
	goto cQ
e9:
	qp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c8 = qp
	goto G
e8:
	Fn7037(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	goto c
cJ:
	iJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iJ == 0 {
		goto bt
	}
	qs = m.G17
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = m.Env.PyErr_GivenExceptionMatches(m, iJ, qt)
	a = m.M
	if qu != 0 {
		goto fb
	}
	c = 155
	goto a
bt:
	iK = Fn7019(m, da)
	a = m.M
	if iK != 0 {
		l = iK
		goto ai
	}
	c = 155
	goto a
fb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
cK:
	qy = m.Env.PyObject_GetAttr(m, db, iL)
	a = m.M
	K = qy
	goto cL
cM:
	iN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	qz = m.G9
	qA = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[95])))
	if iN == qz {
		goto fc
	}
	qB = m.G33
	if iN != qB {
		goto fd
	}
fc:
	qC = Fn7156(m, K, iO)
	a = m.M
	ap = qC
fe:
	if ap != 0 {
		goto ff
	}
	bW = K
	bX = 155
	bY = l
	goto y
fd:
	qD = m.Env.PyObject_GetItem(m, K, iO)
	a = m.M
	ap = qD
	goto fe
ff:
	iP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iP {
		goto bu
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iQ
	if iQ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bu:
	qE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qF = m.G28
	if qE == qF {
		goto fg
	}
	iV = b + 20
	aq = 0
	aU = l
	iW = -2147483648
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	qG = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[111])))
	if ar == 0 {
		i6 = aq
		i7 = aU
		i8 = ap
		goto fi
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iX {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = iX + 1
fj:
	S = m.Env.PyObject_Vectorcall(m, aU, iV, iW, ar)
	a = m.M
	if aq == 0 {
		goto O
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iY {
		goto O
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iZ
	if iZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
O:
	i0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < i0 {
		goto bv
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = i1
	if i1 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bv:
	i2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < i2 {
		goto bw
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = i3
	if i3 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bw:
	i4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < i4 {
		goto bx
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = i5
	if i5 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bx:
	if S != 0 {
		goto fk
	}
	de = 0
	i6 = de
	i7 = de
	i8 = de
fi:
	ds = i6
	dt = 155
	du = i7
	dv = i8
	goto ad
fg:
	dc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iR = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < iR {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = iR + 1
fl:
	iS = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iS {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = iS + 1
fm:
	iT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iT {
		goto by
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iU
	if iU != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
by:
	iV = b + 16
	aq = dd
	aU = dc
	iW = 1
	goto fh
fk:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	i9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < i9 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = i9 + 1
fn:
	ja = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qH
	qI = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	cb = m.Env.PyObject_VectorcallMethod(m, qI, b+16, int32(-2147483646), int32(0))
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jb {
		goto bz
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jc
	if jc != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bz:
	if cb == 0 {
		c = 156
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jd {
		goto bA
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = je
	if je != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bA:
	df = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jf = *(*int32)(unsafe.Add(a, uint32(df)+4))
	qJ = m.G9
	qK = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[101])))
	if jf == qJ {
		goto fo
	}
	qL = m.G33
	if jf != qL {
		goto fp
	}
fo:
	qM = Fn7156(m, df, jg)
	a = m.M
	as = qM
fq:
	if as != 0 {
		goto fr
	}
	c = 157
	goto a
fp:
	qN = m.Env.PyObject_GetItem(m, df, jg)
	a = m.M
	as = qN
	goto fq
fr:
	jh = 0
	qO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ji = Fn7170(m, qO, as)
	a = m.M
	if !(jh <= ji) {
		W = as
		X = 0
		Y = 157
		Z = jh
		goto h
	}
	jj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jj {
		goto bB
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jk
	if jk != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bB:
	if ji == 0 {
		goto bC
	}
	qP = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[131])))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+36))
	qQ = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if jm == 0 {
		goto fs
	}
	qR = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, dg, jl)
	a = m.M
	at = qR
ft:
	if at != 0 {
		goto fu
	}
	c = 158
	goto a
bC:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	jq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jq {
		cc = aV
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = jq + 1
	q6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cc = q6
fv:
	q7 = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[93])))
	q8 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	js = *(*int32)(unsafe.Add(a, uint32(q8)+72))
	if js == 0 {
		goto fw
	}
	q9 = m.T0[js].(func(*base.Module, int32, int32) int32)(m, cc, jr)
	a = m.M
	aW = q9
fx:
	if aW != 0 {
		goto fy
	}
	be = 162
	bf = aV
	goto o
fs:
	qS = m.Env.PyObject_GetAttr(m, dg, jl)
	a = m.M
	at = qS
	goto ft
fu:
	qT = m.G1
	jn = 0
	qU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	qV = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[132])))
	qW = m.Env.PyObject_SetItem(m, qU, qV, at)
	a = m.M
	if !(jn <= qW) {
		W = at
		X = 0
		Y = 158
		Z = jn
		goto h
	}
	jo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jo {
		goto bD
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jp
	if jp != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bD:
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	qZ = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[94])))
	q0 = m.Env.PyObject_DelItem(m, qY, qZ)
	a = m.M
	if !(0 <= q0) {
		c = 159
		goto a
	}
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	q3 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[101])))
	q4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q5 = m.Env.PyObject_SetItem(m, q2, q3, q4)
	a = m.M
	if 0 <= q5 {
		goto bC
	}
	c = 160
	goto a
fw:
	ra = m.Env.PyObject_GetAttr(m, cc, jr)
	a = m.M
	aW = ra
	goto fx
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	bx = m.Env.PyObject_VectorcallMethod(m, rc, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn6988(m, aV)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jt {
		goto bE
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ju
	if ju != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bE:
	jv = 162
	if bx == 0 {
		c = jv
		goto a
	}
	jw = Fn7157(m, l0, bx, b+28)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jx {
		goto bF
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jy
	if jy != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bF:
	if jw == 1 {
		goto cH
	}
	if jw != 0 {
		c = jv
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jz = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < jz {
		goto bG
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = jA
	if jA != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto ae
cA:
	rj = m.Env.PyObject_GetAttr(m, dj, jM)
	a = m.M
	L = rj
	goto cB
cD:
	ro = m.Env.PyObject_GetItem(m, L, jQ)
	a = m.M
	au = ro
	goto cE
cF:
	jR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jR {
		goto bH
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jS
	if jS != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bH:
	rp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	rq = m.G28
	if rp == rq {
		goto fz
	}
	aY = n
	jX = b + 20
	av = 0
	jY = -2147483648
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	rr = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[111])))
	if aw == 0 {
		j8 = aY
		j9 = au
		ka = av
		goto fB
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jZ {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = jZ + 1
fC:
	T = m.Env.PyObject_Vectorcall(m, aY, jX, jY, aw)
	a = m.M
	if av == 0 {
		goto P
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < j0 {
		goto P
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = j1
	if j1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
P:
	j2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < j2 {
		goto bI
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = j3
	if j3 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bI:
	j4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < j4 {
		goto bJ
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = j5
	if j5 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bJ:
	j6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < j6 {
		goto bK
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = j7
	if j7 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bK:
	if T != 0 {
		goto fD
	}
	dm = 0
	j8 = dm
	j9 = dm
	ka = dm
fB:
	kb = 0
	bF = j8
	bG = j9
	bH = 139
	bI = kb
	bJ = ka
	bK = kb
	goto q
fz:
	dk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jT {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = jT + 1
fE:
	jU = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < jU {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = jU + 1
fF:
	jV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jV {
		goto bL
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jW
	if jW != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bL:
	aY = dk
	jX = b + 16
	av = dl
	jY = 1
	goto fA
fD:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	kc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kc {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = kc + 1
fG:
	kd = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	ce = m.Env.PyObject_VectorcallMethod(m, rt, b+16, int32(-2147483646), int32(0))
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ke {
		goto bM
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kf
	if kf != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bM:
	if ce == 0 {
		c = 140
		goto a
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kg {
		goto bN
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kh
	if kh != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bN:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ki = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	ru = m.G9
	rv = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[101])))
	if ki == ru {
		goto fH
	}
	rw = m.G33
	if ki != rw {
		goto fI
	}
fH:
	rx = Fn7156(m, dn, kj)
	a = m.M
	ax = rx
fJ:
	if ax != 0 {
		goto fK
	}
	c = 141
	goto a
fI:
	ry = m.Env.PyObject_GetItem(m, dn, kj)
	a = m.M
	ax = ry
	goto fJ
fK:
	do = 0
	rz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kk = Fn7170(m, rz, ax)
	a = m.M
	if !(do <= kk) {
		a6 = ax
		a7 = 141
		a8 = do
		goto i
	}
	kl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kl {
		goto bO
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = km
	if km != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bO:
	if kk == 0 {
		goto aa
	}
	rA = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[131])))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	rB = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(rB)+72))
	if ko == 0 {
		goto fL
	}
	rC = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, dp, kn)
	a = m.M
	ay = rC
fM:
	if ay != 0 {
		goto fN
	}
	c = 142
	goto a
fL:
	rD = m.Env.PyObject_GetAttr(m, dp, kn)
	a = m.M
	ay = rD
	goto fM
fN:
	rE = m.G1
	dq = 0
	rF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	rG = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[132])))
	rH = m.Env.PyObject_SetItem(m, rF, rG, ay)
	a = m.M
	if !(dq <= rH) {
		aE = ay
		bC = 142
		bD = dq
		bE = 0
		goto m
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kp {
		goto bP
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kq
	if kq != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bP:
	rI = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[93])))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	rJ = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(rJ)+72))
	if ks == 0 {
		goto fO
	}
	rK = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, dr, kr)
	a = m.M
	N = rK
fP:
	if N != 0 {
		goto fQ
	}
	c = 143
	goto a
fO:
	rL = m.Env.PyObject_GetAttr(m, dr, kr)
	a = m.M
	N = rL
	goto fP
fQ:
	rM = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[115])))
	rN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(rN)+72))
	if ku == 0 {
		goto fR
	}
	rO = m.T0[ku].(func(*base.Module, int32, int32) int32)(m, N, kt)
	a = m.M
	az = rO
fS:
	if az != 0 {
		goto fT
	}
	aE = N
	bC = 143
	bD = dq
	bE = 0
	goto m
fR:
	rP = m.Env.PyObject_GetAttr(m, N, kt)
	a = m.M
	az = rP
	goto fS
fT:
	kv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kv {
		goto bQ
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kw
	if kw != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bQ:
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[133])))
	w = Fn7051(m, az, rR)
	a = m.M
	if w == 0 {
		a4 = az
		a5 = 143
		goto j
	}
	kx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kx {
		goto bR
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ky
	if ky != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bR:
	rS = m.G23
	if w == rS {
		goto bS
	}
	rT = m.G24
	if w == rT {
		goto bS
	}
	rU = m.G5
	if w != rU {
		goto fU
	}
bS:
	rV = m.G23
	kB = base.B2i32(w == rV)
	goto ab
fU:
	kz = 0
	kA = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if kz <= kA {
		kB = kA
		goto ab
	}
	ds = w
	dt = 143
	du = kz
	dv = 0
	goto ad
cz:
	l9 = dt
	ma = du
	mb = dv
	mc = 0
	goto S
r:
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	sa = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[101])))
	sb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	sc = m.Env.PyObject_SetItem(m, r9, sa, sb)
	a = m.M
	if 0 <= sc {
		goto aa
	}
	c = 147
	goto a
cy:
	kE = 146
	r0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kF = m.Env.PyObject_Size(m, r0)
	a = m.M
	if kF == -1 {
		c = kE
		goto a
	}
	o = m.Env.PyLong_FromSsize_t(m, kF)
	a = m.M
	if o == 0 {
		c = kE
		goto a
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r2 = m.G11
	if r1 != r2 {
		goto fV
	}
	kG = *(*int32)(unsafe.Add(a, uint32(o)))
	if kG <= 1073741823 {
		goto fW
	}
	U = o
Q:
	r4 = m.G1
	kK = 0
	r5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r6 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[94])))
	r7 = m.Env.PyObject_SetItem(m, r5, r6, U)
	a = m.M
	if kK <= r7 {
		goto fX
	}
	W = U
	X = 0
	Y = 146
	Z = kK
	goto h
bT:
	if 1073741823 < dw {
		U = cf
		goto Q
	}
	kJ = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kJ
	if kJ != 0 {
		U = cf
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	U = cf
	goto Q
fV:
	kI = m.Env.PyObject_Str(m, o)
	a = m.M
	if kI != 0 {
		goto fY
	}
	a6 = o
	a7 = 146
	a8 = 0
	goto i
fW:
	kH = kG + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = kH
	cf = o
	dw = kH
	goto bT
fY:
	r3 = *(*int32)(unsafe.Add(a, uint32(o)))
	cf = kI
	dw = r3
	goto bT
fX:
	kL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kL {
		goto r
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kM
	if kM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto r
cv:
	sh = m.Env.PyObject_GetAttr(m, cg, kO)
	a = m.M
	a0 = sh
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	si = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	bz = m.Env.PyObject_VectorcallMethod(m, sj, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn6988(m, aZ)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kQ {
		goto bU
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kR
	if kR != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bU:
	kS = 149
	if bz == 0 {
		c = kS
		goto a
	}
	kT = Fn7157(m, l0, bz, b+28)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kU {
		goto bV
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = kV
	if kV != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bV:
	if kT == 1 {
		goto cs
	}
	if kT != 0 {
		c = kS
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	kW = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kW {
		goto bW
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = kX
	if kX != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto X
W:
	sr = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[134])))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ss = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	ld = *(*int32)(unsafe.Add(a, uint32(ss)+72))
	if ld == 0 {
		goto fZ
	}
	st = m.T0[ld].(func(*base.Module, int32, int32) int32)(m, dB, lc)
	a = m.M
	aA = st
f0:
	if aA != 0 {
		goto f1
	}
	c = 120
	goto a
fZ:
	su = m.Env.PyObject_GetAttr(m, dB, lc)
	a = m.M
	aA = su
	goto f0
f1:
	sv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = Fn7171(m, sv, aA)
	a = m.M
	if f == 0 {
		a4 = aA
		a5 = 120
		goto j
	}
	le = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < le {
		goto bX
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lf
	if lf != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bX:
	lg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sw = m.G48
	if lg != sw {
		lh = m.G1
		sx = *(*int32)(unsafe.Add(a, uint32(lg)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = lh + 41991
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = sx
		sy = m.G15
		sz = *(*int32)(unsafe.Add(a, uint32(sy)))
		sA = m.Env.PyErr_Format(m, sz, lh+21363, b)
		a = m.M
		x = 120
		y = 0
		z = f
		goto d
	}
	sB = m.G23
	if f == sB {
		goto bY
	}
	sC = m.G24
	if f == sC {
		goto bY
	}
	sD = m.G5
	if f != sD {
		goto f2
	}
bY:
	sE = m.G23
	lk = base.B2i32(f == sE)
f3:
	ll = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ll {
		goto bZ
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lm
	if lm != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bZ:
	sF = m.G23
	sG = m.G24
	if lk != 0 {
		goto f4
	}
	O = sF
f5:
	ln = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ln {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ln + 1
f6:
	sH = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[106])))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	sI = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(sI)+76))
	if lp == 0 {
		goto f7
	}
	sJ = m.T0[lp].(func(*base.Module, int32, int32, int32) int32)(m, dC, lo, O)
	a = m.M
	lq = sJ
f8:
	lr = 0
	if lr <= lq {
		goto f9
	}
	x = 120
	y = lr
	z = O
	goto d
f2:
	li = 0
	lj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if li <= lj {
		lk = lj
		goto f3
	}
	aB = 120
	aC = f
	aD = li
	goto g
f4:
	O = sG
	goto f5
f7:
	sK = m.Env.PyObject_SetAttr(m, dC, lo, O)
	a = m.M
	lq = sK
	goto f8
f9:
	ls = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ls {
		goto b0
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lt
	if lt != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b0:
	sL = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[104])))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	sM = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(sM)+72))
	if lv == 0 {
		goto ga
	}
	sN = m.T0[lv].(func(*base.Module, int32, int32) int32)(m, dD, lu)
	a = m.M
	p = sN
gb:
	dE = 121
	if p == 0 {
		c = dE
		goto a
	}
	sP = m.G23
	if p == sP {
		goto b1
	}
	sQ = m.G24
	if p == sQ {
		goto b1
	}
	sR = m.G5
	if p != sR {
		goto gc
	}
b1:
	sS = m.G23
	ly = base.B2i32(p == sS)
gd:
	lz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lz {
		goto b2
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lA
	if lA != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b2:
	if ly != 0 {
		goto b3
	}
	sT = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[105])))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	sU = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(sU)+72))
	if lC == 0 {
		goto ge
	}
	sV = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, dF, lB)
	a = m.M
	q = sV
gf:
	if q == 0 {
		c = dE
		goto a
	}
	sX = m.G23
	if q == sX {
		goto b4
	}
	sY = m.G24
	if q == sY {
		goto b4
	}
	sZ = m.G5
	if q != sZ {
		goto gg
	}
b4:
	s0 = m.G23
	lF = base.B2i32(q == s0)
gh:
	lG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lG {
		goto b5
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lH
	if lH != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
b5:
	if lF != 0 {
		goto b3
	}
	s1 = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[106])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	s2 = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(s2)+72))
	if lJ == 0 {
		goto gi
	}
	s3 = m.T0[lJ].(func(*base.Module, int32, int32) int32)(m, dG, lI)
	a = m.M
	r = s3
gj:
	if r == 0 {
		c = dE
		goto a
	}
	s5 = m.G23
	if r == s5 {
		goto b6
	}
	s6 = m.G24
	if r == s6 {
		goto b6
	}
	s7 = m.G5
	if r != s7 {
		goto gk
	}
b6:
	s8 = m.G23
	lM = base.B2i32(r == s8)
gl:
	lN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lN {
		goto b7
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lO
	if lO != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
b7:
	if lM == 0 {
		goto b
	}
b3:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	lP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lP {
		ci = a2
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = lP + 1
	s9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ci = s9
gm:
	ta = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[93])))
	tb = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(tb)+72))
	if lR == 0 {
		goto gn
	}
	tc = m.T0[lR].(func(*base.Module, int32, int32) int32)(m, ci, lQ)
	a = m.M
	a3 = tc
gp:
	if a3 != 0 {
		goto gq
	}
	a4 = a2
	a5 = 122
	goto j
ga:
	sO = m.Env.PyObject_GetAttr(m, dD, lu)
	a = m.M
	p = sO
	goto gb
gc:
	lw = 0
	lx = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if lx < lw {
		dI = p
		dJ = lw
		goto B
	}
	ly = lx
	goto gd
ge:
	sW = m.Env.PyObject_GetAttr(m, dF, lB)
	a = m.M
	q = sW
	goto gf
gg:
	lD = 0
	lE = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if lE < lD {
		dI = q
		dJ = lD
		goto B
	}
	lF = lE
	goto gh
gi:
	s4 = m.Env.PyObject_GetAttr(m, dG, lI)
	a = m.M
	r = s4
	goto gj
gk:
	lK = 0
	lL = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if lL < lK {
		dI = r
		dJ = lK
		goto B
	}
	lM = lL
	goto gl
gn:
	td = m.Env.PyObject_GetAttr(m, ci, lQ)
	a = m.M
	a3 = td
	goto gp
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3
	bB = m.Env.PyObject_VectorcallMethod(m, tf, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn6988(m, a2)
	a = m.M
	lS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lS {
		goto b8
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lT
	if lT != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
b8:
	lU = 122
	if bB == 0 {
		c = lU
		goto a
	}
	lV = Fn7157(m, l0, bB, b+28)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < lW {
		goto b9
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = lX
	if lX != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
b9:
	if lV == 1 {
		goto gr
	}
	if lV != 0 {
		c = lU
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	lY = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < lY {
		goto b
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = lZ
	if lZ == 0 {
		V = dH
		goto f
	}
	goto b
gr:
	Fn7037(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
}
func Fn8687(m *base.Module, l0 int32) int32 {
	a := m.M
	var lR, p, lS, d2, lT, lU, lV, d3, d4, ck, cS, d5, d6, d7, d8, d9 int32
	var ea, cT, lW, lX, lY, lZ, cU, eb, cV, ec, l1, ed, cW, l2, ee, l3 int32
	var ef, eg, eh, ei, ej, ek, el, cX, D, br, em, en, cY, l4, l5, a7 int32
	var cl, aO, l6, l7, eo, ep, l8, eq, er, cZ, bs, l9, ma, c0, cm, c1 int32
	var c2, cn, co, c3, c4, cp, c5, mb, mc, es, et, cq, md, cr, eu, ev int32
	var me, ew, ex, c6, cs, ey, mf, ez, eA, c7, c8, eB, eC, eD, eE, eF int32
	var c9, eG, mg, mh, mi, eH, aJ, mj, eI, a8, mk, eJ, ml, eK, mm, eL int32
	var mn, eM, mo, eN, eO, mp, bt, bu, eP, eQ, eR, eS, eT, mq, eU, mr int32
	var ms, mt, mu, eV, bv, eW, eX, eY, eZ, mv, mw, da, mx, my, mz, e0 int32
	var e1, e2, e3, e4, e5, e6, mA, mB, mC, db, mD, e7, e8, e9, dc, fa int32
	var fb, dd, fc, fd, fe, ff, mE, mF, mG, de, mH, mI, mJ, mK, df, mL int32
	var mM, fg, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0 int32
	var m1, m2, m3, m4, m5, m6, af, m7, m8, m9, fh, a9, fi, fj, na, nb int32
	var nc, fk, fl, fm, ct, nd, ne, ba, fn, nf, ng, nh, fo, fp, fq, dg int32
	var ni, nj, nk, ag, fr, fs, cu, ft, bb, fu, nl, nm, nn, fv, fw, bc int32
	var fx, no, np, nq, fy, fz, fA, fB, dh, nr, ns, nt, ah, fC, fD, cv int32
	var fE, bd, fF, nu, nv, nw, fG, fH, be, fI, nx, ny, nz, fJ, fK, fL int32
	var fM, di, nA, nB, nC, ai, fN, fO, cw, fP, bf, fQ, nD, nE, nF, fR int32
	var fS, bg, fT, nG, nH, nI, fU, fV, fW, fX, fY, nJ, nK, aP, fZ, nL int32
	var f0, bh, f1, nM, nN, nO, f2, f3, f4, f5, cx, nP, nQ, nR, y, cy int32
	var f6, f7, f8, aK, f9, bi, ga, nS, nT, nU, gb, gc, bj, gd, nV, nW int32
	var nX, ge, gf, bk, gg, nY, nZ, n0, gh, gi, bl, gj, n1, n2, n3, gk int32
	var gl, gm, gn, n4, n5, aL, n6, gp, n7, gq, n8, n9, aQ, dj, gr, gs int32
	var t, gt, gu, gv, gw, cz, u, cA, gx, gy, E, cB, gz, gA, gB, oa int32
	var q, gC, gD, ob, oc, gE, gF, od, oe, gG, gH, gI, of, og, gJ, gK int32
	var oh, oi, gL, gM, gN, oj, ok, gO, gP, ol, om, gQ, gR, gS, on, oo int32
	var gT, gU, op, oq, gV, gW, gX, or, os, gY, dk, ot, ou, aR, ov, gZ int32
	var g0, ow, ox, oy, g1, g2, g3, g4, g5, g6, g7, g8, oz, oA, v, g9 int32
	var r, ha, hb, A, hc, hd, he, hf, oB, w, hg, oC, oD, hh, hi, bm int32
	var F, hj, hk, oE, oF, oG, hl, hm, oH, oI, oJ, hn, ho, oK, oL, oM int32
	var hp, bw, oN, oO, oP, oQ, aj, oR, oS, dl, hq, bx, oT, oU, oV, hr int32
	var oW, oX, hs, ht, hu, hv, hw, oY, oZ, aS, o0, hx, hy, o1, o2, o3 int32
	var hz, hA, hB, hC, hD, hE, hF, hG, o4, o5, z, hH, R, hI, hJ, hK int32
	var dm, aM, dn, hL, o6, o7, aq, hM, o8, o9, hN, hO, hP, hQ, pa, pb int32
	var aT, hR, pc, hS, hT, pd, pe, pf, hU, hV, hW, hX, hY, hZ, h0, h1 int32
	var pg, ph, aU, do, h2, pi, pj, bn, bo, h3, h4, h5, h6, x, h7, h8 int32
	var h9, j, dp, ia, ib, bp, k, ic, dq, id, ie, pk, b, ig, pl, pm int32
	var ih, ii, cC, l, B, ij, ik, pn, po, pp, il, im, pq, pr, ps, in int32
	var io, pt, pu, pv, ip, iq, pw, px, py, ir, by, pz, pA, pB, pC, ak int32
	var pD, pE, bz, pF, pG, pH, is, pI, pJ, it, iu, iv, iw, ar, ix, dr int32
	var iy, pK, pL, pM, bA, pN, pO, pP, pQ, as, pR, bB, pS, pT, pU, iz int32
	var pV, pW, iA, iB, iC, S, iD, iE, iF, pX, pY, pZ, ds, iG, p0, p1 int32
	var p2, bC, p3, p4, p5, p6, at, p7, bD, p8, p9, qa, iH, qb, qc, iI int32
	var iJ, iK, iL, G, iM, iN, iO, qd, qe, qf, iP, iQ, qg, qh, qi, dt int32
	var iR, qj, qk, ql, bE, qm, qn, qo, qp, al, qq, qr, du, iS, bF, qs int32
	var qt, qu, iT, qv, qw, iU, iV, iW, T, iX, iY, iZ, qx, qy, qz, i0 int32
	var i1, qA, qB, qC, i2, bG, qD, qE, qF, qG, au, qH, bH, qI, qJ, qK int32
	var i3, qL, qM, i4, i5, i6, i7, av, i8, dv, i9, qN, qO, qP, bI, qQ int32
	var qR, qS, qT, aw, qU, bJ, qV, qW, qX, ja, qY, qZ, jb, jc, jd, ax int32
	var je, dw, jf, q0, q1, q2, bK, q3, q4, q5, q6, ay, q7, bL, q8, q9 int32
	var ra, jg, rb, rc, jh, ji, jj, jk, U, jl, jm, jn, rd, re, rf, dx int32
	var jo, rg, rh, ri, bM, rj, rk, rl, rm, am, rn, ro, dy, jp, bN, rp int32
	var rq, rr, jq, rs, rt, jr, js, jt, az, ju, dz, jv, ru, rv, rw, bO int32
	var rx, ry, rz, rA, aA, rB, bP, rC, rD, rE, jw, rF, rG, jx, jy, jz int32
	var jA, aB, jB, dA, jC, rH, rI, rJ, bQ, rK, rL, rM, rN, aC, rO, bR int32
	var rP, rQ, rR, jD, rS, rT, jE, jF, jG, aD, jH, dB, jI, rU, rV, rW int32
	var bS, rX, rY, rZ, r0, aE, r1, bT, r2, r3, r4, jJ, r5, r6, jK, jL int32
	var jM, jN, V, jO, jP, jQ, r7, r8, r9, dC, jR, sa, sb, sc, bU, sd int32
	var se, sf, sg, aF, sh, bV, si, sj, sk, jS, sl, sm, jT, jU, jV, W int32
	var jW, jX, jY, sn, so, sp, dD, jZ, sq, sr, ss, bW, st, su, sv, sw int32
	var aG, sx, bX, sy, sz, sA, j0, sB, sC, j1, j2, j3, j4, H, j5, j6 int32
	var j7, sD, sE, sF, j8, j9, sG, sH, sI, dE, ka, sJ, sK, sL, bY, sM int32
	var sN, sO, sP, an, sQ, sR, dF, kb, bZ, sS, sT, sU, kc, sV, sW, kd int32
	var ke, kf, I, kg, kh, ki, sX, sY, sZ, kj, kk, s0, s1, s2, dG, kl int32
	var s3, s4, s5, b0, s6, s7, s8, s9, ao, ta, tb, dH, km, b1, tc, td int32
	var te, kn, tf, tg, ko, kp, kq, kr, X, ks, kt, ku, th, ti, tj, dI int32
	var kv, tk, tl, tm, b2, tn, to, tp, tq, aH, tr, b3, ts, tt, tu, kw int32
	var tv, tw, kx, ky, kz, tx, ty, aN, kA, tz, kB, kC, kD, kE, tA, tB int32
	var tC, kF, kG, kH, kI, kJ, kK, kL, kM, dJ, dK, tD, kN, tE, s, cD int32
	var Y, kO, kP, tF, tG, tH, kQ, kR, tI, tJ, tK, kS, kT, tL, tM, tN int32
	var dL, b4, tO, tP, tQ, tR, ap, tS, tT, dM, kU, b5, tU, tV, tW, kV int32
	var tX, tY, kW, kX, kY, kZ, aV, C, k0, k1, tZ, t0, t1, k2, k3, t2 int32
	var t3, t4, k4, k5, t5, t6, t7, dN, k6, t8, t9, ua, b6, ub, uc, ud int32
	var ue, aI, uf, b7, ug, uh, ui, k7, uj, uk, k8, k9, la, lb, lc, ul int32
	var um, ld, un, aW, uo, le, lf, up, uq, ur, lg, lh, li, lj, bq, lk int32
	var ll, us, ut, uu, lm, ln, lo, aX, aY, aZ, dO, lp, lq, lr, ls, dP int32
	var dQ, dR, dS, dT, lt, b8, b9, ca, cb, J, K, dU, a0, a1, a2, a3 int32
	var cE, cF, cG, cH, cI, lu, dV, dW, dX, lv, L, N, O, P, Q, lw int32
	var d, c, e, f, g, h, i, lx, ly, Z, aa, ab, ac, ad, ae, lz int32
	var lA, cc, cd, ce, cf, cg, cJ, cK, cL, cM, cN, lB, lC, ch, ci, cj int32
	var a4, lD, lE, cO, cP, cQ, lF, lG, a5, a6, lH, lI, lJ, uv, uw, ux int32
	var dY, dZ, lK, lL, n, o, uy, lM, uz, uA, d0, lN, cR, uB, lO, lP int32
	var uC, uD, uE, uF, uG, uH, lQ, d1 int32
	var uI int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = l1, ov, oR, o0, pc, pD, pE, pR, p7, qq, qH, qU, q7, rn, rB, rO
	_, _, _, _, _, _, _, _, _, _ = r1, sh, sx, sQ, ta, tr, tz, tS, uf, uo
	lR = m.G0
	p = lR - 256
	m.G0 = p
	lS = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[135])))
	if d2 == 0 {
		goto bf
	}
	if d2 != l0 {
		goto bg
	}
	d1 = 0
M:
	m.G0 = p + 256
	return d1
bf:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d3 + 1
bh:
	d4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[135]))) = l0
	ck = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[136]))) = ck
	cS = 0
	if ck != 0 {
		goto bi
	}
	n = cS
	o = 1
b:
	uy = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[135])))
	if lM == 0 {
		goto bj
	}
	uz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[136])))
	if n^1|base.B2i32(uA == 0) != 0 {
		cR = lM
		goto bk
	}
	d0 = m.G1
	Fn8718(m, d0+13791, o, d0+1043)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[135])))
	if lN == 0 {
		goto f
	}
	cR = lN
bk:
	uB = m.G1
	*(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[135]))) = 0
	lO = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lO {
		goto f
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lP
	if lP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
f:
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[135])))
	if uH != 0 {
		goto bl
	}
	lQ = -1
bm:
	d1 = lQ
	goto M
bg:
	lT = m.G1
	lU = m.G6
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	m.Env.PyErr_SetString(m, lV, lT+97623)
	a = m.M
	d1 = -1
	goto M
bi:
	d5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < d5 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = d5 + 1
bn:
	d6 = m.G1
	d7 = m.Env.PyImport_AddModuleRef(m, d6+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[137]))) = d7
	if d7 == 0 {
		n = cS
		o = 1
		goto b
	}
	d8 = m.G1
	d9 = m.Env.PyImport_AddModuleRef(m, d8+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[138]))) = d9
	if d9 == 0 {
		n = cS
		o = 1
		goto b
	}
	ea = 0
	cT = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[135])))
	lX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[137])))
	lY = m.Env.PyObject_SetAttrString(m, lW, cT+82552, lX)
	a = m.M
	if !(ea <= lY) {
		n = ea
		o = 1
		goto b
	}
	lZ = m.G7
	cU = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if cU&-65536 == 51314688 {
		goto bo
	}
	eb = 16
	*(*int32)(unsafe.Add(a, uint32(p+32))) = int32(uint32(cU) >> 24)
	*(*int32)(unsafe.Add(a, uint32(p+36))) = int32(uint32(cU)>>(uint(eb)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 64424509443
	cV = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cV + 13796
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cV + 45249
	ec = p + 48
	l1 = m.Env.PyOS_snprintf(m, ec, int32(200), cV+66868, p+eb)
	a = m.M
	ed = 1
	cW = 0
	l2 = m.Env.PyErr_WarnEx(m, cW, ec, ed)
	a = m.M
	if l2 < cW {
		n = cW
		o = ed
		goto b
	}
bo:
	ee = 0
	l3 = m.G1
	ef = m.Env.PyTuple_New(m, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[139]))) = ef
	if ef == 0 {
		n = ee
		o = 1
		goto b
	}
	eg = 0
	eh = m.G1
	ei = m.Env.PyBytes_FromStringAndSize(m, eh+102944, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[140]))) = ei
	if ei == 0 {
		n = eg
		o = 1
		goto b
	}
	ej = 0
	ek = m.G1
	el = m.Env.PyUnicode_FromStringAndSize(m, ek+102944, ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[141]))) = el
	if el == 0 {
		n = ej
		o = 1
		goto b
	}
	cX = 0
	D = m.Env.PyBytes_FromStringAndSize(m, cX, int32(2666))
	a = m.M
	if D == cX {
		n = cX
		o = 1
		goto b
	}
	br = D + 16
	em = 0
	en = em
	cY = em
bp:
	l4 = m.G1
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4+486832+cY))))
	a7 = en
	cl = l5 | 65280
	aO = cY + 1
bq:
	if cl&1 == 0 {
		goto br
	}
	l6 = m.G1
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l6+486832+aO))))
	*(*uint8)(unsafe.Add(a, uint32(br+a7))) = uint8(l7)
	eo = 1
	cn = a7 + eo
	co = aO + eo
bs:
	if 2666 <= uint32(cn) {
		goto bt
	}
	if cl&512 == 0 {
		en = cn
		cY = co
		goto bp
	}
	a7 = cn
	cl = int32(uint32(cl) >> 1)
	aO = co
	goto bq
bt:
	if co != 1579 {
		goto bu
	}
	c3 = 0
	c4 = c3
	cp = c3
	c5 = c3
bv:
	mb = m.G1
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(mb+486112+cp))))
	es = mc & 127
	et = 0
	cq = m.Env.PyUnicode_DecodeUTF8(m, br+c4, es, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = cq
	if cq == et {
		cr = cq
		goto N
	}
	if uint32(c5) < 36 {
		cr = cq
		goto N
	}
	m.Env.PyUnicode_InternInPlace(m, p+48)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(p)+48))
	cr = md
N:
	if cr != 0 {
		goto bw
	}
	eu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eu {
		goto O
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ev
	if ev != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	n = 0
	o = 1
	goto b
br:
	ep = aO + 2
	l8 = m.G1
	eq = l8 + 486832 + aO
	er = int32(*(*int8)(unsafe.Add(a, uint32(eq))))
	cZ = er & 255
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(eq+1))))
	if er <= -1 {
		goto bx
	}
	c0 = ep
	cm = bs
	c1 = cZ
P:
	c2 = cm + 3
	if c2 == 0 {
		goto by
	}
	base.MemoryCopy(m, br+a7, br+(a7-(c1+cm))+-3, c2)
by:
	cn = c2 + a7
	co = c0
	goto bs
bx:
	if !(base.I32_extend8_s(bs) < 0) {
		c0 = ep
		cm = bs & 31
		c1 = bs<<2&384 + cZ
		goto P
	}
	l9 = m.G1
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l9+486832+aO+2))))
	c0 = aO + 3
	cm = ma
	c1 = bs<<7&16256 + cZ
	goto P
bu:
	uv = m.G1
	uw = m.G6
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	m.Env.PyErr_SetString(m, ux, uv+66037)
	a = m.M
	dY = 0
	dZ = 1
	lK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lK {
		n = dY
		o = dZ
		goto b
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lL
	if lL != 0 {
		n = dY
		o = dZ
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = dY
	o = dZ
	goto b
bz:
	c6 = ew
	cs = -68
bA:
	ey = m.G1
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(ey+486752+cs+68))))
	ez = mf & 127
	eA = m.Env.PyBytes_FromStringAndSize(m, br+c6, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey+936436+cs+1012))) = eA
	if eA != 0 {
		goto bB
	}
	c7 = 0
	c8 = 1
	eB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eB {
		n = c7
		o = c8
		goto b
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eC
	if eC != 0 {
		n = c7
		o = c8
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = c7
	o = c8
	goto b
bw:
	me = m.G1
	*(*int32)(unsafe.Add(a, uint32(me+936436+cp+308))) = cr
	ew = c4 + es
	ex = c5 + 1
	if ex != 159 {
		c4 = ew
		cp = cp + 4
		c5 = ex
		goto bv
	}
	goto bz
bC:
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eE {
		goto Q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eF
	if eF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	c9 = 308
bD:
	eG = 1
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg+936436+c9)))
	mi = m.Env.PyObject_Hash(m, mh)
	a = m.M
	if mi == -1 {
		goto bE
	}
	eH = c9 + 4
	if eH == 1012 {
		goto bF
	}
	c9 = eH
	goto bD
bB:
	eD = cs + 4
	if eD != 0 {
		c6 = c6 + ez
		cs = eD
		goto bA
	}
	goto bC
bF:
	aJ = 0
	mj = m.G1
	eI = m.Env.PyLong_FromLong(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[142]))) = eI
	if eI == aJ {
		n = aJ
		o = eG
		goto b
	}
	a8 = 1
	mk = m.G1
	eJ = m.Env.PyLong_FromLong(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[143]))) = eJ
	if eJ == 0 {
		n = aJ
		o = a8
		goto b
	}
	ml = m.G1
	eK = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[144]))) = eK
	if eK == 0 {
		n = aJ
		o = a8
		goto b
	}
	mm = m.G1
	eL = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[145]))) = eL
	if eL == 0 {
		n = aJ
		o = a8
		goto b
	}
	mn = m.G1
	eM = m.Env.PyLong_FromLong(m, int32(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[146]))) = eM
	if eM == 0 {
		n = aJ
		o = a8
		goto b
	}
	mo = m.G1
	eN = m.Env.PyLong_FromLong(m, int32(1006))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[147]))) = eN
	if eN == 0 {
		n = aJ
		o = a8
		goto b
	}
	eO = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if eO == 0 {
		goto k
	}
	mp = m.G1
	bt = m.Env.PyUnicode_FromStringAndSize(m, mp+92420, int32(9))
	a = m.M
	if bt == 0 {
		goto k
	}
	bu = m.Env.PyObject_GetItem(m, eO, bt)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eP {
		goto R
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eQ
	if eQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
R:
	if bu == 0 {
		goto k
	}
	eR = m.Env.PyObject_IsTrue(m, bu)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eS {
		goto S
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eT
	if eT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
S:
	if eR == -1 {
		goto k
	}
	mq = m.G1
	*(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[148]))) = eR
bG:
	mt = m.Env.PyErr_Occurred(m)
	a = m.M
	if mt != 0 {
		goto c
	}
	mu = m.G8
	*(*int32)(unsafe.Add(a, uint32(p))) = mu
	eV = 1
	bv = m.Env.PyTuple_Pack(m, eV, p)
	a = m.M
	if bv == 0 {
		goto bH
	}
	eW = m.G1
	eX = Fn8688(m, 0, eW+805952, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[149]))) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eY {
		da = eX
		goto bI
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = eZ
	if eZ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bJ:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[149])))
	da = mw
bI:
	if da != 0 {
		e0 = da
		goto T
	}
bH:
	mx = m.Env.PyErr_Occurred(m)
	a = m.M
	if mx == 0 {
		goto bK
	}
	n = 1
	o = eV
	goto b
bE:
	n = 0
	o = eG
	goto b
k:
	eU = 1
	mr = m.G1
	*(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[148]))) = eU
	ms = m.Env.PyErr_Occurred(m)
	a = m.M
	if ms == 0 {
		goto bG
	}
	n = 1
	o = eU
	goto b
c:
	lJ = 1
	n = lJ
	o = lJ
	goto b
T:
	e1 = m.G1
	e2 = 0
	e3 = Fn8688(m, e0, e1+806040, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[150]))) = e3
	if e3 == e2 {
		goto bL
	}
	e4 = m.G1
	e5 = 0
	e6 = Fn8688(m, e5, e4+806060, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[151]))) = e6
	if e6 != 0 {
		goto bM
	}
bL:
	mA = m.Env.PyErr_Occurred(m)
	a = m.M
	if mA != 0 {
		goto c
	}
bM:
	mB = m.Env.PyErr_Occurred(m)
	a = m.M
	if mB != 0 {
		goto c
	}
	mC = m.Env.PyErr_Occurred(m)
	a = m.M
	if mC != 0 {
		goto c
	}
	db = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[149])))
	e7 = 0
	e8 = Fn8688(m, mD, db+806624, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[152]))) = e8
	if e8 == e7 {
		goto m
	}
	e9 = m.G1
	dc = 0
	fa = Fn8688(m, dc, e9+806644, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[153]))) = fa
	if fa == dc {
		goto m
	}
	fb = m.G1
	dd = 0
	fc = Fn8688(m, dd, fb+806664, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[154]))) = fc
	if fc == dd {
		goto m
	}
	fd = m.G1
	fe = 0
	ff = Fn8688(m, fe, fd+806684, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[155]))) = ff
	if ff != 0 {
		goto bN
	}
m:
	mE = m.Env.PyErr_Occurred(m)
	a = m.M
	if mE != 0 {
		goto c
	}
bN:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[156])))
	if mG == 0 {
		goto bO
	}
	de = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[135])))
	mI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[157])))
	mJ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[158])))
	mK = m.Env.PyObject_SetAttr(m, mH, mI, mJ)
	a = m.M
	if mK < 0 {
		goto c
	}
bO:
	df = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if df == 0 {
		goto c
	}
	mL = m.G1
	mM = m.Env.PyDict_GetItemString(m, df, mL+13796)
	a = m.M
	if mM != 0 {
		goto bP
	}
	fg = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[135])))
	mO = m.Env.PyDict_SetItemString(m, df, fg+13796, mN)
	a = m.M
	if mO < 0 {
		goto c
	}
bP:
	mP = Fn8689(m)
	a = m.M
	if mP < 0 {
		goto c
	}
	mQ = Fn8690(m)
	a = m.M
	if mQ < 0 {
		goto c
	}
	mR = Fn8691(m)
	a = m.M
	if mR < 0 {
		goto c
	}
	mS = Fn8692(m)
	a = m.M
	if mS < 0 {
		goto c
	}
	mT = Fn8693(m)
	a = m.M
	if mT < 0 {
		goto c
	}
	mU = Fn8694(m)
	a = m.M
	if mU < 0 {
		goto c
	}
	mV = Fn8695(m)
	a = m.M
	if mV < 0 {
		goto c
	}
	mW = Fn8696(m)
	a = m.M
	if mW < 0 {
		goto c
	}
	mX = Fn8697(m)
	a = m.M
	if mX < 0 {
		goto c
	}
	mY = Fn8698(m)
	a = m.M
	if mY < 0 {
		goto c
	}
	mZ = Fn8699(m)
	a = m.M
	if mZ < 0 {
		goto c
	}
	m0 = Fn8700(m)
	a = m.M
	if m0 < 0 {
		goto c
	}
	m1 = Fn8701(m)
	a = m.M
	if m1 < 0 {
		goto c
	}
	m2 = Fn8702(m)
	a = m.M
	if m2 < 0 {
		goto c
	}
	m3 = Fn8703(m)
	a = m.M
	if m3 < 0 {
		goto c
	}
	m4 = Fn8704(m)
	a = m.M
	if m4 < 0 {
		goto c
	}
	m5 = Fn8705(m)
	a = m.M
	if m5 < 0 {
		goto c
	}
	m6 = Fn8706(m)
	a = m.M
	if m6 < 0 {
		goto c
	}
	af = 1
	m7 = Fn8707(m)
	a = m.M
	if 0 <= m7 {
		goto bQ
	}
	n = af
	o = 1
	goto b
bK:
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[149])))
	e0 = mz
	goto T
bQ:
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[159])))
	fh = 0
	a9 = Fn8708(m, m9, fh, fh)
	a = m.M
	if a9 == 0 {
		n = af
		o = 3
		goto b
	}
	fi = 0
	fj = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[136])))
	nb = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[159])))
	nc = m.Env.PyDict_SetItem(m, na, nb, a9)
	a = m.M
	if fi <= nc {
		goto bR
	}
	fk = 0
	L = 3
	N = a9
	O = fi
	P = fk
	Q = fk
e:
	lw = 0
	d = L
	c = N
	e = lw
	f = lw
	g = O
	h = P
	i = Q
a:
	lx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lx {
		goto U
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ly
	if ly != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if e == 0 {
		cc = d
		cd = f
		ce = g
		cf = h
		cg = i
		goto n
	}
	Z = d
	aa = e
	ab = f
	ac = g
	ad = h
	ae = i
g:
	lz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lz {
		cc = Z
		cd = ab
		ce = ac
		cf = ad
		cg = ae
		goto n
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lA
	if lA != 0 {
		cc = Z
		cd = ab
		ce = ac
		cf = ad
		cg = ae
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	cc = Z
	cd = ab
	ce = ac
	cf = ad
	cg = ae
n:
	if cd == 0 {
		ch = cc
		ci = ce
		cj = cf
		a4 = cg
		goto o
	}
	cJ = cc
	cK = cd
	cL = ce
	cM = cf
	cN = cg
bS:
	lB = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lB {
		ch = cJ
		ci = cL
		cj = cM
		a4 = cN
		goto o
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lC
	if lC != 0 {
		ch = cJ
		ci = cL
		cj = cM
		a4 = cN
		goto o
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	ch = cJ
	ci = cL
	cj = cM
	a4 = cN
o:
	if a4 == 0 {
		goto p
	}
	lD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lD {
		goto p
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lE
	if lE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
p:
	if cj == 0 {
		a5 = ch
		a6 = ci
		goto q
	}
	cO = ch
	cP = ci
	cQ = cj
bT:
	lF = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lF {
		a5 = cO
		a6 = cP
		goto q
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lG
	if lG != 0 {
		a5 = cO
		a6 = cP
		goto q
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	a5 = cO
	a6 = cP
q:
	if a6 == 0 {
		n = af
		o = a5
		goto b
	}
	lH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lH {
		n = af
		o = a5
		goto b
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lI
	if lI != 0 {
		n = af
		o = a5
		goto b
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	n = af
	o = a5
	goto b
bR:
	fl = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fl {
		goto V
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fm
	if fm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
V:
	ct = 0
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[160])))
	ba = Fn8708(m, ne, ct, ct)
	a = m.M
	if ba == 0 {
		n = af
		o = 4
		goto b
	}
	fn = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[136])))
	ng = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[160])))
	nh = m.Env.PyDict_SetItem(m, nf, ng, ba)
	a = m.M
	if !(0 <= nh) {
		fo = 0
		L = 4
		N = ba
		O = ct
		P = fo
		Q = fo
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fp {
		goto W
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fq
	if fq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
W:
	dg = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = nj
	nk = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[163])))
	ag = Fn8708(m, nk, p+48, 2)
	a = m.M
	if ag == 0 {
		n = af
		o = 5
		goto b
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[162])))
	cu = 5
	ft = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[161])))
	bb = Fn8709(m, ag, ft)
	a = m.M
	if bb == 0 {
		dV = cu
		dW = ag
		dX = ct
		goto r
	}
	fu = 0
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[136])))
	nn = m.Env.PyDict_SetItem(m, nm, ft, bb)
	a = m.M
	if nn < fu {
		a0 = cu
		a1 = ag
		a2 = bb
		a3 = fu
		goto h
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fv {
		goto X
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fw
	if fw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
X:
	bc = Fn8709(m, ag, fs)
	a = m.M
	if bc == 0 {
		J = cu
		K = ag
		goto d
	}
	fx = 0
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[136])))
	nq = m.Env.PyDict_SetItem(m, np, fs, bc)
	a = m.M
	if nq < fx {
		b8 = cu
		b9 = ag
		ca = bc
		cb = fx
		goto j
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fy {
		goto Y
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fz
	if fz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
Y:
	fA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fA {
		goto Z
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fB
	if fB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Z:
	dh = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[166])))
	ah = Fn8708(m, nt, p+48, 2)
	a = m.M
	if ah != 0 {
		goto bU
	}
	n = af
	o = 6
	goto b
r:
	lv = 0
	L = dV
	N = dW
	O = dX
	P = lv
	Q = lv
	goto e
l:
	lu = 0
	d = cE
	c = cF
	e = cG
	f = lu
	g = cH
	h = cI
	i = lu
	goto a
h:
	cE = a0
	cF = a1
	cG = a2
	cH = a3
	cI = 0
	goto l
d:
	dU = 0
	L = J
	N = K
	O = dU
	P = dU
	Q = dU
	goto e
j:
	cE = b8
	cF = b9
	cG = ca
	cH = 0
	cI = cb
	goto l
bU:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[165])))
	cv = 6
	fE = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[164])))
	bd = Fn8709(m, ah, fE)
	a = m.M
	if bd == 0 {
		J = cv
		K = ah
		goto d
	}
	fF = 0
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[136])))
	nw = m.Env.PyDict_SetItem(m, nv, fE, bd)
	a = m.M
	if nw < fF {
		a0 = cv
		a1 = ah
		a2 = bd
		a3 = fF
		goto h
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fG {
		goto aa
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fH
	if fH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aa:
	be = Fn8709(m, ah, fD)
	a = m.M
	if be == 0 {
		J = cv
		K = ah
		goto d
	}
	fI = 0
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[136])))
	nz = m.Env.PyDict_SetItem(m, ny, fD, be)
	a = m.M
	if nz < fI {
		b8 = cv
		b9 = ah
		ca = be
		cb = fI
		goto j
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fJ {
		goto ab
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fK
	if fK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ab:
	fL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fL {
		goto ac
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fM
	if fM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ac:
	di = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[169])))
	ai = Fn8708(m, nC, p+48, 2)
	a = m.M
	if ai == 0 {
		n = af
		o = 8
		goto b
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[168])))
	cw = 8
	fP = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[167])))
	bf = Fn8709(m, ai, fP)
	a = m.M
	if bf == 0 {
		J = cw
		K = ai
		goto d
	}
	fQ = 0
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[136])))
	nF = m.Env.PyDict_SetItem(m, nE, fP, bf)
	a = m.M
	if nF < fQ {
		a0 = cw
		a1 = ai
		a2 = bf
		a3 = fQ
		goto h
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fR {
		goto ad
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fS
	if fS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ad:
	bg = Fn8709(m, ai, fO)
	a = m.M
	if bg == 0 {
		J = cw
		K = ai
		goto d
	}
	fT = 0
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[136])))
	nI = m.Env.PyDict_SetItem(m, nH, fO, bg)
	a = m.M
	if nI < fT {
		b8 = cw
		b9 = ai
		ca = bg
		cb = fT
		goto j
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fU {
		goto ae
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fV
	if fV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ae:
	fW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fW {
		goto af
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fX
	if fX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
af:
	fY = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[171])))
	aP = Fn8708(m, nK, p+48, 1)
	a = m.M
	if aP == 0 {
		n = 1
		o = 9
		goto b
	}
	fZ = 9
	nL = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[170])))
	bh = Fn8709(m, aP, f0)
	a = m.M
	if bh == 0 {
		J = fZ
		K = aP
		goto d
	}
	f1 = 0
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[136])))
	nO = m.Env.PyDict_SetItem(m, nN, f0, bh)
	a = m.M
	if nO < f1 {
		b8 = fZ
		b9 = aP
		ca = bh
		cb = f1
		goto j
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f2 {
		goto ag
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f3
	if f3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ag:
	f4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f4 {
		goto ah
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f5
	if f5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ah:
	cx = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = nQ
	uI = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = uI
	nR = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[175])))
	y = Fn8708(m, nR, p+48, 4)
	a = m.M
	if y == 0 {
		n = 1
		o = 10
		goto b
	}
	cy = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[176])))
	f7 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[174])))
	f8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[173])))
	aK = 10
	f9 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[172])))
	bi = Fn8709(m, y, f9)
	a = m.M
	if bi == 0 {
		J = aK
		K = y
		goto d
	}
	ga = 0
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[136])))
	nU = m.Env.PyDict_SetItem(m, nT, f9, bi)
	a = m.M
	if nU < ga {
		a0 = aK
		a1 = y
		a2 = bi
		a3 = ga
		goto h
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gb {
		goto ai
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gc
	if gc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ai:
	bj = Fn8709(m, y, f8)
	a = m.M
	if bj == 0 {
		J = aK
		K = y
		goto d
	}
	gd = 0
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[136])))
	nX = m.Env.PyDict_SetItem(m, nW, f8, bj)
	a = m.M
	if nX < gd {
		a0 = aK
		a1 = y
		a2 = bj
		a3 = gd
		goto h
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ge {
		goto aj
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gf
	if gf != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aj:
	bk = Fn8709(m, y, f7)
	a = m.M
	if bk == 0 {
		J = aK
		K = y
		goto d
	}
	gg = 0
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[136])))
	n0 = m.Env.PyDict_SetItem(m, nZ, f7, bk)
	a = m.M
	if n0 < gg {
		a0 = aK
		a1 = y
		a2 = bk
		a3 = gg
		goto h
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gh {
		goto ak
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gi
	if gi != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ak:
	bl = Fn8709(m, y, f6)
	a = m.M
	if bl == 0 {
		J = aK
		K = y
		goto d
	}
	gj = 0
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[136])))
	n3 = m.Env.PyDict_SetItem(m, n2, f6, bl)
	a = m.M
	if n3 < gj {
		b8 = aK
		b9 = y
		ca = bl
		cb = gj
		goto j
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gk {
		goto al
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gl
	if gl != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
al:
	gm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gm {
		goto am
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gn
	if gn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[159])))
	aL = Fn8710(m, n5)
	a = m.M
	if aL == 0 {
		n = 1
		o = 13
		goto b
	}
	n6 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[177])))
	n7 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if gq == 0 {
		goto bV
	}
	n8 = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, aL, gp)
	a = m.M
	aQ = n8
bW:
	if aQ != 0 {
		goto bX
	}
	dj = 0
	L = 13
	N = aL
	O = dj
	P = dj
	Q = dj
	goto e
bV:
	n9 = m.Env.PyObject_GetAttr(m, aL, gp)
	a = m.M
	aQ = n9
	goto bW
bX:
	gr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gr {
		goto an
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gs
	if gs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aQ
	t = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if t != 0 {
		goto bY
	}
	gt = 0
	dQ = 13
	dR = aQ
	dS = gt
	dT = gt
ao:
	lt = 0
	Z = dQ
	aa = dR
	ab = dS
	ac = lt
	ad = lt
	ae = dT
	goto g
bY:
	gu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gu {
		goto ap
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gv
	if gv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ap:
	gw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gw {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gw + 1
bZ:
	cz = 13
	u = Fn8711(m, t)
	a = m.M
	if u == 0 {
		cA = 0
		d = cz
		c = t
		e = t
		f = cA
		g = cA
		h = cA
		i = cA
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gx {
		goto aq
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gy
	if gy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	E = Fn8712(m, u)
	a = m.M
	if E == 0 {
		cB = 0
		d = cz
		c = t
		e = cB
		f = u
		g = cB
		h = cB
		i = cB
		goto a
	}
	gz = 0
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[178])))
	oa = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[179])))
	q = Fn8713(m, E, u, gB, gB, oa, gz)
	a = m.M
	if q == 0 {
		gC = 0
		d = cz
		c = t
		e = E
		f = u
		g = gz
		h = gC
		i = gC
		goto a
	}
	if u == t {
		goto b0
	}
	gD = 0
	ob = m.G1
	oc = m.Env.PyDict_SetItemString(m, q, ob+83084, t)
	a = m.M
	if !(gD <= oc) {
		d = cz
		c = t
		e = E
		f = u
		g = 0
		h = gD
		i = q
		goto a
	}
b0:
	gE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gE {
		goto ar
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gF
	if gF != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ar:
	od = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oe = m.G9
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[142])))
	gI = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[180])))
	if od != oe {
		goto b1
	}
	of = m.Env.PyDict_SetItem(m, q, gI, gH)
	a = m.M
	gJ = of
b2:
	gK = 0
	if gK <= gJ {
		goto b3
	}
	Z = 14
	aa = E
	ab = u
	ac = 0
	ad = gK
	ae = q
	goto g
b1:
	og = m.Env.PyObject_SetItem(m, q, gI, gH)
	a = m.M
	gJ = og
	goto b2
b3:
	oh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oi = m.G9
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[143])))
	gN = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[181])))
	if oh != oi {
		goto b4
	}
	oj = m.Env.PyDict_SetItem(m, q, gN, gM)
	a = m.M
	gO = oj
b5:
	gP = 0
	if gP <= gO {
		goto b6
	}
	Z = 15
	aa = E
	ab = u
	ac = 0
	ad = gP
	ae = q
	goto g
b4:
	ok = m.Env.PyObject_SetItem(m, q, gN, gM)
	a = m.M
	gO = ok
	goto b5
b6:
	ol = *(*int32)(unsafe.Add(a, uint32(q)+4))
	om = m.G9
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[144])))
	gS = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[182])))
	if ol != om {
		goto b7
	}
	on = m.Env.PyDict_SetItem(m, q, gS, gR)
	a = m.M
	gT = on
b8:
	gU = 0
	if gU <= gT {
		goto b9
	}
	Z = 16
	aa = E
	ab = u
	ac = 0
	ad = gU
	ae = q
	goto g
b7:
	oo = m.Env.PyObject_SetItem(m, q, gS, gR)
	a = m.M
	gT = oo
	goto b8
b9:
	op = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oq = m.G9
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[145])))
	gX = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[183])))
	if op != oq {
		goto ca
	}
	or = m.Env.PyDict_SetItem(m, q, gX, gW)
	a = m.M
	gY = or
cb:
	dk = 0
	if dk <= gY {
		goto cc
	}
	Z = 17
	aa = E
	ab = u
	ac = 0
	ad = dk
	ae = q
	goto g
ca:
	os = m.Env.PyObject_SetItem(m, q, gX, gW)
	a = m.M
	gY = os
	goto cb
cc:
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[178])))
	aR = Fn8714(m, E, ou, u, q)
	a = m.M
	if aR == 0 {
		Z = 13
		aa = E
		ab = u
		ac = 0
		ad = dk
		ae = q
		goto g
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	gZ = 0
	g0 = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[136])))
	ox = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[178])))
	oy = m.Env.PyDict_SetItem(m, ow, ox, aR)
	a = m.M
	if !(gZ <= oy) {
		d = 13
		c = aR
		e = E
		f = u
		g = gZ
		h = 0
		i = q
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g1 {
		goto as
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g2
	if g2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
as:
	g3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g3 {
		goto at
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g4
	if g4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	g5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g5 {
		goto au
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g6
	if g6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
au:
	g7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g7 {
		goto av
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g8
	if g8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
av:
	oz = m.G17
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = oA
	v = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if v == 0 {
		n = 1
		o = 20
		goto b
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g9 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = g9 + 1
cd:
	r = Fn8711(m, v)
	a = m.M
	if r == 0 {
		dQ = 20
		dR = v
		dS = v
		dT = 0
		goto ao
	}
	ha = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ha {
		goto aw
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hb
	if hb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	A = Fn8712(m, r)
	a = m.M
	if A == 0 {
		hc = 0
		cJ = 20
		cK = v
		cL = hc
		cM = hc
		cN = r
		goto bS
	}
	hd = 0
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[184])))
	oB = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[179])))
	w = Fn8713(m, A, r, hf, hf, oB, hd)
	a = m.M
	if w == 0 {
		Z = 20
		aa = A
		ab = v
		ac = 0
		ad = hd
		ae = r
		goto g
	}
	if r == v {
		goto ce
	}
	hg = 0
	oC = m.G1
	oD = m.Env.PyDict_SetItemString(m, w, oC+83084, v)
	a = m.M
	if !(hg <= oD) {
		d = 20
		c = w
		e = A
		f = v
		g = hg
		h = 0
		i = r
		goto a
	}
ce:
	hh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hh {
		goto ax
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hi
	if hi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	bm = 21
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		ls = bm
		goto ay
	}
	hj = 0
	hk = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[185])))
	oF = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[186])))
	oG = m.Env.PyDict_SetItem(m, F, oE, oF)
	a = m.M
	if hj <= oG {
		goto cf
	}
	d = bm
	c = w
	e = A
	f = F
	g = hj
	h = 0
	i = r
	goto a
ay:
	dP = 0
	d = ls
	c = w
	e = A
	f = dP
	g = dP
	h = dP
	i = r
	goto a
cf:
	hl = 0
	hm = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[187])))
	oI = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[188])))
	oJ = m.Env.PyDict_SetItem(m, F, oH, oI)
	a = m.M
	if !(hl <= oJ) {
		d = bm
		c = w
		e = A
		f = F
		g = hl
		h = 0
		i = r
		goto a
	}
	hn = 0
	ho = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[189])))
	oL = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[190])))
	oM = m.Env.PyDict_SetItem(m, F, oK, oL)
	a = m.M
	if !(hn <= oM) {
		d = bm
		c = w
		e = A
		f = F
		g = hn
		h = 0
		i = r
		goto a
	}
	hp = 0
	bw = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[191])))
	oO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[179])))
	oP = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[136])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[192])))
	aj = Fn8715(m, bw+805648, hp, oN, oO, oP, oQ)
	a = m.M
	if aj == 0 {
		d = bm
		c = w
		e = A
		f = F
		g = hp
		h = 0
		i = r
		goto a
	}
	oR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	oS = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = dl
	hq = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hq {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hq + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = F
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bx {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bx + 1
	if bx == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	oT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	oU = m.G9
	oV = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[194])))
	if oT != oU {
		goto ch
	}
	oW = m.Env.PyDict_SetItem(m, w, hr, aj)
	a = m.M
	hs = oW
ci:
	ht = 0
	if ht <= hs {
		goto cj
	}
	d = bm
	c = w
	e = A
	f = ht
	g = 0
	h = aj
	i = r
	goto a
ch:
	oX = m.Env.PyObject_SetItem(m, w, hr, aj)
	a = m.M
	hs = oX
	goto ci
cj:
	hu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hu {
		goto az
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hv
	if hv != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
az:
	hw = 20
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[184])))
	aS = Fn8714(m, A, oZ, r, w)
	a = m.M
	if aS == 0 {
		ls = hw
		goto ay
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	hx = 0
	hy = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[136])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[184])))
	o3 = m.Env.PyDict_SetItem(m, o1, o2, aS)
	a = m.M
	if !(hx <= o3) {
		d = hw
		c = w
		e = A
		f = hx
		g = 0
		h = aS
		i = r
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hz {
		goto aA
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hA
	if hA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aA:
	hB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hB {
		goto aB
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hC
	if hC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	hD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hD {
		goto aC
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hE
	if hE != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aC:
	hF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hF {
		goto aD
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hG
	if hG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	o4 = m.G6
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = o5
	z = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if z == 0 {
		n = 1
		o = 26
		goto b
	}
	hH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hH {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hH + 1
ck:
	R = Fn8711(m, z)
	a = m.M
	if R == 0 {
		dQ = 26
		dR = z
		dS = 0
		dT = z
		goto ao
	}
	hI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hI {
		goto aE
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hJ
	if hJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aE:
	hK = 0
	dm = 26
	aM = Fn8712(m, R)
	a = m.M
	if aM == 0 {
		L = dm
		N = R
		O = hK
		P = 0
		Q = z
		goto e
	}
	dn = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[195])))
	o6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[179])))
	o7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[196])))
	aq = Fn8713(m, aM, R, hL, hL, o6, o7)
	a = m.M
	if aq != 0 {
		goto cl
	}
	hN = hK
	hO = 0
cm:
	lp = hN
	lq = hO
	lr = z
cn:
	d = dm
	c = R
	e = aM
	f = 0
	g = lp
	h = lq
	i = lr
	goto a
aF:
	hP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hP {
		goto aG
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hQ
	if hQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aG:
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[195])))
	aT = Fn8714(m, aM, pb, R, aq)
	a = m.M
	if aT != 0 {
		goto co
	}
	hR = 0
	lp = hR
	lq = aq
	lr = hR
	goto cn
cl:
	if R == z {
		goto aF
	}
	hM = 0
	o8 = m.G1
	o9 = m.Env.PyDict_SetItemString(m, aq, o8+83084, z)
	a = m.M
	if hM <= o9 {
		goto aF
	}
	hN = hM
	hO = aq
	goto cm
co:
	pc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	hS = 0
	hT = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[136])))
	pe = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[195])))
	pf = m.Env.PyDict_SetItem(m, pd, pe, aT)
	a = m.M
	if !(hS <= pf) {
		d = dm
		c = R
		e = aM
		f = hS
		g = 0
		h = aq
		i = aT
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hU {
		goto aH
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hV
	if hV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aH:
	hW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hW {
		goto aI
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hX
	if hX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aI:
	hY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hY {
		goto aJ
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hZ
	if hZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aJ:
	h0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h0 {
		goto aK
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h1
	if h1 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aK:
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[167])))
	aU = Fn8710(m, ph)
	a = m.M
	if aU == 0 {
		n = 1
		o = 32
		goto b
	}
	do = 0
	h2 = 32
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[168])))
	bn = Fn8710(m, pj)
	a = m.M
	if bn == do {
		dV = h2
		dW = aU
		dX = do
		goto r
	}
	bo = Fn8716(m, aU, bn)
	a = m.M
	if bo == 0 {
		a0 = h2
		a1 = aU
		a2 = bn
		a3 = do
		goto h
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < h3 {
		goto aL
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = h4
	if h4 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aL:
	h5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h5 {
		goto aM
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = h6
	if h6 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = bo
	x = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if x == 0 {
		cO = 32
		cP = 0
		cQ = bo
		goto bT
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < h7 {
		goto aN
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = h8
	if h8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aN:
	h9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < h9 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = h9 + 1
cp:
	j = Fn8711(m, x)
	a = m.M
	if j == 0 {
		dp = 0
		Z = 32
		aa = x
		ab = dp
		ac = dp
		ad = x
		ae = dp
		goto g
	}
	ia = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ia {
		goto aO
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ib
	if ib != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	bp = 32
	k = Fn8712(m, j)
	a = m.M
	if k == 0 {
		ic = 0
		cE = bp
		cF = j
		cG = x
		cH = ic
		cI = ic
		goto l
	}
	dq = 0
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[197])))
	pk = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[179])))
	b = Fn8713(m, k, j, ie, ie, pk, dq)
	a = m.M
	if b == dq {
		cE = bp
		cF = j
		cG = x
		cH = dq
		cI = k
		goto l
	}
	if j == x {
		goto cq
	}
	ig = 0
	pl = m.G1
	pm = m.Env.PyDict_SetItemString(m, b, pl+83084, x)
	a = m.M
	if !(ig <= pm) {
		d = bp
		c = j
		e = x
		f = 0
		g = ig
		h = k
		i = b
		goto a
	}
cq:
	ih = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ih {
		goto aP
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ii
	if ii != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aP:
	cC = 0
	l = m.Env.PyList_New(m, cC)
	a = m.M
	if l == cC {
		L = bp
		N = j
		O = cC
		P = k
		Q = b
		goto e
	}
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		d = 33
		c = j
		e = l
		f = 0
		g = cC
		h = k
		i = b
		goto a
	}
	ij = 0
	ik = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[198])))
	po = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[174])))
	pp = m.Env.PyDict_SetItem(m, B, pn, po)
	a = m.M
	if !(ij <= pp) {
		d = 33
		c = j
		e = l
		f = B
		g = ij
		h = k
		i = b
		goto a
	}
	il = 0
	im = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[199])))
	pr = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[173])))
	ps = m.Env.PyDict_SetItem(m, B, pq, pr)
	a = m.M
	if !(il <= ps) {
		d = 33
		c = j
		e = l
		f = B
		g = il
		h = k
		i = b
		goto a
	}
	in = 0
	io = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[200])))
	pu = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[176])))
	pv = m.Env.PyDict_SetItem(m, B, pt, pu)
	a = m.M
	if !(in <= pv) {
		d = 33
		c = j
		e = l
		f = B
		g = in
		h = k
		i = b
		goto a
	}
	ip = 0
	iq = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[189])))
	px = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[190])))
	py = m.Env.PyDict_SetItem(m, B, pw, px)
	a = m.M
	if !(ip <= py) {
		d = 33
		c = j
		e = l
		f = B
		g = ip
		h = k
		i = b
		goto a
	}
	ir = 0
	by = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[201])))
	pA = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[179])))
	pB = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[136])))
	pC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[202])))
	ak = Fn8715(m, by+805664, ir, pz, pA, pB, pC)
	a = m.M
	if ak == 0 {
		d = 33
		c = j
		e = l
		f = B
		g = ir
		h = k
		i = b
		goto a
	}
	pD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	pE = m.Env.PyList_Append(m, l, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = B
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bz + 1
	if bz == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bz
	if bz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	pF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pG = m.G9
	pH = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[194])))
	if pF != pG {
		goto cr
	}
	pI = m.Env.PyDict_SetItem(m, b, is, ak)
	a = m.M
	it = pI
cs:
	iu = 0
	if iu <= it {
		goto ct
	}
	d = 33
	c = j
	e = l
	f = iu
	g = ak
	h = k
	i = b
	goto a
cr:
	pJ = m.Env.PyObject_SetItem(m, b, is, ak)
	a = m.M
	it = pJ
	goto cs
ct:
	iv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iv {
		goto aQ
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iw
	if iw != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aQ:
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		ix = 0
		d = 41
		c = j
		e = l
		f = ix
		g = ix
		h = k
		i = b
		goto a
	}
	dr = 0
	iy = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[189])))
	pL = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[172])))
	pM = m.Env.PyDict_SetItem(m, ar, pK, pL)
	a = m.M
	if !(dr <= pM) {
		d = 41
		c = j
		e = l
		f = dr
		g = ar
		h = k
		i = b
		goto a
	}
	bA = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[203])))
	pO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[179])))
	pP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[136])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[204])))
	as = Fn8715(m, bA+805680, 8, pN, pO, pP, pQ)
	a = m.M
	if as == 0 {
		d = 41
		c = j
		e = l
		f = dr
		g = ar
		h = k
		i = b
		goto a
	}
	pR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = ar
	bB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bB {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bB + 1
	if bB == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bB
	if bB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	pS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pT = m.G9
	pU = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[199])))
	if pS != pT {
		goto cu
	}
	pV = m.Env.PyDict_SetItem(m, b, iz, as)
	a = m.M
	iA = pV
cv:
	if 0 <= iA {
		goto cw
	}
	d = 41
	c = j
	e = l
	f = as
	g = 0
	h = k
	i = b
	goto a
cu:
	pW = m.Env.PyObject_SetItem(m, b, iz, as)
	a = m.M
	iA = pW
	goto cv
cw:
	iB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iB {
		goto aR
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iC
	if iC != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aR:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		iD = 0
		d = 65
		c = j
		e = l
		f = iD
		g = iD
		h = k
		i = b
		goto a
	}
	iE = 0
	iF = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[205])))
	pY = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[172])))
	pZ = m.Env.PyDict_SetItem(m, S, pX, pY)
	a = m.M
	if !(iE <= pZ) {
		d = 65
		c = j
		e = l
		f = S
		g = iE
		h = k
		i = b
		goto a
	}
	ds = 0
	iG = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[189])))
	p1 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[190])))
	p2 = m.Env.PyDict_SetItem(m, S, p0, p1)
	a = m.M
	if !(ds <= p2) {
		d = 65
		c = j
		e = l
		f = S
		g = ds
		h = k
		i = b
		goto a
	}
	bC = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[206])))
	p4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[179])))
	p5 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[136])))
	p6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[207])))
	at = Fn8715(m, bC+805696, 8, p3, p4, p5, p6)
	a = m.M
	if at == 0 {
		d = 65
		c = j
		e = l
		f = S
		g = ds
		h = k
		i = b
		goto a
	}
	p7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = S
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bD + 1
	if bD == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bD
	if bD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p9 = m.G9
	qa = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[200])))
	if p8 != p9 {
		goto cx
	}
	qb = m.Env.PyDict_SetItem(m, b, iH, at)
	a = m.M
	iI = qb
cy:
	iJ = 0
	if iJ <= iI {
		goto cz
	}
	d = 65
	c = j
	e = l
	f = iJ
	g = at
	h = k
	i = b
	goto a
cx:
	qc = m.Env.PyObject_SetItem(m, b, iH, at)
	a = m.M
	iI = qc
	goto cy
cz:
	iK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iK {
		goto aS
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iL
	if iL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aS:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		iM = 0
		d = 106
		c = j
		e = l
		f = iM
		g = iM
		h = k
		i = b
		goto a
	}
	iN = 0
	iO = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[208])))
	qe = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[188])))
	qf = m.Env.PyDict_SetItem(m, G, qd, qe)
	a = m.M
	if !(iN <= qf) {
		d = 106
		c = j
		e = l
		f = iN
		g = G
		h = k
		i = b
		goto a
	}
	iP = 0
	iQ = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[209])))
	qh = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[210])))
	qi = m.Env.PyDict_SetItem(m, G, qg, qh)
	a = m.M
	if !(iP <= qi) {
		d = 106
		c = j
		e = l
		f = iP
		g = G
		h = k
		i = b
		goto a
	}
	dt = 0
	iR = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[189])))
	qk = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[190])))
	ql = m.Env.PyDict_SetItem(m, G, qj, qk)
	a = m.M
	if !(dt <= ql) {
		d = 106
		c = j
		e = l
		f = dt
		g = G
		h = k
		i = b
		goto a
	}
	bE = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[211])))
	qn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[179])))
	qo = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[136])))
	qp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[212])))
	al = Fn8715(m, bE+805712, 8, qm, qn, qo, qp)
	a = m.M
	if al == 0 {
		d = 106
		c = j
		e = l
		f = dt
		g = G
		h = k
		i = b
		goto a
	}
	qq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	qr = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(al)+64)) = du
	iS = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < iS {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = iS + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = G
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bF + 1
	if bF == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	qs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qt = m.G9
	qu = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[214])))
	if qs != qt {
		goto cB
	}
	qv = m.Env.PyDict_SetItem(m, b, iT, al)
	a = m.M
	iU = qv
cC:
	if 0 <= iU {
		goto cD
	}
	d = 106
	c = j
	e = l
	f = al
	g = 0
	h = k
	i = b
	goto a
cB:
	qw = m.Env.PyObject_SetItem(m, b, iT, al)
	a = m.M
	iU = qw
	goto cC
cD:
	iV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iV {
		goto aT
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iW
	if iW != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aT:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		iX = 0
		d = 118
		c = j
		e = l
		f = iX
		g = iX
		h = k
		i = b
		goto a
	}
	iY = 0
	iZ = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[205])))
	qy = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[172])))
	qz = m.Env.PyDict_SetItem(m, T, qx, qy)
	a = m.M
	if !(iY <= qz) {
		d = 118
		c = j
		e = l
		f = T
		g = iY
		h = k
		i = b
		goto a
	}
	i0 = 0
	i1 = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[189])))
	qB = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[190])))
	qC = m.Env.PyDict_SetItem(m, T, qA, qB)
	a = m.M
	if !(i0 <= qC) {
		d = 118
		c = j
		e = l
		f = T
		g = i0
		h = k
		i = b
		goto a
	}
	i2 = 0
	bG = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[215])))
	qE = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[179])))
	qF = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[136])))
	qG = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[216])))
	au = Fn8715(m, bG+805728, i2, qD, qE, qF, qG)
	a = m.M
	if au == 0 {
		d = 118
		c = j
		e = l
		f = T
		g = i2
		h = k
		i = b
		goto a
	}
	qH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = T
	bH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bH {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bH + 1
	if bH == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	qI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qJ = m.G9
	qK = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[217])))
	if qI != qJ {
		goto cE
	}
	qL = m.Env.PyDict_SetItem(m, b, i3, au)
	a = m.M
	i4 = qL
cF:
	i5 = 0
	if i5 <= i4 {
		goto cG
	}
	d = 118
	c = j
	e = l
	f = i5
	g = au
	h = k
	i = b
	goto a
cE:
	qM = m.Env.PyObject_SetItem(m, b, i3, au)
	a = m.M
	i4 = qM
	goto cF
cG:
	i6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i6 {
		goto aU
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i7
	if i7 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aU:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		i8 = 0
		d = 122
		c = j
		e = l
		f = i8
		g = i8
		h = k
		i = b
		goto a
	}
	dv = 0
	i9 = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[189])))
	qO = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[218])))
	qP = m.Env.PyDict_SetItem(m, av, qN, qO)
	a = m.M
	if !(dv <= qP) {
		d = 122
		c = j
		e = l
		f = dv
		g = av
		h = k
		i = b
		goto a
	}
	bI = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[219])))
	qR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[179])))
	qS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[136])))
	qT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[220])))
	aw = Fn8715(m, bI+805744, 8, qQ, qR, qS, qT)
	a = m.M
	if aw == 0 {
		d = 122
		c = j
		e = l
		f = dv
		g = av
		h = k
		i = b
		goto a
	}
	qU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = av
	bJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bJ {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bJ + 1
	if bJ == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bJ
	if bJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
y:
	qV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qW = m.G9
	qX = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[221])))
	if qV != qW {
		goto cH
	}
	qY = m.Env.PyDict_SetItem(m, b, ja, aw)
	a = m.M
	jb = qY
cI:
	if 0 <= jb {
		goto cJ
	}
	d = 122
	c = j
	e = l
	f = aw
	g = 0
	h = k
	i = b
	goto a
cH:
	qZ = m.Env.PyObject_SetItem(m, b, ja, aw)
	a = m.M
	jb = qZ
	goto cI
cJ:
	jc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jc {
		goto aV
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jd
	if jd != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aV:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		je = 0
		d = 129
		c = j
		e = l
		f = je
		g = je
		h = k
		i = b
		goto a
	}
	dw = 0
	jf = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[189])))
	q1 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[222])))
	q2 = m.Env.PyDict_SetItem(m, ax, q0, q1)
	a = m.M
	if !(dw <= q2) {
		d = 129
		c = j
		e = l
		f = ax
		g = dw
		h = k
		i = b
		goto a
	}
	bK = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[223])))
	q4 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[179])))
	q5 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[136])))
	q6 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[224])))
	ay = Fn8715(m, bK+805760, 8, q3, q4, q5, q6)
	a = m.M
	if ay == 0 {
		d = 129
		c = j
		e = l
		f = ax
		g = dw
		h = k
		i = b
		goto a
	}
	q7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = ax
	bL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bL {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bL + 1
	if bL == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bL
	if bL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
z:
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q9 = m.G9
	ra = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[225])))
	if q8 != q9 {
		goto cK
	}
	rb = m.Env.PyDict_SetItem(m, b, jg, ay)
	a = m.M
	jh = rb
cL:
	ji = 0
	if ji <= jh {
		goto cM
	}
	d = 129
	c = j
	e = l
	f = ji
	g = ay
	h = k
	i = b
	goto a
cK:
	rc = m.Env.PyObject_SetItem(m, b, jg, ay)
	a = m.M
	jh = rc
	goto cL
cM:
	jj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jj {
		goto aW
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jk
	if jk != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aW:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		jl = 0
		d = 136
		c = j
		e = l
		f = jl
		g = jl
		h = k
		i = b
		goto a
	}
	jm = 0
	jn = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[226])))
	re = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[218])))
	rf = m.Env.PyDict_SetItem(m, U, rd, re)
	a = m.M
	if !(jm <= rf) {
		d = 136
		c = j
		e = l
		f = jm
		g = U
		h = k
		i = b
		goto a
	}
	dx = 0
	jo = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[189])))
	rh = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[164])))
	ri = m.Env.PyDict_SetItem(m, U, rg, rh)
	a = m.M
	if !(dx <= ri) {
		d = 136
		c = j
		e = l
		f = dx
		g = U
		h = k
		i = b
		goto a
	}
	bM = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[227])))
	rk = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[179])))
	rl = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[136])))
	rm = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[228])))
	am = Fn8715(m, bM+805776, 8, rj, rk, rl, rm)
	a = m.M
	if am == 0 {
		d = 136
		c = j
		e = l
		f = dx
		g = U
		h = k
		i = b
		goto a
	}
	rn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	ro = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = dy
	jp = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < jp {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = jp + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = U
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN + 1
	if bN == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN
	if bN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	rp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rq = m.G9
	rr = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[230])))
	if rp != rq {
		goto cO
	}
	rs = m.Env.PyDict_SetItem(m, b, jq, am)
	a = m.M
	jr = rs
cP:
	if 0 <= jr {
		goto cQ
	}
	d = 136
	c = j
	e = l
	f = am
	g = 0
	h = k
	i = b
	goto a
cO:
	rt = m.Env.PyObject_SetItem(m, b, jq, am)
	a = m.M
	jr = rt
	goto cP
cQ:
	js = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < js {
		goto aX
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jt
	if jt != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aX:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		ju = 0
		d = 150
		c = j
		e = l
		f = ju
		g = ju
		h = k
		i = b
		goto a
	}
	dz = 0
	jv = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[189])))
	rv = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[231])))
	rw = m.Env.PyDict_SetItem(m, az, ru, rv)
	a = m.M
	if !(dz <= rw) {
		d = 150
		c = j
		e = l
		f = az
		g = dz
		h = k
		i = b
		goto a
	}
	bO = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[232])))
	ry = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[179])))
	rz = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[136])))
	rA = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[233])))
	aA = Fn8715(m, bO+805792, 8, rx, ry, rz, rA)
	a = m.M
	if aA == 0 {
		d = 150
		c = j
		e = l
		f = az
		g = dz
		h = k
		i = b
		goto a
	}
	rB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = az
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bP {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bP + 1
	if bP == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bP
	if bP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	rC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rD = m.G9
	rE = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[234])))
	if rC != rD {
		goto cR
	}
	rF = m.Env.PyDict_SetItem(m, b, jw, aA)
	a = m.M
	jx = rF
cS:
	jy = 0
	if jy <= jx {
		goto cT
	}
	d = 150
	c = j
	e = l
	f = jy
	g = aA
	h = k
	i = b
	goto a
cR:
	rG = m.Env.PyObject_SetItem(m, b, jw, aA)
	a = m.M
	jx = rG
	goto cS
cT:
	jz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jz {
		goto aY
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jA
	if jA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aY:
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		jB = 0
		d = 157
		c = j
		e = l
		f = jB
		g = jB
		h = k
		i = b
		goto a
	}
	dA = 0
	jC = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[189])))
	rI = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[235])))
	rJ = m.Env.PyDict_SetItem(m, aB, rH, rI)
	a = m.M
	if !(dA <= rJ) {
		d = 157
		c = j
		e = l
		f = dA
		g = aB
		h = k
		i = b
		goto a
	}
	bQ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[236])))
	rL = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[179])))
	rM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[136])))
	rN = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[237])))
	aC = Fn8715(m, bQ+805808, 8, rK, rL, rM, rN)
	a = m.M
	if aC == 0 {
		d = 157
		c = j
		e = l
		f = dA
		g = aB
		h = k
		i = b
		goto a
	}
	rO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = aB
	bR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bR {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR + 1
	if bR == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR
	if bR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	rP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rQ = m.G9
	rR = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[238])))
	if rP != rQ {
		goto cU
	}
	rS = m.Env.PyDict_SetItem(m, b, jD, aC)
	a = m.M
	jE = rS
cV:
	if 0 <= jE {
		goto cW
	}
	d = 157
	c = j
	e = l
	f = aC
	g = 0
	h = k
	i = b
	goto a
cU:
	rT = m.Env.PyObject_SetItem(m, b, jD, aC)
	a = m.M
	jE = rT
	goto cV
cW:
	jF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jF {
		goto aZ
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jG
	if jG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aZ:
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		jH = 0
		d = 164
		c = j
		e = l
		f = jH
		g = jH
		h = k
		i = b
		goto a
	}
	dB = 0
	jI = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[189])))
	rV = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[239])))
	rW = m.Env.PyDict_SetItem(m, aD, rU, rV)
	a = m.M
	if !(dB <= rW) {
		d = 164
		c = j
		e = l
		f = aD
		g = dB
		h = k
		i = b
		goto a
	}
	bS = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[240])))
	rY = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[179])))
	rZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[136])))
	r0 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[241])))
	aE = Fn8715(m, bS+805824, 8, rX, rY, rZ, r0)
	a = m.M
	if aE == 0 {
		d = 164
		c = j
		e = l
		f = aD
		g = dB
		h = k
		i = b
		goto a
	}
	r1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = aD
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bT {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bT + 1
	if bT == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bT
	if bT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r3 = m.G9
	r4 = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[242])))
	if r2 != r3 {
		goto cX
	}
	r5 = m.Env.PyDict_SetItem(m, b, jJ, aE)
	a = m.M
	jK = r5
cY:
	jL = 0
	if jL <= jK {
		goto cZ
	}
	d = 164
	c = j
	e = l
	f = jL
	g = aE
	h = k
	i = b
	goto a
cX:
	r6 = m.Env.PyObject_SetItem(m, b, jJ, aE)
	a = m.M
	jK = r6
	goto cY
cZ:
	jM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jM {
		goto a0
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jN
	if jN != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a0:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		jO = 0
		d = 171
		c = j
		e = l
		f = jO
		g = jO
		h = k
		i = b
		goto a
	}
	jP = 0
	jQ = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[243])))
	r8 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[218])))
	r9 = m.Env.PyDict_SetItem(m, V, r7, r8)
	a = m.M
	if !(jP <= r9) {
		d = 171
		c = j
		e = l
		f = jP
		g = V
		h = k
		i = b
		goto a
	}
	dC = 0
	jR = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[189])))
	sb = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[190])))
	sc = m.Env.PyDict_SetItem(m, V, sa, sb)
	a = m.M
	if !(dC <= sc) {
		d = 171
		c = j
		e = l
		f = dC
		g = V
		h = k
		i = b
		goto a
	}
	bU = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[244])))
	se = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[179])))
	sf = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[136])))
	sg = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[245])))
	aF = Fn8715(m, bU+805840, 8, sd, se, sf, sg)
	a = m.M
	if aF == 0 {
		d = 171
		c = j
		e = l
		f = dC
		g = V
		h = k
		i = b
		goto a
	}
	sh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = V
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bV + 1
	if bV == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	si = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sj = m.G9
	sk = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[246])))
	if si != sj {
		goto c0
	}
	sl = m.Env.PyDict_SetItem(m, b, jS, aF)
	a = m.M
	jT = sl
c1:
	if 0 <= jT {
		goto c2
	}
	d = 171
	c = j
	e = l
	f = aF
	g = 0
	h = k
	i = b
	goto a
c0:
	sm = m.Env.PyObject_SetItem(m, b, jS, aF)
	a = m.M
	jT = sm
	goto c1
c2:
	jU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jU {
		goto a1
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jV
	if jV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a1:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		jW = 0
		d = 174
		c = j
		e = l
		f = jW
		g = jW
		h = k
		i = b
		goto a
	}
	jX = 0
	jY = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[243])))
	so = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[222])))
	sp = m.Env.PyDict_SetItem(m, W, sn, so)
	a = m.M
	if !(jX <= sp) {
		d = 174
		c = j
		e = l
		f = W
		g = jX
		h = k
		i = b
		goto a
	}
	dD = 0
	jZ = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[189])))
	sr = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[190])))
	ss = m.Env.PyDict_SetItem(m, W, sq, sr)
	a = m.M
	if !(dD <= ss) {
		d = 174
		c = j
		e = l
		f = W
		g = dD
		h = k
		i = b
		goto a
	}
	bW = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[247])))
	su = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[179])))
	sv = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[136])))
	sw = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[248])))
	aG = Fn8715(m, bW+805856, 8, st, su, sv, sw)
	a = m.M
	if aG == 0 {
		d = 174
		c = j
		e = l
		f = W
		g = dD
		h = k
		i = b
		goto a
	}
	sx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = W
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bX {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bX + 1
	if bX == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	sy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sz = m.G9
	sA = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[249])))
	if sy != sz {
		goto c3
	}
	sB = m.Env.PyDict_SetItem(m, b, j0, aG)
	a = m.M
	j1 = sB
c4:
	j2 = 0
	if j2 <= j1 {
		goto c5
	}
	d = 174
	c = j
	e = l
	f = j2
	g = aG
	h = k
	i = b
	goto a
c3:
	sC = m.Env.PyObject_SetItem(m, b, j0, aG)
	a = m.M
	j1 = sC
	goto c4
c5:
	j3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < j3 {
		goto a2
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = j4
	if j4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a2:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		j5 = 0
		d = 177
		c = j
		e = l
		f = j5
		g = j5
		h = k
		i = b
		goto a
	}
	j6 = 0
	j7 = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[243])))
	sE = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[164])))
	sF = m.Env.PyDict_SetItem(m, H, sD, sE)
	a = m.M
	if !(j6 <= sF) {
		d = 177
		c = j
		e = l
		f = j6
		g = H
		h = k
		i = b
		goto a
	}
	j8 = 0
	j9 = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[226])))
	sH = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[218])))
	sI = m.Env.PyDict_SetItem(m, H, sG, sH)
	a = m.M
	if !(j8 <= sI) {
		d = 177
		c = j
		e = l
		f = j8
		g = H
		h = k
		i = b
		goto a
	}
	dE = 0
	ka = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[189])))
	sK = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[190])))
	sL = m.Env.PyDict_SetItem(m, H, sJ, sK)
	a = m.M
	if !(dE <= sL) {
		d = 177
		c = j
		e = l
		f = dE
		g = H
		h = k
		i = b
		goto a
	}
	bY = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[250])))
	sN = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[179])))
	sO = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[136])))
	sP = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[251])))
	an = Fn8715(m, bY+805872, 8, sM, sN, sO, sP)
	a = m.M
	if an == 0 {
		d = 177
		c = j
		e = l
		f = dE
		g = H
		h = k
		i = b
		goto a
	}
	sQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	sR = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = dF
	kb = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < kb {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = kb + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = H
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ + 1
	if bZ == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	sS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sT = m.G9
	sU = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[252])))
	if sS != sT {
		goto c7
	}
	sV = m.Env.PyDict_SetItem(m, b, kc, an)
	a = m.M
	kd = sV
c8:
	if 0 <= kd {
		goto c9
	}
	d = 177
	c = j
	e = l
	f = an
	g = 0
	h = k
	i = b
	goto a
c7:
	sW = m.Env.PyObject_SetItem(m, b, kc, an)
	a = m.M
	kd = sW
	goto c8
c9:
	ke = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ke {
		goto a3
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kf
	if kf != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a3:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		kg = 0
		d = 186
		c = j
		e = l
		f = kg
		g = kg
		h = k
		i = b
		goto a
	}
	kh = 0
	ki = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[185])))
	sY = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[186])))
	sZ = m.Env.PyDict_SetItem(m, I, sX, sY)
	a = m.M
	if !(kh <= sZ) {
		d = 186
		c = j
		e = l
		f = I
		g = kh
		h = k
		i = b
		goto a
	}
	kj = 0
	kk = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[187])))
	s1 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[188])))
	s2 = m.Env.PyDict_SetItem(m, I, s0, s1)
	a = m.M
	if !(kj <= s2) {
		d = 186
		c = j
		e = l
		f = I
		g = kj
		h = k
		i = b
		goto a
	}
	dG = 0
	kl = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[189])))
	s4 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[190])))
	s5 = m.Env.PyDict_SetItem(m, I, s3, s4)
	a = m.M
	if !(dG <= s5) {
		d = 186
		c = j
		e = l
		f = I
		g = dG
		h = k
		i = b
		goto a
	}
	b0 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[253])))
	s7 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[179])))
	s8 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[136])))
	s9 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[254])))
	ao = Fn8715(m, b0+805888, 8, s6, s7, s8, s9)
	a = m.M
	if ao == 0 {
		d = 186
		c = j
		e = l
		f = I
		g = dG
		h = k
		i = b
		goto a
	}
	ta = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	tb = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = dH
	km = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < km {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = km + 1
da:
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = I
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b1 + 1
	if b1 == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b1
	if b1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	tc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	td = m.G9
	te = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[255])))
	if tc != td {
		goto db
	}
	tf = m.Env.PyDict_SetItem(m, b, kn, ao)
	a = m.M
	ko = tf
dc:
	kp = 0
	if kp <= ko {
		goto dd
	}
	d = 186
	c = j
	e = l
	f = kp
	g = ao
	h = k
	i = b
	goto a
db:
	tg = m.Env.PyObject_SetItem(m, b, kn, ao)
	a = m.M
	ko = tg
	goto dc
dd:
	kq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kq {
		goto a4
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kr
	if kr != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a4:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		ks = 0
		d = 189
		c = j
		e = l
		f = ks
		g = ks
		h = k
		i = b
		goto a
	}
	kt = 0
	ku = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[256])))
	ti = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[170])))
	tj = m.Env.PyDict_SetItem(m, X, th, ti)
	a = m.M
	if !(kt <= tj) {
		d = 189
		c = j
		e = l
		f = kt
		g = X
		h = k
		i = b
		goto a
	}
	dI = 0
	kv = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[189])))
	tl = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[190])))
	tm = m.Env.PyDict_SetItem(m, X, tk, tl)
	a = m.M
	if !(dI <= tm) {
		d = 189
		c = j
		e = l
		f = dI
		g = X
		h = k
		i = b
		goto a
	}
	b2 = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[257])))
	to = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[179])))
	tp = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[136])))
	tq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[258])))
	aH = Fn8715(m, b2+805904, 8, tn, to, tp, tq)
	a = m.M
	if aH == 0 {
		d = 189
		c = j
		e = l
		f = dI
		g = X
		h = k
		i = b
		goto a
	}
	tr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+76)) = X
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b3 + 1
	if b3 == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	ts = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tt = m.G9
	tu = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[259])))
	if ts != tt {
		goto de
	}
	tv = m.Env.PyDict_SetItem(m, b, kw, aH)
	a = m.M
	kx = tv
df:
	if 0 <= kx {
		goto dg
	}
	d = 189
	c = j
	e = l
	f = aH
	g = 0
	h = k
	i = b
	goto a
de:
	tw = m.Env.PyObject_SetItem(m, b, kw, aH)
	a = m.M
	kx = tw
	goto df
dg:
	ky = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ky {
		goto a5
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kz
	if kz != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a5:
	tx = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[197])))
	aN = Fn8714(m, k, ty, j, b)
	a = m.M
	if aN == 0 {
		kA = 0
		d = bp
		c = j
		e = l
		f = kA
		g = kA
		h = k
		i = b
		goto a
	}
	tz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	Fn8717(m, l, aN)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kB {
		goto a6
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kC
	if kC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a6:
	kD = 0
	kE = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[136])))
	tB = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[197])))
	tC = m.Env.PyDict_SetItem(m, tA, tB, aN)
	a = m.M
	if !(kD <= tC) {
		d = bp
		c = j
		e = kD
		f = aN
		g = 0
		h = k
		i = b
		goto a
	}
	kF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kF {
		goto a7
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kG
	if kG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a7:
	kH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kH {
		goto a8
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kI
	if kI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a8:
	kJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kJ {
		goto a9
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kK
	if kK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a9:
	kL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kL {
		goto ba
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kM
	if kM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ba:
	dJ = 0
	dK = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[139])))
	kN = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[260])))
	tE = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[179])))
	s = Fn8713(m, dJ, tD, kN, kN, tE, dJ)
	a = m.M
	if s == 0 {
		n = 1
		o = 196
		goto b
	}
	cD = 197
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		dV = cD
		dW = s
		dX = dJ
		goto r
	}
	kO = 0
	kP = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[185])))
	tG = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[186])))
	tH = m.Env.PyDict_SetItem(m, Y, tF, tG)
	a = m.M
	if tH < kO {
		dO = kO
		goto J
	}
	kQ = 0
	kR = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[187])))
	tJ = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[188])))
	tK = m.Env.PyDict_SetItem(m, Y, tI, tJ)
	a = m.M
	if tK < kQ {
		dO = kQ
		goto J
	}
	kS = 0
	kT = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[189])))
	tM = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[190])))
	tN = m.Env.PyDict_SetItem(m, Y, tL, tM)
	a = m.M
	if tN < kS {
		dO = kS
		goto J
	}
	dL = 0
	b4 = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[261])))
	tP = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[179])))
	tQ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[136])))
	tR = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[262])))
	ap = Fn8715(m, b4+805920, dL, tO, tP, tQ, tR)
	a = m.M
	if ap == dL {
		aX = cD
		aY = Y
		aZ = dL
		goto i
	}
	tS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	tT = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = dM
	kU = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < kU {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = kU + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = Y
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b5 + 1
	if b5 == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b5
	if b5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	tU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	tV = m.G9
	tW = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[194])))
	if tU != tV {
		goto di
	}
	tX = m.Env.PyDict_SetItem(m, s, kV, ap)
	a = m.M
	kW = tX
dj:
	kX = 0
	if kX <= kW {
		goto dk
	}
	L = cD
	N = s
	O = 0
	P = kX
	Q = ap
	goto e
J:
	L = cD
	N = s
	O = dO
	P = Y
	Q = 0
	goto e
i:
	L = aX
	N = s
	O = 0
	P = aY
	Q = aZ
	goto e
di:
	tY = m.Env.PyObject_SetItem(m, s, kV, ap)
	a = m.M
	kW = tY
	goto dj
dk:
	kY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < kY {
		goto bb
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kZ
	if kZ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bb:
	aV = 201
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		J = aV
		K = s
		goto d
	}
	k0 = 0
	k1 = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[198])))
	t0 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[174])))
	t1 = m.Env.PyDict_SetItem(m, C, tZ, t0)
	a = m.M
	if t1 < k0 {
		aX = aV
		aY = k0
		aZ = C
		goto i
	}
	k2 = 0
	k3 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[199])))
	t3 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[173])))
	t4 = m.Env.PyDict_SetItem(m, C, t2, t3)
	a = m.M
	if t4 < k2 {
		aX = aV
		aY = k2
		aZ = C
		goto i
	}
	k4 = 0
	k5 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[200])))
	t6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[176])))
	t7 = m.Env.PyDict_SetItem(m, C, t5, t6)
	a = m.M
	if t7 < k4 {
		aX = aV
		aY = k4
		aZ = C
		goto i
	}
	dN = 0
	k6 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[189])))
	t9 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[190])))
	ua = m.Env.PyDict_SetItem(m, C, t8, t9)
	a = m.M
	if ua < dN {
		aX = aV
		aY = dN
		aZ = C
		goto i
	}
	b6 = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[263])))
	uc = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[179])))
	ud = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[136])))
	ue = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[264])))
	aI = Fn8715(m, b6+805936, 8, ub, uc, ud, ue)
	a = m.M
	if aI == 0 {
		aX = aV
		aY = dN
		aZ = C
		goto i
	}
	uf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+76)) = C
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b7 + 1
	if b7 == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	ug = *(*int32)(unsafe.Add(a, uint32(s)+4))
	uh = m.G9
	ui = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[265])))
	if ug != uh {
		goto dl
	}
	uj = m.Env.PyDict_SetItem(m, s, k7, aI)
	a = m.M
	k8 = uj
dm:
	k9 = 0
	if k9 <= k8 {
		goto dn
	}
	L = aV
	N = s
	O = 0
	P = aI
	Q = k9
	goto e
dl:
	uk = m.Env.PyObject_SetItem(m, s, k7, aI)
	a = m.M
	k8 = uk
	goto dm
dn:
	la = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < la {
		goto bc
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lb
	if lb != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bc:
	lc = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[139])))
	um = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[260])))
	ld = 196
	un = m.G8
	aW = Fn8714(m, un, um, ul, s)
	a = m.M
	if aW == 0 {
		J = ld
		K = s
		goto d
	}
	uo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	le = 0
	lf = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[136])))
	uq = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[260])))
	ur = m.Env.PyDict_SetItem(m, up, uq, aW)
	a = m.M
	if ur < le {
		aX = ld
		aY = aW
		aZ = le
		goto i
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lg {
		goto bd
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lh
	if lh != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bd:
	li = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < li {
		goto be
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lj
	if lj != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
be:
	bq = m.Env.PyDict_New(m)
	a = m.M
	if bq == 0 {
		goto c
	}
	lk = 0
	ll = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[136])))
	ut = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[266])))
	uu = m.Env.PyDict_SetItem(m, us, ut, bq)
	a = m.M
	if !(lk <= uu) {
		lm = 0
		L = 1
		N = bq
		O = lk
		P = lm
		Q = lm
		goto e
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ln {
		goto f
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lo
	if lo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto f
bj:
	uC = m.Env.PyErr_Occurred(m)
	a = m.M
	if uC != 0 {
		goto f
	}
	uD = m.G1
	uE = m.G3
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	m.Env.PyErr_SetString(m, uF, uD+13791)
	a = m.M
	goto f
bl:
	lQ = 0
	goto bm
}
func Fn11613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, ir, b, ca, bp, bq, cb, br, cc, bs, cd, is, it, ce, iu, aO int32
	var cf, aP, iv, bt, iw, aQ, cg, bu, bv, ch, bw, ci, ix, aR, cj, aA int32
	var iy, ck, cl, iz, iA, iB, y, h, d, bx, cm, iC, by, iD, aB, cn int32
	var co, iE, iF, iG, bz, bA, cp, aC, cq, cr, cs, ct, aS, bB, iH, iI int32
	var D, cu, cv, cw, cx, iJ, iK, iL, iM, cy, cz, cA, cB, cC, cD, bC int32
	var iN, iO, iP, iQ, ah, aT, cE, cF, iR, iS, aU, cG, iT, iU, E, cH int32
	var cI, cJ, iV, iW, iX, iY, cK, cL, cM, cN, bD, iZ, i0, bE, cO, cP int32
	var q, cQ, cR, i1, bF, i2, aD, cS, cT, i3, i4, i5, cU, bG, bH, i6 int32
	var i7, i8, i9, ai, aV, cV, cW, cX, J, ja, jb, aW, aX, cY, cZ, c0 int32
	var c1, c2, aj, aE, c3, i, c4, c5, c6, c7, c8, c9, da, db, dc, jc int32
	var dd, jd, je, de, df, dg, dh, jf, di, jg, jh, dj, ji, jj, jk, ak int32
	var bI, dk, dl, dm, jl, jm, jn, jo, jp, jq, dn, do, jr, al, u, js int32
	var jt, dp, dq, dr, ds, ju, jv, jw, jx, aY, dt, du, dv, jy, jz, T int32
	var bJ, dw, dx, dy, jA, dz, jB, dA, jC, jD, dB, dC, dD, dE, dF, dG int32
	var dH, jE, dI, jF, jG, dJ, jH, dK, jI, dL, jJ, jK, s, jL, jM, jN int32
	var am, bK, dM, dN, dO, jO, jP, jQ, jR, jS, jT, dP, dQ, jU, an, ao int32
	var dR, dS, dT, jV, dU, jW, dV, jX, jY, dW, dX, dY, c, j, jZ, dZ int32
	var j0, d0, j1, j2, z, d1, j3, j4, j5, j6, d2, d3, d4, d5, d6, j7 int32
	var j8, j9, ka, ap, bL, d7, d8, kb, d9, kc, ea, kd, ke, A, eb, kf int32
	var kg, kh, ki, ec, ed, ee, ef, eg, kj, kk, kl, km, aq, bM, eh, ei int32
	var kn, ej, ko, ek, kp, kq, U, B, kr, el, em, V, ks, en, eo, ep int32
	var o, eq, kt, er, es, W, bN, et, eu, bO, ku, K, bP, kv, aZ, bQ int32
	var ev, ew, ex, ey, aF, ez, eA, eB, eC, kw, a0, eD, eE, eF, eG, a1 int32
	var eH, eI, bR, eJ, eK, a2, kx, bS, X, ky, eL, bT, eM, bU, eN, kz int32
	var a3, F, G, kA, eO, kB, eP, kC, kD, v, eQ, kE, kF, kG, kH, eR int32
	var eS, eT, eU, eV, eW, kI, eX, kJ, eY, kK, kL, p, bV, eZ, e0, kM int32
	var e1, kN, e2, kO, kP, Y, kQ, kR, aG, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, kS, fd, kT, fe, kU, kV, w, ff, aH, fg, fh, bW, kW int32
	var kX, L, fi, bX, fj, fk, fl, fm, kY, fn, kZ, fo, k0, k1, fp, fq int32
	var fr, fs, k2, ft, k3, fu, k4, k5, H, fv, fw, k6, bY, k7, aI, fx int32
	var fy, k8, k9, la, bZ, fz, b0, fA, lb, lc, fB, fC, ld, le, fD, fE int32
	var aJ, fF, fG, fH, fI, fJ, fK, fL, lf, fM, lg, fN, lh, li, Z, fO int32
	var fP, lj, b1, lk, aK, fQ, fR, ll, lm, ln, b2, b3, ar, fS, aa, fT int32
	var fU, fV, fW, fX, lo, fY, lp, fZ, lq, lr, f0, f1, f2, f3, f4, ls int32
	var lt, f5, a4, f6, f7, f8, f9, lu, ga, lv, gb, lw, lx, ly, lz, gc int32
	var aL, lA, gd, lB, ge, lC, lD, r, b4, lE, lF, gf, a5, gg, lG, lH int32
	var lI, lJ, a6, gh, gi, gj, gk, lK, gl, lL, gm, lM, lN, N, b5, lO int32
	var gn, lP, gp, lQ, lR, O, lS, gq, gr, gs, gt, gu, lT, gv, lU, gw int32
	var lV, lW, t, gx, gy, gz, lX, lY, lZ, gA, as, gB, gC, l4, l5, aM int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, l6, gN, l7, gO, l8, l9 int32
	var x, b6, gP, gQ, ma, mb, P, gR, b7, gS, gT, gU, gV, mc, gW, md int32
	var gX, me, mf, gY, gZ, g0, g1, g2, mg, g3, mh, g4, mi, mj, mk, g5 int32
	var ml, mm, mn, mo, ab, g6, g7, g8, g9, a7, ha, k, l, n, hb, a8 int32
	var hc, hd, ac, I, ad, he, hf, hg, hh, a9, ba, hi, hj, bb, hk, at int32
	var au, av, aw, mp, hl, mq, mr, ms, hm, mt, mu, mv, mw, C, hn, ho int32
	var hp, hq, mx, my, mz, mA, mB, b8, hr, hs, mC, b9, ht, bc, hu, hv int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, bd, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, e, f, g, be, hU, hV, ae int32
	var af, ag, Q, R, S, bf, hW, hX, hY, hZ, h0, bg, h1, h2, h3, ax int32
	var ay, az, h4, h5, h6, h7, bh, h8, h9, bi, ia, ib, bj, ic, id, ie int32
	var bk, mD, mE, mF, bl, ig, ih, bm, ii, ij, bn, ik, il, im, aN int32
	var mG, mH, mI, mJ, in, io, mK, mL, ip, iq int64
	_, _, _ = iy, iB, mF
	bo = 0
	ir = m.G0
	b = ir - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ca = m.G1
	mG = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mH
	if l3 == bo {
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto o
	}
	if bp == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 30458
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 21592
	iy = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bk
	}
	ck = aA + 4913
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	if l2 < 2 {
		goto bm
	}
	cl = 3
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cl
	iz = m.G15
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, aA+102398, b)
	a = m.M
h:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bm == 0 {
		goto p
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ii {
		goto p
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ij
	if ij != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bn == 0 {
		goto q
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ik {
		goto q
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = il
	if il != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
q:
	im = m.G1
	Fn11252(m, im+30442, 2066, im+2891)
	a = m.M
	aN = 0
i:
	m.G0 = b + 112
	return aN
o:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bl == 0 {
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ig {
		goto h
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ih
	if ih != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto h
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ie
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk + 30458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk + 21592
	mD = m.G15
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_Format(m, mE, bk+102398, b+32)
	a = m.M
	goto o
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx
	cm = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[269])))
	by = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[270])))
	iD = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, iC, by, iD)
	a = m.M
	if aB == bx {
		goto bo
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cn {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cn + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	aC = aB
bq:
	cq = m.Env.PyObject_IsInstance(m, h, aC)
	a = m.M
	if cq != -1 {
		goto br
	}
	cr = 0
	e = cr
	f = cr
	g = 2068
a:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if be == 0 {
		ae = e
		af = f
		ag = g
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hU {
		ae = e
		af = f
		ag = g
		goto d
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hV
	if hV != 0 {
		ae = e
		af = f
		ag = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	ae = e
	af = f
	ag = g
d:
	Q = ae
	R = af
	S = ag
c:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bf == 0 {
		goto r
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hW {
		goto r
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hX
	if hX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
r:
	hY = Q
	hZ = R
	h0 = S
bs:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bg == 0 {
		goto s
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < h1 {
		goto s
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = h2
	if h2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
s:
	h3 = m.G1
	Fn11252(m, h3+30442, h0, h3+2891)
	a = m.M
	ax = 0
	ay = hY
	az = hZ
T:
	if ay == 0 {
		goto t
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < h4 {
		goto t
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h5
	if h5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	if az == 0 {
		goto u
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h6 {
		goto u
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h7
	if h7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bh == 0 {
		goto v
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < h8 {
		goto v
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = h9
	if h9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bi == 0 {
		goto w
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ia {
		goto w
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ib
	if ib != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bj == 0 {
		aN = ax
		goto i
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ic {
		aN = ax
		goto i
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = id
	if id != 0 {
		aN = ax
		goto i
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aN = ax
	goto i
O:
	switch l2 + -2 {
	case 0:
		bu = bo
		goto U
	case 1:
		goto bt
	default:
		goto bj
	}
P:
	is = m.G1
	it = Fn11405(m, l3, l1+l2<<2, b+64, b+88, l2, bp, is+30458)
	a = m.M
	if it < 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ce != 0 {
		aP = ce
		goto bu
	}
	iu = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[271])))
	cf = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cf {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cf + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = aO
bu:
	if 1 < uint32(l2) {
		y = aP
		goto f
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if iv == 0 {
		ie = l2
		goto S
	}
	bt = l2 + 1
	if bt == 2 {
		y = aP
		goto f
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b+88+bt<<2)))
	if iw == 0 {
		ie = bt
		goto S
	}
	y = aP
	goto f
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cd {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cd + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	goto P
R:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cc {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cc + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br
	goto Q
bi:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cb {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cb + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	goto R
U:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ch {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ch + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ci {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ci + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	if bu != 0 {
		y = bu
		goto f
	}
	ix = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[271])))
	cj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cj {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cj + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	y = aR
	goto f
bt:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cg {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cg + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	bu = aQ
	goto U
bk:
	ck = aA + 5666
	goto bl
bm:
	cl = 2
	goto bn
bo:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto V
	}
	iE = m.G17
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, co, iF)
	a = m.M
	if iG != 0 {
		goto bD
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	Q = bz
	R = bz
	S = 2068
	goto c
V:
	bA = Fn11271(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	if bA != 0 {
		aC = bA
		goto bq
	}
	cp = 0
	Q = cp
	R = cp
	S = 2068
	goto c
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
br:
	cs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
W:
	if cq == 0 {
		goto bE
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS < 1073741824 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
X:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	D = m.Env.PyObject_VectorcallMethod(m, iI, b+64, int32(-2147483647), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = 2070
	if D == cw {
		e = h
		f = bB
		g = cx
		goto a
	}
	iJ = m.G23
	if D == iJ {
		goto Z
	}
	iK = m.G24
	if D == iK {
		goto Z
	}
	iL = m.G5
	if D != iL {
		goto bG
	}
Z:
	iM = m.G23
	cA = base.B2i32(D == iM)
bH:
	cB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cB {
		goto aa
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cC
	if cC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	if cA != 0 {
		c = h
		j = cD
		goto ab
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iO
	iP = m.G35
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	ah = Fn11261(m, iQ, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	if ah != 0 {
		goto bI
	}
	hY = h
	hZ = bC
	h0 = 2071
	goto bs
ac:
	e = 0
	f = h
	g = 2074
	goto a
ad:
	e = i
	f = q
	g = 2079
	goto a
ae:
	e = i
	f = q
	g = 2081
	goto a
ab:
	jZ = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[274])))
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if d0 == 0 {
		goto bJ
	}
	j1 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, d, dZ)
	a = m.M
	z = j1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	d1 = 2085
	if z == 0 {
		e = c
		f = j
		g = d1
		goto a
	}
	j3 = m.G23
	if z == j3 {
		goto af
	}
	j4 = m.G24
	if z == j4 {
		goto af
	}
	j5 = m.G5
	if z != j5 {
		goto bL
	}
af:
	j6 = m.G23
	d3 = base.B2i32(z == j6)
bM:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		goto ag
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	if d5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	if d3 != 0 {
		goto bN
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d6
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j8
	j9 = m.G35
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	ap = Fn11261(m, ka, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	if ap != 0 {
		goto bO
	}
	ae = c
	af = j
	ag = 2086
	goto d
bE:
	iR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+87)))
	if iS&16 == 0 {
		goto bP
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if aU < 1073741824 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
ah:
	cG = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	E = m.Env.PyObject_VectorcallMethod(m, iU, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		goto ai
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cI
	if cI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ai:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	if E == cJ {
		goto ac
	}
	iV = m.G23
	if E == iV {
		goto aj
	}
	iW = m.G24
	if E == iW {
		goto aj
	}
	iX = m.G5
	if E != iX {
		goto bR
	}
aj:
	iY = m.G23
	cL = base.B2i32(E == iY)
bS:
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cM {
		goto ak
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cN
	if cN != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	if cL == bD {
		goto bT
	}
	q = h
bU:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	cR = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[269])))
	bF = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[270])))
	i2 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, i1, bF, i2)
	a = m.M
	if aD == cQ {
		goto bV
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cS + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	J = aD
bX:
	ja = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jb = m.G28
	if ja == jb {
		goto bY
	}
	c2 = b + 68
	aj = 0
	aE = J
	c3 = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	i = Fn11261(m, aE, c2, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	if aj == 0 {
		goto x
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto x
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if i != 0 {
		goto b0
	}
	e = c6
	f = q
	g = 2076
	goto a
bF:
	*(*int32)(unsafe.Add(a, uint32(h))) = aS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if aS == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aS + 2
	goto X
bG:
	cy = 0
	cz = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if cz < cy {
		e = h
		f = cy
		g = cx
		goto a
	}
	cA = cz
	goto bH
bI:
	aT = 0
	Fn11302(m, ah, aT, aT, aT)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cE {
		goto am
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cF
	if cF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ae = h
	af = aT
	ag = 2071
	goto d
bP:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i7
	i8 = m.G15
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ai = Fn11261(m, i9, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	if ai != 0 {
		goto b1
	}
	Q = bH
	R = 0
	S = 2083
	goto c
bQ:
	*(*int32)(unsafe.Add(a, uint32(h))) = aU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if aU == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aU + 2
	goto ah
bR:
	cK = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if cK < 0 {
		goto ac
	}
	cL = cK
	goto bS
bT:
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[276])))
	bE = m.Env.PyNumber_InPlaceAdd(m, h, i0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	if bE == 0 {
		Q = bD
		R = h
		S = 2075
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		goto an
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	q = bE
	goto bU
bV:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto ao
	}
	i3 = m.G17
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, cT, i4)
	a = m.M
	if i5 != 0 {
		goto b2
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cU
	e = cU
	f = q
	g = 2076
	goto a
ao:
	bG = Fn11271(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	if bG != 0 {
		J = bG
		goto bX
	}
	e = 0
	f = q
	g = 2076
	goto a
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
b1:
	aV = 0
	Fn11302(m, ai, aV, aV, aV)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cV {
		goto ap
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW
	if cW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ap:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cX
	e = cX
	f = aV
	g = 2083
	goto a
bY:
	aW = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cY {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cY + 1
b3:
	cZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cZ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cZ + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto aq
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aq:
	c2 = b + 64
	aj = aW
	aE = aX
	c3 = 2
	goto bZ
b0:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c9
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[279])))
	dc = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[280])))
	jc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(jc)+76))
	if dd == c9 {
		goto b5
	}
	jd = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, i, dc, db)
	a = m.M
	de = jd
b6:
	if 0 <= de {
		goto b7
	}
	e = i
	f = q
	g = 2077
	goto a
b5:
	je = m.Env.PyObject_SetAttr(m, i, dc, db)
	a = m.M
	de = je
	goto b6
b7:
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[279])))
	dh = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[281])))
	jf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	di = *(*int32)(unsafe.Add(a, uint32(jf)+76))
	if di == 0 {
		goto b8
	}
	jg = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, i, dh, dg)
	a = m.M
	dj = jg
b9:
	if 0 <= dj {
		goto ca
	}
	e = i
	f = q
	g = 2078
	goto a
b8:
	jh = m.Env.PyObject_SetAttr(m, i, dh, dg)
	a = m.M
	dj = jh
	goto b9
ca:
	ji = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jj = m.G25
	jk = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[282])))
	if ji != jj {
		goto cb
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bI&1 == 0 {
		goto cc
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dk {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dk + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	u = ak
ce:
	js = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jt = m.G25
	if js != jt {
		goto cf
	}
	dp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dp&1 == 0 {
		goto cg
	}
	dq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dq {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dq + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	dt = u
ci:
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto ar
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dv
	if dv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[283])))
	T = Fn11493(m, dt, jz, 16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	if T != 0 {
		goto cj
	}
	Q = i
	R = q
	S = 2079
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if al != 0 {
		u = al
		goto ce
	}
	Q = i
	R = q
	S = 2079
	goto c
ck:
	dn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if dl != 0 {
		goto cl
	}
	do = dn
cm:
	jr = m.Env.PyLong_FromLong(m, do|16384)
	a = m.M
	al = jr
	goto j
cb:
	jq = m.Env.PyNumber_Or(m, ak, y)
	a = m.M
	al = jq
	goto j
cc:
	dl = bI & 2
	dm = int32(uint32(bI) >> 3)
	if dm == 1 {
		goto ck
	}
	if dm != 2 {
		goto cn
	}
	mI = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	mJ = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	in = mI<<30 | mJ
	if dl != 0 {
		goto co
	}
	io = in
cp:
	jl = m.Env.PyLong_FromLongLong(m, io|16384)
	a = m.M
	al = jl
	goto j
cn:
	jm = m.G25
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+48))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+60))
	jp = m.T0[jo].(func(*base.Module, int32, int32) int32)(m, ak, y)
	a = m.M
	al = jp
	goto j
co:
	io = 0 - in
	goto cp
cl:
	do = 0 - dn
	goto cm
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	if aY == 0 {
		goto ad
	}
	dt = aY
	goto ci
cf:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[284])))
	jx = m.Env.PyNumber_And(m, u, jw)
	a = m.M
	aY = jx
	goto as
cg:
	dr = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if dp&2 == 0 {
		ds = dr
		goto cq
	}
	ds = 1073741824 - dr
cq:
	ju = m.Env.PyLong_FromLong(m, ds&65535)
	a = m.M
	aY = ju
	goto as
cj:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dw {
		goto at
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dx
	if dx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
at:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dy
	jA = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[285])))
	jB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(jB)+76))
	if dA == dy {
		goto cr
	}
	jC = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, i, dz, T)
	a = m.M
	dB = jC
cs:
	if dB < 0 {
		goto ad
	}
	dC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dC {
		goto au
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dD
	if dD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dE
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[279])))
	dH = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[286])))
	jE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(jE)+76))
	if dI == dE {
		goto ct
	}
	jF = m.T0[dI].(func(*base.Module, int32, int32, int32) int32)(m, i, dH, dG)
	a = m.M
	dJ = jF
cu:
	if 0 <= dJ {
		goto cv
	}
	e = i
	f = q
	g = 2080
	goto a
cr:
	jD = m.Env.PyObject_SetAttr(m, i, dz, T)
	a = m.M
	dB = jD
	goto cs
ct:
	jG = m.Env.PyObject_SetAttr(m, i, dH, dG)
	a = m.M
	dJ = jG
	goto cu
cv:
	jH = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[285])))
	jI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if dL == 0 {
		goto cw
	}
	jJ = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, i, dK)
	a = m.M
	s = jJ
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	if s != 0 {
		goto cy
	}
	Q = i
	R = q
	S = 2081
	goto c
cw:
	jK = m.Env.PyObject_GetAttr(m, i, dK)
	a = m.M
	s = jK
	goto cx
cy:
	jL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jM = m.G25
	jN = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[283])))
	if jL != jM {
		goto cz
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bK&1 == 0 {
		goto cA
	}
	dM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dM {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dM + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	ao = am
cC:
	dR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dR {
		goto av
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dS
	if dS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dT
	jV = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[285])))
	jW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(jW)+76))
	if dV == dT {
		goto cD
	}
	jX = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, i, dU, ao)
	a = m.M
	dW = jX
cE:
	if dW < 0 {
		goto ae
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dX {
		goto aw
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dY
	if dY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	c = i
	j = q
	goto ab
k:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	if an == 0 {
		goto ae
	}
	ao = an
	goto cC
cF:
	dP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if dN != 0 {
		goto cG
	}
	dQ = dP
cH:
	jU = m.Env.PyLong_FromLong(m, dQ|16)
	a = m.M
	an = jU
	goto k
cz:
	jT = m.Env.PyNumber_InPlaceOr(m, s, am)
	a = m.M
	an = jT
	goto k
cA:
	dN = bK & 2
	dO = int32(uint32(bK) >> 3)
	if dO == 1 {
		goto cF
	}
	if dO != 2 {
		goto cI
	}
	mK = int64(*(*uint32)(unsafe.Add(a, uint32(s)+16)))
	mL = int64(*(*uint32)(unsafe.Add(a, uint32(s)+12)))
	ip = mK<<30 | mL
	if dN != 0 {
		goto cJ
	}
	iq = ip
cK:
	jO = m.Env.PyLong_FromLongLong(m, iq|16)
	a = m.M
	an = jO
	goto k
cI:
	jP = m.G25
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+48))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+60))
	jS = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, s, am)
	a = m.M
	an = jS
	goto k
cJ:
	iq = 0 - ip
	goto cK
cG:
	dQ = 0 - dP
	goto cH
cD:
	jY = m.Env.PyObject_SetAttr(m, i, dU, ao)
	a = m.M
	dW = jY
	goto cE
bJ:
	j2 = m.Env.PyObject_GetAttr(m, d, dZ)
	a = m.M
	z = j2
	goto bK
bL:
	d2 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if d2 < 0 {
		e = c
		f = j
		g = d1
		goto a
	}
	d3 = d2
	goto bM
bN:
	kb = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[287])))
	kc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if ea == 0 {
		goto cL
	}
	kd = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, d, d9)
	a = m.M
	A = kd
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	eb = 2089
	if A == 0 {
		e = c
		f = j
		g = eb
		goto a
	}
	kf = m.G23
	if A == kf {
		goto ax
	}
	kg = m.G24
	if A == kg {
		goto ax
	}
	kh = m.G5
	if A != kh {
		goto cN
	}
ax:
	ki = m.G23
	ed = base.B2i32(A == ki)
cO:
	ee = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ee {
		goto ay
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ef
	if ef != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	if ed == 0 {
		goto cP
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eg
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kk
	kl = m.G35
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	aq = Fn11261(m, km, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	if aq != 0 {
		goto cQ
	}
	ae = c
	af = j
	ag = 2090
	goto d
bO:
	bL = 0
	Fn11302(m, ap, bL, bL, bL)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d7 {
		goto az
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d8
	if d8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e = c
	f = j
	g = 2086
	goto a
cL:
	ke = m.Env.PyObject_GetAttr(m, d, d9)
	a = m.M
	A = ke
	goto cM
cN:
	ec = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if ec < 0 {
		e = c
		f = j
		g = eb
		goto a
	}
	ed = ec
	goto cO
cP:
	kn = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[289])))
	ko = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if ek == 0 {
		goto cR
	}
	kp = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, d, ej)
	a = m.M
	U = kp
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	B = 2094
	if U == 0 {
		e = c
		f = j
		g = B
		goto a
	}
	kr = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(U)+4))
	em = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[290])))
	V = m.Env.X_PyType_Lookup(m, el, em)
	a = m.M
	if V == 0 {
		goto cT
	}
	ks = *(*int32)(unsafe.Add(a, uint32(V)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ks)+136))
	if en != 0 {
		goto cU
	}
	eo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eo {
		o = V
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eo + 1
	o = V
aA:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eq
	kt = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(U)+4))
	es = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[291])))
	W = m.Env.X_PyType_Lookup(m, er, es)
	a = m.M
	if W == eq {
		goto cV
	}
	bN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	et = *(*int32)(unsafe.Add(a, uint32(bN)+136))
	if et != 0 {
		goto cW
	}
	eu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eu {
		K = W
		bP = bN
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eu + 1
	K = W
	bP = bN
aB:
	kv = m.G28
	if bP == kv {
		goto cX
	}
	aF = K
	ez = 0
	eA = b + 68
	eB = -2147483648
cY:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ez
	kw = Fn11261(m, aF, eA, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kw
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 == eC {
		goto y
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eD {
		goto y
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eE
	if eE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eF {
		goto aC
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eG
	if eG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aC:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a1 == 0 {
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eH {
		goto aD
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eI
	if eI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eJ {
		goto aE
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = eK
	if eK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aE:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kx = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	bS = kx
cZ:
	X = *(*int32)(unsafe.Add(a, uint32(bS)))
	if X == 0 {
		goto c0
	}
	ky = m.G5
	if X != ky {
		goto c1
	}
c0:
	eL = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if eL != 0 {
		bS = eL
		goto cZ
	}
	bT = 0
	a3 = bT
	F = bT
	G = bT
c2:
	kA = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[292])))
	kB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if eP == 0 {
		goto c3
	}
	kC = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, d, eO)
	a = m.M
	v = kC
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	eQ = 2095
	if v == 0 {
		a7 = eQ
		goto l
	}
	kE = m.G23
	if v == kE {
		goto aF
	}
	kF = m.G24
	if v == kF {
		goto aF
	}
	kG = m.G5
	if v != kG {
		goto c5
	}
aF:
	kH = m.G23
	eT = base.B2i32(v == kH)
c6:
	eU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eU {
		goto aG
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eV
	if eV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eW
	if eT == eW {
		goto aH
	}
	kI = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[274])))
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if eY == 0 {
		goto c7
	}
	kK = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, d, eX)
	a = m.M
	p = kK
c8:
	bV = 2096
	eZ = 0
	if p != 0 {
		goto c9
	}
	k = eZ
	l = 0
	n = bV
b:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hb
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a8 == hb {
		goto A
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hc {
		goto A
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hd
	if hd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
A:
	ac = l
	I = k
	ad = n
g:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = he
	if I == he {
		goto B
	}
	hf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hf {
		goto B
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hg
	if hg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hh
	if ac == hh {
		bb = ad
		goto C
	}
	a9 = ac
	ba = ad
da:
	hi = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hi {
		bb = ba
		goto C
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hj
	if hj != 0 {
		bb = ba
		goto C
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	bb = ba
C:
	hk = m.G1
	Fn11252(m, hk+30442, bb, hk+2891)
	a = m.M
	Fn11253(m, a2, b+100, b+108, b+104)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aw == 0 {
		goto D
	}
	mp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(mp)+64))
	if hl != 0 {
		goto db
	}
	mq = m.Env.PyObject_Call(m, o, aw, int32(0))
	a = m.M
	C = mq
aI:
	hn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hn {
		goto aJ
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ho
	if ho != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	hp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hp {
		goto aK
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hq
	if hq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aK:
	if C == 0 {
		goto D
	}
	mx = m.G23
	if C == mx {
		goto aL
	}
	my = m.G24
	if C == my {
		goto aL
	}
	mz = m.G5
	if C != mz {
		goto dc
	}
aL:
	mA = m.G23
	b8 = base.B2i32(C == mA)
dd:
	hr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hr {
		goto aM
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hs
	if hs != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	if b8 < 0 {
		goto D
	}
	if b8 != 0 {
		goto de
	}
	mC = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11293(m, mC, at, au, av)
	a = m.M
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
D:
	ht = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = a3
	if bc == 0 {
		goto E
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hu {
		goto E
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hv
	if hv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
E:
	if G == 0 {
		goto F
	}
	hw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hw {
		goto F
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hx
	if hx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if F == 0 {
		e = c
		f = j
		g = B
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hy {
		e = c
		f = j
		g = B
		goto a
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hz
	if hz != 0 {
		e = c
		f = j
		g = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = c
	f = j
	g = B
	goto a
cQ:
	bM = 0
	Fn11302(m, aq, bM, bM, bM)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eh {
		goto aN
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ei
	if ei != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e = c
	f = j
	g = 2090
	goto a
cR:
	kq = m.Env.PyObject_GetAttr(m, d, ej)
	a = m.M
	U = kq
	goto cS
e:
	hR = m.G5
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < hS {
		ax = hR
		ay = c
		az = j
		goto T
	}
	hT = m.G5
	*(*int32)(unsafe.Add(a, uint32(hT))) = hS + 1
	ax = hT
	ay = c
	az = j
	goto T
aO:
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	goto e
l:
	ha = 0
	k = ha
	l = ha
	n = a7
	goto b
aP:
	fF = 0
	fG = Fn11426(m, H, aJ)
	a = m.M
	if fF <= fG {
		goto df
	}
	k = H
	l = fF
	n = fv
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ac = aH
	I = fD
	ad = fE
	goto g
aR:
	fD = H
	fE = 2098
	goto aQ
cT:
	ld = m.G4
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	m.Env.PyErr_SetObject(m, le, em)
	a = m.M
	e = c
	f = j
	g = B
	goto a
cU:
	ep = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, V, U, el)
	a = m.M
	if ep == 0 {
		e = c
		f = j
		g = B
		goto a
	}
	o = ep
	goto aA
z:
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fB {
		e = c
		f = j
		g = B
		goto a
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fC
	if fC != 0 {
		e = c
		f = j
		g = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = c
	f = j
	g = B
	goto a
cV:
	lb = m.G4
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	m.Env.PyErr_SetObject(m, lc, es)
	a = m.M
	goto z
cW:
	bO = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, W, U, er)
	a = m.M
	if bO == 0 {
		goto z
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	K = bO
	bP = ku
	goto aB
cX:
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ev {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ev + 1
dg:
	ew = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ew {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ew + 1
dh:
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ex {
		goto aS
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ey
	if ey != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	aF = bQ
	ez = aZ
	eA = b + 64
	eB = 1
	goto cY
c1:
	eM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eM {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eM + 1
di:
	bU = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eN {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eN + 1
dj:
	kz = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	a3 = X
	F = kz
	G = bU
	goto c2
c3:
	kD = m.Env.PyObject_GetAttr(m, d, eO)
	a = m.M
	v = kD
	goto c4
c5:
	eR = 0
	eS = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if eS < eR {
		k = v
		l = eR
		n = eQ
		goto b
	}
	eT = eS
	goto c6
dk:
	fz = *(*int32)(unsafe.Add(a, uint32(p)))
	if fz < 1073741824 {
		goto dl
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	a9 = p
	ba = 2096
	goto da
aH:
	kS = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[274])))
	kT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if fe == 0 {
		goto dm
	}
	kU = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, d, fd)
	a = m.M
	w = kU
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	ff = 2097
	aH = 0
	if w != 0 {
		goto do
	}
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fg
	ac = aH
	I = fg
	ad = ff
	goto g
c7:
	kL = m.Env.PyObject_GetAttr(m, d, eX)
	a = m.M
	p = kL
	goto c8
c9:
	e0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = e0 + 1
dp:
	kM = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[293])))
	kN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if e2 == 0 {
		goto dq
	}
	kO = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, d, e1)
	a = m.M
	Y = kO
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	if Y == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aG = m.Env.PyObject_VectorcallMethod(m, kR, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	e3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e3 {
		goto aT
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e4
	if e4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e5 {
		goto aU
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e6
	if e6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aU:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e8 {
		goto aV
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e9
	if e9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aV:
	fa = 0
	if aG == fa {
		k = e7
		l = fa
		n = bV
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fb {
		goto aW
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fc
	if fc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto aH
dq:
	kP = m.Env.PyObject_GetAttr(m, d, e1)
	a = m.M
	Y = kP
	goto dr
dm:
	kV = m.Env.PyObject_GetAttr(m, d, fd)
	a = m.M
	w = kV
	goto dn
do:
	fh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fh {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fh + 1
ds:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	L = m.Env.PyObject_VectorcallMethod(m, kX, b+64, int32(-2147483647), bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	fi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fi {
		goto G
	}
	bX = fi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		fk = bX
		goto dt
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fj {
		goto G
	}
	fk = fj
dt:
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fl
	if fl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fm
	if L == fm {
		fD = bW
		fE = ff
		goto aQ
	}
	kY = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[296])))
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(kZ)+76))
	if fo == 0 {
		goto du
	}
	k0 = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, c, fn, L)
	a = m.M
	fp = k0
dv:
	fq = 0
	if fq <= fp {
		goto dw
	}
	k = L
	l = fq
	n = 2097
	goto b
du:
	k1 = m.Env.PyObject_SetAttr(m, c, fn, L)
	a = m.M
	fp = k1
	goto dv
dw:
	fr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fr {
		goto aX
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fs
	if fs != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aX:
	k2 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[297])))
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if fu == 0 {
		goto dx
	}
	k4 = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, c, ft)
	a = m.M
	H = k4
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	fv = 2098
	if H == 0 {
		a7 = fv
		goto l
	}
	fw = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[269])))
	bY = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[298])))
	k7 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, k6, bY, k7)
	a = m.M
	if aI == 0 {
		goto dz
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fx {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fx + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = aI
	goto aP
dx:
	k5 = m.Env.PyObject_GetAttr(m, c, ft)
	a = m.M
	H = k5
	goto dy
dz:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto aY
	}
	k8 = m.G17
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_GivenExceptionMatches(m, fy, k9)
	a = m.M
	if la != 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto aR
aY:
	bZ = Fn11271(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bZ
	if bZ != 0 {
		aJ = bZ
		goto aP
	}
	goto aR
dB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
dl:
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fA
	if fA != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
dC:
	k = eZ
	l = p
	n = bV
	goto b
df:
	fH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fH {
		goto aZ
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fI
	if fI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fJ {
		goto a0
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fK
	if fK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a0:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fL
	if fG == fL {
		goto m
	}
	lf = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[299])))
	lg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(lg)+72))
	if fN == 0 {
		goto dD
	}
	lh = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, c, fM)
	a = m.M
	Z = lh
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	if Z != 0 {
		goto dF
	}
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fO
	ac = aH
	I = fO
	ad = 2100
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	f4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f4 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f4 + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f5 = 0
	a4 = m.Env.PyObject_VectorcallMethod(m, lt, b+64, int32(-2147483646), f5)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f6 {
		goto a1
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f7
	if f7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if a4 != 0 {
		goto dH
	}
	k = f5
	l = 0
	n = 2102
	goto b
dD:
	li = m.Env.PyObject_GetAttr(m, c, fM)
	a = m.M
	Z = li
	goto dE
dF:
	fP = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[269])))
	b1 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[301])))
	lk = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, lj, b1, lk)
	a = m.M
	if aK == 0 {
		goto dI
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fQ {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fQ + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	ar = aK
dK:
	fS = 2100
	aa = Fn11494(m, Z, ar, 1)
	a = m.M
	if aa != 0 {
		goto dL
	}
	k = ar
	l = 0
	n = fS
	goto b
dI:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto a2
	}
	ll = m.G17
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_GivenExceptionMatches(m, fR, lm)
	a = m.M
	if ln != 0 {
		goto dM
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	k = b2
	l = b2
	n = 2100
	goto b
a2:
	b3 = Fn11271(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	if b3 != 0 {
		ar = b3
		goto dK
	}
	a7 = 2100
	goto l
dM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
dL:
	fT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fT {
		goto a3
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fU
	if fU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fV {
		goto a4
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fW
	if fW != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a4:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fX
	lo = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[299])))
	lp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(lp)+76))
	if fZ == fX {
		goto dN
	}
	lq = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, c, fY, aa)
	a = m.M
	f0 = lq
dO:
	f1 = 0
	if f0 < f1 {
		k = f1
		l = aa
		n = fS
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f2 {
		goto m
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f3
	if f3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto m
dN:
	lr = m.Env.PyObject_SetAttr(m, c, fY, aa)
	a = m.M
	f0 = lr
	goto dO
dH:
	f8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f8 {
		goto a5
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f9
	if f9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a5:
	lu = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[302])))
	lv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(lv)+76))
	if gb == 0 {
		goto dP
	}
	lw = m.G23
	lx = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, d, ga, lw)
	a = m.M
	gc = lx
dQ:
	aL = 0
	if aL <= gc {
		goto dR
	}
	k = aL
	l = 0
	n = 2103
	goto b
dP:
	ly = m.G23
	lz = m.Env.PyObject_SetAttr(m, d, ga, ly)
	a = m.M
	gc = lz
	goto dQ
dR:
	lA = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[303])))
	lB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if ge == 0 {
		goto dS
	}
	lC = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, d, gd)
	a = m.M
	r = lC
dT:
	b4 = 2105
	if r != 0 {
		goto dU
	}
	k = aL
	l = 0
	n = b4
	goto b
dS:
	lD = m.Env.PyObject_GetAttr(m, d, gd)
	a = m.M
	r = lD
	goto dT
dU:
	lE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	lF = m.G12
	if lE != lF {
		goto dV
	}
	gf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gf <= a5 {
		goto a6
	}
	if a5 <= gf>>1 {
		goto a6
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gg {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gg + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a5 + 1
	lG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(lG+a5<<2))) = c
n:
	gj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gj {
		goto a7
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gk
	if gk != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a7:
	lK = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[304])))
	lL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if gm == 0 {
		goto dX
	}
	lM = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, d, gl)
	a = m.M
	N = lM
dY:
	b5 = 2106
	if N != 0 {
		goto dZ
	}
	k = aL
	l = 0
	n = b5
	goto b
dV:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	a6 = m.Env.PyObject_VectorcallMethod(m, lJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	if a6 != 0 {
		goto d0
	}
	k = 0
	l = r
	n = b4
	goto b
a6:
	lH = m.Env.PyList_Append(m, r, c)
	a = m.M
	if 0 <= lH {
		goto n
	}
	k = 0
	l = r
	n = b4
	goto b
d0:
	gh = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gh {
		goto n
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gi
	if gi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto n
dX:
	lN = m.Env.PyObject_GetAttr(m, d, gl)
	a = m.M
	N = lN
	goto dY
dZ:
	lO = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[306])))
	lP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if gp == 0 {
		goto d1
	}
	lQ = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, c, gn)
	a = m.M
	O = lQ
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	if O == 0 {
		k = aL
		l = N
		n = b5
		goto b
	}
	lS = m.Env.PyObject_SetItem(m, N, O, c)
	a = m.M
	if 0 <= lS {
		goto d3
	}
	k = O
	l = N
	n = b5
	goto b
d1:
	lR = m.Env.PyObject_GetAttr(m, c, gn)
	a = m.M
	O = lR
	goto d2
d3:
	gq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gq {
		goto a8
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gr
	if gr != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a8:
	gs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gs {
		goto a9
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gt
	if gt != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a9:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gu
	lT = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[274])))
	lU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if gw == gu {
		goto d4
	}
	lV = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, d, gv)
	a = m.M
	t = lV
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	if t != 0 {
		goto d6
	}
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gx
	ac = aH
	I = gx
	ad = 2107
	goto g
d4:
	lW = m.Env.PyObject_GetAttr(m, d, gv)
	a = m.M
	t = lW
	goto d5
d6:
	gy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gy {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gy + 1
d7:
	gz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gz {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gz + 1
d8:
	lX = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lX
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gA = 0
	as = m.Env.PyObject_VectorcallMethod(m, lZ, b+64, int32(-2147483646), gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	gB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gB {
		goto ba
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gC
	if gC != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ba:
	if as == 0 {
		k = gA
		l = t
		n = 2107
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aM = m.Env.PyObject_VectorcallMethod(m, l5, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	gD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gD {
		goto bb
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gE
	if gE != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bb:
	gF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gF {
		goto bc
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gG
	if gG != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bc:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gI {
		goto bd
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gJ
	if gJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aM == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
		ac = aH
		I = gH
		ad = 2107
		goto g
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gK {
		goto be
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gL
	if gL != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
be:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gM
	l6 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[274])))
	l7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if gO == gM {
		goto d9
	}
	l8 = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, d, gN)
	a = m.M
	x = l8
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	b6 = 2108
	if x == 0 {
		a7 = b6
		goto l
	}
	gP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gP {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gP + 1
eb:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gQ
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	P = m.Env.PyObject_VectorcallMethod(m, mb, b+64, int32(-2147483647), gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	gR = *(*int32)(unsafe.Add(a, uint32(x)))
	if gR < 1073741824 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
H:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gV
	if P != 0 {
		goto ed
	}
	k = 0
	l = gV
	n = b6
	goto b
d9:
	l9 = m.Env.PyObject_GetAttr(m, d, gN)
	a = m.M
	x = l9
	goto ea
ec:
	b7 = gR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 == 0 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gT = b7
ef:
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gU
	if gU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto H
ee:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gS {
		goto H
	}
	gT = gS
	goto ef
ed:
	mc = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[293])))
	md = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(md)+76))
	if gX == 0 {
		goto eg
	}
	me = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, d, gW, P)
	a = m.M
	gY = me
eh:
	gZ = 0
	if gY < gZ {
		k = P
		l = gZ
		n = b6
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g0 {
		goto bf
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g1
	if g1 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bf:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g2
	Fn11230(m, G)
	a = m.M
	Fn11230(m, a3)
	a = m.M
	Fn11230(m, F)
	a = m.M
	mg = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[309])))
	mh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(mh)+64))
	if g4 != 0 {
		goto ei
	}
	mi = m.Env.PyObject_Call(m, o, g3, int32(0))
	a = m.M
	ab = mi
I:
	g6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g6 {
		goto bg
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g7
	if g7 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bg:
	if ab == 0 {
		e = c
		f = j
		g = B
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g8 {
		goto e
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g9
	if g9 != 0 {
		goto e
	}
	hQ = ab
	goto aO
eg:
	mf = m.Env.PyObject_SetAttr(m, d, gW, P)
	a = m.M
	gY = mf
	goto eh
ei:
	mj = m.G1
	mk = m.Env.Py_EnterRecursiveCall(m, mj+10679)
	a = m.M
	if mk != 0 {
		ab = g2
		goto I
	}
	g5 = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, o, g3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g5 != 0 {
		ab = g5
		goto I
	}
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml != 0 {
		goto ej
	}
	mm = m.G1
	mn = m.G16
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	m.Env.PyErr_SetString(m, mo, mm+42561)
	a = m.M
ej:
	ab = 0
	goto I
de:
	if at == 0 {
		goto J
	}
	hA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hA {
		goto J
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hB
	if hB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
J:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hC
	if au == hC {
		goto K
	}
	hD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hD {
		goto K
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hE
	if hE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hF
	if av == hF {
		goto L
	}
	hG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hG {
		goto L
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hH
	if hH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	hI = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = a3
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hJ
	if bd == hJ {
		goto M
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hK {
		goto M
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hL
	if hL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
M:
	if G == 0 {
		goto N
	}
	hM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hM {
		goto N
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hN
	if hN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if F == 0 {
		goto e
	}
	hO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hO {
		goto e
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hP
	if hP != 0 {
		goto e
	}
	hQ = F
	goto aO
db:
	mr = m.G1
	ms = m.Env.Py_EnterRecursiveCall(m, mr+10679)
	a = m.M
	if ms != 0 {
		goto bh
	}
	hm = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, o, aw, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hm != 0 {
		C = hm
		goto aI
	}
	mt = m.Env.PyErr_Occurred(m)
	a = m.M
	if mt != 0 {
		goto bh
	}
	mu = m.G1
	mv = m.G16
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	m.Env.PyErr_SetString(m, mw, mu+42561)
	a = m.M
bh:
	C = 0
	goto aI
dc:
	mB = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	b8 = mB
	goto dd
}
