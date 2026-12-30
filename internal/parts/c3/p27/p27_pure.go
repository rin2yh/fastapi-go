//go:build !arm64 && !amd64

package p27

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p26"
	"unsafe"
)

func Fn260(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+82227)
	return b
}
func Fn1678(m *base.Module, l0 int32) int32 {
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
	Fn1693(m, eS+14977, c, eS+1498)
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
	m.Env.PyErr_SetString(m, nX, nV+85734)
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
	eZ = m.Env.PyImport_AddModuleRef(m, eY+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[2]))) = eZ
	if eZ == 0 {
		b = dE
		c = 1
		goto a
	}
	e0 = m.G1
	e1 = m.Env.PyImport_AddModuleRef(m, e0+49106)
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
	n0 = m.Env.PyObject_SetAttrString(m, nY, dF+71284, nZ)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dH + 14982
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dH + 38923
	e4 = d + 48
	n2 = m.Env.PyOS_snprintf(m, e4, int32(200), dH+58098, d+e3)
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
	fa = m.Env.PyBytes_FromStringAndSize(m, e9+89434, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[5]))) = fa
	if fa == 0 {
		b = e8
		c = 1
		goto a
	}
	fb = 0
	fc = m.G1
	fd = m.Env.PyUnicode_FromStringAndSize(m, fc+89434, fb)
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
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n5+133840+dK))))
	bR = ff
	c2 = n6 | 65280
	bw = dK + 1
cj:
	if c2&1 == 0 {
		goto ck
	}
	n7 = m.G1
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7+133840+bw))))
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
	od = int32(*(*uint16)(unsafe.Add(a, uint32(oc+133504+c6))))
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
	fi = n9 + 133840 + bw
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
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(oa+133840+bw+2))))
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
	m.Env.PyErr_SetString(m, uZ, uX+57320)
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
	ol = *(*int32)(unsafe.Add(a, uint32(ok+766388+dS)))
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
	fK = Fn1679(m, 0, fJ+619872, cf)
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
	*(*int32)(unsafe.Add(a, uint32(of+766388+c6+156))) = c8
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
	oK = m.Env.PyDict_GetItemString(m, dU, oJ+14982)
	a = m.M
	if oK != 0 {
		goto cz
	}
	fO = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[0])))
	oM = m.Env.PyDict_SetItemString(m, dU, fO+14982, oL)
	a = m.M
	if oM < 0 {
		goto e
	}
cz:
	oN = Fn1680(m)
	a = m.M
	if oN < 0 {
		goto e
	}
	oO = Fn1681(m)
	a = m.M
	if oO < 0 {
		goto e
	}
	oP = Fn1682(m)
	a = m.M
	if oP < 0 {
		goto e
	}
	oQ = Fn1683(m)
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
	bx = Fn1684(m, oS, d+48, oT)
	a = m.M
	if bx == 0 {
		b = bS
		c = 5
		goto a
	}
	fP = 5
	oU = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[25])))
	bT = Fn1685(m, bx, fQ)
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
	o2 = m.G44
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
	u = Fn1686(m, Q)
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
	v = Fn1687(m, u)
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
	t = Fn1688(m, v, u, f0, f0, o4, o5)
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
	o7 = m.Env.PyDict_SetItemString(m, t, o6+71720, Q)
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
	aO = Fn1689(m, cg+619728, pF, pG, pH, pI)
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
	bj = Fn1690(m, v, p4, u, t)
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
	Fn1691(m, E, bj)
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
	ba = Fn1689(m, ch+619744, pT, pU, pV, pW)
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
	bV = Fn1692(m, qa)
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
	w = Fn1686(m, R)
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
	F = Fn1687(m, w)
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
	A = Fn1688(m, F, w, g4, g4, qb, qc)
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
	qe = m.Env.PyDict_SetItemString(m, A, qd+71720, R)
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
	aW = Fn1689(m, cj+619760, qo, qp, qq, qr)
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
	bk = Fn1690(m, F, qA, w, A)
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
	Fn1691(m, ao, bk)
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
	bW = Fn1692(m, qG)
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
	x = Fn1686(m, S)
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
	G = Fn1687(m, x)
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
	B = Fn1688(m, G, x, hA, hA, qH, qI)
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
	qK = m.Env.PyDict_SetItemString(m, B, qJ+71720, S)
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
	aX = Fn1689(m, cl+619776, qU, qV, qW, qX)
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
	bl = Fn1690(m, G, q6, x, B)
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
	Fn1691(m, aq, bl)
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
	bX = Fn1692(m, rc)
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
	ag = Fn1686(m, T)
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
	aL = Fn1687(m, ag)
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
	aj = Fn1688(m, aL, ag, h7, h7, rd, re)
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
	rg = m.Env.PyDict_SetItemString(m, aj, rf+71720, T)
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
	Fn1691(m, bb, bq)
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
	b1 = Fn1692(m, sK)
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
	Fn1691(m, bo, bp)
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
	b0 = Fn1692(m, se)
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
	aY = Fn1689(m, cn+619792, rq, rr, rs, rt)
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
	bn = Fn1690(m, aL, rC, ag, aj)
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
	Fn1691(m, bm, bn)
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
	bY = Fn1692(m, rI)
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
	ah = Fn1686(m, H)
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
	aM = Fn1687(m, ah)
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
	ak = Fn1688(m, aM, ah, iF, iF, rJ, rK)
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
	rM = m.Env.PyDict_SetItemString(m, ak, rL+71720, H)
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
	aZ = Fn1689(m, cp+619808, rW, rX, rY, rZ)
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
	bp = Fn1690(m, aM, r8, ah, ak)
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
	U = Fn1686(m, I)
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
	au = Fn1687(m, U)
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
	ai = Fn1688(m, au, U, jk, jk, sf, sg)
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
	si = m.Env.PyDict_SetItemString(m, ai, sh+71720, I)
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
	a1 = Fn1689(m, cs+619824, ss, st, su, sv)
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
	bq = Fn1690(m, au, sE, U, ai)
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
	y = Fn1686(m, V)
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
	J = Fn1687(m, y)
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
	C = Fn1688(m, J, y, jV, jV, sL, sM)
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
	sO = m.Env.PyDict_SetItemString(m, C, sN+71720, V)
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
	a2 = Fn1689(m, cu+619840, sY, sZ, s0, s1)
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
	br = Fn1690(m, J, ta, y, C)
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
	Fn1691(m, av, br)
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
	b3 = Fn1692(m, tg)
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
	z = Fn1686(m, W)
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
	K = Fn1687(m, z)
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
	D = Fn1688(m, K, z, ks, ks, th, ti)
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
	tk = m.Env.PyDict_SetItemString(m, D, tj+71720, W)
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
	a3 = Fn1689(m, cw+619856, tu, tv, tw, tx)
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
	bs = Fn1690(m, K, tG, z, D)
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
	Fn1691(m, ax, bs)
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
	tL = m.G53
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
	az = Fn1686(m, L)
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
	a4 = Fn1687(m, az)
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
	bc = Fn1688(m, a4, az, kZ, kZ, tN, kX)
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
	tP = m.Env.PyDict_SetItemString(m, bc, tO+71720, L)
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
	by = Fn1690(m, a4, tR, az, bc)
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
	tW = m.G53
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
	aA = Fn1686(m, N)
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
	a5 = Fn1687(m, aA)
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
	bd = Fn1688(m, a5, aA, li, li, tY, tZ)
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
	t1 = m.Env.PyDict_SetItemString(m, bd, t0+71720, N)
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
	bz = Fn1690(m, a5, t3, aA, bd)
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
	t8 = m.G52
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
	aB = Fn1686(m, O)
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
	a6 = Fn1687(m, aB)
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
	be = Fn1688(m, a6, aB, lA, lA, ua, ub)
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
	ud = m.Env.PyDict_SetItemString(m, be, uc+71720, O)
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
	bA = Fn1690(m, a6, uf, aB, be)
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
	b4 = Fn1692(m, ul)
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
	aC = Fn1686(m, X)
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
	a7 = Fn1687(m, aC)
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
	bf = Fn1688(m, a7, aC, lU, lU, um, un)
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
	up = m.Env.PyDict_SetItemString(m, bf, uo+71720, X)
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
	bB = Fn1690(m, a7, ur, aC, bf)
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
	b5 = Fn1692(m, ux)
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
	aD = Fn1686(m, Y)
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
	a8 = Fn1687(m, aD)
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
	bg = Fn1688(m, a8, aD, mf, mf, uy, uz)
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
	uB = m.Env.PyDict_SetItemString(m, bg, uA+71720, Y)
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
	bC = Fn1690(m, a8, uD, aD, bg)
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
	b6 = Fn1692(m, uJ)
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
	aE = Fn1686(m, P)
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
	a9 = Fn1687(m, aE)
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
	bh = Fn1688(m, a9, aE, mz, mz, uK, uL)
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
	uN = m.Env.PyDict_SetItemString(m, bh, uM+71720, P)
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
	bD = Fn1690(m, a9, uP, aE, bh)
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
	m.Env.PyErr_SetString(m, u7, u5+14977)
	a = m.M
	goto h
ce:
	nS = 0
	goto cf
}
func Fn5848(m *base.Module, l0 int32) int32 {
	a := m.M
	var kl, e, km, dZ, kn, ko, kp, d0, d1, b4, c0, d2, d3, d4, d5, d6 int32
	var d7, c1, kq, kr, ks, kt, c2, d8, c3, d9, ku, ea, c4, kv, eb, kw int32
	var ec, ed, ee, ef, eg, eh, ei, c5, s, bb, ej, ek, c6, kx, ky, aM int32
	var b5, ay, kz, kA, el, em, kB, en, eo, c7, bc, kC, kD, c8, b6, c9 int32
	var da, b7, b8, db, dc, b9, dd, kE, kF, ep, eq, ca, kG, cb, er, es int32
	var kH, et, eu, de, cc, ev, kI, ew, ex, df, dg, ey, ez, eA, eB, eC int32
	var dh, az, aA, kJ, kK, kL, eD, kM, eE, kN, eF, kO, eG, kP, eH, kQ int32
	var eI, kR, eJ, kS, kT, eK, bd, eL, eM, eN, eO, kU, kV, di, kW, kX int32
	var kY, eP, eQ, eR, eS, eT, eU, eV, kZ, k0, k1, dj, k2, eW, k3, k4 int32
	var k5, dk, k6, k7, k8, k9, dl, la, lb, eX, lc, ld, le, lf, lg, lh int32
	var li, lj, lk, ll, lm, ln, lo, aN, lp, cd, lq, lr, aO, eY, ls, lt int32
	var lu, eZ, e0, e1, lv, lw, aB, e2, lx, e3, aP, e4, ly, lz, lA, e5 int32
	var e6, e7, e8, dm, lB, lC, aQ, e9, lD, lE, lF, fa, fb, ce, lG, lH int32
	var aR, fc, lI, lJ, lK, fd, fe, dn, lL, lM, lN, O, ff, fg, cf, fh int32
	var aS, fi, lO, lP, lQ, fj, fk, aT, fl, lR, lS, lT, fm, fn, fo, fp int32
	var be, lU, lV, lW, lX, i, bf, fq, fr, fs, ft, P, fu, aU, fv, lY int32
	var lZ, l1, fw, fx, aV, fy, l2, l3, l4, fz, fA, aW, fB, l5, l6, l7 int32
	var fC, fD, aX, fE, l8, l9, ma, fF, fG, aY, fH, mb, mc, md, fI, fJ int32
	var fK, fL, do, me, mf, mg, mh, mi, mj, ah, mk, fM, ml, fN, mm, mn int32
	var J, bg, fO, fP, fQ, fR, mo, mp, aZ, fS, dp, fT, fU, fV, fW, fX int32
	var mq, mr, ms, fY, fZ, R, f0, f1, f2, mt, mu, mv, f3, bh, mw, mx int32
	var my, mz, ai, mA, bi, f4, f5, mB, mC, mD, f6, f7, f8, dq, mE, f9 int32
	var mF, f, h, ga, aj, gb, mG, mH, mI, gc, gd, mJ, mK, mL, ge, gf int32
	var mM, mN, mO, gg, gh, mP, mQ, mR, gi, gj, mS, mT, mU, gk, gl, mV int32
	var mW, mX, dr, bj, mY, mZ, m0, m1, t, m2, cg, m3, m4, gm, m5, m6 int32
	var gn, m7, m8, bk, m9, na, nb, gp, nc, nd, gq, gr, gs, gt, n, gu int32
	var bl, gv, ne, nf, ng, gw, gx, nh, ni, nj, gy, gz, nk, nl, nm, ds int32
	var gA, nn, no, np, bm, nq, nr, ns, nt, S, nu, bn, nv, nw, nx, gB int32
	var ny, nz, gC, gD, gE, gF, gG, nA, nB, nC, aC, nD, gH, gI, nE, nF int32
	var nG, gJ, gK, gL, gM, gN, dt, nH, gO, nI, b, T, gP, gQ, gR, nJ int32
	var nK, nL, nM, nN, nO, gS, nP, nQ, gT, gU, gV, gW, j, gX, a0, gY int32
	var nR, nS, nT, gZ, g0, nU, nV, nW, g1, g2, nX, nY, nZ, g3, g4, n0 int32
	var n1, n2, du, bo, n3, n4, n5, n6, u, n7, ch, n8, n9, g5, oa, ob int32
	var g6, oc, od, bp, oe, of, og, g7, oh, oi, g8, g9, ha, hb, o, hc int32
	var bq, hd, oj, ok, ol, he, hf, om, on, oo, hg, hh, op, oq, or, dv int32
	var hi, os, ot, ou, br, ov, ow, ox, oy, U, oz, bs, oA, oB, oC, hj int32
	var oD, oE, hk, hl, hm, hn, K, ho, dw, hp, oF, oG, oH, dx, hq, oI int32
	var oJ, oK, bt, oL, oM, oN, oO, V, oP, bu, oQ, oR, oS, hr, oT, oU int32
	var hs, ht, hu, hv, B, hw, ci, hx, oV, oW, oX, hy, hz, oY, oZ, o0 int32
	var dy, hA, o1, o2, o3, bv, o4, o5, o6, o7, W, o8, bw, o9, pa, pb int32
	var hB, pc, pd, hC, hD, hE, hF, hG, pe, pf, pg, aD, ph, hH, hI, pi int32
	var pj, pk, hJ, hK, hL, hM, pl, pm, a1, k, hN, hO, hP, cj, l, ck int32
	var hQ, hR, hS, C, cl, cm, cn, co, hT, hU, pn, g, hV, po, pp, hW int32
	var hX, hY, D, pq, pr, hZ, h0, h1, ps, pt, h2, dz, cp, v, h3, h4 int32
	var pu, pv, pw, h5, h6, px, py, pz, h7, h8, pA, pB, pC, h9, ia, pD int32
	var pE, pF, ib, ic, pG, pH, pI, id, ie, pJ, pK, pL, dA, bx, pM, pN int32
	var pO, pP, w, pQ, pR, dB, pS, pT, ig, pU, pV, ih, ii, pW, pX, by int32
	var pY, pZ, p0, ij, p1, p2, ik, il, im, in, bz, X, io, ip, p3, p4 int32
	var p5, dC, bA, p6, p7, p8, p9, aE, qa, bB, iq, qb, qc, aF, ir, is int32
	var it, iu, iv, qd, qe, qf, iw, qg, qh, ix, iy, iz, iA, a2, E, iB int32
	var iC, qi, qj, qk, iD, iE, ql, qm, qn, dD, iF, qo, qp, qq, bC, qr int32
	var qs, qt, qu, Y, qv, bD, qw, qx, qy, iG, qz, qA, iH, iI, iJ, iK int32
	var dE, Q, iL, iM, qB, qC, qD, iN, iO, qE, qF, qG, iP, iQ, qH, qI int32
	var qJ, dF, bE, qK, qL, qM, qN, Z, qO, bF, qP, qQ, qR, iR, qS, qT int32
	var iS, iT, iU, iV, qU, qV, ak, qW, iW, iX, iY, iZ, qX, qY, qZ, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, L, i8, dG, i9, q0, q1, q2, dH, ja int32
	var q3, q4, q5, bG, q6, q7, q8, q9, al, ra, bH, jb, jc, rb, rc, rd int32
	var jd, je, N, jf, dI, jg, re, rf, rg, jh, ji, rh, ri, rj, dJ, bI int32
	var rk, rl, rm, rn, am, ro, bJ, jj, jk, rp, rq, rr, jl, jm, a3, jn int32
	var jo, rs, rt, ru, jp, jq, p, q, r, dK, bK, bL, bM, jr, cq, aa int32
	var ab, ac, js, dL, aG, jt, cr, cs, ct, cu, cv, cw, ju, ad, ae, af int32
	var x, y, z, A, a4, a5, a6, a7, a8, jv, jw, jx, jy, jz, jA, jB int32
	var jC, jD, jE, jF, jG, cx, cy, cz, cA, cB, cC, dM, F, G, H, I int32
	var jH, jI, jJ, jK, jL, jM, a9, ba, bN, bO, bP, bQ, jN, jO, jP, jQ int32
	var jR, cD, an, ao, ap, jS, jT, jU, jV, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, jW, ag, aq, ar, as, at, au, av, aw, ax, jX, jY, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, jZ, j0, bR, bS, bT, bU, bV, bW, bX, cM, cN int32
	var cO, cP, cQ, cR, cS, j1, j2, bY, bZ, b0, b1, b2, b3, cT, cU, cV int32
	var cW, cX, cY, j3, j4, aH, aI, aJ, aK, aL, j5, j6, j7, j8, j9, ka int32
	var kb, kc, kd, rv, rw, rx, dV, dW, ke, kf, c, d, ry, kg, rz, rA int32
	var dX, kh, cZ, rB, ki, kj, rC, rD, rE, rF, rG, rH, kk, dY int32
	var rI int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ku, mA, m2, nu, nD, n7, oz, oP, o8, ph, pQ, pR, qa, qv, qO, qW
	_, _ = ra, ro
	kl = m.G0
	e = kl - 256
	m.G0 = e
	km = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[90])))
	if dZ == 0 {
		goto aU
	}
	if dZ != l0 {
		goto aV
	}
	dY = 0
P:
	m.G0 = e + 256
	return dY
aU:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d0 + 1
aW:
	d1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[90]))) = l0
	b4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[91]))) = b4
	c0 = 0
	if b4 != 0 {
		goto aX
	}
	c = c0
	d = 1
a:
	ry = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[90])))
	if kg == 0 {
		goto aY
	}
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[91])))
	if c^1|base.B2i32(rA == 0) != 0 {
		cZ = kg
		goto aZ
	}
	dX = m.G1
	Fn5875(m, dX+29833, d, dX+1686)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[90])))
	if kh == 0 {
		goto h
	}
	cZ = kh
aZ:
	rB = m.G1
	*(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[90]))) = 0
	ki = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ki {
		goto h
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kj
	if kj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
h:
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[90])))
	if rH != 0 {
		goto a0
	}
	kk = -1
a1:
	dY = kk
	goto P
aV:
	kn = m.G1
	ko = m.G6
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	m.Env.PyErr_SetString(m, kp, kn+86155)
	a = m.M
	dY = -1
	goto P
aX:
	d2 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < d2 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = d2 + 1
