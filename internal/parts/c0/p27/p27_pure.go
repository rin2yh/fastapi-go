//go:build !arm64 && !amd64

package p27

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p26"
	"unsafe"
)

func Fn786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	nT = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[0])))
	eh = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[3])))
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
	dc = Fn404(m, bZ, fG, fF)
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
	n6 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[0])))
	ek = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[1])))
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
	az = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[2])))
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
	Fn393(m, f5+82178, 3843, f5+1936)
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
	Fn393(m, nn+82178, nl, nn+1936)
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
	fA = Fn415(m, eh)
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
	fR = Fn415(m, ek)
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
	Fn393(m, ng+82178, dZ, ng+1936)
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
	Fn393(m, m8+82178, dR, m8+1936)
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
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[4])))
	mh = Fn788(m, b+44, tg)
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
	jg = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[5])))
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
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[6])))
	jj = Fn407(m, aC, q2)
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
	jn = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[7])))
	if jm == q3 {
		goto cr
	}
	q5 = m.G28
	if jm != q5 {
		goto cs
	}
cr:
	q6 = Fn787(m, e, jn)
	a = m.M
	af = q6
ct:
	if af == 0 {
		goto aJ
	}
	q8 = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[8])))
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
	q9 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q9
	jw = 0
	ra = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[9])))
	jx = m.Env.PyObject_VectorcallMethod(m, ra, b+16, int32(-2147483645), jw)
	a = m.M
	Fn373(m, h)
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
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[10])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[11])))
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
	h9 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[12])))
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
	dh = Fn404(m, ca, hV, hW)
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
	om = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[0])))
	en = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[13])))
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
	gi = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[14])))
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
	f6 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[15])))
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
	gP = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[7])))
	if gO == oV {
		goto cV
	}
	oX = m.G28
	if gO != oX {
		goto cW
	}
cV:
	oY = Fn787(m, e, gP)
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
	gh = Fn415(m, en)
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
	J = Fn404(m, b2, gp, gq)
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
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[16])))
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
	gF = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[7])))
	if gE == oC {
		goto c8
	}
	oE = m.G28
	if gE != oE {
		goto c9
	}
c8:
	oF = Fn787(m, e, gF)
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
	gG = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[4])))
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
	gN = Fn428(m, oU)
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
	hd = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[7])))
	if hc == pj {
		goto dr
	}
	pl = m.G28
	if hc != pl {
		goto ds
	}
dr:
	pm = Fn787(m, e, hd)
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
	et = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[17])))
	gS = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < gS {
		gT = et
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = gS + 1
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[17])))
	gT = o3
dv:
	gU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gT
	o4 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[18])))
	gV = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < gV {
		gW = eu
		gX = gU
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = gV + 1
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[18])))
	o7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gW = o6
	gX = o7
dw:
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = gW
	o8 = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[19])))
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
		pe = Fn539(m, s, K)
		a = m.M
		Z = pe
		goto bb
	}
dB:
	pf = Fn540(m, s, K)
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
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[7])))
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
	he = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[4])))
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
	hl = Fn428(m, pB)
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
	pC = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[0])))
	ex = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[20])))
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
	hs = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[14])))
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
	hr = Fn415(m, ex)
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
	hu = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[21])))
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
	hw = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[5])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[22])))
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
	ic = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[23])))
	if ib == qa {
		goto d7
	}
	qc = m.G28
	if ib != qc {
		goto d8
	}
d7:
	qd = Fn787(m, e, ic)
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
	ie = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[7])))
	if id == qg {
		goto eb
	}
	qi = m.G28
	if id != qi {
		goto ec
	}
eb:
	qj = Fn787(m, e, ie)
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
	ig = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[24])))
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
	iu = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[7])))
	if it == qw {
		goto ej
	}
	qy = m.G28
	if it != qy {
		goto ek
	}
ej:
	qz = Fn787(m, e, iu)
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
	iv = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[8])))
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
	iI = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[7])))
	if iH == qE {
		goto ew
	}
	qG = m.G28
	if iH != qG {
		goto ex
	}
ew:
	qH = Fn787(m, e, iI)
	a = m.M
	ad = qH
ey:
	iJ = 3869
	if ad == 0 {
		ce = iJ
		goto m
	}
	qJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[25])))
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
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc
	iC = 0
	dj = m.Env.PyObject_VectorcallMethod(m, qD, b+16, int32(-2147483645), iC)
	a = m.M
	Fn373(m, g)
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
	iQ = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[21])))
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
	iW = Fn680(m, bt, d)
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
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[10])))
	dk = m.Env.PyObject_VectorcallMethod(m, qP, b+16, int32(-2147483645), i2)
	a = m.M
	Fn373(m, g)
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
	jF = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[26])))
	if jE == rf {
		goto eK
	}
	rh = m.G28
	if jE != rh {
		goto eL
	}
eK:
	ri = Fn787(m, e, jF)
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
	jL = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[14])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[6])))
	jS = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < jS {
		j = eK
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = jS + 1
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[6])))
	j = ry
bt:
	rD = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[5])))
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
	jT = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[14])))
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
	jX = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[21])))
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
	i = Fn630(m, ag, bw)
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
	j8 = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[7])))
	if j7 == rL {
		goto e0
	}
	rN = m.G28
	if j7 != rN {
		goto e1
	}
e0:
	rO = Fn787(m, e, j8)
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
	j9 = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[24])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[11])))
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
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[6])))
	kU = Fn405(m, n, su)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = kR + 69567
	sp = m.G27
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_Format(m, sq, kR+11032, b)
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
	eQ = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[11])))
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
	ki = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[7])))
	if kh == rS {
		goto fn
	}
	rU = m.G28
	if kh != rU {
		goto fo
	}
fn:
	rV = Fn787(m, e, ki)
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
	kj = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[8])))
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
	kr = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[7])))
	if kq == rY {
		goto fw
	}
	r0 = m.G28
	if kq != r0 {
		goto fx
	}
fw:
	r1 = Fn787(m, e, kr)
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
	ks = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[25])))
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
	ky = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[5])))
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
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[6])))
	kB = Fn563(m, aE, r9)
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
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[27])))
	kF = Fn407(m, i, sb)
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
	eN = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[11])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[28])))
	kV = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < kV {
		aF = eS
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = kV + 1
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[28])))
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
	dy = Fn399(m, i, n, lK)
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
	k9 = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[21])))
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
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[28])))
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
	kY = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[21])))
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
	dt = Fn595(m, bz, aG, k1)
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
	lf = Fn407(m, n, bA)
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
	du = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[21])))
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
	li = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[21])))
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
	bC = Fn631(m, n, bB, 0)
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
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[28])))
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
	eU = Fn595(m, E, bD, eT)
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
	eV = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[29])))
	lw = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < lw {
		N = eV
		O = eU
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = lw + 1
	sT = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[29])))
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
	o = Fn632(m, aJ, aK, aK, aK, b+40, aK, aK, aK)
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
	eW = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[28])))
	lD = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < lD {
		am = eW
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = lD + 1
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[28])))
	am = s3
r:
	s4 = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[21])))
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
	lH = Fn632(m, aM, aN, aN, b+40, aN, aN, aN, aN)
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
	s8 = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[0])))
	eY = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[30])))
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
	lV = Fn404(m, cg, lT, lU)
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
	lO = Fn415(m, eY)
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
	th = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[0])))
	fh = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[31])))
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
	mu = Fn404(m, cn, ms, mt)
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
	mn = Fn415(m, fh)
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
func Fn986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn1614(m *base.Module, l0 int32) int32 {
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
	di = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[32]))) = l0
	bV = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[33]))) = bV
	cf = 0
	if bV != 0 {
		goto bg
	}
	b = cf
	c = 1
a:
	qv = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[32])))
	if je == 0 {
		goto bh
	}
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[33])))
	if b^1|base.B2i32(qx == 0) != 0 {
		ce = je
		goto bi
	}
	dg = m.G1
	Fn1639(m, dg+6984, c, dg+787)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[32])))
	if jf == 0 {
		goto f
	}
	ce = jf
bi:
	qy = m.G1
	*(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[32]))) = 0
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
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[32])))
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
	m.Env.PyErr_SetString(m, jn, jl+93143)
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
	dn = m.Env.PyImport_AddModuleRef(m, dm+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[34]))) = dn
	if dn == 0 {
		b = cf
		c = 1
		goto a
	}
	do = m.G1
	dp = m.Env.PyImport_AddModuleRef(m, do+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[35]))) = dp
	if dp == 0 {
		b = cf
		c = 1
		goto a
	}
	dq = 0
	cg = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[32])))
	jp = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[34])))
	jq = m.Env.PyObject_SetAttrString(m, jo, cg+83040, jp)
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
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ci + 6989
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ci + 50801
	ds = i + 48
	js = m.Env.PyOS_snprintf(m, ds, int32(200), ci+74492, i+dr)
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
	*(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[36]))) = dv
	if dv == 0 {
		b = du
		c = 1
		goto a
	}
	dw = 0
	dx = m.G1
	dy = m.Env.PyBytes_FromStringAndSize(m, dx+98896, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[37]))) = dy
	if dy == 0 {
		b = dw
		c = 1
		goto a
	}
	dz = 0
	dA = m.G1
	dB = m.Env.PyUnicode_FromStringAndSize(m, dA+98896, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[38]))) = dB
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
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(jv+254000+cl))))
	aY = dD
	bW = jw | 65280
	aC = cl + 1
bo:
	if bW&1 == 0 {
		goto bp
	}
	jx = m.G1
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(jx+254000+aC))))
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
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(jC+252576+b0))))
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
	dG = jz + 254000 + aC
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
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(jA+254000+aC+2))))
	cn = aC + 3
	bX = jB
	co = bf<<7&16256 + cm
	goto x
bs:
	qs = m.G1
	qt = m.G6
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	m.Env.PyErr_SetString(m, qu, qs+73750)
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
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(dO+253888+b3+112))))
	dP = jG & 1023
	dQ = m.Env.PyBytes_FromStringAndSize(m, be+ct, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO+785300+b3+1812))) = dQ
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
	*(*int32)(unsafe.Add(a, uint32(jF+785300+b0+392))) = b2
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
	jI = *(*int32)(unsafe.Add(a, uint32(jH+785300+cw)))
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
	*(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[39]))) = dX
	if dX == aZ {
		b = aZ
		c = cx
		goto a
	}
	jL = m.G1
	dY = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[40]))) = dY
	if dY == 0 {
		b = aZ
		c = cx
		goto a
	}
	cy = 1
	jM = m.G1
	dZ = m.Env.PyLong_FromLong(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[41]))) = dZ
	if dZ == 0 {
		b = aZ
		c = cy
		goto a
	}
	jN = m.G1
	d0 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[42]))) = d0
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
	d3 = Fn1615(m, 0, d2+634704, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[43]))) = d3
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
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[43])))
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
	jU = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[43])))
	d7 = Fn1615(m, jU, cz+634792, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[44]))) = d7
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
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[45])))
	if jX == 0 {
		goto bI
	}
	cA = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[32])))
	jZ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[46])))
	j0 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[47])))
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
	j3 = m.Env.PyDict_GetItemString(m, cB, j2+6989)
	a = m.M
	if j3 != 0 {
		goto bJ
	}
	d8 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[32])))
	j5 = m.Env.PyDict_SetItemString(m, cB, d8+6989, j4)
	a = m.M
	if j5 < 0 {
		goto d
	}
bJ:
	j6 = Fn1616(m)
	a = m.M
	if j6 < 0 {
		goto d
	}
	j7 = Fn1617(m)
	a = m.M
	if j7 < 0 {
		goto d
	}
	j8 = Fn1618(m)
	a = m.M
	if j8 < 0 {
		goto d
	}
	j9 = Fn1619(m)
	a = m.M
	if j9 < 0 {
		goto d
	}
	ka = Fn1620(m)
	a = m.M
	if ka < 0 {
		goto d
	}
	kb = Fn1621(m)
	a = m.M
	if kb < 0 {
		goto d
	}
	kc = Fn1622(m)
	a = m.M
	if kc < 0 {
		goto d
	}
	kd = Fn1623(m)
	a = m.M
	if kd < 0 {
		goto d
	}
	ke = Fn1624(m)
	a = m.M
	if ke < 0 {
		goto d
	}
	kf = Fn1625(m)
	a = m.M
	if kf < 0 {
		goto d
	}
	kg = Fn1626(m)
	a = m.M
	if kg < 0 {
		goto d
	}
	kh = Fn1627(m)
	a = m.M
	if kh < 0 {
		goto d
	}
	d9 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[49])))
	a0 = Fn1628(m, kj, i+48, 1)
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
	kk = Fn1629(m, a0)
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
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[50])))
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
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[51])))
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
	kt = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[52])))
	ku = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[40])))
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
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[53])))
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
	kA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[54])))
	kB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[55])))
	kC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[33])))
	kD = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[56])))
	Z = Fn1630(m, bi+634320, b4, kA, b4, kB, kC, kD)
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
	cC = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[57])))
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
	kG = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[33])))
	kH = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[54])))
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
	kJ = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[58])))
	kK = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[55])))
	kL = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[33])))
	kM = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[59])))
	aD = Fn1630(m, bk+634336, cD, kJ, cD, kK, kL, kM)
	a = m.M
	if aD == 0 {
		b = 1
		c = 51
		goto a
	}
	kN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	en = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[33])))
	kP = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[58])))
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
	kR = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[60])))
	kS = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[55])))
	kT = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[33])))
	kU = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[61])))
	aE = Fn1630(m, bl+634352, cE, kR, cE, kS, kT, kU)
	a = m.M
	if aE == 0 {
		b = 1
		c = 67
		goto a
	}
	kV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	eq = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[33])))
	kX = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[60])))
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
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[62])))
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
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[63])))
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
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[64])))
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
	lb = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[65])))
	lc = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[55])))
	ld = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[33])))
	le = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[66])))
	aa = Fn1630(m, bm+634368, cF, lb, cF, lc, ld, le)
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
	cG = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[67])))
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
	lh = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[33])))
	li = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[65])))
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
	lk = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[68])))
	ll = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[55])))
	lm = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[33])))
	ln = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[69])))
	aF = Fn1630(m, bo+634384, cH, lk, cH, ll, lm, ln)
	a = m.M
	if aF == 0 {
		b = 1
		c = 229
		goto a
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	eB = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[33])))
	lq = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[68])))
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
	ls = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[70])))
	lt = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[55])))
	lu = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[33])))
	lv = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[71])))
	aG = Fn1630(m, bp+634400, cI, ls, cI, lt, lu, lv)
	a = m.M
	if aG == 0 {
		b = 1
		c = 246
		goto a
	}
	lw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	eE = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[33])))
	ly = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[70])))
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
	lA = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[72])))
	lB = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[55])))
	lC = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[33])))
	lD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[73])))
	ak = Fn1630(m, bq+634416, eH, lA, eH, lB, lC, lD)
	a = m.M
	if ak == 0 {
		b = 1
		c = 281
		goto a
	}
	lE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	lF = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(ak)+64)) = cJ
	eI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eI {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eI + 1
bN:
	eJ = 0
	eK = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[33])))
	lH = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[72])))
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
	lJ = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[75])))
	lK = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[55])))
	lL = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[33])))
	lM = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[76])))
	aH = Fn1630(m, br+634432, cK, lJ, cK, lK, lL, lM)
	a = m.M
	if aH == 0 {
		b = 1
		c = 304
		goto a
	}
	lN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	eN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[33])))
	lP = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[75])))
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
	lR = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[77])))
	lS = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[55])))
	lT = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[33])))
	lU = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[78])))
	aI = Fn1630(m, bs+634448, cL, lR, cL, lS, lT, lU)
	a = m.M
	if aI == 0 {
		b = 1
		c = 316
		goto a
	}
	lV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	eQ = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[33])))
	lX = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[77])))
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
	lZ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[79])))
	l1 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[55])))
	l2 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[33])))
	l3 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[80])))
	al = Fn1630(m, bt+634464, eT, lZ, eT, l1, l2, l3)
	a = m.M
	if al == 0 {
		b = 1
		c = 330
		goto a
	}
	l4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	l5 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(al)+64)) = cM
	eU = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eU {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = eU + 1
bO:
	eV = 0
	eW = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[33])))
	l7 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[79])))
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
	l9 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[33])))
	ma = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[82])))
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
	md = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[83])))
	me = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[55])))
	mf = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[33])))
	mg = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[84])))
	am = Fn1630(m, bu+634480, e0, md, e0, me, mf, mg)
	a = m.M
	if am == 0 {
		b = 1
		c = 355
		goto a
	}
	mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	mi = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = cN
	e1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < e1 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = e1 + 1
