//go:build !arm64 && !amd64

package p34

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p33"
	"unsafe"
)

func Fn1238(m *base.Module, l0 int32) int32 {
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
	fA = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[0]))) = l0
	di = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[1]))) = di
	dV = 0
	if di != 0 {
		goto b8
	}
	c = dV
	d = 1
a:
	uO = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[0])))
	if nM == 0 {
		goto b9
	}
	uP = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[1])))
	if c^1|base.B2i32(uQ == 0) != 0 {
		dU = nM
		goto ca
	}
	fy = m.G1
	Fn1256(m, fy+45029, d, fy+2682)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[0])))
	if nN == 0 {
		goto h
	}
	dU = nN
ca:
	uR = m.G1
	*(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[0]))) = 0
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
	uX = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[0])))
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
	m.Env.PyErr_SetString(m, nV, nT+119610)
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
	fF = m.Env.PyImport_AddModuleRef(m, fE+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[2]))) = fF
	if fF == 0 {
		c = dV
		d = 1
		goto a
	}
	fG = m.G1
	fH = m.Env.PyImport_AddModuleRef(m, fG+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[3]))) = fH
	if fH == 0 {
		c = dV
		d = 1
		goto a
	}
	fI = 0
	dW = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[0])))
	nX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[2])))
	nY = m.Env.PyObject_SetAttrString(m, nW, dW+93996, nX)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dY + 45034
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dY + 53884
	fK = b + 48
	n0 = m.Env.PyOS_snprintf(m, fK, int32(200), dY+71310, b+fJ)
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
	*(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[4]))) = fN
	if fN == 0 {
		c = fM
		d = 1
		goto a
	}
	fO = 0
	fP = m.G1
	fQ = m.Env.PyBytes_FromStringAndSize(m, fP+122704, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[5]))) = fQ
	if fQ == 0 {
		c = fO
		d = 1
		goto a
	}
	fR = 0
	fS = m.G1
	fT = m.Env.PyUnicode_FromStringAndSize(m, fS+122704, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[6]))) = fT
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
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(n3+173840+d1))))
	bN = fV
	dj = n4 | 65280
	ba = d1 + 1
cg:
	if dj&1 == 0 {
		goto ch
	}
	n5 = m.G1
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n5+173840+ba))))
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
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(oa+173488+dn))))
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
	fY = n7 + 173840 + ba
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
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(n8+173840+ba+2))))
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
	m.Env.PyErr_SetString(m, uN, uL+70322)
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
	*(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[7]))) = f6
	if f6 == 0 {
		goto i
	}
	of = m.G1
	f7 = m.Env.PyBytes_FromStringAndSize(m, aP+9, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[8]))) = f7
	if f7 == 0 {
		goto i
	}
	og = m.G1
	f8 = m.Env.PyBytes_FromStringAndSize(m, aP+20, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[9]))) = f8
	if f8 == 0 {
		goto i
	}
	oh = m.G1
	f9 = m.Env.PyBytes_FromStringAndSize(m, aP+27, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[10]))) = f9
	if f9 == 0 {
		goto i
	}
	oi = m.G1
	ga = m.Env.PyBytes_FromStringAndSize(m, aP+52, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[11]))) = ga
	if ga == 0 {
		goto i
	}
	oj = m.G1
	gb = m.Env.PyBytes_FromStringAndSize(m, aP+57, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[12]))) = gb
	if gb == 0 {
		goto i
	}
	ok = m.G1
	gc = m.Env.PyBytes_FromStringAndSize(m, aP+77, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[13]))) = gc
	if gc == 0 {
		goto i
	}
	ol = m.G1
	gd = m.Env.PyBytes_FromStringAndSize(m, aP+155, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[14]))) = gd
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
	on = *(*int32)(unsafe.Add(a, uint32(om+908036+d9)))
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
	gj = Fn1239(m, 0, gi+748032, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[15]))) = gj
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
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(od+908036+dn+128))) = dp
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
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[16])))
	if ow == 0 {
		goto cu
	}
	ea = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[0])))
	oy = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[17])))
	oz = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[18])))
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
	oC = m.Env.PyDict_GetItemString(m, eb, oB+45034)
	a = m.M
	if oC != 0 {
		goto cv
	}
	gn = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[0])))
	oE = m.Env.PyDict_SetItemString(m, eb, gn+45034, oD)
	a = m.M
	if oE < 0 {
		goto f
	}
cv:
	oF = Fn1240(m)
	a = m.M
	if oF < 0 {
		goto f
	}
	oG = Fn1241(m)
	a = m.M
	if oG < 0 {
		goto f
	}
	oH = Fn1242(m)
	a = m.M
	if oH < 0 {
		goto f
	}
	oI = Fn1243(m)
	a = m.M
	if oI < 0 {
		goto f
	}
	bb = 1
	ec = 0
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[19])))
	bO = Fn1244(m, oK, ec, ec)
	a = m.M
	if bO == 0 {
		c = bb
		d = 4
		goto a
	}
	gp = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[1])))
	oM = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[19])))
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
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[20])))
	bP = Fn1244(m, oP, dq, dq)
	a = m.M
	if bP == 0 {
		c = bb
		d = 5
		goto a
	}
	gs = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[1])))
	oR = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[20])))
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
	oT = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oT
	uY = *(*int64)(unsafe.Add(a, uint32(ed)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = uY
	oU = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[23])))
	L = Fn1244(m, oU, b+48, 3)
	a = m.M
	if L == 0 {
		c = bb
		d = 6
		goto a
	}
	ee = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[24])))
	gw = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[22])))
	bQ = 6
	gx = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[21])))
	bR = Fn1245(m, L, gx)
	a = m.M
	if bR == 0 {
		a7 = L
		a8 = bQ
		a9 = dq
		goto k
	}
	gy = 0
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[1])))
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
	bS = Fn1245(m, L, gw)
	a = m.M
	if bS == 0 {
		ff = L
		fg = bQ
		goto E
	}
	gB = 0
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[1])))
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
	bT = Fn1245(m, L, gv)
	a = m.M
	if bT == 0 {
		ff = L
		fg = bQ
		goto E
	}
	gE = 0
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[1])))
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
	o4 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[26])))
	bc = Fn1244(m, o5, b+48, 1)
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
	gL = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[25])))
	bU = Fn1245(m, bc, gL)
	a = m.M
	if bU == 0 {
		ff = bc
		fg = gK
		goto E
	}
	gM = 0
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[1])))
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
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[20])))
	aQ = Fn1246(m, pb)
	a = m.M
	if aQ == 0 {
		goto ao
	}
	pc = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[27])))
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
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ph
	bW = Fn1247(m, bV, b+52, -2147483647)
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
	pi = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[1])))
	pj = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[28])))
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
	pl = m.G26
	pm = m.G28
	bX = Fn1248(m, pm, pl)
	a = m.M
	if bX == 0 {
		c = 1
		d = 12
		goto a
	}
	pn = m.G26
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
	po = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[1])))
	pp = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[29])))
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
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[19])))
	aR = Fn1246(m, ps)
	a = m.M
	if aR == 0 {
		c = 1
		d = 15
		goto a
	}
	pt = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[30])))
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
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[20])))
	aS = Fn1246(m, py)
	a = m.M
	if aS == bZ {
		a7 = ah
		a8 = ck
		a9 = bZ
		goto k
	}
	pz = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[31])))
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
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[28])))
	b0 = Fn1246(m, pE)
	a = m.M
	if b0 == 0 {
		fh = ah
		fi = ck
		fj = bZ
		fk = aT
		goto D
	}
	b1 = Fn1248(m, aT, b0)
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
	tP = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[32])))
	tQ = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[28])))
	tR = m.Env.PyDict_SetItem(m, Q, tP, tQ)
	a = m.M
	if tR < lD {
		cK = lD
		goto q
	}
	lF = 0
	lG = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[33])))
	tT = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[34])))
	tU = m.Env.PyDict_SetItem(m, Q, tS, tT)
	a = m.M
	if tU < lF {
		cK = lF
		goto q
	}
	lH = 0
	lI = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[35])))
	tW = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[36])))
	tX = m.Env.PyDict_SetItem(m, Q, tV, tW)
	a = m.M
	if tX < lH {
		cK = lH
		goto q
	}
	eE = 0
	lJ = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[37])))
	tZ = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[38])))
	t0 = m.Env.PyDict_SetItem(m, Q, tY, tZ)
	a = m.M
	if t0 < eE {
		cK = eE
		goto q
	}
	cF = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[39])))
	t2 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[40])))
	t3 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[1])))
	t4 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[41])))
	T = Fn1252(m, cF+748000, t1, t2, t3, t4)
	a = m.M
	if T == 0 {
		cK = eE
		goto q
	}
	t5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	eF = 0
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[42])))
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
	g = Fn1249(m, s)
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
	k = Fn1250(m, g)
	a = m.M
	if k == 0 {
		m5 = g
		m6 = 15
		m7 = ho
		m8 = s
		goto ap
	}
	eh = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[43])))
	pF = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[40])))
	pG = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[44])))
	f = Fn1251(m, k, g, hp, hp, pF, pG)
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
	pI = m.Env.PyDict_SetItemString(m, f, pH+95045, s)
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
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[19])))
	aU = Fn1246(m, pK)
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
	hu = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[45])))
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
	pP = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[32])))
	pQ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[28])))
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
	pS = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[46])))
	pT = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[47])))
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
	pV = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[37])))
	pW = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[48])))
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
	pY = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[49])))
	pZ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[40])))
	p0 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[1])))
	p1 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[50])))
	bd = Fn1252(m, cm+747888, pY, pZ, p0, p1)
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
	be = Fn1247(m, ai, b+52, -2147483647)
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
	hH = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[51])))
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
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[19])))
	aV = Fn1246(m, p9)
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
	hM = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[45])))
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
	qe = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[32])))
	qf = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[28])))
	qg = m.Env.PyDict_SetItem(m, aj, qe, qf)
	a = m.M
	if qg < hQ {
		dJ = aj
		dK = hQ
		goto s
	}
	ek = 0
	hS = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[37])))
	qi = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[52])))
	qj = m.Env.PyDict_SetItem(m, aj, qh, qi)
	a = m.M
	if qj < ek {
		dJ = aj
		dK = ek
		goto s
	}
	cp = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[53])))
	ql = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[40])))
	qm = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[1])))
	qn = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[54])))
	bg = Fn1252(m, cp+747904, qk, ql, qm, qn)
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
	bh = Fn1247(m, bf, b+52, -2147483647)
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
	hX = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[55])))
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
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[43])))
	bi = Fn1253(m, k, qv, g, f)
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
	qx = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[1])))
	qy = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[43])))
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
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[19])))
	aW = Fn1246(m, qB)
	a = m.M
	if aW == 0 {
		c = 1
		d = 46
		goto a
	}
	qC = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[30])))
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
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[20])))
	aX = Fn1246(m, qH)
	a = m.M
	if aX == 0 {
		bw = 46
		bx = ak
		by = 0
		goto l
	}
	qI = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[31])))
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
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[28])))
	b2 = Fn1246(m, qN)
	a = m.M
	if b2 == 0 {
		aF = 46
		aG = aY
		aH = 0
		aI = ak
		goto g
	}
	b3 = Fn1248(m, aY, b2)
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
	i = Fn1249(m, t)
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
	o = Fn1250(m, i)
	a = m.M
	if o == en {
		cY = t
		cZ = ds
		c0 = en
		c1 = i
		goto m
	}
	eo = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[56])))
	qO = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[40])))
	qP = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[57])))
	l = Fn1251(m, o, i, iw, iw, qO, qP)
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
	qR = m.Env.PyDict_SetItemString(m, l, qQ+95045, t)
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
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[19])))
	aZ = Fn1246(m, qT)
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
	iB = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[45])))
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
	qY = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[32])))
	qZ = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[28])))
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
	q1 = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[46])))
	q2 = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[47])))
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
	q4 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[58])))
	q5 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[47])))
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
	q7 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[37])))
	q8 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[38])))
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
	ra = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[59])))
	rb = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[40])))
	rc = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[1])))
	rd = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[60])))
	bj = Fn1252(m, cr+747920, ra, rb, rc, rd)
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
	bk = Fn1247(m, R, b+52, -2147483647)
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
	iQ = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[61])))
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
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[56])))
	bl = Fn1253(m, o, rl, i, l)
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
	rn = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[1])))
	ro = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[56])))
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
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[43])))
	aB = Fn1246(m, rr)
	a = m.M
	if aB == 0 {
		c = 1
		d = 63
		goto a
	}
	er = 0
	i5 = 63
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[22])))
	a0 = Fn1246(m, rt)
	a = m.M
	if a0 == er {
		bw = i5
		bx = aB
		by = er
		goto l
	}
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[29])))
	b4 = Fn1246(m, rv)
	a = m.M
	if b4 == 0 {
		eN = i5
		eO = a0
		eP = aB
		eQ = er
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	rw = m.G26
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
	b6 = Fn1248(m, a0, b5)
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
	b7 = Fn1248(m, aB, b6)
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
	p = Fn1249(m, u)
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
	v = Fn1250(m, p)
	a = m.M
	if v == 0 {
		mP = u
		mQ = p
		goto aA
	}
	jn = 0
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[62])))
	rx = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[40])))
	n = Fn1251(m, v, p, jp, jp, rx, jn)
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
	rz = m.Env.PyDict_SetItemString(m, n, ry+95045, u)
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
	rA = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[32])))
	rB = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[63])))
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
	rD = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[46])))
	rE = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[47])))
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
	rG = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[37])))
	rH = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[48])))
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
	rJ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[64])))
	rK = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[40])))
	rL = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[1])))
	rM = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[65])))
	aL = Fn1252(m, cu+747936, rJ, rK, rL, rM)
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
	jy = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[51])))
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
	rT = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[32])))
	rU = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[63])))
	rV = m.Env.PyDict_SetItem(m, aM, rT, rU)
	a = m.M
	if rV < jD {
		eM = jD
		goto K
	}
	eu = 0
	jF = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[37])))
	rX = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[52])))
	rY = m.Env.PyDict_SetItem(m, aM, rW, rX)
	a = m.M
	if rY < eu {
		eM = eu
		goto K
	}
	cw = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[66])))
	r0 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[40])))
	r1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[1])))
	r2 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[67])))
	aN = Fn1252(m, cw+747952, rZ, r0, r1, r2)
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
	jG = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[55])))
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
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[62])))
	bm = Fn1253(m, v, sa, p, n)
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
	sc = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[1])))
	sd = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[62])))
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
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[62])))
	cy = Fn1246(m, sg)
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
	b9 = Fn1247(m, cy, b+52, -2147483648)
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
	sh = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[1])))
	si = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[68])))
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
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[56])))
	aC = Fn1246(m, sl)
	a = m.M
	if aC == 0 {
		c = 1
		d = 88
		goto a
	}
	j1 = 88
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[24])))
	a1 = Fn1246(m, sn)
	a = m.M
	if a1 == 0 {
		bw = j1
		bx = aC
		by = du
		goto l
	}
	so = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[29])))
	ca = Fn1246(m, sp)
	a = m.M
	if ca == 0 {
		eN = j1
		eO = a1
		eP = aC
		eQ = du
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca
	sq = m.G26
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
	cc = Fn1248(m, a1, cb)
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
	cd = Fn1248(m, aC, cc)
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
	q = Fn1249(m, w)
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
	x = Fn1250(m, q)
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
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[69])))
	sr = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[40])))
	r = Fn1251(m, x, q, kj, kj, sr, ev)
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
	st = m.Env.PyDict_SetItemString(m, r, ss+95045, w)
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
	su = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[32])))
	sv = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[70])))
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
	sx = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[46])))
	sy = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[47])))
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
	sA = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[58])))
	sB = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[29])))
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
	sD = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[37])))
	sE = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[38])))
	sF = m.Env.PyDict_SetItem(m, J, sD, sE)
	a = m.M
	if sF < kt {
		goto aD
	}
	cz = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[71])))
	sH = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[40])))
	sI = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[1])))
	sJ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[72])))
	aO = Fn1252(m, cz+747968, sG, sH, sI, sJ)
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
	kv = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[61])))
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
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[69])))
	bn = Fn1253(m, x, sR, q, r)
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
	sT = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[1])))
	sU = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[69])))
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
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[69])))
	cB = Fn1246(m, sX)
	a = m.M
	if cB == 0 {
		c = 1
		d = kL
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	cf = Fn1247(m, cB, b+52, -2147483648)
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
	sY = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[1])))
	sZ = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[73])))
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
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[19])))
	a2 = Fn1246(m, s2)
	a = m.M
	if a2 == 0 {
		c = 1
		d = 108
		goto a
	}
	s3 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[30])))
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
	h = Fn1249(m, y)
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
	j = Fn1250(m, h)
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
	ta = m.Env.PyDict_SetItemString(m, e, s9+95045, y)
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
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[19])))
	a3 = Fn1246(m, tc)
	a = m.M
	if a3 == dx {
		dz = bp
		dA = dx
		goto u
	}
	td = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[45])))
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
	k0 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[74])))
	s7 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[40])))
	s8 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[75])))
	e = Fn1251(m, j, h, k0, k0, s7, s8)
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
	th = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[32])))
	ti = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[28])))
	tj = m.Env.PyDict_SetItem(m, P, th, ti)
	a = m.M
	if tj < la {
		cL = la
		goto p
	}
	lc = 0
	ld = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[33])))
	tl = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[34])))
	tm = m.Env.PyDict_SetItem(m, P, tk, tl)
	a = m.M
	if tm < lc {
		cL = lc
		goto p
	}
	le = 0
	lf = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[76])))
	to = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[77])))
	tp = m.Env.PyDict_SetItem(m, P, tn, to)
	a = m.M
	if tp < le {
		cL = le
		goto p
	}
	ez = 0
	lg = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[37])))
	tr = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[25])))
	ts = m.Env.PyDict_SetItem(m, P, tq, tr)
	a = m.M
	if ts < ez {
		cL = ez
		goto p
	}
	cD = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[78])))
	tu = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[40])))
	tv = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[1])))
	tw = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[79])))
	S = Fn1252(m, cD+747984, tt, tu, tv, tw)
	a = m.M
	if S == 0 {
		cL = ez
		goto p
	}
	tx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	eA = 0
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[42])))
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
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[68])))
	li = Fn1246(m, tB)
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
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = tD + 575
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
	bq = Fn1247(m, aD, b+52, -2147483647)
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
	ln = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[80])))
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
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[19])))
	a4 = Fn1246(m, tK)
	a = m.M
	if a4 == eB {
		dz = ls
		dA = eB
		goto u
	}
	tL = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[45])))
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
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[73])))
	lL = Fn1246(m, t9)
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
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = ub + 576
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
	br = Fn1247(m, aE, b+52, -2147483647)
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
	lR = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[81])))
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
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[19])))
	a5 = Fn1246(m, ui)
	a = m.M
	if a5 == dy {
		dz = eG
		dA = dy
		goto u
	}
	uj = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[45])))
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
	un = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[37])))
	uo = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[82])))
	up = m.Env.PyDict_SetItem(m, a6, un, uo)
	a = m.M
	if up < l2 {
		goto bW
	}
	cH = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[83])))
	ur = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[40])))
	us = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[1])))
	ut = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[84])))
	bt = Fn1252(m, cH+748016, uq, ur, us, ut)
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
	cJ = Fn1247(m, bs, b+52, -2147483647)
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
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ
	bu = Fn1247(m, uw, b+52, -2147483647)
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
	mb = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[86])))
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
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[74])))
	bv = Fn1253(m, j, uD, h, e)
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
	uF = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[1])))
	uG = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[74])))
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
	uI = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[1])))
	uJ = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[87])))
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
	m.Env.PyErr_SetString(m, uV, uT+45029)
	a = m.M
	goto h
cb:
	nQ = 0
	goto cc
}
func Fn3141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, mW, b, aA, I, mX, cY, ag, mY, ek, cZ, el, c0, em, mZ, J int32
	var f, g, en, eo, m0, m1, B, ep, eq, er, es, m2, m3, k, et, eu int32
	var a5, m4, c1, ah, m5, ev, c2, ew, c3, ex, m6, ai, o, p, ey, m7 int32
	var c4, m8, a6, ez, eA, m9, na, nb, c5, C, nc, nd, ne, nf, eB, eC int32
	var eD, eE, eF, aB, ng, c6, aj, nh, eG, c7, eH, c8, eI, ni, aC, eJ int32
	var eK, nj, c9, nk, a7, eL, eM, nl, nm, nn, da, K, no, np, bJ, bK int32
	var eN, eO, eP, eQ, eR, a8, aD, eS, a9, eT, eU, eV, eW, eX, eY, eZ int32
	var nq, e0, nr, e1, bL, ns, bM, e2, e3, e4, e5, e6, e7, e8, bN, e9 int32
	var fa, fb, bO, fc, fd, fe, ff, nt, bP, ak, L, nu, fg, nv, nw, nx int32
	var ny, nz, db, fh, fi, dc, nA, fj, dd, fk, nB, nC, de, fl, h, fm int32
	var nD, fn, nE, fo, nF, nG, c, u, fp, nH, df, nI, ba, fq, fr, nJ int32
	var nK, nL, fs, al, ft, fu, fv, fw, nM, dg, nN, bb, fx, fy, nO, nP int32
	var nQ, fz, am, fA, fB, fC, fD, nR, dh, nS, bc, fE, fF, nT, nU, nV int32
	var fG, an, fH, fI, fJ, nW, nX, aE, fK, fL, fM, fN, fO, bQ, fP, fQ int32
	var v, w, x, bR, aF, fR, fS, nY, nZ, n0, n1, n2, n3, aG, N, fT int32
	var bS, n4, bT, bU, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, bV, f4 int32
	var f5, f6, f7, f8, bW, f9, ga, gb, bX, n5, gc, bY, bZ, gd, ge, gf int32
	var gg, gh, gi, gj, n6, di, n7, bd, gk, gl, n8, n9, oa, dj, D, ob int32
	var oc, od, oe, gm, gn, gp, gq, gr, aH, of, dk, ao, og, gs, dl, gt int32
	var dm, gu, oh, gv, gw, gx, oi, dn, oj, be, gy, gz, ok, ol, om, do int32
	var O, on, oo, b0, b1, gA, gB, gC, gD, gE, gF, bf, aI, bg, gG, gH int32
	var gI, gJ, gK, gL, gM, op, gN, oq, gO, b2, or, b3, b4, gP, gQ, gR int32
	var gS, gT, gU, b5, gV, gW, dp, b6, gX, gY, gZ, g0, os, b7, ap, P int32
	var ot, g1, ou, ov, ow, ox, oy, dq, g2, g3, dr, oz, g4, ds, g5, oA int32
	var oB, dt, g6, i, g7, oC, g8, oD, g9, oE, oF, q, b8, ha, hb, oG int32
	var du, oH, bh, hc, hd, oI, oJ, oK, he, aq, hf, hg, hh, hi, oL, dv int32
	var oM, bi, hj, hk, oN, oO, oP, hl, hm, hn, ar, ho, hp, hq, hr, hs int32
	var bj, bk, bl, bm, b9, aJ, ht, hu, oQ, oR, oS, oT, oU, oV, aK, Q int32
	var hv, ca, oW, cb, cc, hw, hx, hy, hz, hA, hB, hC, hD, cd, hE, hF int32
	var hG, hH, hI, ce, hJ, hK, hL, cf, oX, hM, cg, ch, hN, hO, hP, hQ int32
	var hR, hS, hT, oY, dw, oZ, bn, hU, hV, o0, o1, o2, dx, E, o3, o4 int32
	var o5, o6, hW, hX, hY, hZ, h0, aL, o7, dy, as, o8, h1, dz, h2, dA int32
	var h3, o9, h4, h5, h6, pa, dB, pb, bo, h7, h8, pc, pd, pe, dC, R int32
	var pf, pg, ci, cj, h9, ia, ib, ic, id, ie, bp, aM, bq, ig, ih, ii int32
	var ij, ik, il, im, ph, in, pi, io, ck, pj, cl, cm, ip, iq, ir, is int32
	var it, iu, cn, iv, iw, ix, co, iy, iz, dD, iA, pk, iB, S, z, pl int32
	var iC, pm, pn, po, pp, pq, iD, dE, iE, dF, dG, iF, iG, dH, iH, pr int32
	var br, iI, ps, dI, iJ, r, iK, pt, iL, pu, iM, pv, pw, l, bs, px int32
	var py, aN, iN, iO, iP, pz, pA, aO, iQ, iR, iS, iT, iU, cp, iV, iW int32
	var bt, bu, bv, cq, aP, iX, iY, pB, pC, pD, pE, pF, pG, aQ, dJ, pH int32
	var pI, pJ, iZ, i0, i1, i2, pK, i3, pL, pM, pN, pO, i4, pP, dK, pQ int32
	var bw, i5, i6, pR, pS, pT, dL, F, pU, pV, pW, pX, i7, i8, i9, ja int32
	var jb, aR, pY, dM, at, pZ, jc, dN, jd, dO, je, p0, jf, jg, jh, p1 int32
	var dP, p2, bx, ji, jj, p3, p4, p5, dQ, T, p6, p7, cr, cs, jk, jl int32
	var jm, jn, jo, jp, by, aS, bz, jq, jr, js, jt, p8, p9, ju, jv, qa int32
	var jw, qb, jx, ct, qc, cu, cv, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var cw, qd, qe, qf, jH, s, jI, qg, jJ, qh, jK, qi, qj, U, dR, qk int32
	var ql, aT, jL, jM, jN, jO, jP, cx, jQ, jR, dS, dT, dU, cy, aU, jS int32
	var jT, qm, qn, qo, qp, qq, qr, aV, jU, qs, qt, qu, jV, jW, qv, dV int32
	var qw, qx, qy, qz, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8 int32
	var cz, j9, cA, ka, kb, kc, kd, ke, kf, kg, cB, kh, ki, kj, kk, kl int32
	var qA, km, qB, kn, qC, qD, cC, ko, d, cD, kp, kq, A, kr, cE, ks int32
	var kt, ku, cF, kv, kw, kx, ky, qE, au, V, qF, kz, qG, qH, qI, qJ int32
	var qK, dW, kA, kB, dX, qL, kC, dY, kD, qM, qN, dZ, kE, y, kF, qO int32
	var kG, qP, kH, qQ, qR, W, kI, qS, kJ, qT, kK, qU, qV, kL, kM, kN int32
	var qW, kO, qX, kP, qY, qZ, X, kQ, q0, kR, q1, kS, q2, q3, kT, kU int32
	var kV, cG, Y, bA, bB, av, kW, kX, kY, G, q4, q5, kZ, k0, k1, d0 int32
	var k2, bC, k3, d1, k4, aW, aX, d2, k5, k6, k7, cH, k8, k9, la, lb int32
	var lc, ld, aY, cI, cJ, q6, q7, cK, le, lf, lg, lh, li, lj, aZ, Z int32
	var lk, cL, ll, lm, ln, lo, lp, lq, bD, aw, d3, q8, ax, aa, q9, lr int32
	var ra, rb, rc, rd, re, d4, ls, d5, lt, rf, lu, d6, lv, rg, rh, d7 int32
	var lw, lx, cM, ly, lz, lA, cN, lB, lC, lD, lE, d8, lF, lG, d9, ab int32
	var ac, lH, cO, lI, lJ, lK, lL, lM, lN, ea, ri, lO, H, rj, lP, rk int32
	var lQ, rl, rm, j, rn, lR, ro, lS, rp, rq, n, ad, lT, rr, rs, bE int32
	var bF, lU, lV, eb, ec, lW, lX, ay, cP, cQ, ae, rt, ru, e, lY, lZ int32
	var l2, l3, l4, l5, l6, l7, rv, rw, rx, ry, l8, l9, ma, mb, mc, rz int32
	var rA, bG, bH, md, me, ed, ee, mf, mg, az, cR, af, cS, cT, mh, mi int32
	var mj, mk, cU, ef, eg, ml, mm, mn, eh, mo, mp, mq, mr, bI, ms, mt int32
	var mu, mv, mw, mx, my, mz, mA, mB, cV, mC, mD, mE, mF, mG, cW, mH int32
	var mI, cX, mJ, mK, mL, a0, ei, a1, a2, a3, ej, a4, mM, mN, mO, mP int32
	var mQ, mR, mS, mT, mU, mV int32
	_ = q7
	t = 0
	mW = m.G0
	b = mW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	aA = b + 8
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mX = *(*int32)(unsafe.Add(a, uint32(I)+92))
	cY = mX
cj:
	ag = *(*int32)(unsafe.Add(a, uint32(cY)))
	if ag == 0 {
		goto ck
	}
	mY = m.G5
	if ag != mY {
		goto cl
	}