a2:
	d3 = m.G1
	d4 = m.Env.PyImport_AddModuleRef(m, d3+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[92]))) = d4
	if d4 == 0 {
		c = c0
		d = 1
		goto a
	}
	d5 = m.G1
	d6 = m.Env.PyImport_AddModuleRef(m, d5+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[93]))) = d6
	if d6 == 0 {
		c = c0
		d = 1
		goto a
	}
	d7 = 0
	c1 = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[90])))
	kr = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[92])))
	ks = m.Env.PyObject_SetAttrString(m, kq, c1+71284, kr)
	a = m.M
	if !(d7 <= ks) {
		c = d7
		d = 1
		goto a
	}
	kt = m.G7
	c2 = *(*int32)(unsafe.Add(a, uint32(kt)))
	if c2&-65536 == 51314688 {
		goto a3
	}
	d8 = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(c2) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(c2)>>(uint(d8)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c3 + 29838
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c3 + 38923
	d9 = e + 48
	ku = m.Env.PyOS_snprintf(m, d9, int32(200), c3+58098, e+d8)
	a = m.M
	ea = 1
	c4 = 0
	kv = m.Env.PyErr_WarnEx(m, c4, d9, ea)
	a = m.M
	if kv < c4 {
		c = c4
		d = ea
		goto a
	}
a3:
	eb = 0
	kw = m.G1
	ec = m.Env.PyTuple_New(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[94]))) = ec
	if ec == 0 {
		c = eb
		d = 1
		goto a
	}
	ed = 0
	ee = m.G1
	ef = m.Env.PyBytes_FromStringAndSize(m, ee+89434, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[95]))) = ef
	if ef == 0 {
		c = ed
		d = 1
		goto a
	}
	eg = 0
	eh = m.G1
	ei = m.Env.PyUnicode_FromStringAndSize(m, eh+89434, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[96]))) = ei
	if ei == 0 {
		c = eg
		d = 1
		goto a
	}
	c5 = 0
	s = m.Env.PyBytes_FromStringAndSize(m, c5, int32(2453))
	a = m.M
	if s == c5 {
		c = c5
		d = 1
		goto a
	}
	bb = s + 16
	ej = 0
	ek = ej
	c6 = ej
a4:
	kx = m.G1
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(kx+389760+c6))))
	aM = ek
	b5 = ky | 65280
	ay = c6 + 1
a5:
	if b5&1 == 0 {
		goto a6
	}
	kz = m.G1
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(kz+389760+ay))))
	*(*uint8)(unsafe.Add(a, uint32(bb+aM))) = uint8(kA)
	el = 1
	b7 = aM + el
	b8 = ay + el
a7:
	if 2453 <= uint32(b7) {
		goto a8
	}
	if b5&512 == 0 {
		ek = b7
		c6 = b8
		goto a4
	}
	aM = b7
	b5 = int32(uint32(b5) >> 1)
	ay = b8
	goto a5
a8:
	if b8 != 1628 {
		goto a9
	}
	db = 0
	dc = db
	b9 = db
	dd = db
ba:
	kE = m.G1
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(kE+389024+b9))))
	ep = kF & 63
	eq = 0
	ca = m.Env.PyUnicode_DecodeUTF8(m, bb+dc, ep, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ca
	if ca == eq {
		cb = ca
		goto Q
	}
	if uint32(dd) < 40 {
		cb = ca
		goto Q
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cb = kG
Q:
	if cb != 0 {
		goto bb
	}
	er = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < er {
		goto R
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = es
	if es != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	c = 0
	d = 1
	goto a
a6:
	em = ay + 2
	kB = m.G1
	en = kB + 389760 + ay
	eo = int32(*(*int8)(unsafe.Add(a, uint32(en))))
	c7 = eo & 255
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(en+1))))
	if eo <= -1 {
		goto bc
	}
	c8 = em
	b6 = bc
	c9 = c7
S:
	da = b6 + 3
	if da == 0 {
		goto bd
	}
	base.MemoryCopy(m, bb+aM, bb+(aM-(c9+b6))+-3, da)
bd:
	b7 = da + aM
	b8 = c8
	goto a7
bc:
	if !(base.I32_extend8_s(bc) < 0) {
		c8 = em
		b6 = bc & 31
		c9 = bc<<2&384 + c7
		goto S
	}
	kC = m.G1
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(kC+389760+ay+2))))
	c8 = ay + 3
	b6 = kD
	c9 = bc<<7&16256 + c7
	goto S
a9:
	rv = m.G1
	rw = m.G6
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	m.Env.PyErr_SetString(m, rx, rv+57320)
	a = m.M
	dV = 0
	dW = 1
	ke = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ke {
		c = dV
		d = dW
		goto a
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kf
	if kf != 0 {
		c = dV
		d = dW
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = dV
	d = dW
	goto a
be:
	de = et
	cc = -52
bf:
	ev = m.G1
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(ev+389696+cc+52))))
	ew = kI & 127
	ex = m.Env.PyBytes_FromStringAndSize(m, bb+de, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev+803732+cc+1000))) = ex
	if ex != 0 {
		goto bg
	}
	df = 0
	dg = 1
	ey = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ey {
		c = df
		d = dg
		goto a
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ez
	if ez != 0 {
		c = df
		d = dg
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = df
	d = dg
	goto a
bb:
	kH = m.G1
	*(*int32)(unsafe.Add(a, uint32(kH+803732+b9+280))) = cb
	et = dc + ep
	eu = dd + 1
	if eu != 167 {
		dc = et
		b9 = b9 + 4
		dd = eu
		goto ba
	}
	goto be
bh:
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eB {
		goto T
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eC
	if eC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	dh = 280
bi:
	az = 0
	aA = 1
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ+803732+dh)))
	kL = m.Env.PyObject_Hash(m, kK)
	a = m.M
	if kL == -1 {
		c = az
		d = aA
		goto a
	}
	eD = dh + 4
	if eD != 1000 {
		dh = eD
		goto bi
	}
	kM = m.G1
	eE = m.Env.PyLong_FromLong(m, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[97]))) = eE
	if eE == 0 {
		c = az
		d = aA
		goto a
	}
	kN = m.G1
	eF = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[98]))) = eF
	if eF == 0 {
		c = az
		d = aA
		goto a
	}
	kO = m.G1
	eG = m.Env.PyLong_FromLong(m, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[99]))) = eG
	if eG == 0 {
		c = az
		d = aA
		goto a
	}
	kP = m.G1
	eH = m.Env.PyLong_FromLong(m, int32(206))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[100]))) = eH
	if eH == 0 {
		c = az
		d = aA
		goto a
	}
	kQ = m.G1
	eI = m.Env.PyLong_FromLong(m, int32(500))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[101]))) = eI
	if eI == 0 {
		c = az
		d = aA
		goto a
	}
	kR = m.G1
	eJ = m.Env.PyLong_FromLong(m, int32(131072))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[102]))) = eJ
	if eJ == 0 {
		c = az
		d = aA
		goto a
	}
	kS = m.Env.PyErr_Occurred(m)
	a = m.M
	if kS != 0 {
		goto b
	}
	kT = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = kT
	eK = 1
	bd = m.Env.PyTuple_Pack(m, eK, e)
	a = m.M
	if bd == 0 {
		goto bj
	}
	eL = m.G1
	eM = Fn5849(m, 0, eL+680896, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[103]))) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eN {
		di = eM
		goto bk
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eO
	if eO != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bl:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[103])))
	di = kV
bk:
	if di != 0 {
		eP = di
		goto U
	}
bj:
	kW = m.Env.PyErr_Occurred(m)
	a = m.M
	if kW == 0 {
		goto bm
	}
	c = 1
	d = eK
	goto a
bg:
	eA = cc + 4
	if eA != 0 {
		de = de + ew
		cc = eA
		goto bf
	}
	goto bh
b:
	kd = 1
	c = kd
	d = kd
	goto a
U:
	eQ = m.G1
	eR = 0
	eS = Fn5849(m, eP, eQ+680984, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[104]))) = eS
	if eS == eR {
		goto bn
	}
	eT = m.G1
	eU = 0
	eV = Fn5849(m, eU, eT+681004, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[105]))) = eV
	if eV != 0 {
		goto bo
	}
bn:
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ != 0 {
		goto b
	}
bo:
	k0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k0 != 0 {
		goto b
	}
	k1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k1 != 0 {
		goto b
	}
	dj = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[103])))
	eW = Fn5849(m, k2, dj+681568, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[106]))) = eW
	if eW != 0 {
		goto bp
	}
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 != 0 {
		goto b
	}
bp:
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[107])))
	if k5 == 0 {
		goto bq
	}
	dk = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[90])))
	k7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[108])))
	k8 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[109])))
	k9 = m.Env.PyObject_SetAttr(m, k6, k7, k8)
	a = m.M
	if k9 < 0 {
		goto b
	}
bq:
	dl = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dl == 0 {
		goto b
	}
	la = m.G1
	lb = m.Env.PyDict_GetItemString(m, dl, la+29838)
	a = m.M
	if lb != 0 {
		goto br
	}
	eX = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[90])))
	ld = m.Env.PyDict_SetItemString(m, dl, eX+29838, lc)
	a = m.M
	if ld < 0 {
		goto b
	}
br:
	le = Fn5850(m)
	a = m.M
	if le < 0 {
		goto b
	}
	lf = Fn5851(m)
	a = m.M
	if lf < 0 {
		goto b
	}
	lg = Fn5852(m)
	a = m.M
	if lg < 0 {
		goto b
	}
	lh = Fn5853(m)
	a = m.M
	if lh < 0 {
		goto b
	}
	li = Fn5854(m)
	a = m.M
	if li < 0 {
		goto b
	}
	lj = Fn5855(m)
	a = m.M
	if lj < 0 {
		goto b
	}
	lk = Fn5856(m)
	a = m.M
	if lk < 0 {
		goto b
	}
	ll = Fn5857(m)
	a = m.M
	if ll < 0 {
		goto b
	}
	lm = Fn5858(m)
	a = m.M
	if lm < 0 {
		goto b
	}
	ln = Fn5859(m)
	a = m.M
	if ln < 0 {
		goto b
	}
	lo = Fn5860(m)
	a = m.M
	if lo < 0 {
		goto b
	}
	aN = 1
	lp = Fn5861(m)
	a = m.M
	if 0 <= lp {
		goto bs
	}
	c = aN
	d = 1
	goto a
bm:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[103])))
	eP = kY
	goto U
bs:
	cd = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[110])))
	aO = Fn5862(m, lr, cd, cd)
	a = m.M
	if aO == 0 {
		c = aN
		d = 3
		goto a
	}
	eY = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[91])))
	lt = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[110])))
	lu = m.Env.PyDict_SetItem(m, ls, lt, aO)
	a = m.M
	if 0 <= lu {
		goto bt
	}
	an = aO
	ao = 3
	ap = cd
i:
	jS = an
	jT = ao
	jU = ap
	jV = 0
bu:
	dN = 0
	dO = jS
	dP = jT
	dQ = dN
	dR = dN
	dS = jU
	dT = jV
	dU = dN
V:
	jW = 0
	ag = dO
	aq = dP
	ar = dQ
	as = jW
	at = dR
	au = dS
	av = dT
	aw = jW
	ax = dU
k:
	jX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jX {
		goto W
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jY
	if jY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
W:
	if as == 0 {
		bR = aq
		bS = ar
		bT = at
		bU = au
		bV = av
		bW = aw
		bX = ax
		goto u
	}
	cE = aq
	cF = ar
	cG = as
	cH = at
	cI = au
	cJ = av
	cK = aw
	cL = ax
bv:
	jZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jZ {
		bR = cE
		bS = cF
		bT = cH
		bU = cI
		bV = cJ
		bW = cK
		bX = cL
		goto u
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = j0
	if j0 != 0 {
		bR = cE
		bS = cF
		bT = cH
		bU = cI
		bV = cJ
		bW = cK
		bX = cL
		goto u
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	bR = cE
	bS = cF
	bT = cH
	bU = cI
	bV = cJ
	bW = cK
	bX = cL
u:
	if bW == 0 {
		bY = bR
		bZ = bS
		b0 = bT
		b1 = bU
		b2 = bV
		b3 = bX
		goto v
	}
	cM = bR
	cN = bS
	cO = bT
	cP = bU
	cQ = bV
	cR = bW
	cS = bX
bw:
	j1 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < j1 {
		bY = cM
		bZ = cN
		b0 = cO
		b1 = cP
		b2 = cQ
		b3 = cS
		goto v
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = j2
	if j2 != 0 {
		bY = cM
		bZ = cN
		b0 = cO
		b1 = cP
		b2 = cQ
		b3 = cS
		goto v
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	bY = cM
	bZ = cN
	b0 = cO
	b1 = cP
	b2 = cQ
	b3 = cS
v:
	if b0 == 0 {
		aH = bY
		aI = bZ
		aJ = b1
		aK = b2
		aL = b3
		goto w
	}
	cT = bY
	cU = bZ
	cV = b0
	cW = b1
	cX = b2
	cY = b3
bx:
	j3 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < j3 {
		aH = cT
		aI = cU
		aJ = cW
		aK = cX
		aL = cY
		goto w
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = j4
	if j4 != 0 {
		aH = cT
		aI = cU
		aJ = cW
		aK = cX
		aL = cY
		goto w
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	aH = cT
	aI = cU
	aJ = cW
	aK = cX
	aL = cY
w:
	if aI == 0 {
		goto x
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < j5 {
		goto x
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = j6
	if j6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
x:
	if aL == 0 {
		goto y
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < j7 {
		goto y
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = j8
	if j8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
y:
	if aK == 0 {
		goto z
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j9 {
		goto z
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ka
	if ka != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
z:
	if aJ == 0 {
		c = aN
		d = aH
		goto a
	}
	kb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kb {
		c = aN
		d = aH
		goto a
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kc
	if kc != 0 {
		c = aN
		d = aH
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	c = aN
	d = aH
	goto a
bt:
	eZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eZ {
		goto X
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e0
	if e0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
X:
	e1 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[112])))
	aB = Fn5862(m, lw, e+48, 1)
	a = m.M
	if aB == 0 {
		c = 1
		d = 4
		goto a
	}
	e2 = 4
	lx = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[111])))
	aP = Fn5863(m, aB, e3)
	a = m.M
	if aP == 0 {
		an = aB
		ao = e2
		ap = cd
		goto i
	}
	e4 = 0
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[91])))
	lA = m.Env.PyDict_SetItem(m, lz, e3, aP)
	a = m.M
	if lA < e4 {
		cl = aB
		cm = e2
		cn = aP
		co = e4
		goto p
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e5 {
		goto Y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e6
	if e6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Y:
	e7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e7 {
		goto Z
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e8
	if e8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Z:
	dm = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[113])))
	aQ = Fn5862(m, lC, dm, dm)
	a = m.M
	if aQ != 0 {
		goto by
	}
	c = 1
	d = 6
	goto a
aa:
	cD = 0
	ag = jN
	aq = jO
	ar = cD
	as = jP
	at = cD
	au = jQ
	av = jR
	aw = cD
	ax = cD
	goto k
n:
	jN = bN
	jO = bO
	jP = bP
	jQ = bQ
	jR = 0
	goto aa
l:
	an = a9
	ao = ba
	ap = 0
	goto i
ab:
	c = 1
	d = 30
	goto a
ac:
	jM = 0
	dO = jH
	dP = jI
	dQ = jM
	dR = jJ
	dS = jK
	dT = jL
	dU = jM
	goto V
e:
	jH = F
	jI = G
	jJ = H
	jK = I
	jL = 0
	goto ac
q:
	dM = 0
	ag = cx
	aq = cy
	ar = dM
	as = cz
	at = cA
	au = cB
	av = cC
	aw = dM
	ax = dM
	goto k
ad:
	cx = jC
	cy = jD
	cz = jE
	cA = jF
	cB = jG
	cC = 0
	goto q
ae:
	jB = 0
	cE = jv
	cF = jw
	cG = jx
	cH = jy
	cI = jB
	cJ = jB
	cK = jz
	cL = jA
	goto bv
m:
	jv = a4
	jw = a5
	jx = a6
	jy = a7
	jz = a8
	jA = 0
	goto ae
d:
	a4 = x
	a5 = 0
	a6 = y
	a7 = z
	a8 = A
	goto m
f:
	jH = ad
	jI = ae
	jJ = b
	jK = 0
	jL = af
	goto ac
r:
	ju = 0
	ag = ct
	aq = cu
	ar = ju
	as = l
	at = C
	au = cv
	av = cw
	aw = g
	ax = ju
	goto k
s:
	ct = D
	cu = cr
	cv = cs
	cw = 0
	goto r
j:
	jt = 0
	ag = D
	aq = cp
	ar = v
	as = l
	at = C
	au = jt
	av = aG
	aw = g
	ax = jt
	goto k
A:
	cr = dL
	cs = 0
	goto s
g:
	js = 0
	ag = D
	aq = aa
	ar = js
	as = l
	at = C
	au = js
	av = ab
	aw = g
	ax = ac
	goto k
t:
	ct = D
	cu = dE
	cv = Q
	cw = cq
	goto r
o:
	jr = 0
	a4 = bK
	a5 = jr
	a6 = bL
	a7 = jr
	a8 = bM
	goto m
c:
	dK = 0
	cT = p
	cU = q
	cV = r
	cW = dK
	cX = dK
	cY = dK
	goto bx
bz:
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[114])))
	pn = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[115])))
	g = Fn5866(m, C, l, hU, hU, pn)
	a = m.M
	if g != 0 {
		goto bA
	}
	cx = k
	cy = cj
	cz = l
	cA = C
	cB = 0
	cC = hS
	goto q
p:
	jN = cl
	jO = cm
	jP = cn
	jQ = 0
	jR = co
	goto aa
by:
	e9 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[91])))
	lE = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[116])))
	lF = m.Env.PyDict_SetItem(m, lD, lE, aQ)
	a = m.M
	if !(0 <= lF) {
		an = aQ
		ao = 6
		ap = dm
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fa {
		goto af
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fb
	if fb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
af:
	ce = 0
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[117])))
	aR = Fn5862(m, lH, ce, ce)
	a = m.M
	if aR == 0 {
		c = 1
		d = 7
		goto a
	}
	fc = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[91])))
	lJ = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[116])))
	lK = m.Env.PyDict_SetItem(m, lI, lJ, aR)
	a = m.M
	if !(0 <= lK) {
		an = aR
		ao = 7
		ap = ce
		goto i
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fd {
		goto ag
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fe
	if fe != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ag:
	dn = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lL
	lM = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[120])))
	O = Fn5862(m, lN, e+48, 2)
	a = m.M
	if O == 0 {
		c = 1
		d = 9
		goto a
	}
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[119])))
	cf = 9
	fh = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[118])))
	aS = Fn5863(m, O, fh)
	a = m.M
	if aS == 0 {
		an = O
		ao = cf
		ap = ce
		goto i
	}
	fi = 0
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[91])))
	lQ = m.Env.PyDict_SetItem(m, lP, fh, aS)
	a = m.M
	if lQ < fi {
		bN = O
		bO = cf
		bP = aS
		bQ = fi
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fj {
		goto ah
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fk
	if fk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ah:
	aT = Fn5863(m, O, fg)
	a = m.M
	if aT == 0 {
		a9 = O
		ba = cf
		goto l
	}
	fl = 0
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[91])))
	lT = m.Env.PyDict_SetItem(m, lS, fg, aT)
	a = m.M
	if lT < fl {
		cl = O
		cm = cf
		cn = aT
		co = fl
		goto p
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fm {
		goto ai
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fn
	if fn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ai:
	fo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fo {
		goto aj
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fp
	if fp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	be = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = lW
	rI = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = rI
	lX = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[125])))
	i = Fn5862(m, lX, e+48, 5)
	a = m.M
	if i == 0 {
		c = 1
		d = 10
		goto a
	}
	bf = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[126])))
	fr = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[124])))
	fs = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[123])))
	ft = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[122])))
	P = 10
	fu = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[121])))
	aU = Fn5863(m, i, fu)
	a = m.M
	if aU == 0 {
		a9 = i
		ba = P
		goto l
	}
	fv = 0
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[91])))
	l1 = m.Env.PyDict_SetItem(m, lZ, fu, aU)
	a = m.M
	if l1 < fv {
		bN = i
		bO = P
		bP = aU
		bQ = fv
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fw {
		goto ak
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fx
	if fx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ak:
	aV = Fn5863(m, i, ft)
	a = m.M
	if aV == 0 {
		a9 = i
		ba = P
		goto l
	}
	fy = 0
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[91])))
	l4 = m.Env.PyDict_SetItem(m, l3, ft, aV)
	a = m.M
	if l4 < fy {
		bN = i
		bO = P
		bP = aV
		bQ = fy
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fz {
		goto al
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fA
	if fA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
al:
	aW = Fn5863(m, i, fs)
	a = m.M
	if aW == 0 {
		a9 = i
		ba = P
		goto l
	}
	fB = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[91])))
	l7 = m.Env.PyDict_SetItem(m, l6, fs, aW)
	a = m.M
	if l7 < fB {
		bN = i
		bO = P
		bP = aW
		bQ = fB
		goto n
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fC {
		goto am
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fD
	if fD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
am:
	aX = Fn5863(m, i, fr)
	a = m.M
	if aX == 0 {
		a9 = i
		ba = P
		goto l
	}
	fE = 0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[91])))
	ma = m.Env.PyDict_SetItem(m, l9, fr, aX)
	a = m.M
	if ma < fE {
		bN = i
		bO = P
		bP = aX
		bQ = fE
		goto n
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fF {
		goto an
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fG
	if fG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
an:
	aY = Fn5863(m, i, fq)
	a = m.M
	if aY == 0 {
		a9 = i
		ba = P
		goto l
	}
	fH = 0
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[91])))
	md = m.Env.PyDict_SetItem(m, mc, fq, aY)
	a = m.M
	if md < fH {
		cl = i
		cm = P
		cn = aY
		co = fH
		goto p
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fI {
		goto ao
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fJ
	if fJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ao:
	fK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fK {
		goto ap
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fL
	if fL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ap:
	do = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[91])))
	mf = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[127])))
	mg = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[128])))
	mh = m.Env.PyDict_SetItem(m, me, mf, mg)
	a = m.M
	if !(0 <= mh) {
		c = 1
		d = 13
		goto a
	}
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[116])))
	ah = Fn5864(m, mj)
	a = m.M
	if ah == 0 {
		goto ab
	}
	mk = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[129])))
	ml = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if fN == 0 {
		goto bB
	}
	mm = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, ah, fM)
	a = m.M
	J = mm
