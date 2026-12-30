//go:build !arm64 && !amd64

package p32

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p31"
	"unsafe"
)

func Fn309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn2257(m *base.Module, l0 int32) int32 {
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
	Fn2272(m, eS+17029, c, eS+1623)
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
	m.Env.PyErr_SetString(m, nX, nV+96264)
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
	eZ = m.Env.PyImport_AddModuleRef(m, eY+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[2]))) = eZ
	if eZ == 0 {
		b = dE
		c = 1
		goto a
	}
	e0 = m.G1
	e1 = m.Env.PyImport_AddModuleRef(m, e0+54893)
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
	n0 = m.Env.PyObject_SetAttrString(m, nY, dF+80526, nZ)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dH + 17034
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dH + 43845
	e4 = d + 48
	n2 = m.Env.PyOS_snprintf(m, e4, int32(200), dH+65154, d+e3)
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
	fa = m.Env.PyBytes_FromStringAndSize(m, e9+100125, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[5]))) = fa
	if fa == 0 {
		b = e8
		c = 1
		goto a
	}
	fb = 0
	fc = m.G1
	fd = m.Env.PyUnicode_FromStringAndSize(m, fc+100125, fb)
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
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n5+173072+dK))))
	bR = ff
	c2 = n6 | 65280
	bw = dK + 1
cj:
	if c2&1 == 0 {
		goto ck
	}
	n7 = m.G1
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7+173072+bw))))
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
	od = int32(*(*uint16)(unsafe.Add(a, uint32(oc+172736+c6))))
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
	fi = n9 + 173072 + bw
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
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(oa+173072+bw+2))))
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
	m.Env.PyErr_SetString(m, uZ, uX+64376)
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
	ol = *(*int32)(unsafe.Add(a, uint32(ok+853236+dS)))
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
	fK = Fn2258(m, 0, fJ+685440, cf)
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
	*(*int32)(unsafe.Add(a, uint32(of+853236+c6+156))) = c8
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
	oK = m.Env.PyDict_GetItemString(m, dU, oJ+17034)
	a = m.M
	if oK != 0 {
		goto cz
	}
	fO = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[0])))
	oM = m.Env.PyDict_SetItemString(m, dU, fO+17034, oL)
	a = m.M
	if oM < 0 {
		goto e
	}
cz:
	oN = Fn2259(m)
	a = m.M
	if oN < 0 {
		goto e
	}
	oO = Fn2260(m)
	a = m.M
	if oO < 0 {
		goto e
	}
	oP = Fn2261(m)
	a = m.M
	if oP < 0 {
		goto e
	}
	oQ = Fn2262(m)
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
	bx = Fn2263(m, oS, d+48, oT)
	a = m.M
	if bx == 0 {
		b = bS
		c = 5
		goto a
	}
	fP = 5
	oU = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[25])))
	bT = Fn2264(m, bx, fQ)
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
	o2 = m.G48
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
	u = Fn2265(m, Q)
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
	v = Fn2266(m, u)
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
	t = Fn2267(m, v, u, f0, f0, o4, o5)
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
	o7 = m.Env.PyDict_SetItemString(m, t, o6+80962, Q)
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
	pi = m.G11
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
	aO = Fn2268(m, cg+685296, pF, pG, pH, pI)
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
	pM = m.G11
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
	bj = Fn2269(m, v, p4, u, t)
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
	Fn2270(m, E, bj)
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
	ba = Fn2268(m, ch+685312, pT, pU, pV, pW)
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
	pZ = m.G11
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
	bV = Fn2271(m, qa)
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
	w = Fn2265(m, R)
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
	F = Fn2266(m, w)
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
	A = Fn2267(m, F, w, g4, g4, qb, qc)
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
	qe = m.Env.PyDict_SetItemString(m, A, qd+80962, R)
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
	aW = Fn2268(m, cj+685328, qo, qp, qq, qr)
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
	qv = m.G11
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
	bk = Fn2269(m, F, qA, w, A)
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
	Fn2270(m, ao, bk)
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
	bW = Fn2271(m, qG)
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
	x = Fn2265(m, S)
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
	G = Fn2266(m, x)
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
	B = Fn2267(m, G, x, hA, hA, qH, qI)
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
	qK = m.Env.PyDict_SetItemString(m, B, qJ+80962, S)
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
	aX = Fn2268(m, cl+685344, qU, qV, qW, qX)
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
	q1 = m.G11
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
	bl = Fn2269(m, G, q6, x, B)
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
	Fn2270(m, aq, bl)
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
	bX = Fn2271(m, rc)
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
	ag = Fn2265(m, T)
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
	aL = Fn2266(m, ag)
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
	aj = Fn2267(m, aL, ag, h7, h7, rd, re)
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
	rg = m.Env.PyDict_SetItemString(m, aj, rf+80962, T)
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
	Fn2270(m, bb, bq)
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
	b1 = Fn2271(m, sK)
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
	Fn2270(m, bo, bp)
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
	b0 = Fn2271(m, se)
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
	aY = Fn2268(m, cn+685360, rq, rr, rs, rt)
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
	rx = m.G11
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
	bn = Fn2269(m, aL, rC, ag, aj)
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
	Fn2270(m, bm, bn)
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
	bY = Fn2271(m, rI)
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
	ah = Fn2265(m, H)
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
	aM = Fn2266(m, ah)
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
	ak = Fn2267(m, aM, ah, iF, iF, rJ, rK)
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
	rM = m.Env.PyDict_SetItemString(m, ak, rL+80962, H)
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
	aZ = Fn2268(m, cp+685376, rW, rX, rY, rZ)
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
	r3 = m.G11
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
	bp = Fn2269(m, aM, r8, ah, ak)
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
	U = Fn2265(m, I)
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
	au = Fn2266(m, U)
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
	ai = Fn2267(m, au, U, jk, jk, sf, sg)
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
	si = m.Env.PyDict_SetItemString(m, ai, sh+80962, I)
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
	a1 = Fn2268(m, cs+685392, ss, st, su, sv)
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
	sz = m.G11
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
	bq = Fn2269(m, au, sE, U, ai)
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
	y = Fn2265(m, V)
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
	J = Fn2266(m, y)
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
	C = Fn2267(m, J, y, jV, jV, sL, sM)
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
	sO = m.Env.PyDict_SetItemString(m, C, sN+80962, V)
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
	a2 = Fn2268(m, cu+685408, sY, sZ, s0, s1)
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
	s5 = m.G11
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
	br = Fn2269(m, J, ta, y, C)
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
	Fn2270(m, av, br)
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
	b3 = Fn2271(m, tg)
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
	z = Fn2265(m, W)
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
	K = Fn2266(m, z)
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
	D = Fn2267(m, K, z, ks, ks, th, ti)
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
	tk = m.Env.PyDict_SetItemString(m, D, tj+80962, W)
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
	a3 = Fn2268(m, cw+685424, tu, tv, tw, tx)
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
	tB = m.G11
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
	bs = Fn2269(m, K, tG, z, D)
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
	Fn2270(m, ax, bs)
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
	az = Fn2265(m, L)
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
	a4 = Fn2266(m, az)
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
	bc = Fn2267(m, a4, az, kZ, kZ, tN, kX)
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
	tP = m.Env.PyDict_SetItemString(m, bc, tO+80962, L)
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
	by = Fn2269(m, a4, tR, az, bc)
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
	aA = Fn2265(m, N)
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
	a5 = Fn2266(m, aA)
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
	bd = Fn2267(m, a5, aA, li, li, tY, tZ)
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
	t1 = m.Env.PyDict_SetItemString(m, bd, t0+80962, N)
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
	bz = Fn2269(m, a5, t3, aA, bd)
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
	t8 = m.G46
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
	aB = Fn2265(m, O)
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
	a6 = Fn2266(m, aB)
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
	be = Fn2267(m, a6, aB, lA, lA, ua, ub)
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
	ud = m.Env.PyDict_SetItemString(m, be, uc+80962, O)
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
	bA = Fn2269(m, a6, uf, aB, be)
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
	b4 = Fn2271(m, ul)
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
	aC = Fn2265(m, X)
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
	a7 = Fn2266(m, aC)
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
	bf = Fn2267(m, a7, aC, lU, lU, um, un)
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
	up = m.Env.PyDict_SetItemString(m, bf, uo+80962, X)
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
	bB = Fn2269(m, a7, ur, aC, bf)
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
	b5 = Fn2271(m, ux)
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
	aD = Fn2265(m, Y)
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
	a8 = Fn2266(m, aD)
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
	bg = Fn2267(m, a8, aD, mf, mf, uy, uz)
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
	uB = m.Env.PyDict_SetItemString(m, bg, uA+80962, Y)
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
	bC = Fn2269(m, a8, uD, aD, bg)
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
	b6 = Fn2271(m, uJ)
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
	aE = Fn2265(m, P)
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
	a9 = Fn2266(m, aE)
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
	bh = Fn2267(m, a9, aE, mz, mz, uK, uL)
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
	uN = m.Env.PyDict_SetItemString(m, bh, uM+80962, P)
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
	bD = Fn2269(m, a9, uP, aE, bh)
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
	m.Env.PyErr_SetString(m, u7, u5+17029)
	a = m.M
	goto h
ce:
	nS = 0
	goto cf
}
func Fn8320(m *base.Module, l0 int32) int32 {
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
	d2 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[90])))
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
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[90]))) = l0
	ck = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[91]))) = ck
	cS = 0
	if ck != 0 {
		goto bi
	}
	n = cS
	o = 1
b:
	uy = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[90])))
	if lM == 0 {
		goto bj
	}
	uz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[91])))
	if n^1|base.B2i32(uA == 0) != 0 {
		cR = lM
		goto bk
	}
	d0 = m.G1
	Fn8351(m, d0+13403, o, d0+1011)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[90])))
	if lN == 0 {
		goto f
	}
	cR = lN
bk:
	uB = m.G1
	*(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[90]))) = 0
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
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[90])))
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
	m.Env.PyErr_SetString(m, lV, lT+94958)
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
	d7 = m.Env.PyImport_AddModuleRef(m, d6+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[92]))) = d7
	if d7 == 0 {
		n = cS
		o = 1
		goto b
	}
	d8 = m.G1
	d9 = m.Env.PyImport_AddModuleRef(m, d8+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[93]))) = d9
	if d9 == 0 {
		n = cS
		o = 1
		goto b
	}
	ea = 0
	cT = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[90])))
	lX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[92])))
	lY = m.Env.PyObject_SetAttrString(m, lW, cT+80526, lX)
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
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cV + 13408
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cV + 43845
	ec = p + 48
	l1 = m.Env.PyOS_snprintf(m, ec, int32(200), cV+65154, p+eb)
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
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[94]))) = ef
	if ef == 0 {
		n = ee
		o = 1
		goto b
	}
	eg = 0
	eh = m.G1
	ei = m.Env.PyBytes_FromStringAndSize(m, eh+100125, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[95]))) = ei
	if ei == 0 {
		n = eg
		o = 1
		goto b
	}
	ej = 0
	ek = m.G1
	el = m.Env.PyUnicode_FromStringAndSize(m, ek+100125, ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[96]))) = el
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
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4+466800+cY))))
	a7 = en
	cl = l5 | 65280
	aO = cY + 1
bq:
	if cl&1 == 0 {
		goto br
	}
	l6 = m.G1
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l6+466800+aO))))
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
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(mb+466080+cp))))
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
	eq = l8 + 466800 + aO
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
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l9+466800+aO+2))))
	c0 = aO + 3
	cm = ma
	c1 = bs<<7&16256 + cZ
	goto P