ck:
	ek = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if ek != 0 {
		cY = ek
		goto cj
	}
	cZ = 0
	J = cZ
	f = cZ
	g = cZ
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	en = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < en {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = en + 1
cn:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	B = m.Env.PyObject_VectorcallMethod(m, m1, b+4, int32(-2147483647), eo)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ep {
		goto aZ
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eq
	if eq != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aZ:
	if B != 0 {
		goto co
	}
	bD = 118
cp:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+88))
	q8 = m.G13
	if d3 == aw {
		ab = bD
		ac = aw
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(q8)))
	if ax != aa {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = 0
	cM = d3
cr:
	ly = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ly {
		goto B
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = lz
	if lz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
B:
	lA = *(*int32)(unsafe.Add(a, uint32(I)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = J
	if cN == 0 {
		goto C
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lB {
		goto C
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lC
	if lC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	lD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lD {
		goto D
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lE
	if lE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	d8 = 0
	if g == d8 {
		H = d8
		goto e
	}
	lF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lF {
		H = d8
		goto e
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lG
	d9 = 0
	if lG == d9 {
		lO = d9
		goto a0
	}
	H = d9
e:
	rj = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[89])))
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(rk)+72))
	if lQ == 0 {
		goto cs
	}
	rl = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, l0, lP)
	a = m.M
	j = rl
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	if j != 0 {
		goto cu
	}
	mz = 0
	mA = 162
cv:
	mB = 0
	cV = b
	mC = 0
	mD = mz
	mE = B
	mF = mA
	mG = H
cw:
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+56))
	if cW == 0 {
		goto E
	}
	mH = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < mH {
		goto E
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = mI
	if mI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
E:
	cX = *(*int32)(unsafe.Add(a, uint32(cV)+40))
	if cX == 0 {
		goto F
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < mJ {
		goto F
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = mK
	if mK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
F:
	mL = m.G1
	Fn3041(m, mL+52609, mF, mL+1693)
	a = m.M
	a0 = mB
	ei = cV
	a1 = mC
	a2 = mD
	a3 = mE
	ej = 0
	a4 = mG
a1:
	if a3 == 0 {
		goto G
	}
	mM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mM {
		goto G
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mN
	if mN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
G:
	if a4 == 0 {
		goto H
	}
	mO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < mO {
		goto H
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = mP
	if mP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
H:
	if a2 == 0 {
		goto I
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < mQ {
		goto I
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = mR
	if mR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
I:
	if a0 == 0 {
		goto J
	}
	mS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mS {
		goto J
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mT
	if mT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
J:
	if a1 == 0 {
		goto K
	}
	mU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mU {
		goto K
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = mV
	if mV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
K:
	m.G0 = ei + 64
	return ej
cl:
	el = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < el {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = el + 1
cx:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	em = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < em {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = em + 1
cy:
	mZ = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	J = ag
	f = c0
	g = mZ
	goto cm
a2:
	if bI == 0 {
		goto L
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < mx {
		goto L
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = my
	if my != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
L:
	mB = mw
	cV = b
	mC = ms
	mD = mt
	mE = B
	mF = mu
	mG = mv
	goto cw
a0:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = lO
	goto e
d:
	lH = *(*int32)(unsafe.Add(a, uint32(I)+92))
	cO = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = J
	if cO == 0 {
		goto M
	}
	lI = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lI {
		goto M
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lJ
	if lJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	lK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lK {
		goto N
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lL
	if lL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if g == 0 {
		goto O
	}
	lM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lM {
		goto O
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lN
	if lN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	ea = 0
	ri = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bI = ri
	ms = ea
	mt = ea
	mu = ab
	mv = ac
	mw = ea
	goto a2
co:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	er = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < er {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = er + 1
cz:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = es
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	k = m.Env.PyObject_VectorcallMethod(m, m3, b+4, int32(-2147483647), es)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < et {
		goto a3
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = eu
	if eu != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if k == 0 {
		bD = 119
		goto cp
	}
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	c1 = m4
cA:
	ah = *(*int32)(unsafe.Add(a, uint32(c1)))
	if ah == 0 {
		goto cB
	}
	m5 = m.G5
	if ah != m5 {
		goto cC
	}
cB:
	ev = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if ev != 0 {
		c1 = ev
		goto cA
	}
	c2 = 0
	ai = c2
	o = c2
	p = c2
cD:
	ey = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[90])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[91])))
	m8 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, m7, c4, m8)
	a = m.M
	if a6 == 0 {
		goto cE
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ez {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ez + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	C = a6
cG:
	nc = m.G22
	if C == nc {
		goto a4
	}
	nd = m.G21
	if C == nd {
		goto a4
	}
	ne = m.G5
	if C != ne {
		goto cH
	}
a4:
	nf = m.G22
	eC = base.B2i32(C == nf)
cI:
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto a5
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a5:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eF
	if eC == eF {
		goto i
	}
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	c6 = ng
cJ:
	aj = *(*int32)(unsafe.Add(a, uint32(c6)))
	if aj == 0 {
		goto cK
	}
	nh = m.G5
	if aj != nh {
		goto cL
	}
cK:
	eG = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if eG != 0 {
		c6 = eG
		goto cJ
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c7
	aC = c7
cM:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	eK = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[90])))
	c9 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[91])))
	nk = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, nj, c9, nk)
	a = m.M
	if a7 == eJ {
		goto cN
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eL {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eL + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	K = a7
cP:
	no = *(*int32)(unsafe.Add(a, uint32(K)+4))
	np = m.G27
	if no == np {
		goto cQ
	}
	eR = aA
	a8 = K
	aD = 0
	eS = -2147483646
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	a9 = Fn3071(m, a8, eR, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	if aD == 0 {
		goto P
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eT {
		goto P
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eU
	if eU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eV {
		goto a6
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eW
	if eW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a6:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eX
	if a9 == eX {
		goto cS
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eY {
		goto a7
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eZ
	if eZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	nq = m.G5
	e0 = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < e0 {
		goto cT
	}
	nr = m.G5
	*(*int32)(unsafe.Add(a, uint32(nr))) = e0 + 1
cT:
	e1 = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(e1)))
	ns = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(e1))) = ns
	bM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bL == 0 {
		goto Q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e2 {
		goto Q
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = e3
	if e3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
Q:
	if bM == 0 {
		goto R
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < e4 {
		goto R
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = e5
	if e5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
R:
	if aC == 0 {
		goto b
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e6 {
		goto b
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e7
	if e7 != 0 {
		goto b
	}
	cz = aC
S:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
b:
	j9 = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	cA = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = ai
	if cA == 0 {
		goto T
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ka {
		goto T
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kb
	if kb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
T:
	if o == 0 {
		goto U
	}
	kc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kc {
		goto U
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kd
	if kd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	if p == 0 {
		goto V
	}
	ke = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ke {
		goto V
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kf
	if kf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	kg = *(*int32)(unsafe.Add(a, uint32(I)+92))
	cB = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = J
	if cB == 0 {
		goto W
	}
	kh = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kh {
		goto W
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ki
	if ki != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	kj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kj {
		goto X
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kk
	if kk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	kl = 0
	qA = m.G5
	if g == kl {
		cC = qA
		goto Y
	}
	km = *(*int32)(unsafe.Add(a, uint32(g)))
	qB = m.G5
	if 1073741823 < km {
		cC = qB
		goto Y
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kn
	qC = m.G5
	if kn != 0 {
		cC = qC
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	qD = m.G5
	cC = qD
Y:
	ko = 0
	a0 = ko
	ei = b
	a1 = kl
	a2 = ko
	a3 = B
	ej = cC
	a4 = k
	goto a1
cC:
	ew = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ew {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ew + 1
cU:
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ex {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ex + 1
cV:
	m6 = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	ai = ah
	o = c3
	p = m6
	goto cD
f:
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kr
	cE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cE == kr {
		goto Z
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ks {
		goto Z
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kt
	if kt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
Z:
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ku
	cF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cF == ku {
		goto aa
	}
	kv = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kv {
		goto aa
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kw
	if kw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aa:
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	qE = m.G51
	if ky == kx {
		Z = A
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(ky)+4))
	V = *(*int32)(unsafe.Add(a, uint32(qE)))
	if au == V {
		goto ab
	}
	qF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(qF)+84))
	if kz&67108864 == 0 {
		goto cW
	}
	qG = Fn3047(m, au, V)
	a = m.M
	dZ = qG
a8:
	if dZ == 0 {
		Z = A
		goto m
	}
ab:
	kE = m.G1
	Fn3041(m, kE+52609, A, kE+1693)
	a = m.M
	Fn3042(m, a5, b+56, b+40, b+60)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kF {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kF + 1
cX:
	qO = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[92])))
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(qP)+72))
	if kH == 0 {
		goto cY
	}
	qQ = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, l0, kG)
	a = m.M
	W = qQ
cZ:
	kI = 157
	if W != 0 {
		goto c0
	}
	Y = 0
	bA = kI
n:
	bB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	if Y == av {
		goto ac
	}
	kW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kW {
		goto ac
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kX
	if kX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ac:
	kY = *(*int32)(unsafe.Add(a, uint32(bB)+92))
	G = *(*int32)(unsafe.Add(a, uint32(kY)))
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(kY))) = q4
	if G == 0 {
		goto c1
	}
	q5 = m.G5
	if G != q5 {
		goto c2
	}
c1:
	kZ = 0
	if G == kZ {
		goto ad
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < k0 {
		goto ad
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = k1
	if k1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	k4 = 0
	aW = k4
	aX = k4
	d2 = kZ
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW
	Fn3042(m, bB, b+52, b+48, b+44)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < k5 {
		goto a9
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = k6
	if k6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a9:
	k7 = *(*int32)(unsafe.Add(a, uint32(bB)+92))
	cH = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = d2
	if cH == 0 {
		goto ae
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < k8 {
		goto ae
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = k9
	if k9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
ae:
	if aX == 0 {
		goto af
	}
	la = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < la {
		goto af
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lb
	if lb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
af:
	if aW == 0 {
		goto ag
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lc {
		goto ag
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ld
	if ld != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ag:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cJ == 0 {
		goto ba
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if q6 == aY {
		goto ba
	}
	q7 = m.Env.PyException_SetTraceback(m, cJ, aY)
	a = m.M
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	*(*int32)(unsafe.Add(a, uint32(bB)+88)) = cJ
	if cK == 0 {
		goto ah
	}
	le = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < le {
		goto ah
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lf
	if lf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ah:
	if cI == 0 {
		goto ai
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lg {
		goto ai
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lh
	if lh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ai:
	if aY == 0 {
		goto aj
	}
	li = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < li {
		goto aj
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lj
	if lj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aj:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	Z = bA
m:
	lk = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	cL = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = ai
	if cL == 0 {
		goto ak
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ll {
		goto ak
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lm
	if lm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ak:
	if o == 0 {
		goto al
	}
	ln = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ln {
		goto al
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lo
	if lo != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	if p == 0 {
		ab = Z
		ac = k
		goto d
	}
	lp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lp {
		ab = Z
		ac = k
		goto d
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lq
	if lq != 0 {
		ab = Z
		ac = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ab = Z
	ac = k
	goto d
a:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cD == 0 {
		A = d
		goto f
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kp {
		A = d
		goto f
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kq
	if kq != 0 {
		A = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	A = d
	goto f
am:
	d = 125
	goto a
cE:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto bb
	}
	m9 = m.G13
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_GivenExceptionMatches(m, eA, na)
	a = m.M
	if nb != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto am
bb:
	c5 = Fn3053(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c5
	if c5 == 0 {
		goto am
	}
	C = c5
	goto cG
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
cH:
	eB = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= eB {
		eC = eB
		goto cI
	}
	goto am
i:
	gj = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[90])))
	di = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[93])))
	n7 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, n6, di, n7)
	a = m.M
	if bd == 0 {
		goto c5
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gk {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gk + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	D = bd
c7:
	ob = m.G22
	if D == ob {
		goto bc
	}
	oc = m.G21
	if D == oc {
		goto bc
	}
	od = m.G5
	if D != od {
		goto c8
	}
bc:
	oe = m.G22
	gn = base.B2i32(D == oe)
c9:
	gp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gp {
		goto bd
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gq
	if gq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bd:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gr
	if gn == gr {
		goto j
	}
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	dk = of
da:
	ao = *(*int32)(unsafe.Add(a, uint32(dk)))
	if ao == 0 {
		goto db
	}
	og = m.G5
	if ao != og {
		goto dc
	}
db:
	gs = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if gs != 0 {
		dk = gs
		goto da
	}
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dl
	gv = dl
dd:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gv
	gx = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[90])))
	dn = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[93])))
	oj = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, oi, dn, oj)
	a = m.M
	if be == gw {
		goto de
	}
	gy = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gy {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = gy + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	O = be
dg:
	on = *(*int32)(unsafe.Add(a, uint32(O)+4))
	oo = m.G27
	if on == oo {
		goto dh
	}
	gE = -2147483646
	gF = aA
	bf = O
	aI = 0
di:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	bg = Fn3071(m, bf, gF, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	if aI == 0 {
		goto an
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gG {
		goto an
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gH
	if gH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gI {
		goto be
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gJ
	if gJ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
be:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gK
	if bg == gK {
		goto dj
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gL {
		goto bf
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gM
	if gM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	op = m.G5
	gN = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < gN {
		goto dk
	}
	oq = m.G5
	*(*int32)(unsafe.Add(a, uint32(oq))) = gN + 1
dk:
	gO = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	b2 = *(*int32)(unsafe.Add(a, uint32(gO)))
	or = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(gO))) = or
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b2 == 0 {
		goto ao
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gP {
		goto ao
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gQ
	if gQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ao:
	if b4 == 0 {
		goto ap
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gR {
		goto ap
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gS
	if gS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ap:
	if b3 == 0 {
		goto b
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gT {
		goto b
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gU
	if gU == 0 {
		cz = b3
		goto S
	}
	goto b
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	eH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eH {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eH + 1
dl:
	c8 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c8
	eI = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eI {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = eI + 1
dm:
	ni = m.Env.PyException_GetTraceback(m, aj)
	a = m.M
	aC = ni
	goto cM
k:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fb
	bO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bO == fb {
		goto aq
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fc {
		goto aq
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fd
	if fd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aq:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	nt = m.G51
	bP = 127
	if ff == fe {
		N = bP
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	L = *(*int32)(unsafe.Add(a, uint32(nt)))
	if ak == L {
		goto ar
	}
	nu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(nu)+84))
	if fg&67108864 == 0 {
		goto dn
	}
	nv = Fn3047(m, ak, L)
	a = m.M
	de = nv
bg:
	if de == 0 {
		N = bP
		goto o
	}
ar:
	fl = m.G1
	Fn3041(m, fl+52609, 127, fl+1693)
	a = m.M
	Fn3042(m, aB, b+60, b+40, b+56)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fm {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fm + 1
do:
	nD = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[94])))
	nE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if fo == 0 {
		goto dp
	}
	nF = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, h, fn)
	a = m.M
	c = nF
dq:
	u = 130
	if c != 0 {
		goto dr
	}
	fP = 0
	fQ = u
ds:
	v = fP
	w = fQ
	x = 0
c:
	bR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	Fn3028(m, x)
	a = m.M
	Fn3028(m, v)
	a = m.M
	Fn3143(m, bR, b+24, b+20, b+16)
	a = m.M
	Fn3042(m, bR, b+36, b+32, b+28)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fR {
		goto bh
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fS
	if fS != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bh:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn3043(m, bR, nY, nZ, n0)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn3069(m, bR, n1, n2, n3)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	N = w
o:
	fT = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bS = *(*int32)(unsafe.Add(a, uint32(fT)))
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(fT))) = n4
	bT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS == 0 {
		goto as
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fU {
		goto as
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fV
	if fV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
as:
	if bU == 0 {
		goto at
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fW {
		goto at
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fX
	if fX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
at:
	if bT == 0 {
		d = N
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fY {
		d = N
		goto a
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fZ
	if fZ != 0 {
		d = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	d = N
	goto a
cS:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e8
	bN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bN == e8 {
		goto k
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < e9 {
		goto k
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fa
	if fa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto k
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto k
cN:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto dt
	}
	nl = m.G13
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_GivenExceptionMatches(m, eM, nm)
	a = m.M
	if nn == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	da = Fn3053(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = da
	if da == 0 {
		goto bi
	}
	K = da
	goto cP
cQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eN {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eN + 1
du:
	eO = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eO {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eO + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bK
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eP {
		goto bj
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	if eQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bj:
	eR = b + 4
	a8 = bK
	aD = bJ
	eS = 3
	goto cR
p:
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f2 {
		goto bk
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f3
	if f3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bk:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bV == 0 {
		goto au
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f4 {
		goto au
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = f5
	if f5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f6 {
		goto bl
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f7
	if f7 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bl:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f8
	bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bW == f8 {
		goto av
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < f9 {
		goto av
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ga
	if ga != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
av:
	gb = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(gb)))
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(gb))) = n5
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gc
	bY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bX == gc {
		goto aw
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gd {
		goto aw
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ge
	if ge != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aw:
	if bZ == 0 {
		goto ax
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gf {
		goto ax
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gg
	if gg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ax:
	if bY == 0 {
		goto i
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gh {
		goto i
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gi
	if gi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto i
ay:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f0 {
		goto p
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f1
	if f1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto p
dn:
	nw = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+84))
	if -1 < nx {
		goto q
	}
	if -1 < fg {
		goto q
	}
	ny = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	if ny&1073741824 == 0 {
		goto q
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if nz&64 == 0 {
		goto q
	}
	db = *(*int32)(unsafe.Add(a, uint32(ak)+172))
	if db == 0 {
		goto dw
	}
	fh = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if fh < 1 {
		N = bP
		goto o
	}
	fi = fh
	dc = db + 16
dx:
	nA = *(*int32)(unsafe.Add(a, uint32(dc)))
	if nA == L {
		goto ar
	}
	fj = fi + -1
	if fj == 0 {
		N = bP
		goto o
	}
	fi = fj
	dc = dc + 4
	goto dx
q:
	nC = m.Env.PyErr_GivenExceptionMatches(m, ak, L)
	a = m.M
	de = nC
	goto bg
dw:
	dd = ak
dy:
	if dd == 0 {
		goto dz
	}
	fk = *(*int32)(unsafe.Add(a, uint32(dd)+128))
	if fk != L {
		dd = fk
		goto dy
	}
	goto ar
dz:
	nB = m.G15
	de = base.B2i32(L == nB)
	goto bg
dp:
	nG = m.Env.PyObject_GetAttr(m, h, fn)
	a = m.M
	c = nG
	goto dq
dr:
	fp = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[90])))
	df = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[95])))
	nI = *(*int32)(unsafe.Add(a, uint32(df)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, nH, df, nI)
	a = m.M
	if ba == 0 {
		goto dA
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fq {
		al = ba
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fq + 1
	al = ba
bm:
	ft = Fn3142(m, c, al)
	a = m.M
	if ft < 0 {
		v = al
		w = u
		x = c
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fu {
		goto bn
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fv
	if fv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bn:
	if ft == 0 {
		goto ay
	}
	fw = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[90])))
	dg = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[96])))
	nN = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, nM, dg, nN)
	a = m.M
	if bb == 0 {
		goto dB
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fx {
		am = bb
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fx + 1
	am = bb
bo:
	fA = Fn3142(m, c, am)
	a = m.M
	if fA < 0 {
		v = am
		w = u
		x = c
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fB {
		goto bp
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fC
	if fC != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bp:
	if fA == 0 {
		goto ay
	}
	fD = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[90])))
	dh = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[97])))
	nS = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, nR, dh, nS)
	a = m.M
	if bc == 0 {
		goto dC
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fE {
		an = bc
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fE + 1
	an = bc
bq:
	fH = Fn3142(m, c, an)
	a = m.M
	if fH < 0 {
		v = an
		w = u
		x = c
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fI {
		goto br
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fJ
	if fJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
br:
	if fH == 0 {
		goto ay
	}
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[98])))
	aE = Fn3045(m, nX)
	a = m.M
	if aE != 0 {
		goto dD
	}
	v = 0
	w = u
	x = c
	goto c
dA:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto bs
	}
	nJ = m.G13
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_GivenExceptionMatches(m, fr, nK)
	a = m.M
	if nL != 0 {
		goto dE
	}
	v = 0
	w = u
	x = c
	goto c
bs:
	fs = Fn3053(m, df)
	a = m.M
	if fs != 0 {
		al = fs
		goto bm
	}
	v = 0
	w = u
	x = c
	goto c
dE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
dB:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto bt
	}
	nO = m.G13
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	nQ = m.Env.PyErr_GivenExceptionMatches(m, fy, nP)
	a = m.M
	if nQ != 0 {
		goto dF
	}
	v = 0
	w = u
	x = c
	goto c
bt:
	fz = Fn3053(m, dg)
	a = m.M
	if fz != 0 {
		am = fz
		goto bo
	}
	v = 0
	w = u
	x = c
	goto c
dF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
dC:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto bu
	}
	nT = m.G13
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_GivenExceptionMatches(m, fF, nU)
	a = m.M
	if nV != 0 {
		goto dG
	}
	v = 0
	w = u
	x = c
	goto c
bu:
	fG = Fn3053(m, dh)
	a = m.M
	if fG != 0 {
		an = fG
		goto bq
	}
	v = 0
	w = u
	x = c
	goto c
dG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dD:
	fK = Fn3142(m, c, aE)
	a = m.M
	if fK < 0 {
		v = aE
		w = u
		x = c
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fL {
		goto bv
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fM
	if fM != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bv:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto bw
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bw:
	if fK == 0 {
		goto p
	}
	bQ = 0
	Fn3079(m, h, bQ, bQ, bQ)
	a = m.M
	fP = bQ
	fQ = 131
	goto ds
c5:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto bx
	}
	n8 = m.G13
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_GivenExceptionMatches(m, gl, n9)
	a = m.M
	if oa != 0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	d = 134
	goto a
bx:
	dj = Fn3053(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dj
	if dj != 0 {
		D = dj
		goto c7
	}
	d = 134
	goto a
dH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
c8:
	gm = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if 0 <= gm {
		gn = gm
		goto c9
	}
	d = 134
	goto a
j:
	hT = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[90])))
	dw = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[99])))
	oZ = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, oY, dw, oZ)
	a = m.M
	if bn == 0 {
		goto dI
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hU {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = hU + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	E = bn
dK:
	o3 = m.G22
	if E == o3 {
		goto by
	}
	o4 = m.G21
	if E == o4 {
		goto by
	}
	o5 = m.G5
	if E != o5 {
		goto dL
	}
by:
	o6 = m.G22
	hX = base.B2i32(E == o6)
dM:
	hY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hY {
		goto bz
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hZ
	if hZ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bz:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h0
	if hX == h0 {
		goto bA
	}
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	o7 = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	dy = o7
dN:
	as = *(*int32)(unsafe.Add(a, uint32(dy)))
	if as == 0 {
		goto dO
	}
	o8 = m.G5
	if as != o8 {
		goto dP
	}
dO:
	h1 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if h1 != 0 {
		dy = h1
		goto dN
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dz
	h4 = dz
dQ:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h4
	h6 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[90])))
	dB = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[99])))
	pb = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, pa, dB, pb)
	a = m.M
	if bo == h5 {
		goto dR
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < h7 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = h7 + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	R = bo
dT:
	pf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	pg = m.G27
	if pf == pg {
		goto dU
	}
	id = -2147483646
	ie = aA
	bp = R
	aM = 0
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	bq = Fn3071(m, bp, ie, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	if aM == 0 {
		goto az
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ig {
		goto az
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ih
	if ih != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ii {
		goto bB
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ij
	if ij != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bB:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ik
	if bq == ik {
		goto dW
	}
	il = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < il {
		goto bC
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = im
	if im != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ph = m.G5
	in = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < in {
		goto dX
	}
	pi = m.G5
	*(*int32)(unsafe.Add(a, uint32(pi))) = in + 1
dX:
	io = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	ck = *(*int32)(unsafe.Add(a, uint32(io)))
	pj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(io))) = pj
	cl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ck == 0 {
		goto aA
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ip {
		goto aA
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iq
	if iq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aA:
	if cm == 0 {
		goto aB
	}
	ir = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ir {
		goto aB
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = is
	if is != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aB:
	if cl == 0 {
		goto b
	}
	it = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < it {
		goto b
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iu
	if iu == 0 {
		cz = cl
		goto S
	}
	goto b
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	gt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gt {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gt + 1
dY:
	dm = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dm
	gu = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gu {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gu + 1
dZ:
	oh = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	gv = oh
	goto dd
g:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dp
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b6 == dp {
		goto aC
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gX {
		goto aC
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gY
	if gY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aC:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	os = m.G51
	b7 = 136
	if g0 == gZ {
		Q = b7
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(os)))
	if ap == P {
		goto aD
	}
	ot = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(ot)+84))
	if g1&67108864 == 0 {
		goto d0
	}
	ou = Fn3047(m, ap, P)
	a = m.M
	dt = ou
bD:
	if dt == 0 {
		Q = b7
		goto r
	}
aD:
	g6 = m.G1
	Fn3041(m, g6+52609, 136, g6+1693)
	a = m.M
	Fn3042(m, aH, b+56, b+60, b+40)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g7 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g7 + 1
d1:
	oC = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[94])))
	oD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(oD)+72))
	if g9 == 0 {
		goto d2
	}
	oE = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, i, g8)
	a = m.M
	q = oE
d3:
	b8 = 139
	if q != 0 {
		goto d4
	}
	ha = 0
	bk = ha
	bl = ha
	bm = b8
s:
	b9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	Fn3028(m, bk)
	a = m.M
	Fn3028(m, bl)
	a = m.M
	Fn3143(m, b9, b+28, b+32, b+36)
	a = m.M
	Fn3042(m, b9, b+16, b+20, b+24)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ht {
		goto bE
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hu
	if hu != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bE:
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	oR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	oS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3043(m, b9, oQ, oR, oS)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	oV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn3069(m, b9, oT, oU, oV)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK
	Q = bm
r:
	hv = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	ca = *(*int32)(unsafe.Add(a, uint32(hv)))
	oW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(hv))) = oW
	cb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ca == 0 {
		goto aE
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hw {
		goto aE
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hx
	if hx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aE:
	if cc == 0 {
		goto aF
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hy {
		goto aF
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hz
	if hz != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aF:
	if cb == 0 {
		d = Q
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hA {
		d = Q
		goto a
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hB
	if hB != 0 {
		d = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	d = Q
	goto a
de:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto d5
	}
	ok = m.G13
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.Env.PyErr_GivenExceptionMatches(m, gz, ol)
	a = m.M
	if om == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	do = Fn3053(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	if do == 0 {
		goto g
	}
	O = do
	goto dg
dh:
	b0 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gA {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gA + 1
d6:
	gB = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gB {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = gB + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	gC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gC {
		goto bF
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gD
	if gD != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bF:
	gE = 3
	gF = b + 4
	bf = b1
	aI = b0
	goto di
dj:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b5 == 0 {
		goto g
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gV {
		goto g
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gW
	if gW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto g
t:
	hC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hC {
		goto bG
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hD
	if hD != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bG:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cd == 0 {
		goto aG
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hE {
		goto aG
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hF
	if hF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hG {
		goto bH
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hH
	if hH != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bH:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hI
	ce = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ce == hI {
		goto aH
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hJ {
		goto aH
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hK
	if hK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aH:
	hL = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	cf = *(*int32)(unsafe.Add(a, uint32(hL)))
	oX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(hL))) = oX
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hM
	cg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cf == hM {
		goto aI
	}
	hN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hN {
		goto aI
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hO
	if hO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aI:
	if ch == 0 {
		goto aJ
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hP {
		goto aJ
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hQ
	if hQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aJ:
	if cg == 0 {
		goto j
	}
	hR = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hR {
		goto j
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hS
	if hS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto j
d0:
	ov = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+84))
	if -1 < ow {
		goto u
	}
	if -1 < g1 {
		goto u
	}
	ox = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if ox&1073741824 == 0 {
		goto u
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if oy&64 == 0 {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ap)+172))
	if dq == 0 {
		goto d8
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	if g2 < 1 {
		Q = b7
		goto r
	}
	g3 = g2
	dr = dq + 16
d9:
	oz = *(*int32)(unsafe.Add(a, uint32(dr)))
	if oz == P {
		goto aD
	}
	g4 = g3 + -1
	if g4 == 0 {
		Q = b7
		goto r
	}
	g3 = g4
	dr = dr + 4
	goto d9
u:
	oB = m.Env.PyErr_GivenExceptionMatches(m, ap, P)
	a = m.M
	dt = oB
	goto bD
d8:
	ds = ap
ea:
	if ds == 0 {
		goto eb
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ds)+128))
	if g5 != P {
		ds = g5
		goto ea
	}
	goto aD
eb:
	oA = m.G15
	dt = base.B2i32(P == oA)
	goto bD
d2:
	oF = m.Env.PyObject_GetAttr(m, i, g8)
	a = m.M
	q = oF
	goto d3
d4:
	hb = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[90])))
	du = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[100])))
	oH = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, oG, du, oH)
	a = m.M
	if bh == 0 {
		goto ec
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hc {
		aq = bh
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hc + 1
	aq = bh
bI:
	hf = Fn3142(m, q, aq)
	a = m.M
	if hf < 0 {
		bk = q
		bl = aq
		bm = b8
		goto s
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hg {
		goto bJ
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hh
	if hh != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bJ:
	if hf == 0 {
		goto ed
	}
	hi = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[90])))
	dv = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[101])))
	oM = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, oL, dv, oM)
	a = m.M
	if bi == 0 {
		goto ee
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hj {
		ar = bi
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hj + 1
	ar = bi
bK:
	ho = Fn3142(m, q, ar)
	a = m.M
	if ho < 0 {
		bk = q
		bl = ar
		bm = b8
		goto s
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hp {
		goto bL
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hq
	if hq != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bL:
	hr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hr {
		goto bM
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hs
	if hs != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bM:
	if ho == 0 {
		goto t
	}
	bj = 0
	Fn3079(m, i, bj, bj, bj)
	a = m.M
	bk = bj
	bl = bj
	bm = 140
	goto s
v:
	bk = q
	bl = 0
	bm = b8
	goto s
ec:
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd == 0 {
		goto ef
	}
	oI = m.G13
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_GivenExceptionMatches(m, hd, oJ)
	a = m.M
	if oK == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ef:
	he = Fn3053(m, du)
	a = m.M
	if he == 0 {
		goto v
	}
	aq = he
	goto bI
ed:
	hm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hm {
		goto t
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hn
	if hn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto t
ee:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto eg
	}
	oN = m.G13
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_GivenExceptionMatches(m, hk, oO)
	a = m.M
	if oP == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eg:
	hl = Fn3053(m, dv)
	a = m.M
	if hl != 0 {
		ar = hl
		goto bK
	}
	goto v
dI:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		goto bN
	}
	o0 = m.G13
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = m.Env.PyErr_GivenExceptionMatches(m, hV, o1)
	a = m.M
	if o2 != 0 {
		goto eh
	}
	A = 141
	goto f
bN:
	dx = Fn3053(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dx
	if dx != 0 {
		E = dx
		goto dK
	}
	A = 141
	goto f
eh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bN
dL:
	hW = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= hW {
		hX = hW
		goto dM
	}
	d = 141
	goto a
bA:
	i4 = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[90])))
	dK = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[102])))
	pQ = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, pP, dK, pQ)
	a = m.M
	if bw == 0 {
		goto ei
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < i5 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = i5 + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	F = bw
ek:
	pU = m.G22
	if F == pU {
		goto bO
	}
	pV = m.G21
	if F == pV {
		goto bO
	}
	pW = m.G5
	if F != pW {
		goto el
	}
bO:
	pX = m.G22
	i8 = base.B2i32(F == pX)
em:
	i9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i9 {
		goto bP
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ja
	if ja != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bP:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jb
	if i8 == jb {
		goto bQ
	}
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	dM = pY
en:
	at = *(*int32)(unsafe.Add(a, uint32(dM)))
	if at == 0 {
		goto eo
	}
	pZ = m.G5
	if at != pZ {
		goto ep
	}
eo:
	jc = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if jc != 0 {
		dM = jc
		goto en
	}
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dN
	jf = dN
eq:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jf
	jh = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[90])))
	dP = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[102])))
	p2 = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, p1, dP, p2)
	a = m.M
	if bx == jg {
		goto er
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ji {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ji + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bx
	T = bx
et:
	p6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	p7 = m.G27
	if p6 == p7 {
		goto eu
	}
	jo = -2147483646
	jp = aA
	by = T
	aS = 0
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	bz = Fn3071(m, by, jp, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	if aS == 0 {
		goto aK
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jq {
		goto aK
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jr
	if jr != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	js = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < js {
		goto bR
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jt
	if jt != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if bz != 0 {
		goto ew
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jF = p8
	jG = p9
ex:
	cw = 0
	Fn3028(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
	Fn3028(m, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cw
	Fn3028(m, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cw
	qd = m.G51
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = Fn3040(m, aR, qe)
	a = m.M
	if qf != 0 {
		goto ey
	}
	jU = 150
ez:
	qs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3043(m, aR, qs, qt, qu)
	a = m.M
	d = jU
	goto a
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	h2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h2 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = h2 + 1
eA:
	dA = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dA
	h3 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < h3 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = h3 + 1
eB:
	o9 = m.Env.PyException_GetTraceback(m, as)
	a = m.M
	h4 = o9
	goto dQ
h:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ix
	co = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if co == ix {
		goto aL
	}
	iy = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iy {
		goto aL
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iz
	if iz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aL:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dD
	iA = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	pk = m.G51
	iB = 143
	if iA == dD {
		dJ = iB
		goto bS
	}
	S = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	z = *(*int32)(unsafe.Add(a, uint32(pk)))
	if S == z {
		goto eC
	}
	pl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(pl)+84))
	if iC&67108864 == 0 {
		goto eD
	}
	pm = Fn3047(m, S, z)
	a = m.M
	dI = pm
bT:
	if dI == 0 {
		dJ = iB
		goto bS
	}
eC:
	iJ = m.G1
	Fn3041(m, iJ+52609, 143, iJ+1693)
	a = m.M
	Fn3042(m, aL, b+40, b+56, b+60)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iK {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = iK + 1
eE:
	pt = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[94])))
	pu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(pu)+72))
	if iM == 0 {
		goto eF
	}
	pv = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, r, iL)
	a = m.M
	l = pv
eG:
	bs = 146
	if l != 0 {
		goto eH
	}
	iV = 0
	iW = bs
eI:
	bt = iV
	bu = 0
	bv = iW
w:
	cq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	Fn3028(m, bu)
	a = m.M
	Fn3028(m, bt)
	a = m.M
	Fn3143(m, cq, b+24, b+20, b+16)
	a = m.M
	Fn3042(m, cq, b+36, b+32, b+28)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iX {
		goto bU
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iY
	if iY != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bU:
	pB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	pC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn3043(m, cq, pB, pC, pD)
	a = m.M
	pE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	pF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	pG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn3069(m, cq, pE, pF, pG)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	dJ = bv
bS:
	pH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3043(m, aL, pH, pI, pJ)
	a = m.M
	d = dJ
	goto a
dR:
	h8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h8 == 0 {
		goto eJ
	}
	pc = m.G13
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = m.Env.PyErr_GivenExceptionMatches(m, h8, pd)
	a = m.M
	if pe == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eJ:
	dC = Fn3053(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dC
	if dC == 0 {
		goto h
	}
	R = dC
	goto dT
dU:
	ci = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(R)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < h9 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = h9 + 1
eK:
	ia = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ia {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ia + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	ib = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ib {
		goto bV
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ic
	if ic != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bV:
	id = 3
	ie = b + 4
	bp = cj
	aM = ci
	goto dV
dW:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cn == 0 {
		goto h
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iv {
		goto h
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iw
	if iw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	goto h
x:
	i1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < i1 {
		goto bW
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = i2
	if i2 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bW:
	pK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3028(m, pK)
	a = m.M
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i3
	Fn3028(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i3
	pL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3028(m, pL)
	a = m.M
	pM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3043(m, aL, pM, pN, pO)
	a = m.M
	goto bA
eM:
	iZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iZ {
		goto x
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i0
	if i0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto x
eD:
	pn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	po = *(*int32)(unsafe.Add(a, uint32(pn)+84))
	if -1 < po {
		goto y
	}
	if -1 < iC {
		goto y
	}
	pp = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if pp&1073741824 == 0 {
		goto y
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if pq&64 == 0 {
		goto y
	}
	iD = 1
	if S == z {
		br = iD
		goto l
	}
	dE = *(*int32)(unsafe.Add(a, uint32(S)+172))
	if dE == 0 {
		goto eN
	}
	iE = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	if 1 <= iE {
		goto eO
	}
	iI = 0
eP:
	dI = iI
	goto bT
y:
	ps = m.Env.PyErr_GivenExceptionMatches(m, S, z)
	a = m.M
	dI = ps
	goto bT
l:
	iI = br
	goto eP
eN:
	dH = S
eQ:
	if dH == 0 {
		goto eR
	}
	iH = *(*int32)(unsafe.Add(a, uint32(dH)+128))
	if iH != z {
		dH = iH
		goto eQ
	}
	br = iD
	goto l
eO:
	dF = dE + 16
	dG = iE + -1
eS:
	iF = *(*int32)(unsafe.Add(a, uint32(dF)))
	iG = base.B2i32(iF == z)
	if iF == z {
		br = iG
		goto l
	}
	if dG != 0 {
		dF = dF + 4
		dG = dG + -1
		goto eS
	}
	br = iG
	goto l
eR:
	pr = m.G15
	br = base.B2i32(z == pr)
	goto l
eF:
	pw = m.Env.PyObject_GetAttr(m, r, iL)
	a = m.M
	l = pw
	goto eG
eH:
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[97])))
	aN = Fn3045(m, py)
	a = m.M
	if aN == 0 {
		bt = 0
		bu = l
		bv = bs
		goto w
	}
	iN = Fn3142(m, l, aN)
	a = m.M
	if iN < 0 {
		bt = aN
		bu = l
		bv = bs
		goto w
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iO {
		goto bX
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iP
	if iP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bX:
	if iN == 0 {
		goto eM
	}
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[98])))
	aO = Fn3045(m, pA)
	a = m.M
	if aO == 0 {
		bt = 0
		bu = l
		bv = bs
		goto w
	}
	iQ = Fn3142(m, l, aO)
	a = m.M
	if iQ < 0 {
		bt = aO
		bu = l
		bv = bs
		goto w
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iR {
		goto bY
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iS
	if iS != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bY:
	iT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iT {
		goto bZ
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iU
	if iU != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bZ:
	if iQ == 0 {
		goto x
	}
	cp = 0
	Fn3079(m, r, cp, cp, cp)
	a = m.M
	iV = cp
	iW = 147
	goto eI
ei:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto b0
	}
	pR = m.G13
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = m.Env.PyErr_GivenExceptionMatches(m, i6, pS)
	a = m.M
	if pT != 0 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	d = 148
	goto a
b0:
	dL = Fn3053(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dL
	if dL != 0 {
		F = dL
		goto ek
	}
	d = 148
	goto a
eT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b0
el:
	i7 = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= i7 {
		i8 = i7
		goto em
	}
	d = 148
	goto a
bQ:
	if o == 0 {
		goto aM
	}
	jX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jX {
		goto aM
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jY
	if jY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	if ai == 0 {
		goto aN
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jZ {
		goto aN
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = j0
	if j0 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aN:
	if p == 0 {
		goto aO
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < j1 {
		goto aO
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = j2
	if j2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aO:
	if f == 0 {
		goto aP
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j3 {
		goto aP
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = j4
	if j4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aP:
	if J == 0 {
		goto aQ
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < j5 {
		goto aQ
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = j6
	if j6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aQ:
	if g == 0 {
		H = k
		goto e
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j7 {
		H = k
		goto e
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = j8
	if j8 != 0 {
		H = k
		goto e
	}
	lO = k
	goto a0
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	jd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jd {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = jd + 1
eU:
	dO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dO
	je = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < je {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = je + 1
eV:
	p0 = m.Env.PyException_GetTraceback(m, at)
	a = m.M
	jf = p0
	goto eq
b1:
	jE = 0
	jF = jE
	jG = jE
	goto ex
er:
	jj = m.Env.PyErr_Occurred(m)
	a = m.M
	if jj == 0 {
		goto eW
	}
	p3 = m.G13
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = m.Env.PyErr_GivenExceptionMatches(m, jj, p4)
	a = m.M
	if p5 == 0 {
		goto b1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eW:
	dQ = Fn3053(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dQ
	if dQ == 0 {
		goto b1
	}
	T = dQ
	goto et
eu:
	cr = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(T)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jk {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = jk + 1
eX:
	jl = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jl {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = jl + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cs
	jm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jm {
		goto b2
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jn
	if jn != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b2:
	jo = 3
	jp = b + 4
	by = cs
	aS = cr
	goto ev
ew:
	ju = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ju {
		goto b3
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jv
	if jv != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	qa = m.G5
	jw = *(*int32)(unsafe.Add(a, uint32(qa)))
	if 1073741823 < jw {
		goto eZ
	}
	qb = m.G5
	*(*int32)(unsafe.Add(a, uint32(qb))) = jw + 1
eZ:
	jx = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(jx)))
	qc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(jx))) = qc
	cu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ct == 0 {
		goto aR
	}
	jy = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jy {
		goto aR
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jz
	if jz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aR:
	if cv == 0 {
		goto aS
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jA {
		goto aS
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jB
	if jB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aS:
	if cu == 0 {
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jC {
		goto b
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jD
	if jD == 0 {
		cz = cu
		goto S
	}
	goto b
e0:
	jV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jV {
		goto b4
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jW
	if jW != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b4:
	qv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3028(m, qv)
	a = m.M
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dV
	Fn3028(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dV
	qw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3028(m, qw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dV
	qx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3043(m, aR, qx, qy, qz)
	a = m.M
	goto bQ
ey:
	jH = m.G1
	Fn3041(m, jH+52609, 150, jH+1693)
	a = m.M
	Fn3042(m, aR, b+60, b+40, b+56)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jI {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = jI + 1
e1:
	qg = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[94])))
	qh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(qh)+72))
	if jK == 0 {
		goto e2
	}
	qi = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, s, jJ)
	a = m.M
	U = qi
e3:
	dR = 153
	if U != 0 {
		goto e4
	}
	jQ = 0
	jR = dR
e5:
	dS = 0
	dT = jQ
	dU = jR
b5:
	cy = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	Fn3028(m, dS)
	a = m.M
	Fn3028(m, dT)
	a = m.M
	Fn3143(m, cy, b+28, b+32, b+36)
	a = m.M
	Fn3042(m, cy, b+16, b+20, b+24)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jS {
		goto b6
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jT
	if jT != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b6:
	qm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	qn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	qo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3043(m, cy, qm, qn, qo)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn3069(m, cy, qp, qq, qr)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	jU = dU
	goto ez
e2:
	qj = m.Env.PyObject_GetAttr(m, s, jJ)
	a = m.M
	U = qj
	goto e3
e4:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[103])))
	aT = Fn3045(m, ql)
	a = m.M
	if aT == 0 {
		dS = U
		dT = 0
		dU = dR
		goto b5
	}
	jL = Fn3142(m, U, aT)
	a = m.M
	if jL < 0 {
		dS = U
		dT = aT
		dU = dR
		goto b5
	}
	jM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jM {
		goto b7
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jN
	if jN != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b7:
	jO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jO {
		goto b8
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jP
	if jP != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
b8:
	if jL == 0 {
		goto e0
	}
	cx = 0
	Fn3079(m, s, cx, cx, cx)
	a = m.M
	jQ = cx
	jR = 154
	goto e5
cW:
	qH = *(*int32)(unsafe.Add(a, uint32(au)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+84))
	if -1 < qI {
		goto z
	}
	if -1 < kz {
		goto z
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if qJ&1073741824 == 0 {
		goto z
	}
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if qK&64 == 0 {
		goto z
	}
	dW = *(*int32)(unsafe.Add(a, uint32(au)+172))
	if dW == 0 {
		goto e6
	}
	kA = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	if kA < 1 {
		Z = A
		goto m
	}
	kB = kA
	dX = dW + 16
e7:
	qL = *(*int32)(unsafe.Add(a, uint32(dX)))
	if qL == V {
		goto ab
	}
	kC = kB + -1
	if kC == 0 {
		Z = A
		goto m
	}
	kB = kC
	dX = dX + 4
	goto e7
z:
	qN = m.Env.PyErr_GivenExceptionMatches(m, au, V)
	a = m.M
	dZ = qN
	goto a8
e6:
	dY = au
e8:
	if dY == 0 {
		goto e9
	}
	kD = *(*int32)(unsafe.Add(a, uint32(dY)+128))
	if kD != V {
		dY = kD
		goto e8
	}
	goto ab
e9:
	qM = m.G15
	dZ = base.B2i32(V == qM)
	goto a8
cY:
	qR = m.Env.PyObject_GetAttr(m, l0, kG)
	a = m.M
	W = qR
	goto cZ
c0:
	qS = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[104])))
	qT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(qT)+76))
	if kK == 0 {
		goto fa
	}
	qU = m.T0[kK].(func(*base.Module, int32, int32, int32) int32)(m, y, kJ, W)
	a = m.M
	kL = qU
fb:
	if kL < 0 {
		Y = W
		bA = kI
		goto n
	}
	kM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kM {
		goto b9
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kN
	if kN != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
b9:
	qW = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[92])))
	qX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(qX)+72))
	if kP == 0 {
		goto fc
	}
	qY = m.T0[kP].(func(*base.Module, int32, int32) int32)(m, l1, kO)
	a = m.M
	X = qY
fd:
	kQ = 158
	if X != 0 {
		goto fe
	}
	Y = 0
	bA = kQ
	goto n
fa:
	qV = m.Env.PyObject_SetAttr(m, y, kJ, W)
	a = m.M
	kL = qV
	goto fb
fc:
	qZ = m.Env.PyObject_GetAttr(m, l1, kO)
	a = m.M
	X = qZ
	goto fd
fe:
	q0 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[105])))
	q1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(q1)+76))
	if kS == 0 {
		goto ff
	}
	q2 = m.T0[kS].(func(*base.Module, int32, int32, int32) int32)(m, y, kR, X)
	a = m.M
	kT = q2
fg:
	if kT < 0 {
		Y = X
		bA = kQ
		goto n
	}
	kU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kU {
		goto ca
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kV
	if kV != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ca:
	cG = 0
	Fn3079(m, y, cG, cG, cG)
	a = m.M
	Y = cG
	bA = 159
	goto n
ff:
	q3 = m.Env.PyObject_SetAttr(m, y, kR, X)
	a = m.M
	kT = q3
	goto fg
c2:
	d0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < k2 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = k2 + 1
fh:
	bC = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if bC != 0 {
		goto fi
	}
	d1 = 0
cb:
	aW = d1
	aX = d0
	d2 = G
	goto c3
fi:
	k3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < k3 {
		d1 = bC
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = k3 + 1
	d1 = bC
	goto cb
cq:
	q9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(q9)+84))
	if lr&67108864 == 0 {
		goto fj
	}
	ra = Fn3047(m, ax, aa)
	a = m.M
	d7 = ra
cc:
	if d7 == 0 {
		ab = bD
		ac = aw
		goto d
	}
cd:
	lw = *(*int32)(unsafe.Add(a, uint32(I)+88))
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = lx
	if lw == lx {
		goto B
	}
	cM = lw
	goto cr
fj:
	rb = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+84))
	if -1 < rc {
		goto A
	}
	if -1 < lr {
		goto A
	}
	rd = *(*int32)(unsafe.Add(a, uint32(ax)+84))
	if rd&1073741824 == 0 {
		goto A
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if re&64 == 0 {
		goto A
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ax)+172))
	if d4 == 0 {
		goto fk
	}
	ls = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	if ls < 1 {
		ab = bD
		ac = aw
		goto d
	}
	d5 = d4 + 16
	lt = ls
fl:
	rf = *(*int32)(unsafe.Add(a, uint32(d5)))
	if rf == aa {
		goto cd
	}
	lu = lt + -1
	if lu == 0 {
		ab = bD
		ac = aw
		goto d
	}
	d5 = d5 + 4
	lt = lu
	goto fl
A:
	rh = m.Env.PyErr_GivenExceptionMatches(m, ax, aa)
	a = m.M
	d7 = rh
	goto cc
fk:
	d6 = ax
fm:
	if d6 == 0 {
		goto fn
	}
	lv = *(*int32)(unsafe.Add(a, uint32(d6)+128))
	if lv != aa {
		d6 = lv
		goto fm
	}
	goto cd
fn:
	rg = m.G15
	d7 = base.B2i32(aa == rg)
	goto cc
cs:
	rm = m.Env.PyObject_GetAttr(m, l0, lP)
	a = m.M
	j = rm
	goto ct
cu:
	rn = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[106])))
	ro = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(ro)+72))
	if lS == 0 {
		goto fo
	}
	rp = m.T0[lS].(func(*base.Module, int32, int32) int32)(m, l1, lR)
	a = m.M
	n = rp
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	if n != 0 {
		goto fq
	}
	mz = j
	mA = 163
	goto cv
fo:
	rq = m.Env.PyObject_GetAttr(m, l1, lR)
	a = m.M
	n = rq
	goto fp
fq:
	ad = 0
aT:
	lT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lT {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = lT + 1
fr:
	rr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rs = m.G27
	if rr == rs {
		goto fs
	}
	ay = j
	cP = aA
	cQ = -2147483647
	ae = 0
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ru
	e = Fn3071(m, ay, cP, cQ)
	a = m.M
	if ae == 0 {
		goto aV
	}
	lY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lY {
		goto aV
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lZ
	if lZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aV:
	l2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < l2 {
		goto ce
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = l3
	if l3 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ce:
	l4 = 164
	if e != 0 {
		goto ft
	}
	cU = 0
	ef = ad
	eg = l4
cf:
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ml
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ml
	bI = cU
	ms = ef
	mt = j
	mu = eg
	mv = H
	mw = n
	goto a2
fu:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eh
	mo = m.G5
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < mp {
		mr = mo
		goto fv
	}
	mq = m.G5
	*(*int32)(unsafe.Add(a, uint32(mq))) = mp + 1
	mr = mq
fv:
	a0 = n
	ei = b
	a1 = e
	a2 = j
	a3 = B
	ej = mr
	a4 = H
	goto a1
fs:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < lU {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = lU + 1
fw:
	lV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < lV {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = lV + 1
fx:
	eb = 2
	ec = b + 4
	lW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lW {
		ay = bE
		cP = ec
		cQ = eb
		ae = bF
		goto aU
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lX
	if lX != 0 {
		ay = bE
		cP = ec
		cQ = eb
		ae = bF
		goto aU
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ay = bE
	cP = ec
	cQ = eb
	ae = bF
	goto aU
fy:
	mm = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < mm {
		ad = e
		goto aT
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = mn
	if mn != 0 {
		ad = e
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	ad = e
	goto aT
ft:
	l5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l5 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l5 + 1
fz:
	if ad == 0 {
		goto aW
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < l6 {
		goto aW
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = l7
	if l7 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aW:
	rv = m.G22
	if e == rv {
		goto cg
	}
	rw = m.G21
	if e == rw {
		goto cg
	}
	rx = m.G5
	if e != rx {
		goto fA
	}
cg:
	ry = m.G22
	l9 = base.B2i32(e == ry)
fB:
	ma = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ma {
		goto ch
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mb
	if mb != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ch:
	if l9 == 0 {
		goto fu
	}
	mc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mc {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = mc + 1
fC:
	rz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	rA = m.G27
	if rz == rA {
		goto fD
	}
	az = n
	cR = aA
	af = 0
	cS = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	cT = Fn3071(m, az, cR, cS)
	a = m.M
	if af == 0 {
		goto aY
	}
	mh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mh {
		goto aY
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mi
	if mi != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aY:
	mj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < mj {
		goto ci
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mk
	if mk != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ci:
	if cT != 0 {
		goto fy
	}
	cU = 0
	ef = e
	eg = 165
	goto cf
fA:
	l8 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= l8 {
		l9 = l8
		goto fB
	}
	cU = e
	ef = e
	eg = l4
	goto cf
fD:
	bG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	md = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < md {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = md + 1
fE:
	me = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < me {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = me + 1
fF:
	ed = 2
	ee = b + 4
	mf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mf {
		az = bG
		cR = ee
		af = bH
		cS = ed
		goto aX
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mg
	if mg != 0 {
		az = bG
		cR = ee
		af = bH
		cS = ed
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	az = bG
	cR = ee
	af = bH
	cS = ed
	goto aX
}
func Fn5619(m *base.Module, l0 int32) int32 {
	a := m.M
	var lr, b, ls, dV, lt, lu, lv, dW, dX, cv, cR, dY, dZ, d0, d1, d2 int32
	var d3, cS, lw, lx, ly, lz, cT, d4, cU, d5, lA, d6, cV, lB, d7, lC int32
	var d8, d9, ea, eb, ec, ed, ee, cW, P, bP, ef, eg, cX, lD, lE, a9 int32
	var cw, aO, lF, lG, eh, ei, lH, ej, ek, cY, bQ, lI, lJ, cZ, cx, c0 int32
	var c1, cy, cz, c2, c3, cA, c4, lK, el, em, cB, lL, cC, en, eo, lM int32
	var ep, eq, c5, cD, er, es, et, c6, c7, eu, ev, ew, ex, ey, c8, ez int32
	var eA, lN, lO, lP, eB, lQ, eC, lR, eD, bR, eE, eF, eG, eH, lS, lT int32
	var eI, lU, lV, lW, lX, lY, c9, lZ, l1, l2, l3, da, l4, l5, eJ, l6 int32
	var l7, ap, db, l8, l9, ma, mb, mc, md, me, mf, C, mg, cE, mh, mi int32
	var mj, eK, mk, dc, Q, dd, eL, eM, ba, eN, bb, eO, ml, mm, mn, eP int32
	var eQ, bc, eR, mo, mp, mq, eS, eT, bd, eU, mr, ms, mt, eV, eW, eX int32
	var eY, aP, mu, mv, mw, mx, my, mz, mA, eZ, be, bf, mB, mC, mD, mE int32
	var mF, mG, de, e0, bg, mH, mI, mJ, e1, e2, e3, e4, e5, df, mK, dg int32
	var mL, R, dh, e6, e7, bh, e8, bi, e9, mM, mN, mO, fa, fb, bj, fc int32
	var mP, mQ, mR, fd, fe, bk, ff, mS, mT, mU, fg, fh, fi, fj, di, mV int32
	var fk, mW, ah, fl, fm, cF, fn, bl, fo, mX, mY, mZ, fp, fq, bm, fr int32
	var m0, m1, m2, fs, ft, fu, fv, dj, m3, m4, m5, aQ, fw, m6, fx, bn int32
	var fy, m7, m8, m9, fz, fA, fB, fC, na, nb, ai, nc, nd, ne, nf, fD int32
	var fE, dk, fF, fG, fH, fI, dl, ng, nh, ni, aR, fJ, nj, fK, bo, fL int32
	var nk, nl, nm, fM, fN, fO, fP, dm, nn, no, np, aS, fQ, nq, fR, bp int32
	var fS, nr, ns, nt, fT, fU, fV, fW, dn, nu, nv, nw, aT, fX, nx, fY int32
	var bq, fZ, ny, nz, nA, f0, f1, f2, f3, nB, nC, aj, cG, nD, nE, aU int32
	var nF, nG, br, f4, aV, f5, f6, f7, f8, nH, nI, bs, f9, ga, bt, gb int32
	var gc, gd, ge, do, gf, nJ, aW, gg, bu, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, gs, nK, nL, nM, dp, gt, gu, gv, nN, nO, bS, nP, nQ int32
	var bv, gw, gx, gy, gz, nR, nS, nT, dq, gA, gB, nU, nV, bw, dr, nW int32
	var gC, nX, aX, gD, bx, gE, gF, gG, gH, gI, gJ, gK, gL, gM, cH, gN int32
	var nY, nZ, n0, ds, gO, gP, n1, n2, aY, gQ, n3, n4, by, bz, gR, gS int32
	var gT, gU, D, gV, gW, gX, gY, z, gZ, g0, g1, bT, G, g2, g3, g4 int32
	var n5, A, g5, n6, n7, g6, g7, V, g8, g9, n8, n9, oa, ob, W, ha int32
	var hb, oc, od, oe, hc, hd, of, og, oh, he, bU, oi, oj, ok, ol, ak int32
	var om, hf, hg, hh, hi, hj, hk, on, oo, op, hl, oq, or, hm, hn, ho int32
	var hp, os, ot, aZ, ou, hq, hr, ov, ow, ox, hs, ht, hu, hv, hw, hx int32
	var hy, hz, oy, oz, aD, cI, dt, oA, oB, bA, oC, bB, hA, hB, bC, hC int32
	var hD, hE, hF, hG, hH, hI, E, hJ, hK, hL, e, hM, hN, hO, p, hP int32
	var du, hQ, oD, oE, c, hR, oF, oG, hS, hT, oH, oI, hU, hV, hW, oJ int32
	var oK, hX, dv, aE, J, hY, oL, oM, oN, oO, H, hZ, h0, oP, oQ, oR int32
	var h1, h2, oS, oT, oU, h3, h4, oV, oW, oX, h5, h6, oY, oZ, o0, h7 int32
	var bV, o1, o2, o3, o4, al, o5, h8, h9, ia, ib, ic, id, o6, o7, o8 int32
	var ie, o9, pa, ig, ih, ii, ij, bW, Y, ik, il, pb, pc, pd, im, in int32
	var pe, pf, pg, dw, bX, ph, pi, pj, pk, aq, pl, bY, pm, pn, po, io int32
	var pp, pq, ip, iq, ir, is, cJ, ar, it, iu, pr, ps, pt, iv, bZ, pu int32
	var pv, pw, px, as, py, b0, pz, pA, pB, iw, pC, pD, ix, iy, iz, iA int32
	var cK, at, iB, iC, pE, pF, pG, dx, b1, pH, pI, pJ, pK, au, pL, b2 int32
	var pM, pN, pO, iD, pP, pQ, iE, iF, iG, iH, cL, av, iI, iJ, pR, pS int32
	var pT, iK, b3, pU, pV, pW, pX, aw, pY, b4, pZ, p0, p1, iL, p2, p3 int32
	var iM, iN, iO, iP, cM, ax, iQ, iR, p4, p5, p6, dy, b5, p7, p8, p9 int32
	var qa, ay, qb, b6, qc, qd, qe, iS, qf, qg, iT, iU, iV, iW, qh, qi int32
	var a0, iX, qj, iY, iZ, qk, ql, qm, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var qn, qo, a1, dz, i8, qp, qq, bD, bE, i9, ja, jb, jc, F, jd, je int32
	var jf, x, jg, jh, ji, y, jj, dA, jk, qr, qs, f, jl, qt, qu, jm int32
	var jn, qv, qw, jo, jp, jq, qx, qy, jr, dB, am, I, dC, qz, qA, qB int32
	var qC, B, js, jt, qD, qE, qF, ju, jv, qG, qH, qI, jw, jx, qJ, qK int32
	var qL, jy, jz, qM, qN, qO, jA, jB, qP, qQ, qR, dD, b7, qS, qT, qU int32
	var qV, an, qW, jC, jD, jE, jF, jG, jH, qX, qY, qZ, jI, q0, q1, jJ int32
	var jK, jL, jM, b8, Z, jN, jO, q2, q3, q4, jP, jQ, q5, q6, q7, jR int32
	var b9, q8, q9, ra, rb, az, rc, ca, rd, re, rf, jS, rg, rh, jT, jU int32
	var jV, jW, a2, S, dE, jX, ri, rj, rk, X, jY, jZ, rl, rm, rn, j0 int32
	var j1, ro, rp, rq, j2, cb, rr, rs, rt, ru, ao, rv, j3, j4, j5, j6 int32
	var j7, j8, rw, rx, ry, j9, rz, rA, ka, kb, kc, kd, rB, rC, a3, rD int32
	var ke, kf, rE, rF, rG, kg, kh, ki, kj, kk, kl, km, kn, aa, ko, dF int32
	var kp, rH, rI, rJ, kq, kr, rK, rL, rM, dG, cc, rN, rO, rP, rQ, aF int32
	var rR, cd, ks, rS, rT, rU, kt, ku, T, cN, kv, rV, rW, rX, kw, rY int32
	var rZ, r0, kx, r1, r2, r3, ce, r4, ky, r5, r6, r7, aA, r8, r9, dH int32
	var kz, cf, kA, kB, sa, sb, sc, dI, kC, kD, U, kE, cO, kF, sd, se int32
	var sf, kG, kH, sg, sh, si, kI, kJ, sj, sk, sl, dJ, cg, sm, sn, so int32
	var sp, aB, sq, sr, dK, kK, ch, kL, ss, st, su, kM, kN, bF, kO, sv int32
	var sw, sx, kP, kQ, K, L, N, O, ci, cj, ck, cl, cm, kR, kS, kT int32
	var dL, dM, dN, dO, bG, bH, bI, bJ, kU, kV, kW, kX, kY, kZ, k0, k1 int32
	var k2, k3, k4, aG, aH, aI, dP, ab, ac, cP, r, s, t, u, v, w int32
	var i, j, q, k, l, n, o, k5, k6, k7, k8, bK, bL, bM, bN, bO int32
	var aJ, aK, aL, aM, aN, k9, la, cn, co, cp, cq, a4, a5, a6, a7, lb int32
	var lc, cr, cs, ct, cu, a8, ld, le, ad, ae, af, ag, lf, lg, lh, sy int32
	var sz, sA, dQ, dR, li, lj, lk, ll, d, g, h, sB, lm, sC, sD, dS int32
	var ln, cQ, sE, lo, lp, sF, sG, sH, sI, aC, sJ, sK, lq, dT, dU int32
	var sL, sM int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lA, om, ou, o5, pl, py, pL, pY, qb, qj, qW, rc, rv, rD, rR, r8
	_ = sq
	lr = m.G0
	b = lr - 256
	m.G0 = b
	ls = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[108])))
	if dV == 0 {
		goto bn
	}
	if dV != l0 {
		goto bo
	}
	dT = 0
	dU = b
C:
	m.G0 = dU + 256
	return dT
bn:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dW {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dW + 1
bp:
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[108]))) = l0
	cv = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[109]))) = cv
	cR = 0
	if cv != 0 {
		goto bq
	}
	d = b
	g = cR
	h = 1
a:
	sB = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[108])))
	if lm == 0 {
		goto br
	}
	sC = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[109])))
	if g^1|base.B2i32(sD == 0) != 0 {
		cQ = lm
		goto bs
	}
	dS = m.G1
	Fn5641(m, dS+40797, h, dS+2561)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[108])))
	if ln == 0 {
		aC = d
		goto h
	}
	cQ = ln
bs:
	sE = m.G1
	*(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[108]))) = 0
	lo = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lo {
		aC = d
		goto h
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lp
	if lp != 0 {
		aC = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	aC = d
h:
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[108])))
	if sK != 0 {
		goto bt
	}
	lq = -1
bu:
	dT = lq
	dU = aC
	goto C
bo:
	lt = m.G1
	lu = m.G6
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	m.Env.PyErr_SetString(m, lv, lt+119357)
	a = m.M
	dT = -1
	dU = b
	goto C
bq:
	dY = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dY {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dY + 1
bv:
	dZ = m.G1
	d0 = m.Env.PyImport_AddModuleRef(m, dZ+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[110]))) = d0
	if d0 == 0 {
		d = b
		g = cR
		h = 1
		goto a
	}
	d1 = m.G1
	d2 = m.Env.PyImport_AddModuleRef(m, d1+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[111]))) = d2
	if d2 == 0 {
		d = b
		g = cR
		h = 1
		goto a
	}
	d3 = 0
	cS = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[108])))
	lx = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[110])))
	ly = m.Env.PyObject_SetAttrString(m, lw, cS+93996, lx)
	a = m.M
	if !(d3 <= ly) {
		d = b
		g = d3
		h = 1
		goto a
	}
	lz = m.G7
	cT = *(*int32)(unsafe.Add(a, uint32(lz)))
	if cT&-65536 == 51314688 {
		goto bw
	}
	d4 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cT) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cT)>>(uint(d4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cU + 40802
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cU + 53884
	d5 = b + 48
	lA = m.Env.PyOS_snprintf(m, d5, int32(200), cU+71310, b+d4)
	a = m.M
	d6 = 1
	cV = 0
	lB = m.Env.PyErr_WarnEx(m, cV, d5, d6)
	a = m.M
	if lB < cV {
		d = b
		g = cV
		h = d6
		goto a
	}
bw:
	d7 = 0
	lC = m.G1
	d8 = m.Env.PyTuple_New(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[112]))) = d8
	if d8 == 0 {
		d = b
		g = d7
		h = 1
		goto a
	}
	d9 = 0
	ea = m.G1
	eb = m.Env.PyBytes_FromStringAndSize(m, ea+122704, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[113]))) = eb
	if eb == 0 {
		d = b
		g = d9
		h = 1
		goto a
	}
	ec = 0
	ed = m.G1
	ee = m.Env.PyUnicode_FromStringAndSize(m, ed+122704, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[114]))) = ee
	if ee == 0 {
		d = b
		g = ec
		h = 1
		goto a
	}
	cW = 0
	P = m.Env.PyBytes_FromStringAndSize(m, cW, int32(4244))
	a = m.M
	if P == cW {
		d = b
		g = cW
		h = 1
		goto a
	}
	bP = P + 16
	ef = 0
	eg = ef
	cX = ef
bx:
	lD = m.G1
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(lD+393904+cX))))
	a9 = eg
	cw = lE | 65280
	aO = cX + 1
by:
	if cw&1 == 0 {
		goto bz
	}
	lF = m.G1
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(lF+393904+aO))))
	*(*uint8)(unsafe.Add(a, uint32(bP+a9))) = uint8(lG)
	eh = 1
	cy = a9 + eh
	cz = aO + eh
bA:
	if 4244 <= uint32(cy) {
		goto bB
	}
	if cw&512 == 0 {
		eg = cy
		cX = cz
		goto bx
	}
	a9 = cy
	cw = int32(uint32(cw) >> 1)
	aO = cz
	goto by
bB:
	if cz != 2176 {
		goto bC
	}
	c2 = 0
	c3 = c2
	cA = c2
	c4 = c2
bD:
	lK = m.G1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(lK+393136+cA))))
	em = 0
	cB = m.Env.PyUnicode_DecodeUTF8(m, bP+c3, el, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cB
	if cB == em {
		cC = cB
		goto D
	}
	if uint32(c4) < 40 {
		cC = cB
		goto D
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cC = lL
D:
	if cC != 0 {
		goto bE
	}
	en = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < en {
		goto E
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eo
	if eo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	d = b
	g = 0
	h = 1
	goto a
bz:
	ei = aO + 2
	lH = m.G1
	ej = lH + 393904 + aO
	ek = int32(*(*int8)(unsafe.Add(a, uint32(ej))))
	cY = ek & 255
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ej+1))))
	if ek <= -1 {
		goto bF
	}
	cZ = ei
	cx = bQ
	c0 = cY
F:
	c1 = cx + 3
	if c1 == 0 {
		goto bG
	}
	base.MemoryCopy(m, bP+a9, bP+(a9-(c0+cx))+-3, c1)
bG:
	cy = c1 + a9
	cz = cZ
	goto bA
bF:
	if !(base.I32_extend8_s(bQ) < 0) {
		cZ = ei
		cx = bQ & 31
		c0 = bQ<<2&384 + cY
		goto F
	}
	lI = m.G1
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(lI+393904+aO+2))))
	cZ = aO + 3
	cx = lJ
	c0 = bQ<<7&16256 + cY
	goto F
G:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	d = b
	g = lk
	h = ll
	goto a
bC:
	sy = m.G1
	sz = m.G6
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	m.Env.PyErr_SetString(m, sA, sy+70322)
	a = m.M
	dQ = 0
	dR = 1
	li = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < li {
		d = b
		g = dQ
		h = dR
		goto a
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lj
	if lj != 0 {
		d = b
		g = dQ
		h = dR
		goto a
	}
	lk = dQ
	ll = dR
	goto G
bH:
	c5 = ep
	cD = -84
bI:
	er = m.G1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er+393808+cD+84))))
	et = m.Env.PyBytes_FromStringAndSize(m, bP+c5, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er+950052+cD+1040))) = et
	if et != 0 {
		goto bJ
	}
	c6 = 0
	c7 = 1
	eu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eu {
		d = b
		g = c6
		h = c7
		goto a
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ev
	if ev == 0 {
		lk = c6
		ll = c7
		goto G
	}
	d = b
	g = c6
	h = c7
	goto a
bE:
	lM = m.G1
	*(*int32)(unsafe.Add(a, uint32(lM+950052+cA+284))) = cC
	ep = c3 + el
	eq = c4 + 1
	if eq != 168 {
		c3 = ep
		cA = cA + 4
		c4 = eq
		goto bD
	}
	goto bH
bK:
	ex = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ex {
		goto H
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ey
	if ey != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	c8 = 284
bL:
	ez = 0
	eA = 1
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN+950052+c8)))
	lP = m.Env.PyObject_Hash(m, lO)
	a = m.M
	if lP == -1 {
		d = b
		g = ez
		h = eA
		goto a
	}
	eB = c8 + 4
	if eB != 1040 {
		c8 = eB
		goto bL
	}
	lQ = m.G1
	eC = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[115]))) = eC
	if eC == 0 {
		d = b
		g = ez
		h = eA
		goto a
	}
	lR = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = lR
	eD = 1
	bR = m.Env.PyTuple_Pack(m, eD, b)
	a = m.M
	if bR == 0 {
		goto bM
	}
	eE = m.G1
	eF = Fn5620(m, 0, eE+812416, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[116]))) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eG {
		eI = eF
		goto bN
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = eH
	if eH != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bO:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[116])))
	eI = lT
bN:
	if eI != 0 {
		goto I
	}
bM:
	lU = m.Env.PyErr_Occurred(m)
	a = m.M
	if lU == 0 {
		goto I
	}
	d = b
	g = 1
	h = eD
	goto a
bJ:
	ew = cD + 4
	if ew != 0 {
		c5 = c5 + es
		cD = ew
		goto bI
	}
	goto bK
I:
	lV = m.Env.PyErr_Occurred(m)
	a = m.M
	if lV != 0 {
		goto d
	}
	lW = m.Env.PyErr_Occurred(m)
	a = m.M
	if lW != 0 {
		goto d
	}
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[117])))
	if lY == 0 {
		goto bP
	}
	c9 = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[108])))
	l1 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[118])))
	l2 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[119])))
	l3 = m.Env.PyObject_SetAttr(m, lZ, l1, l2)
	a = m.M
	if l3 < 0 {
		goto d
	}