bC:
	if J != 0 {
		goto bD
	}
	bg = 0
	cM = 30
	cN = bg
	cO = bg
	cP = bg
	cQ = bg
	cR = ah
	cS = bg
	goto bw
bB:
	mn = m.Env.PyObject_GetAttr(m, ah, fM)
	a = m.M
	J = mn
	goto bC
bD:
	fO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fO {
		goto aq
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fP
	if fP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	fQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fQ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fQ + 1
bE:
	fR = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = J
	aZ = m.Env.PyObject_VectorcallMethod(m, mp, e+48, int32(-2147483646), int32(0))
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fS {
		goto B
	}
	dp = fS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dp
	if dp != 0 {
		fU = dp
		goto bF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fT {
		goto B
	}
	fU = fT
bF:
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fV
	if fV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	if aZ == 0 {
		goto ab
	}
	fW = 0
	fX = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[91])))
	mr = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[130])))
	ms = m.Env.PyDict_SetItem(m, mq, mr, aZ)
	a = m.M
	if !(fW <= ms) {
		an = aZ
		ao = 30
		ap = fW
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fY {
		goto ar
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fZ
	if fZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ar:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		c = 1
		d = 33
		goto a
	}
	f0 = 0
	f1 = 33
	f2 = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[132])))
	mu = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[133])))
	mv = m.Env.PyDict_SetItem(m, R, mt, mu)
	a = m.M
	if mv < f0 {
		an = R
		ao = f1
		ap = f0
		goto i
	}
	f3 = 0
	bh = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[134])))
	mx = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[115])))
	my = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[91])))
	mz = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[135])))
	ai = Fn5865(m, bh+680688, f3, mw, mx, my, mz)
	a = m.M
	if ai == 0 {
		jS = R
		jT = f1
		jU = 0
		jV = f3
		goto bu
	}
	mA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = R
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
	if bi == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	f4 = 0
	f5 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[91])))
	mC = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[134])))
	mD = m.Env.PyDict_SetItem(m, mB, mC, ai)
	a = m.M
	if !(f4 <= mD) {
		p = 33
		q = f4
		r = ai
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f6 {
		goto as
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f7
	if f7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
as:
	f8 = 0
	dq = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[94])))
	f9 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[136])))
	mF = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[115])))
	f = Fn5866(m, f8, mE, f9, f9, mF)
	a = m.M
	if f == 0 {
		c = 1
		d = 45
		goto a
	}
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		p = 46
		q = f8
		r = f
		goto c
	}
	ga = 0
	aj = 46
	gb = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[137])))
	mH = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[121])))
	mI = m.Env.PyDict_SetItem(m, h, mG, mH)
	a = m.M
	if mI < ga {
		F = h
		G = aj
		H = f
		I = ga
		goto e
	}
	gc = 0
	gd = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[138])))
	mK = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[139])))
	mL = m.Env.PyDict_SetItem(m, h, mJ, mK)
	a = m.M
	if mL < gc {
		F = h
		G = aj
		H = f
		I = gc
		goto e
	}
	ge = 0
	gf = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[140])))
	mN = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[139])))
	mO = m.Env.PyDict_SetItem(m, h, mM, mN)
	a = m.M
	if mO < ge {
		F = h
		G = aj
		H = f
		I = ge
		goto e
	}
	gg = 0
	gh = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[141])))
	mQ = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[139])))
	mR = m.Env.PyDict_SetItem(m, h, mP, mQ)
	a = m.M
	if mR < gg {
		F = h
		G = aj
		H = f
		I = gg
		goto e
	}
	gi = 0
	gj = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[142])))
	mT = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[143])))
	mU = m.Env.PyDict_SetItem(m, h, mS, mT)
	a = m.M
	if mU < gi {
		F = h
		G = aj
		H = f
		I = gi
		goto e
	}
	gk = 0
	gl = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[132])))
	mW = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[144])))
	mX = m.Env.PyDict_SetItem(m, h, mV, mW)
	a = m.M
	if mX < gk {
		F = h
		G = aj
		H = f
		I = gk
		goto e
	}
	dr = 0
	bj = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[145])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[115])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[91])))
	m1 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[146])))
	t = Fn5865(m, bj+680704, dr, mY, mZ, m0, m1)
	a = m.M
	if t == dr {
		F = h
		G = aj
		H = f
		I = dr
		goto e
	}
	m2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	cg = 0
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[147])))
	gm = m.Env.PyObject_CallObject(m, m4, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = gm
	if gm == cg {
		jC = h
		jD = aj
		jE = t
		jF = f
		jG = cg
		goto ad
	}
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[127])))
	gn = Fn5864(m, m6)
	a = m.M
	if gn == 0 {
		cx = h
		cy = 53
		cz = t
		cA = f
		cB = cg
		cC = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = h
	m7 = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(m7)+8)) = gn
	m8 = m.G2
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = m8 + 3145
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bk + 1
	if bk == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	m9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	na = m.G9
	nb = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[148])))
	if m9 != na {
		goto bG
	}
	nc = m.Env.PyDict_SetItem(m, f, gp, t)
	a = m.M
	gq = nc
bH:
	gr = 0
	if gr <= gq {
		goto bI
	}
	a4 = 46
	a5 = 0
	a6 = t
	a7 = f
	a8 = gr
	goto m
bG:
	nd = m.Env.PyObject_SetItem(m, f, gp, t)
	a = m.M
	gq = nd
	goto bH
bI:
	gs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gs {
		goto at
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gt
	if gt != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		p = 61
		q = 0
		r = f
		goto c
	}
	gu = 0
	bl = 61
	gv = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[149])))
	nf = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[124])))
	ng = m.Env.PyDict_SetItem(m, n, ne, nf)
	a = m.M
	if ng < gu {
		x = bl
		y = n
		z = f
		A = gu
		goto d
	}
	gw = 0
	gx = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[150])))
	ni = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[123])))
	nj = m.Env.PyDict_SetItem(m, n, nh, ni)
	a = m.M
	if nj < gw {
		x = bl
		y = n
		z = f
		A = gw
		goto d
	}
	gy = 0
	gz = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[151])))
	nl = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[126])))
	nm = m.Env.PyDict_SetItem(m, n, nk, nl)
	a = m.M
	if nm < gy {
		x = bl
		y = n
		z = f
		A = gy
		goto d
	}
	ds = 0
	gA = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[132])))
	no = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[144])))
	np = m.Env.PyDict_SetItem(m, n, nn, no)
	a = m.M
	if np < ds {
		x = bl
		y = n
		z = f
		A = ds
		goto d
	}
	bm = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[152])))
	nr = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[115])))
	ns = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[91])))
	nt = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[153])))
	S = Fn5865(m, bm+680720, 8, nq, nr, ns, nt)
	a = m.M
	if S == 0 {
		x = bl
		y = n
		z = f
		A = ds
		goto d
	}
	nu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = n
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bn + 1
	if bn == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	nv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nw = m.G9
	nx = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[154])))
	if nv != nw {
		goto bJ
	}
	ny = m.Env.PyDict_SetItem(m, f, gB, S)
	a = m.M
	gC = ny
bK:
	gD = 0
	if gD <= gC {
		goto bL
	}
	F = S
	G = 61
	H = f
	I = gD
	goto e
bJ:
	nz = m.Env.PyObject_SetItem(m, f, gB, S)
	a = m.M
	gC = nz
	goto bK
bL:
	gE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gE {
		goto au
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gF
	if gF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	gG = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[94])))
	nB = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[136])))
	nC = m.G8
	aC = Fn5868(m, nC, nB, nA, f)
	a = m.M
	if aC == 0 {
		p = 45
		q = 0
		r = f
		goto c
	}
	nD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	gH = 0
	gI = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[91])))
	nF = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[136])))
	nG = m.Env.PyDict_SetItem(m, nE, nF, aC)
	a = m.M
	if !(gH <= nG) {
		F = aC
		G = 45
		H = f
		I = gH
		goto e
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gJ {
		goto av
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gK
	if gK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
av:
	gL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gL {
		goto aw
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gM
	if gM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	gN = 0
	dt = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[94])))
	gO = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[155])))
	nI = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[115])))
	b = Fn5866(m, gN, nH, gO, gO, nI)
	a = m.M
	if b == 0 {
		c = 1
		d = 82
		goto a
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		p = 82
		q = gN
		r = b
		goto c
	}
	gP = 0
	gQ = 82
	gR = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[156])))
	nK = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[157])))
	nL = m.Env.PyDict_SetItem(m, T, nJ, nK)
	a = m.M
	if nL < gP {
		F = T
		G = gQ
		H = b
		I = gP
		goto e
	}
	nM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nN = m.G9
	nO = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[158])))
	if nM != nN {
		goto bM
	}
	nP = m.Env.PyDict_SetItem(m, b, gS, T)
	a = m.M
	gT = nP
bN:
	gU = 0
	if gT < gU {
		ad = T
		ae = gQ
		af = gU
		goto f
	}
	gV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gV {
		goto ax
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gW
	if gW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto bO
	}
	p = 85
	q = 0
	r = b
	goto c
bM:
	nQ = m.Env.PyObject_SetItem(m, b, gS, T)
	a = m.M
	gT = nQ
	goto bN
bO:
	gX = 0
	a0 = 85
	gY = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[137])))
	nS = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[121])))
	nT = m.Env.PyDict_SetItem(m, j, nR, nS)
	a = m.M
	if nT < gX {
		ad = j
		ae = a0
		af = gX
		goto f
	}
	gZ = 0
	g0 = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[138])))
	nV = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[139])))
	nW = m.Env.PyDict_SetItem(m, j, nU, nV)
	a = m.M
	if nW < gZ {
		ad = j
		ae = a0
		af = gZ
		goto f
	}
	g1 = 0
	g2 = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[142])))
	nY = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[143])))
	nZ = m.Env.PyDict_SetItem(m, j, nX, nY)
	a = m.M
	if nZ < g1 {
		ad = j
		ae = a0
		af = g1
		goto f
	}
	g3 = 0
	g4 = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[132])))
	n1 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[144])))
	n2 = m.Env.PyDict_SetItem(m, j, n0, n1)
	a = m.M
	if n2 < g3 {
		ad = j
		ae = a0
		af = g3
		goto f
	}
	du = 0
	bo = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[159])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[115])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[91])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[160])))
	u = Fn5865(m, bo+680736, du, n3, n4, n5, n6)
	a = m.M
	if u == du {
		ad = j
		ae = a0
		af = du
		goto f
	}
	n7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	ch = 0
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[147])))
	g5 = m.Env.PyObject_CallObject(m, n9, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = g5
	if g5 == ch {
		jC = j
		jD = a0
		jE = u
		jF = b
		jG = ch
		goto ad
	}
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[127])))
	g6 = Fn5864(m, ob)
	a = m.M
	if g6 == 0 {
		cx = j
		cy = 90
		cz = u
		cA = b
		cB = ch
		cC = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = j
	oc = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(oc)+8)) = g6
	od = m.G2
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = od + 3146
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
	if bp == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	oe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	of = m.G9
	og = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[148])))
	if oe != of {
		goto bP
	}
	oh = m.Env.PyDict_SetItem(m, b, g7, u)
	a = m.M
	g8 = oh
bQ:
	g9 = 0
	if g9 <= g8 {
		goto bR
	}
	a4 = 85
	a5 = 0
	a6 = u
	a7 = b
	a8 = g9
	goto m
bP:
	oi = m.Env.PyObject_SetItem(m, b, g7, u)
	a = m.M
	g8 = oi
	goto bQ
bR:
	ha = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ha {
		goto ay
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hb
	if hb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		p = 102
		q = 0
		r = b
		goto c
	}
	hc = 0
	bq = 102
	hd = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[149])))
	ok = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[124])))
	ol = m.Env.PyDict_SetItem(m, o, oj, ok)
	a = m.M
	if ol < hc {
		x = bq
		y = o
		z = b
		A = hc
		goto d
	}
	he = 0
	hf = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[150])))
	on = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[123])))
	oo = m.Env.PyDict_SetItem(m, o, om, on)
	a = m.M
	if oo < he {
		x = bq
		y = o
		z = b
		A = he
		goto d
	}
	hg = 0
	hh = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[151])))
	oq = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[126])))
	or = m.Env.PyDict_SetItem(m, o, op, oq)
	a = m.M
	if or < hg {
		x = bq
		y = o
		z = b
		A = hg
		goto d
	}
	dv = 0
	hi = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[132])))
	ot = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[144])))
	ou = m.Env.PyDict_SetItem(m, o, os, ot)
	a = m.M
	if ou < dv {
		x = bq
		y = o
		z = b
		A = dv
		goto d
	}
	br = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[161])))
	ow = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[115])))
	ox = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[91])))
	oy = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[162])))
	U = Fn5865(m, br+680752, 8, ov, ow, ox, oy)
	a = m.M
	if U == 0 {
		x = bq
		y = o
		z = b
		A = dv
		goto d
	}
	oz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = o
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bs + 1
	if bs == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oB = m.G9
	oC = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[154])))
	if oA != oB {
		goto bS
	}
	oD = m.Env.PyDict_SetItem(m, b, hj, U)
	a = m.M
	hk = oD
bT:
	hl = 0
	if hl <= hk {
		goto bU
	}
	F = U
	G = 102
	H = b
	I = hl
	goto e
bS:
	oE = m.Env.PyObject_SetItem(m, b, hj, U)
	a = m.M
	hk = oE
	goto bT
bU:
	hm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hm {
		goto az
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hn
	if hn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
az:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		p = 106
		q = 0
		r = b
		goto c
	}
	ho = 0
	dw = 106
	hp = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[163])))
	oG = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[122])))
	oH = m.Env.PyDict_SetItem(m, K, oF, oG)
	a = m.M
	if oH < ho {
		ad = K
		ae = dw
		af = ho
		goto f
	}
	dx = 0
	hq = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[132])))
	oJ = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[144])))
	oK = m.Env.PyDict_SetItem(m, K, oI, oJ)
	a = m.M
	if oK < dx {
		ad = K
		ae = dw
		af = dx
		goto f
	}
	bt = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[164])))
	oM = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[115])))
	oN = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[91])))
	oO = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[165])))
	V = Fn5865(m, bt+680768, 8, oL, oM, oN, oO)
	a = m.M
	if V == 0 {
		ad = K
		ae = dw
		af = dx
		goto f
	}
	oP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = K
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bu + 1
	if bu == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oR = m.G9
	oS = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[166])))
	if oQ != oR {
		goto bV
	}
	oT = m.Env.PyDict_SetItem(m, b, hr, V)
	a = m.M
	hs = oT
bW:
	ht = 0
	if ht <= hs {
		goto bX
	}
	a4 = 106
	a5 = 0
	a6 = V
	a7 = b
	a8 = ht
	goto m
bV:
	oU = m.Env.PyObject_SetItem(m, b, hr, V)
	a = m.M
	hs = oU
	goto bW
bX:
	hu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hu {
		goto aA
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hv
	if hv != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aA:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		p = 179
		q = 0
		r = b
		goto c
	}
	hw = 0
	ci = 179
	hx = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[167])))
	oW = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[168])))
	oX = m.Env.PyDict_SetItem(m, B, oV, oW)
	a = m.M
	if oX < hw {
		x = ci
		y = B
		z = b
		A = hw
		goto d
	}
	hy = 0
	hz = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[169])))
	oZ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[170])))
	o0 = m.Env.PyDict_SetItem(m, B, oY, oZ)
	a = m.M
	if o0 < hy {
		x = ci
		y = B
		z = b
		A = hy
		goto d
	}
	dy = 0
	hA = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[132])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[168])))
	o3 = m.Env.PyDict_SetItem(m, B, o1, o2)
	a = m.M
	if o3 < dy {
		x = ci
		y = B
		z = b
		A = dy
		goto d
	}
	bv = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[171])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[115])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[91])))
	o7 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[172])))
	W = Fn5865(m, bv+680784, 8, o4, o5, o6, o7)
	a = m.M
	if W == 0 {
		x = ci
		y = B
		z = b
		A = dy
		goto d
	}
	o8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = B
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bw + 1
	if bw == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pa = m.G9
	pb = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[173])))
	if o9 != pa {
		goto bY
	}
	pc = m.Env.PyDict_SetItem(m, b, hB, W)
	a = m.M
	hC = pc
bZ:
	hD = 0
	if hD <= hC {
		goto b0
	}
	F = W
	G = 179
	H = b
	I = hD
	goto e
bY:
	pd = m.Env.PyObject_SetItem(m, b, hB, W)
	a = m.M
	hC = pd
	goto bZ