bP:
	e2 = 0
	e3 = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[33])))
	mk = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[83])))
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
	mm = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[86])))
	mn = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[55])))
	mo = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[33])))
	mp = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[87])))
	aJ = Fn1630(m, bv+634496, cO, mm, cO, mn, mo, mp)
	a = m.M
	if aJ == 0 {
		b = 1
		c = 374
		goto a
	}
	mq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	e6 = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[33])))
	ms = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[86])))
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
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[88])))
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
	my = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[89])))
	mz = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[55])))
	mA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[33])))
	mB = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[90])))
	an = Fn1630(m, bw+634512, b6, my, b6, mz, mA, mB)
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
	mD = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[33])))
	mE = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[89])))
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
	mG = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[91])))
	mH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[55])))
	mI = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[33])))
	mJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[92])))
	aK = Fn1630(m, by+634528, cP, mG, cP, mH, mI, mJ)
	a = m.M
	if aK == 0 {
		b = 1
		c = 422
		goto a
	}
	mK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	ff = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[33])))
	mM = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[91])))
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
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[93])))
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
	mS = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[94])))
	mT = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[55])))
	mU = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[33])))
	mV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[95])))
	ao = Fn1630(m, bz+634544, cQ, mS, cQ, mT, mU, mV)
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
	mX = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[33])))
	mY = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[94])))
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
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[96])))
	B = Fn1631(m, m1)
	a = m.M
	if B == 0 {
		b = 1
		c = 518
		goto a
	}
	cR = 518
	O = Fn1632(m, B)
	a = m.M
	if O == 0 {
		aw = cR
		ax = B
		ay = b7
		goto g
	}
	cS = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[97])))
	m2 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[55])))
	m3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[98])))
	o = Fn1633(m, O, B, fn, fn, m2, m3)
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
	fo = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[96])))
	if B == fo {
		goto bQ
	}
	fp = 0
	m5 = m.G1
	m6 = m.Env.PyDict_SetItemString(m, o, m5+83216, fo)
	a = m.M
	if m6 < fp {
		dd = fp
		goto n
	}
bQ:
	cT = 0
	bB = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[99])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[55])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[33])))
	na = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[100])))
	ap = Fn1630(m, bB+634560, cT, m7, cT, m8, m9, na)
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
	fq = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[101])))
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
	nh = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[102])))
	ni = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[55])))
	nj = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[33])))
	nk = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[103])))
	aq = Fn1630(m, bC+634576, cU, nh, cU, ni, nj, nk)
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
	fu = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[104])))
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
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[97])))
	aL = Fn1634(m, O, ns, B, o)
	a = m.M
	if aL == 0 {
		dd = 0
		goto n
	}
	nt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	fy = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[33])))
	nv = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[97])))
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
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[97])))
	a1 = Fn1635(m, ny)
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
	C = Fn1631(m, p)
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
	P = Fn1632(m, C)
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
	fN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[105])))
	nz = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[55])))
	nA = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[106])))
	G = Fn1633(m, P, C, fN, fN, nz, nA)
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
	nC = m.Env.PyDict_SetItemString(m, G, nB+83216, p)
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
	nD = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[107])))
	nE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[55])))
	nF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[33])))
	nG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[108])))
	ar = Fn1630(m, bD+634592, fQ, nD, fQ, nE, nF, nG)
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
	fR = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[104])))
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
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[105])))
	aM = Fn1634(m, P, nO, C, G)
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
	nQ = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[33])))
	nR = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[105])))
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
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[109])))
	a2 = Fn1635(m, nU)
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
	I = Fn1631(m, q)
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
	U = Fn1632(m, I)
	a = m.M
	if U == 0 {
		da = b9
		db = q
		dc = I
		goto o
	}
	cX = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[110])))
	nV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[55])))
	nW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[111])))
	ad = Fn1633(m, U, I, ga, ga, nV, nW)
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
	nY = m.Env.PyDict_SetItemString(m, ad, nX+83216, q)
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
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[110])))
	aN = Fn1634(m, U, n0, I, ad)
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
	n2 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[33])))
	n3 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[110])))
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
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[110])))
	a3 = Fn1635(m, n6)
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
	D = Fn1631(m, r)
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
	Q = Fn1632(m, D)
	a = m.M
	if Q == 0 {
		j = gs
		k = D
		l = r
		n = 0
		goto c
	}
	cY = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[112])))
	n7 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[55])))
	n8 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[113])))
	R = Fn1633(m, Q, D, gt, gt, n7, n8)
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
	oa = m.Env.PyDict_SetItemString(m, R, n9+83216, r)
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
	ob = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[114])))
	oc = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[55])))
	od = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[33])))
	oe = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[115])))
	aO = Fn1630(m, bE+634608, 1, ob, cZ, oc, od, oe)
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
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[116])))
	oi = Fn1636(m, R, oh, aO)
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
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[112])))
	aP = Fn1634(m, Q, ok, D, R)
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
	om = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[33])))
	on = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[112])))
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
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[110])))
	a4 = Fn1635(m, oq)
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
	E = Fn1631(m, s)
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
	S = Fn1632(m, E)
	a = m.M
	if S == 0 {
		da = bF
		db = E
		dc = s
		goto o
	}
	c0 = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[117])))
	or = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[55])))
	os = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[118])))
	T = Fn1633(m, S, E, gQ, gQ, or, os)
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
	ou = m.Env.PyDict_SetItemString(m, T, ot+83216, s)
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
	ov = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[119])))
	ow = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[55])))
	ox = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[33])))
	oy = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[120])))
	as = Fn1630(m, bG+634624, 1, ov, gT, ow, ox, oy)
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
	c1 = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = c1
	gU = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gU {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = gU + 1
b8:
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[116])))
	oD = Fn1636(m, T, oC, as)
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
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[117])))
	aQ = Fn1634(m, S, oF, E, T)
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
	oH = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[33])))
	oI = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[117])))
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
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[122])))
	a6 = Fn1635(m, oL)
	a = m.M
	if a6 == 0 {
		b = a5
		c = 627
		goto a
	}
	ca = 0
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[123])))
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
	oO = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[124])))
	oP = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[55])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[33])))
	oR = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[125])))
	aR = Fn1630(m, bH+634640, c2, oO, c2, oP, oQ, oR)
	a = m.M
	if aR != 0 {
		goto b9
	}
	b = a5
	c = 631
	goto a
m:
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[126])))
	a8 = Fn1635(m, ph)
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
	oT = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[33])))
	oU = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[124])))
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
	oW = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[127])))
	oX = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[55])))
	oY = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[33])))
	oZ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[128])))
	aS = Fn1630(m, bI+634656, c3, oW, c3, oX, oY, oZ)
	a = m.M
	if aS == 0 {
		b = a5
		c = 635
		goto a
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	hc = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[33])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[127])))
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
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[124])))
	a7 = Fn1635(m, o5)
	a = m.M
	if a7 == 0 {
		b = a5
		c = 638
		goto a
	}
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[127])))
	bJ = Fn1635(m, o7)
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
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = a7
	at = Fn1637(m, o9, i+52, -2147483646, hf)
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
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[122])))
	au = Fn1635(m, pb)
	a = m.M
	if au == 0 {
		x = hk
		y = at
		z = 0
		goto e
	}
	pc = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[123])))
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
	J = Fn1631(m, t)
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
	V = Fn1632(m, J)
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
	hy = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[130])))
	pi = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[55])))
	pj = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[131])))
	ae = Fn1633(m, V, J, hy, hy, pi, pj)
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
	pl = m.Env.PyDict_SetItemString(m, ae, pk+83216, t)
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
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[130])))
	aT = Fn1634(m, V, pn, J, ae)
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
	pp = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[33])))
	pq = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[130])))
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
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[132])))
	a9 = Fn1635(m, pt)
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
	K = Fn1631(m, u)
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
	W = Fn1632(m, K)
	a = m.M
	if W == 0 {
		j = hQ
		k = K
		l = 0
		n = u
		goto c
	}
	c5 = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[133])))
	pu = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[55])))
	pv = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[131])))
	af = Fn1633(m, W, K, hR, hR, pu, pv)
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
	px = m.Env.PyDict_SetItemString(m, af, pw+83216, u)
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
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[133])))
	aU = Fn1634(m, W, pz, K, af)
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
	pB = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[33])))
	pC = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[133])))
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
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[132])))
	ba = Fn1635(m, pF)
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
	L = Fn1631(m, v)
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
	X = Fn1632(m, L)
	a = m.M
	if X == 0 {
		aw = bK
		ax = L
		ay = v
		goto g
	}
	c6 = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[134])))
	pG = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[55])))
	pH = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[131])))
	ag = Fn1633(m, X, L, ib, ib, pG, pH)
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
	pJ = m.Env.PyDict_SetItemString(m, ag, pI+83216, v)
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
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[134])))
	aV = Fn1634(m, X, pL, L, ag)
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
	pN = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[33])))
	pO = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[134])))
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
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[132])))
	bb = Fn1635(m, pR)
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
	N = Fn1631(m, w)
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
	Y = Fn1632(m, N)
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
	iu = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[135])))
	pS = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[55])))
	pT = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[131])))
	ah = Fn1633(m, Y, N, iu, iu, pS, pT)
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
	pV = m.Env.PyDict_SetItemString(m, ah, pU+83216, w)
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
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[135])))
	aW = Fn1634(m, Y, pX, N, ah)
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
	pZ = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[33])))
	p0 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[135])))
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
	p2 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[136])))
	p3 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[55])))
	p4 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[33])))
	p5 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[137])))
	aX = Fn1630(m, bM+634672, iG, p2, iG, p3, p4, p5)
	a = m.M
	if aX == 0 {
		b = bL
		c = 653
		goto a
	}
	p6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	iH = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[33])))
	p8 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[136])))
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
	qa = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[138])))
	qb = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[55])))
	qc = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[33])))
	qd = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[139])))
	av = Fn1630(m, bN+634688, iK, qa, iK, qb, qc, qd)
	a = m.M
	if av == 0 {
		b = bL
		c = 663
		goto a
	}
	qe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	qf = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(av)+64)) = c9
	iL = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < iL {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = iL + 1
cm:
	iM = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[33])))
	qh = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[138])))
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
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[46])))
	bc = Fn1635(m, qk)
	a = m.M
	if bc == 0 {
		b = bL
		c = 717
		goto a
	}
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[47])))
	iP = Fn1638(m, bc, qm)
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
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[138])))
	bO = Fn1635(m, qo)
	a = m.M
	if bO == 0 {
		b = bL
		c = iS
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 0
	cd = Fn1637(m, bO, i+52, -2147483648, 0)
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
	qp = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[33])))
	qq = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[140])))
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
	m.Env.PyErr_SetString(m, qC, qA+6984)
	a = m.M
	goto f