bP:
	da = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if da == 0 {
		goto d
	}
	l4 = m.G1
	l5 = m.Env.PyDict_GetItemString(m, da, l4+40802)
	a = m.M
	if l5 != 0 {
		goto bQ
	}
	eJ = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[108])))
	l7 = m.Env.PyDict_SetItemString(m, da, eJ+40802, l6)
	a = m.M
	if l7 < 0 {
		goto d
	}
bQ:
	ap = m.G1
	db = m.G9
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[120]))) = db
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[121]))) = db
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[122]))) = db
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[123]))) = ap + 951004
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[124]))) = ap + 950872
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[125]))) = ap + 950848
	l8 = Fn5621(m)
	a = m.M
	if l8 < 0 {
		goto d
	}
	l9 = Fn5622(m)
	a = m.M
	if l9 < 0 {
		goto d
	}
	ma = Fn5623(m)
	a = m.M
	if ma < 0 {
		goto d
	}
	mb = Fn5624(m)
	a = m.M
	if mb < 0 {
		goto d
	}
	mc = Fn5625(m)
	a = m.M
	if mc < 0 {
		goto d
	}
	md = Fn5626(m)
	a = m.M
	if md < 0 {
		goto d
	}
	me = Fn5627(m)
	a = m.M
	if me < 0 {
		goto d
	}
	mf = Fn5628(m)
	a = m.M
	if mf < 0 {
		goto d
	}
	C = 1
	mg = Fn5629(m)
	a = m.M
	if 0 <= mg {
		goto bR
	}
	d = b
	g = C
	h = 1
	goto a