b0:
	hE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hE {
		goto aB
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hF
	if hF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aB:
	hG = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[94])))
	pf = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[155])))
	pg = m.G8
	aD = Fn5868(m, pg, pf, pe, b)
	a = m.M
	if aD == 0 {
		p = 82
		q = 0
		r = b
		goto c
	}
	ph = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	hH = 0
	hI = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[91])))
	pj = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[155])))
	pk = m.Env.PyDict_SetItem(m, pi, pj, aD)
	a = m.M
	if !(hH <= pk) {
		F = aD
		G = 82
		H = b
		I = hH
		goto e
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hJ {
		goto aC
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hK
	if hK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	hL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hL {
		goto aD
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hM
	if hM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aD:
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[155])))
	a1 = Fn5864(m, pm)
	a = m.M
	if a1 == 0 {
		c = 1
		d = 188
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a1
	k = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if k == 0 {
		p = 188
		q = 0
		r = a1
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hN {
		goto aE
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hO
	if hO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aE:
	hP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hP {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hP + 1
b1:
	cj = 188
	l = Fn5870(m, k)
	a = m.M
	if l == 0 {
		ck = 0
		dO = k
		dP = cj
		dQ = ck
		dR = k
		dS = ck
		dT = ck
		dU = ck
		goto V
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hQ {
		goto aF
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hR
	if hR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aF:
	hS = 0
	C = Fn5871(m, l)
	a = m.M
	if C != 0 {
		goto bz
	}
	cl = k
	cm = cj
	cn = l
	co = hS
	goto p
bA:
	if l == k {
		goto b2
	}
	hV = 0
	po = m.G1
	pp = m.Env.PyDict_SetItemString(m, g, po+71720, k)
	a = m.M
	if pp < hV {
		it = k
		iu = cj
		iv = hV
		goto aG
	}
b2:
	hW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hW {
		goto aH
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hX
	if hX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aH:
	hY = 0
	D = m.Env.PyList_New(m, hY)
	a = m.M
	if D != 0 {
		goto b3
	}
	a4 = 188
	a5 = hY
	a6 = l
	a7 = C
	a8 = g
	goto m
b4:
	qd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qe = m.G9
	qf = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[174])))
	if qd != qe {
		goto b5
	}
	qg = m.Env.PyDict_SetItem(m, g, iw, aF)
	a = m.M
	ix = qg
b6:
	iy = 0
	if ix < iy {
		aa = bz
		ab = iy
		ac = aF
		goto g
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iz {
		goto aI
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iA
	if iA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aI:
	a2 = 212
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		dL = a2
		goto A
	}
	iB = 0
	iC = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[167])))
	qj = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[168])))
	qk = m.Env.PyDict_SetItem(m, E, qi, qj)
	a = m.M
	if qk < iB {
		aa = a2
		ab = iB
		ac = E
		goto g
	}
	iD = 0
	iE = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[169])))
	qm = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[170])))
	qn = m.Env.PyDict_SetItem(m, E, ql, qm)
	a = m.M
	if qn < iD {
		aa = a2
		ab = iD
		ac = E
		goto g
	}
	dD = 0
	iF = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[132])))
	qp = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[168])))
	qq = m.Env.PyDict_SetItem(m, E, qo, qp)
	a = m.M
	if qq < dD {
		aa = a2
		ab = dD
		ac = E
		goto g
	}
	bC = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[175])))
	qs = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[115])))
	qt = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[91])))
	qu = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[176])))
	Y = Fn5865(m, bC+680832, 8, qr, qs, qt, qu)
	a = m.M
	if Y == 0 {
		aa = a2
		ab = dD
		ac = E
		goto g
	}
	qv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = E
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bD + 1
	if bD == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	qw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qx = m.G9
	qy = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[173])))
	if qw != qx {
		goto b7
	}
	qz = m.Env.PyDict_SetItem(m, g, iG, Y)
	a = m.M
	iH = qz
b8:
	iI = 0
	if iI <= iH {
		goto b9
	}
	ct = D
	cu = a2
	cv = Y
	cw = iI
	goto r
aG:
	ct = it
	cu = iu
	cv = 0
	cw = iv
	goto r
b3:
	pq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pr = m.G9
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[177])))
	h1 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[156])))
	if pq != pr {
		goto ca
	}
	ps = m.Env.PyDict_SetItem(m, g, h1, h0)
	a = m.M
	h2 = ps
cb:
	dz = 0
	if dz <= h2 {
		goto cc
	}
	cr = 189
	cs = dz
	goto s
ca:
	pt = m.Env.PyObject_SetItem(m, g, h1, h0)
	a = m.M
	h2 = pt
	goto cb
cc:
	cp = 191
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		cr = cp
		cs = dz
		goto s
	}
	h3 = 0
	h4 = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[137])))
	pv = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[121])))
	pw = m.Env.PyDict_SetItem(m, v, pu, pv)
	a = m.M
	if pw < h3 {
		aG = h3
		goto j
	}
	h5 = 0
	h6 = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[138])))
	py = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[139])))
	pz = m.Env.PyDict_SetItem(m, v, px, py)
	a = m.M
	if pz < h5 {
		aG = h5
		goto j
	}
	h7 = 0
	h8 = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[140])))
	pB = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[139])))
	pC = m.Env.PyDict_SetItem(m, v, pA, pB)
	a = m.M
	if pC < h7 {
		aG = h7
		goto j
	}
	h9 = 0
	ia = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[141])))
	pE = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[139])))
	pF = m.Env.PyDict_SetItem(m, v, pD, pE)
	a = m.M
	if pF < h9 {
		aG = h9
		goto j
	}
	ib = 0
	ic = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[142])))
	pH = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[143])))
	pI = m.Env.PyDict_SetItem(m, v, pG, pH)
	a = m.M
	if pI < ib {
		aG = ib
		goto j
	}
	id = 0
	ie = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[132])))
	pK = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[144])))
	pL = m.Env.PyDict_SetItem(m, v, pJ, pK)
	a = m.M
	if pL < id {
		aG = id
		goto j
	}
	dA = 0
	bx = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[178])))
	pN = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[115])))
	pO = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[91])))
	pP = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[179])))
	w = Fn5865(m, bx+680800, dA, pM, pN, pO, pP)
	a = m.M
	if w == dA {
		aG = dA
		goto j
	}
	pQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	pR = m.Env.PyList_Append(m, D, w)
	a = m.M
	dB = 0
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[147])))
	ig = m.Env.PyObject_CallObject(m, pT, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = ig
	if ig == dB {
		ii = cp
		goto cd
	}
	pU = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[127])))
	ih = Fn5864(m, pV)
	a = m.M
	if ih != 0 {
		goto ce
	}
	ii = 198
cd:
	ag = D
	aq = ii
	ar = v
	as = l
	at = C
	au = dB
	av = 0
	aw = g
	ax = w
	goto k
ce:
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = v
	pW = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(pW)+8)) = ih
	pX = m.G2
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = pX + 3147
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = by + 1
	if by == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	pY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pZ = m.G9
	p0 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[148])))
	if pY != pZ {
		goto cf
	}
	p1 = m.Env.PyDict_SetItem(m, g, ij, w)
	a = m.M
	ik = p1
cg:
	il = 0
	if ik < il {
		aa = cp
		ab = il
		ac = w
		goto g
	}
	im = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < im {
		goto aJ
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = in
	if in != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aJ:
	bz = 206
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		dL = bz
		goto A
	}
	io = 0
	ip = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[132])))
	p4 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[180])))
	p5 = m.Env.PyDict_SetItem(m, X, p3, p4)
	a = m.M
	if p5 < io {
		aa = bz
		ab = X
		ac = io
		goto g
	}
	dC = 0
	bA = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[181])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[115])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[91])))
	p9 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[182])))
	aE = Fn5865(m, bA+680816, dC, p6, p7, p8, p9)
	a = m.M
	if aE == dC {
		aa = bz
		ab = X
		ac = dC
		goto g
	}
	qa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = X
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bB + 1
	if bB == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = iq
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aE
	aF = Fn5873(m, qc, e+52, -2147483647)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ir {
		goto aK
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = is
	if is != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	if aF != 0 {
		goto b4
	}
	it = D
	iu = bz
	iv = iq
	goto aG
cf:
	p2 = m.Env.PyObject_SetItem(m, g, ij, w)
	a = m.M
	ik = p2
	goto cg
b5:
	qh = m.Env.PyObject_SetItem(m, g, iw, aF)
	a = m.M
	ix = qh
	goto b6
b7:
	qA = m.Env.PyObject_SetItem(m, g, iG, Y)
	a = m.M
	iH = qA
	goto b8
b9:
	iJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iJ {
		goto aL
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iK
	if iK != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	dE = 219
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		dL = dE
		goto A
	}
	iL = 0
	iM = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[167])))
	qC = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[168])))
	qD = m.Env.PyDict_SetItem(m, Q, qB, qC)
	a = m.M
	if qD < iL {
		cq = iL
		goto t
	}
	iN = 0
	iO = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[169])))
	qF = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[170])))
	qG = m.Env.PyDict_SetItem(m, Q, qE, qF)
	a = m.M
	if qG < iN {
		cq = iN
		goto t
	}
	iP = 0
	iQ = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[132])))
	qI = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[168])))
	qJ = m.Env.PyDict_SetItem(m, Q, qH, qI)
	a = m.M
	if qJ < iP {
		cq = iP
		goto t
	}
	dF = 0
	bE = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[184])))
	qL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[115])))
	qM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[91])))
	qN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[185])))
	Z = Fn5865(m, bE+680848, dF, qK, qL, qM, qN)
	a = m.M
	if Z == dF {
		cq = dF
		goto t
	}
	qO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = Q
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bF {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bF + 1
	if bF == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bF
	if bF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	qP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qQ = m.G9
	qR = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[186])))
	if qP != qQ {
		goto ch
	}
	qS = m.Env.PyDict_SetItem(m, g, iR, Z)
	a = m.M
	iS = qS
ci:
	iT = 0
	if iS < iT {
		aa = dE
		ab = iT
		ac = Z
		goto g
	}
	iU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iU {
		goto aM
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iV
	if iV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aM:
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[114])))
	ak = Fn5868(m, C, qV, l, g)
	a = m.M
	if ak != 0 {
		goto cj
	}
	cr = 188
	cs = 0
	goto s
ch:
	qT = m.Env.PyObject_SetItem(m, g, iR, Z)
	a = m.M
	iS = qT
	goto ci
cj:
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	Fn5874(m, D, ak)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iW {
		goto aN
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iX
	if iX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	iY = 0
	iZ = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[91])))
	qY = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[114])))
	qZ = m.Env.PyDict_SetItem(m, qX, qY, ak)
	a = m.M
	if !(iY <= qZ) {
		jv = 188
		jw = iY
		jx = l
		jy = C
		jz = g
		jA = ak
		goto ae
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < i0 {
		goto aO
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = i1
	if i1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aO:
	i2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i2 {
		goto aP
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i3
	if i3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	i4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i4 {
		goto aQ
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i5
	if i5 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aQ:
	i6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < i6 {
		goto aR
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i7
	if i7 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aR:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		c = 1
		d = 225
		goto a
	}
	i8 = 0
	dG = 225
	i9 = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[163])))
	q1 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[122])))
	q2 = m.Env.PyDict_SetItem(m, L, q0, q1)
	a = m.M
	if q2 < i8 {
		bK = dG
		bL = L
		bM = i8
		goto o
	}
	dH = 0
	ja = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[132])))
	q4 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[111])))
	q5 = m.Env.PyDict_SetItem(m, L, q3, q4)
	a = m.M
	if q5 < dH {
		bK = dG
		bL = L
		bM = dH
		goto o
	}
	bG = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[187])))
	q7 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[115])))
	q8 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[91])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[188])))
	al = Fn5865(m, bG+680864, 8, q6, q7, q8, q9)
	a = m.M
	if al == 0 {
		bK = dG
		bL = L
		bM = dH
		goto o
	}
	ra = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = L
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bH + 1
	if bH == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	jb = 0
	jc = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[91])))
	rc = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[187])))
	rd = m.Env.PyDict_SetItem(m, rb, rc, al)
	a = m.M
	if !(jb <= rd) {
		p = 225
		q = jb
		r = al
		goto c
	}
	jd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jd {
		goto aS
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = je
	if je != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aS:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		c = 1
		d = 229
		goto a
	}
	jf = 0
	dI = 229
	jg = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[189])))
	rf = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[143])))
	rg = m.Env.PyDict_SetItem(m, N, re, rf)
	a = m.M
	if rg < jf {
		p = dI
		q = jf
		r = N
		goto c
	}
	jh = 0
	ji = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[132])))
	ri = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[143])))
	rj = m.Env.PyDict_SetItem(m, N, rh, ri)
	a = m.M
	if rj < jh {
		p = dI
		q = jh
		r = N
		goto c
	}
	dJ = 0
	bI = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[190])))
	rl = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[115])))
	rm = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[91])))
	rn = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[191])))
	am = Fn5865(m, bI+680880, dJ, rk, rl, rm, rn)
	a = m.M
	if am == dJ {
		p = dI
		q = dJ
		r = N
		goto c
	}
	ro = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = N
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ + 1
	if bJ == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	jj = 0
	jk = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[91])))
	rq = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[190])))
	rr = m.Env.PyDict_SetItem(m, rp, rq, am)
	a = m.M
	if !(jj <= rr) {
		bK = 229
		bL = am
		bM = jj
		goto o
	}
	jl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jl {
		goto aT
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jm
	if jm != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aT:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		goto b
	}
	jn = 0
	jo = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[91])))
	rt = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[192])))
	ru = m.Env.PyDict_SetItem(m, rs, rt, a3)
	a = m.M
	if !(jn <= ru) {
		bK = 1
		bL = a3
		bM = jn
		goto o
	}
	jp = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jp {
		goto h
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jq
	if jq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto h
aY:
	rC = m.Env.PyErr_Occurred(m)
	a = m.M
	if rC != 0 {
		goto h
	}
	rD = m.G1
	rE = m.G3
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	m.Env.PyErr_SetString(m, rF, rD+29833)
	a = m.M
	goto h
a0:
	kk = 0
	goto a1
}
func Fn6024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5886(m, l0)
	a = m.M
	goto c
a:
	th = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if th == 0 {
		goto n
	}
	mo = m.G1
	Fn6017(m)
	a = m.M
	Fn5875(m, mo+34051, c, mo+1686)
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
	sp = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[194])))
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
	Fn5896(m, l0+16)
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
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[151])))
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
	k2 = Fn6016(m, l0, bA, b+28)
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
	kO = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[195])))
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
	rY = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[196])))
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
	jM = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[195])))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[197])))
	if jP == rk {
		goto cC
	}
	rm = m.G22
	if jP != rm {
		goto cD
	}
cC:
	rn = Fn6015(m, L, jQ)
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
	Fn5896(m, l0+16)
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
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[151])))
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
	jF = Fn6016(m, l0, by, b+28)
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
	qq = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[91])))
	da = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[119])))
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
	iL = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[195])))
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
	ql = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ql
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qk
	qm = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[198])))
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
	qf = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[91])))
	c7 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[119])))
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
	qa = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = qa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p9
	qb = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[198])))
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
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[173])))
	bt = m.Env.PyObject_VectorcallMethod(m, qd, b+16, int32(-2147483646), an)
	a = m.M
	Fn5847(m, J)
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
	Fn5896(m, l0+16)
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
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[151])))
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
	ia = Fn6016(m, l0, bs, b+28)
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
	hW = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[195])))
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
	pV = m.G11
	if aQ == pV {
		goto aq
	}
	pW = m.G12
	if aQ == pW {
		goto aq
	}
	pX = m.G5
	if aQ != pX {
		goto cW
	}
aq:
	pY = m.G11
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
	Fn5896(m, l0+16)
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
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[151])))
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
	hN = Fn6016(m, l0, bq, b+28)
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
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[199])))
	hi = Fn6027(m, k, pB)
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
	pu = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[167])))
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
	ox = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[200])))
	gb = Fn6027(m, ow, ox)
	a = m.M
	if gb < 0 {
		c = ga
		goto a
	}
	if gb == 0 {
		goto dc
	}
	oy = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[201])))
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
	oC = m.G11
	if j == oC {
		goto aw
	}
	oD = m.G12
	if j == oD {
		goto aw
	}
	oE = m.G5
	if j != oE {
		goto df
	}
aw:
	oF = m.G11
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
	oI = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[200])))
	gj = Fn6027(m, oH, oI)
	a = m.M
	if 0 <= gj {
		goto di
	}
	c = 164
	goto a
s:
	n4 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[202])))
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
	n8 = m.G11
	if g == n8 {
		goto ay
	}
	n9 = m.G12
	if g == n9 {
		goto ay
	}
	oa = m.G5
	if g != oa {
		goto dl
	}
ay:
	ob = m.G11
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
	fO = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[203])))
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
	og = m.G11
	if h == og {
		goto aB
	}
	oh = m.G12
	if h == oh {
		goto aB
	}
	oi = m.G5
	if h != oi {
		goto dp
	}
aB:
	oj = m.G11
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
	fV = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[204])))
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
	oo = m.G11
	if i == oo {
		goto aD
	}
	op = m.G12
	if i == op {
		goto aD
	}
	oq = m.G5
	if i != oq {
		goto dt
	}
aD:
	or = m.G11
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
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[151])))
	f3 = 0
	bk = m.Env.PyObject_VectorcallMethod(m, ou, b+16, int32(-2147483646), f3)
	a = m.M
	Fn5847(m, b3)
	a = m.M
	f4 = 126
	if bk == f3 {
		c = f4
		goto a
	}
	f5 = Fn6016(m, l0, bk, b+28)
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
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[205])))
	fC = Fn6027(m, e, n3)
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
	bj = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[200])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[195])))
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
	mI = m.G11
	if F == mI {
		goto aI
	}
	mJ = m.G12
	if F == mJ {
		goto aI
	}
	mK = m.G5
	if F != mK {
		goto dG
	}
aI:
	mL = m.G11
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
	mu = m.G13
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	m.Env.PyErr_SetString(m, mv, mt+48817)
	a = m.M
	c = dR
	goto a
dL:
	co = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(co)+4))
	mw = m.G9
	mx = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[193])))
	if dS == mw {
		goto dM
	}
	my = m.G22
	if dS != my {
		goto dN
	}
dM:
	mz = Fn6015(m, co, dT)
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
	bg = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[206])))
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
	mE = m.G27
	if cp == mE {
		goto w
	}
	mF = m.G26
	if cp != mF {
		goto dR
	}
	if E == bg {
		goto v
	}
	goto w
dR:
	mG = m.G10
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
	mR = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[207])))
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
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[118])))
	s = Fn5864(m, mU)
	a = m.M
	if s == 0 {
		c = 113
		goto a
	}
	mV = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[195])))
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
	ei = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[197])))
	if eh == mZ {
		goto dV
	}
	m1 = m.G22
	if eh != m1 {
		goto dW
	}
dV:
	m2 = Fn6015(m, G, ei)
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
	ac = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[208])))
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
	Fn5847(m, b0)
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
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[209])))
	eC = m.Env.PySequence_Contains(m, cw, m8)
	a = m.M
	if !(0 <= eC) {
		c = 114
		goto a
	}
	m9 = m.G12
	na = m.G11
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
	eE = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[202])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[210])))
	if eJ == nf {
		goto eb
	}
	nh = m.G22
	if eJ != nh {
		goto ec
	}
eb:
	ni = Fn6015(m, cA, eK)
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
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[100])))
	ae = Fn6025(m, ad, nl)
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
	eN = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[203])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[211])))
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
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[212])))
	t = Fn5910(m, P, nv)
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
	nw = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[214])))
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
	u = Fn6026(m, aG)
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
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[215])))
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
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[216])))
	aH = m.Env.PyObject_VectorcallMethod(m, nB, b+16, int32(-2147483647), fc)
	a = m.M
	Fn5847(m, Q)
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
	nC = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nC
	fh = 0
	nD = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[214])))
	aI = m.Env.PyObject_VectorcallMethod(m, nD, b+16, int32(-2147483646), fh)
	a = m.M
	Fn5847(m, aH)
	a = m.M
	if aI == 0 {
		c = 117
		goto a
	}
	aJ = Fn6026(m, aI)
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
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[218])))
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
	nJ = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[220])))
	v = m.Env.PyObject_VectorcallMethod(m, nK, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn5847(m, b2)
	a = m.M
	if v == 0 {
		c = 118
		goto a
	}
	nL = m.G11
	if v == nL {
		goto a1
	}
	nM = m.G12
	if v == nM {
		goto a1
	}
	nN = m.G5
	if v != nN {
		goto es
	}
a1:
	nO = m.G11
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
	nT = m.G27
	if cJ == nT {
		goto u
	}
	nU = m.G26
	if cJ != nU {
		goto et
	}
	if e == bj {
		goto t
	}
	goto u
et:
	nV = m.G10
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
	nX = m.G11
	if I == nX {
		goto a2
	}
	nY = m.G12
	if I == nY {
		goto a2
	}
	nZ = m.G5
	if I != nZ {
		goto eu
	}
a2:
	n0 = m.G11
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
	Fn5896(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
di:
	if gj == 0 {
		goto c8
	}
	pa = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[211])))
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
	gk = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[201])))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+36))
	oK = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(oK)+76))
	if gl == 0 {
		goto ez
	}
	oL = m.G11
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
	oN = m.G11
	oO = m.Env.PyObject_SetAttr(m, cR, gk, oN)
	a = m.M
	gm = oO
	goto eA