bu:
	uv = m.G1
	uw = m.G6
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	m.Env.PyErr_SetString(m, ux, uv+64376)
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
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(ey+466720+cs+68))))
	ez = mf & 127
	eA = m.Env.PyBytes_FromStringAndSize(m, br+c6, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey+906820+cs+1012))) = eA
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
	*(*int32)(unsafe.Add(a, uint32(me+906820+cp+308))) = cr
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
	mh = *(*int32)(unsafe.Add(a, uint32(mg+906820+c9)))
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
	*(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[97]))) = eI
	if eI == aJ {
		n = aJ
		o = eG
		goto b
	}
	a8 = 1
	mk = m.G1
	eJ = m.Env.PyLong_FromLong(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[98]))) = eJ
	if eJ == 0 {
		n = aJ
		o = a8
		goto b
	}
	ml = m.G1
	eK = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[99]))) = eK
	if eK == 0 {
		n = aJ
		o = a8
		goto b
	}
	mm = m.G1
	eL = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[100]))) = eL
	if eL == 0 {
		n = aJ
		o = a8
		goto b
	}
	mn = m.G1
	eM = m.Env.PyLong_FromLong(m, int32(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[101]))) = eM
	if eM == 0 {
		n = aJ
		o = a8
		goto b
	}
	mo = m.G1
	eN = m.Env.PyLong_FromLong(m, int32(1006))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[102]))) = eN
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
	bt = m.Env.PyUnicode_FromStringAndSize(m, mp+90092, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[103]))) = eR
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
	eX = Fn8321(m, 0, eW+780208, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[104]))) = eX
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
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[104])))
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
	*(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[103]))) = eU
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
	e3 = Fn8321(m, e0, e1+780296, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[105]))) = e3
	if e3 == e2 {
		goto bL
	}
	e4 = m.G1
	e5 = 0
	e6 = Fn8321(m, e5, e4+780316, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[106]))) = e6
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
	mD = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[104])))
	e7 = 0
	e8 = Fn8321(m, mD, db+780880, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[107]))) = e8
	if e8 == e7 {
		goto m
	}
	e9 = m.G1
	dc = 0
	fa = Fn8321(m, dc, e9+780900, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[108]))) = fa
	if fa == dc {
		goto m
	}
	fb = m.G1
	dd = 0
	fc = Fn8321(m, dd, fb+780920, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[109]))) = fc
	if fc == dd {
		goto m
	}
	fd = m.G1
	fe = 0
	ff = Fn8321(m, fe, fd+780940, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[110]))) = ff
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
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[111])))
	if mG == 0 {
		goto bO
	}
	de = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[90])))
	mI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[112])))
	mJ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[113])))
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
	mM = m.Env.PyDict_GetItemString(m, df, mL+13408)
	a = m.M
	if mM != 0 {
		goto bP
	}
	fg = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[90])))
	mO = m.Env.PyDict_SetItemString(m, df, fg+13408, mN)
	a = m.M
	if mO < 0 {
		goto c
	}
bP:
	mP = Fn8322(m)
	a = m.M
	if mP < 0 {
		goto c
	}
	mQ = Fn8323(m)
	a = m.M
	if mQ < 0 {
		goto c
	}
	mR = Fn8324(m)
	a = m.M
	if mR < 0 {
		goto c
	}
	mS = Fn8325(m)
	a = m.M
	if mS < 0 {
		goto c
	}
	mT = Fn8326(m)
	a = m.M
	if mT < 0 {
		goto c
	}
	mU = Fn8327(m)
	a = m.M
	if mU < 0 {
		goto c
	}
	mV = Fn8328(m)
	a = m.M
	if mV < 0 {
		goto c
	}
	mW = Fn8329(m)
	a = m.M
	if mW < 0 {
		goto c
	}
	mX = Fn8330(m)
	a = m.M
	if mX < 0 {
		goto c
	}
	mY = Fn8331(m)
	a = m.M
	if mY < 0 {
		goto c
	}
	mZ = Fn8332(m)
	a = m.M
	if mZ < 0 {
		goto c
	}
	m0 = Fn8333(m)
	a = m.M
	if m0 < 0 {
		goto c
	}
	m1 = Fn8334(m)
	a = m.M
	if m1 < 0 {
		goto c
	}
	m2 = Fn8335(m)
	a = m.M
	if m2 < 0 {
		goto c
	}
	m3 = Fn8336(m)
	a = m.M
	if m3 < 0 {
		goto c
	}
	m4 = Fn8337(m)
	a = m.M
	if m4 < 0 {
		goto c
	}
	m5 = Fn8338(m)
	a = m.M
	if m5 < 0 {
		goto c
	}
	m6 = Fn8339(m)
	a = m.M
	if m6 < 0 {
		goto c
	}
	af = 1
	m7 = Fn8340(m)
	a = m.M
	if 0 <= m7 {
		goto bQ
	}
	n = af
	o = 1
	goto b
bK:
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[104])))
	e0 = mz
	goto T
bQ:
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[114])))
	fh = 0
	a9 = Fn8341(m, m9, fh, fh)
	a = m.M
	if a9 == 0 {
		n = af
		o = 3
		goto b
	}
	fi = 0
	fj = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[91])))
	nb = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[114])))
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
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[115])))
	ba = Fn8341(m, ne, ct, ct)
	a = m.M
	if ba == 0 {
		n = af
		o = 4
		goto b
	}
	fn = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[91])))
	ng = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[115])))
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
	ni = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = nj
	nk = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[118])))
	ag = Fn8341(m, nk, p+48, 2)
	a = m.M
	if ag == 0 {
		n = af
		o = 5
		goto b
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[117])))
	cu = 5
	ft = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[116])))
	bb = Fn8342(m, ag, ft)
	a = m.M
	if bb == 0 {
		dV = cu
		dW = ag
		dX = ct
		goto r
	}
	fu = 0
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[91])))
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
	bc = Fn8342(m, ag, fs)
	a = m.M
	if bc == 0 {
		J = cu
		K = ag
		goto d
	}
	fx = 0
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[91])))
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
	nr = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[121])))
	ah = Fn8341(m, nt, p+48, 2)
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[120])))
	cv = 6
	fE = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[119])))
	bd = Fn8342(m, ah, fE)
	a = m.M
	if bd == 0 {
		J = cv
		K = ah
		goto d
	}
	fF = 0
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[91])))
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
	be = Fn8342(m, ah, fD)
	a = m.M
	if be == 0 {
		J = cv
		K = ah
		goto d
	}
	fI = 0
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[91])))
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
	nA = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[124])))
	ai = Fn8341(m, nC, p+48, 2)
	a = m.M
	if ai == 0 {
		n = af
		o = 8
		goto b
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[123])))
	cw = 8
	fP = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[122])))
	bf = Fn8342(m, ai, fP)
	a = m.M
	if bf == 0 {
		J = cw
		K = ai
		goto d
	}
	fQ = 0
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[91])))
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
	bg = Fn8342(m, ai, fO)
	a = m.M
	if bg == 0 {
		J = cw
		K = ai
		goto d
	}
	fT = 0
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[91])))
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
	nJ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[126])))
	aP = Fn8341(m, nK, p+48, 1)
	a = m.M
	if aP == 0 {
		n = 1
		o = 9
		goto b
	}
	fZ = 9
	nL = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[125])))
	bh = Fn8342(m, aP, f0)
	a = m.M
	if bh == 0 {
		J = fZ
		K = aP
		goto d
	}
	f1 = 0
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[91])))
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
	nP = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = nQ
	uI = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = uI
	nR = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[130])))
	y = Fn8341(m, nR, p+48, 4)
	a = m.M
	if y == 0 {
		n = 1
		o = 10
		goto b
	}
	cy = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[131])))
	f7 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[129])))
	f8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[128])))
	aK = 10
	f9 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[127])))
	bi = Fn8342(m, y, f9)
	a = m.M
	if bi == 0 {
		J = aK
		K = y
		goto d
	}
	ga = 0
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[91])))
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
	bj = Fn8342(m, y, f8)
	a = m.M
	if bj == 0 {
		J = aK
		K = y
		goto d
	}
	gd = 0
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[91])))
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
	bk = Fn8342(m, y, f7)
	a = m.M
	if bk == 0 {
		J = aK
		K = y
		goto d
	}
	gg = 0
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[91])))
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
	bl = Fn8342(m, y, f6)
	a = m.M
	if bl == 0 {
		J = aK
		K = y
		goto d
	}
	gj = 0
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[91])))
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
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[114])))
	aL = Fn8343(m, n5)
	a = m.M
	if aL == 0 {
		n = 1
		o = 13
		goto b
	}
	n6 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[132])))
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
	u = Fn8344(m, t)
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
	E = Fn8345(m, u)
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
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[133])))
	oa = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[134])))
	q = Fn8346(m, E, u, gB, gB, oa, gz)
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
	oc = m.Env.PyDict_SetItemString(m, q, ob+80962, t)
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
	oe = m.G11
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[97])))
	gI = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[135])))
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
	oi = m.G11
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[98])))
	gN = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[136])))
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
	om = m.G11
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[99])))
	gS = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[137])))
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
	oq = m.G11
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[100])))
	gX = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[138])))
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
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[133])))
	aR = Fn8347(m, E, ou, u, q)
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
	ow = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[91])))
	ox = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[133])))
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
	oz = m.G18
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
	r = Fn8344(m, v)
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
	A = Fn8345(m, r)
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
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[139])))
	oB = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[134])))
	w = Fn8346(m, A, r, hf, hf, oB, hd)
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
	oD = m.Env.PyDict_SetItemString(m, w, oC+80962, v)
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
	oE = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[140])))
	oF = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[141])))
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
	oH = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[142])))
	oI = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[143])))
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
	oK = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[144])))
	oL = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[145])))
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
	oN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[146])))
	oO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[134])))
	oP = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[91])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[147])))
	aj = Fn8348(m, bw+779904, hp, oN, oO, oP, oQ)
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
	dl = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[148])))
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
	oU = m.G11
	oV = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[149])))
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
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[139])))
	aS = Fn8347(m, A, oZ, r, w)
	a = m.M
	if aS == 0 {
		ls = hw
		goto ay
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	hx = 0
	hy = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[91])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[139])))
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
	R = Fn8344(m, z)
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
	aM = Fn8345(m, R)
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
	hL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[150])))
	o6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[134])))
	o7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[151])))
	aq = Fn8346(m, aM, R, hL, hL, o6, o7)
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
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[150])))
	aT = Fn8347(m, aM, pb, R, aq)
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
	o9 = m.Env.PyDict_SetItemString(m, aq, o8+80962, z)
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
	pd = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[91])))
	pe = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[150])))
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
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[122])))
	aU = Fn8343(m, ph)
	a = m.M
	if aU == 0 {
		n = 1
		o = 32
		goto b
	}
	do = 0
	h2 = 32
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[123])))
	bn = Fn8343(m, pj)
	a = m.M
	if bn == do {
		dV = h2
		dW = aU
		dX = do
		goto r
	}
	bo = Fn8349(m, aU, bn)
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
	j = Fn8344(m, x)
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
	k = Fn8345(m, j)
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
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[152])))
	pk = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[134])))
	b = Fn8346(m, k, j, ie, ie, pk, dq)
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
	pm = m.Env.PyDict_SetItemString(m, b, pl+80962, x)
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
	pn = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[153])))
	po = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[129])))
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
	pq = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[154])))
	pr = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[128])))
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
	pt = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[155])))
	pu = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[131])))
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
	pw = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[144])))
	px = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[145])))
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
	pz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[156])))
	pA = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[134])))
	pB = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[91])))
	pC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[157])))
	ak = Fn8348(m, by+779920, ir, pz, pA, pB, pC)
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
	pG = m.G11
	pH = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[149])))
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
	pK = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[144])))
	pL = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[127])))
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
	pN = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[158])))
	pO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[134])))
	pP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[91])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[159])))
	as = Fn8348(m, bA+779936, 8, pN, pO, pP, pQ)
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
	pT = m.G11
	pU = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[154])))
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
	pX = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[160])))
	pY = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[127])))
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
	p0 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[144])))
	p1 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[145])))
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
	p3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[161])))
	p4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[134])))
	p5 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[91])))
	p6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[162])))
	at = Fn8348(m, bC+779952, 8, p3, p4, p5, p6)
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
	p9 = m.G11
	qa = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[155])))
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
	qd = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[163])))
	qe = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[143])))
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
	qg = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[164])))
	qh = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[165])))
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
	qj = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[144])))
	qk = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[145])))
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
	qm = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[166])))
	qn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[134])))
	qo = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[91])))
	qp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[167])))
	al = Fn8348(m, bE+779968, 8, qm, qn, qo, qp)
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
	du = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[168])))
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
	qt = m.G11
	qu = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[169])))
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
	qx = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[160])))
	qy = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[127])))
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
	qA = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[144])))
	qB = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[145])))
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
	qD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[170])))
	qE = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[134])))
	qF = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[91])))
	qG = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[171])))
	au = Fn8348(m, bG+779984, i2, qD, qE, qF, qG)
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
	qJ = m.G11
	qK = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[172])))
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
	qN = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[144])))
	qO = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[173])))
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
	qQ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[174])))
	qR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[134])))
	qS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[91])))
	qT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[175])))
	aw = Fn8348(m, bI+780000, 8, qQ, qR, qS, qT)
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
	qW = m.G11
	qX = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[176])))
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
	q0 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[144])))
	q1 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[177])))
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
	q3 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[178])))
	q4 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[134])))
	q5 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[91])))
	q6 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[179])))
	ay = Fn8348(m, bK+780016, 8, q3, q4, q5, q6)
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
	q9 = m.G11
	ra = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[180])))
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
	rd = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[181])))
	re = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[173])))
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
	rg = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[144])))
	rh = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[119])))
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
	rj = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[182])))
	rk = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[134])))
	rl = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[91])))
	rm = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[183])))
	am = Fn8348(m, bM+780032, 8, rj, rk, rl, rm)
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
	dy = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[184])))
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
	rq = m.G11
	rr = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[185])))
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
	ru = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[144])))
	rv = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[186])))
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
	rx = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[187])))
	ry = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[134])))
	rz = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[91])))
	rA = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[188])))
	aA = Fn8348(m, bO+780048, 8, rx, ry, rz, rA)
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
	rD = m.G11
	rE = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[189])))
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
	rH = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[144])))
	rI = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[190])))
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
	rK = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[191])))
	rL = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[134])))
	rM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[91])))
	rN = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[192])))
	aC = Fn8348(m, bQ+780064, 8, rK, rL, rM, rN)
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
	rQ = m.G11
	rR = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[193])))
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
	rU = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[144])))
	rV = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[194])))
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
	rX = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[195])))
	rY = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[134])))
	rZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[91])))
	r0 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[196])))
	aE = Fn8348(m, bS+780080, 8, rX, rY, rZ, r0)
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
	r3 = m.G11
	r4 = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[197])))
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
	r7 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[198])))
	r8 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[173])))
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
	sa = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[144])))
	sb = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[145])))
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
	sd = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[199])))
	se = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[134])))
	sf = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[91])))
	sg = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[200])))
	aF = Fn8348(m, bU+780096, 8, sd, se, sf, sg)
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
	sj = m.G11
	sk = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[201])))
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
	sn = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[198])))
	so = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[177])))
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
	sq = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[144])))
	sr = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[145])))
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
	st = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[202])))
	su = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[134])))
	sv = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[91])))
	sw = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[203])))
	aG = Fn8348(m, bW+780112, 8, st, su, sv, sw)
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
	sz = m.G11
	sA = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[204])))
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
	sD = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[198])))
	sE = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[119])))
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
	sG = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[181])))
	sH = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[173])))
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
	sJ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[144])))
	sK = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[145])))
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
	sM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[205])))
	sN = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[134])))
	sO = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[91])))
	sP = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[206])))
	an = Fn8348(m, bY+780128, 8, sM, sN, sO, sP)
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
	dF = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[184])))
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
	sT = m.G11
	sU = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[207])))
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
	sX = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[140])))
	sY = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[141])))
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
	s0 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[142])))
	s1 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[143])))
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
	s3 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[144])))
	s4 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[145])))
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
	s6 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[208])))
	s7 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[134])))
	s8 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[91])))
	s9 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[209])))
	ao = Fn8348(m, b0+780144, 8, s6, s7, s8, s9)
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
	dH = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[148])))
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
	td = m.G11
	te = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[210])))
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
	th = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[211])))
	ti = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[125])))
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
	tk = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[144])))
	tl = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[145])))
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
	tn = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[212])))
	to = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[134])))
	tp = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[91])))
	tq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[213])))
	aH = Fn8348(m, b2+780160, 8, tn, to, tp, tq)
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
	tt = m.G11
	tu = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[214])))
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
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[152])))
	aN = Fn8347(m, k, ty, j, b)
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
	Fn8350(m, l, aN)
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
	tA = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[91])))
	tB = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[152])))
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
	tD = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[94])))
	kN = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[215])))
	tE = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[134])))
	s = Fn8346(m, dJ, tD, kN, kN, tE, dJ)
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
	tF = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[140])))
	tG = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[141])))
	tH = m.Env.PyDict_SetItem(m, Y, tF, tG)
	a = m.M
	if tH < kO {
		dO = kO
		goto J
	}
	kQ = 0
	kR = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[142])))
	tJ = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[143])))
	tK = m.Env.PyDict_SetItem(m, Y, tI, tJ)
	a = m.M
	if tK < kQ {
		dO = kQ
		goto J
	}
	kS = 0
	kT = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[144])))
	tM = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[145])))
	tN = m.Env.PyDict_SetItem(m, Y, tL, tM)
	a = m.M
	if tN < kS {
		dO = kS
		goto J
	}
	dL = 0
	b4 = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[216])))
	tP = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[134])))
	tQ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[91])))
	tR = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[217])))
	ap = Fn8348(m, b4+780176, dL, tO, tP, tQ, tR)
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
	dM = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[148])))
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
	tV = m.G11
	tW = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[149])))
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
	tZ = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[153])))
	t0 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[129])))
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
	t2 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[154])))
	t3 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[128])))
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
	t5 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[155])))
	t6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[131])))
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
	t8 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[144])))
	t9 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[145])))
	ua = m.Env.PyDict_SetItem(m, C, t8, t9)
	a = m.M
	if ua < dN {
		aX = aV
		aY = dN
		aZ = C
		goto i
	}
	b6 = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[218])))
	uc = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[134])))
	ud = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[91])))
	ue = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[219])))
	aI = Fn8348(m, b6+780192, 8, ub, uc, ud, ue)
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
	uh = m.G11
	ui = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[220])))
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
	ul = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[94])))
	um = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[215])))
	ld = 196
	un = m.G8
	aW = Fn8347(m, un, um, ul, s)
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
	up = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[91])))
	uq = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[215])))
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
	us = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[91])))
	ut = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[221])))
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
	m.Env.PyErr_SetString(m, uF, uD+13403)
	a = m.M
	goto f