d:
	lh = 1
	d = b
	g = lh
	h = lh
	goto a
bR:
	cE = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mj
	eK = 3
	mk = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[129])))
	dc = 0
	Q = Fn5630(m, mk, b+48, eK, dc, dc)
	a = m.M
	if Q == dc {
		d = b
		g = C
		h = eK
		goto a
	}
	dd = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[128])))
	eM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[127])))
	ba = 3
	eN = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[126])))
	bb = Fn5631(m, Q, eN)
	a = m.M
	if bb == 0 {
		ab = ba
		ac = Q
		goto f
	}
	eO = 0
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[109])))
	mn = m.Env.PyDict_SetItem(m, mm, eN, bb)
	a = m.M
	if mn < eO {
		K = bb
		L = ba
		N = Q
		O = eO
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eP {
		goto J
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eQ
	if eQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
J:
	bc = Fn5631(m, Q, eM)
	a = m.M
	if bc == 0 {
		ab = ba
		ac = Q
		goto f
	}
	eR = 0
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[109])))
	mq = m.Env.PyDict_SetItem(m, mp, eM, bc)
	a = m.M
	if mq < eR {
		K = bc
		L = ba
		N = Q
		O = eR
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eS {
		goto K
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eT
	if eT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	bd = Fn5631(m, Q, eL)
	a = m.M
	if bd == 0 {
		ab = ba
		ac = Q
		goto f
	}
	eU = 0
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[109])))
	mt = m.Env.PyDict_SetItem(m, ms, eL, bd)
	a = m.M
	if mt < eU {
		K = bd
		L = ba
		N = Q
		O = eU
		goto e
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eV {
		goto L
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eW
	if eW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
L:
	eX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eX {
		goto M
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eY
	if eY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	aP = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[136])))
	eZ = 0
	be = Fn5630(m, mA, b+48, 6, eZ, eZ)
	a = m.M
	if be != 0 {
		goto bS
	}
	d = b
	g = C
	h = 4
	goto a
g:
	lf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lf {
		d = ad
		g = ae
		h = af
		goto a
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lg
	if lg != 0 {
		d = ad
		g = ae
		h = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	d = ad
	g = ae
	h = af
	goto a
o:
	if a8 == 0 {
		goto r
	}
	ld = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ld {
		goto r
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = le
	if le != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
r:
	if cu == 0 {
		d = cr
		g = cs
		h = ct
		goto a
	}
	ad = cr
	ae = cs
	af = ct
	ag = cu
	goto g
l:
	lb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lb {
		cr = b
		cs = C
		ct = a4
		cu = a5
		a8 = a6
		goto o
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lc
	if lc != 0 {
		cr = b
		cs = C
		ct = a4
		cu = a5
		a8 = a6
		goto o
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	cr = b
	cs = C
	ct = a4
	cu = a5
	a8 = a6
	goto o
p:
	if cq == 0 {
		cr = b
		cs = C
		ct = cn
		cu = co
		a8 = cp
		goto o
	}
	a4 = cn
	a5 = co
	a6 = cp
	a7 = cq
	goto l
j:
	k9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < k9 {
		cn = aJ
		co = aL
		cp = aM
		cq = aN
		goto p
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = la
	if la != 0 {
		cn = aJ
		co = aL
		cp = aM
		cq = aN
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	cn = aJ
	co = aL
	cp = aM
	cq = aN
	goto p
m:
	if bL == 0 {
		cn = bK
		co = bM
		cp = bN
		cq = bO
		goto p
	}
	aJ = bK
	aK = bL
	aL = bM
	aM = bN
	aN = bO
	goto j
b:
	k5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < k5 {
		goto N
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = k6
	if k6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	if i == 0 {
		bK = j
		bL = k
		bM = l
		bN = n
		bO = o
		goto m
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k7 {
		bK = j
		bL = k
		bM = l
		bN = n
		bO = o
		goto m
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = k8
	if k8 != 0 {
		bK = j
		bL = k
		bM = l
		bN = n
		bO = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bK = j
	bL = k
	bM = l
	bN = n
	bO = o
	goto m
c:
	i = 0
	j = r
	q = s
	k = t
	l = u
	n = v
	o = w
	goto b
f:
	cP = 0
	r = ab
	s = ac
	t = cP
	u = cP
	v = cP
	w = cP
	goto c
i:
	dP = 0
	r = aG
	s = aH
	t = dP
	u = aI
	v = dP
	w = dP
	goto c
O:
	k4 = 0
	r = k0
	s = k1
	t = k2
	u = k3
	v = k4
	w = k4
	goto c
P:
	r = 23
	s = z
	t = V
	u = g9
	v = A
	w = G
	goto c
Q:
	kZ = 0
	r = kV
	s = kW
	t = kZ
	u = kZ
	v = kX
	w = kY
	goto c
R:
	r = aE
	s = e
	t = hY
	u = c
	v = J
	w = p
	goto c
k:
	kU = 0
	r = bG
	s = bH
	t = kU
	u = bI
	v = kU
	w = bJ
	goto c
s:
	dO = 0
	r = dL
	s = dM
	t = dO
	u = dO
	v = dN
	w = dO
	goto c
S:
	i = f
	j = 76
	q = x
	k = 0
	l = y
	n = kS
	o = kT
	goto b
n:
	kR = 0
	i = ci
	j = cj
	q = ck
	k = kR
	l = cl
	n = cm
	o = kR
	goto b
e:
	ci = K
	cj = L
	ck = N
	cl = O
	cm = 0
	goto n
bS:
	bf = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mG
	de = 0
bT:
	e0 = *(*int32)(unsafe.Add(a, uint32(b+48+de)))
	bg = Fn5631(m, be, e0)
	a = m.M
	if bg == 0 {
		goto T
	}
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[109])))
	mJ = m.Env.PyDict_SetItem(m, mI, e0, bg)
	a = m.M
	if mJ < 0 {
		goto T
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e1 {
		goto U
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = e2
	if e2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
U:
	e3 = de + 4
	if e3 != 24 {
		de = e3
		goto bT
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e4 {
		goto V
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e5
	if e5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
V:
	df = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mK
	sL = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = sL
	dg = 0
	mL = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[139])))
	R = Fn5630(m, mL, b+48, 3, dg, dg)
	a = m.M
	if R != 0 {
		goto bU
	}
	d = b
	g = C
	h = 6
	goto a
W:
	fH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fH {
		goto X
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fI
	if fI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	if fG == 0 {
		goto q
	}
	dl = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[141])))
	ni = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[142])))
	aR = Fn5630(m, nh, b+48, 1, ni, 2)
	a = m.M
	if aR != 0 {
		goto bV
	}
	d = b
	g = 1
	h = 12
	goto a
T:
	fF = 0
	ci = bg
	cj = 4
	ck = be
	cl = fF
	cm = fF
	goto n
bU:
	dh = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[143])))
	e7 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[138])))
	bh = 6
	e8 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[137])))
	bi = Fn5631(m, R, e8)
	a = m.M
	if bi == 0 {
		aG = bh
		aH = R
		aI = dg
		goto i
	}
	e9 = 0
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[109])))
	mO = m.Env.PyDict_SetItem(m, mN, e8, bi)
	a = m.M
	if mO < e9 {
		K = bi
		L = bh
		N = R
		O = e9
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fa {
		goto Y
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fb
	if fb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
Y:
	bj = Fn5631(m, R, e7)
	a = m.M
	if bj == 0 {
		ab = bh
		ac = R
		goto f
	}
	fc = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[109])))
	mR = m.Env.PyDict_SetItem(m, mQ, e7, bj)
	a = m.M
	if mR < fc {
		K = bj
		L = bh
		N = R
		O = fc
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fd {
		goto Z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fe
	if fe != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
Z:
	bk = Fn5631(m, R, e6)
	a = m.M
	if bk == 0 {
		ab = bh
		ac = R
		goto f
	}
	ff = 0
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[109])))
	mU = m.Env.PyDict_SetItem(m, mT, e6, bk)
	a = m.M
	if mU < ff {
		K = bk
		L = bh
		N = R
		O = ff
		goto e
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fg {
		goto aa
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fh
	if fh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aa:
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto ab
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	di = m.G1
	sM = *(*int64)(unsafe.Add(a, uint32(di)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sM
	mV = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[145])))
	fk = 2
	mW = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[146])))
	ah = Fn5630(m, mV, b+48, fk, mW, fk)
	a = m.M
	if ah == 0 {
		d = b
		g = C
		h = 8
		goto a
	}
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[147])))
	cF = 8
	fn = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[144])))
	bl = Fn5631(m, ah, fn)
	a = m.M
	if bl == 0 {
		ab = cF
		ac = ah
		goto f
	}
	fo = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[109])))
	mZ = m.Env.PyDict_SetItem(m, mY, fn, bl)
	a = m.M
	if mZ < fo {
		K = bl
		L = cF
		N = ah
		O = fo
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fp {
		goto ac
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fq
	if fq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ac:
	bm = Fn5631(m, ah, fm)
	a = m.M
	if bm == 0 {
		ab = cF
		ac = ah
		goto f
	}
	fr = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[109])))
	m2 = m.Env.PyDict_SetItem(m, m1, fm, bm)
	a = m.M
	if m2 < fr {
		K = bm
		L = cF
		N = ah
		O = fr
		goto e
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fs {
		goto ad
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ft
	if ft != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ad:
	fu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fu {
		goto ae
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fv
	if fv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ae:
	dj = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[149])))
	m5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[150])))
	aQ = Fn5630(m, m4, b+48, 1, m5, 2)
	a = m.M
	if aQ == 0 {
		d = b
		g = 1
		h = 9
		goto a
	}
	fw = 9
	m6 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[148])))
	bn = Fn5631(m, aQ, fx)
	a = m.M
	if bn == 0 {
		ab = fw
		ac = aQ
		goto f
	}
	fy = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[109])))
	m9 = m.Env.PyDict_SetItem(m, m8, fx, bn)
	a = m.M
	if m9 < fy {
		K = bn
		L = fw
		N = aQ
		O = fy
		goto e
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fz {
		goto af
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fA
	if fA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
af:
	fB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fB {
		goto ag
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fC
	if fC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ag:
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[130])))
	ai = Fn5632(m, nb)
	a = m.M
	if ai == 0 {
		d = b
		g = 1
		h = 11
		goto a
	}
	nc = m.G22
	if ai == nc {
		goto ah
	}
	nd = m.G21
	if ai == nd {
		goto ah
	}
	ne = m.G5
	if ai != ne {
		goto bW
	}
ah:
	nf = m.G22
	fG = base.B2i32(ai == nf)
	goto W
bW:
	fD = 0
	fE = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	if fD <= fE {
		fG = fE
		goto W
	}
	dk = 0
	r = 11
	s = ai
	t = dk
	u = fD
	v = dk
	w = dk
	goto c
q:
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[135])))
	aj = Fn5632(m, nC)
	a = m.M
	if aj != 0 {
		goto bX
	}
	d = b
	g = 1
	h = 17
	goto a
bV:
	fJ = 12
	nj = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[140])))
	bo = Fn5631(m, aR, fK)
	a = m.M
	if bo == 0 {
		ab = fJ
		ac = aR
		goto f
	}
	fL = 0
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[109])))
	nm = m.Env.PyDict_SetItem(m, nl, fK, bo)
	a = m.M
	if nm < fL {
		K = bo
		L = fJ
		N = aR
		O = fL
		goto e
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fM {
		goto ai
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fN
	if fN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ai:
	fO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fO {
		goto aj
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fP
	if fP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aj:
	dm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[152])))
	np = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[153])))
	aS = Fn5630(m, no, b+48, 1, np, 2)
	a = m.M
	if aS == 0 {
		d = b
		g = 1
		h = 13
		goto a
	}
	fQ = 13
	nq = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[151])))
	bp = Fn5631(m, aS, fR)
	a = m.M
	if bp == 0 {
		ab = fQ
		ac = aS
		goto f
	}
	fS = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[109])))
	nt = m.Env.PyDict_SetItem(m, ns, fR, bp)
	a = m.M
	if nt < fS {
		K = bp
		L = fQ
		N = aS
		O = fS
		goto e
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fT {
		goto ak
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fU
	if fU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ak:
	fV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fV {
		goto al
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fW
	if fW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
al:
	dn = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[155])))
	nw = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[156])))
	aT = Fn5630(m, nv, b+48, 1, nw, 2)
	a = m.M
	if aT == 0 {
		d = b
		g = 1
		h = 14
		goto a
	}
	fX = 14
	nx = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[154])))
	bq = Fn5631(m, aT, fY)
	a = m.M
	if bq == 0 {
		ab = fX
		ac = aT
		goto f
	}
	fZ = 0
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[109])))
	nA = m.Env.PyDict_SetItem(m, nz, fY, bq)
	a = m.M
	if nA < fZ {
		K = bq
		L = fX
		N = aT
		O = fZ
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f0 {
		goto am
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f1
	if f1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
am:
	f2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < f2 {
		goto q
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = f3
	if f3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto q
bX:
	cG = 17
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[143])))
	aU = Fn5632(m, nE)
	a = m.M
	if aU != 0 {
		goto bY
	}
	f9 = 0
bZ:
	ga = 0
	aJ = cG
	aK = aj
	aL = f9
	aM = ga
	aN = ga
	goto j
b0:
	bt = Fn5633(m, aV, bs)
	a = m.M
	if bt != 0 {
		goto b1
	}
	aJ = cG
	aK = aj
	aL = aV
	aM = bs
	aN = 0
	goto j
bY:
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[148])))
	br = Fn5632(m, nG)
	a = m.M
	if br == 0 {
		f4 = 0
		aJ = cG
		aK = aj
		aL = f4
		aM = f4
		aN = aU
		goto j
	}
	aV = Fn5633(m, aU, br)
	a = m.M
	if aV == 0 {
		aJ = cG
		aK = aj
		aL = 0
		aM = br
		aN = aU
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < f5 {
		goto an
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = f6
	if f6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
an:
	f7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f7 {
		goto ao
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f8
	if f8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ao:
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[138])))
	bs = Fn5632(m, nI)
	a = m.M
	if bs != 0 {
		goto b0
	}
	f9 = aV
	goto bZ
b1:
	gb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gb {
		goto ap
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gc
	if gc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ap:
	gd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gd {
		goto aq
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ge
	if ge != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aq:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	gf = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nJ
	aW = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[158])))
	if aW == do {
		gp = aj
		gq = bt
		goto b2
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gg {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gg + 1
b3:
	bu = m.Env.PyObject_Vectorcall(m, aj, b+52, int32(-2147483647), aW)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gh {
		goto ar
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gi
	if gi != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ar:
	gj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gj {
		goto as
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gk
	if gk != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
as:
	gl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gl {
		goto at
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gm
	if gm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
at:
	if bu != 0 {
		goto b4
	}
	gn = 0
	gp = gn
	gq = gn
b2:
	gJ = 17
	gK = gp
	gL = do
	gM = gq
b5:
	bK = gJ
	bL = gK
	bM = 0
	bN = gL
	bO = gM
	goto m
b6:
	cH = 0
	gN = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[109])))
	nZ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[159])))
	n0 = m.Env.PyDict_SetItem(m, nY, nZ, bx)
	a = m.M
	if cH <= n0 {
		goto b7
	}
	ds = 0
	r = 19
	s = bx
	t = ds
	u = cH
	v = ds
	w = ds
	goto c