eB:
	oP = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[211])))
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
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[221])))
	gq = Fn5910(m, af, oU)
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
	gt = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[211])))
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
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[222])))
	gv = Fn5910(m, ag, o0)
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
	gA = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[138])))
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
	gD = Fn6028(m, ah, ai)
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
	o6 = m.G11
	if aL == o6 {
		goto a9
	}
	o7 = m.G12
	if aL == o7 {
		goto a9
	}
	o8 = m.G5
	if aL != o8 {
		goto eL
	}
a9:
	o9 = m.G11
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
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[221])))
	gL = Fn5910(m, aj, pf)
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
	gO = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[211])))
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
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[222])))
	cX = Fn5910(m, ak, pl)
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
	al = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[198])))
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
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[173])))
	bm = m.Env.PyObject_VectorcallMethod(m, pq, b+16, int32(-2147483646), al)
	a = m.M
	Fn5847(m, bl)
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
	gY = Fn6016(m, l0, bm, b+28)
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
	Fn5896(m, l0+16)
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
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[151])))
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
	g8 = Fn6016(m, l0, bn, b+28)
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
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[223])))
	hk = Fn6027(m, k, pD)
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
	hz = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[195])))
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
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[151])))
	hr = 0
	bo = m.Env.PyObject_VectorcallMethod(m, pJ, b+16, int32(-2147483646), hr)
	a = m.M
	Fn5847(m, b5)
	a = m.M
	hs = 173
	if bo == hr {
		c = hs
		goto a
	}
	ht = Fn6016(m, l0, bo, b+28)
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
	pG = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[205])))
	hn = Fn6027(m, pF, pG)
	a = m.M
	if 0 <= hn {
		goto eY
	}
	c = 174
	goto a
e4:
	Fn5896(m, l0+16)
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
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	bp = m.Env.PyObject_VectorcallMethod(m, pQ, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn5847(m, aN)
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
	hE = Fn6016(m, l0, bp, b+28)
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
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	br = m.Env.PyObject_VectorcallMethod(m, p5, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn5847(m, aR)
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
	h1 = Fn6016(m, l0, br, b+28)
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
	ip = Fn6016(m, l0, bt, b+28)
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
	Fn5896(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto c
cR:
	iw = m.Env.PyErr_Occurred(m)
	a = m.M
	if iw == 0 {
		goto bq
	}
	qh = m.G15
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_GivenExceptionMatches(m, iw, qi)
	a = m.M
	if qj != 0 {
		goto e6
	}
	c = 139
	goto a
bq:
	ix = Fn5878(m, c7)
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
	iC = Fn6016(m, l0, bv, b+28)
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
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[173])))
	bv = m.Env.PyObject_VectorcallMethod(m, qo, b+16, int32(-2147483646), ao)
	a = m.M
	Fn5847(m, J)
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
	Fn5896(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	goto c
cJ:
	iJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iJ == 0 {
		goto bt
	}
	qs = m.G15
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = m.Env.PyErr_GivenExceptionMatches(m, iJ, qt)
	a = m.M
	if qu != 0 {
		goto fb
	}
	c = 155
	goto a
bt:
	iK = Fn5878(m, da)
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
	iO = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[197])))
	if iN == qz {
		goto fc
	}
	qB = m.G22
	if iN != qB {
		goto fd
	}
fc:
	qC = Fn6015(m, K, iO)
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
	ar = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[208])))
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
	qH = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qH
	qI = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[225])))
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
	jg = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[167])))
	if jf == qJ {
		goto fo
	}
	qL = m.G22
	if jf != qL {
		goto fp
	}
fo:
	qM = Fn6015(m, df, jg)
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
	ji = Fn6029(m, qO, as)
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
	jl = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[156])))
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
	jr = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[195])))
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
	qV = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[226])))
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
	qZ = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[196])))
	q0 = m.Env.PyObject_DelItem(m, qY, qZ)
	a = m.M
	if !(0 <= q0) {
		c = 159
		goto a
	}
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	q3 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[167])))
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
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	bx = m.Env.PyObject_VectorcallMethod(m, rc, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn5847(m, aV)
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
	jw = Fn6016(m, l0, bx, b+28)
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
	aw = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[208])))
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
	rs = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[225])))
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
	kj = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[167])))
	if ki == ru {
		goto fH
	}
	rw = m.G22
	if ki != rw {
		goto fI
	}
fH:
	rx = Fn6015(m, dn, kj)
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
	kk = Fn6029(m, rz, ax)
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
	kn = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[156])))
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
	rG = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[226])))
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
	kr = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[195])))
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
	kt = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[211])))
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
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[227])))
	w = Fn5910(m, az, rR)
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
	rS = m.G11
	if w == rS {
		goto bS
	}
	rT = m.G12
	if w == rT {
		goto bS
	}
	rU = m.G5
	if w != rU {
		goto fU
	}
bS:
	rV = m.G11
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
	sa = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[167])))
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
	r2 = m.G10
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
	r6 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[196])))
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
	sj = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	bz = m.Env.PyObject_VectorcallMethod(m, sj, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn5847(m, aZ)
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
	kT = Fn6016(m, l0, bz, b+28)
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
	lc = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[142])))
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
	f = Fn6030(m, sv, aA)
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
	sw = m.G33
	if lg != sw {
		lh = m.G1
		sx = *(*int32)(unsafe.Add(a, uint32(lg)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = lh + 35917
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = sx
		sy = m.G13
		sz = *(*int32)(unsafe.Add(a, uint32(sy)))
		sA = m.Env.PyErr_Format(m, sz, lh+18399, b)
		a = m.M
		x = 120
		y = 0
		z = f
		goto d
	}
	sB = m.G11
	if f == sB {
		goto bY
	}
	sC = m.G12
	if f == sC {
		goto bY
	}
	sD = m.G5
	if f != sD {
		goto f2
	}
bY:
	sE = m.G11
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
	sF = m.G11
	sG = m.G12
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
	lo = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[204])))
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
	lu = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[202])))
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
	sP = m.G11
	if p == sP {
		goto b1
	}
	sQ = m.G12
	if p == sQ {
		goto b1
	}
	sR = m.G5
	if p != sR {
		goto gc
	}
b1:
	sS = m.G11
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
	lB = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[203])))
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
	sX = m.G11
	if q == sX {
		goto b4
	}
	sY = m.G12
	if q == sY {
		goto b4
	}
	sZ = m.G5
	if q != sZ {
		goto gg
	}
b4:
	s0 = m.G11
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
	lI = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[204])))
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
	s5 = m.G11
	if r == s5 {
		goto b6
	}
	s6 = m.G12
	if r == s6 {
		goto b6
	}
	s7 = m.G5
	if r != s7 {
		goto gk
	}
b6:
	s8 = m.G11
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
	lQ = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[195])))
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
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3
	bB = m.Env.PyObject_VectorcallMethod(m, tf, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn5847(m, a2)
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
	lV = Fn6016(m, l0, bB, b+28)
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
	Fn5896(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
}
func Fn8196(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, k0, b, k1, d0, k2, k3, k4, d1, d2, Z, s, d3, d4, d5, d6 int32
	var d7, d8, at, k5, k6, k7, k8, au, av, d9, k9, aw, la, ea, lb, eb int32
	var ec, ed, ee, ef, eg, eh, ei, l, K, ej, ek, ax, lc, ld, G, aa int32
	var C, le, lf, el, em, lg, en, eo, ay, L, lh, li, az, ab, aA, aB int32
	var ac, ad, aC, ae, aD, aE, lj, lk, ep, eq, af, ll, ag, er, es, lm int32
	var et, eu, ln, aF, ev, lo, ew, lp, ex, ey, ez, aG, lq, lr, ls, eA int32
	var lt, ah, aH, lu, lv, eB, eC, eD, ai, lw, lx, eE, N, eF, eG, eH int32
	var eI, ly, lz, eJ, lA, lB, lC, lD, aI, lE, lF, lG, lH, aJ, lI, lJ int32
	var eK, eL, lK, lL, q, aK, eM, lM, lN, eN, aj, lO, lP, lQ, eO, lR int32
	var aL, j, lS, O, lT, lU, lV, lW, lX, H, eP, eQ, lY, lZ, l1, eR int32
	var eS, eT, aM, l2, l3, l4, l5, eU, aN, l6, l7, l8, l9, eV, aO, ma int32
	var mb, mc, md, eW, aP, me, mf, mg, mh, eX, aQ, mi, mj, mk, ml, eY int32
	var aR, mm, mn, mo, mp, eZ, aS, mq, mr, ms, mt, e0, aT, mu, mv, mw int32
	var mx, e1, aU, my, mz, mA, mB, e2, aV, mC, mD, mE, mF, e3, aW, mG int32
	var mH, mI, mJ, e4, aX, mK, mL, mM, mN, e5, aY, mO, mP, mQ, mR, e6 int32
	var aZ, mS, mT, mU, mV, e7, a0, mW, mX, mY, mZ, e8, a1, m0, m1, m2 int32
	var m3, e9, a2, m4, m5, m6, m7, fa, a3, m8, m9, na, nb, fb, a4, nc int32
	var nd, ne, nf, fc, a5, ng, nh, ni, nj, fd, a6, nk, nl, nm, nn, fe int32
	var a7, no, np, nq, nr, ff, a8, ns, nt, nu, nv, fg, a9, nw, nx, ny int32
	var nz, fh, ba, nA, nB, nC, nD, fi, bb, nE, nF, nG, nH, fj, bc, nI int32
	var nJ, nK, nL, fk, bd, nM, nN, nO, nP, fl, be, nQ, nR, nS, nT, fm int32
	var bf, nU, nV, nW, nX, fn, bg, nY, nZ, n0, n1, fo, bh, n2, n3, n4 int32
	var n5, fp, bi, n6, n7, n8, n9, fq, bj, oa, ob, oc, od, fr, bk, oe int32
	var of, og, oh, fs, bl, oi, oj, ok, ol, ft, bm, om, on, oo, op, fu int32
	var bn, oq, or, os, ot, fv, bo, ou, ov, ow, ox, fw, bp, oy, oz, oA int32
	var oB, fx, bq, oC, oD, oE, oF, fy, br, oG, oH, oI, oJ, fz, bs, oK int32
	var oL, oM, oN, fA, bt, oO, oP, oQ, oR, fB, bu, oS, oT, oU, oV, fC int32
	var bv, oW, oX, oY, oZ, fD, bw, o0, o1, o2, o3, fE, bx, o4, o5, o6 int32
	var o7, fF, by, o8, o9, pa, pb, fG, bz, pc, pd, pe, pf, fH, bA, pg int32
	var ph, pi, pj, fI, bB, pk, pl, pm, pn, fJ, bC, po, pp, pq, pr, fK int32
	var bD, ps, pt, pu, pv, fL, bE, pw, px, py, pz, fM, bF, pA, pB, pC int32
	var pD, fN, bG, pE, pF, pG, pH, fO, bH, pI, pJ, pK, pL, fP, bI, pM int32
	var pN, pO, pP, fQ, bJ, pQ, pR, pS, pT, fR, bK, pU, pV, pW, pX, fS int32
	var bL, pY, pZ, p0, p1, fT, bM, p2, p3, p4, p5, fU, bN, p6, p7, p8 int32
	var p9, fV, bO, qa, qb, qc, qd, fW, bP, qe, qf, qg, qh, fX, bQ, qi int32
	var qj, qk, ql, fY, bR, qm, qn, qo, qp, fZ, bS, qq, qr, qs, qt, f0 int32
	var bT, qu, qv, qw, qx, f1, bU, qy, qz, qA, qB, r, qC, t, f2, qD int32
	var f3, qE, qF, qG, qH, qI, f4, f5, f6, f7, f8, u, qJ, qK, qL, f9 int32
	var bV, qM, ga, gb, gc, bW, bX, gd, ge, qN, qO, v, P, qP, qQ, qR int32
	var bY, ak, gf, qS, al, gg, qT, gh, gi, qU, qV, gj, p, qW, qX, qY int32
	var qZ, q0, gk, gl, gm, gn, bZ, q1, gp, gq, gr, b0, q2, gs, gt, gu int32
	var gv, q3, q4, q5, gw, gx, q6, q7, w, q8, gy, q9, gz, ra, rb, b1 int32
	var gA, gB, gC, rc, rd, x, gD, re, gE, rf, gF, rg, rh, I, b2, gG int32
	var gH, J, gI, gJ, ri, am, gK, gL, b3, gM, gN, b4, gO, gP, c, rj int32
	var rk, b5, k, gQ, rl, rm, rn, b6, gR, gS, gT, ro, rp, b7, gU, rq int32
	var rr, rs, b8, gV, gW, gX, rt, ru, b9, gY, rv, rw, rx, ca, gZ, g0 int32
	var g1, ry, rz, cb, g2, rA, rB, rC, cc, g3, g4, g5, rD, rE, cd, g6 int32
	var rF, rG, rH, ce, g7, g8, g9, rI, rJ, cf, ha, rK, rL, rM, cg, hb int32
	var hc, hd, rN, rO, ch, he, rP, rQ, rR, ci, hf, hg, hh, rS, rT, cj int32
	var hi, rU, rV, rW, ck, hj, hk, hl, rX, rY, cl, hm, rZ, r0, r1, cm int32
	var hn, ho, hp, r2, r3, cn, hq, r4, r5, r6, co, hr, hs, ht, r7, r8 int32
	var cp, hu, r9, sa, sb, cq, hv, hw, hx, sc, sd, cr, hy, se, sf, sg int32
	var cs, hz, hA, hB, sh, si, ct, hC, sj, sk, sl, cu, hD, hE, hF, sm int32
	var sn, cv, hG, so, sp, sq, cw, hH, hI, hJ, sr, ss, cx, hK, st, su int32
	var sv, cy, hL, hM, hN, sw, sx, cz, hO, sy, sz, sA, cA, hP, hQ, hR int32
	var sB, sC, cB, hS, sD, sE, sF, cC, hT, hU, hV, sG, sH, cD, hW, sI int32
	var sJ, sK, cE, hX, hY, hZ, sL, sM, cF, h0, sN, sO, sP, cG, h1, h2 int32
	var h3, sQ, sR, cH, h4, sS, sT, sU, cI, h5, h6, h7, sV, sW, cJ, h8 int32
	var sX, sY, sZ, cK, h9, ia, ib, s0, s1, cL, ic, s2, s3, s4, cM, id int32
	var ie, ig, s5, s6, cN, ih, s7, s8, s9, cO, ii, ij, ik, ta, tb, cP int32
	var il, tc, td, te, cQ, im, in, io, tf, tg, cR, ip, th, ti, tj, cS int32
	var iq, ir, is, tk, tl, cT, it, tm, tn, to, cU, iu, iv, iw, tp, tq int32
	var cV, ix, tr, ts, tt, cW, iy, iz, iA, tu, tv, cX, iB, tw, tx, ty int32
	var cY, iC, iD, iE, tz, tA, cZ, iF, tB, tC, tD, c0, iG, iH, iI, tE int32
	var tF, c1, iJ, tG, tH, tI, c2, iK, iL, iM, tJ, tK, c3, iN, tL, tM int32
	var tN, c4, iO, iP, iQ, tO, tP, c5, iR, tQ, tR, tS, c6, iS, iT, iU int32
	var tT, tU, c7, iV, tV, tW, tX, c8, iW, iX, iY, tY, tZ, c9, iZ, t0 int32
	var t1, t2, da, i0, i1, i2, t3, t4, db, i3, t5, t6, t7, dc, i4, i5 int32
	var i6, t8, t9, dd, i7, ua, ub, uc, de, i8, i9, ja, ud, ue, df, jb int32
	var uf, ug, uh, dg, jc, jd, je, ui, uj, dh, jf, uk, ul, um, di, jg int32
	var jh, ji, un, uo, dj, jj, up, uq, ur, dk, jk, jl, jm, us, ut, dl int32
	var jn, uu, uv, uw, dm, jo, jp, jq, ux, uy, dn, jr, uz, uA, uB, do int32
	var js, jt, ju, uC, uD, dp, jv, uE, uF, uG, dq, jw, jx, jy, uH, uI int32
	var dr, jz, uJ, uK, uL, ds, jA, jB, jC, uM, uN, dt, jD, uO, uP, uQ int32
	var du, jE, jF, jG, uR, uS, dv, jH, uT, uU, uV, dw, jI, jJ, jK, uW int32
	var uX, dx, jL, uY, uZ, u0, dy, jM, jN, jO, u1, u2, dz, jP, u3, u4 int32
	var u5, dA, jQ, jR, jS, u6, u7, dB, jT, u8, u9, va, dC, jU, jV, dD int32
	var jW, vb, vc, vd, jX, jY, n, jZ, dE, j0, ve, vf, vg, dF, j1, vh int32
	var vi, vj, Q, vk, vl, vm, vn, dG, vo, vp, R, j2, j3, vq, vr, vs int32
	var vt, dH, j4, j5, j6, dI, an, j7, j8, vu, vv, vw, j9, dJ, vx, vy int32
	var vz, vA, S, vB, vC, vD, vE, y, vF, dK, ka, dL, kb, kc, dM, kd int32
	var vG, vH, vI, ke, kf, o, kg, dN, kh, vJ, vK, vL, dO, ki, vM, vN int32
	var vO, T, vP, vQ, vR, vS, dP, vT, vU, U, kj, kk, vV, vW, vX, vY int32
	var dQ, kl, km, dR, dS, kn, ko, vZ, v0, v1, dT, kp, kq, kr, ks, kt int32
	var ku, v2, v3, v4, ao, z, A, kv, dU, v5, kw, kx, ky, dV, v6, kz int32
	var kA, d, e, f, kB, kC, D, E, V, kD, kE, F, kF, dW, kG, kH int32
	var kI, v7, v8, v9, dX, kJ, kK, kL, kM, kN, ap, kO, g, h, i, aq int32
	var kP, kQ, B, W, X, ar, kR, kS, kT, kU, wa, kV, wb, wc, dY, kW int32
	var as, wd, kX, kY, we, wf, wg, wh, wi, wj, kZ, dZ int32
	_, _, _, _, _ = k9, qG, vo, vF, vT
	Y = 0
	k0 = m.G0
	b = k0 - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	k1 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[228])))
	if d0 == Y {
		goto aU
	}
	if d0 == l0 {
		dZ = Y
		goto s
	}
	k2 = m.G1
	k3 = m.G6
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	m.Env.PyErr_SetString(m, k4, k2+86721)
	a = m.M
	dZ = -1
s:
	m.G0 = b + 288
	return dZ
aU:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d1 + 1
aV:
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[228]))) = l0
	Z = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[229]))) = Z
	s = 1
	if Z == 0 {
		ap = s
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d3 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = d3 + 1
aW:
	d4 = m.G1
	d5 = m.Env.PyImport_AddModuleRef(m, d4+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[230]))) = d5
	if d5 == 0 {
		ap = s
		goto f
	}
	d6 = m.G1
	d7 = m.Env.PyImport_AddModuleRef(m, d6+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[231]))) = d7
	if d7 == 0 {
		ap = s
		goto f
	}
	d8 = 0
	at = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[228])))
	k6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[230])))
	k7 = m.Env.PyObject_SetAttrString(m, k5, at+71284, k6)
	a = m.M
	if d8 <= k7 {
		goto aX
	}
	g = d8
	h = s
	i = 0
b:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		B = g
		W = h
		X = i
		goto g
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kP {
		B = g
		W = h
		X = i
		goto g
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kQ
	if kQ != 0 {
		B = g
		W = h
		X = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	B = g
	W = h
	X = i
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 0 {
		goto j
	}
	kR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kR {
		goto j
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kS
	if kS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	if B == 0 {
		goto k
	}
	kT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kT {
		goto k
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kU
	if kU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	wa = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[228])))
	if kV == 0 {
		goto aY
	}
	wb = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[229])))
	if X^1|base.B2i32(wc == 0) != 0 {
		as = kV
		goto aZ
	}
	dY = m.G1
	Fn8206(m, dY+35186, W, dY+1932)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[228])))
	if kW == 0 {
		goto c
	}
	as = kW