bl:
	lQ = 0
	goto bm
}
func Fn9614(m *base.Module, l0 int32) int32 {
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
	d0 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[222])))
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
	m.Env.PyErr_SetString(m, k4, k2+97333)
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
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[222]))) = l0
	Z = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[223]))) = Z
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
	d5 = m.Env.PyImport_AddModuleRef(m, d4+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[224]))) = d5
	if d5 == 0 {
		ap = s
		goto f
	}
	d6 = m.G1
	d7 = m.Env.PyImport_AddModuleRef(m, d6+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[225]))) = d7
	if d7 == 0 {
		ap = s
		goto f
	}
	d8 = 0
	at = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[222])))
	k6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[224])))
	k7 = m.Env.PyObject_SetAttrString(m, k5, at+80526, k6)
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
	kV = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[222])))
	if kV == 0 {
		goto aY
	}
	wb = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[223])))
	if X^1|base.B2i32(wc == 0) != 0 {
		as = kV
		goto aZ
	}
	dY = m.G1
	Fn9624(m, dY+39475, W, dY+2087)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[222])))
	if kW == 0 {
		goto c
	}
	as = kW
aZ:
	wd = m.G1
	*(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[222]))) = 0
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
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[222])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av + 39480
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 43845
	d9 = b + 80
	k9 = m.Env.PyOS_snprintf(m, d9, int32(200), av+65154, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[226]))) = eb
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
	ee = m.Env.PyBytes_FromStringAndSize(m, ed+100125, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[227]))) = ee
	if ee == 0 {
		g = ec
		h = s
		i = 0
		goto b
	}
	ef = 0
	eg = m.G1
	eh = m.Env.PyUnicode_FromStringAndSize(m, eg+100125, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[228]))) = eh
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
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc+539984+ax))))
	G = ek
	aa = ld | 65280
	C = ax + 1
a5:
	if aa&1 == 0 {
		goto a6
	}
	le = m.G1
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(le+539984+C))))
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
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(lj+539376+ae))))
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
	en = lg + 539984 + C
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
	li = int32(*(*uint8)(unsafe.Add(a, uint32(lh+539984+C+2))))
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
	m.Env.PyErr_SetString(m, v9, v7+64376)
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
	*(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[229]))) = ev
	if ev == 0 {
		goto l
	}
	lo = m.G1
	ew = m.Env.PyBytes_FromStringAndSize(m, aF+15, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[230]))) = ew
	if ew == 0 {
		goto l
	}
	lp = m.G1
	ex = m.Env.PyBytes_FromStringAndSize(m, aF+31, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[231]))) = ex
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
	lr = *(*int32)(unsafe.Add(a, uint32(lq+919300+aG)))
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
	aH = lt + 920008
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
	eG = Fn9615(m, 0, eF+800224, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[232]))) = eG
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
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[232])))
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
	*(*int32)(unsafe.Add(a, uint32(lm+919300+ae+96))) = ag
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
	lv = int32(*(*int8)(unsafe.Add(a, uint32(lu+540752+ah+71))))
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
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[233])))
	if lD == 0 {
		goto z
	}
	aI = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[222])))
	lF = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[234])))
	lG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[235])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[236])))
	v5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[236]))) = v5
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
	dV = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[237])))
	v6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[237]))) = v6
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
	lJ = m.Env.PyDict_GetItemString(m, aJ, lI+39480)
	a = m.M
	if lJ != 0 {
		goto bo
	}
	eK = 0
	eL = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[222])))
	lL = m.Env.PyDict_SetItemString(m, aJ, eL+39480, lK)
	a = m.M
	if lL < eK {
		F = eK
		goto d
	}
bo:
	q = m.G1
	aK = m.G11
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[238]))) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[239]))) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[240]))) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[241]))) = q + 919988
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[242]))) = q + 919964
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[243]))) = q + 919960
	eM = 0
	lM = Fn9616(m)
	a = m.M
	if lM < eM {
		F = eM
		goto d
	}
	lN = m.G1
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[236]))) = eN
	aj = *(*int32)(unsafe.Add(a, uint32(eN)))
	if aj < 1073741824 {
		goto bp
	}
	lO = m.G1
	lP = m.G5
	*(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[237]))) = lP
C:
	aL = 0
	j = 1
	lS = Fn9617(m)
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
	*(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[237]))) = eO
	*(*int32)(unsafe.Add(a, uint32(eO))) = aj + 1
	if aj == 1073741823 {
		goto C
	}
	lR = m.G5
	*(*int32)(unsafe.Add(a, uint32(lR))) = aj + 2
	goto C