b4:
	gr = 0
	gs = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[109])))
	nL = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[157])))
	nM = m.Env.PyDict_SetItem(m, nK, nL, bu)
	a = m.M
	if !(gr <= nM) {
		dp = 0
		r = 17
		s = bu
		t = dp
		u = gr
		v = dp
		w = dp
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gt {
		goto au
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gu
	if gu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
au:
	gv = 18
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[135])))
	bS = Fn5632(m, nO)
	a = m.M
	if bS == 0 {
		d = b
		g = 1
		h = gv
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nQ
	bv = Fn5634(m, bS, b+52, -2147483647)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gw {
		goto av
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gx
	if gx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
av:
	if bv == 0 {
		d = b
		g = 1
		h = gv
		goto a
	}
	gy = 0
	gz = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[109])))
	nS = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[160])))
	nT = m.Env.PyDict_SetItem(m, nR, nS, bv)
	a = m.M
	if !(gy <= nT) {
		dq = 0
		r = 18
		s = bv
		t = dq
		u = gy
		v = dq
		w = dq
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gA {
		goto aw
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gB
	if gB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aw:
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[135])))
	bw = Fn5632(m, nV)
	a = m.M
	if bw == 0 {
		d = b
		g = 1
		h = 19
		goto a
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dr
	nW = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nW
	gC = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nX
	aX = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[161])))
	if aX == dr {
		gI = bw
		goto b8
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gD {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = gD + 1
b9:
	bx = m.Env.PyObject_Vectorcall(m, bw, b+52, int32(-2147483647), aX)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gE {
		goto ax
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gF
	if gF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ax:
	gG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gG {
		goto ay
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gH
	if gH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ay:
	if bx != 0 {
		goto b6
	}
	gI = 0
b8:
	gJ = 19
	gK = gI
	gL = 0
	gM = dr
	goto b5
b7:
	gO = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gO {
		goto az
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gP
	if gP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
az:
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[134])))
	aY = Fn5632(m, n2)
	a = m.M
	if aY == 0 {
		d = b
		g = 1
		h = 22
		goto a
	}
	gQ = 22
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[159])))
	by = Fn5632(m, n4)
	a = m.M
	if by == 0 {
		aG = gQ
		aH = aY
		aI = cH
		goto i
	}
	bz = Fn5635(m, aY, by)
	a = m.M
	if bz == 0 {
		k0 = gQ
		k1 = aY
		k2 = by
		k3 = cH
		goto O
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gR {
		goto aA
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gS
	if gS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aA:
	gT = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gT {
		goto aB
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gU
	if gU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	D = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if D == 0 {
		gV = 0
		a4 = 22
		a5 = gV
		a6 = gV
		a7 = bz
		goto l
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gW {
		goto aC
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gX
	if gX != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aC:
	gY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gY {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gY + 1
ca:
	z = Fn5636(m, D)
	a = m.M
	if z == 0 {
		gZ = 0
		aJ = 22
		aK = D
		aL = gZ
		aM = gZ
		aN = D
		goto j
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g0 {
		goto aD
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g1
	if g1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	bT = 22
	G = Fn5637(m, z)
	a = m.M
	if G == 0 {
		k0 = bT
		k1 = z
		k2 = D
		k3 = 0
		goto O
	}
	g2 = 0
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[162])))
	n5 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[163])))
	A = Fn5638(m, G, z, g4, g4, n5, g2)
	a = m.M
	if A == 0 {
		r = bT
		s = z
		t = D
		u = g2
		v = 0
		w = G
		goto c
	}
	if z == D {
		goto cb
	}
	g5 = 0
	n6 = m.G1
	n7 = m.Env.PyDict_SetItemString(m, A, n6+95045, D)
	a = m.M
	if n7 < g5 {
		r = bT
		s = z
		t = D
		u = g5
		v = A
		w = G
		goto c
	}
cb:
	g6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g6 {
		goto aE
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g7
	if g7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		g8 = 0
		r = 23
		s = z
		t = g8
		u = g8
		v = A
		w = G
		goto c
	}
	g9 = 0
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[164])))
	oa = m.G47
	ob = m.Env.PyDict_SetItem(m, V, n9, oa)
	a = m.M
	if ob < g9 {
		goto P
	}
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		goto P
	}
	ha = 0
	hb = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[164])))
	od = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[165])))
	oe = m.Env.PyDict_SetItem(m, W, oc, od)
	a = m.M
	if !(ha <= oe) {
		i = W
		j = 23
		q = z
		k = V
		l = ha
		n = A
		o = G
		goto b
	}
	hc = 0
	hd = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[166])))
	og = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[167])))
	oh = m.Env.PyDict_SetItem(m, W, of, og)
	a = m.M
	if !(hc <= oh) {
		i = W
		j = 23
		q = z
		k = V
		l = hc
		n = A
		o = G
		goto b
	}
	he = 0
	bU = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[168])))
	oj = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[163])))
	ok = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[109])))
	ol = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[169])))
	ak = Fn5639(m, bU+812208, oi, he, oj, ok, ol)
	a = m.M
	if ak == 0 {
		i = W
		j = 23
		q = z
		k = V
		l = he
		n = A
		o = G
		goto b
	}
	om = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = V
	hf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hf {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hf + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = W
	hg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hg {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = hg + 1
cd:
	hh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hh {
		goto aF
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hi
	if hi != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aF:
	hj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hj {
		goto aG
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hk
	if hk != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aG:
	on = *(*int32)(unsafe.Add(a, uint32(A)+4))
	oo = m.G9
	op = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[170])))
	if on != oo {
		goto ce
	}
	oq = m.Env.PyDict_SetItem(m, A, hl, ak)
	a = m.M
	hm = oq
cf:
	hn = 0
	if hn <= hm {
		goto cg
	}
	r = 23
	s = z
	t = hn
	u = ak
	v = A
	w = G
	goto c
ce:
	or = m.Env.PyObject_SetItem(m, A, hl, ak)
	a = m.M
	hm = or
	goto cf
cg:
	ho = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ho {
		goto aH
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hp
	if hp != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aH:
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[162])))
	aZ = Fn5640(m, G, ot, z, A)
	a = m.M
	if aZ == 0 {
		kV = bT
		kW = z
		kX = A
		kY = G
		goto Q
	}
	ou = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	hq = 0
	hr = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[109])))
	ow = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[162])))
	ox = m.Env.PyDict_SetItem(m, ov, ow, aZ)
	a = m.M
	if ox < hq {
		r = bT
		s = z
		t = hq
		u = aZ
		v = A
		w = G
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hs {
		goto aI
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ht
	if ht != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aI:
	hu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hu {
		goto aJ
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hv
	if hv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	hw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hw {
		goto aK
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hx
	if hx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aK:
	hy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hy {
		goto aL
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hz
	if hz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aL:
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[128])))
	aD = Fn5632(m, oz)
	a = m.M
	if aD == 0 {
		d = b
		g = 1
		h = 26
		goto a
	}
	cI = 0
	dt = 26
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[131])))
	bA = Fn5632(m, oB)
	a = m.M
	if bA == cI {
		aG = dt
		aH = aD
		aI = cI
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	oC = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oC
	bB = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bB == 0 {
		bG = dt
		bH = aD
		bI = cI
		bJ = bA
		goto k
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hA {
		goto aM
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hB
	if hB != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aM:
	bC = Fn5635(m, aD, bB)
	a = m.M
	if bC == 0 {
		hC = 0
		r = dt
		s = aD
		t = hC
		u = cI
		v = bB
		w = hC
		goto c
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hD {
		goto aN
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hE
	if hE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aN:
	hF = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hF {
		goto aO
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hG
	if hG != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	hH = 26
	hI = 0
	E = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if E == 0 {
		a4 = hH
		a5 = hI
		a6 = 0
		a7 = bC
		goto l
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hJ {
		goto aP
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hK
	if hK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aP:
	hL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hL {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hL + 1
ch:
	e = Fn5636(m, E)
	a = m.M
	if e == 0 {
		a4 = hH
		a5 = hI
		a6 = E
		a7 = E
		goto l
	}
	hM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hM {
		goto aQ
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hN
	if hN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aQ:
	hO = 0
	p = Fn5637(m, e)
	a = m.M
	if p == 0 {
		hP = 0
		r = 26
		s = e
		t = hO
		u = hP
		v = E
		w = hP
		goto c
	}
	du = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[171])))
	oD = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[163])))
	oE = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[172])))
	c = Fn5638(m, p, e, hQ, hQ, oD, oE)
	a = m.M
	if c == 0 {
		r = 26
		s = e
		t = hO
		u = 0
		v = E
		w = p
		goto c
	}
	if e == E {
		goto ci
	}
	hR = 0
	oF = m.G1
	oG = m.Env.PyDict_SetItemString(m, c, oF+95045, E)
	a = m.M
	if !(hR <= oG) {
		r = 26
		s = e
		t = hR
		u = c
		v = E
		w = p
		goto c
	}
ci:
	hS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hS {
		goto aR
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hT
	if hT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	oH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oI = m.G9
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[173])))
	hW = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[174])))
	if oH != oI {
		goto cj
	}
	oJ = m.Env.PyDict_SetItem(m, c, hW, hV)
	a = m.M
	hX = oJ
ck:
	dv = 0
	if dv <= hX {
		goto cl
	}
	r = 31
	s = e
	t = 0
	u = c
	v = dv
	w = p
	goto c
cj:
	oK = m.Env.PyObject_SetItem(m, c, hW, hV)
	a = m.M
	hX = oK
	goto ck
cl:
	aE = 33
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		r = aE
		s = e
		t = 0
		u = c
		v = dv
		w = p
		goto c
	}
	hY = 0
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[175])))
	oN = m.G5
	oO = m.Env.PyDict_SetItem(m, J, oM, oN)
	a = m.M
	if oO < hY {
		goto R
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		goto R
	}
	hZ = 0
	h0 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[176])))
	oQ = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[177])))
	oR = m.Env.PyDict_SetItem(m, H, oP, oQ)
	a = m.M
	if !(hZ <= oR) {
		i = H
		j = aE
		q = e
		k = hZ
		l = c
		n = J
		o = p
		goto b
	}
	h1 = 0
	h2 = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[178])))
	oT = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[144])))
	oU = m.Env.PyDict_SetItem(m, H, oS, oT)
	a = m.M
	if !(h1 <= oU) {
		i = H
		j = aE
		q = e
		k = h1
		l = c
		n = J
		o = p
		goto b
	}
	h3 = 0
	h4 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[175])))
	oW = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[179])))
	oX = m.Env.PyDict_SetItem(m, H, oV, oW)
	a = m.M
	if !(h3 <= oX) {
		i = H
		j = aE
		q = e
		k = h3
		l = c
		n = J
		o = p
		goto b
	}
	h5 = 0
	h6 = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[166])))
	oZ = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[180])))
	o0 = m.Env.PyDict_SetItem(m, H, oY, oZ)
	a = m.M
	if !(h5 <= o0) {
		i = H
		j = aE
		q = e
		k = h5
		l = c
		n = J
		o = p
		goto b
	}
	h7 = 0
	bV = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[181])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[163])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[109])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[182])))
	al = Fn5639(m, bV+812224, o1, h7, o2, o3, o4)
	a = m.M
	if al == 0 {
		i = H
		j = aE
		q = e
		k = h7
		l = c
		n = J
		o = p
		goto b
	}
	o5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = J
	h8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h8 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = h8 + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = H
	h9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < h9 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = h9 + 1
cn:
	ia = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ia {
		goto aS
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ib
	if ib != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aS:
	ic = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ic {
		goto aT
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = id
	if id != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aT:
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o7 = m.G9
	o8 = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[183])))
	if o6 != o7 {
		goto co
	}
	o9 = m.Env.PyDict_SetItem(m, c, ie, al)
	a = m.M
	ig = o9
cp:
	ih = 0
	if ih <= ig {
		goto cq
	}
	r = aE
	s = e
	t = al
	u = c
	v = ih
	w = p
	goto c
co:
	pa = m.Env.PyObject_SetItem(m, c, ie, al)
	a = m.M
	ig = pa
	goto cp
cq:
	ii = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ii {
		goto aU
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ij
	if ij != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aU:
	bW = 45
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		bG = bW
		bH = e
		bI = c
		bJ = p
		goto k
	}
	ik = 0
	il = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[184])))
	pc = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[177])))
	pd = m.Env.PyDict_SetItem(m, Y, pb, pc)
	a = m.M
	if pd < ik {
		r = bW
		s = e
		t = Y
		u = c
		v = ik
		w = p
		goto c
	}
	im = 0
	in = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[166])))
	pf = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[131])))
	pg = m.Env.PyDict_SetItem(m, Y, pe, pf)
	a = m.M
	if pg < im {
		r = bW
		s = e
		t = Y
		u = c
		v = im
		w = p
		goto c
	}
	dw = 0
	bX = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[185])))
	pi = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[163])))
	pj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[109])))
	pk = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[186])))
	aq = Fn5639(m, bX+812240, ph, dw, pi, pj, pk)
	a = m.M
	if aq == dw {
		r = bW
		s = e
		t = Y
		u = c
		v = dw
		w = p
		goto c
	}
	pl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = Y
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY + 1
	if bY == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	pm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pn = m.G9
	po = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[187])))
	if pm != pn {
		goto cr
	}
	pp = m.Env.PyDict_SetItem(m, c, io, aq)
	a = m.M
	ip = pp
cs:
	iq = 0
	if iq <= ip {
		goto ct
	}
	i = aq
	j = bW
	q = e
	k = 0
	l = c
	n = iq
	o = p
	goto b
cr:
	pq = m.Env.PyObject_SetItem(m, c, io, aq)
	a = m.M
	ip = pq
	goto cs
ct:
	ir = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ir {
		goto aV
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = is
	if is != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aV:
	cJ = 48
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		bG = cJ
		bH = e
		bI = c
		bJ = p
		goto k
	}
	it = 0
	iu = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[166])))
	ps = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[165])))
	pt = m.Env.PyDict_SetItem(m, ar, pr, ps)
	a = m.M
	if !(it <= pt) {
		i = ar
		j = cJ
		q = e
		k = 0
		l = c
		n = it
		o = p
		goto b
	}
	iv = 0
	bZ = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[188])))
	pv = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[163])))
	pw = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[109])))
	px = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[189])))
	as = Fn5639(m, bZ+812256, pu, iv, pv, pw, px)
	a = m.M
	if as == 0 {
		i = ar
		j = cJ
		q = e
		k = 0
		l = c
		n = iv
		o = p
		goto b
	}
	py = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = ar
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
	if b0 == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	pz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pA = m.G9
	pB = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[190])))
	if pz != pA {
		goto cu
	}
	pC = m.Env.PyDict_SetItem(m, c, iw, as)
	a = m.M
	ix = pC
cv:
	iy = 0
	if ix < iy {
		r = cJ
		s = e
		t = as
		u = c
		v = iy
		w = p
		goto c
	}
	iz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iz {
		goto aW
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iA
	if iA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aW:
	cK = 51
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		bG = cK
		bH = e
		bI = c
		bJ = p
		goto k
	}
	iB = 0
	iC = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[166])))
	pF = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[191])))
	pG = m.Env.PyDict_SetItem(m, at, pE, pF)
	a = m.M
	if pG < iB {
		r = cK
		s = e
		t = at
		u = c
		v = iB
		w = p
		goto c
	}
	dx = 0
	b1 = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[192])))
	pI = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[163])))
	pJ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[109])))
	pK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[193])))
	au = Fn5639(m, b1+812272, pH, dx, pI, pJ, pK)
	a = m.M
	if au == dx {
		r = cK
		s = e
		t = at
		u = c
		v = dx
		w = p
		goto c
	}
	pL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = at
	b2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b2 + 1
	if b2 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	pM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pN = m.G9
	pO = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[194])))
	if pM != pN {
		goto cw
	}
	pP = m.Env.PyDict_SetItem(m, c, iD, au)
	a = m.M
	iE = pP
cx:
	iF = 0
	if iF <= iE {
		goto cy
	}
	i = au
	j = cK
	q = e
	k = 0
	l = c
	n = iF
	o = p
	goto b
cu:
	pD = m.Env.PyObject_SetItem(m, c, iw, as)
	a = m.M
	ix = pD
	goto cv
cw:
	pQ = m.Env.PyObject_SetItem(m, c, iD, au)
	a = m.M
	iE = pQ
	goto cx
cy:
	iG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iG {
		goto aX
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iH
	if iH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aX:
	cL = 54
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		bG = cL
		bH = e
		bI = c
		bJ = p
		goto k
	}
	iI = 0
	iJ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[166])))
	pS = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[137])))
	pT = m.Env.PyDict_SetItem(m, av, pR, pS)
	a = m.M
	if !(iI <= pT) {
		i = av
		j = cL
		q = e
		k = 0
		l = c
		n = iI
		o = p
		goto b
	}
	iK = 0
	b3 = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[195])))
	pV = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[163])))
	pW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[109])))
	pX = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[196])))
	aw = Fn5639(m, b3+812288, pU, iK, pV, pW, pX)
	a = m.M
	if aw == 0 {
		i = av
		j = cL
		q = e
		k = 0
		l = c
		n = iK
		o = p
		goto b
	}
	pY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = av
	b4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b4 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b4 + 1
	if b4 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
w:
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p0 = m.G9
	p1 = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[197])))
	if pZ != p0 {
		goto cz
	}
	p2 = m.Env.PyDict_SetItem(m, c, iL, aw)
	a = m.M
	iM = p2
cA:
	iN = 0
	if iM < iN {
		r = cL
		s = e
		t = aw
		u = c
		v = iN
		w = p
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iO {
		goto aY
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iP
	if iP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aY:
	cM = 65
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		bG = cM
		bH = e
		bI = c
		bJ = p
		goto k
	}
	iQ = 0
	iR = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[166])))
	p5 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[198])))
	p6 = m.Env.PyDict_SetItem(m, ax, p4, p5)
	a = m.M
	if p6 < iQ {
		r = cM
		s = e
		t = ax
		u = c
		v = iQ
		w = p
		goto c
	}
	dy = 0
	b5 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[199])))
	p8 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[163])))
	p9 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[109])))
	qa = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[200])))
	ay = Fn5639(m, b5+812304, p7, dy, p8, p9, qa)
	a = m.M
	if ay == dy {
		r = cM
		s = e
		t = ax
		u = c
		v = dy
		w = p
		goto c
	}
	qb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = ax
	b6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b6 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b6 + 1
	if b6 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
x:
	qc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qd = m.G9
	qe = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[201])))
	if qc != qd {
		goto cB
	}
	qf = m.Env.PyDict_SetItem(m, c, iS, ay)
	a = m.M
	iT = qf
cC:
	iU = 0
	if iU <= iT {
		goto cD
	}
	i = ay
	j = cM
	q = e
	k = 0
	l = c
	n = iU
	o = p
	goto b
cz:
	p3 = m.Env.PyObject_SetItem(m, c, iL, aw)
	a = m.M
	iM = p3
	goto cA
cB:
	qg = m.Env.PyObject_SetItem(m, c, iS, ay)
	a = m.M
	iT = qg
	goto cC
cD:
	iV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iV {
		goto aZ
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iW
	if iW != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aZ:
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[171])))
	a0 = Fn5640(m, p, qi, e, c)
	a = m.M
	if a0 == 0 {
		iX = 0
		r = 26
		s = e
		t = iX
		u = c
		v = iX
		w = p
		goto c
	}
	qj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	iY = 0
	iZ = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[109])))
	ql = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[171])))
	qm = m.Env.PyDict_SetItem(m, qk, ql, a0)
	a = m.M
	if !(iY <= qm) {
		i = a0
		j = 26
		q = e
		k = 0
		l = c
		n = iY
		o = p
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i0 {
		goto a0
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = i1
	if i1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a0:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i2 {
		goto a1
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i3
	if i3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a1:
	i4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i4 {
		goto a2
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i5
	if i5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	i6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i6 {
		goto a3
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i7
	if i7 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a3:
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[132])))
	a1 = Fn5632(m, qo)
	a = m.M
	if a1 == 0 {
		d = b
		g = 1
		h = 76
		goto a
	}
	dz = 0
	i8 = 76
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[157])))
	bD = Fn5632(m, qq)
	a = m.M
	if bD == dz {
		dL = i8
		dM = a1
		dN = dz
		goto s
	}
	bE = Fn5635(m, a1, bD)
	a = m.M
	if bE == 0 {
		kV = i8
		kW = a1
		kX = dz
		kY = bD
		goto Q
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < i9 {
		goto a4
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ja
	if ja != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a4:
	jb = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jb {
		goto a5
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jc
	if jc != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	F = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if F == 0 {
		ad = b
		ae = C
		af = 76
		ag = bE
		goto g
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jd {
		goto a6
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = je
	if je != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a6:
	jf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jf {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = jf + 1
cE:
	x = Fn5636(m, F)
	a = m.M
	if x == 0 {
		a4 = 76
		a5 = F
		a6 = 0
		a7 = F
		goto l
	}
	jg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jg {
		goto a7
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jh
	if jh != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a7:
	ji = 0
	y = Fn5637(m, x)
	a = m.M
	if y == 0 {
		jj = 0
		r = 76
		s = x
		t = jj
		u = jj
		v = ji
		w = F
		goto c
	}
	dA = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[202])))
	qr = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[163])))
	qs = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[203])))
	f = Fn5638(m, y, x, jk, jk, qr, qs)
	a = m.M
	if f == 0 {
		r = 76
		s = x
		t = 0
		u = y
		v = ji
		w = F
		goto c
	}
	if x == F {
		goto cF
	}
	jl = 0
	qt = m.G1
	qu = m.Env.PyDict_SetItemString(m, f, qt+95045, F)
	a = m.M
	if qu < jl {
		kS = jl
		kT = F
		goto S
	}
cF:
	jm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jm {
		goto a8
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jn
	if jn != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a8:
	qv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qw = m.G9
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[204])))
	jq = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[174])))
	if qv != qw {
		goto cG
	}
	qx = m.Env.PyDict_SetItem(m, f, jq, jp)
	a = m.M
	jr = qx
cH:
	dB = 0
	if dB <= jr {
		goto cI
	}
	ci = f
	cj = 81
	ck = x
	cl = y
	cm = dB
	goto n
cG:
	qy = m.Env.PyObject_SetItem(m, f, jq, jp)
	a = m.M
	jr = qy
	goto cH
cI:
	am = 83
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		ci = f
		cj = am
		ck = x
		cl = y
		cm = dB
		goto n
	}
	dC = 0
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[175])))
	qB = m.G5
	qC = m.Env.PyDict_SetItem(m, I, qA, qB)
	a = m.M
	if !(dC <= qC) {
		i = f
		j = am
		q = x
		k = 0
		l = y
		n = dC
		o = I
		goto b
	}
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		i = f
		j = am
		q = x
		k = 0
		l = y
		n = dC
		o = I
		goto b
	}
	js = 0
	jt = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[176])))
	qE = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[177])))
	qF = m.Env.PyDict_SetItem(m, B, qD, qE)
	a = m.M
	if qF < js {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = js
		o = I
		goto b
	}
	ju = 0
	jv = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[178])))
	qH = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[144])))
	qI = m.Env.PyDict_SetItem(m, B, qG, qH)
	a = m.M
	if qI < ju {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = ju
		o = I
		goto b
	}
	jw = 0
	jx = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[205])))
	qK = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[206])))
	qL = m.Env.PyDict_SetItem(m, B, qJ, qK)
	a = m.M
	if qL < jw {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = jw
		o = I
		goto b
	}
	jy = 0
	jz = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[175])))
	qN = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[207])))
	qO = m.Env.PyDict_SetItem(m, B, qM, qN)
	a = m.M
	if qO < jy {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = jy
		o = I
		goto b
	}
	jA = 0
	jB = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[166])))
	qQ = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[180])))
	qR = m.Env.PyDict_SetItem(m, B, qP, qQ)
	a = m.M
	if qR < jA {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = jA
		o = I
		goto b
	}
	dD = 0
	b7 = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[208])))
	qT = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[163])))
	qU = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[109])))
	qV = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[209])))
	an = Fn5639(m, b7+812320, qS, dD, qT, qU, qV)
	a = m.M
	if an == dD {
		i = f
		j = am
		q = x
		k = B
		l = y
		n = dD
		o = I
		goto b
	}
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = I
	jC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jC {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = jC + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = B
	jD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jD {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = jD + 1
cK:
	jE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jE {
		goto a9
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jF
	if jF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a9:
	jG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jG {
		goto ba
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jH
	if jH != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ba:
	qX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qY = m.G9
	qZ = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[183])))
	if qX != qY {
		goto cL
	}
	q0 = m.Env.PyDict_SetItem(m, f, jI, an)
	a = m.M
	jJ = q0
cM:
	jK = 0
	if jK <= jJ {
		goto cN
	}
	i = f
	j = am
	q = x
	k = 0
	l = y
	n = an
	o = jK
	goto b
cL:
	q1 = m.Env.PyObject_SetItem(m, f, jI, an)
	a = m.M
	jJ = q1
	goto cM
cN:
	jL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jL {
		goto bb
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jM
	if jM != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bb:
	b8 = 96
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		K = f
		L = b8
		N = x
		O = y
		goto e
	}
	jN = 0
	jO = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[210])))
	q3 = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[177])))
	q4 = m.Env.PyDict_SetItem(m, Z, q2, q3)
	a = m.M
	if !(jN <= q4) {
		i = f
		j = b8
		q = x
		k = 0
		l = y
		n = Z
		o = jN
		goto b
	}
	jP = 0
	jQ = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[166])))
	q6 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[180])))
	q7 = m.Env.PyDict_SetItem(m, Z, q5, q6)
	a = m.M
	if !(jP <= q7) {
		i = f
		j = b8
		q = x
		k = 0
		l = y
		n = Z
		o = jP
		goto b
	}
	jR = 0
	b9 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[211])))
	q9 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[163])))
	ra = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[109])))
	rb = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[212])))
	az = Fn5639(m, b9+812336, q8, jR, q9, ra, rb)
	a = m.M
	if az == 0 {
		i = f
		j = b8
		q = x
		k = 0
		l = y
		n = Z
		o = jR
		goto b
	}
	rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = Z
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ca + 1
	if ca == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ca
	if ca != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	rd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	re = m.G9
	rf = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[213])))
	if rd != re {
		goto cO
	}
	rg = m.Env.PyDict_SetItem(m, f, jS, az)
	a = m.M
	jT = rg
cP:
	jU = 0
	if jU <= jT {
		goto cQ
	}
	i = f
	j = b8
	q = x
	k = az
	l = y
	n = jU
	o = 0
	goto b
cO:
	rh = m.Env.PyObject_SetItem(m, f, jS, az)
	a = m.M
	jT = rh
	goto cP
cQ:
	jV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jV {
		goto bc
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jW
	if jW != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bc:
	a2 = 111
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		K = f
		L = a2
		N = x
		O = y
		goto e
	}
	dE = 0
	jX = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[164])))
	rj = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[115])))
	rk = m.Env.PyDict_SetItem(m, S, ri, rj)
	a = m.M
	if !(dE <= rk) {
		i = f
		j = a2
		q = x
		k = S
		l = y
		n = dE
		o = 0
		goto b
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		i = f
		j = a2
		q = x
		k = S
		l = y
		n = dE
		o = 0
		goto b
	}
	jY = 0
	jZ = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[164])))
	rm = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[165])))
	rn = m.Env.PyDict_SetItem(m, X, rl, rm)
	a = m.M
	if !(jY <= rn) {
		i = f
		j = a2
		q = x
		k = S
		l = y
		n = X
		o = jY
		goto b
	}
	j0 = 0
	j1 = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[166])))
	rp = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[214])))
	rq = m.Env.PyDict_SetItem(m, X, ro, rp)
	a = m.M
	if !(j0 <= rq) {
		i = f
		j = a2
		q = x
		k = S
		l = y
		n = X
		o = j0
		goto b
	}
	j2 = 0
	cb = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[215])))
	rs = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[163])))
	rt = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[109])))
	ru = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[216])))
	ao = Fn5639(m, cb+812352, rr, j2, rs, rt, ru)
	a = m.M
	if ao == 0 {
		i = f
		j = a2
		q = x
		k = S
		l = y
		n = X
		o = j2
		goto b
	}
	rv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+68)) = S
	j3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < j3 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = j3 + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = X
	j4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < j4 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = j4 + 1
cS:
	j5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < j5 {
		goto bd
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = j6
	if j6 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	j7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < j7 {
		goto be
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = j8
	if j8 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
be:
	rw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rx = m.G9
	ry = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[201])))
	if rw != rx {
		goto cT
	}
	rz = m.Env.PyDict_SetItem(m, f, j9, ao)
	a = m.M
	ka = rz
cU:
	kb = 0
	if kb <= ka {
		goto cV
	}
	i = f
	j = a2
	q = x
	k = 0
	l = y
	n = kb
	o = ao
	goto b
cT:
	rA = m.Env.PyObject_SetItem(m, f, j9, ao)
	a = m.M
	ka = rA
	goto cU
cV:
	kc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kc {
		goto bf
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kd
	if kd != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bf:
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[202])))
	a3 = Fn5640(m, y, rC, x, f)
	a = m.M
	if a3 == 0 {
		ci = f
		cj = 76
		ck = x
		cl = y
		cm = 0
		goto n
	}
	rD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	ke = 0
	kf = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[109])))
	rF = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[202])))
	rG = m.Env.PyDict_SetItem(m, rE, rF, a3)
	a = m.M
	if rG < ke {
		kS = ke
		kT = a3
		goto S
	}
	kg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kg {
		goto bg
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kh
	if kh != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bg:
	ki = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ki {
		goto bh
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kj
	if kj != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bh:
	kk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kk {
		goto bi
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kl
	if kl != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bi:
	km = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < km {
		goto bj
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kn
	if kn != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bj:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		d = b
		g = 1
		h = 121
		goto a
	}
	ko = 0
	dF = 121
	kp = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[217])))
	rI = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[154])))
	rJ = m.Env.PyDict_SetItem(m, aa, rH, rI)
	a = m.M
	if rJ < ko {
		aG = dF
		aH = aa
		aI = ko
		goto i
	}
	kq = 0
	kr = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[166])))
	rL = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[180])))
	rM = m.Env.PyDict_SetItem(m, aa, rK, rL)
	a = m.M
	if rM < kq {
		aG = dF
		aH = aa
		aI = kq
		goto i
	}
	dG = 0
	cc = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[218])))
	rO = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[163])))
	rP = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[109])))
	rQ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[219])))
	aF = Fn5639(m, cc+812368, rN, dG, rO, rP, rQ)
	a = m.M
	if aF == dG {
		dL = dF
		dM = aa
		dN = dG
		goto s
	}
	rR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = aa
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd + 1
	if cd == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	ks = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[109])))
	rT = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[218])))
	rU = m.Env.PyDict_SetItem(m, rS, rT, aF)
	a = m.M
	if !(0 <= rU) {
		ad = b
		ae = C
		af = 121
		ag = aF
		goto g
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kt {
		goto bk
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ku
	if ku != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bk:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		d = b
		g = 1
		h = 160
		goto a
	}
	cN = 160
	kv = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[220])))
	rW = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[221])))
	rX = m.Env.PyDict_SetItem(m, T, rV, rW)
	a = m.M
	if rX < 0 {
		ad = b
		ae = C
		af = cN
		ag = T
		goto g
	}
	kw = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[222])))
	rZ = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[223])))
	r0 = m.Env.PyDict_SetItem(m, T, rY, rZ)
	a = m.M
	if r0 < 0 {
		ad = b
		ae = C
		af = cN
		ag = T
		goto g
	}
	kx = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[166])))
	r2 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[180])))
	r3 = m.Env.PyDict_SetItem(m, T, r1, r2)
	a = m.M
	if r3 < 0 {
		ad = b
		ae = C
		af = cN
		ag = T
		goto g
	}
	ce = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[224])))
	ky = 0
	r5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[163])))
	r6 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[109])))
	r7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[225])))
	aA = Fn5639(m, ce+812384, r4, ky, r5, r6, r7)
	a = m.M
	if aA == ky {
		ad = b
		ae = C
		af = cN
		ag = T
		goto g
	}
	r8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	r9 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = dH
	kz = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < kz {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = kz + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = T
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cf + 1
	if cf == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	kA = 0
	kB = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[109])))
	sb = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[224])))
	sc = m.Env.PyDict_SetItem(m, sa, sb, aA)
	a = m.M
	if !(kA <= sc) {
		dI = 0
		r = 160
		s = aA
		t = dI
		u = kA
		v = dI
		w = dI
		goto c
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kC {
		goto bl
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kD
	if kD != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bl:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		d = b
		g = 1
		h = 201
		goto a
	}
	kE = 0
	cO = 201
	kF = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[220])))
	se = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[227])))
	sf = m.Env.PyDict_SetItem(m, U, sd, se)
	a = m.M
	if sf < kE {
		aG = cO
		aH = U
		aI = kE
		goto i
	}
	kG = 0
	kH = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[222])))
	sh = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[223])))
	si = m.Env.PyDict_SetItem(m, U, sg, sh)
	a = m.M
	if si < kG {
		aG = cO
		aH = U
		aI = kG
		goto i
	}
	kI = 0
	kJ = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[166])))
	sk = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[180])))
	sl = m.Env.PyDict_SetItem(m, U, sj, sk)
	a = m.M
	if sl < kI {
		aG = cO
		aH = U
		aI = kI
		goto i
	}
	dJ = 0
	cg = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[228])))
	sn = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[163])))
	so = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[109])))
	sp = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[229])))
	aB = Fn5639(m, cg+812400, sm, dJ, sn, so, sp)
	a = m.M
	if aB == dJ {
		dL = cO
		dM = U
		dN = dJ
		goto s
	}
	sq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	sr = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = dK
	kK = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < kK {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = kK + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = U
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ch + 1
	if ch == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	kL = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[109])))
	st = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[228])))
	su = m.Env.PyDict_SetItem(m, ss, st, aB)
	a = m.M
	if !(0 <= su) {
		ad = b
		ae = C
		af = 201
		ag = aB
		goto g
	}
	kM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kM {
		goto bm
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kN
	if kN != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bm:
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		goto d
	}
	kO = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[109])))
	sw = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[230])))
	sx = m.Env.PyDict_SetItem(m, sv, sw, bF)
	a = m.M
	if !(0 <= sx) {
		ad = b
		ae = C
		af = 1
		ag = bF
		goto g
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < kP {
		aC = b
		goto h
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = kQ
	if kQ != 0 {
		aC = b
		goto h
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	aC = b
	goto h
br:
	sF = m.Env.PyErr_Occurred(m)
	a = m.M
	if sF != 0 {
		aC = d
		goto h
	}
	sG = m.G1
	sH = m.G3
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	m.Env.PyErr_SetString(m, sI, sG+40797)
	a = m.M
	aC = d
	goto h
bt:
	lq = 0
	goto bu
}
func Fn6410(m *base.Module) int32 {
	a := m.M
	var o, b, c, p, q, r, f, g, s, h, i, t, j, d, u, v int32
	var k, e, w, x, l, n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	c = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	f = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	h = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[235]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	j = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[236]))) = j
	if j == 0 {
		goto a
	}
	d = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	k = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237]))) = k
	if k == 0 {
		goto a
	}
	e = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	l = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240]))) = l
	if l != 0 {
		n = 0
		goto b
	}