aZ:
	wd = m.G1
	*(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[228]))) = 0
	kX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kX {
		goto c
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kY
	if kY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
c:
	wi = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[228])))
	if wj != 0 {
		goto a0
	}
	kZ = -1
a1:
	dZ = kZ
	goto s
f:
	kO = 0
	g = kO
	h = ap
	i = kO
	goto b
aX:
	k8 = m.G7
	au = *(*int32)(unsafe.Add(a, uint32(k8)))
	if au&-65536 == 51314688 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(au) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(au)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av + 35191
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 38923
	d9 = b + 80
	k9 = m.Env.PyOS_snprintf(m, d9, int32(200), av+58098, b+32)
	a = m.M
	aw = 0
	la = m.Env.PyErr_WarnEx(m, aw, d9, int32(1))
	a = m.M
	if la < aw {
		kN = aw
		goto t
	}
a2:
	ea = 0
	lb = m.G1
	eb = m.Env.PyTuple_New(m, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[232]))) = eb
	if eb != 0 {
		goto a3
	}
	g = ea
	h = s
	i = 0
	goto b
t:
	g = kN
	h = 1
	i = 0
	goto b
a3:
	ec = 0
	ed = m.G1
	ee = m.Env.PyBytes_FromStringAndSize(m, ed+89434, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[233]))) = ee
	if ee == 0 {
		g = ec
		h = s
		i = 0
		goto b
	}
	ef = 0
	eg = m.G1
	eh = m.Env.PyUnicode_FromStringAndSize(m, eg+89434, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[234]))) = eh
	if eh == 0 {
		g = ef
		h = s
		i = 0
		goto b
	}
	ei = 0
	l = m.Env.PyBytes_FromStringAndSize(m, ei, int32(968))
	a = m.M
	if l == 0 {
		g = ei
		h = s
		i = 0
		goto b
	}
	K = l + 16
	ej = 0
	ek = ej
	ax = ej
a4:
	lc = m.G1
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc+484000+ax))))
	G = ek
	aa = ld | 65280
	C = ax + 1
a5:
	if aa&1 == 0 {
		goto a6
	}
	le = m.G1
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(le+484000+C))))
	*(*uint8)(unsafe.Add(a, uint32(K+G))) = uint8(lf)
	el = 1
	ac = G + el
	ad = C + el
a7:
	if 968 <= uint32(ac) {
		goto a8
	}
	if aa&512 == 0 {
		ek = ac
		ax = ad
		goto a4
	}
	G = ac
	aa = int32(uint32(aa) >> 1)
	C = ad
	goto a5
a8:
	if ad != 763 {
		goto a9
	}
	aC = 0
	ae = aC
	aD = aC
	aE = aC
ba:
	lj = m.G1
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(lj+483392+ae))))
	ep = lk & 31
	eq = 0
	af = m.Env.PyUnicode_DecodeUTF8(m, K+aD, ep, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	if af == eq {
		ag = af
		goto u
	}
	if uint32(aE) < 50 {
		ag = af
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = ll
u:
	if ag != 0 {
		goto bb
	}
	er = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < er {
		goto h
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = es
	if es != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	kN = 0
	goto t
a6:
	em = C + 2
	lg = m.G1
	en = lg + 484000 + C
	eo = int32(*(*int8)(unsafe.Add(a, uint32(en))))
	ay = eo & 255
	L = int32(*(*uint8)(unsafe.Add(a, uint32(en+1))))
	if eo <= -1 {
		goto bc
	}
	az = em
	ab = L
	aA = ay
v:
	aB = ab + 3
	if aB == 0 {
		goto bd
	}
	base.MemoryCopy(m, K+G, K+(G-(aA+ab))+-3, aB)
bd:
	ac = aB + G
	ad = az
	goto a7
bc:
	if !(base.I32_extend8_s(L) < 0) {
		az = em
		ab = L & 31
		aA = L<<2&384 + ay
		goto v
	}
	lh = m.G1
	li = int32(*(*uint8)(unsafe.Add(a, uint32(lh+484000+C+2))))
	az = C + 3
	ab = li
	aA = L<<7&16256 + ay
	goto v
w:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ap = kM
	goto f
a9:
	v7 = m.G1
	v8 = m.G6
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	m.Env.PyErr_SetString(m, v9, v7+57320)
	a = m.M
	dX = 1
	kJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if kJ <= 1073741823 {
		goto be
	}
	g = 0
	h = dX
	i = 0
	goto b
bf:
	ln = m.G1
	aF = K + et
	ev = m.Env.PyBytes_FromStringAndSize(m, aF, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[235]))) = ev
	if ev == 0 {
		goto l
	}
	lo = m.G1
	ew = m.Env.PyBytes_FromStringAndSize(m, aF+15, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[236]))) = ew
	if ew == 0 {
		goto l
	}
	lp = m.G1
	ex = m.Env.PyBytes_FromStringAndSize(m, aF+31, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[237]))) = ex
	if ex == 0 {
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ey {
		goto x
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ez
	if ez != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	aG = 96
bg:
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq+824324+aG)))
	ls = m.Env.PyObject_Hash(m, lr)
	a = m.M
	if ls == -1 {
		goto h
	}
	eA = aG + 4
	if eA != 708 {
		aG = eA
		goto bg
	}
	lt = m.G1
	ah = -71
	aH = lt + 825032
bh:
	if ah != -1 {
		goto bi
	}
	eB = 256
bj:
	eC = m.Env.PyLong_FromLong(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH))) = eC
	if eC == 0 {
		goto h
	}
	eD = ah + 1
	if eD != 0 {
		ah = eD
		aH = aH + 4
		goto bh
	}
	ai = 0
	lw = m.Env.PyErr_Occurred(m)
	a = m.M
	if lw != 0 {
		F = ai
		goto d
	}
	lx = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lx
	eE = 1
	N = m.Env.PyTuple_Pack(m, eE, b+16)
	a = m.M
	if N == 0 {
		goto bk
	}
	eF = m.G1
	eG = Fn8197(m, 0, eF+718864, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[238]))) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eH {
		eJ = eG
		goto bl
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eI
	if eI != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bm:
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[238])))
	eJ = lz
bl:
	if eJ != 0 {
		goto y
	}
bk:
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA == 0 {
		goto y
	}
	g = ai
	h = eE
	i = 1
	goto b
bb:
	lm = m.G1
	*(*int32)(unsafe.Add(a, uint32(lm+824324+ae+96))) = ag
	et = aD + ep
	eu = aE + 1
	if eu != 150 {
		ae = ae + 4
		aD = et
		aE = eu
		goto ba
	}
	goto bf
l:
	dW = 1
	kG = *(*int32)(unsafe.Add(a, uint32(l)))
	if kG <= 1073741823 {
		goto bn
	}
	g = 0
	h = dW
	i = 0
	goto b
bi:
	lu = m.G1
	lv = int32(*(*int8)(unsafe.Add(a, uint32(lu+484768+ah+71))))
	eB = lv
	goto bj
d:
	kF = 1
	g = F
	h = kF
	i = kF
	goto b
y:
	lB = m.Env.PyErr_Occurred(m)
	a = m.M
	if lB != 0 {
		F = ai
		goto d
	}
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[239])))
	if lD == 0 {
		goto z
	}
	aI = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[228])))
	lF = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[240])))
	lG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[241])))
	lH = m.Env.PyObject_SetAttr(m, lE, lF, lG)
	a = m.M
	if 0 <= lH {
		goto z
	}
	ao = 1
m:
	g = 0
	h = ao
	i = 1
	goto b
i:
	V = 0
	if E == V {
		g = V
		h = D
		i = j
		goto b
	}
	kD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kD {
		g = V
		h = D
		i = j
		goto b
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kE
	if kE != 0 {
		g = V
		h = D
		i = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	g = V
	h = D
	i = j
	goto b
a:
	kB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kB {
		D = e
		E = f
		goto i
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kC
	if kC != 0 {
		D = e
		E = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = e
	E = f
	goto i
e:
	kv = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[242])))
	v5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[242]))) = v5
	kw = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < kw {
		goto A
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = kx
	if kx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
A:
	ky = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[243])))
	v6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[243]))) = v6
	kz = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < kz {
		goto B
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = kA
	if kA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
B:
	if r == 0 {
		D = z
		E = A
		goto i
	}
	d = r
	e = z
	f = A
	goto a
z:
	aJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aJ == 0 {
		F = ai
		goto d
	}
	lI = m.G1
	lJ = m.Env.PyDict_GetItemString(m, aJ, lI+35191)
	a = m.M
	if lJ != 0 {
		goto bo
	}
	eK = 0
	eL = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[228])))
	lL = m.Env.PyDict_SetItemString(m, aJ, eL+35191, lK)
	a = m.M
	if lL < eK {
		F = eK
		goto d
	}
bo:
	q = m.G1
	aK = m.G9
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[244]))) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[245]))) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[246]))) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[247]))) = q + 825012
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[248]))) = q + 824988
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[249]))) = q + 824984
	eM = 0
	lM = Fn8198(m)
	a = m.M
	if lM < eM {
		F = eM
		goto d
	}
	lN = m.G1
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[242]))) = eN
	aj = *(*int32)(unsafe.Add(a, uint32(eN)))
	if aj < 1073741824 {
		goto bp
	}
	lO = m.G1
	lP = m.G5
	*(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[243]))) = lP
C:
	aL = 0
	j = 1
	lS = Fn8199(m)
	a = m.M
	if aL <= lS {
		goto bq
	}
	g = aL
	h = 1
	i = j
	goto b
bp:
	lQ = m.G1
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[243]))) = eO
	*(*int32)(unsafe.Add(a, uint32(eO))) = aj + 1
	if aj == 1073741823 {
		goto C
	}
	lR = m.G5
	*(*int32)(unsafe.Add(a, uint32(lR))) = aj + 2
	goto C