bq:
	O = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lX
	H = Fn9618(m, b+80)
	a = m.M
	if H == 0 {
		g = aL
		h = 4
		i = j
		goto b
	}
	eP = 0
	eQ = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[223])))
	lZ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[249])))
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
	l2 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[223])))
	l3 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[250])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[251])))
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
	l6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[223])))
	l7 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[252])))
	l8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[253])))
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
	ma = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[223])))
	mb = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[254])))
	mc = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[255])))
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
	me = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[223])))
	mf = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[256])))
	mg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[257])))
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
	mi = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[223])))
	mj = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[258])))
	mk = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[259])))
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
	mm = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[223])))
	mn = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[260])))
	mo = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[261])))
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
	mq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[223])))
	mr = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[262])))
	ms = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[263])))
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
	mu = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[223])))
	mv = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[264])))
	mw = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[265])))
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
	my = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[223])))
	mz = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[266])))
	mA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[267])))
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
	mC = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[223])))
	mD = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[268])))
	mE = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[269])))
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
	mG = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[223])))
	mH = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[270])))
	mI = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[271])))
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
	mK = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[223])))
	mL = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[272])))
	mM = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[273])))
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
	mO = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[223])))
	mP = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[274])))
	mQ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[275])))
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
	mS = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[223])))
	mT = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[276])))
	mU = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[277])))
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
	mW = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[223])))
	mX = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[278])))
	mY = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[279])))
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
	m0 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[223])))
	m1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[280])))
	m2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[281])))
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
	m4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[223])))
	m5 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[282])))
	m6 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[283])))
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
	m8 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[223])))
	m9 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[284])))
	na = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[285])))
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
	nc = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[223])))
	nd = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[286])))
	ne = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[287])))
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
	ng = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[223])))
	nh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[288])))
	ni = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[289])))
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
	nk = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[223])))
	nl = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[290])))
	nm = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[291])))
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
	no = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[223])))
	np = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[292])))
	nq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[293])))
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
	ns = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[223])))
	nt = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[294])))
	nu = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[295])))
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
	nw = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[223])))
	nx = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[296])))
	ny = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[297])))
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
	nA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[223])))
	nB = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[298])))
	nC = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[299])))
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
	nE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[223])))
	nF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[300])))
	nG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[301])))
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
	nI = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[223])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[302])))
	nK = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[303])))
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
	nM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[223])))
	nN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[304])))
	nO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[305])))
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
	nQ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[223])))
	nR = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[306])))
	nS = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[307])))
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
	nU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[223])))
	nV = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[308])))
	nW = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[309])))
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
	nY = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[223])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[310])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[311])))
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
	n2 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[223])))
	n3 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[312])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[313])))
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
	n6 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[223])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[314])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[315])))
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
	oa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[223])))
	ob = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[316])))
	oc = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[317])))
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
	oe = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[223])))
	of = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[318])))
	og = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[319])))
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
	oi = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[223])))
	oj = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[320])))
	ok = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[321])))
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
	om = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[223])))
	on = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[322])))
	oo = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[323])))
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
	oq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[223])))
	or = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[324])))
	os = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[325])))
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
	ou = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[223])))
	ov = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[326])))
	ow = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[327])))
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
	oy = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[223])))
	oz = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[328])))
	oA = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[329])))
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
	oC = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[223])))
	oD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[330])))
	oE = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[331])))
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
	oG = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[223])))
	oH = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[332])))
	oI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[333])))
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
	oK = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[223])))
	oL = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[334])))
	oM = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[335])))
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
	oO = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[223])))
	oP = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[336])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[337])))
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
	oS = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[223])))
	oT = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[338])))
	oU = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[339])))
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
	oW = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[223])))
	oX = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[340])))
	oY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[341])))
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
	o0 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[223])))
	o1 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[342])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[343])))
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
	o4 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[223])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[344])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[345])))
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
	o8 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[223])))
	o9 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[346])))
	pa = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[347])))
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
	pc = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[223])))
	pd = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[348])))
	pe = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[349])))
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
	pg = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[223])))
	ph = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[350])))
	pi = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[351])))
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
	pk = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[223])))
	pl = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[352])))
	pm = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[353])))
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
	po = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[223])))
	pp = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[354])))
	pq = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[355])))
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
	ps = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[223])))
	pt = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[356])))
	pu = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[357])))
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
	pw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[223])))
	px = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[358])))
	py = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[359])))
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
	pA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[223])))
	pB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[360])))
	pC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[361])))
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
	pE = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[223])))
	pF = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[362])))
	pG = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[363])))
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
	pI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[223])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[364])))
	pK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[365])))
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
	pM = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[223])))
	pN = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[366])))
	pO = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[367])))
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
	pQ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[223])))
	pR = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[368])))
	pS = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[369])))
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
	pU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[223])))
	pV = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[370])))
	pW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[371])))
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
	pY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[223])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[372])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[373])))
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
	p2 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[223])))
	p3 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[374])))
	p4 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[375])))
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
	p6 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[223])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[376])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[377])))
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
	qa = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[223])))
	qb = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[378])))
	qc = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[379])))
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
	qe = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[223])))
	qf = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[380])))
	qg = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[381])))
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
	qi = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[223])))
	qj = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[382])))
	qk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[383])))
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
	qm = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[223])))
	qn = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[384])))
	qo = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[385])))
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
	qq = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[223])))
	qr = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[386])))
	qs = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[387])))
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
	qu = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[223])))
	qv = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[388])))
	qw = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[389])))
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
	qy = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[223])))
	qz = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[390])))
	qA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[391])))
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
	t = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[223])))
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
		*(*int32)(unsafe.Add(a, uint32(b))) = f3 + 15672
		qE = m.G4
		qF = *(*int32)(unsafe.Add(a, uint32(qE)))
		qG = m.Env.PyErr_Format(m, qF, f3+99830, b)
		a = m.M
		z = 82
		A = 0
		goto e
	}
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[392])))
	f4 = Fn9619(m, t, qI, b+72, b+68)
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
	qL = Fn9620(m, u, qK, b+76, b+60, b+64, qJ)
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
	bV = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[236])))
	qM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[236]))) = qM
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
	bW = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[237])))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[237]))) = bX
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
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[237])))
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
	al = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[236])))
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
	qU = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qU
	qV = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[394])))
	gj = 0
	p = m.Env.PyObject_VectorcallMethod(m, qV, b+80, int32(-2147483646), gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	qW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9613(m, qW)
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
	v2 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[237])))
	v3 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[236])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[236])))
	q1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[236]))) = q1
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
	b0 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[237])))
	q2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[237]))) = q2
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
	q3 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[223])))
	q4 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[244])))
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
	qX = m.G9
	if p == qX {
		goto M
	}
	qY = m.G10
	if p == qY {
		goto M
	}
	qZ = m.G5
	if p != qZ {
		goto by
	}
M:
	q0 = m.G9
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
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[249])))
	w = Fn9621(m, q7)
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
	gE = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[395])))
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
	gy = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[396])))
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
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[244])))
	x = Fn9621(m, rd)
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
	J = Fn9622(m, I, b+84, -2147483648)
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
	am = Fn9622(m, ri, b+84, -2147483647)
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
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[358])))
	b5 = Fn9621(m, rk)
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
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[397])))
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
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[306])))
	b7 = Fn9621(m, rp)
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
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[398])))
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
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[298])))
	b9 = Fn9621(m, ru)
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
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[399])))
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
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[330])))
	cb = Fn9621(m, rz)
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
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[400])))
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
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[288])))
	cd = Fn9621(m, rE)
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
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[401])))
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
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[332])))
	cf = Fn9621(m, rJ)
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
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[402])))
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
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[264])))
	ch = Fn9621(m, rO)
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
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[403])))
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
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[266])))
	cj = Fn9621(m, rT)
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
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[404])))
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
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[282])))
	cl = Fn9621(m, rY)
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
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[405])))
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
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[320])))
	cn = Fn9621(m, r3)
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
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[406])))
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
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[342])))
	cp = Fn9621(m, r8)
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
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[407])))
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
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[326])))
	cr = Fn9621(m, sd)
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
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[408])))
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
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[278])))
	ct = Fn9621(m, si)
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
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[409])))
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
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[322])))
	cv = Fn9621(m, sn)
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
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[410])))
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
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[274])))
	cx = Fn9621(m, ss)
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
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[411])))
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
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[280])))
	cz = Fn9621(m, sx)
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
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[412])))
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
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[324])))
	cB = Fn9621(m, sC)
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
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[413])))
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
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[352])))
	cD = Fn9621(m, sH)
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
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[414])))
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
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[296])))
	cF = Fn9621(m, sM)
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
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[415])))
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
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[354])))
	cH = Fn9621(m, sR)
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
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[416])))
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
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[284])))
	cJ = Fn9621(m, sW)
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
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[417])))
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
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[344])))
	cL = Fn9621(m, s1)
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
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[418])))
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
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[346])))
	cN = Fn9621(m, s6)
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
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[419])))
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
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[328])))
	cP = Fn9621(m, tb)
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
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[420])))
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
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[272])))
	cR = Fn9621(m, tg)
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
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[421])))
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
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[356])))
	cT = Fn9621(m, tl)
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
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[422])))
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
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[276])))
	cV = Fn9621(m, tq)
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
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[423])))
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
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[290])))
	cX = Fn9621(m, tv)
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
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[424])))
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
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[316])))
	cZ = Fn9621(m, tA)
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
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[425])))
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
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[338])))
	c1 = Fn9621(m, tF)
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
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[426])))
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
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[308])))
	c3 = Fn9621(m, tK)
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
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[427])))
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
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[294])))
	c5 = Fn9621(m, tP)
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
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[428])))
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
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[304])))
	c7 = Fn9621(m, tU)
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
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[429])))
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
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[292])))
	c9 = Fn9621(m, tZ)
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
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[430])))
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
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[310])))
	db = Fn9621(m, t4)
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
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[431])))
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
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[318])))
	dd = Fn9621(m, t9)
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
	ub = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[432])))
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
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[340])))
	df = Fn9621(m, ue)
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
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[433])))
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
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[348])))
	dh = Fn9621(m, uj)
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
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[434])))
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
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[350])))
	dj = Fn9621(m, uo)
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
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[435])))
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
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[268])))
	dl = Fn9621(m, ut)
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
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[436])))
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
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[270])))
	dn = Fn9621(m, uy)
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
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[437])))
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
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[314])))
	dp = Fn9621(m, uD)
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
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[438])))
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
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[336])))
	dr = Fn9621(m, uI)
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
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[439])))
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
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[300])))
	dt = Fn9621(m, uN)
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
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[440])))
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
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[286])))
	dv = Fn9621(m, uS)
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
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[441])))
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
	uX = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[334])))
	dx = Fn9621(m, uX)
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
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[442])))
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
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[302])))
	dz = Fn9621(m, u2)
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
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[443])))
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
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[312])))
	dB = Fn9621(m, u7)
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
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[444])))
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
	vb = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[223])))
	vc = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[248])))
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
	ve = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[445])))
	vf = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[446])))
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
	vh = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[447])))
	vi = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[448])))
	vj = m.Env.PyDict_SetItem(m, n, vh, vi)
	a = m.M
	if vj < dF {
		d = n
		e = dE
		f = dF
		goto a
	}
	Q = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[245])))
	vl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[449])))
	vm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[223])))
	vn = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[450])))
	dG = Fn9623(m, Q+800176, vk, vl, vm, vn)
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
	vq = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[223])))
	vr = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[245])))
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
	vu = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[445])))
	vv = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[446])))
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
	vy = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[447])))
	vz = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[448])))
	vA = m.Env.PyDict_SetItem(m, vx, vy, vz)
	a = m.M
	if !(dJ <= vA) {
		g = dJ
		h = an
		i = 1
		goto b
	}
	S = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[246])))
	vC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[449])))
	vD = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[223])))
	vE = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[451])))
	y = Fn9623(m, S+800192, vB, vC, vD, vE)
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
	vG = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[223])))
	vH = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[246])))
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
	vJ = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[445])))
	vK = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[446])))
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
	vM = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[447])))
	vN = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[448])))
	vO = m.Env.PyDict_SetItem(m, o, vM, vN)
	a = m.M
	if vO < dO {
		d = o
		e = dN
		f = dO
		goto a
	}
	T = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[247])))
	vQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[449])))
	vR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[223])))
	vS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[452])))
	dP = Fn9623(m, T+800208, vP, vQ, vR, vS)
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
	vV = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[223])))
	vW = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[247])))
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
	vZ = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[223])))
	v0 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[453])))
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
	m.Env.PyErr_SetString(m, wh, wf+39475)
	a = m.M
	goto c