a:
	n = -1
b:
	m.G0 = b + 16
	return n
}
func Fn7688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32, l23 int32, l24 int32, l25 int32, l26 int32, l27 int32, l28 int32, l29 int32, l30 int32, l31 int32, l32 int32, l33 int32, l34 int32, l35 int32, l36 int32, l37 int32, l38 int32) int32 {
	a := m.M
	var fj, mR, c, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, b, df, mS, fG, mT, fH, mU int32
	var mV, fI, fJ, dg, bp, fK, mW, dh, mX, bq, fL, fM, fN, mY, mZ, m0 int32
	var di, m1, br, dj, fO, m2, fP, m3, fQ, m4, fR, m5, m6, fS, m7, m8 int32
	var m9, e, na, fT, nb, fU, nc, fV, fW, fX, fY, fZ, f0, nd, f1, cE int32
	var f2, ne, dk, nf, bs, f3, f4, f5, ng, nh, ni, dl, nj, aR, dm, f6 int32
	var cF, nk, nl, f7, nm, dn, nn, bt, f8, f9, no, np, nq, ga, do, gb int32
	var gc, gd, nr, ns, nt, d, nu, ge, nv, gf, nw, nx, gg, dp, gh, ny int32
	var dq, nz, bu, gi, gj, gk, nA, nB, nC, dr, nD, bv, ds, gl, nE, gm int32
	var nF, gn, nG, gp, nH, nI, gq, nJ, nK, nL, f, nM, gr, nN, gs, nO int32
	var nP, gt, cG, gu, nQ, dt, nR, bw, gv, gw, gx, nS, nT, nU, du, nV int32
	var aS, dv, gy, cH, nW, dw, nX, nY, gz, nZ, n0, bx, dx, gA, gB, cI int32
	var gC, gD, n1, dy, n2, by, gE, gF, gG, n3, n4, n5, dz, n6, bz, dA int32
	var gH, n7, gI, n8, gJ, n9, gK, oa, ob, gL, oc, od, oe, h, of, gM int32
	var og, gN, oh, oi, gO, dB, gP, oj, dC, ok, bA, gQ, gR, gS, ol, om int32
	var on, dD, oo, bB, dE, gT, op, gU, oq, gV, or, gW, os, ot, gX, ou int32
	var ov, ow, g, gY, ox, dF, oy, bC, gZ, g0, g1, oz, oA, oB, dG, oC int32
	var bD, dH, g2, oD, g3, oE, g4, oF, g5, oG, oH, g6, oI, oJ, oK, j int32
	var oL, g7, oM, g8, oN, oO, g9, dI, ha, oP, dJ, oQ, bE, hb, hc, hd int32
	var oR, oS, oT, dK, oU, bF, dL, he, oV, hf, oW, hg, oX, hh, oY, oZ int32
	var hi, o0, o1, o2, i, o3, hj, o4, hk, o5, o6, hl, dM, o7, hm, hn int32
	var o8, ho, hp, o9, pa, pb, bG, hq, pc, pd, pe, pf, hr, hs, ht, hu int32
	var hv, hw, hx, ae, pg, ph, pi, pj, hy, hz, hA, dN, af, k, pk, hB int32
	var pl, hC, pm, pn, hD, hE, hF, hG, hH, po, dO, pp, bH, hI, hJ, hK int32
	var pq, pr, ps, dP, pt, dQ, bI, hL, pu, hM, pv, hN, pw, hO, px, py int32
	var hP, pz, pA, pB, l, pC, hQ, pD, hR, pE, pF, hS, dR, pG, pH, bJ int32
	var hT, hU, pI, hV, pJ, hW, pK, hX, pL, pM, hY, pN, pO, pP, o, pQ int32
	var hZ, pR, h0, pS, pT, h1, dS, pU, pV, bK, h2, h3, pW, h4, pX, h5 int32
	var pY, h6, pZ, p0, h7, p1, p2, p3, p, p4, h8, p5, h9, p6, p7, ia int32
	var dT, p8, p9, bL, ib, ic, qa, id, qb, ie, qc, ig, qd, qe, ih, qf int32
	var qg, qh, R, qi, ii, qj, ij, qk, ql, ik, dU, qm, qn, bM, il, im int32
	var qo, in, qp, io, qq, ip, qr, qs, iq, qt, qu, qv, T, qw, ir, qx int32
	var is, qy, qz, it, dV, qA, qB, bN, iu, iv, qC, iw, qD, ix, qE, iy int32
	var qF, qG, iz, qH, qI, qJ, U, qK, iA, qL, iB, qM, qN, iC, dW, qO int32
	var qP, bO, iD, iE, qQ, iF, qR, iG, qS, iH, qT, qU, iI, qV, qW, qX int32
	var W, qY, iJ, qZ, iK, q0, q1, iL, cJ, q2, q3, bP, iM, iN, q4, iO int32
	var q5, iP, iQ, iR, iS, q6, V, q7, iT, q8, iU, q9, ra, iV, dX, rb int32
	var rc, bQ, iW, iX, rd, iY, re, iZ, rf, i0, rg, rh, i1, ri, rj, rk int32
	var X, rl, i2, rm, i3, rn, ro, i4, dY, rp, rq, bR, i5, i6, rr, i7 int32
	var rs, i8, rt, i9, ru, rv, ja, rw, rx, ry, Y, rz, jb, rA, jc, rB int32
	var rC, jd, dZ, rD, rE, bS, je, jf, rF, jg, rG, jh, rH, ji, rI, rJ int32
	var jj, rK, rL, rM, Z, rN, jk, rO, jl, rP, rQ, jm, d0, rR, rS, bT int32
	var jn, jo, rT, jp, rU, jq, rV, jr, rW, rX, js, rY, rZ, r0, aa, r1 int32
	var jt, r2, ju, r3, r4, jv, d1, r5, r6, bU, jw, jx, r7, jy, r8, jz int32
	var r9, jA, sa, sb, jB, sc, sd, se, ab, sf, jC, sg, jD, sh, si, jE int32
	var d2, sj, sk, bV, jF, jG, sl, jH, sm, jI, sn, jJ, so, sp, jK, sq int32
	var sr, ss, ac, st, jL, su, jM, sv, sw, jN, d3, sx, sy, bW, jO, jP int32
	var sz, jQ, sA, jR, sB, jS, sC, sD, jT, sE, sF, sG, ad, sH, jU, sI int32
	var jV, sJ, sK, jW, S, sL, sM, bX, jX, jY, sN, sO, sP, sQ, sR, bY int32
	var jZ, j0, sS, sT, sU, sV, sW, bZ, j1, j2, sX, sY, sZ, s0, s1, b0 int32
	var j3, j4, s2, s3, s4, s5, s6, b1, j5, j6, s7, s8, s9, ta, tb, b2 int32
	var j7, j8, tc, td, te, tf, tg, b3, j9, ka, th, ti, tj, tk, tl, b4 int32
	var kb, kc, tm, tn, to, tp, tq, b5, kd, ke, tr, ts, tt, tu, tv, b6 int32
	var kf, kg, tw, tx, ty, tz, tA, b7, kh, ki, tB, tC, tD, tE, tF, b8 int32
	var kj, kk, tG, tH, tI, tJ, tK, b9, kl, km, tL, tM, tN, tO, tP, ca int32
	var kn, ko, tQ, tR, tS, tT, tU, cb, kp, kq, tV, tW, tX, tY, kr, tZ int32
	var t0, ks, kt, ku, ah, t1, kv, t2, kw, t3, t4, kx, ky, kz, t5, ag int32
	var d4, t6, kA, d5, cc, cd, kB, t7, cK, kC, ce, t8, t9, aT, kD, kE int32
	var ua, kF, kG, cL, kH, kI, kJ, kK, ai, ub, kL, uc, kM, ud, ue, kN int32
	var kO, kP, uf, kQ, ug, kR, uh, ui, uj, uk, kS, ul, um, aj, un, kT int32
	var uo, kU, up, uq, kV, kW, kX, ur, us, ak, ut, kY, uu, kZ, uv, uw int32
	var k0, k1, k2, ux, k3, uy, k4, uz, uA, uB, uC, k5, k6, k7, k8, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int32
	var en, eo, ep, eq, er, aU, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, k9, la, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, lb, lc, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, al, am, an, ld, le, lf, lg, e3, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, fe, cf, cg, ch, ff, fg, lh, li, lj int32
	var lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz int32
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, q, r, s, n, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, dd, lO, lP, de, lQ, lR, lS, fh, ci, cj int32
	var fi, bm, bn, bo, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, lT, lU, lV, lW, lX, lY, lZ, ma int32
	var mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq int32
	var mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG int32
	var mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	fj = 0
	mR = m.G0
	c = mR - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fk {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fk + 1
b3:
	fl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fl {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fl + 1
b4:
	fm = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < fm {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = fm + 1
b5:
	fn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < fn {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = fn + 1
b6:
	fo = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fo {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = fo + 1
b7:
	fp = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < fp {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = fp + 1
b8:
	fq = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < fq {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = fq + 1
b9:
	fr = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < fr {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = fr + 1
ca:
	fs = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < fs {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = fs + 1
cb:
	ft = *(*int32)(unsafe.Add(a, uint32(l10)))
	if 1073741823 < ft {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(l10))) = ft + 1
cc:
	fu = *(*int32)(unsafe.Add(a, uint32(l11)))
	if 1073741823 < fu {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(l11))) = fu + 1
cd:
	fv = *(*int32)(unsafe.Add(a, uint32(l12)))
	if 1073741823 < fv {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(l12))) = fv + 1
ce:
	fw = *(*int32)(unsafe.Add(a, uint32(l13)))
	if 1073741823 < fw {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(l13))) = fw + 1
cf:
	fx = *(*int32)(unsafe.Add(a, uint32(l14)))
	if 1073741823 < fx {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l14))) = fx + 1
cg:
	fy = *(*int32)(unsafe.Add(a, uint32(l15)))
	if 1073741823 < fy {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l15))) = fy + 1
ch:
	fz = *(*int32)(unsafe.Add(a, uint32(l16)))
	if 1073741823 < fz {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l16))) = fz + 1
ci:
	fA = *(*int32)(unsafe.Add(a, uint32(l17)))
	if 1073741823 < fA {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l17))) = fA + 1
cj:
	fB = *(*int32)(unsafe.Add(a, uint32(l18)))
	if 1073741823 < fB {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l18))) = fB + 1
ck:
	fC = *(*int32)(unsafe.Add(a, uint32(l19)))
	if 1073741823 < fC {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l19))) = fC + 1
cl:
	fD = *(*int32)(unsafe.Add(a, uint32(l20)))
	if 1073741823 < fD {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(l20))) = fD + 1
cm:
	fE = *(*int32)(unsafe.Add(a, uint32(l21)))
	if 1073741823 < fE {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(l21))) = fE + 1
cn:
	fF = *(*int32)(unsafe.Add(a, uint32(l22)))
	if 1073741823 < fF {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l22))) = fF + 1
co:
	b = m.Env.PyDict_New(m)
	a = m.M
	if b != 0 {
		goto cp
	}
	df = 0
	fX = 272
	fY = df
	fZ = df
	f0 = df
cq:
	q = l2
	r = l15
	s = fX
	n = c
	t = fY
	u = fZ
	v = f0
	w = l1
	x = l3
	y = l4
	z = l5
	A = l6
	B = l7
	C = l8
	D = l9
	E = l10
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
a:
	dd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if dd == 0 {
		goto o
	}
	lO = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < lO {
		goto o
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = lP
	if lP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
o:
	de = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if de == 0 {
		goto p
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < lQ {
		goto p
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lR
	if lR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
p:
	lS = m.G1
	Fn7562(m, lS+90147, s, lS+2283)
	a = m.M
	fh = 0
	ci = q
	cj = r
	fi = n
	bm = t
	bn = u
	bo = v
	ck = w
	cl = x
	cm = y
	cn = z
	co = A
	cp = B
	cq = C
	cr = D
	cs = E
	ct = F
	cu = G
	cv = H
	cw = I
	cx = J
	cy = K
	cz = L
	cA = N
	cB = O
	cC = P
	cD = Q
ai:
	if bm == 0 {
		goto q
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lT {
		goto q
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lU
	if lU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
q:
	if bo == 0 {
		goto r
	}
	lV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lV {
		goto r
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lW
	if lW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
r:
	if bn == 0 {
		goto s
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < lX {
		goto s
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = lY
	if lY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
s:
	lZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lZ {
		goto aj
	}
	ma = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ma
	if ma != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aj:
	mb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < mb {
		goto ak
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = mc
	if mc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ak:
	md = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < md {
		goto al
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = me
	if me != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
al:
	mf = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mf {
		goto am
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mg
	if mg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
am:
	mh = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < mh {
		goto an
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = mi
	if mi != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
an:
	mj = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < mj {
		goto ao
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = mk
	if mk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ao:
	ml = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ml {
		goto ap
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = mm
	if mm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ap:
	mn = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < mn {
		goto aq
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = mo
	if mo != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aq:
	mp = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mp {
		goto ar
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mq
	if mq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
ar:
	mr = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < mr {
		goto as
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ms
	if ms != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
as:
	mt = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < mt {
		goto at
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = mu
	if mu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
at:
	mv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < mv {
		goto au
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = mw
	if mw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
au:
	mx = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < mx {
		goto av
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = my
	if my != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
av:
	mz = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < mz {
		goto aw
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = mA
	if mA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aw:
	mB = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < mB {
		goto ax
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = mC
	if mC != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
ax:
	mD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < mD {
		goto ay
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = mE
	if mE != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ay:
	mF = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < mF {
		goto az
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = mG
	if mG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
az:
	mH = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mH {
		goto aA
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mI
	if mI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aA:
	mJ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mJ {
		goto aB
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mK
	if mK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aB:
	mL = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < mL {
		goto aC
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = mM
	if mM != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aC:
	mN = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mN {
		goto aD
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = mO
	if mO != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aD:
	mP = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mP {
		goto aE
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = mQ
	if mQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aE:
	m.G0 = fi + 16
	return fh
b:
	q = aO
	r = l15
	s = aP
	n = c
	t = b
	u = aQ
	v = 0
	w = e
	x = l3
	y = l4
	z = l5
	A = l6
	B = l7
	C = l8
	D = l9
	E = l10
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
aF:
	aO = l2
	aP = 280
	aQ = cE
	goto b
aG:
	aO = l2
	aP = 281
	aQ = cE
	goto b
c:
	q = ao
	r = aA
	s = aI
	n = c
	t = aJ
	u = aK
	v = aL
	w = aM
	x = aN
	y = ap
	z = aq
	A = ar
	B = as
	C = at
	D = au
	E = av
	F = aw
	G = ax
	H = ay
	I = az
	J = aB
	K = aC
	L = aD
	N = aE
	O = aF
	P = aG
	Q = aH
	goto a
aH:
	ao = d
	ap = l4
	aq = l5
	ar = l6
	as = l7
	at = l8
	au = l9
	av = l10
	aw = l11
	ax = l12
	ay = l13
	az = l14
	aA = l15
	aB = l16
	aC = l17
	aD = l18
	aE = l19
	aF = l20
	aG = l21
	aH = l22
	aI = 292
	aJ = b
	aK = cG
	aL = 0
	aM = e
	aN = f
	goto c
aI:
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
	ao = lo
	ap = lp
	aq = lq
	ar = lr
	as = ls
	at = lt
	au = lu
	av = lv
	aw = lw
	ax = lx
	ay = ly
	az = lz
	aA = lA
	aB = lB
	aC = lC
	aD = lD
	aE = lE
	aF = lF
	aG = lG
	aH = lH
	aI = lI
	aJ = lK
	aK = lL
	aL = ln
	aM = lM
	aN = lN
	goto c
aJ:
	q = d
	r = l15
	s = lk
	n = c
	t = b
	u = ll
	v = lm
	w = e
	x = f
	y = h
	z = l5
	A = l6
	B = l7
	C = l8
	D = l9
	E = l10
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
aK:
	lk = lj
	ll = dB
	lm = 0
	goto aJ
aL:
	q = d
	r = l15
	s = lh
	n = c
	t = b
	u = li
	v = 0
	w = e
	x = f
	y = h
	z = g
	A = l6
	B = l7
	C = l8
	D = l9
	E = l10
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
t:
	q = d
	r = l15
	s = ff
	n = c
	t = b
	u = fg
	v = 0
	w = e
	x = f
	y = h
	z = g
	A = j
	B = l7
	C = l8
	D = l9
	E = l10
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
e:
	q = d
	r = l15
	s = cf
	n = c
	t = b
	u = cg
	v = ch
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l8
	D = l9
	E = l10
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
u:
	q = d
	r = l15
	s = fd
	n = c
	t = b
	u = fe
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = l9
	E = l10
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
v:
	q = d
	r = l15
	s = fb
	n = c
	t = b
	u = fc
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = l10
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
w:
	q = d
	r = l15
	s = e9
	n = c
	t = b
	u = fa
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = l11
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
x:
	q = d
	r = l15
	s = e7
	n = c
	t = b
	u = e8
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = l12
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
y:
	q = d
	r = l15
	s = e5
	n = c
	t = b
	u = e6
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = l13
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
z:
	q = d
	r = l15
	s = e3
	n = c
	t = b
	u = e4
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = l14
	J = l16
	K = l17
	L = l18
	N = l19
	O = l20
	P = l21
	Q = l22
	goto a
aM:
	q = d
	r = ld
	s = le
	n = c
	t = b
	u = lf
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = l16
	K = l17
	L = l18
	N = lg
	O = l20
	P = l21
	Q = l22
	goto a
d:
	ld = al
	le = am
	lf = an
	lg = l19
	goto aM
A:
	ld = V
	le = e1
	lf = e2
	lg = X
	goto aM
B:
	q = d
	r = V
	s = eZ
	n = c
	t = b
	u = e0
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = l17
	L = l18
	N = X
	O = l20
	P = l21
	Q = l22
	goto a
C:
	q = d
	r = V
	s = eX
	n = c
	t = b
	u = eY
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = l17
	L = Z
	N = X
	O = l20
	P = l21
	Q = l22
	goto a
D:
	q = d
	r = V
	s = eV
	n = c
	t = b
	u = eW
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = l20
	P = l21
	Q = l22
	goto a
E:
	q = d
	r = V
	s = eT
	n = c
	t = b
	u = eU
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = l21
	Q = l22
	goto a
g:
	lb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lb {
		q = aV
		r = aW
		s = aX
		n = c
		t = aZ
		u = a0
		v = a1
		w = a2
		x = a3
		y = a4
		z = a5
		A = a6
		B = a7
		C = a8
		D = a9
		E = ba
		F = bb
		G = bc
		H = bd
		I = be
		J = bf
		K = bg
		L = bh
		N = bi
		O = bj
		P = bk
		Q = bl
		goto a
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lc
	if lc == 0 {
		ln = a1
		lo = aV
		lp = a4
		lq = a5
		lr = a6
		ls = a7
		lt = a8
		lu = a9
		lv = ba
		lw = bb
		lx = bc
		ly = bd
		lz = be
		lA = aW
		lB = bf
		lC = bg
		lD = bh
		lE = bi
		lF = bj
		lG = bk
		lH = bl
		lI = aX
		lJ = aY
		lK = aZ
		lL = a0
		lM = a2
		lN = a3
		goto aI
	}
	q = aV
	r = aW
	s = aX
	n = c
	t = aZ
	u = a0
	v = a1
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = bf
	K = bg
	L = bh
	N = bi
	O = bj
	P = bk
	Q = bl
	goto a
aN:
	if ev == 0 {
		q = es
		r = et
		s = eu
		n = c
		t = ew
		u = ex
		v = ey
		w = ez
		x = eA
		y = eB
		z = eC
		A = eD
		B = eE
		C = eF
		D = eG
		E = eH
		F = eI
		G = eJ
		H = eK
		I = eL
		J = eM
		K = eN
		L = eO
		N = eP
		O = eQ
		P = eR
		Q = eS
		goto a
	}
	aV = es
	aW = et
	aX = eu
	aY = ev
	aZ = ew
	a0 = ex
	a1 = ey
	a2 = ez
	a3 = eA
	a4 = eB
	a5 = eC
	a6 = eD
	a7 = eE
	a8 = eF
	a9 = eG
	ba = eH
	bb = eI
	bc = eJ
	bd = eK
	be = eL
	bf = eM
	bg = eN
	bh = eO
	bi = eP
	bj = eQ
	bk = eR
	bl = eS
	goto g
h:
	k9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < k9 {
		goto aO
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = la
	if la != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aO:
	es = cM
	et = cN
	eu = cO
	ev = cP
	ew = cT
	ex = cQ
	ey = cR
	ez = cS
	eA = cU
	eB = cV
	eC = cW
	eD = cX
	eE = cY
	eF = cZ
	eG = c0
	eH = c1
	eI = c2
	eJ = c3
	eK = c4
	eL = c5
	eM = c6
	eN = c7
	eO = c8
	eP = c9
	eQ = da
	eR = db
	eS = dc
	goto aN
aP:
	cE = 0
	if cE <= f1 {
		goto cr
	}
	aO = l2
	aP = 278
	aQ = cE
	goto b
cs:
	nd = m.Env.PyObject_SetAttr(m, l0, fT, e)
	a = m.M
	f1 = nd
	goto aP
cp:
	mS = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[241])))
	mT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(mT)+76))
	if fH == 0 {
		goto ct
	}
	mU = m.T0[fH].(func(*base.Module, int32, int32, int32) int32)(m, l0, fG, b)
	a = m.M
	fI = mU
cu:
	fJ = 0
	if fJ <= fI {
		goto cv
	}
	dg = 0
	aU = b
	cM = l2
	cN = l15
	cO = 272
	cP = dg
	cQ = dg
	cR = dg
	cS = l1
	cT = fJ
	cU = l3
	cV = l4
	cW = l5
	cX = l6
	cY = l7
	cZ = l8
	c0 = l9
	c1 = l10
	c2 = l11
	c3 = l12
	c4 = l13
	c5 = l14
	c6 = l16
	c7 = l17
	c8 = l18
	c9 = l19
	da = l20
	db = l21
	dc = l22
	goto h
ct:
	mV = m.Env.PyObject_SetAttr(m, l0, fG, b)
	a = m.M
	fI = mV
	goto cu
cv:
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bp {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bp + 1
	if bp == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
F:
	fK = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[242])))
	dh = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[243])))
	mX = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, mW, dh, mX)
	a = m.M
	if bq == 0 {
		goto cw
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if fL < 1073741824 {
		goto cx
	}
	if l1 == bq {
		goto G
	}
aQ:
	fS = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[244])))
	m9 = m.Env.PyDict_SetItem(m, b, m8, l1)
	a = m.M
	if m9 < fS {
		goto cy
	}
	e = l1
H:
	na = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[244])))
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(nb)+76))
	if fU == 0 {
		goto cs
	}
	nc = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, l0, fT, e)
	a = m.M
	f1 = nc
	goto aP
aR:
	fX = fV
	fY = b
	fZ = fW
	f0 = 0
	goto cq
cy:
	fV = 277
	fW = fS
	goto aR
aS:
	fV = 274
	fW = 0
	goto aR
G:
	m2 = m.G5
	fP = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < fP {
		goto cz
	}
	m3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m3))) = fP + 1
cz:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m4 = m.G5
	if 1073741823 < fQ {
		e = m4
		goto H
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fR
	m5 = m.G5
	if fR != 0 {
		e = m5
		goto H
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	m6 = m.G5
	e = m6
	goto H
aT:
	if 1073741823 < dj {
		goto aU
	}
	fO = dj + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fO
	if fO != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	if l1 != br {
		goto aQ
	}
	goto G
cw:
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN == 0 {
		goto cA
	}
	mY = m.G13
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_GivenExceptionMatches(m, fN, mZ)
	a = m.M
	if m0 == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	di = Fn7565(m, dh)
	a = m.M
	if di == 0 {
		goto aS
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(di)))
	br = di
	dj = m1
	goto aT
cx:
	fM = fL + 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fM
	br = bq
	dj = fM
	goto aT
aU:
	if l1 != br {
		goto aQ
	}
	goto G
cr:
	f2 = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[242])))
	dk = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[243])))
	nf = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, ne, dk, nf)
	a = m.M
	if bs == 0 {
		goto cB
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f3 {
		cF = bs
		goto I
	}
	f4 = f3 + 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f4
	aR = bs
	dm = f4
cC:
	if 1073741823 < dm {
		cF = aR
		goto I
	}
	f6 = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f6
	if f6 != 0 {
		cF = aR
		goto I
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	cF = aR
I:
	nk = m.G1
	if l2 == cF {
		goto cD
	}
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[245])))
	if l2 != nl {
		goto cE
	}
cD:
	f7 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[242])))
	dn = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[246])))
	nn = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, nm, dn, nn)
	a = m.M
	if bt == 0 {
		goto cF
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f8 {
		do = bt
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = f8 + 1
	do = bt
aV:
	gb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gb {
		goto aW
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gc
	if gc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aW:
	d = do
cG:
	nu = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[247])))
	nv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(nv)+76))
	if gf == 0 {
		goto cH
	}
	nw = m.T0[gf].(func(*base.Module, int32, int32, int32) int32)(m, l0, ge, d)
	a = m.M
	gg = nw
cI:
	dp = 0
	if dp <= gg {
		goto cJ
	}
	aO = d
	aP = 284
	aQ = dp
	goto b
cB:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto cK
	}
	ng = m.G13
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_GivenExceptionMatches(m, f5, nh)
	a = m.M
	if ni == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	dl = Fn7565(m, dk)
	a = m.M
	if dl == 0 {
		goto aF
	}
	nj = *(*int32)(unsafe.Add(a, uint32(dl)))
	aR = dl
	dm = nj
	goto cC
cE:
	gd = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[247])))
	nt = m.Env.PyDict_SetItem(m, b, ns, l2)
	a = m.M
	if gd <= nt {
		d = l2
		goto cG
	}
	aO = l2
	aP = 283
	aQ = gd
	goto b
cF:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto cL
	}
	no = m.G13
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = m.Env.PyErr_GivenExceptionMatches(m, f9, np)
	a = m.M
	if nq == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	ga = Fn7565(m, dn)
	a = m.M
	if ga == 0 {
		goto aG
	}
	do = ga
	goto aV
cH:
	nx = m.Env.PyObject_SetAttr(m, l0, ge, d)
	a = m.M
	gg = nx
	goto cI
cJ:
	gh = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[242])))
	dq = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[243])))
	nz = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, ny, dq, nz)
	a = m.M
	if bu == 0 {
		goto cM
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bu)))
	if gi < 1073741824 {
		goto cN
	}
	if l3 == bu {
		goto J
	}
aX:
	gq = 0
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[248])))
	nL = m.Env.PyDict_SetItem(m, b, nK, l3)
	a = m.M
	if nL < gq {
		goto cO
	}
	f = l3
K:
	nM = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[248])))
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(nN)+76))
	if gs == 0 {
		goto cP
	}
	nO = m.T0[gs].(func(*base.Module, int32, int32, int32) int32)(m, l0, gr, f)
	a = m.M
	gt = nO
cQ:
	cG = 0
	if cG <= gt {
		goto cR
	}
	ao = d
	ap = l4
	aq = l5
	ar = l6
	as = l7
	at = l8
	au = l9
	av = l10
	aw = l11
	ax = l12
	ay = l13
	az = l14
	aA = l15
	aB = l16
	aC = l17
	aD = l18
	aE = l19
	aF = l20
	aG = l21
	aH = l22
	aI = 290
	aJ = b
	aK = cG
	aL = 0
	aM = e
	aN = f
	goto c
i:
	pk = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[249])))
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(pl)+76))
	if hC == 0 {
		goto cS
	}
	pm = m.T0[hC].(func(*base.Module, int32, int32, int32) int32)(m, l0, hB, af)
	a = m.M
	hD = pm