bj:
	ji = 0
	goto bk
}
func Fn2747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2598(m, b9)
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
	Fn2750(m)
	a = m.M
	Fn2586(m, mB+23588, bx, mB+1061)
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
	qb = m.G64
	a1 = *(*int32)(unsafe.Add(a, uint32(qb)))
	qc = m.G65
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
	Fn2586(m, j3+23540, av, j3+1061)
	a = m.M
	Fn2702(m, x, d+292, d+296, d+284)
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
	p6 = Fn2720(m)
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
	jF = 24710
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jE + jF
	p7 = m.G25
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = m.Env.PyErr_Format(m, p8, jE+49421, b+240)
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
	p2 = Fn2720(m)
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
	jz = 24710
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jy + jz
	p3 = m.G25
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = m.Env.PyErr_Format(m, p4, jy+49421, b+192)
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
	pY = Fn2720(m)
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
	jt = 24710
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = js + jt
	pZ = m.G25
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = m.Env.PyErr_Format(m, p0, js+49421, b+144)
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
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[141])))
	if oF == 0 {
		goto az
	}
	oG = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[142])))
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
	Fn2620(m, oM, cw, cw)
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
	hD = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[143])))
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
	oD = Fn2698(m, aW, 2, oC)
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
	gT = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[144])))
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
	gN = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[143])))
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
	n4 = Fn2698(m, aU, 1, n3)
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
	fX = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[145])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[143])))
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
	nv = Fn2698(m, aS, dH, nu)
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
	m.Env.PyErr_SetString(m, mL, mJ+64609)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[146])))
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
	e9 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[147])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[148])))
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
	m2 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[149])))
	m3 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[150])))
	m4 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[151])))
	m5 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[152])))
	bd = Fn2581(m, by+656060, dv, m2, c, m3, m4, m5)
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
	fg = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[148])))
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
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[153])))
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
	fp = Fn2749(m, l0, bz, b+300)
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
	nj = m.Env.PyErr_Format(m, ni, ng+98363, b+208)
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
	fF = 24710
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fE + fF
	nk = m.G25
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = m.Env.PyErr_Format(m, nl, fE+49421, b+224)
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
	fF = 98896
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
	np = Fn2723(m, no)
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
	nB = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[149])))
	nC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[150])))
	nD = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[151])))
	nE = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[154])))
	bf = Fn2581(m, bE+656076, dJ, nB, c, nC, nD, nE)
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
	f3 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[145])))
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
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[155])))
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
	gd = Fn2749(m, l0, bF, b+300)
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
	nS = m.Env.PyErr_Format(m, nR, nP+98363, b+160)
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
	gu = 24710
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gt + gu
	nT = m.G25
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, gt+49421, b+176)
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
	gu = 98896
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
	nY = Fn2723(m, nX)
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
	oa = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[149])))
	ob = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[150])))
	oc = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[151])))
	od = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[156])))
	bi = Fn2581(m, bO+656092, dT, oa, c, ob, oc, od)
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
	gZ = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[144])))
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
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[155])))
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
	g8 = Fn2749(m, l0, bP, b+300)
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
	or = m.Env.PyErr_Format(m, oq, oo+98363, b+112)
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
	ho = 24710
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hn + ho
	os = m.G25
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_Format(m, ot, hn+49421, b+128)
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
	ho = 98896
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
	ox = Fn2723(m, ow)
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
	hP = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[157])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[158])))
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
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[159])))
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
	h2 = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[142])))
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
	iX = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[159])))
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
	pU = Fn2720(m)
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
	ik = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[142])))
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
	pb = Fn2621(m, ig, pa)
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
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[160])))
	as = m.Env.PyObject_VectorcallMethod(m, pk, b+256, int32(-2147483647), cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = as
	Fn2564(m, bU)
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
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[161])))
	iv = 0
	bV = m.Env.PyObject_VectorcallMethod(m, pr, b+256, int32(-2147483646), iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bV
	Fn2564(m, cA)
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
	Fn2564(m, q)
	a = m.M
	Fn2564(m, p)
	a = m.M
	Fn2564(m, r)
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
	py = m.Env.PyErr_Format(m, px, pv+98363, b+64)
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
	iG = 24710
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iF + iG
	pz = m.G25
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_Format(m, pA, iF+49421, b+80)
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
	iG = 98896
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
	pE = Fn2723(m, pD)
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
	pP = m.Env.Py_EnterRecursiveCall(m, pO+15237)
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
	m.Env.PyErr_SetString(m, pT, pR+46857)
	a = m.M
	goto Z
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jg
	jj = m.G1
	if em != 0 {
		goto d0
	}
	jk = 24710
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jj + jk
	pV = m.G25
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = m.Env.PyErr_Format(m, pW, jj+49421, b+96)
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
	jk = 98896
	goto d1
b0:
	jt = 98896
	goto b1
bY:
	jz = 98896
	goto bZ
bW:
	jF = 98896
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
	qn = m.G71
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
	qp = Fn2743(m, a2, aM)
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
	Fn2586(m, kp+23540, av, kp+1061)
	a = m.M
	Fn2702(m, x, d+284, d+296, d+292)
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
	ks = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[143])))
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
	Fn2702(m, aG, d+276, d+272, d+268)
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
		*(*int32)(unsafe.Add(a, uint32(d))) = kv + 22754
		qC = m.G4
		qD = *(*int32)(unsafe.Add(a, uint32(qC)))
		qE = m.Env.PyErr_Format(m, qD, kv+98539, d)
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
	kx = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[162])))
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
	qM = Fn2719(m, a4, kH, d+288, kK, d+280, kG)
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
	kN = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[163])))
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
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[164])))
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = kZ + 74635
	qV = m.G27
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = m.Env.PyErr_Format(m, qW, kZ+11032, d+16)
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
	k1 = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[148])))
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
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k3 + 74635
	q2 = m.G27
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_Format(m, q3, k3+11032, d+32)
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
	k4 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[145])))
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
		*(*int32)(unsafe.Add(a, uint32(d)+48)) = k6 + 74635
		q9 = m.G27
		ra = *(*int32)(unsafe.Add(a, uint32(q9)))
		rb = m.Env.PyErr_Format(m, ra, k6+11032, d+48)
		a = m.M
		ai = a5
		aj = aN
		ak = bu
		al = 0
		goto f
	}
	rc = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[144])))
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
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[164])))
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
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[160])))
	az = m.Env.PyObject_VectorcallMethod(m, rm, d+256, int32(-2147483647), eV)
	a = m.M
	Fn2564(m, b5)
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
	Fn2564(m, ru)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = c8
	rv = *(*int32)(unsafe.Add(a, uint32(d)+296))
	Fn2564(m, rv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = c8
	rw = *(*int32)(unsafe.Add(a, uint32(d)+292))
	Fn2564(m, rw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = c8
	Fn2703(m, x, ax, aw, ay)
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
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[165])))
	c7 = m.Env.PyObject_VectorcallMethod(m, rt, d+256, int32(-2147483646), lu)
	a = m.M
	Fn2564(m, c6)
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
func Fn3766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, dy, b, aR, au, av, aS, dz, dA, aT, dB, aU, dC, aV, aw, aW int32
	var dD, aX, dE, aY, ax, dF, V, dG, dH, dI, W, aZ, a0, ay, a1, dJ int32
	var X, dK, a2, dL, az, aA, aB, dM, Y, a3, dN, aC, dO, N, a4, Z int32
	var dP, dQ, dR, aa, a5, a6, ab, a7, a8, a9, ba, dS, dT, dU, bb, l int32
	var dV, bc, dW, bd, dX, dY, h, be, bf, bg, dZ, d0, ac, ad, bh, bi int32
	var bj, bk, bl, O, B, bm, bn, C, bo, bp, bq, br, bs, aD, bt, bu int32
	var bv, d1, bw, d2, d3, d4, d5, D, bx, aE, by, bz, bA, bB, bC, d6 int32
	var aF, d7, P, bD, bE, d8, d9, ea, bF, aG, o, eb, ec, ae, af, bG int32
	var bH, bI, bJ, E, Q, bK, bL, ed, r, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, ee, s, bV, bW, t, ef, bX, bY, eg, eh, bZ, d, ei, b0 int32
	var b1, u, b2, b3, b4, ag, ej, b5, v, ek, ah, aH, b6, b7, b8, b9 int32
	var F, R, ca, cb, cc, c, cd, ce, cf, cg, ch, ci, cj, S, el, aI int32
	var w, em, ck, aJ, cl, aK, cm, en, ai, e, f, cn, eo, ep, aj, co int32
	var cp, cq, cr, ak, cs, ct, cu, cv, cw, cx, cy, eq, cz, er, cA, es int32
	var cB, G, H, I, J, et, cC, eu, ev, ew, cD, ex, ey, ez, eA, g int32
	var cE, cF, cG, cH, eB, eC, eD, eE, eF, aL, cI, cJ, eG, aM, cK, al int32
	var cL, cM, cN, cO, T, am, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, an, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, eH, eI, da, eJ int32
	var eK, eL, eM, K, db, dc, dd, de, eN, eO, aN, aO, df, dg, x, y int32
	var i, j, k, ao, dh, di, z, n, L, ap, dj, dk, dl, dm, aq, dn int32
	var do, dp, aP, p, q, dq, dr, A, ar, ds, dt, as, du, dv, at, dw int32
	var dx, U int32
	var eP, eQ int64
	_, _ = dI, dR
	aQ = 0
	dy = m.G0
	b = dy - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aR = m.G1
	eP = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eQ
	if l3 == aQ {
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto i
	}
	if au == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 40408
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 98896
	dP = m.G10
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, Z+98279, b)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ab == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	a9 = m.G1
	Fn3649(m, a9+40365, 170, a9+1173)
	a = m.M
	U = 0