bq:
	O = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lX
	H = Fn8200(m, b+80)
	a = m.M
	if H == 0 {
		g = aL
		h = 4
		i = j
		goto b
	}
	eP = 0
	eQ = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[229])))
	lZ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[255])))
	l1 = m.Env.PyDict_SetItem(m, lY, lZ, H)
	a = m.M
	if !(eP <= l1) {
		d = H
		e = 4
		f = eP
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eR {
		goto D
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eS
	if eS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	eT = 0
	aM = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[229])))
	l3 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[256])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[257])))
	l5 = m.Env.PyDict_SetItem(m, l2, l3, l4)
	a = m.M
	if !(eT <= l5) {
		g = eT
		h = 7
		i = j
		goto b
	}
	eU = 0
	aN = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[229])))
	l7 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[258])))
	l8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[259])))
	l9 = m.Env.PyDict_SetItem(m, l6, l7, l8)
	a = m.M
	if !(eU <= l9) {
		g = eU
		h = 8
		i = j
		goto b
	}
	eV = 0
	aO = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[229])))
	mb = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[260])))
	mc = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[261])))
	md = m.Env.PyDict_SetItem(m, ma, mb, mc)
	a = m.M
	if !(eV <= md) {
		g = eV
		h = 9
		i = j
		goto b
	}
	eW = 0
	aP = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[229])))
	mf = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[262])))
	mg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[263])))
	mh = m.Env.PyDict_SetItem(m, me, mf, mg)
	a = m.M
	if !(eW <= mh) {
		g = eW
		h = 10
		i = j
		goto b
	}
	eX = 0
	aQ = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[229])))
	mj = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[264])))
	mk = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[265])))
	ml = m.Env.PyDict_SetItem(m, mi, mj, mk)
	a = m.M
	if !(eX <= ml) {
		g = eX
		h = 11
		i = j
		goto b
	}
	eY = 0
	aR = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[229])))
	mn = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[266])))
	mo = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[267])))
	mp = m.Env.PyDict_SetItem(m, mm, mn, mo)
	a = m.M
	if !(eY <= mp) {
		g = eY
		h = 12
		i = j
		goto b
	}
	eZ = 0
	aS = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[229])))
	mr = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[268])))
	ms = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[269])))
	mt = m.Env.PyDict_SetItem(m, mq, mr, ms)
	a = m.M
	if !(eZ <= mt) {
		g = eZ
		h = 13
		i = j
		goto b
	}
	e0 = 0
	aT = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[229])))
	mv = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[270])))
	mw = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[271])))
	mx = m.Env.PyDict_SetItem(m, mu, mv, mw)
	a = m.M
	if !(e0 <= mx) {
		g = e0
		h = 14
		i = j
		goto b
	}
	e1 = 0
	aU = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[229])))
	mz = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[272])))
	mA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[273])))
	mB = m.Env.PyDict_SetItem(m, my, mz, mA)
	a = m.M
	if !(e1 <= mB) {
		g = e1
		h = 15
		i = j
		goto b
	}
	e2 = 0
	aV = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[229])))
	mD = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[274])))
	mE = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[275])))
	mF = m.Env.PyDict_SetItem(m, mC, mD, mE)
	a = m.M
	if !(e2 <= mF) {
		g = e2
		h = 16
		i = j
		goto b
	}
	e3 = 0
	aW = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[229])))
	mH = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[276])))
	mI = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[277])))
	mJ = m.Env.PyDict_SetItem(m, mG, mH, mI)
	a = m.M
	if !(e3 <= mJ) {
		g = e3
		h = 17
		i = j
		goto b
	}
	e4 = 0
	aX = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[229])))
	mL = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[278])))
	mM = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[279])))
	mN = m.Env.PyDict_SetItem(m, mK, mL, mM)
	a = m.M
	if !(e4 <= mN) {
		g = e4
		h = 18
		i = j
		goto b
	}
	e5 = 0
	aY = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[229])))
	mP = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[280])))
	mQ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[281])))
	mR = m.Env.PyDict_SetItem(m, mO, mP, mQ)
	a = m.M
	if !(e5 <= mR) {
		g = e5
		h = 19
		i = j
		goto b
	}
	e6 = 0
	aZ = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[229])))
	mT = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[282])))
	mU = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[283])))
	mV = m.Env.PyDict_SetItem(m, mS, mT, mU)
	a = m.M
	if !(e6 <= mV) {
		g = e6
		h = 20
		i = j
		goto b
	}
	e7 = 0
	a0 = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[229])))
	mX = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[284])))
	mY = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[285])))
	mZ = m.Env.PyDict_SetItem(m, mW, mX, mY)
	a = m.M
	if !(e7 <= mZ) {
		g = e7
		h = 21
		i = j
		goto b
	}
	e8 = 0
	a1 = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[229])))
	m1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[286])))
	m2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[287])))
	m3 = m.Env.PyDict_SetItem(m, m0, m1, m2)
	a = m.M
	if !(e8 <= m3) {
		g = e8
		h = 22
		i = j
		goto b
	}
	e9 = 0
	a2 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[229])))
	m5 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[288])))
	m6 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[289])))
	m7 = m.Env.PyDict_SetItem(m, m4, m5, m6)
	a = m.M
	if !(e9 <= m7) {
		g = e9
		h = 23
		i = j
		goto b
	}
	fa = 0
	a3 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[229])))
	m9 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[290])))
	na = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[291])))
	nb = m.Env.PyDict_SetItem(m, m8, m9, na)
	a = m.M
	if !(fa <= nb) {
		g = fa
		h = 24
		i = j
		goto b
	}
	fb = 0
	a4 = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[229])))
	nd = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[292])))
	ne = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[293])))
	nf = m.Env.PyDict_SetItem(m, nc, nd, ne)
	a = m.M
	if !(fb <= nf) {
		g = fb
		h = 25
		i = j
		goto b
	}
	fc = 0
	a5 = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[229])))
	nh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[294])))
	ni = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[295])))
	nj = m.Env.PyDict_SetItem(m, ng, nh, ni)
	a = m.M
	if !(fc <= nj) {
		g = fc
		h = 26
		i = j
		goto b
	}
	fd = 0
	a6 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[229])))
	nl = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[296])))
	nm = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[297])))
	nn = m.Env.PyDict_SetItem(m, nk, nl, nm)
	a = m.M
	if !(fd <= nn) {
		g = fd
		h = 27
		i = j
		goto b
	}
	fe = 0
	a7 = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[229])))
	np = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[298])))
	nq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[299])))
	nr = m.Env.PyDict_SetItem(m, no, np, nq)
	a = m.M
	if !(fe <= nr) {
		g = fe
		h = 28
		i = j
		goto b
	}
	ff = 0
	a8 = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[229])))
	nt = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[300])))
	nu = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[301])))
	nv = m.Env.PyDict_SetItem(m, ns, nt, nu)
	a = m.M
	if !(ff <= nv) {
		g = ff
		h = 29
		i = j
		goto b
	}
	fg = 0
	a9 = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[229])))
	nx = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[302])))
	ny = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[303])))
	nz = m.Env.PyDict_SetItem(m, nw, nx, ny)
	a = m.M
	if !(fg <= nz) {
		g = fg
		h = 30
		i = j
		goto b
	}
	fh = 0
	ba = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[229])))
	nB = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[304])))
	nC = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[305])))
	nD = m.Env.PyDict_SetItem(m, nA, nB, nC)
	a = m.M
	if !(fh <= nD) {
		g = fh
		h = 31
		i = j
		goto b
	}
	fi = 0
	bb = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[229])))
	nF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[306])))
	nG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[307])))
	nH = m.Env.PyDict_SetItem(m, nE, nF, nG)
	a = m.M
	if !(fi <= nH) {
		g = fi
		h = 32
		i = j
		goto b
	}
	fj = 0
	bc = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[229])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[308])))
	nK = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[309])))
	nL = m.Env.PyDict_SetItem(m, nI, nJ, nK)
	a = m.M
	if !(fj <= nL) {
		g = fj
		h = 33
		i = j
		goto b
	}
	fk = 0
	bd = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[229])))
	nN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[310])))
	nO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[311])))
	nP = m.Env.PyDict_SetItem(m, nM, nN, nO)
	a = m.M
	if !(fk <= nP) {
		g = fk
		h = 34
		i = j
		goto b
	}
	fl = 0
	be = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[229])))
	nR = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[312])))
	nS = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[313])))
	nT = m.Env.PyDict_SetItem(m, nQ, nR, nS)
	a = m.M
	if !(fl <= nT) {
		g = fl
		h = 35
		i = j
		goto b
	}
	fm = 0
	bf = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[229])))
	nV = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[314])))
	nW = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[315])))
	nX = m.Env.PyDict_SetItem(m, nU, nV, nW)
	a = m.M
	if !(fm <= nX) {
		g = fm
		h = 36
		i = j
		goto b
	}
	fn = 0
	bg = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[229])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[316])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[317])))
	n1 = m.Env.PyDict_SetItem(m, nY, nZ, n0)
	a = m.M
	if !(fn <= n1) {
		g = fn
		h = 37
		i = j
		goto b
	}
	fo = 0
	bh = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[229])))
	n3 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[318])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[319])))
	n5 = m.Env.PyDict_SetItem(m, n2, n3, n4)
	a = m.M
	if !(fo <= n5) {
		g = fo
		h = 38
		i = j
		goto b
	}
	fp = 0
	bi = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[229])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[320])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[321])))
	n9 = m.Env.PyDict_SetItem(m, n6, n7, n8)
	a = m.M
	if !(fp <= n9) {
		g = fp
		h = 39
		i = j
		goto b
	}
	fq = 0
	bj = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[229])))
	ob = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[322])))
	oc = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[323])))
	od = m.Env.PyDict_SetItem(m, oa, ob, oc)
	a = m.M
	if !(fq <= od) {
		g = fq
		h = 40
		i = j
		goto b
	}
	fr = 0
	bk = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[229])))
	of = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[324])))
	og = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[325])))
	oh = m.Env.PyDict_SetItem(m, oe, of, og)
	a = m.M
	if !(fr <= oh) {
		g = fr
		h = 41
		i = j
		goto b
	}
	fs = 0
	bl = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[229])))
	oj = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[326])))
	ok = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[327])))
	ol = m.Env.PyDict_SetItem(m, oi, oj, ok)
	a = m.M
	if !(fs <= ol) {
		g = fs
		h = 42
		i = j
		goto b
	}
	ft = 0
	bm = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[229])))
	on = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[328])))
	oo = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[329])))
	op = m.Env.PyDict_SetItem(m, om, on, oo)
	a = m.M
	if !(ft <= op) {
		g = ft
		h = 43
		i = j
		goto b
	}
	fu = 0
	bn = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[229])))
	or = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[330])))
	os = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[331])))
	ot = m.Env.PyDict_SetItem(m, oq, or, os)
	a = m.M
	if !(fu <= ot) {
		g = fu
		h = 44
		i = j
		goto b
	}
	fv = 0
	bo = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[229])))
	ov = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[332])))
	ow = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[333])))
	ox = m.Env.PyDict_SetItem(m, ou, ov, ow)
	a = m.M
	if !(fv <= ox) {
		g = fv
		h = 45
		i = j
		goto b
	}
	fw = 0
	bp = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[229])))
	oz = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[334])))
	oA = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[335])))
	oB = m.Env.PyDict_SetItem(m, oy, oz, oA)
	a = m.M
	if !(fw <= oB) {
		g = fw
		h = 46
		i = j
		goto b
	}
	fx = 0
	bq = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[229])))
	oD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[336])))
	oE = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[337])))
	oF = m.Env.PyDict_SetItem(m, oC, oD, oE)
	a = m.M
	if !(fx <= oF) {
		g = fx
		h = 47
		i = j
		goto b
	}
	fy = 0
	br = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[229])))
	oH = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[338])))
	oI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[339])))
	oJ = m.Env.PyDict_SetItem(m, oG, oH, oI)
	a = m.M
	if !(fy <= oJ) {
		g = fy
		h = 48
		i = j
		goto b
	}
	fz = 0
	bs = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[229])))
	oL = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[340])))
	oM = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[341])))
	oN = m.Env.PyDict_SetItem(m, oK, oL, oM)
	a = m.M
	if !(fz <= oN) {
		g = fz
		h = 49
		i = j
		goto b
	}
	fA = 0
	bt = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[229])))
	oP = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[342])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[343])))
	oR = m.Env.PyDict_SetItem(m, oO, oP, oQ)
	a = m.M
	if !(fA <= oR) {
		g = fA
		h = 50
		i = j
		goto b
	}
	fB = 0
	bu = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[229])))
	oT = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[344])))
	oU = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[345])))
	oV = m.Env.PyDict_SetItem(m, oS, oT, oU)
	a = m.M
	if !(fB <= oV) {
		g = fB
		h = 51
		i = j
		goto b
	}
	fC = 0
	bv = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[229])))
	oX = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[346])))
	oY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[347])))
	oZ = m.Env.PyDict_SetItem(m, oW, oX, oY)
	a = m.M
	if !(fC <= oZ) {
		g = fC
		h = 52
		i = j
		goto b
	}
	fD = 0
	bw = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[229])))
	o1 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[348])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[349])))
	o3 = m.Env.PyDict_SetItem(m, o0, o1, o2)
	a = m.M
	if !(fD <= o3) {
		g = fD
		h = 53
		i = j
		goto b
	}
	fE = 0
	bx = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[229])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[350])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[351])))
	o7 = m.Env.PyDict_SetItem(m, o4, o5, o6)
	a = m.M
	if !(fE <= o7) {
		g = fE
		h = 54
		i = j
		goto b
	}
	fF = 0
	by = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[229])))
	o9 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[352])))
	pa = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[353])))
	pb = m.Env.PyDict_SetItem(m, o8, o9, pa)
	a = m.M
	if !(fF <= pb) {
		g = fF
		h = 55
		i = j
		goto b
	}
	fG = 0
	bz = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[229])))
	pd = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[354])))
	pe = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[355])))
	pf = m.Env.PyDict_SetItem(m, pc, pd, pe)
	a = m.M
	if !(fG <= pf) {
		g = fG
		h = 56
		i = j
		goto b
	}
	fH = 0
	bA = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[229])))
	ph = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[356])))
	pi = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[357])))
	pj = m.Env.PyDict_SetItem(m, pg, ph, pi)
	a = m.M
	if !(fH <= pj) {
		g = fH
		h = 57
		i = j
		goto b
	}
	fI = 0
	bB = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[229])))
	pl = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[358])))
	pm = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[359])))
	pn = m.Env.PyDict_SetItem(m, pk, pl, pm)
	a = m.M
	if !(fI <= pn) {
		g = fI
		h = 58
		i = j
		goto b
	}
	fJ = 0
	bC = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[229])))
	pp = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[360])))
	pq = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[361])))
	pr = m.Env.PyDict_SetItem(m, po, pp, pq)
	a = m.M
	if !(fJ <= pr) {
		g = fJ
		h = 59
		i = j
		goto b
	}
	fK = 0
	bD = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[229])))
	pt = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[362])))
	pu = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[363])))
	pv = m.Env.PyDict_SetItem(m, ps, pt, pu)
	a = m.M
	if !(fK <= pv) {
		g = fK
		h = 60
		i = j
		goto b
	}
	fL = 0
	bE = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[229])))
	px = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[364])))
	py = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[365])))
	pz = m.Env.PyDict_SetItem(m, pw, px, py)
	a = m.M
	if !(fL <= pz) {
		g = fL
		h = 61
		i = j
		goto b
	}
	fM = 0
	bF = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[229])))
	pB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[366])))
	pC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[367])))
	pD = m.Env.PyDict_SetItem(m, pA, pB, pC)
	a = m.M
	if !(fM <= pD) {
		g = fM
		h = 62
		i = j
		goto b
	}
	fN = 0
	bG = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[229])))
	pF = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[368])))
	pG = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[369])))
	pH = m.Env.PyDict_SetItem(m, pE, pF, pG)
	a = m.M
	if !(fN <= pH) {
		g = fN
		h = 63
		i = j
		goto b
	}
	fO = 0
	bH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[229])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[370])))
	pK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[371])))
	pL = m.Env.PyDict_SetItem(m, pI, pJ, pK)
	a = m.M
	if !(fO <= pL) {
		g = fO
		h = 64
		i = j
		goto b
	}
	fP = 0
	bI = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[229])))
	pN = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[372])))
	pO = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[373])))
	pP = m.Env.PyDict_SetItem(m, pM, pN, pO)
	a = m.M
	if !(fP <= pP) {
		g = fP
		h = 65
		i = j
		goto b
	}
	fQ = 0
	bJ = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[229])))
	pR = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[374])))
	pS = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[375])))
	pT = m.Env.PyDict_SetItem(m, pQ, pR, pS)
	a = m.M
	if !(fQ <= pT) {
		g = fQ
		h = 66
		i = j
		goto b
	}
	fR = 0
	bK = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[229])))
	pV = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[376])))
	pW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[377])))
	pX = m.Env.PyDict_SetItem(m, pU, pV, pW)
	a = m.M
	if !(fR <= pX) {
		g = fR
		h = 67
		i = j
		goto b
	}
	fS = 0
	bL = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[229])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[378])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[379])))
	p1 = m.Env.PyDict_SetItem(m, pY, pZ, p0)
	a = m.M
	if !(fS <= p1) {
		g = fS
		h = 68
		i = j
		goto b
	}
	fT = 0
	bM = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[229])))
	p3 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[380])))
	p4 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[381])))
	p5 = m.Env.PyDict_SetItem(m, p2, p3, p4)
	a = m.M
	if !(fT <= p5) {
		g = fT
		h = 69
		i = j
		goto b
	}
	fU = 0
	bN = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[229])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[382])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[383])))
	p9 = m.Env.PyDict_SetItem(m, p6, p7, p8)
	a = m.M
	if !(fU <= p9) {
		g = fU
		h = 70
		i = j
		goto b
	}
	fV = 0
	bO = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[229])))
	qb = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[384])))
	qc = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[385])))
	qd = m.Env.PyDict_SetItem(m, qa, qb, qc)
	a = m.M
	if !(fV <= qd) {
		g = fV
		h = 71
		i = j
		goto b
	}
	fW = 0
	bP = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[229])))
	qf = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[386])))
	qg = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[387])))
	qh = m.Env.PyDict_SetItem(m, qe, qf, qg)
	a = m.M
	if !(fW <= qh) {
		g = fW
		h = 72
		i = j
		goto b
	}
	fX = 0
	bQ = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[229])))
	qj = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[388])))
	qk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[389])))
	ql = m.Env.PyDict_SetItem(m, qi, qj, qk)
	a = m.M
	if !(fX <= ql) {
		g = fX
		h = 73
		i = j
		goto b
	}
	fY = 0
	bR = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[229])))
	qn = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[390])))
	qo = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[391])))
	qp = m.Env.PyDict_SetItem(m, qm, qn, qo)
	a = m.M
	if !(fY <= qp) {
		g = fY
		h = 75
		i = j
		goto b
	}
	fZ = 0
	bS = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[229])))
	qr = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[392])))
	qs = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[393])))
	qt = m.Env.PyDict_SetItem(m, qq, qr, qs)
	a = m.M
	if !(fZ <= qt) {
		g = fZ
		h = 76
		i = j
		goto b
	}
	f0 = 0
	bT = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[229])))
	qv = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[394])))
	qw = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[395])))
	qx = m.Env.PyDict_SetItem(m, qu, qv, qw)
	a = m.M
	if !(f0 <= qx) {
		g = f0
		h = 77
		i = j
		goto b
	}
	f1 = 0
	bU = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[229])))
	qz = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[396])))
	qA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[397])))
	qB = m.Env.PyDict_SetItem(m, qy, qz, qA)
	a = m.M
	if !(f1 <= qB) {
		g = f1
		h = 79
		i = j
		goto b
	}
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		z = 81
		A = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	qC = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[229])))
	f2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f2 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = f2 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	qD = m.G5
	if t == qD {
		f3 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = f3 + 13808
		qE = m.G4
		qF = *(*int32)(unsafe.Add(a, uint32(qE)))
		qG = m.Env.PyErr_Format(m, qF, f3+89139, b)
		a = m.M
		z = 82
		A = 0
		goto e
	}
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[398])))
	f4 = Fn8201(m, t, qI, b+72, b+68)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f4
	f5 = 82
	if f4 == 0 {
		z = f5
		A = 0
		goto e
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f6 {
		goto E
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f7
	if f7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f8
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f8
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	qK = *(*int32)(unsafe.Add(a, uint32(b)+72))
n:
	qL = Fn8202(m, u, qK, b+76, b+60, b+64, qJ)
	a = m.M
	switch qL + 1 {
	case 0:
		z = f5
		A = u
		goto e
	case 1:
		goto bs
	default:
	}
	f9 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[242])))
	qM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[242]))) = qM
	ga = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ga {
		goto F
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gb
	if gb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
F:
	gc = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[243])))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[243]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gd {
		v = bX
		goto G
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ge
	if ge != 0 {
		v = bX
		goto G
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[243])))
	v = qO
G:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if P < 1073741824 {
		goto bt
	}
	qP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+84))
	ak = qQ
o:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gf
	if ak&16777216 == gf {
		goto n
	}
	qS = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	gg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gg {
		gh = al
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gg + 1
	qT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gh = qT
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gh
	gi = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qU
	qV = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[400])))
	gj = 0
	p = m.Env.PyObject_VectorcallMethod(m, qV, b+80, int32(-2147483646), gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	qW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn8195(m, qW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gj
	if p != 0 {
		goto bv
	}
	z = 83
	A = u
	goto e
bw:
	z = 81
	A = u
	goto e
H:
	ks = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ks {
		goto I
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kt
	if kt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if kr != 0 {
		goto n
	}
	ku = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[243])))
	v3 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[242])))
	v4 = m.Env.PyDict_SetItem(m, r, v2, v3)
	a = m.M
	if v4 == 0 {
		goto n
	}
	goto bw
bs:
	gl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gl {
		goto J
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gm
	if gm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	gn = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[242])))
	q1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[242]))) = q1
	gp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gp {
		goto K
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gq
	if gq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
K:
	gr = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[243])))
	q2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[243]))) = q2
	gs = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gs {
		goto L
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gt
	if gt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
L:
	gu = 0
	gv = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[229])))
	q4 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[250])))
	q5 = m.Env.PyDict_SetItem(m, q3, q4, r)
	a = m.M
	if gu <= q5 {
		goto bx
	}
	d = r
	e = 81
	f = gu
	goto a
bt:
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
	qR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(qR)+84))
	if P == 1073741823 {
		ak = bY
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	if P != 0 {
		ak = bY
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ak = bY
	goto o
bv:
	qX = m.G11
	if p == qX {
		goto M
	}
	qY = m.G12
	if p == qY {
		goto M
	}
	qZ = m.G5
	if p != qZ {
		goto by
	}
M:
	q0 = m.G11
	kr = base.B2i32(p == q0)
	goto H
by:
	gk = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= gk {
		kr = gk
		goto H
	}
	z = 83
	A = u
	goto e
bx:
	gw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gw {
		goto N
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gx
	if gx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[255])))
	w = Fn8203(m, q7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	if w != 0 {
		goto bz
	}
	gD = 0
bA:
	B = gD
	W = 84
	X = 1
	goto g
bB:
	re = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[401])))
	rf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(rf)+72))
	if gF == 0 {
		goto bC
	}
	rg = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, x, gE)
	a = m.M
	I = rg
bD:
	b2 = 84
	if I != 0 {
		goto bE
	}
	g = x
	h = b2
	i = 1
	goto b
bz:
	q8 = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[402])))
	q9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(q9)+72))
	if gz == 0 {
		goto bF
	}
	ra = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, w, gy)
	a = m.M
	b1 = ra
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	if b1 != 0 {
		goto bH
	}
	g = 0
	h = 84
	i = 1
	goto b
bF:
	rb = m.Env.PyObject_GetAttr(m, w, gy)
	a = m.M
	b1 = rb
	goto bG
bH:
	gA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gA {
		goto O
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gB
	if gB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gC
	rc = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[250])))
	x = Fn8203(m, rd)
	a = m.M
	if x != 0 {
		goto bB
	}
	gD = gC
	goto bA
bC:
	rh = m.Env.PyObject_GetAttr(m, x, gE)
	a = m.M
	I = rh
	goto bD