cT:
	hE = 0
	if hE <= hD {
		goto cU
	}
	d9 = af
	ea = l15
	eb = 319
	ec = 0
	ed = hE
	ee = l8
	ef = l9
	eg = l10
	eh = l11
	ei = l12
	ej = l13
	ek = l14
	el = l16
	em = l17
	en = l18
	eo = l19
	ep = l20
	eq = l21
	er = l22
cV:
	if d9 == 0 {
		es = d
		et = ea
		eu = eb
		ev = ec
		ew = b
		ex = ed
		ey = k
		ez = e
		eA = f
		eB = h
		eC = g
		eD = j
		eE = i
		eF = ee
		eG = ef
		eH = eg
		eI = eh
		eJ = ei
		eK = ej
		eL = ek
		eM = el
		eN = em
		eO = en
		eP = eo
		eQ = ep
		eR = eq
		eS = er
		goto aN
	}
	aU = d9
	cM = d
	cN = ea
	cO = eb
	cP = ec
	cQ = ed
	cR = k
	cS = e
	cT = b
	cU = f
	cV = h
	cW = g
	cX = j
	cY = i
	cZ = ee
	c0 = ef
	c1 = eg
	c2 = eh
	c3 = ei
	c4 = ej
	c5 = ek
	c6 = el
	c7 = em
	c8 = en
	c9 = eo
	da = ep
	db = eq
	dc = er
	goto h
f:
	pg = m.G22
	if g == pg {
		goto aY
	}
	ph = m.G21
	if g == ph {
		goto aY
	}
	pi = m.G5
	if g != pi {
		goto cW
	}
aY:
	pj = m.G22
	hz = base.B2i32(g == pj)
cX:
	if hz == 0 {
		goto cY
	}
	hA = *(*int32)(unsafe.Add(a, uint32(g)))
	if hA <= 1073741823 {
		goto cZ
	}
	af = g
	k = ae
	goto i
aZ:
	hx = m.G22
	*(*int32)(unsafe.Add(a, uint32(hx))) = hw + 1
	ae = hx
	goto f
c0:
	ff = 315
	fg = hi
	goto t
j:
	o3 = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[250])))
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(o4)+76))
	if hk == 0 {
		goto c1
	}
	o5 = m.T0[hk].(func(*base.Module, int32, int32, int32) int32)(m, l0, hj, i)
	a = m.M
	hl = o5
c2:
	dM = 0
	if dM <= hl {
		goto c3
	}
	cf = 316
	cg = dM
	ch = 0
	goto e
L:
	hi = 0
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[250])))
	o2 = m.Env.PyDict_SetItem(m, b, o1, l7)
	a = m.M
	if o2 < hi {
		goto c0
	}
	i = l7
	goto j
a0:
	ff = 312
	fg = dI
	goto t
c4:
	lh = 309
	li = g6
	goto aL
k:
	oL = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[251])))
	oM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(oM)+76))
	if g8 == 0 {
		goto c5
	}
	oN = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, l0, g7, j)
	a = m.M
	g9 = oN
c6:
	dI = 0
	if dI <= g9 {
		goto c7
	}
	ff = 310
	fg = dI
	goto t
M:
	g6 = 0
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[251])))
	oK = m.Env.PyDict_SetItem(m, b, oJ, l6)
	a = m.M
	if oK < g6 {
		goto c4
	}
	j = l6
	goto k
a1:
	lh = 306
	li = dB
	goto aL
c8:
	lk = 304
	ll = 0
	lm = gX
	goto aJ
l:
	gY = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[242])))
	dF = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[243])))
	oy = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, ox, dF, oy)
	a = m.M
	if bC == 0 {
		goto c9
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if gZ < 1073741824 {
		goto da
	}
	if l6 == bC {
		goto N
	}
	goto M
O:
	gX = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[249])))
	ow = m.Env.PyDict_SetItem(m, b, ov, l5)
	a = m.M
	if ow < gX {
		goto c8
	}
	g = l5
	goto l
a2:
	lj = 301
	goto aK
db:
	ao = d
	ap = l4
	aq = l5
	ar = l6
	as = l7
	at = l8
	au = l9
	av = l10
	aw = l11
	ax = l12
	ay = l13
	az = l14
	aA = l15
	aB = l16
	aC = l17
	aD = l18
	aE = l19
	aF = l20
	aG = l21
	aH = l22
	aI = 298
	aJ = b
	aK = gL
	aL = 0
	aM = e
	aN = f
	goto c
m:
	of = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[252])))
	og = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(og)+76))
	if gN == 0 {
		goto dc
	}
	oh = m.T0[gN].(func(*base.Module, int32, int32, int32) int32)(m, l0, gM, h)
	a = m.M
	gO = oh
dd:
	dB = 0
	if dB <= gO {
		goto de
	}
	lj = 299
	goto aK
P:
	gL = 0
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[252])))
	oe = m.Env.PyDict_SetItem(m, b, od, l4)
	a = m.M
	if oe < gL {
		goto db
	}
	h = l4
	goto m
a3:
	ao = d
	ap = l4
	aq = l5
	ar = l6
	as = l7
	at = l8
	au = l9
	av = l10
	aw = l11
	ax = l12
	ay = l13
	az = l14
	aA = l15
	aB = l16
	aC = l17
	aD = l18
	aE = l19
	aF = l20
	aG = l21
	aH = l22
	aI = 295
	aJ = b
	aK = cG
	aL = 0
	aM = e
	aN = f
	goto c
cO:
	aO = d
	aP = 289
	aQ = gq
	goto b
a4:
	aO = d
	aP = 286
	aQ = dp
	goto b
J:
	nE = m.G5
	gm = *(*int32)(unsafe.Add(a, uint32(nE)))
	if 1073741823 < gm {
		goto df
	}
	nF = m.G5
	*(*int32)(unsafe.Add(a, uint32(nF))) = gm + 1
df:
	gn = *(*int32)(unsafe.Add(a, uint32(l3)))
	nG = m.G5
	if 1073741823 < gn {
		f = nG
		goto K
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = gp
	nH = m.G5
	if gp != 0 {
		f = nH
		goto K
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	nI = m.G5
	f = nI
	goto K
a5:
	if 1073741823 < ds {
		goto a6
	}
	gl = ds + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gl
	if gl != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	if l3 != bv {
		goto aX
	}
	goto J
cM:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto dg
	}
	nA = m.G13
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_GivenExceptionMatches(m, gk, nB)
	a = m.M
	if nC == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dg:
	dr = Fn7565(m, dq)
	a = m.M
	if dr == 0 {
		goto a4
	}
	nD = *(*int32)(unsafe.Add(a, uint32(dr)))
	bv = dr
	ds = nD
	goto a5
cN:
	gj = gi + 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gj
	bv = bu
	ds = gj
	goto a5
a6:
	if l3 != bv {
		goto aX
	}
	goto J
cP:
	nP = m.Env.PyObject_SetAttr(m, l0, gr, f)
	a = m.M
	gt = nP
	goto cQ
cR:
	gu = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[242])))
	dt = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[246])))
	nR = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, nQ, dt, nR)
	a = m.M
	if bw == 0 {
		goto dh
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gv {
		cH = bw
		goto Q
	}
	gw = gv + 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gw
	aS = bw
	dv = gw
di:
	if 1073741823 < dv {
		cH = aS
		goto Q
	}
	gy = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gy
	if gy != 0 {
		cH = aS
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	cH = aS
Q:
	nW = m.G5
	if f == nW {
		goto a7
	}
	if d == cH {
		goto a7
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nY
	gz = 293
	nZ = m.G10
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	bx = Fn7547(m, n0, c+4, -2147483647, dw)
	a = m.M
	if bx != 0 {
		goto dj
	}
	ao = d
	ap = l4
	aq = l5
	ar = l6
	as = l7
	at = l8
	au = l9
	av = l10
	aw = l11
	ax = l12
	ay = l13
	az = l14
	aA = l15
	aB = l16
	aC = l17
	aD = l18
	aE = l19
	aF = l20
	aG = l21
	aH = l22
	aI = gz
	aJ = b
	aK = dw
	aL = 0
	aM = e
	aN = f
	goto c
dh:
	gx = m.Env.PyErr_Occurred(m)
	a = m.M
	if gx == 0 {
		goto dk
	}
	nS = m.G13
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = m.Env.PyErr_GivenExceptionMatches(m, gx, nT)
	a = m.M
	if nU == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	du = Fn7565(m, dt)
	a = m.M
	if du == 0 {
		goto aH
	}
	nV = *(*int32)(unsafe.Add(a, uint32(du)))
	aS = du
	dv = nV
	goto di
a7:
	gD = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[242])))
	dy = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[243])))
	n2 = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, n1, dy, n2)
	a = m.M
	if by == 0 {
		goto dl
	}
	gE = *(*int32)(unsafe.Add(a, uint32(by)))
	if gE < 1073741824 {
		goto dm
	}
	if l4 == by {
		goto R
	}
	goto P
dj:
	dx = 0
	Fn7596(m, bx, dx, dx)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(bx)))
	if !(gA <= 1073741823) {
		ao = d
		ap = l4
		aq = l5
		ar = l6
		as = l7
		at = l8
		au = l9
		av = l10
		aw = l11
		ax = l12
		ay = l13
		az = l14
		aA = l15
		aB = l16
		aC = l17
		aD = l18
		aE = l19
		aF = l20
		aG = l21
		aH = l22
		aI = gz
		aJ = b
		aK = 0
		aL = dx
		aM = e
		aN = f
		goto c
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gB
	cI = 0
	gC = 293
	if gB != 0 {
		q = d
		r = l15
		s = gC
		n = c
		t = b
		u = cI
		v = cI
		w = e
		x = f
		y = l4
		z = l5
		A = l6
		B = l7
		C = l8
		D = l9
		E = l10
		F = l11
		G = l12
		H = l13
		I = l14
		J = l16
		K = l17
		L = l18
		N = l19
		O = l20
		P = l21
		Q = l22
		goto a
	}
	ln = cI
	lo = d
	lp = l4
	lq = l5
	lr = l6
	ls = l7
	lt = l8
	lu = l9
	lv = l10
	lw = l11
	lx = l12
	ly = l13
	lz = l14
	lA = l15
	lB = l16
	lC = l17
	lD = l18
	lE = l19
	lF = l20
	lG = l21
	lH = l22
	lI = gC
	lJ = bx
	lK = b
	lL = cI
	lM = e
	lN = f
	goto aI
R:
	n7 = m.G5
	gI = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < gI {
		goto dn
	}
	n8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n8))) = gI + 1
dn:
	gJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	n9 = m.G5
	if 1073741823 < gJ {
		h = n9
		goto m
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = gK
	oa = m.G5
	if gK != 0 {
		h = oa
		goto m
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	ob = m.G5
	h = ob
	goto m
a8:
	if 1073741823 < dA {
		goto a9
	}
	gH = dA + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gH
	if gH != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	if l4 != bz {
		goto P
	}
	goto R
dl:
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG == 0 {
		goto do
	}
	n3 = m.G13
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_GivenExceptionMatches(m, gG, n4)
	a = m.M
	if n5 == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	dz = Fn7565(m, dy)
	a = m.M
	if dz == 0 {
		goto a3
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dz)))
	bz = dz
	dA = n6
	goto a8
dm:
	gF = gE + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = gF
	bz = by
	dA = gF
	goto a8
a9:
	if l4 != bz {
		goto P
	}
	goto R
dc:
	oi = m.Env.PyObject_SetAttr(m, l0, gM, h)
	a = m.M
	gO = oi
	goto dd
de:
	gP = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[242])))
	dC = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[243])))
	ok = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, oj, dC, ok)
	a = m.M
	if bA == 0 {
		goto dp
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if gQ < 1073741824 {
		goto dq
	}
	if l5 != bA {
		goto O
	}
ba:
	op = m.G5
	gU = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < gU {
		goto dr
	}
	oq = m.G5
	*(*int32)(unsafe.Add(a, uint32(oq))) = gU + 1
dr:
	gV = *(*int32)(unsafe.Add(a, uint32(l5)))
	or = m.G5
	if 1073741823 < gV {
		g = or
		goto l
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = gW
	os = m.G5
	if gW != 0 {
		g = os
		goto l
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	ot = m.G5
	g = ot
	goto l
bb:
	if 1073741823 < dE {
		goto bc
	}
	gT = dE + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gT
	if gT != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	if l5 != bB {
		goto O
	}
	goto ba
dp:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto ds
	}
	ol = m.G13
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_GivenExceptionMatches(m, gS, om)
	a = m.M
	if on == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	dD = Fn7565(m, dC)
	a = m.M
	if dD == 0 {
		goto a2
	}
	oo = *(*int32)(unsafe.Add(a, uint32(dD)))
	bB = dD
	dE = oo
	goto bb
dq:
	gR = gQ + 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gR
	bB = bA
	dE = gR
	goto bb
bc:
	if l5 != bB {
		goto O
	}
	goto ba
N:
	oD = m.G5
	g3 = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < g3 {
		goto dt
	}
	oE = m.G5
	*(*int32)(unsafe.Add(a, uint32(oE))) = g3 + 1
dt:
	g4 = *(*int32)(unsafe.Add(a, uint32(l6)))
	oF = m.G5
	if 1073741823 < g4 {
		j = oF
		goto k
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = g5
	oG = m.G5
	if g5 != 0 {
		j = oG
		goto k
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
	oH = m.G5
	j = oH
	goto k
bd:
	if 1073741823 < dH {
		goto be
	}
	g2 = dH + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g2
	if g2 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	if l6 != bD {
		goto M
	}
	goto N
c9:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto du
	}
	oz = m.G13
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_GivenExceptionMatches(m, g1, oA)
	a = m.M
	if oB == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
du:
	dG = Fn7565(m, dF)
	a = m.M
	if dG == 0 {
		goto a1
	}
	oC = *(*int32)(unsafe.Add(a, uint32(dG)))
	bD = dG
	dH = oC
	goto bd
da:
	g0 = gZ + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g0
	bD = bC
	dH = g0
	goto bd
be:
	if l6 != bD {
		goto M
	}
	goto N
c5:
	oO = m.Env.PyObject_SetAttr(m, l0, g7, j)
	a = m.M
	g9 = oO
	goto c6
c7:
	ha = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[242])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[243])))
	oQ = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, oP, dJ, oQ)
	a = m.M
	if bE == 0 {
		goto dv
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bE)))
	if hb < 1073741824 {
		goto dw
	}
	if l7 != bE {
		goto L
	}
bf:
	oV = m.G5
	hf = *(*int32)(unsafe.Add(a, uint32(oV)))
	if 1073741823 < hf {
		goto dx
	}
	oW = m.G5
	*(*int32)(unsafe.Add(a, uint32(oW))) = hf + 1
dx:
	hg = *(*int32)(unsafe.Add(a, uint32(l7)))
	oX = m.G5
	if 1073741823 < hg {
		i = oX
		goto j
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = hh
	oY = m.G5
	if hh != 0 {
		i = oY
		goto j
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
	oZ = m.G5
	i = oZ
	goto j
bg:
	if 1073741823 < dL {
		goto bh
	}
	he = dL + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = he
	if he != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	if l7 != bF {
		goto L
	}
	goto bf
dv:
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd == 0 {
		goto dy
	}
	oR = m.G13
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = m.Env.PyErr_GivenExceptionMatches(m, hd, oS)
	a = m.M
	if oT == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dy:
	dK = Fn7565(m, dJ)
	a = m.M
	if dK == 0 {
		goto a0
	}
	oU = *(*int32)(unsafe.Add(a, uint32(dK)))
	bF = dK
	dL = oU
	goto bg
dw:
	hc = hb + 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hc
	bF = bE
	dL = hc
	goto bg
bh:
	if l7 != bF {
		goto L
	}
	goto bf
c1:
	o6 = m.Env.PyObject_SetAttr(m, l0, hj, i)
	a = m.M
	hl = o6
	goto c2
c3:
	o7 = m.G5
	if h == o7 {
		goto dz
	}
	hm = m.G22
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741824 <= hn {
		ae = hm
		goto f
	}
	hw = hn
	goto aZ
dz:
	o8 = m.G5
	if j == o8 {
		goto dA
	}
	ho = m.G22
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	if hp < 1073741824 {
		hw = hp
		goto aZ
	}
	ae = ho
	goto f
dA:
	o9 = m.G5
	pa = m.G22
	pb = m.G21
	if i == o9 {
		goto dB
	}
	bG = pa
dC:
	hq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hq {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = hq + 1
	pc = m.G5
	pd = m.G22
	pe = m.G21
	if i == pc {
		hr = pe
		goto bi
	}
	ae = pd
	goto f
bi:
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < ht {
		hv = hs
		goto dE
	}
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = ht + 1
	hv = hu
dE:
	af = hv
	k = hr
	goto i
dD:
	pf = m.G5
	if i != pf {
		ae = bG
		goto f
	}
	hr = bG
	goto bi
dB:
	bG = pb
	goto dC
cW:
	hy = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= hy {
		hz = hy
		goto cX
	}
	cf = 319
	cg = 0
	ch = ae
	goto e
cY:
	dN = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dN
	if dN != 0 {
		goto dF
	}
	cf = 319
	cg = dM
	ch = ae
	goto e
cZ:
	*(*int32)(unsafe.Add(a, uint32(g))) = hA + 1
	af = g
	k = ae
	goto i
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	af = dN
	k = ae
	goto i
cS:
	pn = m.Env.PyObject_SetAttr(m, l0, hB, af)
	a = m.M
	hD = pn
	goto cT
cU:
	hF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hF {
		goto bj
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hG
	if hG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bj:
	hH = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[242])))
	dO = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[243])))
	pp = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, po, dO, pp)
	a = m.M
	if bH == 0 {
		goto dG
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if hI < 1073741824 {
		goto dH
	}
	if l8 == bH {
		goto S
	}
bk:
	hP = 0
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[254])))
	pB = m.Env.PyDict_SetItem(m, b, pA, l8)
	a = m.M
	if pB < hP {
		goto dI
	}
	l = l8
T:
	pC = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[254])))
	pD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(pD)+76))
	if hR == 0 {
		goto dJ
	}
	pE = m.T0[hR].(func(*base.Module, int32, int32, int32) int32)(m, l0, hQ, l)
	a = m.M
	hS = pE
dK:
	dR = 0
	if dR <= hS {
		goto dL
	}
	fd = 325
	fe = dR
	goto u
bl:
	q7 = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[255])))
	q8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(q8)+76))
	if iU == 0 {
		goto dM
	}
	q9 = m.T0[iU].(func(*base.Module, int32, int32, int32) int32)(m, l0, iT, V)
	a = m.M
	iV = q9
dN:
	dX = 0
	if dX <= iV {
		goto dO
	}
	al = V
	am = 368
	an = dX
	goto d
dP:
	e3 = 360
	e4 = iI
	goto z
dQ:
	e5 = 354
	e6 = iz
	goto y
dR:
	e7 = 348
	e8 = iq
	goto x
dS:
	e9 = 342
	fa = ih
	goto w
dT:
	fb = 336
	fc = h7
	goto v
dU:
	fd = 330
	fe = hY
	goto u
dI:
	cf = 324
	cg = hP
	ch = k
	goto e
bm:
	cf = 321
	cg = 0
	ch = k
	goto e
S:
	pu = m.G5
	hM = *(*int32)(unsafe.Add(a, uint32(pu)))
	if 1073741823 < hM {
		goto dV
	}
	pv = m.G5
	*(*int32)(unsafe.Add(a, uint32(pv))) = hM + 1
dV:
	hN = *(*int32)(unsafe.Add(a, uint32(l8)))
	pw = m.G5
	if 1073741823 < hN {
		l = pw
		goto T
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = hO
	px = m.G5
	if hO != 0 {
		l = px
		goto T
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
	py = m.G5
	l = py
	goto T
bn:
	if 1073741823 < dQ {
		goto bo
	}
	hL = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hL
	if hL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	if l8 != bI {
		goto bk
	}
	goto S
dG:
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK == 0 {
		goto dW
	}
	pq = m.G13
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_GivenExceptionMatches(m, hK, pr)
	a = m.M
	if ps == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	dP = Fn7565(m, dO)
	a = m.M
	if dP == 0 {
		goto bm
	}
	pt = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = pt
	bI = dP
	goto bn
dH:
	hJ = hI + 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hJ
	dQ = hJ
	bI = bH
	goto bn
bo:
	if l8 != bI {
		goto bk
	}
	goto S
dJ:
	pF = m.Env.PyObject_SetAttr(m, l0, hQ, l)
	a = m.M
	hS = pF
	goto dK
dL:
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[243])))
	bJ = Fn7536(m, pH)
	a = m.M
	if bJ == 0 {
		fd = 327
		fe = dR
		goto u
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hT {
		goto bp
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hU
	if hU != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bp:
	if l9 != bJ {
		goto dX
	}
	pI = m.G5
	hV = *(*int32)(unsafe.Add(a, uint32(pI)))
	if 1073741823 < hV {
		goto dY
	}
	pJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(pJ))) = hV + 1
dY:
	hW = *(*int32)(unsafe.Add(a, uint32(l9)))
	pK = m.G5
	if 1073741823 < hW {
		o = pK
		goto U
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(l9))) = hX
	pL = m.G5
	if hX != 0 {
		o = pL
		goto U
	}
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
	pM = m.G5
	o = pM
U:
	pQ = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[256])))
	pR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(pR)+76))
	if h0 == 0 {
		goto dZ
	}
	pS = m.T0[h0].(func(*base.Module, int32, int32, int32) int32)(m, l0, hZ, o)
	a = m.M
	h1 = pS
d0:
	dS = 0
	if dS <= h1 {
		goto d1
	}
	fb = 331
	fc = dS
	goto v
dX:
	hY = 0
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[256])))
	pP = m.Env.PyDict_SetItem(m, b, pO, l9)
	a = m.M
	if pP < hY {
		goto dU
	}
	o = l9
	goto U
dZ:
	pT = m.Env.PyObject_SetAttr(m, l0, hZ, o)
	a = m.M
	h1 = pT
	goto d0
d1:
	pU = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[243])))
	bK = Fn7536(m, pV)
	a = m.M
	if bK == 0 {
		fb = 333
		fc = dS
		goto v
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < h2 {
		goto bq
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = h3
	if h3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bq:
	if l10 != bK {
		goto d2
	}
	pW = m.G5
	h4 = *(*int32)(unsafe.Add(a, uint32(pW)))
	if 1073741823 < h4 {
		goto d3
	}
	pX = m.G5
	*(*int32)(unsafe.Add(a, uint32(pX))) = h4 + 1
d3:
	h5 = *(*int32)(unsafe.Add(a, uint32(l10)))
	pY = m.G5
	if 1073741823 < h5 {
		p = pY
		goto V
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(l10))) = h6
	pZ = m.G5
	if h6 != 0 {
		p = pZ
		goto V
	}
	m.Env.X_Py_Dealloc(m, l10)
	a = m.M
	p0 = m.G5
	p = p0
V:
	p4 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[257])))
	p5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(p5)+76))
	if h9 == 0 {
		goto d4
	}
	p6 = m.T0[h9].(func(*base.Module, int32, int32, int32) int32)(m, l0, h8, p)
	a = m.M
	ia = p6
d5:
	dT = 0
	if dT <= ia {
		goto d6
	}
	e9 = 337
	fa = dT
	goto w
d2:
	h7 = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[257])))
	p3 = m.Env.PyDict_SetItem(m, b, p2, l10)
	a = m.M
	if p3 < h7 {
		goto dT
	}
	p = l10
	goto V
d4:
	p7 = m.Env.PyObject_SetAttr(m, l0, h8, p)
	a = m.M
	ia = p7
	goto d5
d6:
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[243])))
	bL = Fn7536(m, p9)
	a = m.M
	if bL == 0 {
		e9 = 339
		fa = dT
		goto w
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ib {
		goto br
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ic
	if ic != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
br:
	if l11 != bL {
		goto d7
	}
	qa = m.G5
	id = *(*int32)(unsafe.Add(a, uint32(qa)))
	if 1073741823 < id {
		goto d8
	}
	qb = m.G5
	*(*int32)(unsafe.Add(a, uint32(qb))) = id + 1
d8:
	ie = *(*int32)(unsafe.Add(a, uint32(l11)))
	qc = m.G5
	if 1073741823 < ie {
		R = qc
		goto W
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(l11))) = ig
	qd = m.G5
	if ig != 0 {
		R = qd
		goto W
	}
	m.Env.X_Py_Dealloc(m, l11)
	a = m.M
	qe = m.G5
	R = qe
W:
	qi = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[258])))
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(qj)+76))
	if ij == 0 {
		goto d9
	}
	qk = m.T0[ij].(func(*base.Module, int32, int32, int32) int32)(m, l0, ii, R)
	a = m.M
	ik = qk
ea:
	dU = 0
	if dU <= ik {
		goto eb
	}
	e7 = 343
	e8 = dU
	goto x
d7:
	ih = 0
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[258])))
	qh = m.Env.PyDict_SetItem(m, b, qg, l11)
	a = m.M
	if qh < ih {
		goto dS
	}
	R = l11
	goto W
d9:
	ql = m.Env.PyObject_SetAttr(m, l0, ii, R)
	a = m.M
	ik = ql
	goto ea
eb:
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[243])))
	bM = Fn7536(m, qn)
	a = m.M
	if bM == 0 {
		e7 = 345
		e8 = dU
		goto x
	}
	il = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < il {
		goto bs
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = im
	if im != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bs:
	if l12 != bM {
		goto ec
	}
	qo = m.G5
	in = *(*int32)(unsafe.Add(a, uint32(qo)))
	if 1073741823 < in {
		goto ed
	}
	qp = m.G5
	*(*int32)(unsafe.Add(a, uint32(qp))) = in + 1
ed:
	io = *(*int32)(unsafe.Add(a, uint32(l12)))
	qq = m.G5
	if 1073741823 < io {
		T = qq
		goto X
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(l12))) = ip
	qr = m.G5
	if ip != 0 {
		T = qr
		goto X
	}
	m.Env.X_Py_Dealloc(m, l12)
	a = m.M
	qs = m.G5
	T = qs
X:
	qw = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[259])))
	qx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	is = *(*int32)(unsafe.Add(a, uint32(qx)+76))
	if is == 0 {
		goto ee
	}
	qy = m.T0[is].(func(*base.Module, int32, int32, int32) int32)(m, l0, ir, T)
	a = m.M
	it = qy
ef:
	dV = 0
	if dV <= it {
		goto eg
	}
	e5 = 349
	e6 = dV
	goto y
ec:
	iq = 0
	qt = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[259])))
	qv = m.Env.PyDict_SetItem(m, b, qu, l12)
	a = m.M
	if qv < iq {
		goto dR
	}
	T = l12
	goto X
ee:
	qz = m.Env.PyObject_SetAttr(m, l0, ir, T)
	a = m.M
	it = qz
	goto ef
eg:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[243])))
	bN = Fn7536(m, qB)
	a = m.M
	if bN == 0 {
		e5 = 351
		e6 = dV
		goto y
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < iu {
		goto bt
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = iv
	if iv != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bt:
	if l13 != bN {
		goto eh
	}
	qC = m.G5
	iw = *(*int32)(unsafe.Add(a, uint32(qC)))
	if 1073741823 < iw {
		goto ei
	}
	qD = m.G5
	*(*int32)(unsafe.Add(a, uint32(qD))) = iw + 1
ei:
	ix = *(*int32)(unsafe.Add(a, uint32(l13)))
	qE = m.G5
	if 1073741823 < ix {
		U = qE
		goto Y
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(l13))) = iy
	qF = m.G5
	if iy != 0 {
		U = qF
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l13)
	a = m.M
	qG = m.G5
	U = qG
Y:
	qK = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[260])))
	qL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(qL)+76))
	if iB == 0 {
		goto ej
	}
	qM = m.T0[iB].(func(*base.Module, int32, int32, int32) int32)(m, l0, iA, U)
	a = m.M
	iC = qM
ek:
	dW = 0
	if dW <= iC {
		goto el
	}
	e3 = 355
	e4 = dW
	goto z
eh:
	iz = 0
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[260])))
	qJ = m.Env.PyDict_SetItem(m, b, qI, l13)
	a = m.M
	if qJ < iz {
		goto dQ
	}
	U = l13
	goto Y
ej:
	qN = m.Env.PyObject_SetAttr(m, l0, iA, U)
	a = m.M
	iC = qN
	goto ek
el:
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[243])))
	bO = Fn7536(m, qP)
	a = m.M
	if bO == 0 {
		e3 = 357
		e4 = dW
		goto z
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < iD {
		goto bu
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = iE
	if iE != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bu:
	if l14 != bO {
		goto em
	}
	qQ = m.G5
	iF = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < iF {
		goto en
	}
	qR = m.G5
	*(*int32)(unsafe.Add(a, uint32(qR))) = iF + 1
en:
	iG = *(*int32)(unsafe.Add(a, uint32(l14)))
	qS = m.G5
	if 1073741823 < iG {
		W = qS
		goto Z
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(l14))) = iH
	qT = m.G5
	if iH != 0 {
		W = qT
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l14)
	a = m.M
	qU = m.G5
	W = qU
Z:
	qY = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[261])))
	qZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(qZ)+76))
	if iK == 0 {
		goto eo
	}
	q0 = m.T0[iK].(func(*base.Module, int32, int32, int32) int32)(m, l0, iJ, W)
	a = m.M
	iL = q0
ep:
	cJ = 0
	if cJ <= iL {
		goto eq
	}
	al = l15
	am = 361
	an = cJ
	goto d
em:
	iI = 0
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[261])))
	qX = m.Env.PyDict_SetItem(m, b, qW, l14)
	a = m.M
	if qX < iI {
		goto dP
	}
	W = l14
	goto Z
eo:
	q1 = m.Env.PyObject_SetAttr(m, l0, iJ, W)
	a = m.M
	iL = q1
	goto ep