a0:
	kZ = 0
	goto a1
}
func Fn9852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, kc, b, dV, bA, dW, cr, dX, cs, dY, ct, dZ, kd, ke, cu, d0 int32
	var cv, d1, cw, d2, bB, kf, kg, kh, ki, kj, d3, d4, cx, cy, kk, cz int32
	var cA, aw, ax, kl, km, kn, ko, d5, aM, aN, c, bC, d6, kp, cB, kq int32
	var aO, d7, d8, kr, ks, kt, d9, cC, U, ku, kv, bD, bE, ea, eb, ec int32
	var ed, aP, ee, ay, ef, kw, eg, eh, ei, ej, ek, e, cD, aQ, kx, ky int32
	var kz, kA, el, em, en, eo, ep, kB, cE, kC, aR, eq, er, kD, kE, kF int32
	var es, cF, ae, kG, et, kH, eu, kI, kJ, w, cG, ev, ew, ex, kK, kL int32
	var bF, bG, ey, ez, eA, eB, eC, az, aS, eD, x, eE, eF, eG, eH, eI int32
	var eJ, kM, kN, kO, kP, eK, eL, eM, eN, eO, eP, kQ, eQ, kR, eR, kS int32
	var kT, H, eS, kU, eT, kV, eU, kW, kX, n, kY, kZ, k0, eV, eW, cH int32
	var k1, cI, bH, eX, I, cJ, eY, k2, cK, k3, aT, eZ, e0, k4, k5, k6 int32
	var e1, cL, e2, e3, k7, cM, k8, aU, e4, e5, k9, la, lb, e6, cN, af int32
	var lc, e7, ld, e8, le, lf, y, cO, e9, fa, fb, lg, lh, bI, bJ, fc int32
	var fd, fe, ff, fg, fh, aA, fi, z, fj, fk, cP, cQ, fl, fm, bK, li int32
	var lj, lk, ll, fn, fo, fp, fq, fr, aB, lm, cR, ag, ln, fs, cS, ft int32
	var cT, fu, lo, bL, A, B, lp, fv, lq, fw, lr, ls, aV, aW, lt, lu int32
	var lv, cU, fx, lw, cV, lx, aX, fy, fz, ly, lz, lA, fA, cW, cX, fB int32
	var lB, fC, lC, lD, lE, lF, bM, fD, fE, lG, cY, lH, aY, fF, fG, lI int32
	var lJ, lK, fH, cZ, lL, fI, lM, lN, ah, lO, fJ, lP, fK, lQ, lR, C int32
	var c0, fL, fM, fN, lS, lT, bN, bO, fO, fP, fQ, fR, fS, fT, aC, fU int32
	var D, fV, fW, fX, c1, fY, fZ, f0, lU, lV, lW, lX, f1, f2, f3, f4 int32
	var f5, f6, aD, lY, c2, ai, lZ, f7, c3, f8, c4, f9, l4, bP, aj, ak int32
	var l5, ga, l6, gb, l7, l8, v, aZ, l9, ma, mb, aE, mc, c5, al, md int32
	var gc, c6, gd, c7, ge, me, am, an, ao, mf, gf, mg, gg, mh, mi, J int32
	var gh, gi, gj, gk, mj, mk, ml, mm, bQ, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, gv, gw, aF, mn, mo, mp, bR, gx, gy, gz, i, c8, mq, mr int32
	var K, V, ms, mt, bS, bT, gA, gB, gC, gD, gE, a0, c9, gF, mu, mv int32
	var W, gG, f, gH, gI, gJ, gK, gL, gM, mw, mx, gN, gO, a1, gP, my int32
	var gQ, da, gR, gS, a2, mz, mA, mB, mC, db, gT, gU, mD, mE, mF, a3 int32
	var gV, dc, gW, gX, dd, gY, a4, a5, gZ, o, g0, g1, de, mG, df, aG int32
	var a6, g2, g3, g4, dg, mH, g5, g6, mI, mJ, mK, g7, mL, mM, g8, g9 int32
	var ha, hb, hc, hd, he, hf, hg, p, d, a7, dh, mN, mO, mP, mQ, hh int32
	var di, hi, mR, hj, mS, mT, mU, mV, a8, mW, hk, mX, mY, bU, dj, hl int32
	var a9, hm, aH, hn, dk, ho, mZ, dl, hp, m0, dm, dn, hq, ba, hr, hs int32
	var ht, hu, q, r, s, bb, bc, bd, be, hv, bV, hw, hx, hy, hz, hA int32
	var hB, hC, X, m1, m2, bW, bX, hD, hE, hF, hG, bf, aI, hH, hI, m3 int32
	var m4, Y, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, j, hS, m5, m6, hT int32
	var hU, bg, hV, m7, hW, do, hX, hY, bh, m8, m9, na, nb, dp, hZ, h0 int32
	var h1, nc, nd, ne, bi, h2, dq, h3, dr, h4, h5, bj, bk, h6, t, bY int32
	var h7, h8, ds, nf, dt, aJ, bl, h9, ia, ib, du, ng, ic, id, nh, ni int32
	var nj, dv, nk, nl, ie, ig, ih, ii, ij, ik, il, im, in, k, bm, L int32
	var dw, nm, nn, no, np, io, ip, bn, iq, ir, is, dx, it, bo, iu, bZ int32
	var iv, iw, ix, iy, b0, iz, iA, iB, iC, iD, iE, iF, dy, dz, dA, dB int32
	var dC, E, F, dD, dE, dF, iG, b1, iH, iI, iJ, iK, iL, iM, Z, nq int32
	var nr, b2, b3, iN, iO, iP, iQ, bp, aK, iR, iS, ns, nt, aa, iT, iU int32
	var iV, iW, iX, iY, iZ, i0, i1, l, i2, nu, nv, i3, i4, b4, i5, nw int32
	var i6, b5, i7, i8, bq, nx, ny, nz, nA, dG, i9, ja, jb, nB, nC, nD int32
	var br, jc, bs, jd, bt, bu, je, u, b6, jf, jg, dH, nE, dI, aL, bv int32
	var jh, ji, jj, b7, nF, jk, nG, nH, jl, jm, jn, jo, jp, nI, nJ, nK int32
	var jq, jr, js, jt, ju, jv, ab, G, bw, dJ, jw, jx, jy, ap, jz, jA int32
	var bx, jB, jC, dK, ac, ad, jD, dL, dM, g, h, b8, N, O, P, Q int32
	var R, S, T, b9, jE, jF, ca, jG, jH, cb, jI, jJ, cc, jK, jL, jM int32
	var dN, dO, dP, dQ, dR, dS, dT, cd, ce, cf, cg, ch, ci, cj, jN, jO int32
	var aq, ar, as, at, au, av, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY int32
	var ck, jZ, j0, cl, j1, j2, cm, j3, j4, by, cn, nL, nM, nN, co, j5 int32
	var j6, cp, j7, j8, cq, j9, ka, kb, bz int32
	var nO, nP int64
	_, _, _, _, _, _, _, _, _, _, _ = kh, mC, mF, mK, nb, ne, nj, nA, nD, nK, nN
	dU = 0
	kc = m.G0
	b = kc - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	dV = m.G1
	nO = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nP
	if l3 == dU {
		goto ad
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto h
	}
	if bA == 0 {
		goto ad
	}
	dW = l1 + l2<<2
	switch l2 {
	case 0:
		goto bq
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 3
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB + 31201
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bB + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB + 20997
	kf = m.G15
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, bB+99579, b+144)
	a = m.M
i:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cp == 0 {
		goto q
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < j7 {
		goto q
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = j8
	if j8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
q:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cq == 0 {
		goto r
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < j9 {
		goto r
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ka
	if ka != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
r:
	kb = m.G1
	Fn9711(m, kb+31169, 528, kb+1923)
	a = m.M
	bz = 0
j:
	m.G0 = b + 256
	return bz
h:
	co = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if co == 0 {
		goto i
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < j5 {
		goto i
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = j6
	if j6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 3
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cn + 31201
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cn + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cn + 20997
	nL = m.G15
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = m.Env.PyErr_Format(m, nM, cn+99579, b+176)
	a = m.M
	goto h
bt:
	by = ax + 2
	goto f
bu:
	by = ax + 3
	goto f
bv:
	by = l2 + cy
	goto f
k:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+212))
	c = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bC
	d6 = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[456])))
	cB = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[457])))
	kq = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kp, cB, kq)
	a = m.M
	if aO == bC {
		goto bw
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d7 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d7 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aO
	U = aO
by:
	ku = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kv = m.G23
	if ku == kv {
		goto bz
	}
	aP = U
	ee = b + 228
	ay = 0
	ef = -2147483647
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ay
	kw = Fn9706(m, aP, ee, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kw
	if ay == 0 {
		goto s
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eg {
		goto s
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eh
	if eh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ej {
		goto ag
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ek
	if ek != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if e != 0 {
		goto bB
	}
	cD = ei
ah:
	aQ = 0
	N = aQ
	O = aQ
	P = cD
	Q = aQ
	R = aQ
	S = aQ
	T = 531
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if b9 == 0 {
		goto t
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jE {
		goto t
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jF
	if jF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
t:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ca == 0 {
		goto u
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jG {
		goto u
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jH
	if jH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
u:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cb == 0 {
		goto v
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jI {
		goto v
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jJ
	if jJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
v:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cc == 0 {
		goto w
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jK {
		goto w
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jL
	if jL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
w:
	jM = m.G1
	Fn9711(m, jM+31169, T, jM+1923)
	a = m.M
	dN = N
	dO = O
	dP = P
	dQ = Q
	dR = R
	dS = S
	dT = 0
bC:
	if dO == 0 {
		aq = dN
		ar = dP
		as = dQ
		at = dR
		au = dS
		av = dT
		goto x
	}
	cd = dN
	ce = dO
	cf = dP
	cg = dQ
	ch = dR
	ci = dS
	cj = dT
bD:
	jN = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jN {
		aq = cd
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		goto x
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jO
	if jO != 0 {
		aq = cd
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		goto x
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	aq = cd
	ar = cf
	as = cg
	at = ch
	au = ci
	av = cj
x:
	if aq == 0 {
		goto y
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jP {
		goto y
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jQ
	if jQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	if as == 0 {
		goto z
	}
	jR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jR {
		goto z
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jS
	if jS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
z:
	if at == 0 {
		goto A
	}
	jT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jT {
		goto A
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jU
	if jU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	if au == 0 {
		goto B
	}
	jV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jV {
		goto B
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jW
	if jW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
B:
	if ar == 0 {
		goto C
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jX {
		goto C
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jY
	if jY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
C:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ck == 0 {
		goto D
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jZ {
		goto D
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = j0
	if j0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
D:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cl == 0 {
		goto E
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < j1 {
		goto E
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = j2
	if j2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
E:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cm == 0 {
		bz = av
		goto j
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < j3 {
		bz = av
		goto j
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = j4
	if j4 != 0 {
		bz = av
		goto j
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	bz = av
	goto j
ai:
	d3 = 3
	d4 = l2 & d3
	if d4 == d3 {
		cA = l2
		goto bE
	}
	cx = b + 208 + l2<<2
	cy = 0
bF:
	kk = *(*int32)(unsafe.Add(a, uint32(cx)))
	if kk == 0 {
		goto bv
	}
	cz = cy + 1
	if d4^cz != 3 {
		cx = cx + 4
		cy = cz
		goto bF
	}
	cA = l2 + cz
bE:
	if uint32(l2) < 3 {
		goto k
	}
	aw = b + 208 + cA<<2
	ax = cA
bG:
	kl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if kl == 0 {
		by = ax
		goto f
	}
	km = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if km != 0 {
		goto bH
	}
	by = ax + 1
	goto f
bq:
	ki = m.G1
	kj = Fn9813(m, l3, dW, b+224, b+208, l2, bA, ki+31201)
	a = m.M
	if kj < 0 {
		goto h
	}
	goto ai
ad:
	if l2 != 3 {
		goto bs
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	d0 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d0 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d1 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < d2 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = d2 + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	goto k
ae:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dZ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dZ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ct
	kd = m.G1
	ke = Fn9813(m, l3, dW, b+224, b+208, l2, bA, kd+31201)
	a = m.M
	if ke < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto ai
af:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dY + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cs
	goto ae
br:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dX {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dX + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cr
	goto af
bH:
	kn = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if kn == 0 {
		goto bt
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if ko == 0 {
		goto bu
	}
	d5 = ax + 4
	if d5 != 3 {
		aw = aw + 16
		ax = d5
		goto bG
	}
	goto k
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	kx = m.G9
	if aM == kx {
		goto aj
	}
	ky = m.G10
	if aM == ky {
		goto aj
	}
	kz = m.G5
	if aM != kz {
		goto bO
	}
aj:
	kA = m.G9
	en = base.B2i32(aM == kA)
bP:
	if en == 0 {
		goto ak
	}
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eo
	ep = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[456])))
	cE = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[458])))
	kC = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kB, cE, kC)
	a = m.M
	if aR == eo {
		goto bQ
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eq + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aR
	ae = aR
bS:
	kG = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[459])))
	kH = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if eu == 0 {
		goto bT
	}
	kI = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, ae, et)
	a = m.M
	w = kI
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = w
	cG = 532
	if w == 0 {
		dM = cG
		goto F
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ev {
		goto al
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ew
	if ew != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ex
	kK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kL = m.G23
	if kK == kL {
		goto bV
	}
	eC = b + 228
	az = ex
	aS = w
	eD = -2147483647
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = az
	x = Fn9706(m, aS, eC, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = x
	if az == 0 {
		goto G
	}
	eE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eE {
		goto G
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eF
	if eF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
G:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eH {
		goto am
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eI
	if eI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
am:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eJ
	if x == eJ {
		g = eG
		h = cG
		goto a
	}
	kM = m.G9
	if x == kM {
		goto an
	}
	kN = m.G10
	if x == kN {
		goto an
	}
	kO = m.G5
	if x != kO {
		goto bX
	}
an:
	kP = m.G9
	eM = base.B2i32(x == kP)
bY:
	eN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eN {
		goto ao
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eO
	if eO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eP
	if eM == eP {
		goto ak
	}
	kQ = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[460])))
	kR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if eR == 0 {
		goto bZ
	}
	kS = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, c, eQ)
	a = m.M
	H = kS
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = H
	eS = 0
	if H != 0 {
		goto b1
	}
	g = eS
	h = 533
a:
	b8 = 0
	N = b8
	O = e
	P = g
	Q = b8
	R = b8
	S = b8
	T = h
	goto d
bw:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto ap
	}
	kr = m.G18
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, d8, ks)
	a = m.M
	if kt != 0 {
		goto b2
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d9
	cD = d9
	goto ah
ap:
	cC = Fn9714(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cC
	if cC != 0 {
		U = cC
		goto by
	}
	cD = 0
	goto ah
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bz:
	bD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ea {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ea + 1
b3:
	eb = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eb {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eb + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bE
	ec = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ec {
		goto aq
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ed
	if ed != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	aP = bE
	ee = b + 224
	ay = bD
	ef = 2
	goto bA
bO:
	el = 0
	em = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	if el <= em {
		en = em
		goto bP
	}
	g = el
	h = 532
	goto a
F:
	g = 0
	h = dM
	goto a
ar:
	dL = 0
	N = H
	O = e
	P = eS
	Q = dL
	R = dL
	S = dL
	T = 534
	goto d
e:
	jD = 0
	N = H
	O = e
	P = ac
	Q = I
	R = jD
	S = jD
	T = ad
	goto d
l:
	ac = 0
	ad = 539
	goto e
as:
	nq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nr = m.G23
	if nq == nr {
		goto b5
	}
	bp = Z
	aK = 0
	iR = b + 224 | 4
	iS = -2147483647
b6:
	ns = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ns
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aK
	nt = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aa
	if aa == 0 {
		goto l
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iT {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = iT + 1
b7:
	iU = m.Env.PyObject_Vectorcall(m, bp, iR, iS, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = iU
	if aK == 0 {
		goto H
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iV {
		goto H
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iW
	if iW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	iX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iX {
		goto at
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iY
	if iY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iZ {
		goto au
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = i0
	if i0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
au:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i1
	if iU == i1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+240))
	i2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nu = m.G32
	if i2 == nu {
		goto b8
	}
	nv = m.G31
	if i2 != nv {
		goto b9
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if i3 != 2 {
		bq = i3
		goto av
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i5 {
		i6 = i4
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = i5 + 1
	nw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i6 = nw
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < i7 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = i7 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b5
	bt = b5
	bu = b4
aw:
	je = *(*int32)(unsafe.Add(a, uint32(l)))
	if je <= 1073741823 {
		goto cc
	}
	ab = bt
	G = bu
	bw = b + 240
m:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(bw))) = dJ
	jw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jw {
		goto ax
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jx
	if jx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ax:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jy
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jy
	ap = m.Env.PyNumber_Add(m, ab, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ap
	if ap != 0 {
		goto cd
	}
	N = G
	O = e
	P = dJ
	Q = I
	R = ab
	S = 0
	T = 542
	goto d
ak:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e2
	e3 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[456])))
	cM = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[458])))
	k8 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, k7, cM, k8)
	a = m.M
	if aU == e2 {
		goto ce
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e4 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = e4 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aU
	af = aU
cg:
	lc = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[462])))
	ld = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if e8 == 0 {
		goto ch
	}
	le = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, af, e7)
	a = m.M
	y = le
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
	cO = 544
	if y == 0 {
		dM = cO
		goto F
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e9 {
		goto ay
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fa
	if fa != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ay:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fb
	lg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lh = m.G23
	if lg == lh {
		goto cj
	}
	fg = b + 228
	fh = y
	aA = fb
	fi = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aA
	z = Fn9706(m, fh, fg, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = z
	if aA == 0 {
		goto I
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fj {
		goto I
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fk
	if fk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
I:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	fl = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fl {
		goto az
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fm
	if fm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	if z != 0 {
		goto cl
	}
	bK = 0
	N = bK
	O = e
	P = bK
	Q = bK
	R = cP
	S = bK
	T = cO
	goto d
bQ:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto aA
	}
	kD = m.G18
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_GivenExceptionMatches(m, er, kE)
	a = m.M
	if kF != 0 {
		goto cm
	}
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = es
	g = es
	h = 532
	goto a
aA:
	cF = Fn9714(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cF
	if cF != 0 {
		ae = cF
		goto bS
	}
	g = 0
	h = 532
	goto a
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bT:
	kJ = m.Env.PyObject_GetAttr(m, ae, et)
	a = m.M
	w = kJ
	goto bU
bV:
	bF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ey {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ey + 1
cn:
	ez = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ez {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ez + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bG
	eA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eA {
		goto aB
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eB
	if eB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	eC = b + 224
	az = bF
	aS = bG
	eD = 2
	goto bW
bX:
	eK = 0
	eL = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eL < eK {
		g = eK
		h = cG
		goto a
	}
	eM = eL
	goto bY
bZ:
	kT = m.Env.PyObject_GetAttr(m, c, eQ)
	a = m.M
	H = kT
	goto b0
b1:
	kU = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[463])))
	kV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(kV)+72))
	if eU == 0 {
		goto cp
	}
	kW = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, c, eT)
	a = m.M
	n = kW
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = n
	if n == 0 {
		goto ar
	}
	kY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kZ = m.G31
	if kY != kZ {
		goto aC
	}
	k0 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, n)
	a = m.M
	if k0 == 0 {
		goto aC
	}
	eV = *(*int32)(unsafe.Add(a, uint32(n)))
	if eV <= 1073741823 {
		goto cr
	}
	I = n
J:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cJ
	eY = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[456])))
	cK = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[464])))
	k3 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, k2, cK, k3)
	a = m.M
	if aT == cJ {
		goto cs
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eZ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eZ + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aT
	Z = aT
	goto as
cp:
	kX = m.Env.PyObject_GetAttr(m, c, eT)
	a = m.M
	n = kX
	goto cq
aD:
	if 1073741823 < cI {
		I = bH
		goto J
	}
	eX = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eX
	if eX != 0 {
		I = bH
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	I = bH
	goto J
aC:
	cH = m.Env.PySequence_List(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cH
	if cH == 0 {
		goto ar
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(n)))
	cI = k1
	bH = cH
	goto aD
cr:
	eW = eV + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eW
	cI = eW
	bH = n
	goto aD
cs:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto aE
	}
	k4 = m.G18
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_GivenExceptionMatches(m, e0, k5)
	a = m.M
	if k6 != 0 {
		goto cu
	}
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e1
	ac = e1
	ad = 539
	goto e
aE:
	cL = Fn9714(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cL
	if cL != 0 {
		Z = cL
		goto as
	}
	goto l
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
ce:
	e5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e5 == 0 {
		goto aF
	}
	k9 = m.G18
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, e5, la)
	a = m.M
	if lb != 0 {
		goto cv
	}
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e6
	g = e6
	h = 544
	goto a
aF:
	cN = Fn9714(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cN
	if cN != 0 {
		af = cN
		goto cg
	}
	g = 0
	h = 544
	goto a
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
ch:
	lf = m.Env.PyObject_GetAttr(m, af, e7)
	a = m.M
	y = lf
	goto ci
cj:
	bI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fc {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fc + 1
cw:
	fd = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fd {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fd + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bJ
	fe = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fe {
		goto aG
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ff
	if ff != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aG:
	fg = b + 224
	fh = bJ
	aA = bI
	fi = 2
	goto ck
cl:
	li = m.G9
	if z == li {
		goto aH
	}
	lj = m.G10
	if z == lj {
		goto aH
	}
	lk = m.G5
	if z != lk {
		goto cy
	}
aH:
	ll = m.G9
	fp = base.B2i32(z == ll)
cz:
	fq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fq {
		goto aI
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fr
	if fr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	if fp == 0 {
		goto cA
	}
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	cR = lm
cB:
	ag = *(*int32)(unsafe.Add(a, uint32(cR)))
	if ag == 0 {
		goto cC
	}
	ln = m.G5
	if ag != ln {
		goto cD
	}
cC:
	fs = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if fs != 0 {
		cR = fs
		goto cB
	}
	cS = 0
	bL = cS
	A = cS
	B = cS
cE:
	lp = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[465])))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if fw == 0 {
		goto cF
	}
	lr = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, c, fv)
	a = m.M
	aV = lr
cG:
	if aV != 0 {
		goto cH
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aW
	lt = m.G16
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = Fn9823(m, aB, lu)
	a = m.M
	if lv != 0 {
		goto cI
	}
	E = aW
	F = 546
c:
	dD = E
	dE = 0
	dF = F
aJ:
	iG = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = bL
	if b1 == 0 {
		goto K
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iH {
		goto K
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iI
	if iI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
K:
	if A == 0 {
		goto L
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iJ {
		goto L
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iK
	if iK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if B == 0 {
		goto M
	}
	iL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iL {
		goto M
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iM
	if iM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	N = 0
	O = e
	P = dD
	Q = dE
	R = cP
	S = aV
	T = dF
	goto d
cy:
	fn = 0
	fo = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if fo < fn {
		g = fn
		h = cO
		goto a
	}
	fp = fo
	goto cz
n:
	E = 0
	F = 551
	goto c
N:
	dN = 0
	dO = e
	dP = dy
	dQ = dz
	dR = dA
	dS = dB
	dT = dC
	goto bC
aK:
	m1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m2 = m.G23
	if m1 == m2 {
		goto cJ
	}
	bf = X
	aI = 0
	hH = b + 224 | 4
	hI = -2147483647
cK:
	m3 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = m3
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aI
	m4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Y
	if Y == 0 {
		goto n
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hJ {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hJ + 1
cL:
	hK = m.Env.PyObject_Vectorcall(m, bf, hH, hI, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hK
	if aI == 0 {
		goto O
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hL {
		goto O
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hM
	if hM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	hN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hN {
		goto aL
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hO
	if hO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hP {
		goto aM
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hQ
	if hQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aM:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hR
	if hK == hR {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m5 = m.G32
	if hS == m5 {
		goto cM
	}
	m6 = m.G31
	if hS != m6 {
		goto cN
	}
	hT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hT != 2 {
		bh = hT
		goto aN
	}
	hU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hV {
		hW = hU
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hV + 1
	m7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hW = m7
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bg
	do = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(do)))
	if hX <= 1073741823 {
		dr = do
		h4 = hX
		h5 = bg
		goto aO
	}
	bj = do
	bk = bg
aP:
	h6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if h6 <= 1073741823 {
		goto cP
	}
	k = bj
	bm = b + 240
	L = bk
o:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(bm))) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dw
	nm = m.G9
	if k == nm {
		goto aQ
	}
	nn = m.G10
	if k == nn {
		goto aQ
	}
	no = m.G5
	if k != no {
		goto cQ
	}
aQ:
	np = m.G9
	ip = base.B2i32(k == np)
cR:
	if ip == 0 {
		goto cS
	}
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bn
	if bn != 0 {
		goto cT
	}
	bZ = 558
P:
	dD = L
	dE = k
	dF = bZ
	goto aJ
g:
	hv = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = bP
	if bV == 0 {
		goto Q
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hw {
		goto Q
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hx
	if hx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Q:
	if ak == 0 {
		goto R
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hy {
		goto R
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hz
	if hz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
R:
	hA = 0
	if aj == hA {
		goto S
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hB {
		goto S
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hC
	if hC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	N = 0
	O = e
	P = be
	Q = bb
	R = hA
	S = bc
	T = bd
	goto d
b:
	bb = 0
	bc = q
	bd = r
	be = s
	goto g
T:
	q = i
	r = V
	s = 0
	goto b
aR:
	if hn == 0 {
		goto cU
	}
	dk = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dk
	if dk != 0 {
		goto cV
	}
	bb = d
	bc = i
	bd = 588
	be = p
	goto g
U:
	bU = 0
	dj = m.Env.PyList_New(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dj
	hl = 591
	if dj == bU {
		g = bU
		h = hl
		goto a
	}
	a9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a9
	if a9 == 0 {
		g = bU
		h = hl
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hm {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hm + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = dj
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = c
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aH
	dy = aH
	dz = aH
	dA = aH
	dB = aH
	dC = a9
	goto N
aS:
	lO = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[462])))
	lP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if fK == 0 {
		goto cX
	}
	lQ = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, ah, fJ)
	a = m.M
	C = lQ
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = C
	c0 = 560
	if C == 0 {
		dM = c0
		goto F
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fL {
		goto aT
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fM
	if fM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aT:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fN
	lS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lT = m.G23
	if lS == lT {
		goto cZ
	}
	fS = b + 228
	fT = C
	aC = fN
	fU = -2147483647
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aC
	D = Fn9706(m, fT, fS, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = D
	if aC == 0 {
		goto V
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fV {
		goto V
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fW
	if fW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
V:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fX
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	fY = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fY {
		goto aU
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = fZ
	if fZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aU:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f0
	if D == f0 {
		g = fX
		h = c0
		goto a
	}
	lU = m.G9
	if D == lU {
		goto aV
	}
	lV = m.G10
	if D == lV {
		goto aV
	}
	lW = m.G5
	if D != lW {
		goto c1
	}
aV:
	lX = m.G9
	f3 = base.B2i32(D == lX)
c2:
	f4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f4 {
		goto aW
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f5
	if f5 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aW:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f6
	if f3 == f6 {
		goto U
	}
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	c2 = lY
c3:
	ai = *(*int32)(unsafe.Add(a, uint32(c2)))
	if ai == 0 {
		goto c4
	}
	lZ = m.G5
	if ai != lZ {
		goto c5
	}
c4:
	f7 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if f7 != 0 {
		c2 = f7
		goto c3
	}
	c3 = 0
	bP = c3
	aj = c3
	ak = c3
c6:
	l5 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[465])))
	l6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if gb == 0 {
		goto c7
	}
	l7 = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, e, ga)
	a = m.M
	v = l7
c8:
	if v != 0 {
		goto c9
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aZ
	l9 = m.G16
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = Fn9823(m, aD, ma)
	a = m.M
	if mb != 0 {
		goto da
	}
	q = 0
	r = 565
	s = aZ
	goto b
db:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9688(m, lL)
	a = m.M
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fI
	lM = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn9688(m, lM)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn9688(m, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fI
	Fn9828(m, aB, A, bL, B)
	a = m.M
	goto U
cA:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fD
	fE = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[456])))
	cY = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[458])))
	lH = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, lG, cY, lH)
	a = m.M
	if aY == fD {
		goto dc
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fF {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fF + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aY
	ah = aY
	goto aS
cD:
	ft = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ft {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ft + 1
de:
	cT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fu {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fu + 1
df:
	lo = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	bL = ag
	A = cT
	B = lo
	goto cE
cF:
	ls = m.Env.PyObject_GetAttr(m, c, fv)
	a = m.M
	aV = ls
	goto cG
cI:
	cX = m.G1
	Fn9711(m, cX+31169, 546, cX+1923)
	a = m.M
	Fn9824(m, aB, b+244, b+240, b+248)
	a = m.M
	fB = 0
	lB = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[466])))
	fC = Fn9830(m, aN, lB)
	a = m.M
	if fB <= fC {
		goto dg
	}
	E = fB
	F = 548
	goto c
cH:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cU
	fx = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[456])))
	cV = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[464])))
	lx = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, lw, cV, lx)
	a = m.M
	if aX == cU {
		goto dh
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fy {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fy + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aX
	X = aX
	goto aK
dh:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto aX
	}
	ly = m.G18
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, fz, lz)
	a = m.M
	if lA != 0 {
		goto dj
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fA
	E = fA
	F = 551
	goto c
aX:
	cW = Fn9714(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cW
	if cW != 0 {
		X = cW
		goto aK
	}
	goto n
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
dg:
	if fC == 0 {
		goto db
	}
	lC = m.Env.PyThreadState_Get(m)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	lF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn9738(m, lC, lD, lE, lF)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bM
	E = bM
	F = 549
	goto c
dc:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto aY
	}
	lI = m.G18
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, fG, lJ)
	a = m.M
	if lK != 0 {
		goto dk
	}
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fH
	g = fH
	h = 560
	goto a
aY:
	cZ = Fn9714(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cZ
	if cZ != 0 {
		ah = cZ
		goto aS
	}
	g = 0
	h = 560
	goto a
dk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cX:
	lR = m.Env.PyObject_GetAttr(m, ah, fJ)
	a = m.M
	C = lR
	goto cY
cZ:
	bN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fO {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fO + 1
dl:
	fP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fP {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fP + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bO
	fQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fQ {
		goto aZ
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fR
	if fR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aZ:
	fS = b + 224
	fT = bO
	aC = bN
	fU = 2
	goto c0
c1:
	f1 = 0
	f2 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if f2 < f1 {
		g = f1
		h = c0
		goto a
	}
	f3 = f2
	goto c2
c5:
	f8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f8 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = f8 + 1
dn:
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < f9 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = f9 + 1
do:
	l4 = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	bP = ai
	aj = l4
	ak = c4
	goto c6
c7:
	l8 = m.Env.PyObject_GetAttr(m, e, ga)
	a = m.M
	v = l8
	goto c8
dp:
	Fn9828(m, aE, an, am, ao)
	a = m.M
	q = v
	r = 579
	s = aF
	goto b
da:
	di = m.G1
	Fn9711(m, di+31169, 565, di+1923)
	a = m.M
	Fn9824(m, aD, b+244, b+252, b+240)
	a = m.M
	hi = 0
	mR = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[466])))
	hj = Fn9830(m, aN, mR)
	a = m.M
	if hi <= hj {
		goto dq
	}
	q = 0
	r = 567
	s = hi
	goto b
c9:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	c5 = mc
dr:
	al = *(*int32)(unsafe.Add(a, uint32(c5)))
	if al == 0 {
		goto ds
	}
	md = m.G5
	if al != md {
		goto dt
	}
ds:
	gc = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if gc != 0 {
		c5 = gc
		goto dr
	}
	c6 = 0
	am = c6
	an = c6
	ao = c6
du:
	mf = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[467])))
	mg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if gg == 0 {
		goto dv
	}
	mh = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, c, gf)
	a = m.M
	J = mh
dw:
	if J == 0 {
		goto a0
	}
	gh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+52))
	gj = *(*int32)(unsafe.Add(a, uint32(gh)+56))
	if gj == 0 {
		goto a1
	}
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	if gk == 0 {
		goto a1
	}
	mj = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, v, J)
	a = m.M
	bQ = mj
a2:
	if bQ == 0 {
		goto a0
	}
	gl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gl {
		goto a3
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gm
	if gm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gn {
		goto a4
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gp
	if gp != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a4:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gq
	if an == gq {
		goto W
	}
	gr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gr {
		goto W
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gs
	if gs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
W:
	if am == 0 {
		goto X
	}
	gt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gt {
		goto X
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gu
	if gu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	if ao == 0 {
		goto Y
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gv {
		goto Y
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gw
	if gw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Y:
	i = bQ
dx:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c8
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[464])))
	K = Fn9701(m, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = K
	V = 584
	if K == c8 {
		q = i
		r = V
		s = c8
		goto b
	}
	ms = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mt = m.G23
	if ms == mt {
		goto dy
	}
	gE = -2147483647
	a0 = K
	c9 = 0
	gF = b + 224 | 4
dz:
	mu = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mu
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c9
	mv = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = W
	if W == 0 {
		goto T
	}
	gG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gG {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gG + 1
dA:
	f = m.Env.PyObject_Vectorcall(m, a0, gF, gE, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	Fn9688(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gH {
		goto a5
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gI
	if gI != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gJ {
		goto a6
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gK
	if gK != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a6:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gL
	if f == gL {
		goto T
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mw = m.G32
	if gM == mw {
		goto dB
	}
	mx = m.G31
	if gM != mx {
		goto dC
	}
	gN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gN != 2 {
		a2 = gN
		goto a7
	}
	gO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gP {
		gQ = gO
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gP + 1
	my = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gQ = my
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a1
	da = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(da)))
	if gR <= 1073741823 {
		gX = a1
		dd = da
		gY = gR
		goto a8
	}
	a4 = a1
	a5 = da
a9:
	gZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if gZ <= 1073741823 {
		goto dE
	}
	p = a4
	d = a5
	a7 = b + 252
p:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(a7))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dh
	mN = m.G9
	if d == mN {
		goto ba
	}
	mO = m.G10
	if d == mO {
		goto ba
	}
	mP = m.G5
	if d != mP {
		goto dF
	}
ba:
	mQ = m.G9
	hn = base.B2i32(d == mQ)
	goto aR
dt:
	gd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gd {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gd + 1
dG:
	c7 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ge {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = ge + 1
dH:
	me = m.Env.PyException_GetTraceback(m, al)
	a = m.M
	am = al
	an = c7
	ao = me
	goto du
dv:
	mi = m.Env.PyObject_GetAttr(m, c, gf)
	a = m.M
	J = mi
	goto dw
a0:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aF
	Fn9688(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aF
	mn = m.G15
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = Fn9823(m, aE, mo)
	a = m.M
	if mp == aF {
		goto dp
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = gx
	if bR == gx {
		goto Z
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gy {
		goto Z
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gz
	if gz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Z:
	Fn9828(m, aE, an, am, ao)
	a = m.M
	i = v
	goto dx
a1:
	if gi == 0 {
		goto dI
	}
	mk = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	if mk != 0 {
		ml = Fn9719(m, v, J)
		a = m.M
		bQ = ml
		goto a2
	}
dI:
	mm = Fn9720(m, v, J)
	a = m.M
	bQ = mm
	goto a2
dy:
	bS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gA {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = gA + 1
dJ:
	gB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gB {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = gB + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bT
	gC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gC {
		goto bb
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gD
	if gD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bb:
	gE = 2
	a0 = bT
	c9 = bS
	gF = b + 224
	goto dz
bc:
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	p = he
	d = hf
	a7 = hg
	goto p
dE:
	hb = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hb
	hc = b + 252
	if hb != 0 {
		p = a4
		d = a5
		a7 = hc
		goto p
	}
	hd = f
	he = a4
	hf = a5
	hg = hc
	goto bc
dC:
	o = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = o
	if o == 0 {
		goto T
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g0 {
		goto bd
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g1
	if g1 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bd:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = de
	mG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	df = *(*int32)(unsafe.Add(a, uint32(mG)+112))
	aG = m.T0[df].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aG
	if aG == de {
		g2 = de
		goto dL
	}
	a6 = m.T0[df].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a6
	if a6 != 0 {
		goto dM
	}
	g2 = 1
dL:
	g3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g3 {
		goto be
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g4
	if g4 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
be:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dg
	mH = Fn9835(m)
	a = m.M
	if mH != 0 {
		q = i
		r = V
		s = dg
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g2
	g5 = m.G1
	if aG != 0 {
		goto dN
	}
	g6 = 20997
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g5 + g6
	mI = m.G26
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_Format(m, mJ, g5+42843, b+32)
	a = m.M
	q = i
	r = V
	s = dg
	goto b
a8:
	*(*int32)(unsafe.Add(a, uint32(dd))) = gY + 1
	a4 = gX
	a5 = dd
	goto a9
dP:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a3
	gV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gV {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gV + 1
dQ:
	dc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741824 <= gW {
		a4 = a3
		a5 = dc
		goto a9
	}
	gX = a3
	dd = dc
	gY = gW
	goto a8
a7:
	if a2 < 3 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	mz = m.G1
	mA = m.G26
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_Format(m, mB, mz+99663, b)
	a = m.M
	q = i
	r = V
	s = 0
	goto b
dB:
	gS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gS == 2 {
		goto dP
	}
	a2 = gS
	goto a7
dR:
	db = 0
	if a2 < db {
		q = i
		r = V
		s = db
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	gT = m.G1
	if a2 != 0 {
		goto dS
	}
	gU = 20997
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gT + gU
	mD = m.G26
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_Format(m, mE, gT+42843, b+16)
	a = m.M
	q = i
	r = V
	s = db
	goto b
dS:
	gU = 100125
	goto dT
dM:
	g7 = 0
	mL = m.T0[df].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	mM = Fn9834(m, mL)
	a = m.M
	if mM < g7 {
		q = i
		r = V
		s = g7
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if g8 <= 1073741823 {
		goto dU
	}
	p = aG
	d = a6
	a7 = b + 248
	goto p
dN:
	g6 = 100125
	goto dO
dU:
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g9
	ha = b + 248
	if g9 == 0 {
		hd = o
		he = aG
		hf = a6
		hg = ha
		goto bc
	}
	p = aG
	d = a6
	a7 = ha
	goto p
dF:
	hh = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= hh {
		hn = hh
		goto aR
	}
	bb = d
	bc = i
	bd = 587
	be = p
	goto g
dq:
	if hj != 0 {
		mS = m.Env.PyThreadState_Get(m)
		a = m.M
		mT = *(*int32)(unsafe.Add(a, uint32(b)+244))
		mU = *(*int32)(unsafe.Add(a, uint32(b)+252))
		mV = *(*int32)(unsafe.Add(a, uint32(b)+240))
		Fn9738(m, mS, mT, mU, mV)
		a = m.M
		a8 = 0
		*(*int32)(unsafe.Add(a, uint32(b)+252)) = a8
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = a8
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = a8
		q = a8
		r = 568
		s = a8
		goto b
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9688(m, mW)
	a = m.M
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hk
	mX = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9688(m, mX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hk
	mY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn9688(m, mY)
	a = m.M
	Fn9828(m, aD, ak, bP, aj)
	a = m.M
	goto U
bf:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu
	Fn9828(m, aD, ak, bP, aj)
	a = m.M
	dy = p
	dz = d
	dA = hu
	dB = i
	dC = ht
	goto N
cU:
	dn = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dn
	hq = 589
	if dn != 0 {
		goto dV
	}
	bb = d
	bc = i
	bd = hq
	be = p
	goto g
cV:
	ho = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ho {
		dl = dk
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ho + 1
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dl = mZ
dW:
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = p
	hp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hp {
		dm = dl
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hp + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dm = m0
dX:
	*(*int32)(unsafe.Add(a, uint32(dm)+20)) = d
	hs = b + 252
	ht = dm
	goto bf
dV:
	ba = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ba
	if ba == 0 {
		bb = d
		bc = i
		bd = hq
		be = p
		goto g
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hr {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hr + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = dn
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	hs = b + 244
	ht = ba
	goto bf
cJ:
	bW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hD {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = hD + 1
dZ:
	hE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hE {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = hE + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bX
	hF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hF {
		goto bg
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hG
	if hG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bg:
	bf = bX
	aI = bW
	hH = b + 224
	hI = 2
	goto cK
bh:
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
	k = ik
	bm = im
	L = in
	goto o
cP:
	ii = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ii
	ij = b + 240
	if ii != 0 {
		k = bj
		bm = ij
		L = bk
		goto o
	}
	ik = bj
	il = j
	im = ij
	in = bk
	goto bh
cN:
	t = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = t
	bY = 551
	if t != 0 {
		goto d1
	}
	E = 0
	F = bY
	goto c
aO:
	*(*int32)(unsafe.Add(a, uint32(dr))) = h4 + 1
	bj = dr
	bk = h5
	goto aP
d2:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bi
	h2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < h2 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = h2 + 1
d3:
	dq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741824 <= h3 {
		bj = dq
		bk = bi
		goto aP
	}
	dr = dq
	h4 = h3
	h5 = bi
	goto aO
aN:
	if bh < 3 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	m8 = m.G1
	m9 = m.G26
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_Format(m, na, m8+99663, b+48)
	a = m.M
	goto n
cM:
	hY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hY == 2 {
		goto d2
	}
	bh = hY
	goto aN
d4:
	dp = 0
	hZ = 551
	if bh < dp {
		E = dp
		F = hZ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	h0 = m.G1
	if bh != 0 {
		goto d5
	}
	h1 = 20997
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h0 + h1
	nc = m.G26
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_Format(m, nd, h0+42843, b+64)
	a = m.M
	E = dp
	F = hZ
	goto c
d5:
	h1 = 100125
	goto d6
d1:
	h7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h7 {
		goto bi
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h8
	if h8 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bi:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ds
	nf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(nf)+112))
	aJ = m.T0[dt].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aJ
	if aJ == ds {
		h9 = ds
		goto d7
	}
	bl = m.T0[dt].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bl
	if bl != 0 {
		goto d8
	}
	h9 = 1
d7:
	ia = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ia {
		goto bj
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ib
	if ib != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bj:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = du
	ng = Fn9835(m)
	a = m.M
	if ng != 0 {
		E = du
		F = bY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h9
	ic = m.G1
	if aJ != 0 {
		goto d9
	}
	id = 20997
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ic + id
	nh = m.G26
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_Format(m, ni, ic+42843, b+80)
	a = m.M
	E = du
	F = bY
	goto c
d8:
	dv = 0
	nk = m.T0[dt].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	nl = Fn9834(m, nk)
	a = m.M
	if nl < dv {
		dD = dv
		dE = dv
		dF = bY
		goto aJ
	}
	ie = *(*int32)(unsafe.Add(a, uint32(t)))
	if ie <= 1073741823 {
		goto eb
	}
	k = bl
	bm = b + 252
	L = aJ
	goto o
d9:
	id = 100125
	goto ea
eb:
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ig
	ih = b + 252
	if ig == 0 {
		ik = bl
		il = t
		im = ih
		in = aJ
		goto bh
	}
	k = bl
	bm = ih
	L = aJ
	goto o
bk:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = bL
	if b0 == ix {
		goto aa
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iz {
		goto aa
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iA
	if iA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aa:
	if A == 0 {
		goto ab
	}
	iB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iB {
		goto ab
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iC
	if iC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	iD = 0
	if B == iD {
		goto ac
	}
	iE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iE {
		goto ac
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iF
	if iF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	dy = L
	dz = k
	dA = iD
	dB = aV
	dC = iw
	goto N
cQ:
	io = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= io {
		ip = io
		goto cR
	}
	bZ = 554
	goto P
cS:
	is = 0
	dx = m.Env.PyList_New(m, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dx
	it = 559
	if dx == is {
		bZ = it
		goto P
	}
	bo = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bo
	if bo == 0 {
		bZ = it
		goto P
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iu {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iu + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = dx
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	iv = b + 244
	iw = bo
	goto bk
cT:
	iq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iq {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = iq + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = L
	ir = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ir {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ir + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = k
	iv = b + 240
	iw = bn
	goto bk
b5:
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iN {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = iN + 1
ef:
	iO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iO {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = iO + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b3
	iP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iP {
		goto bl
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iQ
	if iQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bl:
	bp = b3
	aK = b2
	iR = b + 224
	iS = 2
	goto b6
bm:
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
	ab = jt
	G = ju
	bw = jv
	goto m
cc:
	jq = je + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jq
	jr = b + 240
	if jq != 0 {
		ab = bt
		G = bu
		bw = jr
		goto m
	}
	js = l
	jt = bt
	ju = bu
	jv = jr
	goto bm
b9:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = u
	b6 = 539
	if u != 0 {
		goto eh
	}
	ac = 0
	ad = b6
	goto e
ei:
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = br
	jc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jc {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = jc + 1
ej:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bs
	jd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jd {
		bt = bs
		bu = br
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = jd + 1
	bt = bs
	bu = br
	goto aw
av:
	if bq < 3 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	nx = m.G1
	ny = m.G26
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = m.Env.PyErr_Format(m, nz, nx+99663, b+96)
	a = m.M
	goto l
b8:
	i8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if i8 == 2 {
		goto ei
	}
	bq = i8
	goto av
ek:
	dG = 0
	i9 = 539
	if bq < dG {
		ac = dG
		ad = i9
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	ja = m.G1
	if bq != 0 {
		goto el
	}
	jb = 20997
em:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ja + jb
	nB = m.G26
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = m.Env.PyErr_Format(m, nC, ja+42843, b+112)
	a = m.M
	ac = dG
	ad = i9
	goto e
el:
	jb = 100125
	goto em
eh:
	jf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jf {
		goto bn
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jg
	if jg != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bn:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dH
	nE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(nE)+112))
	aL = m.T0[dI].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aL
	if aL == dH {
		jh = dH
		goto en
	}
	bv = m.T0[dI].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bv
	if bv != 0 {
		goto eo
	}
	jh = 1
en:
	ji = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ji {
		goto bo
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jj
	if jj != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bo:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b7
	nF = Fn9835(m)
	a = m.M
	if nF != b7 {
		ac = b7
		ad = b6
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jh
	jo = m.G1
	if aL != 0 {
		goto ep
	}
	jp = 20997
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jo + jp
	nI = m.G26
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, jo+42843, b+128)
	a = m.M
	ac = b7
	ad = b6
	goto e
eo:
	jk = 0
	nG = m.T0[dI].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	nH = Fn9834(m, nG)
	a = m.M
	if nH < jk {
		ac = jk
		ad = b6
		goto e
	}
	jl = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(jl <= 1073741823) {
		ab = bv
		G = aL
		bw = b + 252
		goto m
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jm
	jn = b + 252
	if jm == 0 {
		js = u
		jt = bv
		ju = aL
		jv = jn
		goto bm
	}
	ab = bv
	G = aL
	bw = jn
	goto m
ep:
	jp = 100125
	goto eq
cd:
	jz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jz {
		goto bp
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jA
	if jA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bp:
	bx = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bx
	if bx == 0 {
		N = G
		O = e
		P = dJ
		Q = ap
		R = ab
		S = 0
		T = 543
		goto d
	}
	jB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jB {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = jB + 1
er:
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = G
	jC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jC {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = jC + 1
es:
	*(*int32)(unsafe.Add(a, uint32(bx)+20)) = ap
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dK
	cd = G
	ce = e
	cf = dK
	cg = ap
	ch = ab
	ci = dK
	cj = bx
	goto bD
}