g:
	m.G0 = b + 112
	return U
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto l
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ds {
		goto l
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dt
	if dt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == 0 {
		goto m
	}
	du = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < du {
		goto m
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dv
	if dv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if at == 0 {
		U = A
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dw {
		U = A
		goto g
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dx
	if dx != 0 {
		U = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	U = A
	goto g
c:
	dq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dq {
		A = q
		goto h
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dr
	if dr != 0 {
		A = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	A = q
	goto h
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dj {
		goto n
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dk
	if dk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dl {
		goto o
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
	if dm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq == 0 {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dn {
		goto p
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = do
	if do != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	dp = m.G1
	Fn3649(m, dp+40365, L, dp+1173)
	a = m.M
	aP = 0
	if z == aP {
		A = aP
		goto h
	}
	p = z
	q = aP
	goto c
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao == 0 {
		z = i
		n = j
		L = k
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dh {
		z = i
		n = j
		L = k
		goto d
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = di
	if di != 0 {
		z = i
		n = j
		L = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	z = i
	n = j
	L = k
	goto d
b:
	i = 0
	j = x
	k = y
	goto a
K:
	x = 0
	y = 199
	goto b
q:
	dV = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[168])))
	dW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bd == 0 {
		goto al
	}
	dX = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, l, bc)
	a = m.M
	h = dX
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	be = 199
	if h == 0 {
		x = l
		y = be
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d0 = m.G43
	if dZ == d0 {
		goto an
	}
	bl = b + 68
	O = h
	B = 0
	bm = -2147483648
ao:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	C = Fn3652(m, O, bl, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	if B == bn {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	if C == aD {
		i = aD
		j = bq
		k = be
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	d1 = m.G5
	if C == d1 {
		goto ap
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d3
	d4 = m.G6
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	D = Fn3652(m, d5, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	bx = 201
	if D != 0 {
		goto aq
	}
	z = bv
	n = 0
	L = bx
	goto d
ar:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto as
	}
	dS = m.G11
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, ba, dT)
	a = m.M
	if dU == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bb = Fn3651(m, aC)
	a = m.M
	if bb == 0 {
		goto K
	}
	l = bb
	goto q
s:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	a3 = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[170])))
	aC = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[171])))
	dO = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aC, dO)
	a = m.M
	if N == Y {
		goto ar
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a4 {
		l = N
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a4 + 1
	l = N
	goto q
I:
	if l2 != 1 {
		goto ak
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a1 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a1 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	dJ = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if X < 1073741824 {
		goto au
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dK
O:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	aA = az
	aB = az
	goto s
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto f
J:
	dz = m.G1
	dA = Fn3737(m, l3, l1+l2<<2, b+64, b+88, l2, au, dz+40408)
	a = m.M
	if dA < 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aT != 0 {
		aw = aT
		goto av
	}
	dB = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < aU {
		goto aw
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = aU + 1
aw:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	aw = aV
av:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aW != 0 {
		ax = aW
		goto ax
	}
	dD = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aX {
		goto ay
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = aX + 1
ay:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	ax = aY
ax:
	if l2 != 0 {
		aA = ax
		aB = aw
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dF != 0 {
		aA = ax
		aB = aw
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 40408
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 98896
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, V+98279, b+32)
	a = m.M
	goto i
aj:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aS {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aS + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	goto J
au:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = X + 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a2
	if X == 1073741823 {
		goto O
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = X + 2
	goto O
al:
	dY = m.Env.PyObject_GetAttr(m, l, bc)
	a = m.M
	h = dY
	goto am
an:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bh {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bh + 1
aA:
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bi {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bi + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto P
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bl = b + 64
	O = ad
	B = ac
	bm = 1
	goto ao
ap:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	bC = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[170])))
	aF = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[172])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aF, d7)
	a = m.M
	if P == bB {
		goto aC
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bD + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	o = P
aE:
	eb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ec = m.G43
	if eb == ec {
		goto aF
	}
	E = 0
	Q = o
	bK = b + 68
	bL = -2147483648
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	ed = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[173])))
	if r == 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bM + 1
aH:
	bN = m.Env.PyObject_Vectorcall(m, Q, bK, bL, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	if E == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bU
	if bN == bU {
		goto e
	}
	ee = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[174])))
	t = m.Env.X_PyType_Lookup(m, bV, bW)
	a = m.M
	if t == 0 {
		goto aI
	}
	ef = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ef)+136))
	if bX != 0 {
		goto aJ
	}
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		d = t
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bY + 1
	d = t
S:
	ei = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[175])))
	u = m.Env.X_PyType_Lookup(m, b0, b1)
	a = m.M
	if u == 0 {
		goto aK
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+136))
	if b3 != 0 {
		goto aL
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b4 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b4 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	b5 = b2
	v = u
aN:
	ek = m.G43
	if b5 == ek {
		goto aO
	}
	F = 0
	R = v
	ca = b + 68
	cb = -2147483648
aP:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	c = Fn3652(m, R, ca, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	if F == cc {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	cf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cf {
		goto T
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cg
	if cg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	if c == ch {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aI = el
aQ:
	w = *(*int32)(unsafe.Add(a, uint32(aI)))
	if w == 0 {
		goto aR
	}
	em = m.G5
	if w != em {
		goto aS
	}
aR:
	ck = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if ck != 0 {
		aI = ck
		goto aQ
	}
	aJ = 0
	ai = aJ
	e = aJ
	f = aJ
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dM
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ep, b+64, int32(-2147483646), int32(0))
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cq
	if aj == cq {
		goto aV
	}
	cr = *(*int32)(unsafe.Add(a, uint32(S)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ai
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cs
	if ak == cs {
		goto w
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ct {
		goto w
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cu
	if cu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto x
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	eq = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[177])))
	er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(er)+64))
	if cA != 0 {
		goto aW
	}
	es = m.Env.PyObject_Call(m, d, cz, int32(0))
	a = m.M
	K = es
W:
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < db {
		goto X
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dc
	if dc != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if K != 0 {
		goto aX
	}
	i = c
	j = 0
	k = 204
	goto a
aq:
	aE = 0
	Fn3681(m, D, aE, aE)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto Y
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	z = aE
	n = bA
	L = bx
	goto d
e:
	x = 0
	y = 204
	goto b
aC:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto Z
	}
	d8 = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bE, d9)
	a = m.M
	if ea != 0 {
		goto aY
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	x = bF
	y = 204
	goto b
Z:
	aG = Fn3651(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	if aG == 0 {
		goto e
	}
	o = aG
	goto aE
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aF:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bG {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bG + 1
aZ:
	bH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bH {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bH + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto aa
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	E = ae
	Q = af
	bK = b + 64
	bL = 1
	goto aG
aJ:
	bZ = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, t, s, bV)
	a = m.M
	if bZ == 0 {
		goto e
	}
	d = bZ
	goto S
aI:
	eg = m.G4
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetObject(m, eh, bW)
	a = m.M
	goto e
v:
	aN = 0
	aO = 204
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		x = aN
		y = aO
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	if dg != 0 {
		x = aN
		y = aO
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	x = aN
	y = aO
	goto b
aK:
	eN = m.G4
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	m.Env.PyErr_SetObject(m, eO, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto v
aL:
	ag = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, u, s, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	if ag == 0 {
		goto v
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	b5 = ej
	v = ag
	goto aN
aO:
	ah = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b6 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b6 + 1
a1:
	b7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto ab
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	F = aH
	R = ah
	ca = b + 64
	cb = 1
	goto aP
aS:
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cl {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cl + 1
a3:
	aK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cm {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cm + 1
a4:
	en = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	ai = w
	e = aK
	f = en
	goto aT
aW:
	eH = m.G1
	eI = m.Env.Py_EnterRecursiveCall(m, eH+15237)
	a = m.M
	if eI != 0 {
		goto ac
	}
	da = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, d, cz, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if da != 0 {
		K = da
		goto W
	}
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ != 0 {
		goto ac
	}
	eK = m.G1
	eL = m.G12
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	m.Env.PyErr_SetString(m, eM, eK+46857)
	a = m.M
ac:
	K = 0
	goto W
aV:
	cB = m.G1
	Fn3649(m, cB+40365, 205, cB+1173)
	a = m.M
	Fn3745(m, S, b+100, b+108, b+104)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if J == 0 {
		goto z
	}
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(et)+64))
	if cC != 0 {
		goto a5
	}
	eu = m.Env.PyObject_Call(m, d, J, int32(0))
	a = m.M
	g = eu
ad:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cG {
		goto af
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cH
	if cH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	if g == 0 {
		goto z
	}
	eB = m.G31
	if g == eB {
		goto ag
	}
	eC = m.G30
	if g == eC {
		goto ag
	}
	eD = m.G5
	if g != eD {
		goto a6
	}
ag:
	eE = m.G31
	aL = base.B2i32(g == eE)
a7:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	if aL < 0 {
		goto z
	}
	if aL != 0 {
		goto a8
	}
	eG = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3676(m, eG, G, H, I)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
z:
	cK = *(*int32)(unsafe.Add(a, uint32(S)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = ai
	if al == 0 {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto B
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	if cO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	T = 0
	am = 204
	if f == T {
		i = c
		j = T
		k = am
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		i = c
		j = T
		k = am
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ
	if cQ != 0 {
		i = c
		j = T
		k = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = T
	k = am
	goto a
a8:
	if G == 0 {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cR {
		goto C
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cS
	if cS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	if H == cT {
		goto D
	}
	cU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cU {
		goto D
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cV
	if cV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	if I == cW {
		goto E
	}
	cX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cX {
		goto E
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cY
	if cY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	cZ = *(*int32)(unsafe.Add(a, uint32(S)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ai
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0
	if an == c0 {
		goto F
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto F
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c2
	if c2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	if e == 0 {
		goto G
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c3 {
		goto G
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c4
	if c4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c5 {
		goto H
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	if c6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	c7 = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < c8 {
		p = c
		q = c7
		goto c
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 + 1
	p = c
	q = c9
	goto c
a5:
	ev = m.G1
	ew = m.Env.Py_EnterRecursiveCall(m, ev+15237)
	a = m.M
	if ew != 0 {
		goto ai
	}
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, d, J, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cD != 0 {
		g = cD
		goto ad
	}
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex != 0 {
		goto ai
	}
	ey = m.G1
	ez = m.G12
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	m.Env.PyErr_SetString(m, eA, ey+46857)
	a = m.M
ai:
	g = 0
	goto ad
a6:
	eF = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	aL = eF
	goto a7
aX:
	dd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dd {
		p = c
		q = aj
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = de
	if de != 0 {
		p = c
		q = aj
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	p = c
	q = aj
	goto c
}
func Fn8355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n9, b, f1, oa, ob, oc, od, oe, f2, f3, ej, f4, of, og, oh, oi int32
	var f5, oj, ek, ok, cT, f6, f7, ol, om, on, f8, T, aW, cU, cV, f9 int32
	var el, oo, ga, cW, op, bT, gb, gc, gd, ge, gf, em, ad, gg, gh, oq int32
	var or, en, eo, gi, gj, gk, gl, cX, bU, gm, gn, ae, gp, gq, ep, gr int32
	var gs, eq, gt, gu, er, os, ot, gv, gw, gx, ou, es, dQ, gy, aj, gz int32
	var gA, aO, et, gB, eu, ov, gC, gD, cY, ow, bV, gE, gF, gG, gH, gI int32
	var ox, gJ, gK, gL, cZ, gM, gN, ev, oy, oz, oA, oB, oC, oD, oE, oF int32
	var oG, oH, dR, gO, X, gP, dS, gQ, gR, oI, ew, oJ, c0, gS, gT, oK int32
	var oL, oM, gU, bW, oN, oO, bX, gV, gW, gX, gY, gZ, g0, g1, ex, ey int32
	var g2, g3, aP, dT, g4, ez, oP, g5, eA, c1, g6, c2, g7, g8, oQ, R int32
	var g9, ha, hb, hc, aX, hd, eB, he, eC, oR, c3, hf, c4, hg, hh, oS int32
	var aY, hi, hj, hk, hl, oT, oU, oV, oW, hm, hn, eD, bY, eE, ho, oX int32
	var eF, oY, c5, hp, hq, oZ, o0, o1, hr, eG, o2, o3, o4, o5, o6, o7 int32
	var o8, o9, pa, pb, hs, c6, ht, hu, eH, eI, Y, hv, hw, hx, hy, hz int32
	var aZ, ak, eJ, hA, hB, hC, pc, pd, pe, pf, pg, hD, ph, pi, aQ, hE int32
	var hF, hG, hH, bZ, dU, hI, hJ, hK, Z, pj, pk, hL, pl, dV, eK, hM int32
	var hN, hO, hP, hQ, c7, hR, eL, eM, eN, pm, pn, hS, hT, po, pp, pq int32
	var pr, eO, hU, ps, pt, aR, hV, hW, eP, hX, pu, eQ, pv, c8, hY, hZ int32
	var pw, px, py, h0, aG, pz, pA, eR, eS, h1, h2, h3, h4, c9, b0, h5 int32
	var h6, pB, h7, h8, h9, ia, eT, aH, pC, pD, ib, dW, ic, pE, id, pF int32
	var pG, pH, eU, dX, ie, ig, ih, ii, b1, b2, ij, ik, eV, pI, il, im int32
	var in, io, aS, aT, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, eW, da, b3, iC, iD, iE, iF, eX, pJ, af, iG, iH, iI, dY, iJ int32
	var iK, iL, iM, eY, eZ, e0, e1, Q, c, d, pK, e2, iN, pL, pM, aU int32
	var a0, iO, pN, e3, pO, db, iP, iQ, pP, pQ, pR, e4, dc, iR, iS, iT int32
	var iU, iV, iW, iX, iY, iZ, dd, i0, i1, i2, i3, e5, i4, i5, i6, pS int32
	var pT, pU, pV, pW, pX, pY, e6, i7, i8, U, f, pZ, b4, i9, ja, jb int32
	var jc, jd, ag, p0, de, p1, p2, e7, p3, p4, p5, p6, je, aI, p7, p8 int32
	var p9, qa, qb, e8, jf, jg, jh, ji, jj, jk, qc, e9, jl, qd, qe, g int32
	var fa, jm, jn, dZ, qf, qg, qh, qi, jo, qj, jp, b5, jq, qk, ql, jr int32
	var b6, al, fb, js, jt, ju, qm, qn, qo, qp, qq, qr, qs, qt, jv, jw int32
	var qu, a1, b7, ah, i, qv, jx, jy, qw, df, fc, jz, fd, jA, jB, jC int32
	var jD, dg, jE, fe, ff, fg, qx, qy, fh, jF, qz, qA, qB, qC, fi, jG int32
	var qD, qE, dh, jH, d0, di, jI, jJ, jK, fj, b8, qF, qG, aV, qH, jL int32
	var qI, jM, qJ, qK, aJ, a2, jN, jO, qL, qM, fk, fl, jP, jQ, jR, jS int32
	var fm, dj, jT, jU, qN, qO, jV, jW, jX, qP, b9, jY, fn, jZ, j0, e int32
	var dk, dl, G, D, I, dm, dn, qQ, qR, qS, j1, h, j, am, V, j2 int32
	var j3, j4, aa, fo, j5, j6, j7, ca, k, j8, j9, ka, kb, kc, l, kd int32
	var ke, aK, qT, qU, kf, kg, kh, qV, fp, qW, do, ki, kj, qX, qY, qZ int32
	var kk, aL, q0, q1, d1, fq, kl, km, kn, ko, dp, kp, kq, kr, S, d2 int32
	var ks, kt, ku, kv, fr, kw, kx, q2, q3, q4, q5, ky, kz, fs, q6, kA int32
	var kB, dq, q7, an, kC, kD, kE, kF, kG, q8, ft, q9, dr, kH, kI, ra int32
	var rb, rc, kJ, fu, a3, rd, kK, re, kL, rf, rg, aM, kM, kN, rh, ri int32
	var fv, fw, kO, kP, kQ, kR, cb, a4, kS, kT, rj, ds, kU, a5, kV, kW int32
	var fx, kX, kY, kZ, k0, k1, fy, fz, k2, k3, k4, k5, k6, k7, k8, cc int32
	var d3, k9, la, lb, lc, cd, ld, rk, rl, le, lf, E, H, F, lg, lh int32
	var li, rm, rn, ro, rp, rq, rr, rs, ai, lj, lk, ll, rt, fA, ru, dt int32
	var lm, ln, rv, rw, rx, lo, fB, ce, cf, lp, lq, lr, ls, ry, lt, lu int32
	var du, cg, lv, lw, fC, rz, dv, lx, dw, ly, lz, rA, W, lA, lB, lC int32
	var lD, rB, rC, rD, rE, lE, lF, rF, rG, rH, dx, lG, d4, lH, rI, rJ int32
	var rK, rL, lI, d5, lJ, lK, ch, lL, lM, lN, d6, lO, lP, rM, rN, rO int32
	var rP, rQ, lQ, lR, lS, a6, rR, lT, rS, lU, rT, rU, aN, lV, lW, rV int32
	var rW, fD, fE, lX, lY, lZ, l7, a7, ci, l8, l9, rX, dy, ma, cj, mb int32
	var mc, fF, md, me, mf, mg, mh, fG, fH, fI, mi, mj, mk, ml, ck, d7 int32
	var mm, mn, mo, mp, rY, rZ, mq, r0, r1, r2, r3, r4, cl, mr, ms, mt int32
	var r5, mu, mv, r6, r7, r8, r9, mw, mx, my, mz, mA, mB, mC, mD, mE int32
	var mF, mG, mH, mI, mJ, mK, fJ, mL, mM, sa, fK, mN, sb, sc, ab, sd int32
	var se, mO, d8, mP, sf, sg, sh, si, mQ, d9, mR, mS, mT, mU, cm, mV int32
	var mW, mX, ea, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, fL, dz, dA int32
	var dB, m8, m9, na, J, K, L, N, O, P, fM, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, dC, fN int32
	var fO, nl, nm, nn, no, np, nq, nr, ns, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, fY, fZ, nt, eb, ec, ed, ee, ef, eg, eh, ao, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, nu, nv int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, nw, nx, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, f0, by, bz, bA, bB, ac, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ny, nz, p, q, r, o int32
	var s, t, u, v, w, n, x, y, z, A, B, C, ei, nA, nB, nC int32
	var nD, nE, dD, dE, dF, nF, nG, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV int32
	var nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6 int32
	var sj, sk, n7, n8 int64
	var sl float64
	_, _, _, _, _, _, _, _, _ = oC, oH, o6, pb, pg, pW, rq, rQ, r4
	n9 = m.G0
	b = n9 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f1 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f1 + 1
co:
	oa = m.G5
	if l3 == oa {
		goto cp
	}
	ob = m.G31
	if l4 == ob {
		goto al
	}
	oc = m.G30
	if l4 == oc {
		goto al
	}
	od = m.G5
	if l4 != od {
		goto cq
	}
al:
	oe = m.G31
	f4 = base.B2i32(l4 == oe)
cr:
	if f4 != 0 {
		goto cs
	}
cp:
	of = m.G31
	if l6 == of {
		goto am
	}
	og = m.G30
	if l6 == og {
		goto am
	}
	oh = m.G5
	if l6 != oh {
		goto ct
	}
am:
	oi = m.G31
	gO = base.B2i32(l6 == oi)
cu:
	if gO == 0 {
		goto cv
	}
	X = Fn8133(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	gP = 3085
	if X != 0 {
		goto cw
	}
	dS = 0
	J = l0
	K = dS
	L = gP
	N = dS
	O = dS
	P = dS
b:
	fM = 0
	a8 = J
	a9 = fM
	ba = fM
	bb = K
	bc = L
	bd = N
	be = O
	bf = P
	bg = fM
h:
	nb = a8
	nc = a9
	nd = ba
	ne = bb
	nf = bc
	ng = bd
	nh = be
	ni = bf
	nj = bg
	nk = 0
cx:
	dC = 0
	p = nb
	q = nc
	r = nd
	o = b
	s = ne
	t = nf
	u = ng
	v = nh
	w = ni
	n = dC
	x = dC
	y = nj
	z = nk
	A = dC
	B = dC
	C = dC
a:
	ei = *(*int32)(unsafe.Add(a, uint32(o)+156))
	if ei == 0 {
		goto z
	}
	nA = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < nA {
		goto z
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = nB
	if nB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
z:
	if n == 0 {
		goto A
	}
	nC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < nC {
		goto A
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nD
	if nD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	nE = m.G1
	Fn7966(m, nE+3884, t, nE+1698)
	a = m.M
	dD = p
	dE = q
	dF = r
	nF = 0
	nG = o
	dG = s
	dH = u
	dI = v
	dJ = w
	dK = x
	dL = y
	dM = z
	dN = A
	dO = B
	dP = C
cy:
	if dG == 0 {
		goto B
	}
	nH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < nH {
		goto B
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = nI
	if nI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
B:
	if dH == 0 {
		goto C
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nJ {
		goto C
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = nK
	if nK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
C:
	if dI == 0 {
		goto D
	}
	nL = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < nL {
		goto D
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = nM
	if nM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
D:
	if dJ == 0 {
		goto E
	}
	nN = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nN {
		goto E
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = nO
	if nO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
E:
	if dF == 0 {
		goto F
	}
	nP = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < nP {
		goto F
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = nQ
	if nQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
F:
	if dL == 0 {
		goto G
	}
	nR = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nR {
		goto G
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nS
	if nS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
G:
	if dE == 0 {
		goto H
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < nT {
		goto H
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nU
	if nU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
H:
	if dK == 0 {
		goto I
	}
	nV = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < nV {
		goto I
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nW
	if nW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
I:
	if dM == 0 {
		goto J
	}
	nX = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < nX {
		goto J
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = nY
	if nY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
J:
	if dN == 0 {
		goto K
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nZ {
		goto K
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = n0
	if n0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
K:
	if dO == 0 {
		goto L
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < n1 {
		goto L
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = n2
	if n2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
L:
	if dP == 0 {
		goto M
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < n3 {
		goto M
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = n4
	if n4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
M:
	if dD == 0 {
		goto N
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < n5 {
		goto N
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = n6
	if n6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
N:
	m.G0 = nG + 160
	return nF
i:
	ny = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ny {
		p = bC
		q = bD
		r = bE
		o = bG
		s = bH
		t = bI
		u = bJ
		v = bK
		w = bL
		n = bM
		x = bN
		y = bO
		z = bP
		A = bQ
		B = bR
		C = bS
		goto a
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nz
	if nz != 0 {
		p = bC
		q = bD
		r = bE
		o = bG
		s = bH
		t = bI
		u = bJ
		v = bK
		w = bL
		n = bM
		x = bN
		y = bO
		z = bP
		A = bQ
		B = bR
		C = bS
		goto a
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	p = bC
	q = bD
	r = bE
	o = bG
	s = bH
	t = bI
	u = bJ
	v = bK
	w = bL
	n = bM
	x = bN
	y = bO
	z = bP
	A = bQ
	B = bR
	C = bS
	goto a
e:
	ac = 0
	bC = by
	bD = ac
	bE = ac
	bF = bz
	bG = b
	bH = bA
	bI = bB
	bJ = ac
	bK = ac
	bL = ac
	bM = ac
	bN = ac
	bO = ac
	bP = ac
	bQ = ac
	bR = ac
	bS = ac
	goto i
j:
	f0 = 0
	if cG == f0 {
		p = cD
		q = cE
		r = cF
		o = cH
		s = cI
		t = cJ
		u = cK
		v = cL
		w = cM
		n = f0
		x = cN
		y = cO
		z = cP
		A = cQ
		B = cR
		C = cS
		goto a
	}
	bC = cD
	bD = cE
	bE = cF
	bF = cG
	bG = cH
	bH = cI
	bI = cJ
	bJ = cK
	bK = cL
	bL = cM
	bM = f0
	bN = cN
	bO = cO
	bP = cP
	bQ = cQ
	bR = cR
	bS = cS
	goto i
c:
	nw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nw {
		cD = ap
		cE = aq
		cF = ar
		cG = as
		cH = at
		cI = av
		cJ = aw
		cK = ax
		cL = ay
		cM = az
		cN = aA
		cO = aB
		cP = aC
		cQ = aD
		cR = aE
		cS = aF
		goto j
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = nx
	if nx != 0 {
		cD = ap
		cE = aq
		cF = ar
		cG = as
		cH = at
		cI = av
		cJ = aw
		cK = ax
		cL = ay
		cM = az
		cN = aA
		cO = aB
		cP = aC
		cQ = aD
		cR = aE
		cS = aF
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	cD = ap
	cE = aq
	cF = ar
	cG = as
	cH = at
	cI = av
	cJ = aw
	cK = ax
	cL = ay
	cM = az
	cN = aA
	cO = aB
	cP = aC
	cQ = aD
	cR = aE
	cS = aF
	goto j
k:
	if cr == 0 {
		cD = cn
		cE = co
		cF = cp
		cG = cq
		cH = b
		cI = cs
		cJ = ct
		cK = cu
		cL = cv
		cM = cw
		cN = cx
		cO = cy
		cP = cz
		cQ = cA
		cR = cB
		cS = cC
		goto j
	}
	ap = cn
	aq = co
	ar = cp
	as = cq
	at = b
	au = cr
	av = cs
	aw = ct
	ax = cu
	ay = cv
	az = cw
	aA = cx
	aB = cy
	aC = cz
	aD = cA
	aE = cB
	aF = cC
	goto c
l:
	nu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nu {
		cn = bh
		co = bi
		cp = bj
		cq = bk
		cr = bl
		cs = bm
		ct = bn
		cu = bo
		cv = bp
		cw = bq
		cx = bs
		cy = bt
		cz = bu
		cA = bv
		cB = bw
		cC = bx
		goto k
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nv
	if nv != 0 {
		cn = bh
		co = bi
		cp = bj
		cq = bk
		cr = bl
		cs = bm
		ct = bn
		cu = bo
		cv = bp
		cw = bq
		cx = bs
		cy = bt
		cz = bu
		cA = bv
		cB = bw
		cC = bx
		goto k
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	cn = bh
	co = bi
	cp = bj
	cq = bk
	cr = bl
	cs = bm
	ct = bn
	cu = bo
	cv = bp
	cw = bq
	cx = bs
	cy = bt
	cz = bu
	cA = bv
	cB = bw
	cC = bx
	goto k
n:
	ao = 0
	bh = eb
	bi = ao
	bj = ao
	bk = ao
	bl = ao
	bm = ec
	bn = ed
	bo = ee
	bp = ef
	bq = eg
	br = eh
	bs = ao
	bt = ao
	bu = ao
	bv = ao
	bw = ao
	bx = ao
	goto l
O:
	nt = 0
	eb = fV
	ec = fW
	ed = fX
	ee = fY
	ef = nt
	eg = nt
	eh = fZ
	goto n
P:
	fV = fR
	fW = fS
	fX = fT
	fY = 0
	fZ = fU
	goto O
Q:
	fR = l0
	fS = 0
	fT = fP
	fU = fQ
	goto P
an:
	by = l0
	bz = X
	bA = 0
	bB = 3085
	goto e
ao:
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ns
	eb = nm
	ec = nn
	ed = no
	ee = np
	ef = nq
	eg = ns
	eh = nr
	goto n
R:
	nl = 0
	nm = l0
	nn = fN
	no = fO
	np = nl
	nq = nl
	nr = aP
	goto ao
o:
	na = 0
	J = l0
	K = R
	L = hd
	N = eB
	O = na
	P = na
	goto b
d:
	pK = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[178])))
	iN = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < iN {
		aU = e2
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = iN + 1
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[178])))
	aU = pM
cz:
	a0 = Fn8133(m, Q, -1, 1)
	a = m.M
	if a0 != 0 {
		goto cA
	}
	i0 = 3100
	i1 = 0
cB:
	J = Q
	K = c
	L = i0
	N = d
	O = aU
	P = i1
	goto b
S:
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
	Q = eY
	c = eZ
	d = e0
	goto d
ap:
	dR = 0
	J = l0
	K = dR
	L = 3078
	N = dR
	O = dR
	P = dR
	goto b
aq:
	by = aj
	bz = aO
	bA = gC
	bB = 3079
	goto e
ar:
	oD = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oD
	oE = m.G1
	oF = m.G10
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, oE+67404, b+128)
	a = m.M
	by = aj
	bz = aO
	bA = 0
	bB = 3079
	goto e
as:
	oy = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = oy
	oz = m.G1
	oA = m.G10
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = m.Env.PyErr_Format(m, oB, oz+67404, b+112)
	a = m.M
	by = l0
	bz = T
	bA = cV
	bB = cU
	goto e
ct:
	gM = 0
	gN = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if gM <= gN {
		gO = gN
		goto cu
	}
	ev = 0
	J = l0
	K = gM
	L = 3080
	N = ev
	O = ev
	P = ev
	goto b
cs:
	f5 = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[179])))
	ek = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[180])))
	ok = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, oj, ek, ok)
	a = m.M
	if cT == 0 {
		goto cC
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < f6 {
		T = cT
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = f6 + 1
	T = cT
at:
	aW = Fn8133(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	cU = 3078
	cV = 0
	if aW == cV {
		by = l0
		bz = T
		bA = cV
		bB = cU
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	el = *(*int32)(unsafe.Add(a, uint32(f9)+56))
	if el == 0 {
		goto as
	}
	oo = *(*int32)(unsafe.Add(a, uint32(el)+4))
	if oo == 0 {
		goto as
	}
	ga = m.G5
	cW = m.Env.PySlice_New(m, l3, ga, ga)
	a = m.M
	if cW == 0 {
		by = l0
		bz = T
		bA = cV
		bB = cU
		goto e
	}
	op = *(*int32)(unsafe.Add(a, uint32(el)+4))
	bT = m.T0[op].(func(*base.Module, int32, int32) int32)(m, aW, cW)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gb {
		goto au
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = gc
	if gc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
au:
	if bT == 0 {
		by = l0
		bz = T
		bA = cV
		bB = cU
		goto e
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gd {
		goto av
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ge
	if ge != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
av:
	gf = 0
	em = Fn8185(m, bT, l0, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = em
	if em != 0 {
		goto cD
	}
	ad = 0
	bC = l0
	bD = ad
	bE = ad
	bF = T
	bG = b
	bH = gf
	bI = cU
	bJ = ad
	bK = ad
	bL = ad
	bM = bT
	bN = ad
	bO = ad
	bP = ad
	bQ = ad
	bR = ad
	bS = ad
	goto i
cq:
	f2 = 0
	f3 = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if f2 <= f3 {
		f4 = f3
		goto cr
	}
	ej = 0
	J = l0
	K = f2
	L = 3076
	N = ej
	O = ej
	P = ej
	goto b
cC:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto cE
	}
	ol = m.G11
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_GivenExceptionMatches(m, f7, om)
	a = m.M
	if on == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	f8 = Fn7969(m, ek)
	a = m.M
	if f8 == 0 {
		goto ap
	}
	T = f8
	goto at
cD:
	gg = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gg {
		goto aw
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gh
	if gh != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aw:
	oq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	or = m.G43
	if oq == or {
		goto cF
	}
	cX = T
	bU = 0
	gm = b + 148
	gn = -2147483647
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	ae = Fn7958(m, cX, gm, gn)
	a = m.M
	if bU == 0 {
		goto T
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gp {
		goto T
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gq
	if gq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
T:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gr = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < gr {
		goto ax
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = gs
	if gs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
ax:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eq
	gt = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gt {
		goto ay
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = gu
	if gu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ay:
	if ae != 0 {
		goto cH
	}
	er = 0
	J = l0
	K = eq
	L = 3078
	N = er
	O = er
	P = er
	goto b
cF:
	en = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < gi {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = gi + 1
cI:
	gj = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < gj {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = gj + 1
cJ:
	gk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gk {
		goto az
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gl
	if gl != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
az:
	cX = en
	bU = eo
	gm = b + 144
	gn = 2
	goto cG
cH:
	os = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ot = m.G17
	if os != ot {
		goto cK
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if gv <= 1073741823 {
		goto cL
	}
	aj = ae
U:
	gz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gz {
		goto aA
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gA
	if gA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aA:
	aO = Fn8133(m, l1, -1, 1)
	a = m.M
	if aO != 0 {
		goto cM
	}
	et = 0
	J = aj
	K = eq
	L = 3079
	N = et
	O = et
	P = et
	goto b
aB:
	if 1073741823 < es {
		aj = dQ
		goto U
	}
	gy = es + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy
	if gy != 0 {
		aj = dQ
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aj = dQ
	goto U
cK:
	gx = m.Env.PyObject_Str(m, ae)
	a = m.M
	if gx != 0 {
		goto cN
	}
	fP = 3077
	fQ = ae
	goto Q
cL:
	gw = gv + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gw
	es = gw
	dQ = ae
	goto aB
cN:
	ou = *(*int32)(unsafe.Add(a, uint32(ae)))
	es = ou
	dQ = gx
	goto aB
cM:
	gB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(gB)+56))
	if eu == 0 {
		goto ar
	}
	ov = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if ov == 0 {
		goto ar
	}
	gC = 0
	gD = m.G5
	cY = m.Env.PySlice_New(m, gD, l3, gD)
	a = m.M
	if cY == gC {
		goto aq
	}
	ow = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	bV = m.T0[ow].(func(*base.Module, int32, int32) int32)(m, aO, cY)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gE {
		goto aC
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = gF
	if gF != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aC:
	if bV == 0 {
		goto aq
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gG {
		goto aD
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gH
	if gH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aD:
	gI = 0
	ox = Fn8201(m, l1, -1, bV, 1)
	a = m.M
	if !(gI <= ox) {
		fR = aj
		fS = gI
		fT = 3079
		fU = bV
		goto P
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if !(gJ <= 1073741823) {
		gK = 0
		Q = aj
		c = gK
		d = gK
		goto d
	}
	gL = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gL
	cZ = 0
	if gL == cZ {
		eY = aj
		eZ = cZ
		e0 = cZ
		e1 = bV
		goto S
	}
	Q = aj
	c = cZ
	d = cZ
	goto d
aE:
	if iq == 0 {
		goto cO
	}
	ir = m.G1
	is = ir + 836908
	it = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[181])))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	if iu < 1073741824 {
		iz = is
		iA = it
		iB = iu
		goto aF
	}
	eW = is
aG:
	da = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = da
	b3 = m.Env.PyNumber_Add(m, aY, da)
	a = m.M
	if b3 != 0 {
		goto cP
	}
	fR = l0
	fS = R
	fT = 3088
	fU = aY
	goto P
cQ:
	hv = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hv {
		goto aH
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hw
	if hw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aH:
	hx = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hx {
		goto aI
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = hy
	if hy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aI:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hz
	if hu == 1 {
		goto cR
	}
	Q = l0
	c = 0
	d = hz
	goto d
V:
	Y = 0
	ap = l0
	aq = Y
	ar = Y
	as = Y
	at = b
	au = bY
	av = Y
	aw = eH
	ax = Y
	ay = Y
	az = Y
	aA = eI
	aB = Y
	aC = Y
	aD = Y
	aE = Y
	aF = Y
	goto c
aJ:
	ht = 0
	hu = m.Env.PySequence_Contains(m, c6, bY)
	a = m.M
	if ht <= hu {
		goto cQ
	}
	eH = 3090
	eI = ht
	goto V
aK:
	o7 = *(*int32)(unsafe.Add(a, uint32(he)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o7
	o8 = m.G1
	o9 = m.G10
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_Format(m, pa, o8+67404, b+96)
	a = m.M
	hs = 0
	J = l0
	K = R
	L = hd
	N = eB
	O = hs
	P = hs
	goto b
aL:
	o2 = *(*int32)(unsafe.Add(a, uint32(g4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o2
	o3 = m.G1
	o4 = m.G10
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = m.Env.PyErr_Format(m, o5, o3+67404, b+80)
	a = m.M
	fN = 0
	fO = 3086
	goto R
cv:
	eD = 0
	bY = Fn8133(m, l0, eD, eD)
	a = m.M
	if bY != 0 {
		goto cS
	}
	eE = 0
	J = l0
	K = eD
	L = 3090
	N = eE
	O = eE
	P = eE
	goto b
cw:
	gQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gQ {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gQ + 1
cT:
	gR = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[179])))
	ew = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[182])))
	oJ = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, oI, ew, oJ)
	a = m.M
	if c0 == 0 {
		goto cU
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gS {
		bW = c0
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gS + 1
	bW = c0
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	bX = m.Env.PyObject_VectorcallMethod(m, oO, b+144, int32(-2147483646), int32(0))
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gV {
		goto aN
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gW
	if gW != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	gX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gX {
		goto aO
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gY
	if gY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aO:
	gZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gZ {
		goto aP
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g0
	if g0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aP:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g1
	if bX != 0 {
		goto cV
	}
	ex = 0
	J = l0
	K = g1
	L = gP
	N = ex
	O = ex
	P = ex
	goto b
cU:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto cW
	}
	oK = m.G11
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_GivenExceptionMatches(m, gT, oL)
	a = m.M
	if oM == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	gU = Fn7969(m, ew)
	a = m.M
	if gU == 0 {
		goto an
	}
	bW = gU
	goto aM
cV:
	ey = m.Env.PyObject_Size(m, bX)
	a = m.M
	if ey == -1 {
		fP = 3085
		fQ = bX
		goto Q
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g2 {
		goto aQ
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = g3
	if g3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aQ:
	aP = Fn8133(m, l1, -1, 1)
	a = m.M
	if aP == 0 {
		dT = 0
		J = l0
		K = dT
		L = 3086
		N = dT
		O = dT
		P = dT
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(g4)+56))
	if ez == 0 {
		goto aL
	}
	oP = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	if oP == 0 {
		goto aL
	}
	g5 = 3086
	eA = 0
	c1 = m.Env.PyLong_FromSsize_t(m, ey)
	a = m.M
	if c1 == eA {
		fN = eA
		fO = g5
		goto R
	}
	g6 = m.G5
	c2 = m.Env.PySlice_New(m, c1, g6, g6)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < g7 {
		goto aR
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = g8
	if g8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aR:
	if c2 == 0 {
		fN = eA
		fO = g5
		goto R
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	R = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, aP, c2)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < g9 {
		goto aS
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = ha
	if ha != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	if R == 0 {
		fP = 3086
		fQ = aP
		goto Q
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hb {
		goto aT
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hc
	if hc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aT:
	aX = Fn8133(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	hd = 3087
	eB = 0
	if aX == eB {
		goto o
	}
	he = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(he)+56))
	if eC == 0 {
		goto aK
	}
	oR = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	if oR == 0 {
		goto aK
	}
	c3 = m.Env.PyLong_FromSsize_t(m, ey)
	a = m.M
	if c3 == 0 {
		goto o
	}
	hf = m.G5
	c4 = m.Env.PySlice_New(m, hf, c3, hf)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hg {
		goto aU
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = hh
	if hh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aU:
	if c4 == 0 {
		goto o
	}
	oS = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	aY = m.T0[oS].(func(*base.Module, int32, int32) int32)(m, aX, c4)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hi {
		goto aV
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = hj
	if hj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aV:
	if aY == 0 {
		goto o
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hk {
		goto aW
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hl
	if hl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	oT = m.G31
	if R == oT {
		goto aX
	}
	oU = m.G30
	if R == oU {
		goto aX
	}
	oV = m.G5
	if R != oV {
		goto cX
	}
aX:
	oW = m.G31
	iq = base.B2i32(R == oW)
	goto aE
cX:
	hm = 0
	hn = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if hm <= hn {
		iq = hn
		goto aE
	}
	fV = l0
	fW = R
	fX = 3088
	fY = hm
	fZ = aY
	goto O
cS:
	ho = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[179])))
	eF = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[184])))
	oY = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	c5 = m.Env.X_PyDict_GetItem_KnownHash(m, oX, eF, oY)
	a = m.M
	if c5 == 0 {
		goto cY
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hp {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hp + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c5
	c6 = c5
	goto aJ
cY:
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto aY
	}
	oZ = m.G11
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.Env.PyErr_GivenExceptionMatches(m, hq, o0)
	a = m.M
	if o1 != 0 {
		goto c0
	}
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hr
	eH = 3090
	eI = hr
	goto V
aY:
	eG = Fn7969(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eG
	if eG != 0 {
		c6 = eG
		goto aJ
	}
	eH = 3090
	eI = 0
	goto V
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cR:
	aZ = 0
	ak = Fn8133(m, l0, aZ, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	if ak == 0 {
		eJ = 0
		J = l0
		K = aZ
		L = 3093
		N = eJ
		O = eJ
		P = eJ
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+56))
	if hB == 0 {
		goto c1
	}
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	if hC != 0 {
		goto c2
	}
c1:
	pc = *(*int32)(unsafe.Add(a, uint32(hA)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = pc
	pd = m.G1
	pe = m.G10
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = m.Env.PyErr_Format(m, pf, pd+67404, b)
	a = m.M
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hD
	hE = hD
c3:
	hF = 0
	J = l0
	K = hE
	L = 3094
	N = ak
	O = hF
	P = hF
	goto b
c4:
	hG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hG {
		goto aZ
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hH
	if hH != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aZ:
	bZ = Fn8133(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bZ
	dU = 3095
	if bZ == 0 {
		aS = aZ
		aT = dU
		goto f
	}
	hI = m.Env.PyObject_Size(m, bZ)
	a = m.M
	if hI == -1 {
		aS = aZ
		aT = dU
		goto f
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hJ {
		goto a0
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hK
	if hK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
a0:
	Z = m.Env.PyLong_FromSsize_t(m, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Z
	if Z == 0 {
		aS = aZ
		aT = dU
		goto f
	}
	pj = m.G5
	if Z != pj {
		goto c5
	}
	pk = m.G5
	if l2 != pk {
		goto a1
	}
	aR = 1
g:
	hV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hV {
		goto a2
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hW
	if hW != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a2:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	if aR == eP {
		goto p
	}
	hX = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[179])))
	eQ = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[185])))
	pv = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	c8 = m.Env.X_PyDict_GetItem_KnownHash(m, pu, eQ, pv)
	a = m.M
	if c8 == 0 {
		goto c6
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hY {
		aG = c8
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = hY + 1
	aG = c8
a3:
	pz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	pA = m.G43
	if pz == pA {
		goto c7
	}
	c9 = aG
	b0 = 0
	h5 = b + 148
	h6 = -2147483647
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b0
	pB = Fn7958(m, c9, h5, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pB
	if b0 == 0 {
		goto W
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h7 {
		goto W
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h8
	if h8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
W:
	h9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < h9 {
		goto a4
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ia
	if ia != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
a4:
	eT = 3096
	aH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aH != 0 {
		goto c9
	}
	aS = 0
	aT = eT
f:
	ip = 0
	J = aQ
	K = aS
	L = aT
	N = ak
	O = ip
	P = ip
	goto b
c2:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[186])))
	aQ = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, l0, pi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ
	if aQ != 0 {
		goto c4
	}
	hE = aZ
	goto c3
da:
	ps = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	pt = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aR = base.B2i32(ps-pt == 0)
	goto g
a5:
	hU = 0
	if eO < hU {
		aS = hU
		aT = dU
		goto f
	}
	aR = eO
	goto g
a1:
	pq = m.Env.PyObject_RichCompare(m, Z, l2, int32(2))
	a = m.M
	pr = Fn8148(m, pq)
	a = m.M
	eO = pr
	goto a5
c5:
	if Z == l2 {
		aR = 1
		goto g
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pl = m.G36
	if hL != pl {
		goto db
	}
	dV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dV != eK {
		goto dc
	}
	c7 = int32(uint32(dV) >> 3)
dd:
	if c7 == 0 {
		aR = 1
		goto g
	}
	if c7 == 1 {
		goto da
	}
	hR = c7<<2 + 8
	eL = c7
	eM = Z + hR
	eN = l2 + hR
de:
	pm = *(*int32)(unsafe.Add(a, uint32(eM)))
	pn = *(*int32)(unsafe.Add(a, uint32(eN)))
	hS = pm - pn
	if uint32(eL) < 2 {
		goto df
	}
	hT = -4
	if hS == 0 {
		eL = eL + -1
		eM = eM + hT
		eN = eN + hT
		goto de
	}
df:
	aR = base.B2i32(hS == 0)
	goto g
db:
	po = m.G35
	if hL != po {
		goto a1
	}
	pp = Fn8259(m, Z, l2)
	a = m.M
	eO = pp
	goto a5
dc:
	hM = 3
	hN = dV & hM
	if hN != eK&hM {
		aR = 0
		goto g
	}
	hO = 0
	hP = 3
	hQ = int32(uint32(dV) >> (uint(hP) % 32))
	if base.B2i32(hQ-int32(uint32(eK)>>(uint(hP)%32)) != hO)&base.B2i32(hN != 1) != 0 {
		aR = hO
		goto g
	}
	c7 = hQ
	goto dd
a6:
	aS = 0
	aT = 3096
	goto f
p:
	b1 = Fn8133(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b1
	if b1 == 0 {
		goto a7
	}
	b2 = Fn8185(m, b1, ak, 1)
	a = m.M
	if b2 == 0 {
		goto a7
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ij {
		goto a8
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ik
	if ik != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
a8:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eV
	pI = Fn8201(m, l1, -1, b2, 1)
	a = m.M
	if eV <= pI {
		goto dg
	}
	fV = aQ
	fW = eV
	fX = 3097
	fY = ak
	fZ = b2
	goto O
c6:
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ == 0 {
		goto dh
	}
	pw = m.G11
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = m.Env.PyErr_GivenExceptionMatches(m, hZ, px)
	a = m.M
	if py == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	h0 = Fn7969(m, eQ)
	a = m.M
	if h0 == 0 {
		goto a6
	}
	aG = h0
	goto a3
c7:
	eR = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < h1 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = h1 + 1
di:
	h2 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < h2 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = h2 + 1
dj:
	h3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < h3 {
		goto a9
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = h4
	if h4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a9:
	c9 = eR
	b0 = eS
	h5 = b + 144
	h6 = 2
	goto c8
c9:
	pC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pD = m.G20
	if pC != pD {
		goto dk
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ib <= dW {
		goto ba
	}
	if dW <= ib>>1 {
		goto ba
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ic {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ic + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dW + 1
	pE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(pE+dW<<2))) = aH
q:
	ih = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ih {
		goto p
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ii
	if ii != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto p
dk:
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	eU = 0
	dX = m.Env.PyObject_VectorcallMethod(m, pH, b+144, int32(-2147483646), eU)
	a = m.M
	if dX == eU {
		aS = eU
		aT = eT
		goto f
	}
	ie = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < ie {
		goto q
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = ig
	if ig != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	goto q
ba:
	id = 0
	pF = m.Env.PyList_Append(m, l1, aH)
	a = m.M
	if pF < id {
		aS = id
		aT = eT
		goto f
	}
	goto q
a7:
	io = 0
	J = aQ
	K = io
	L = 3097
	N = ak
	O = eP
	P = io
	goto b
dg:
	il = *(*int32)(unsafe.Add(a, uint32(b2)))
	if !(il <= 1073741823) {
		Q = aQ
		c = 0
		d = ak
		goto d
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = im
	in = 0
	if im != 0 {
		Q = aQ
		c = in
		d = ak
		goto d
	}
	eY = aQ
	eZ = in
	e0 = ak
	e1 = b2
	goto S
aF:
	*(*int32)(unsafe.Add(a, uint32(iA))) = iB + 1
	eW = iz
	goto aG
cO:
	iv = m.G1
	iw = iv + 836892
	ix = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[178])))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < iy {
		eW = iw
		goto aG
	}
	iz = iw
	iA = ix
	iB = iy
	goto aF
cP:
	iC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iC {
		goto bb
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iD
	if iD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bb:
	iE = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < iE {
		goto bc
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = iF
	if iF != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bc:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	pJ = Fn8201(m, l1, -1, b3, 1)
	a = m.M
	if !(eX <= pJ) {
		af = 0
		ap = l0
		aq = af
		ar = af
		as = af
		at = b
		au = b3
		av = R
		aw = 3087
		ax = af
		ay = af
		az = af
		aA = eX
		aB = af
		aC = af
		aD = af
		aE = af
		aF = af
		goto c
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iG {
		goto bd
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iH
	if iH != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bd:
	iI = 0
	dY = Fn8185(m, R, l0, iI)
	a = m.M
	if dY == 0 {
		iJ = 0
		J = l0
		K = R
		L = 3089
		N = iI
		O = iJ
		P = iJ
		goto b
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(iK <= 1073741823) {
		Q = dY
		c = R
		d = 0
		goto d
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iL
	iM = 0
	if iL != 0 {
		Q = dY
		c = R
		d = iM
		goto d
	}
	eY = dY
	eZ = R
	e0 = iM
	e1 = l0
	goto S
be:
	pZ = m.G5
	if l3 != pZ {
		goto dm
	}
	b4 = Fn8133(m, l1, -1, 1)
	a = m.M
	if b4 == 0 {
		goto bf
	}
	i9 = m.Env.PyObject_Size(m, b4)
	a = m.M
	if i9 != -1 {
		goto dn
	}
	eb = U
	ec = c
	ed = 3104
	ee = d
	ef = f
	eg = 0
	eh = b4
	goto n
do:
	i2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < i2 {
		goto bg
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = i3
	if i3 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bg:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e5
	i4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+56))
	if i5 == e5 {
		goto dp
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+4))
	if i6 != 0 {
		goto dq
	}
dp:
	pS = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pS
	pT = m.G1
	pU = m.G10
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = m.Env.PyErr_Format(m, pV, pT+67404, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	J = Q
	K = c
	L = 3103
	N = d
	O = dd
	P = e5
	goto b
cA:
	iO = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[179])))
	e3 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[184])))
	pO = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	db = m.Env.X_PyDict_GetItem_KnownHash(m, pN, e3, pO)
	a = m.M
	if db == 0 {
		goto dr
	}
	iP = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < iP {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = iP + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = db
	dc = db
dt:
	iR = 0
	iS = m.Env.PySequence_Contains(m, dc, a0)
	a = m.M
	if iR <= iS {
		goto du
	}
	iT = 3100
	iU = iR
dv:
	eb = Q
	ec = c
	ed = iT
	ee = d
	ef = aU
	eg = iU
	eh = a0
	goto n
du:
	iV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iV {
		goto bh
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iW
	if iW != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bh:
	iX = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iX {
		goto bi
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = iY
	if iY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bi:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iZ
	if iS == 1 {
		goto dw
	}
	U = Q
	f = aU
	goto be
dr:
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto bj
	}
	pP = m.G11
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = m.Env.PyErr_GivenExceptionMatches(m, iQ, pQ)
	a = m.M
	if pR != 0 {
		goto dx
	}
	nm = Q
	nn = c
	no = 3100
	np = d
	nq = aU
	nr = a0
	goto ao
bj:
	e4 = Fn7969(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e4
	if e4 != 0 {
		dc = e4
		goto dt
	}
	iT = 3100
	iU = 0
	goto dv
dx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
dw:
	dd = Fn8133(m, Q, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dd
	if dd != 0 {
		goto do
	}
	i0 = 3102
	i1 = iZ
	goto cB
dq:
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[188])))
	e6 = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, Q, pY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e6
	if e6 == 0 {
		J = Q
		K = c
		L = 3103
		N = d
		O = dd
		P = 0
		goto b
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < i7 {
		goto bk
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i8
	if i8 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	U = e6
	f = dd
	goto be
bf:
	J = U
	K = c
	L = 3104
	N = d
	O = f
	P = 0
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	p0 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[189])))
	p1 = m.G5
	if de != p1 {
		goto dy
	}
	p2 = m.G5
	if l5 != p2 {
		goto r
	}
X:
	qc = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[190])))
	jl = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < jl {
		g = e9
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = jl + 1
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[190])))
	g = qe
Y:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fa
	jm = 3110
	jn = m.Env.PyObject_Size(m, g)
	a = m.M
	if jn == -1 {
		goto bm
	}
	dZ = m.Env.PyLong_FromSsize_t(m, jn+7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dZ
	if dZ == 0 {
		goto bm
	}
	qf = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	qg = m.G36
	if qf != qg {
		goto dz
	}
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[191])))
	b6 = qi
	al = dZ
dA:
	fb = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if fb&1 == 0 {
		goto dB
	}
	js = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < js {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = js + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b6
	ah = b6
	i = al
dD:
	qv = m.G5
	if ah == qv {
		goto bn
	}
	jx = 1
	if ah == l2 {
		di = jx
		goto s
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qw = m.G36
	if jy != qw {
		goto dE
	}
	df = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if df != fc {
		goto dF
	}
	dg = int32(uint32(df) >> 3)
dG:
	if dg == 0 {
		di = jx
		goto s
	}
	if dg == 1 {
		goto dH
	}
	jE = dg<<2 + 8
	fe = dg
	ff = ah + jE
	fg = l2 + jE
dI:
	qx = *(*int32)(unsafe.Add(a, uint32(ff)))
	qy = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = qx - qy
	if uint32(fe) < 2 {
		dh = fh
		goto bo
	}
	jF = -4
	if fh == 0 {
		fe = fe + -1
		ff = ff + jF
		fg = fg + jF
		goto dI
	}
	dh = fh
bo:
	if dh != 0 {
		goto dJ
	}
	di = 1
s:
	jI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jI {
		goto bp
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jJ
	if jJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bp:
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jK
	if di != 0 {
		goto dK
	}
	fj = b + 148
	b8 = 0
	e = U
	dk = ag
	dl = b8
	G = b8
	D = b8
	I = b8
	dm = b8
	dn = b8
t:
	qQ = m.G5
	qR = m.G30
	qS = m.G31
	j1 = base.B2i32(e == qS)
	h = dk
	j = dl
	am = dm
	V = dn
bq:
	if j1|(base.B2i32(e == qR)|base.B2i32(e == qQ)) != 0 {
		j4 = j1
		goto br
	}
	j2 = 0
	j3 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if j2 <= j3 {
		j4 = j3
		goto br
	}
	dz = V
	dA = 3116
	dB = j2
u:
	p = e
	q = dz
	r = g
	o = b
	s = c
	t = dA
	u = d
	v = f
	w = h
	n = dB
	x = am
	y = i
	z = j
	A = I
	B = G
	C = D
	goto a
dm:
	jd = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < jd {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = jd + 1
dL:
	ag = l3
	goto bl
dn:
	ja = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ja {
		goto bs
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jb
	if jb != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bs:
	jc = m.Env.PyLong_FromSsize_t(m, i9)
	a = m.M
	if jc == 0 {
		goto bf
	}
	ag = jc
	goto bl
bt:
	if jj != 0 {
		goto X
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jk {
		g = l5
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = jk + 1
	g = l5
	goto Y
r:
	je = 3106
	aI = m.Env.PyObject_RichCompare(m, l5, de, int32(2))
	a = m.M
	if aI == 0 {
		J = U
		K = c
		L = je
		N = d
		O = f
		P = ag
		goto b
	}
	p7 = m.G31
	if aI == p7 {
		goto bu
	}
	p8 = m.G30
	if aI == p8 {
		goto bu
	}
	p9 = m.G5
	if aI != p9 {
		goto dM
	}
bu:
	qa = m.G31
	e8 = base.B2i32(aI == qa)
dN:
	jf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jf {
		goto bv
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jg
	if jg != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bv:
	jh = 0
	if jh <= e8 {
		jj = e8
		goto bt
	}
	ji = 0
	a8 = U
	a9 = ji
	ba = ji
	bb = c
	bc = je
	bd = d
	be = f
	bf = ag
	bg = jh
	goto h
dy:
	e7 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	p3 = m.G35
	if e7 == p3 {
		goto r
	}
	p4 = m.G36
	if e7 != p4 {
		goto dO
	}
	if l5 == de {
		goto X
	}
	goto r
dO:
	p5 = m.G17
	if e7 != p5 {
		goto r
	}
	if l5 == de {
		goto X
	}
	p6 = m.Env.PyUnicode_Equal(m, l5, de)
	a = m.M
	jj = base.B2i32(p6 != 0)
	goto bt
dM:
	qb = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	e8 = qb
	goto dN
bm:
	a8 = U
	a9 = fa
	ba = g
	bb = c
	bc = jm
	bd = d
	be = f
	bf = ag
	bg = 0
	goto h
bw:
	a8 = U
	a9 = m8
	ba = g
	bb = c
	bc = 3112
	bd = d
	be = f
	bf = ag
	bg = m9
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a1
	if a1 == 0 {
		m8 = fa
		m9 = b7
		goto bw
	}
	ah = a1
	i = b7
	goto dD
dP:
	jv = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if jt != 0 {
		goto dQ
	}
	jw = jv
dR:
	qu = m.Env.PyLong_FromLong(m, jw+1)
	a = m.M
	a1 = qu
	b7 = al
	goto m
dS:
	qr = m.G35
	if jq != qr {
		goto dT
	}
	sl = *(*float64)(unsafe.Add(a, uint32(b5)+8))
	qs = m.Env.PyFloat_FromDouble(m, base.F64_add(sl, float64(1)))
	a = m.M
	a1 = qs
	b7 = b5
	goto m
dz:
	jo = 0
	qj = Fn8251(m, b+156)
	a = m.M
	if !(jo <= qj) {
		jp = 0
		nb = U
		nc = jp
		nd = g
		ne = c
		nf = jm
		ng = d
		nh = f
		ni = ag
		nj = jp
		nk = jo
		goto cx
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jq = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	qk = m.G36
	ql = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[191])))
	if jq != qk {
		goto dS
	}
	b6 = jr
	al = b5
	goto dA
dB:
	jt = fb & 2
	ju = int32(uint32(fb) >> 3)
	if ju == 1 {
		goto dP
	}
	if ju != 2 {
		goto dU
	}
	sj = int64(*(*uint32)(unsafe.Add(a, uint32(al)+16)))
	sk = int64(*(*uint32)(unsafe.Add(a, uint32(al)+12)))
	n7 = sj<<30 | sk
	if jt != 0 {
		goto dV
	}
	n8 = n7
dW:
	qm = m.Env.PyLong_FromLongLong(m, n8+1)
	a = m.M
	a1 = qm
	b7 = al
	goto m
dU:
	qn = m.G36
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+48))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = m.T0[qp].(func(*base.Module, int32, int32) int32)(m, al, b6)
	a = m.M
	a1 = qq
	b7 = al
	goto m
dV:
	n8 = 0 - n7
	goto dW
dT:
	qt = m.Env.PyNumber_Add(m, b5, jr)
	a = m.M
	a1 = qt
	b7 = b5
	goto m
dQ:
	jw = 0 - jv
	goto dR
v:
	di = int32(uint32(d0^-1) >> 31)
	goto s
dH:
	qD = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	qE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dh = qD - qE
	goto bo
bx:
	jG = 0
	if fi < jG {
		m8 = jG
		m9 = i
		goto bw
	}
	di = fi
	goto s
bn:
	qB = m.Env.PyObject_RichCompare(m, ah, l2, int32(5))
	a = m.M
	qC = Fn8148(m, qB)
	a = m.M
	fi = qC
	goto bx
dE:
	qz = m.G35
	if jy != qz {
		goto bn
	}
	qA = Fn8356(m, ah, l2)
	a = m.M
	fi = qA
	goto bx
dF:
	jz = 3
	fd = df & jz
	jA = fc & jz
	if !(uint32(fd) <= uint32(jA)) {
		d0 = -1
		goto v
	}
	if !(uint32(jA) <= uint32(fd)) {
		d0 = 1
		goto v
	}
	jB = 3
	jC = int32(uint32(df) >> (uint(jB) % 32))
	jD = (jC - int32(uint32(fc)>>(uint(jB)%32))) * (1 - fd)
	if jD != 0 {
		d0 = jD
		goto v
	}
	dg = jC
	goto dG
dJ:
	if df&2 != 0 {
		goto dX
	}
	jH = dh
dY:
	d0 = jH
	goto v
dX:
	jH = 0 - dh
	goto dY
dK:
	qF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[192])))
	aV = Fn7955(m, qG)
	a = m.M
	if aV == 0 {
		a8 = U
		a9 = jK
		ba = g
		bb = c
		bc = 3113
		bd = d
		be = f
		bf = ag
		bg = i
		goto h
	}
	qH = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[193])))
	qI = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(qI)+72))
	if jM == 0 {
		goto dZ
	}
	qJ = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, aV, jL)
	a = m.M
	aJ = qJ
d0:
	if aJ != 0 {
		goto d1
	}
	a2 = 0
	ap = U
	aq = a2
	ar = g
	as = a2
	at = b
	au = aV
	av = c
	aw = 3113
	ax = d
	ay = f
	az = ag
	aA = a2
	aB = i
	aC = a2
	aD = a2
	aE = a2
	aF = a2
	goto c
dZ:
	qK = m.Env.PyObject_GetAttr(m, aV, jL)
	a = m.M
	aJ = qK
	goto d0
d1:
	jN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jN {
		goto by
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jO
	if jO != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
by:
	qL = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	qM = m.G43
	if qL == qM {
		goto d2
	}
	fm = 0
	dj = aJ
	jT = b + 148
	jU = -2147483647
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fm
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = qO
	jV = Fn7958(m, dj, jT, jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jV
	Fn7932(m, fm)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jW {
		b9 = jV
		goto d4
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = jX
	if jX != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
d5:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b9 = qP
d4:
	jY = 3113
	if b9 != 0 {
		goto d6
	}
	a8 = U
	a9 = 0
	ba = g
	bb = c
	bc = jY
	bd = d
	be = f
	bf = ag
	bg = i
	goto h
d2:
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < jP {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = jP + 1
d7:
	jQ = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < jQ {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = jQ + 1
d8:
	jR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jR {
		goto bz
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jS
	if jS != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bz:
	fm = fl
	dj = fk
	jT = b + 144
	jU = 2
	goto d3
d6:
	fn = 0
	Fn8001(m, b9, fn, fn)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jZ {
		goto bA
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = j0
	if j0 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	a8 = U
	a9 = fn
	ba = g
	bb = c
	bc = jY
	bd = d
	be = f
	bf = ag
	bg = i
	goto h
w:
	dz = V
	dA = 3117
	dB = fo
	goto u
Z:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3120
	u = d
	v = f
	w = h
	n = fL
	x = l
	y = i
	z = j
	A = I
	B = G
	C = D
	goto a
bB:
	cD = e
	cE = k
	cF = g
	cG = ab
	cH = b
	cI = c
	cJ = 3121
	cK = d
	cL = f
	cM = h
	cN = l
	cO = i
	cP = S
	cQ = I
	cR = G
	cS = D
	goto j
d9:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = m6
	u = d
	v = f
	w = h
	n = m7
	x = l
	y = i
	z = S
	A = I
	B = G
	C = D
	goto a
bC:
	goto d9
bD:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = m1
	dk = m0
	dl = m2
	G = m3
	D = m4
	I = m5
	dm = l
	dn = k
	goto t
bE:
	m0 = ea
	m1 = e
	m2 = S
	m3 = G
	m4 = D
	m5 = I
	goto bD
br:
	aa = Fn8133(m, l1, -1, 1)
	a = m.M
	if j4 == 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	fo = 0
	if aa == fo {
		goto w
	}
	j5 = m.Env.PyObject_Size(m, aa)
	a = m.M
	if j5 == -1 {
		goto w
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < j6 {
		goto bF
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = j7
	if j7 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bF:
	ca = m.Env.PyLong_FromSsize_t(m, j5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ca
	if ca == 0 {
		goto w
	}
	k = Fn8341(m, l2, ca)
	a = m.M
	if k == 0 {
		goto w
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < j8 {
		goto bG
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = j9
	if j9 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bG:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ka
	if V == ka {
		goto aa
	}
	kb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kb {
		goto aa
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kc
	if kc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aa:
	l = Fn8341(m, k, i)
	a = m.M
	if l != 0 {
		goto eb
	}
	dz = k
	dA = 3118
	dB = fo
	goto u
bH:
	if mL == 0 {
		goto ec
	}
	mM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mM {
		ab = S
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = mM + 1
	ab = S
ab:
	sd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	se = m.G20
	if sd != se {
		goto ed
	}
	mO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if mO <= d8 {
		goto bI
	}
	if d8 <= mO>>1 {
		goto bI
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mP {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = mP + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d8 + 1
	sf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(sf+d8<<2))) = ab
x:
	mT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mT {
		goto bJ
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mU
	if mU != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bJ:
	cm = Fn8133(m, l1, -1, 1)
	a = m.M
	if cm != 0 {
		goto ef
	}
	m6 = 3122
	m7 = fr
	goto bC
ac:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3126
	u = d
	v = f
	w = h
	n = fJ
	x = l
	y = i
	z = j
	A = an
	B = G
	C = D
	goto a
bK:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3133
	u = d
	v = f
	w = h
	n = 0
	x = l
	y = i
	z = j
	A = ai
	B = cj
	C = E
	goto a
bL:
	p = mF
	q = k
	r = g
	o = b
	s = c
	t = mG
	u = d
	v = f
	w = h
	n = 0
	x = l
	y = i
	z = mH
	A = mK
	B = mI
	C = mJ
	goto a
ea:
	if aa != 0 {
		goto eg
	}
	dz = V
	dA = 3140
	dB = 0
	goto u
eb:
	if am == 0 {
		goto ad
	}
	kd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kd {
		goto ad
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ke
	if ke != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ad:
	aK = 0
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[195])))
	kf = Fn8357(m, l, qU)
	a = m.M
	if !(aK <= kf) {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = 3119
		u = d
		v = f
		w = h
		n = aK
		x = l
		y = i
		z = j
		A = I
		B = G
		C = D
		goto a
	}
	if kf == 0 {
		goto eh
	}
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kg
	kh = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[179])))
	fp = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[185])))
	qW = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, qV, fp, qW)
	a = m.M
	if do == kg {
		goto ei
	}
	ki = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ki {
		aL = do
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = ki + 1
	aL = do
bM:
	q0 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	q1 = m.G43
	if q0 == q1 {
		goto ej
	}
	dp = aL
	kp = 0
	kq = -2147483647
	kr = fj
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kp
	S = Fn7958(m, dp, kr, kq)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d2 == 0 {
		goto ae
	}
	ks = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < ks {
		goto ae
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = kt
	if kt != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ku = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ku {
		goto bN
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = kv
	if kv != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bN:
	fr = 0
	if S == fr {
		fL = fr
		goto Z
	}
	if j == 0 {
		goto af
	}
	kw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kw {
		goto af
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kx
	if kx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	q2 = m.G31
	if S == q2 {
		goto bO
	}
	q3 = m.G30
	if S == q3 {
		goto bO
	}
	q4 = m.G5
	if S != q4 {
		goto el
	}
bO:
	q5 = m.G31
	mL = base.B2i32(S == q5)
	goto bH
eh:
	kz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(kz)+56))
	if fs == 0 {
		goto bP
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	if q6 == 0 {
		goto bP
	}
	kA = 3125
	kB = m.G5
	dq = m.Env.PySlice_New(m, kB, l, kB)
	a = m.M
	if dq != 0 {
		goto em
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = kA
	u = d
	v = f
	w = h
	n = aK
	x = l
	y = i
	z = j
	A = I
	B = G
	C = D
	goto a
ei:
	kj = m.Env.PyErr_Occurred(m)
	a = m.M
	if kj == 0 {
		goto en
	}
	qX = m.G11
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_GivenExceptionMatches(m, kj, qY)
	a = m.M
	if qZ == 0 {
		fL = aK
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	kk = Fn7969(m, fp)
	a = m.M
	if kk == 0 {
		fL = aK
		goto Z
	}
	aL = kk
	goto bM
ej:
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d1
	fq = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < kl {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = kl + 1
eo:
	km = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < km {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = km + 1
ep:
	kn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kn {
		goto bQ
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ko
	if ko != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bQ:
	dp = fq
	kp = d1
	kq = 2
	kr = b + 144
	goto ek
el:
	ky = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if 0 <= ky {
		mL = ky
		goto bH
	}
	mF = e
	mG = 3121
	mH = S
	mI = G
	mJ = D
	mK = I
	goto bL
bP:
	r0 = *(*int32)(unsafe.Add(a, uint32(kz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r0
	r1 = m.G1
	r2 = m.G10
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_Format(m, r3, r1+67404, b+32)
	a = m.M
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3125
	u = d
	v = f
	w = h
	n = aK
	x = l
	y = i
	z = j
	A = I
	B = G
	C = D
	goto a
em:
	q7 = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	an = m.T0[q7].(func(*base.Module, int32, int32) int32)(m, e, dq)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < kC {
		goto bR
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kD
	if kD != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bR:
	if an == 0 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = kA
		u = d
		v = f
		w = h
		n = aK
		x = l
		y = i
		z = j
		A = I
		B = G
		C = D
		goto a
	}
	if I == 0 {
		goto ag
	}
	kE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kE {
		goto ag
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kF
	if kF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	kG = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[179])))
	ft = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[196])))
	q9 = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	dr = m.Env.X_PyDict_GetItem_KnownHash(m, q8, ft, q9)
	a = m.M
	if dr == 0 {
		goto eq
	}
	kH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < kH {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = kH + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dr
	a3 = dr
es:
	rd = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[197])))
	re = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(re)+72))
	if kL == 0 {
		goto et
	}
	rf = m.T0[kL].(func(*base.Module, int32, int32) int32)(m, a3, kK)
	a = m.M
	aM = rf
eu:
	if aM == 0 {
		fJ = aK
		goto ac
	}
	kM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kM {
		goto bS
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kN
	if kN != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bS:
	rh = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ri = m.G43
	if rh == ri {
		goto ev
	}
	cb = aM
	a4 = 0
	kS = -2147483647
	kT = fj
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a4
	rj = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ds
	if ds == 0 {
		fy = cb
		fz = a4
		goto ex
	}
	kU = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kU {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = kU + 1
ey:
	a5 = m.Env.PyObject_Vectorcall(m, cb, kT, kS, ds)
	a = m.M
	if a4 == 0 {
		goto ah
	}
	kV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kV {
		goto ah
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kW
	if kW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ah:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kX = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < kX {
		goto bT
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = kY
	if kY != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kZ {
		goto bU
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = k0
	if k0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bU:
	if a5 != 0 {
		goto ez
	}
	k1 = 0
	fy = k1
	fz = k1
ex:
	k2 = 0
	k3 = 3126
	if fz != 0 {
		bh = e
		bi = k
		bj = g
		bk = k2
		bl = fy
		bm = c
		bn = k3
		bo = d
		bp = f
		bq = h
		br = fz
		bs = l
		bt = i
		bu = j
		bv = an
		bw = G
		bx = D
		goto l
	}
	cn = e
	co = k
	cp = g
	cq = k2
	cr = fy
	cs = c
	ct = k3
	cu = d
	cv = f
	cw = h
	cx = l
	cy = i
	cz = j
	cA = an
	cB = G
	cC = D
	goto k
eq:
	kI = m.Env.PyErr_Occurred(m)
	a = m.M
	if kI == 0 {
		goto bV
	}
	ra = m.G11
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	rc = m.Env.PyErr_GivenExceptionMatches(m, kI, rb)
	a = m.M
	if rc != 0 {
		goto eA
	}
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kJ
	fJ = kJ
	goto ac
bV:
	fu = Fn7969(m, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fu
	if fu == 0 {
		fJ = aK
		goto ac
	}
	a3 = fu
	goto es
eA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bV
et:
	rg = m.Env.PyObject_GetAttr(m, a3, kK)
	a = m.M
	aM = rg
	goto eu
ev:
	fv = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < kO {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = kO + 1
eB:
	kP = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < kP {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = kP + 1
eC:
	kQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kQ {
		goto bW
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kR
	if kR != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bW:
	cb = fv
	a4 = fw
	kS = 2
	kT = b + 144
	goto ew
ez:
	if G == 0 {
		goto ai
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < k4 {
		goto ai
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = k5
	if k5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	k6 = 3127
	k7 = 0
	k8 = m.Env.PyObject_Size(m, a5)
	a = m.M
	if k8 == -1 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = k6
		u = d
		v = f
		w = h
		n = k7
		x = l
		y = i
		z = j
		A = an
		B = a5
		C = D
		goto a
	}
	cc = m.Env.PyLong_FromSsize_t(m, k8)
	a = m.M
	if cc == 0 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = k6
		u = d
		v = f
		w = h
		n = k7
		x = l
		y = i
		z = j
		A = an
		B = a5
		C = D
		goto a
	}
	d3 = Fn8358(m, cc, k)
	a = m.M
	if d3 == 0 {
		bC = e
		bD = k
		bE = g
		bF = cc
		bG = b
		bH = c
		bI = 3127
		bJ = d
		bK = f
		bL = h
		bM = 0
		bN = l
		bO = i
		bP = j
		bQ = an
		bR = a5
		bS = D
		goto i
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < k9 {
		goto bX
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = la
	if la != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bX:
	if D == 0 {
		goto aj
	}
	lb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lb {
		goto aj
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lc
	if lc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	cd = 0
	ld = 3128
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[195])))
	le = Fn8327(m, d3, rl)
	a = m.M
	if !(cd <= le) {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = ld
		u = d
		v = f
		w = h
		n = cd
		x = l
		y = i
		z = j
		A = an
		B = a5
		C = d3
		goto a
	}
	lf = le
	E = d3
	H = an
	F = a5
eD:
	if lf == 0 {
		goto eE
	}
	lg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+56))
	if lh == 0 {
		goto eF
	}
	li = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	if li != 0 {
		goto eG
	}
eF:
	rm = *(*int32)(unsafe.Add(a, uint32(lg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rm
	rn = m.G1
	ro = m.G10
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	rq = m.Env.PyErr_Format(m, rp, rn+67404, b+64)
	a = m.M
eH:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3131
	u = d
	v = f
	w = h
	n = cd
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
eI:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = ld
	u = d
	v = f
	w = h
	n = 0
	x = l
	y = i
	z = j
	A = ai
	B = cj
	C = d7
	goto a
bY:
	rR = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[197])))
	rS = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(rS)+72))
	if lU == 0 {
		goto eJ
	}
	rT = m.T0[lU].(func(*base.Module, int32, int32) int32)(m, a6, lT)
	a = m.M
	aN = rT
eK:
	if aN != 0 {
		goto eL
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3132
	u = d
	v = f
	w = h
	n = cd
	x = l
	y = i
	z = j
	A = ai
	B = F
	C = E
	goto a
eE:
	ce = Fn8133(m, l1, -1, 1)
	a = m.M
	if ce != 0 {
		goto eM
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3134
	u = d
	v = f
	w = h
	n = cd
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
eN:
	lj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lj {
		goto bZ
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = lk
	if lk != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bZ:
	ll = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[179])))
	fA = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[196])))
	ru = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, rt, fA, ru)
	a = m.M
	if dt == 0 {
		goto eO
	}
	lm = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < lm {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = lm + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	a6 = dt
	goto bY
eG:
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[188])))
	ai = m.T0[li].(func(*base.Module, int32, int32) int32)(m, H, rs)
	a = m.M
	if ai != 0 {
		goto eN
	}
	goto eH
eO:
	ln = m.Env.PyErr_Occurred(m)
	a = m.M
	if ln == 0 {
		goto b0
	}
	rv = m.G11
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = m.Env.PyErr_GivenExceptionMatches(m, ln, rw)
	a = m.M
	if rx != 0 {
		goto eQ
	}
	lo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lo
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3132
	u = d
	v = f
	w = h
	n = lo
	x = l
	y = i
	z = j
	A = ai
	B = F
	C = E
	goto a
b0:
	fB = Fn7969(m, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fB
	if fB != 0 {
		a6 = fB
		goto bY
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3132
	u = d
	v = f
	w = h
	n = cd
	x = l
	y = i
	z = j
	A = ai
	B = F
	C = E
	goto a
eQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b0
eM:
	cf = Fn8185(m, ce, F, 1)
	a = m.M
	if cf == 0 {
		lp = 0
		bh = e
		bi = k
		bj = g
		bk = lp
		bl = lp
		bm = c
		bn = 3134
		bo = d
		bp = f
		bq = h
		br = ce
		bs = l
		bt = i
		bu = j
		bv = H
		bw = F
		bx = E
		goto l
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < lq {
		goto b1
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = lr
	if lr != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
b1:
	ls = 0
	ry = Fn8201(m, l1, -1, cf, 1)
	a = m.M
	if !(ls <= ry) {
		ap = e
		aq = k
		ar = g
		as = ls
		at = b
		au = cf
		av = c
		aw = 3134
		ax = d
		ay = f
		az = h
		aA = l
		aB = i
		aC = j
		aD = H
		aE = F
		aF = E
		goto c
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lt {
		goto b2
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = lu
	if lu != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
b2:
	du = 3135
	cg = 0
	lv = m.Env.PyObject_Size(m, H)
	a = m.M
	if lv == -1 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = du
		u = d
		v = f
		w = h
		n = cg
		x = l
		y = i
		z = j
		A = H
		B = F
		C = E
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(lw)+56))
	if fC == 0 {
		goto b3
	}
	rz = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	if rz == 0 {
		goto b3
	}
	dv = m.Env.PyLong_FromSsize_t(m, lv)
	a = m.M
	if dv != 0 {
		goto eR
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = du
	u = d
	v = f
	w = h
	n = cg
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
b4:
	mF = W
	mG = lS
	mH = j
	mI = F
	mJ = E
	mK = H
	goto bL
b5:
	lS = 3138
	goto b4
b6:
	p = W
	q = k
	r = g
	o = b
	s = c
	t = lQ
	u = d
	v = f
	w = h
	n = lR
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
b3:
	rM = *(*int32)(unsafe.Add(a, uint32(lw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rM
	rN = m.G1
	rO = m.G10
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_Format(m, rP, rN+67404, b+48)
	a = m.M
	p = e
	q = k
	r = g
	o = b
	s = c
	t = du
	u = d
	v = f
	w = h
	n = cg
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
eR:
	lx = m.G5
	dw = m.Env.PySlice_New(m, dv, lx, lx)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ly {
		goto b7
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lz
	if lz != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
b7:
	if dw == 0 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = du
		u = d
		v = f
		w = h
		n = cg
		x = l
		y = i
		z = j
		A = H
		B = F
		C = E
		goto a
	}
	rA = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	W = m.T0[rA].(func(*base.Module, int32, int32) int32)(m, e, dw)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lA {
		goto b8
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lB
	if lB != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
b8:
	if W == 0 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = du
		u = d
		v = f
		w = h
		n = cg
		x = l
		y = i
		z = j
		A = H
		B = F
		C = E
		goto a
	}
	lC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lC {
		goto b9
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lD
	if lD != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b9:
	rB = m.G31
	if W == rB {
		goto ca
	}
	rC = m.G30
	if W == rC {
		goto ca
	}
	rD = m.G5
	if W != rD {
		goto eS
	}
ca:
	rE = m.G31
	lF = base.B2i32(W == rE)
eT:
	if lF == 0 {
		e = W
		dk = h
		dl = j
		G = F
		D = E
		I = H
		dm = l
		dn = k
		goto t
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rG = m.G20
	rH = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[181])))
	if rF != rG {
		goto eU
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if lG <= d4 {
		goto cb
	}
	if d4 <= lG>>1 {
		goto cb
	}
	lH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lH {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = lH + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d4 + 1
	rI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(rI+d4<<2))) = dx
y:
	ch = Fn8133(m, l1, -1, 1)
	a = m.M
	if ch != 0 {
		goto eW
	}
	lQ = 3139
	lR = cg
	goto b6
eU:
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	lI = 0
	d5 = m.Env.PyObject_VectorcallMethod(m, rL, b+144, int32(-2147483646), lI)
	a = m.M
	if d5 == lI {
		goto b5
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < lJ {
		goto y
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = lK
	if lK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	goto y
cb:
	rJ = m.Env.PyList_Append(m, l1, dx)
	a = m.M
	if 0 <= rJ {
		goto y
	}
	goto b5
eX:
	lS = 3137
	goto b4
eS:
	lE = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if lE < 0 {
		goto eX
	}
	lF = lE
	goto eT
eW:
	lL = m.Env.PyObject_Size(m, ch)
	a = m.M
	if lL == -1 {
		ap = W
		aq = k
		ar = g
		as = 0
		at = b
		au = ch
		av = c
		aw = 3139
		ax = d
		ay = f
		az = h
		aA = l
		aB = i
		aC = j
		aD = H
		aE = F
		aF = E
		goto c
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < lM {
		goto cc
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = lN
	if lN != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cc:
	d6 = m.Env.PyLong_FromSsize_t(m, lL)
	a = m.M
	if d6 == 0 {
		lQ = 3139
		lR = 0
		goto b6
	}
	lO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lO {
		e = W
		dk = d6
		dl = j
		G = F
		D = E
		I = H
		dm = l
		dn = k
		goto t
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lP
	if lP == 0 {
		m0 = d6
		m1 = W
		m2 = j
		m3 = F
		m4 = E
		m5 = H
		goto bD
	}
	e = W
	dk = d6
	dl = j
	G = F
	D = E
	I = H
	dm = l
	dn = k
	goto t
eJ:
	rU = m.Env.PyObject_GetAttr(m, a6, lT)
	a = m.M
	aN = rU
	goto eK
eL:
	lV = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lV {
		goto cd
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lW
	if lW != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cd:
	rV = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	rW = m.G43
	if rV == rW {
		goto eY
	}
	a7 = 0
	ci = aN
	l8 = -2147483647
	l9 = fj
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	rX = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dy
	if dy == 0 {
		fG = a7
		fH = ci
		goto e0
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ma {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = ma + 1
e1:
	cj = m.Env.PyObject_Vectorcall(m, ci, l9, l8, dy)
	a = m.M
	if a7 == 0 {
		goto ak
	}
	mb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < mb {
		goto ak
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = mc
	if mc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ak:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	md = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < md {
		goto ce
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = me
	if me != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	mf = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < mf {
		goto cf
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = mg
	if mg != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
cf:
	if cj != 0 {
		goto e2
	}
	mh = 0
	fG = mh
	fH = mh
e0:
	fI = 0
	mi = 3132
	if fH == fI {
		cn = e
		co = k
		cp = g
		cq = fG
		cr = fI
		cs = c
		ct = mi
		cu = d
		cv = f
		cw = h
		cx = l
		cy = i
		cz = j
		cA = ai
		cB = F
		cC = E
		goto k
	}
	bh = e
	bi = k
	bj = g
	bk = fG
	bl = fI
	bm = c
	bn = mi
	bo = d
	bp = f
	bq = h
	br = fH
	bs = l
	bt = i
	bu = j
	bv = ai
	bw = F
	bx = E
	goto l
eY:
	fD = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < lX {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = lX + 1
e3:
	lY = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < lY {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = lY + 1
e4:
	lZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lZ {
		goto cg
	}
	l7 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = l7
	if l7 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cg:
	a7 = fE
	ci = fD
	l8 = 2
	l9 = b + 144
	goto eZ
e2:
	mj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mj {
		goto ch
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mk
	if mk != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ch:
	ml = m.Env.PyObject_Size(m, cj)
	a = m.M
	if ml == -1 {
		goto bK
	}
	ck = m.Env.PyLong_FromSsize_t(m, ml)
	a = m.M
	if ck == 0 {
		goto bK
	}
	d7 = Fn8358(m, ck, k)
	a = m.M
	if d7 == 0 {
		ap = e
		aq = k
		ar = g
		as = 0
		at = b
		au = ck
		av = c
		aw = 3133
		ax = d
		ay = f
		az = h
		aA = l
		aB = i
		aC = j
		aD = ai
		aE = cj
		aF = E
		goto c
	}
	mm = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mm {
		goto ci
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = mn
	if mn != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ci:
	mo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mo {
		goto cj
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mp
	if mp != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cj:
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[195])))
	mq = Fn8327(m, d7, rZ)
	a = m.M
	if 0 <= mq {
		lf = mq
		E = d7
		H = ai
		F = cj
		goto eD
	}
	goto eI
eg:
	cl = Fn8185(m, aa, f, 1)
	a = m.M
	if cl == 0 {
		ap = e
		aq = V
		ar = g
		as = 0
		at = b
		au = aa
		av = c
		aw = 3140
		ax = d
		ay = f
		az = h
		aA = am
		aB = i
		aC = j
		aD = I
		aE = G
		aF = D
		goto c
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mr {
		goto ck
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ms
	if ms != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ck:
	mt = 0
	r5 = Fn8201(m, l1, -1, cl, 1)
	a = m.M
	if !(mt <= r5) {
		bh = e
		bi = V
		bj = g
		bk = 0
		bl = mt
		bm = c
		bn = 3140
		bo = d
		bp = f
		bq = h
		br = cl
		bs = am
		bt = i
		bu = j
		bv = I
		bw = G
		bx = D
		goto l
	}
	mu = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mu {
		goto cl
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = mv
	if mv != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
cl:
	r6 = m.G31
	if l4 == r6 {
		goto cm
	}
	r7 = m.G30
	if l4 == r7 {
		goto cm
	}
	r8 = m.G5
	if l4 != r8 {
		goto e5
	}
cm:
	r9 = m.G31
	my = base.B2i32(l4 == r9)
e6:
	if my == 0 {
		goto e7
	}
	mz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mz {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = mz + 1
e8:
	mE = h
e9:
	dD = e
	dE = V
	dF = g
	nF = mE
	nG = b
	dG = c
	dH = d
	dI = f
	dJ = h
	dK = am
	dL = i
	dM = j
	dN = I
	dO = G
	dP = D
	goto cy
e5:
	mw = 0
	mx = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if mw <= mx {
		my = mx
		goto e6
	}
	dz = V
	dA = 3141
	dB = mw
	goto u
e7:
	mA = m.G5
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < mB {
		mD = mA
		goto fa
	}
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(mC))) = mB + 1
	mD = mC
fa:
	mE = mD
	goto e9
ec:
	sa = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[181])))
	mN = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < mN {
		ab = fK
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = mN + 1
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[181])))
	ab = sc
	goto ab
ed:
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	mQ = 0
	d9 = m.Env.PyObject_VectorcallMethod(m, si, b+144, int32(-2147483646), mQ)
	a = m.M
	if d9 == mQ {
		goto bB
	}
	mR = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < mR {
		goto x
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = mS
	if mS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	goto x
bI:
	sg = m.Env.PyList_Append(m, l1, ab)
	a = m.M
	if 0 <= sg {
		goto x
	}
	goto bB
ef:
	mV = m.Env.PyObject_Size(m, cm)
	a = m.M
	if mV == -1 {
		bC = e
		bD = k
		bE = g
		bF = cm
		bG = b
		bH = c
		bI = 3122
		bJ = d
		bK = f
		bL = h
		bM = 0
		bN = l
		bO = i
		bP = S
		bQ = I
		bR = G
		bS = D
		goto i
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mW {
		goto cn
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mX
	if mX != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cn:
	ea = m.Env.PyLong_FromSsize_t(m, mV)
	a = m.M
	if ea == 0 {
		m6 = 3122
		m7 = 0
		goto bC
	}
	mY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mY {
		h = ea
		j = S
		am = l
		V = k
		goto bq
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mZ
	if mZ != 0 {
		h = ea
		j = S
		am = l
		V = k
		goto bq
	}
	goto bE
	goto bE
}