bE:
	gG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gG {
		goto P
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gH
	if gH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = Fn8204(m, I, b+84, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	gI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gI {
		goto Q
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gJ
	if gJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	if J == 0 {
		ao = b2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	ri = *(*int32)(unsafe.Add(a, uint32(b)+60))
	am = Fn8204(m, ri, b+84, -2147483647)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gK {
		goto R
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gL
	if gL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gM = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gM {
		goto S
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gN
	if gN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
S:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	if am == 0 {
		g = b4
		h = b2
		i = 1
		goto b
	}
	gO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gO {
		goto T
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gP
	if gP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	c = m.Env.X_PyDict_NewPresized(m, int32(48))
	a = m.M
	if c == 0 {
		g = b4
		h = 87
		i = 1
		goto b
	}
	rj = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[364])))
	b5 = Fn8203(m, rk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b5
	k = 87
	if b5 == 0 {
		d = c
		e = k
		f = 0
		goto a
	}
	gQ = 0
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[403])))
	rn = m.Env.PyDict_SetItem(m, c, rm, b5)
	a = m.M
	if rn < gQ {
		d = c
		e = k
		f = gQ
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gR = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gR {
		goto U
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gS
	if gS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
U:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gT
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[312])))
	b7 = Fn8203(m, rp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b7
	if b7 == 0 {
		d = c
		e = 88
		f = gT
		goto a
	}
	gU = 0
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[404])))
	rs = m.Env.PyDict_SetItem(m, c, rr, b7)
	a = m.M
	if rs < gU {
		d = c
		e = k
		f = gU
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gV = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gV {
		goto V
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gW
	if gW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
V:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gX
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[304])))
	b9 = Fn8203(m, ru)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	if b9 == 0 {
		d = c
		e = 89
		f = gX
		goto a
	}
	gY = 0
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[405])))
	rx = m.Env.PyDict_SetItem(m, c, rw, b9)
	a = m.M
	if rx < gY {
		d = c
		e = k
		f = gY
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gZ {
		goto W
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = g0
	if g0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
W:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g1
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[336])))
	cb = Fn8203(m, rz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	if cb == 0 {
		d = c
		e = 90
		f = g1
		goto a
	}
	g2 = 0
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[406])))
	rC = m.Env.PyDict_SetItem(m, c, rB, cb)
	a = m.M
	if rC < g2 {
		d = c
		e = k
		f = g2
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < g3 {
		goto X
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = g4
	if g4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
X:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g5
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[294])))
	cd = Fn8203(m, rE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cd
	if cd == 0 {
		d = c
		e = 91
		f = g5
		goto a
	}
	g6 = 0
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[407])))
	rH = m.Env.PyDict_SetItem(m, c, rG, cd)
	a = m.M
	if rH < g6 {
		d = c
		e = k
		f = g6
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g7 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < g7 {
		goto Y
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = g8
	if g8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
Y:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g9
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[338])))
	cf = Fn8203(m, rJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	if cf == 0 {
		d = c
		e = 92
		f = g9
		goto a
	}
	ha = 0
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[408])))
	rM = m.Env.PyDict_SetItem(m, c, rL, cf)
	a = m.M
	if rM < ha {
		d = c
		e = k
		f = ha
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hb = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hb {
		goto Z
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hc
	if hc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
Z:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hd
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[270])))
	ch = Fn8203(m, rO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	if ch == 0 {
		d = c
		e = 93
		f = hd
		goto a
	}
	he = 0
	rP = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[409])))
	rR = m.Env.PyDict_SetItem(m, c, rQ, ch)
	a = m.M
	if rR < he {
		d = c
		e = k
		f = he
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hf = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hf {
		goto aa
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = hg
	if hg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aa:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hh
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[272])))
	cj = Fn8203(m, rT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cj
	if cj == 0 {
		d = c
		e = 94
		f = hh
		goto a
	}
	hi = 0
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[410])))
	rW = m.Env.PyDict_SetItem(m, c, rV, cj)
	a = m.M
	if rW < hi {
		d = c
		e = k
		f = hi
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hj {
		goto ab
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hk
	if hk != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ab:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hl
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[288])))
	cl = Fn8203(m, rY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	if cl == 0 {
		d = c
		e = 95
		f = hl
		goto a
	}
	hm = 0
	rZ = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[411])))
	r1 = m.Env.PyDict_SetItem(m, c, r0, cl)
	a = m.M
	if r1 < hm {
		d = c
		e = k
		f = hm
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hn {
		goto ac
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ho
	if ho != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ac:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hp
	r2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[326])))
	cn = Fn8203(m, r3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	if cn == 0 {
		d = c
		e = 96
		f = hp
		goto a
	}
	hq = 0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[412])))
	r6 = m.Env.PyDict_SetItem(m, c, r5, cn)
	a = m.M
	if r6 < hq {
		d = c
		e = k
		f = hq
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hr = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hr {
		goto ad
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = hs
	if hs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ad:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ht
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[348])))
	cp = Fn8203(m, r8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cp
	if cp == 0 {
		d = c
		e = 97
		f = ht
		goto a
	}
	hu = 0
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[413])))
	sb = m.Env.PyDict_SetItem(m, c, sa, cp)
	a = m.M
	if sb < hu {
		d = c
		e = k
		f = hu
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hv = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hv {
		goto ae
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hw
	if hw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ae:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hx
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[332])))
	cr = Fn8203(m, sd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cr
	if cr == 0 {
		d = c
		e = 98
		f = hx
		goto a
	}
	hy = 0
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[414])))
	sg = m.Env.PyDict_SetItem(m, c, sf, cr)
	a = m.M
	if sg < hy {
		d = c
		e = k
		f = hy
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hz = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hz {
		goto af
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hA
	if hA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
af:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hB
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[284])))
	ct = Fn8203(m, si)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	if ct == 0 {
		d = c
		e = 99
		f = hB
		goto a
	}
	hC = 0
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[415])))
	sl = m.Env.PyDict_SetItem(m, c, sk, ct)
	a = m.M
	if sl < hC {
		d = c
		e = k
		f = hC
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hD = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hD {
		goto ag
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = hE
	if hE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ag:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hF
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[328])))
	cv = Fn8203(m, sn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cv
	if cv == 0 {
		d = c
		e = 100
		f = hF
		goto a
	}
	hG = 0
	so = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[416])))
	sq = m.Env.PyDict_SetItem(m, c, sp, cv)
	a = m.M
	if sq < hG {
		d = c
		e = k
		f = hG
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hH = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hH {
		goto ah
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hI
	if hI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ah:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hJ
	sr = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[280])))
	cx = Fn8203(m, ss)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	if cx == 0 {
		d = c
		e = 101
		f = hJ
		goto a
	}
	hK = 0
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[417])))
	sv = m.Env.PyDict_SetItem(m, c, su, cx)
	a = m.M
	if sv < hK {
		d = c
		e = k
		f = hK
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hL = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hL {
		goto ai
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = hM
	if hM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ai:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hN
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[286])))
	cz = Fn8203(m, sx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cz
	if cz == 0 {
		d = c
		e = 102
		f = hN
		goto a
	}
	hO = 0
	sy = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[418])))
	sA = m.Env.PyDict_SetItem(m, c, sz, cz)
	a = m.M
	if sA < hO {
		d = c
		e = k
		f = hO
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hP = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hP {
		goto aj
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = hQ
	if hQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aj:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hR
	sB = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[330])))
	cB = Fn8203(m, sC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cB
	if cB == 0 {
		d = c
		e = 103
		f = hR
		goto a
	}
	hS = 0
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[419])))
	sF = m.Env.PyDict_SetItem(m, c, sE, cB)
	a = m.M
	if sF < hS {
		d = c
		e = k
		f = hS
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hT = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < hT {
		goto ak
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = hU
	if hU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
ak:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hV
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[358])))
	cD = Fn8203(m, sH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cD
	if cD == 0 {
		d = c
		e = 104
		f = hV
		goto a
	}
	hW = 0
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[420])))
	sK = m.Env.PyDict_SetItem(m, c, sJ, cD)
	a = m.M
	if sK < hW {
		d = c
		e = k
		f = hW
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hX = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hX {
		goto al
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = hY
	if hY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
al:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hZ
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[302])))
	cF = Fn8203(m, sM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cF
	if cF == 0 {
		d = c
		e = 105
		f = hZ
		goto a
	}
	h0 = 0
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[421])))
	sP = m.Env.PyDict_SetItem(m, c, sO, cF)
	a = m.M
	if sP < h0 {
		d = c
		e = k
		f = h0
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h1 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < h1 {
		goto am
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = h2
	if h2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
am:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h3
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[360])))
	cH = Fn8203(m, sR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cH
	if cH == 0 {
		d = c
		e = 106
		f = h3
		goto a
	}
	h4 = 0
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[422])))
	sU = m.Env.PyDict_SetItem(m, c, sT, cH)
	a = m.M
	if sU < h4 {
		d = c
		e = k
		f = h4
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h5 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < h5 {
		goto an
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = h6
	if h6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
an:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h7
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[290])))
	cJ = Fn8203(m, sW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cJ
	if cJ == 0 {
		d = c
		e = 107
		f = h7
		goto a
	}
	h8 = 0
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[423])))
	sZ = m.Env.PyDict_SetItem(m, c, sY, cJ)
	a = m.M
	if sZ < h8 {
		d = c
		e = k
		f = h8
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h9 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < h9 {
		goto ao
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ia
	if ia != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ao:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ib
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[350])))
	cL = Fn8203(m, s1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	if cL == 0 {
		d = c
		e = 108
		f = ib
		goto a
	}
	ic = 0
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[424])))
	s4 = m.Env.PyDict_SetItem(m, c, s3, cL)
	a = m.M
	if s4 < ic {
		d = c
		e = k
		f = ic
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	id = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < id {
		goto ap
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = ie
	if ie != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ap:
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ig
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[352])))
	cN = Fn8203(m, s6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	if cN == 0 {
		d = c
		e = 109
		f = ig
		goto a
	}
	ih = 0
	s7 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[425])))
	s9 = m.Env.PyDict_SetItem(m, c, s8, cN)
	a = m.M
	if s9 < ih {
		d = c
		e = k
		f = ih
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ii = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ii {
		goto aq
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = ij
	if ij != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aq:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ik
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[334])))
	cP = Fn8203(m, tb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cP
	if cP == 0 {
		d = c
		e = 110
		f = ik
		goto a
	}
	il = 0
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[426])))
	te = m.Env.PyDict_SetItem(m, c, td, cP)
	a = m.M
	if te < il {
		d = c
		e = k
		f = il
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	im = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < im {
		goto ar
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = in
	if in != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ar:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = io
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[278])))
	cR = Fn8203(m, tg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cR
	if cR == 0 {
		d = c
		e = 111
		f = io
		goto a
	}
	ip = 0
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[427])))
	tj = m.Env.PyDict_SetItem(m, c, ti, cR)
	a = m.M
	if tj < ip {
		d = c
		e = k
		f = ip
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iq = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < iq {
		goto as
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = ir
	if ir != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
as:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = is
	tk = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[362])))
	cT = Fn8203(m, tl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cT
	if cT == 0 {
		d = c
		e = 112
		f = is
		goto a
	}
	it = 0
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[428])))
	to = m.Env.PyDict_SetItem(m, c, tn, cT)
	a = m.M
	if to < it {
		d = c
		e = k
		f = it
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iu = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < iu {
		goto at
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = iv
	if iv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
at:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iw
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[282])))
	cV = Fn8203(m, tq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cV
	if cV == 0 {
		d = c
		e = 113
		f = iw
		goto a
	}
	ix = 0
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[429])))
	tt = m.Env.PyDict_SetItem(m, c, ts, cV)
	a = m.M
	if tt < ix {
		d = c
		e = k
		f = ix
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iy = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < iy {
		goto au
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = iz
	if iz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
au:
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iA
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[296])))
	cX = Fn8203(m, tv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cX
	if cX == 0 {
		d = c
		e = 114
		f = iA
		goto a
	}
	iB = 0
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[430])))
	ty = m.Env.PyDict_SetItem(m, c, tx, cX)
	a = m.M
	if ty < iB {
		d = c
		e = k
		f = iB
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iC = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < iC {
		goto av
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = iD
	if iD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
av:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iE
	tz = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[322])))
	cZ = Fn8203(m, tA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cZ
	if cZ == 0 {
		d = c
		e = 115
		f = iE
		goto a
	}
	iF = 0
	tB = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[431])))
	tD = m.Env.PyDict_SetItem(m, c, tC, cZ)
	a = m.M
	if tD < iF {
		d = c
		e = k
		f = iF
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iG = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < iG {
		goto aw
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = iH
	if iH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aw:
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iI
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[344])))
	c1 = Fn8203(m, tF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c1
	if c1 == 0 {
		d = c
		e = 116
		f = iI
		goto a
	}
	iJ = 0
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[432])))
	tI = m.Env.PyDict_SetItem(m, c, tH, c1)
	a = m.M
	if tI < iJ {
		d = c
		e = k
		f = iJ
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iK = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < iK {
		goto ax
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = iL
	if iL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
ax:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iM
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[314])))
	c3 = Fn8203(m, tK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c3
	if c3 == 0 {
		d = c
		e = 117
		f = iM
		goto a
	}
	iN = 0
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[433])))
	tN = m.Env.PyDict_SetItem(m, c, tM, c3)
	a = m.M
	if tN < iN {
		d = c
		e = k
		f = iN
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iO = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < iO {
		goto ay
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = iP
	if iP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
ay:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iQ
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[300])))
	c5 = Fn8203(m, tP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c5
	if c5 == 0 {
		d = c
		e = 118
		f = iQ
		goto a
	}
	iR = 0
	tQ = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[434])))
	tS = m.Env.PyDict_SetItem(m, c, tR, c5)
	a = m.M
	if tS < iR {
		d = c
		e = k
		f = iR
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iS = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < iS {
		goto az
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = iT
	if iT != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
az:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iU
	tT = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[310])))
	c7 = Fn8203(m, tU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	if c7 == 0 {
		d = c
		e = 119
		f = iU
		goto a
	}
	iV = 0
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[435])))
	tX = m.Env.PyDict_SetItem(m, c, tW, c7)
	a = m.M
	if tX < iV {
		d = c
		e = k
		f = iV
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iW = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < iW {
		goto aA
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = iX
	if iX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aA:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iY
	tY = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[298])))
	c9 = Fn8203(m, tZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c9
	if c9 == 0 {
		d = c
		e = 120
		f = iY
		goto a
	}
	iZ = 0
	t0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[436])))
	t2 = m.Env.PyDict_SetItem(m, c, t1, c9)
	a = m.M
	if t2 < iZ {
		d = c
		e = k
		f = iZ
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i0 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < i0 {
		goto aB
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = i1
	if i1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aB:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i2
	t3 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[316])))
	db = Fn8203(m, t4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = db
	if db == 0 {
		d = c
		e = 121
		f = i2
		goto a
	}
	i3 = 0
	t5 = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[437])))
	t7 = m.Env.PyDict_SetItem(m, c, t6, db)
	a = m.M
	if t7 < i3 {
		d = c
		e = k
		f = i3
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i4 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < i4 {
		goto aC
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = i5
	if i5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aC:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i6
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[324])))
	dd = Fn8203(m, t9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dd
	if dd == 0 {
		d = c
		e = 122
		f = i6
		goto a
	}
	i7 = 0
	ua = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[438])))
	uc = m.Env.PyDict_SetItem(m, c, ub, dd)
	a = m.M
	if uc < i7 {
		d = c
		e = k
		f = i7
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i8 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < i8 {
		goto aD
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = i9
	if i9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aD:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ja
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[346])))
	df = Fn8203(m, ue)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = df
	if df == 0 {
		d = c
		e = 123
		f = ja
		goto a
	}
	jb = 0
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[439])))
	uh = m.Env.PyDict_SetItem(m, c, ug, df)
	a = m.M
	if uh < jb {
		d = c
		e = k
		f = jb
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jc = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < jc {
		goto aE
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = jd
	if jd != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aE:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = je
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[354])))
	dh = Fn8203(m, uj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dh
	if dh == 0 {
		d = c
		e = 124
		f = je
		goto a
	}
	jf = 0
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[440])))
	um = m.Env.PyDict_SetItem(m, c, ul, dh)
	a = m.M
	if um < jf {
		d = c
		e = k
		f = jf
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jg = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < jg {
		goto aF
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = jh
	if jh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
aF:
	ji = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ji
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[356])))
	dj = Fn8203(m, uo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dj
	if dj == 0 {
		d = c
		e = 125
		f = ji
		goto a
	}
	jj = 0
	up = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[441])))
	ur = m.Env.PyDict_SetItem(m, c, uq, dj)
	a = m.M
	if ur < jj {
		d = c
		e = k
		f = jj
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jk = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < jk {
		goto aG
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = jl
	if jl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aG:
	jm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jm
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[274])))
	dl = Fn8203(m, ut)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dl
	if dl == 0 {
		d = c
		e = 126
		f = jm
		goto a
	}
	jn = 0
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[442])))
	uw = m.Env.PyDict_SetItem(m, c, uv, dl)
	a = m.M
	if uw < jn {
		d = c
		e = k
		f = jn
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jo = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < jo {
		goto aH
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = jp
	if jp != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
aH:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jq
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[276])))
	dn = Fn8203(m, uy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dn
	if dn == 0 {
		d = c
		e = 127
		f = jq
		goto a
	}
	jr = 0
	uz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[443])))
	uB = m.Env.PyDict_SetItem(m, c, uA, dn)
	a = m.M
	if uB < jr {
		d = c
		e = k
		f = jr
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+60))
	js = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < js {
		goto aI
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = jt
	if jt != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
aI:
	ju = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ju
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[320])))
	dp = Fn8203(m, uD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dp
	if dp == 0 {
		d = c
		e = 128
		f = ju
		goto a
	}
	jv = 0
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[444])))
	uG = m.Env.PyDict_SetItem(m, c, uF, dp)
	a = m.M
	if uG < jv {
		d = c
		e = k
		f = jv
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jw = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < jw {
		goto aJ
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = jx
	if jx != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aJ:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jy
	uH = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[342])))
	dr = Fn8203(m, uI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dr
	if dr == 0 {
		d = c
		e = 129
		f = jy
		goto a
	}
	jz = 0
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[445])))
	uL = m.Env.PyDict_SetItem(m, c, uK, dr)
	a = m.M
	if uL < jz {
		d = c
		e = k
		f = jz
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jA = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < jA {
		goto aK
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = jB
	if jB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aK:
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jC
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[306])))
	dt = Fn8203(m, uN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dt
	if dt == 0 {
		d = c
		e = 130
		f = jC
		goto a
	}
	jD = 0
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[446])))
	uQ = m.Env.PyDict_SetItem(m, c, uP, dt)
	a = m.M
	if uQ < jD {
		d = c
		e = k
		f = jD
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jE = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < jE {
		goto aL
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = jF
	if jF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
aL:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jG
	uR = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[292])))
	dv = Fn8203(m, uS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dv
	if dv == 0 {
		d = c
		e = 131
		f = jG
		goto a
	}
	jH = 0
	uT = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[447])))
	uV = m.Env.PyDict_SetItem(m, c, uU, dv)
	a = m.M
	if uV < jH {
		d = c
		e = k
		f = jH
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jI = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < jI {
		goto aM
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = jJ
	if jJ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aM:
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jK
	uW = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[340])))
	dx = Fn8203(m, uX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dx
	if dx == 0 {
		d = c
		e = 132
		f = jK
		goto a
	}
	jL = 0
	uY = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[448])))
	u0 = m.Env.PyDict_SetItem(m, c, uZ, dx)
	a = m.M
	if u0 < jL {
		d = c
		e = k
		f = jL
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jM = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < jM {
		goto aN
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = jN
	if jN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
aN:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jO
	u1 = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[308])))
	dz = Fn8203(m, u2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dz
	if dz == 0 {
		d = c
		e = 133
		f = jO
		goto a
	}
	jP = 0
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[449])))
	u5 = m.Env.PyDict_SetItem(m, c, u4, dz)
	a = m.M
	if u5 < jP {
		d = c
		e = k
		f = jP
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jQ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < jQ {
		goto aO
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = jR
	if jR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
aO:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jS
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[318])))
	dB = Fn8203(m, u7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dB
	if dB == 0 {
		d = c
		e = 134
		f = jS
		goto a
	}
	jT = 0
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[450])))
	va = m.Env.PyDict_SetItem(m, c, u9, dB)
	a = m.M
	if va < jT {
		d = c
		e = k
		f = jT
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jU = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < jU {
		goto aP
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = jV
	if jV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
aP:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dD
	jW = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[229])))
	vc = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[254])))
	vd = m.Env.PyDict_SetItem(m, vb, vc, c)
	a = m.M
	if !(dD <= vd) {
		d = c
		e = 86
		f = dD
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jX {
		goto aQ
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jY
	if jY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aQ:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		ao = 137
		goto m
	}
	jZ = 0
	dE = 137
	j0 = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[451])))
	vf = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[452])))
	vg = m.Env.PyDict_SetItem(m, n, ve, vf)
	a = m.M
	if vg < jZ {
		d = n
		e = dE
		f = jZ
		goto a
	}
	dF = 0
	j1 = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[453])))
	vi = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[454])))
	vj = m.Env.PyDict_SetItem(m, n, vh, vi)
	a = m.M
	if vj < dF {
		d = n
		e = dE
		f = dF
		goto a
	}
	Q = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[251])))
	vl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[455])))
	vm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[229])))
	vn = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[456])))
	dG = Fn8205(m, Q+718816, vk, vl, vm, vn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dG
	if dG == 0 {
		d = n
		e = dE
		f = dF
		goto a
	}
	vo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	vp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(vp)+76)) = n
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
	if R == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	j2 = 0
	j3 = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[229])))
	vr = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[251])))
	vs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	vt = m.Env.PyDict_SetItem(m, vq, vr, vs)
	a = m.M
	if !(j2 <= vt) {
		g = j2
		h = 137
		i = 1
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j4 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < j4 {
		goto aR
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = j5
	if j5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
aR:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j6
	dI = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dI
	an = 140
	if dI == 0 {
		g = j6
		h = an
		i = 1
		goto b
	}
	j7 = 0
	j8 = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[451])))
	vv = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[452])))
	vw = m.Env.PyDict_SetItem(m, dI, vu, vv)
	a = m.M
	if !(j7 <= vw) {
		g = j7
		h = an
		i = 1
		goto b
	}
	j9 = m.G1
	dJ = 0
	vx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	vy = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[453])))
	vz = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[454])))
	vA = m.Env.PyDict_SetItem(m, vx, vy, vz)
	a = m.M
	if !(dJ <= vA) {
		g = dJ
		h = an
		i = 1
		goto b
	}
	S = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[252])))
	vC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[455])))
	vD = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[229])))
	vE = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[457])))
	y = Fn8205(m, S+718832, vB, vC, vD, vE)
	a = m.M
	if y == 0 {
		g = dJ
		h = an
		i = 1
		goto b
	}
	vF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = dK
	ka = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ka {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = ka + 1
	dL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kb = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < kb {
		goto q
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = kc
	if kc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
q:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dM
	kd = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[229])))
	vH = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[252])))
	vI = m.Env.PyDict_SetItem(m, vG, vH, y)
	a = m.M
	if !(dM <= vI) {
		d = y
		e = 140
		f = dM
		goto a
	}
	ke = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ke {
		goto aS
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kf
	if kf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aS:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		ao = 143
		goto m
	}
	kg = 0
	dN = 143
	kh = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[451])))
	vK = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[452])))
	vL = m.Env.PyDict_SetItem(m, o, vJ, vK)
	a = m.M
	if vL < kg {
		d = o
		e = dN
		f = kg
		goto a
	}
	dO = 0
	ki = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[453])))
	vN = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[454])))
	vO = m.Env.PyDict_SetItem(m, o, vM, vN)
	a = m.M
	if vO < dO {
		d = o
		e = dN
		f = dO
		goto a
	}
	T = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[253])))
	vQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[455])))
	vR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[229])))
	vS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[458])))
	dP = Fn8205(m, T+718848, vP, vQ, vR, vS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dP
	if dP == 0 {
		d = o
		e = dN
		f = dO
		goto a
	}
	vT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dP)
	a = m.M
	vU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(vU)+76)) = o
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = U + 1
	if U == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	kj = 0
	kk = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[229])))
	vW = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[253])))
	vX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	vY = m.Env.PyDict_SetItem(m, vV, vW, vX)
	a = m.M
	if !(kj <= vY) {
		g = kj
		h = 143
		i = 1
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kl = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < kl {
		goto aT
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = km
	if km != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aT:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dR
	dS = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dS
	if dS == dR {
		F = dR
		goto d
	}
	kn = 0
	ko = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[229])))
	v0 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[459])))
	v1 = m.Env.PyDict_SetItem(m, vZ, v0, dS)
	a = m.M
	if v1 < kn {
		F = kn
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kp = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < kp {
		goto c
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = kq
	if kq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	goto c
bn:
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kH
	kI = 0
	if kH == kI {
		kM = dW
		goto w
	}
	g = kI
	h = dW
	i = 0
	goto b
be:
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kK
	kL = 0
	if kK == kL {
		kM = dX
		goto w
	}
	g = kL
	h = dX
	i = 0
	goto b
aY:
	we = m.Env.PyErr_Occurred(m)
	a = m.M
	if we != 0 {
		goto c
	}
	wf = m.G1
	wg = m.G3
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	m.Env.PyErr_SetString(m, wh, wf+35186)
	a = m.M
	goto c
a0:
	kZ = 0
	goto a1
}