eq:
	q2 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[243])))
	bP = Fn7536(m, q3)
	a = m.M
	if bP == 0 {
		al = l15
		am = 363
		an = cJ
		goto d
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iM {
		goto bv
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iN
	if iN != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bv:
	q4 = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[255])))
	if l15 != bP {
		goto er
	}
	q5 = m.G5
	iP = Fn7692(m, l0, iO, q5)
	a = m.M
	if iP != 0 {
		goto es
	}
	al = l15
	am = 365
	an = cJ
	goto d
er:
	iS = 0
	q6 = m.Env.PyDict_SetItem(m, b, iO, l15)
	a = m.M
	if iS <= q6 {
		V = l15
		goto bl
	}
	al = l15
	am = 367
	an = iS
	goto d
es:
	iQ = *(*int32)(unsafe.Add(a, uint32(l15)))
	if 1073741823 < iQ {
		goto bw
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(l15))) = iR
	if iR != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, l15)
	a = m.M
bw:
	V = iP
	goto bl
dM:
	ra = m.Env.PyObject_SetAttr(m, l0, iT, V)
	a = m.M
	iV = ra
	goto dN
dO:
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[243])))
	bQ = Fn7536(m, rc)
	a = m.M
	if bQ == 0 {
		al = V
		am = 370
		an = dX
		goto d
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iW {
		goto bx
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iX
	if iX != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bx:
	if l19 != bQ {
		goto et
	}
	rd = m.G22
	iY = *(*int32)(unsafe.Add(a, uint32(rd)))
	if 1073741823 < iY {
		goto eu
	}
	re = m.G22
	*(*int32)(unsafe.Add(a, uint32(re))) = iY + 1
eu:
	iZ = *(*int32)(unsafe.Add(a, uint32(l19)))
	rf = m.G22
	if 1073741823 < iZ {
		X = rf
		goto aa
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(l19))) = i0
	rg = m.G22
	if i0 != 0 {
		X = rg
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l19)
	a = m.M
	rh = m.G22
	X = rh
aa:
	rl = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[262])))
	rm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(rm)+76))
	if i3 == 0 {
		goto ev
	}
	rn = m.T0[i3].(func(*base.Module, int32, int32, int32) int32)(m, l0, i2, X)
	a = m.M
	i4 = rn
ew:
	dY = 0
	if dY <= i4 {
		goto ex
	}
	e1 = 374
	e2 = dY
	goto A
ab:
	Fn7518(m, d7)
	a = m.M
	Fn7518(m, d6)
	a = m.M
	d9 = ag
	ea = V
	eb = 449
	ec = d8
	ed = S
	ee = l
	ef = o
	eg = p
	eh = R
	ei = T
	ej = U
	ek = W
	el = Y
	em = aa
	en = Z
	eo = X
	ep = ab
	eq = ac
	er = ad
	goto cV
by:
	d6 = ce
	d7 = cK
	d8 = l38
	goto ab
ey:
	q = d
	r = V
	s = 410
	n = c
	t = b
	u = jT
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = ac
	Q = l22
	goto a
ez:
	eT = 404
	eU = jK
	goto E
eA:
	eV = 398
	eW = jB
	goto D
eB:
	eX = 391
	eY = js
	goto C
eC:
	eZ = 385
	e0 = jj
	goto B
eD:
	e1 = 379
	e2 = ja
	goto A
eE:
	al = V
	am = 373
	an = i1
	goto d
et:
	i1 = 0
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[262])))
	rk = m.Env.PyDict_SetItem(m, b, rj, l19)
	a = m.M
	if rk < i1 {
		goto eE
	}
	X = l19
	goto aa
ev:
	ro = m.Env.PyObject_SetAttr(m, l0, i2, X)
	a = m.M
	i4 = ro
	goto ew
ex:
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[243])))
	bR = Fn7536(m, rq)
	a = m.M
	if bR == 0 {
		e1 = 376
		e2 = dY
		goto A
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < i5 {
		goto bz
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = i6
	if i6 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bz:
	if l16 != bR {
		goto eF
	}
	rr = m.G5
	i7 = *(*int32)(unsafe.Add(a, uint32(rr)))
	if 1073741823 < i7 {
		goto eG
	}
	rs = m.G5
	*(*int32)(unsafe.Add(a, uint32(rs))) = i7 + 1
eG:
	i8 = *(*int32)(unsafe.Add(a, uint32(l16)))
	rt = m.G5
	if 1073741823 < i8 {
		Y = rt
		goto ac
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(l16))) = i9
	ru = m.G5
	if i9 != 0 {
		Y = ru
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l16)
	a = m.M
	rv = m.G5
	Y = rv
ac:
	rz = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[263])))
	rA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(rA)+76))
	if jc == 0 {
		goto eH
	}
	rB = m.T0[jc].(func(*base.Module, int32, int32, int32) int32)(m, l0, jb, Y)
	a = m.M
	jd = rB
eI:
	dZ = 0
	if dZ <= jd {
		goto eJ
	}
	eZ = 380
	e0 = dZ
	goto B
eF:
	ja = 0
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[263])))
	ry = m.Env.PyDict_SetItem(m, b, rx, l16)
	a = m.M
	if ry < ja {
		goto eD
	}
	Y = l16
	goto ac
eH:
	rC = m.Env.PyObject_SetAttr(m, l0, jb, Y)
	a = m.M
	jd = rC
	goto eI
eJ:
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[243])))
	bS = Fn7536(m, rE)
	a = m.M
	if bS == 0 {
		eZ = 382
		e0 = dZ
		goto B
	}
	je = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < je {
		goto bA
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jf
	if jf != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bA:
	if l18 != bS {
		goto eK
	}
	rF = m.G5
	jg = *(*int32)(unsafe.Add(a, uint32(rF)))
	if 1073741823 < jg {
		goto eL
	}
	rG = m.G5
	*(*int32)(unsafe.Add(a, uint32(rG))) = jg + 1
eL:
	jh = *(*int32)(unsafe.Add(a, uint32(l18)))
	rH = m.G5
	if 1073741823 < jh {
		Z = rH
		goto ad
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(l18))) = ji
	rI = m.G5
	if ji != 0 {
		Z = rI
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l18)
	a = m.M
	rJ = m.G5
	Z = rJ
ad:
	rN = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[264])))
	rO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(rO)+76))
	if jl == 0 {
		goto eM
	}
	rP = m.T0[jl].(func(*base.Module, int32, int32, int32) int32)(m, l0, jk, Z)
	a = m.M
	jm = rP
eN:
	d0 = 0
	if d0 <= jm {
		goto eO
	}
	eX = 386
	eY = d0
	goto C
eK:
	jj = 0
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[264])))
	rM = m.Env.PyDict_SetItem(m, b, rL, l18)
	a = m.M
	if rM < jj {
		goto eC
	}
	Z = l18
	goto ad
eM:
	rQ = m.Env.PyObject_SetAttr(m, l0, jk, Z)
	a = m.M
	jm = rQ
	goto eN
eO:
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[243])))
	bT = Fn7536(m, rS)
	a = m.M
	if bT == 0 {
		eX = 388
		eY = d0
		goto C
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jn {
		goto bB
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jo
	if jo != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bB:
	if l17 != bT {
		goto eP
	}
	rT = m.G5
	jp = *(*int32)(unsafe.Add(a, uint32(rT)))
	if 1073741823 < jp {
		goto eQ
	}
	rU = m.G5
	*(*int32)(unsafe.Add(a, uint32(rU))) = jp + 1
eQ:
	jq = *(*int32)(unsafe.Add(a, uint32(l17)))
	rV = m.G5
	if 1073741823 < jq {
		aa = rV
		goto ae
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(l17))) = jr
	rW = m.G5
	if jr != 0 {
		aa = rW
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l17)
	a = m.M
	rX = m.G5
	aa = rX
ae:
	r1 = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[265])))
	r2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(r2)+76))
	if ju == 0 {
		goto eR
	}
	r3 = m.T0[ju].(func(*base.Module, int32, int32, int32) int32)(m, l0, jt, aa)
	a = m.M
	jv = r3
eS:
	d1 = 0
	if d1 <= jv {
		goto eT
	}
	eV = 392
	eW = d1
	goto D
eP:
	js = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[265])))
	r0 = m.Env.PyDict_SetItem(m, b, rZ, l17)
	a = m.M
	if r0 < js {
		goto eB
	}
	aa = l17
	goto ae
eR:
	r4 = m.Env.PyObject_SetAttr(m, l0, jt, aa)
	a = m.M
	jv = r4
	goto eS
eT:
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[243])))
	bU = Fn7536(m, r6)
	a = m.M
	if bU == 0 {
		eV = 395
		eW = d1
		goto D
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jw {
		goto bC
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = jx
	if jx != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bC:
	if l20 != bU {
		goto eU
	}
	r7 = m.G5
	jy = *(*int32)(unsafe.Add(a, uint32(r7)))
	if 1073741823 < jy {
		goto eV
	}
	r8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(r8))) = jy + 1
eV:
	jz = *(*int32)(unsafe.Add(a, uint32(l20)))
	r9 = m.G5
	if 1073741823 < jz {
		ab = r9
		goto af
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(l20))) = jA
	sa = m.G5
	if jA != 0 {
		ab = sa
		goto af
	}
	m.Env.X_Py_Dealloc(m, l20)
	a = m.M
	sb = m.G5
	ab = sb
af:
	sf = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[266])))
	sg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(sg)+76))
	if jD == 0 {
		goto eW
	}
	sh = m.T0[jD].(func(*base.Module, int32, int32, int32) int32)(m, l0, jC, ab)
	a = m.M
	jE = sh
eX:
	d2 = 0
	if d2 <= jE {
		goto eY
	}
	eT = 399
	eU = d2
	goto E
eU:
	jB = 0
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[266])))
	se = m.Env.PyDict_SetItem(m, b, sd, l20)
	a = m.M
	if se < jB {
		goto eA
	}
	ab = l20
	goto af
eW:
	si = m.Env.PyObject_SetAttr(m, l0, jC, ab)
	a = m.M
	jE = si
	goto eX
eY:
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[243])))
	bV = Fn7536(m, sk)
	a = m.M
	if bV == 0 {
		eT = 401
		eU = d2
		goto E
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jF {
		goto bD
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = jG
	if jG != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bD:
	if l21 != bV {
		goto eZ
	}
	sl = m.G5
	jH = *(*int32)(unsafe.Add(a, uint32(sl)))
	if 1073741823 < jH {
		goto e0
	}
	sm = m.G5
	*(*int32)(unsafe.Add(a, uint32(sm))) = jH + 1
e0:
	jI = *(*int32)(unsafe.Add(a, uint32(l21)))
	sn = m.G5
	if 1073741823 < jI {
		ac = sn
		goto ag
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(l21))) = jJ
	so = m.G5
	if jJ != 0 {
		ac = so
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l21)
	a = m.M
	sp = m.G5
	ac = sp
ag:
	st = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[267])))
	su = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(su)+76))
	if jM == 0 {
		goto e1
	}
	sv = m.T0[jM].(func(*base.Module, int32, int32, int32) int32)(m, l0, jL, ac)
	a = m.M
	jN = sv
e2:
	d3 = 0
	if d3 <= jN {
		goto e3
	}
	q = d
	r = V
	s = 405
	n = c
	t = b
	u = d3
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = ac
	Q = l22
	goto a
eZ:
	jK = 0
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[267])))
	ss = m.Env.PyDict_SetItem(m, b, sr, l21)
	a = m.M
	if ss < jK {
		goto ez
	}
	ac = l21
	goto ag
e1:
	sw = m.Env.PyObject_SetAttr(m, l0, jL, ac)
	a = m.M
	jN = sw
	goto e2
e3:
	sx = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[243])))
	bW = Fn7536(m, sy)
	a = m.M
	if bW == 0 {
		q = d
		r = V
		s = 407
		n = c
		t = b
		u = d3
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = l22
		goto a
	}
	jO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jO {
		goto bE
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jP
	if jP != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bE:
	if l22 != bW {
		goto e4
	}
	sz = m.G5
	jQ = *(*int32)(unsafe.Add(a, uint32(sz)))
	if 1073741823 < jQ {
		goto e5
	}
	sA = m.G5
	*(*int32)(unsafe.Add(a, uint32(sA))) = jQ + 1
e5:
	jR = *(*int32)(unsafe.Add(a, uint32(l22)))
	sB = m.G5
	if 1073741823 < jR {
		ad = sB
		goto ah
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(l22))) = jS
	sC = m.G5
	if jS != 0 {
		ad = sC
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l22)
	a = m.M
	sD = m.G5
	ad = sD
ah:
	sH = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[268])))
	sI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(sI)+76))
	if jV == 0 {
		goto e6
	}
	sJ = m.T0[jV].(func(*base.Module, int32, int32, int32) int32)(m, l0, jU, ad)
	a = m.M
	jW = sJ
e7:
	if 0 <= jW {
		goto e8
	}
	q = d
	r = V
	s = 411
	n = c
	t = b
	u = 0
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = ac
	Q = ad
	goto a
e4:
	jT = 0
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[268])))
	sG = m.Env.PyDict_SetItem(m, b, sF, l22)
	a = m.M
	if sG < jT {
		goto ey
	}
	ad = l22
	goto ah
e6:
	sK = m.Env.PyObject_SetAttr(m, l0, jU, ad)
	a = m.M
	jW = sK
	goto e7
e8:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		q = d
		r = V
		s = 414
		n = c
		t = b
		u = 0
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[243])))
	bX = Fn7536(m, sM)
	a = m.M
	if bX == 0 {
		q = d
		r = V
		s = 415
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jX {
		goto bF
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jY
	if jY != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bF:
	if l23 == bX {
		goto e9
	}
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[269])))
	sP = m.Env.PyDict_SetItem(m, S, sO, l23)
	a = m.M
	if !(0 <= sP) {
		q = d
		r = V
		s = 416
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
e9:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[243])))
	bY = Fn7536(m, sR)
	a = m.M
	if bY == 0 {
		q = d
		r = V
		s = 417
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jZ {
		goto bG
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = j0
	if j0 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bG:
	if l24 == bY {
		goto fa
	}
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[270])))
	sU = m.Env.PyDict_SetItem(m, S, sT, l24)
	a = m.M
	if !(0 <= sU) {
		q = d
		r = V
		s = 418
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fa:
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[243])))
	bZ = Fn7536(m, sW)
	a = m.M
	if bZ == 0 {
		q = d
		r = V
		s = 419
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < j1 {
		goto bH
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j2
	if j2 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bH:
	if l25 == bZ {
		goto fb
	}
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[271])))
	sZ = m.Env.PyDict_SetItem(m, S, sY, l25)
	a = m.M
	if !(0 <= sZ) {
		q = d
		r = V
		s = 420
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fb:
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[243])))
	b0 = Fn7536(m, s1)
	a = m.M
	if b0 == 0 {
		q = d
		r = V
		s = 421
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < j3 {
		goto bI
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = j4
	if j4 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bI:
	if l26 == b0 {
		goto fc
	}
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[272])))
	s4 = m.Env.PyDict_SetItem(m, S, s3, l26)
	a = m.M
	if !(0 <= s4) {
		q = d
		r = V
		s = 422
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fc:
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[243])))
	b1 = Fn7536(m, s6)
	a = m.M
	if b1 == 0 {
		q = d
		r = V
		s = 423
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < j5 {
		goto bJ
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = j6
	if j6 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bJ:
	if l27 == b1 {
		goto fd
	}
	s7 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[273])))
	s9 = m.Env.PyDict_SetItem(m, S, s8, l27)
	a = m.M
	if !(0 <= s9) {
		q = d
		r = V
		s = 424
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fd:
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[243])))
	b2 = Fn7536(m, tb)
	a = m.M
	if b2 == 0 {
		q = d
		r = V
		s = 425
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < j7 {
		goto bK
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = j8
	if j8 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bK:
	if l28 == b2 {
		goto fe
	}
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[274])))
	te = m.Env.PyDict_SetItem(m, S, td, l28)
	a = m.M
	if !(0 <= te) {
		q = d
		r = V
		s = 426
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fe:
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[243])))
	b3 = Fn7536(m, tg)
	a = m.M
	if b3 == 0 {
		q = d
		r = V
		s = 427
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < j9 {
		goto bL
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ka
	if ka != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bL:
	if l29 == b3 {
		goto ff
	}
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[275])))
	tj = m.Env.PyDict_SetItem(m, S, ti, l29)
	a = m.M
	if !(0 <= tj) {
		q = d
		r = V
		s = 428
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
ff:
	tk = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[243])))
	b4 = Fn7536(m, tl)
	a = m.M
	if b4 == 0 {
		q = d
		r = V
		s = 429
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < kb {
		goto bM
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = kc
	if kc != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bM:
	if l30 == b4 {
		goto fg
	}
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[276])))
	to = m.Env.PyDict_SetItem(m, S, tn, l30)
	a = m.M
	if !(0 <= to) {
		q = d
		r = V
		s = 430
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fg:
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[243])))
	b5 = Fn7536(m, tq)
	a = m.M
	if b5 == 0 {
		q = d
		r = V
		s = 431
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < kd {
		goto bN
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ke
	if ke != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bN:
	if l31 == b5 {
		goto fh
	}
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[277])))
	tt = m.Env.PyDict_SetItem(m, S, ts, l31)
	a = m.M
	if !(0 <= tt) {
		q = d
		r = V
		s = 432
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fh:
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[243])))
	b6 = Fn7536(m, tv)
	a = m.M
	if b6 == 0 {
		q = d
		r = V
		s = 433
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kf {
		goto bO
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = kg
	if kg != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bO:
	if l32 == b6 {
		goto fi
	}
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[278])))
	ty = m.Env.PyDict_SetItem(m, S, tx, l32)
	a = m.M
	if !(0 <= ty) {
		q = d
		r = V
		s = 434
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fi:
	tz = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[243])))
	b7 = Fn7536(m, tA)
	a = m.M
	if b7 == 0 {
		q = d
		r = V
		s = 435
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kh {
		goto bP
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ki
	if ki != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bP:
	if l33 == b7 {
		goto fj
	}
	tB = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[279])))
	tD = m.Env.PyDict_SetItem(m, S, tC, l33)
	a = m.M
	if !(0 <= tD) {
		q = d
		r = V
		s = 436
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fj:
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[243])))
	b8 = Fn7536(m, tF)
	a = m.M
	if b8 == 0 {
		q = d
		r = V
		s = 437
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kj {
		goto bQ
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kk
	if kk != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bQ:
	if l34 == b8 {
		goto fk
	}
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[280])))
	tI = m.Env.PyDict_SetItem(m, S, tH, l34)
	a = m.M
	if !(0 <= tI) {
		q = d
		r = V
		s = 438
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fk:
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[243])))
	b9 = Fn7536(m, tK)
	a = m.M
	if b9 == 0 {
		q = d
		r = V
		s = 439
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kl {
		goto bR
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = km
	if km != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bR:
	if l35 == b9 {
		goto fl
	}
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[281])))
	tN = m.Env.PyDict_SetItem(m, S, tM, l35)
	a = m.M
	if !(0 <= tN) {
		q = d
		r = V
		s = 440
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fl:
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[243])))
	ca = Fn7536(m, tP)
	a = m.M
	if ca == 0 {
		q = d
		r = V
		s = 441
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kn {
		goto bS
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ko
	if ko != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bS:
	if l36 == ca {
		goto fm
	}
	tQ = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[282])))
	tS = m.Env.PyDict_SetItem(m, S, tR, l36)
	a = m.M
	if !(0 <= tS) {
		q = d
		r = V
		s = 442
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fm:
	tT = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[243])))
	cb = Fn7536(m, tU)
	a = m.M
	if cb == 0 {
		q = d
		r = V
		s = 443
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kp {
		goto bT
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kq
	if kq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bT:
	if l37 == cb {
		goto fn
	}
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[283])))
	tX = m.Env.PyDict_SetItem(m, S, tW, l37)
	a = m.M
	if !(0 <= tX) {
		q = d
		r = V
		s = 444
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
fn:
	tY = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if tY == 0 {
		goto fo
	}
	kr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kr {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kr + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	tZ = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[284])))
	ks = 0
	kt = m.Env.PyObject_VectorcallMethod(m, t0, c, int32(-2147483646), ks)
	a = m.M
	Fn7518(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ks
	if kt != 0 {
		ah = kt
		goto bU
	}
	q = d
	r = V
	s = 445
	n = c
	t = b
	u = S
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = ac
	Q = ad
	goto a
bU:
	t1 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[285])))
	t2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(t2)+76))
	if kw == 0 {
		goto fq
	}
	t3 = m.T0[kw].(func(*base.Module, int32, int32, int32) int32)(m, l0, kv, ah)
	a = m.M
	kx = t3
fr:
	if 0 <= kx {
		goto fs
	}
	aU = ah
	cM = d
	cN = V
	cO = 445
	cP = 0
	cQ = S
	cR = k
	cS = e
	cT = b
	cU = f
	cV = h
	cW = g
	cX = j
	cY = i
	cZ = l
	c0 = o
	c1 = p
	c2 = R
	c3 = T
	c4 = U
	c5 = W
	c6 = Y
	c7 = aa
	c8 = Z
	c9 = X
	da = ab
	db = ac
	dc = ad
	goto h
fo:
	ku = m.Env.PyList_New(m, int32(0))
	a = m.M
	if ku != 0 {
		ah = ku
		goto bU
	}
	q = d
	r = V
	s = 445
	n = c
	t = b
	u = S
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = ac
	Q = ad
	goto a
fq:
	t4 = m.Env.PyObject_SetAttr(m, l0, kv, ah)
	a = m.M
	kx = t4
	goto fr
fs:
	ky = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ky {
		goto bV
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kz
	if kz != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bV:
	t5 = *(*int32)(unsafe.Add(a, uint32(l38)+8))
	if t5 == 0 {
		goto n
	}
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag != 0 {
		goto ft
	}
	d4 = 0
	d6 = d4
	d7 = d4
	d8 = d4
	goto ab
n:
	ai = m.Env.PySet_New(m, int32(0))
	a = m.M
	if ai != 0 {
		goto fu
	}
	q = d
	r = V
	s = 452
	n = c
	t = b
	u = S
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = ac
	Q = ad
	goto a
ft:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	t6 = m.Env.PyDict_Size(m, l38)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(l38)))
	if 1073741823 < kA {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(l38))) = kA + 1
fv:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d5
	cc = d5
	cd = d5
bW:
	kB = 1
	t7 = Fn7693(m, l38, t6, c, c+12, c+8, kB)
	a = m.M
	switch t7 + kB {
	case 0:
		d6 = cc
		d7 = cd
		d8 = l38
		goto ab
	case 1:
		goto fw
	default:
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn7518(m, cd)
	a = m.M
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = kC
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn7518(m, cc)
	a = m.M
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[243])))
	aT = Fn7536(m, t9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	if aT == kC {
		goto by
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kD {
		goto bX
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kE
	if kE != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if ce == aT {
		cc = ce
		cd = cK
		goto bW
	}
	ua = m.Env.PyDict_SetItem(m, ag, cK, ce)
	a = m.M
	if ua == 0 {
		cc = ce
		cd = cK
		goto bW
	}
	goto by
fw:
	kF = *(*int32)(unsafe.Add(a, uint32(l38)))
	if 1073741823 < kF {
		goto bY
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(l38))) = kG
	if kG != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, l38)
	a = m.M
bY:
	Fn7518(m, cd)
	a = m.M
	Fn7518(m, cc)
	a = m.M
	cL = Fn7694(m, b, ag)
	a = m.M
	if cL == 0 {
		aU = ag
		cM = d
		cN = V
		cO = 449
		cP = 0
		cQ = S
		cR = k
		cS = e
		cT = b
		cU = f
		cV = h
		cW = g
		cX = j
		cY = i
		cZ = l
		c0 = o
		c1 = p
		c2 = R
		c3 = T
		c4 = U
		c5 = W
		c6 = Y
		c7 = aa
		c8 = Z
		c9 = X
		da = ab
		db = ac
		dc = ad
		goto h
	}
	kH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kH {
		goto bZ
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kI
	if kI != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bZ:
	kJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kJ {
		goto n
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kK
	if kK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	goto n
fu:
	ub = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[286])))
	uc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(uc)+76))
	if kM == 0 {
		goto fx
	}
	ud = m.T0[kM].(func(*base.Module, int32, int32, int32) int32)(m, l0, kL, ai)
	a = m.M
	kN = ud
fy:
	if 0 <= kN {
		goto fz
	}
	aV = d
	aW = V
	aX = 452
	aY = ai
	aZ = b
	a0 = S
	a1 = k
	a2 = e
	a3 = f
	a4 = h
	a5 = g
	a6 = j
	a7 = i
	a8 = l
	a9 = o
	ba = p
	bb = R
	bc = T
	bd = U
	be = W
	bf = Y
	bg = aa
	bh = Z
	bi = X
	bj = ab
	bk = ac
	bl = ad
	goto g
fx:
	ue = m.Env.PyObject_SetAttr(m, l0, kL, ai)
	a = m.M
	kN = ue
	goto fy
fz:
	kO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kO {
		goto b0
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kP
	if kP != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
b0:
	uf = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[287])))
	ug = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(ug)+76))
	if kR == 0 {
		goto fA
	}
	uh = m.G22
	ui = m.T0[kR].(func(*base.Module, int32, int32, int32) int32)(m, l0, kQ, uh)
	a = m.M
	kS = ui
fB:
	if 0 <= kS {
		goto fC
	}
	q = d
	r = V
	s = 454
	n = c
	t = b
	u = S
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = ac
	Q = ad
	goto a
fA:
	uj = m.G22
	uk = m.Env.PyObject_SetAttr(m, l0, kQ, uj)
	a = m.M
	kS = uk
	goto fB
fC:
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[246])))
	aj = Fn7536(m, um)
	a = m.M
	if aj == 0 {
		q = d
		r = V
		s = 455
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	un = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[288])))
	uo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(uo)+76))
	if kU == 0 {
		goto fD
	}
	up = m.T0[kU].(func(*base.Module, int32, int32, int32) int32)(m, l0, kT, aj)
	a = m.M
	kV = up
fE:
	if 0 <= kV {
		goto fF
	}
	aV = d
	aW = V
	aX = 455
	aY = aj
	aZ = b
	a0 = S
	a1 = k
	a2 = e
	a3 = f
	a4 = h
	a5 = g
	a6 = j
	a7 = i
	a8 = l
	a9 = o
	ba = p
	bb = R
	bc = T
	bd = U
	be = W
	bf = Y
	bg = aa
	bh = Z
	bi = X
	bj = ab
	bk = ac
	bl = ad
	goto g
fD:
	uq = m.Env.PyObject_SetAttr(m, l0, kT, aj)
	a = m.M
	kV = uq
	goto fE
fF:
	kW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kW {
		goto b1
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kX
	if kX != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
b1:
	ur = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[246])))
	ak = Fn7536(m, us)
	a = m.M
	if ak == 0 {
		q = d
		r = V
		s = 456
		n = c
		t = b
		u = S
		v = k
		w = e
		x = f
		y = h
		z = g
		A = j
		B = i
		C = l
		D = o
		E = p
		F = R
		G = T
		H = U
		I = W
		J = Y
		K = aa
		L = Z
		N = X
		O = ab
		P = ac
		Q = ad
		goto a
	}
	ut = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[289])))
	uu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(uu)+76))
	if kZ == 0 {
		goto fG
	}
	uv = m.T0[kZ].(func(*base.Module, int32, int32, int32) int32)(m, l0, kY, ak)
	a = m.M
	k0 = uv
fH:
	if 0 <= k0 {
		goto fI
	}
	aV = d
	aW = V
	aX = 456
	aY = ak
	aZ = b
	a0 = S
	a1 = k
	a2 = e
	a3 = f
	a4 = h
	a5 = g
	a6 = j
	a7 = i
	a8 = l
	a9 = o
	ba = p
	bb = R
	bc = T
	bd = U
	be = W
	bf = Y
	bg = aa
	bh = Z
	bi = X
	bj = ab
	bk = ac
	bl = ad
	goto g
fG:
	uw = m.Env.PyObject_SetAttr(m, l0, kY, ak)
	a = m.M
	k0 = uw
	goto fH
fI:
	k1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < k1 {
		goto b2
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = k2
	if k2 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b2:
	ux = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[290])))
	uy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(uy)+76))
	if k4 == 0 {
		goto fJ
	}
	uz = m.G21
	uA = m.T0[k4].(func(*base.Module, int32, int32, int32) int32)(m, l0, k3, uz)
	a = m.M
	k5 = uA
fK:
	if 0 <= k5 {
		goto fL
	}
	q = d
	r = V
	s = 460
	n = c
	t = b
	u = S
	v = k
	w = e
	x = f
	y = h
	z = g
	A = j
	B = i
	C = l
	D = o
	E = p
	F = R
	G = T
	H = U
	I = W
	J = Y
	K = aa
	L = Z
	N = X
	O = ab
	P = ac
	Q = ad
	goto a
fJ:
	uB = m.G21
	uC = m.Env.PyObject_SetAttr(m, l0, k3, uB)
	a = m.M
	k5 = uC
	goto fK
fL:
	k6 = m.G5
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < k7 {
		fh = k6
		ci = d
		cj = V
		fi = c
		bm = b
		bn = S
		bo = k
		ck = e
		cl = f
		cm = h
		cn = g
		co = j
		cp = i
		cq = l
		cr = o
		cs = p
		ct = R
		cu = T
		cv = U
		cw = W
		cx = Y
		cy = aa
		cz = Z
		cA = X
		cB = ab
		cC = ac
		cD = ad
		goto ai
	}
	k8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k8))) = k7 + 1
	fh = k8
	ci = d
	cj = V
	fi = c
	bm = b
	bn = S
	bo = k
	ck = e
	cl = f
	cm = h
	cn = g
	co = j
	cp = i
	cq = l
	cr = o
	cs = p
	ct = R
	cu = T
	cv = U
	cw = W
	cx = Y
	cy = aa
	cz = Z
	cA = X
	cB = ab
	cC = ac
	cD = ad
	goto ai
}
