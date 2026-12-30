//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p40"
	"unsafe"
)

func Fn247(m *base.Module, l0 int32) int32 {
	a := m.M
	var j9, i, ka, dx, kb, kc, kd, dy, dz, bO, cC, dA, dB, dC, dD, dE int32
	var dF, cD, ke, kf, kg, kh, cE, dG, cF, dH, ki, dI, cG, kj, dJ, kk int32
	var dK, dL, dM, dN, dO, dP, dQ, cH, L, ba, dR, dS, cI, kl, km, aZ int32
	var bP, aK, kn, ko, dT, dU, kp, dV, dW, cJ, bb, kq, kr, cK, bQ, cL int32
	var cM, bR, bS, cN, cO, bT, cP, ks, kt, dX, dY, bU, ku, bV, dZ, d0 int32
	var kv, d1, d2, cQ, bW, d3, kw, d4, d5, cR, cS, d6, d7, d8, d9, ea int32
	var cT, eb, ec, kx, ky, kz, ed, kA, ee, kB, kC, ef, bc, eg, eh, ei int32
	var ej, kD, kE, ek, kF, kG, kH, kI, cU, kJ, kK, kL, kM, cV, kN, kO int32
	var el, kP, kQ, kR, kS, kT, kU, aL, kV, kW, kX, em, a0, en, eo, kY int32
	var kZ, k0, ep, eq, bX, k1, k2, a1, er, k3, k4, k5, es, et, eu, k6 int32
	var k7, aM, ev, k8, ew, a2, cW, cX, cY, cZ, c0, k9, la, lb, ex, ey int32
	var ez, eA, eB, lc, ld, n, eC, bY, N, eD, eE, eF, eG, X, eH, eI int32
	var eJ, le, ah, eK, lf, lg, eL, eM, lh, li, aN, lj, eN, eO, lk, ll int32
	var lm, eP, eQ, eR, eS, eT, eU, eV, eW, ln, lo, a3, eX, eY, lp, lq int32
	var lr, eZ, e0, bZ, ls, lt, lu, lv, a4, e1, e2, lw, lx, ly, e3, e4 int32
	var b0, e5, lz, lA, aO, lB, c1, e6, lC, lD, lE, e7, e8, lF, lG, ap int32
	var lH, e9, lI, fa, lJ, lK, s, fb, fc, b1, bd, lL, lM, aq, lN, fd int32
	var lO, fe, lP, lQ, O, ff, fg, lR, lS, ar, lT, fh, lU, fi, lV, lW int32
	var R, fj, fk, c2, lX, lY, as, fl, lZ, fm, l1, fn, l2, l3, p, fo int32
	var fp, l4, l5, at, l6, fq, l7, fr, l8, l9, t, b2, b3, fs, ft, ma int32
	var mb, au, mc, fu, md, fv, me, mf, E, fw, fx, fy, mg, mh, av, mi int32
	var fz, mj, fA, mk, ml, P, fB, fC, c3, fD, d, mm, fE, fF, fG, mn int32
	var mo, fH, mp, mq, fI, mr, ms, fJ, mt, mu, fK, mv, mw, fL, mx, my int32
	var fM, mz, mA, fN, mB, mC, fO, mD, mE, fP, mF, mG, fQ, mH, mI, fR int32
	var mJ, mK, fS, mL, mM, mN, fT, mO, fU, fV, fW, mP, fX, fY, fZ, f0 int32
	var mQ, f1, f2, f3, mR, f4, f5, f6, mS, f7, f8, f9, mT, ga, gb, gc int32
	var mU, mV, mW, mX, mY, gd, ge, gf, mZ, c4, b4, gg, aw, gh, m0, m1 int32
	var m2, gi, gj, k, be, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, gk int32
	var gl, gm, nd, c5, b5, gn, ax, gp, gq, ne, nf, ng, gr, gs, bf, nh int32
	var ni, nj, nk, ay, nl, nm, c6, gt, b6, gu, nn, no, np, gv, gw, nq int32
	var nr, az, ns, gx, nt, gy, nu, nv, j, gz, gA, nw, nx, aA, ny, gB int32
	var nz, gC, nA, nB, l, gD, gE, nC, nD, aB, nE, gF, nF, gG, nG, nH int32
	var o, gH, gI, nI, nJ, aC, nK, gJ, nL, gK, nM, nN, q, gL, gM, nO int32
	var nP, aD, nQ, gN, nR, gO, nS, nT, u, gP, gQ, b7, b8, nU, nV, aE int32
	var gR, nW, gS, nX, gT, nY, nZ, F, gU, gV, n0, n1, aF, n2, gW, n3 int32
	var gX, n4, n5, Q, gY, gZ, bg, g0, e, n6, g1, g2, g3, n7, g4, g5 int32
	var g6, n8, g7, g8, g9, n9, oa, ha, ob, oc, hb, od, oe, hc, of, og int32
	var hd, oh, oi, he, oj, ok, hf, ol, hg, hh, hi, om, on, hj, oo, op int32
	var hk, oq, hl, hm, hn, ho, or, hp, hq, hr, os, hs, ht, hu, ot, ou int32
	var ov, ow, ox, hv, hw, hx, oy, c7, b9, hy, aG, hz, hA, oz, oA, oB int32
	var hB, hC, aH, hD, hE, hF, oC, oD, oE, hG, hH, oF, oG, oH, hI, hJ int32
	var bh, oI, oJ, oK, oL, S, oM, ca, oN, oO, hK, c8, oP, oQ, hL, oR int32
	var oS, c9, hM, oT, oU, oV, hN, hO, oW, oX, aP, hP, oY, oZ, a5, hQ int32
	var o0, o1, hR, hS, hT, hU, bi, o2, o3, o4, o5, T, o6, cb, o7, o8 int32
	var hV, da, o9, pa, hW, pb, pc, db, hX, pd, pe, pf, hY, hZ, pg, ph int32
	var aQ, h0, pi, pj, a6, h1, pk, pl, h2, h3, h4, h5, bj, pm, pn, po int32
	var pp, U, pq, cc, pr, ps, h6, dc, pt, pu, h7, pv, pw, dd, h8, px int32
	var py, pz, h9, ia, pA, pB, aR, ib, pC, pD, a7, ic, pE, pF, id, ie int32
	var ig, ih, bk, pG, pH, pI, pJ, V, pK, cd, pL, pM, ii, de, pN, pO int32
	var ij, pP, pQ, df, ik, pR, pS, pT, il, im, pU, pV, aS, in, pW, pX int32
	var a8, io, pY, pZ, ip, iq, ir, is, bl, p0, p1, p2, p3, aT, p4, bm int32
	var it, p5, p6, p7, iu, iv, iw, p8, p9, ai, dg, qa, qb, aI, qc, qd int32
	var aJ, qe, ix, qf, iy, qg, qh, aU, iz, iA, iB, qi, iC, iD, iE, iF int32
	var iG, iH, iI, iJ, dh, qj, iK, qk, ql, iL, bn, qm, qn, qo, qp, aV int32
	var qq, iM, iN, qr, qs, qt, iO, iP, bo, qu, qv, qw, qx, W, qy, ce int32
	var qz, qA, iQ, iR, qB, qC, iS, qD, qE, iT, iU, qF, qG, qH, iV, iW int32
	var iX, iY, di, qI, iZ, qJ, qK, i0, i1, i2, i3, dj, qL, i4, qM, qN int32
	var i5, bp, qO, qP, qQ, qR, aW, qS, i6, i7, qT, qU, qV, i8, i9, a9 int32
	var ja, jb, qW, qX, qY, jc, jd, f, g, h, je, cf, dk, aX, jf, jg int32
	var jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, dl, dm, dn, do int32
	var v, dp, dq, dr, jt, ju, jv, jw, jx, jy, jz, jA, G, H, I, J int32
	var K, ds, bq, br, bs, cg, aj, ak, al, am, an, ao, jB, jC, jD, jE int32
	var jF, jG, jH, jI, r, w, x, y, z, A, B, C, D, jJ, jK, ch int32
	var ci, cj, ck, cl, cm, cn, co, jL, jM, bt, bu, bv, bw, bx, by, bz int32
	var Y, Z, aa, ab, ac, ad, ae, jN, jO, bA, bB, bC, aY, bD, bE, jP int32
	var jQ, cp, cq, cr, cs, ct, jR, jS, bF, bG, bH, bI, cu, cv, cw, cx int32
	var jT, jU, bJ, bK, bL, cy, cz, cA, jV, jW, bM, bN, af, ag, jX, jY int32
	var jZ, qZ, q0, q1, dt, du, j0, j1, j2, j3, b, c, q2, j4, q3, q4 int32
	var dv, j5, cB, q5, j6, j7, q6, q7, q8, q9, ra, rb, j8, dw int32
	_, _, _, _, _, _, _, _, _, _, _, _ = ki, lj, lB, nl, oM, o6, pq, pK, p4, qq, qy, qS
	j9 = m.G0
	i = j9 - 256
	m.G0 = i
	ka = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[0])))
	if dx == 0 {
		goto a4
	}
	if dx != l0 {
		goto a5
	}
	dw = 0
x:
	m.G0 = i + 256
	return dw
a4:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dy {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dy + 1
a6:
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[0]))) = l0
	bO = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[1]))) = bO
	cC = 0
	if bO != 0 {
		goto a7
	}
	b = cC
	c = 1
a:
	q2 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[0])))
	if j4 == 0 {
		goto a8
	}
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[1])))
	if b^1|base.B2i32(q4 == 0) != 0 {
		cB = j4
		goto a9
	}
	dv = m.G1
	Fn268(m, dv+833, c, dv+874)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[0])))
	if j5 == 0 {
		goto g
	}
	cB = j5
a9:
	q5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[0]))) = 0
	j6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < j6 {
		goto g
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = j7
	if j7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
g:
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[0])))
	if rb != 0 {
		goto ba
	}
	j8 = -1
bb:
	dw = j8
	goto x
a5:
	kb = m.G1
	kc = m.G6
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	m.Env.PyErr_SetString(m, kd, kb+90858)
	a = m.M
	dw = -1
	goto x
a7:
	dA = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dA {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dA + 1
bc:
	dB = m.G1
	dC = m.Env.PyImport_AddModuleRef(m, dB+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[2]))) = dC
	if dC == 0 {
		b = cC
		c = 1
		goto a
	}
	dD = m.G1
	dE = m.Env.PyImport_AddModuleRef(m, dD+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[3]))) = dE
	if dE == 0 {
		b = cC
		c = 1
		goto a
	}
	dF = 0
	cD = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[0])))
	kf = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[2])))
	kg = m.Env.PyObject_SetAttrString(m, ke, cD+79331, kf)
	a = m.M
	if !(dF <= kg) {
		b = dF
		c = 1
		goto a
	}
	kh = m.G7
	cE = *(*int32)(unsafe.Add(a, uint32(kh)))
	if cE&-65536 == 51314688 {
		goto bd
	}
	dG = 16
	*(*int32)(unsafe.Add(a, uint32(i+32))) = int32(uint32(cE) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+36))) = int32(uint32(cE)>>(uint(dG)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 64424509443
	cF = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cF + 838
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = cF + 50919
	dH = i + 48
	ki = m.Env.PyOS_snprintf(m, dH, int32(200), cF+70480, i+dG)
	a = m.M
	dI = 1
	cG = 0
	kj = m.Env.PyErr_WarnEx(m, cG, dH, dI)
	a = m.M
	if kj < cG {
		b = cG
		c = dI
		goto a
	}
bd:
	dJ = 0
	kk = m.G1
	dK = m.Env.PyTuple_New(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[4]))) = dK
	if dK == 0 {
		b = dJ
		c = 1
		goto a
	}
	dL = 0
	dM = m.G1
	dN = m.Env.PyBytes_FromStringAndSize(m, dM+99017, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[5]))) = dN
	if dN == 0 {
		b = dL
		c = 1
		goto a
	}
	dO = 0
	dP = m.G1
	dQ = m.Env.PyUnicode_FromStringAndSize(m, dP+99017, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[6]))) = dQ
	if dQ == 0 {
		b = dO
		c = 1
		goto a
	}
	cH = 0
	L = m.Env.PyBytes_FromStringAndSize(m, cH, int32(2211))
	a = m.M
	if L == cH {
		b = cH
		c = 1
		goto a
	}
	ba = L + 16
	dR = 0
	dS = dR
	cI = dR
be:
	kl = m.G1
	km = int32(*(*uint8)(unsafe.Add(a, uint32(kl+101584+cI))))
	aZ = dS
	bP = km | 65280
	aK = cI + 1
bf:
	if bP&1 == 0 {
		goto bg
	}
	kn = m.G1
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(kn+101584+aK))))
	*(*uint8)(unsafe.Add(a, uint32(ba+aZ))) = uint8(ko)
	dT = 1
	bR = aZ + dT
	bS = aK + dT
bh:
	if 2211 <= uint32(bR) {
		goto bi
	}
	if bP&512 == 0 {
		dS = bR
		cI = bS
		goto be
	}
	aZ = bR
	bP = int32(uint32(bP) >> 1)
	aK = bS
	goto bf
bi:
	if bS != 1686 {
		goto bj
	}
	cN = 0
	cO = cN
	bT = cN
	cP = cN
bk:
	ks = m.G1
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ks+101136+bT))))
	dX = kt & 63
	dY = 0
	bU = m.Env.PyUnicode_DecodeUTF8(m, ba+cO, dX, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = bU
	if bU == dY {
		bV = bU
		goto y
	}
	if uint32(cP) < 11 {
		bV = bU
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, i+48)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(i)+48))
	bV = ku
y:
	if bV != 0 {
		goto bl
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dZ {
		goto z
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d0
	if d0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	b = 0
	c = 1
	goto a
bg:
	dU = aK + 2
	kp = m.G1
	dV = kp + 101584 + aK
	dW = int32(*(*int8)(unsafe.Add(a, uint32(dV))))
	cJ = dW & 255
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(dV+1))))
	if dW <= -1 {
		goto bm
	}
	cK = dU
	bQ = bb
	cL = cJ
A:
	cM = bQ + 3
	if cM == 0 {
		goto bn
	}
	base.MemoryCopy(m, ba+aZ, ba+(aZ-(cL+bQ))+-3, cM)
bn:
	bR = cM + aZ
	bS = cK
	goto bh
bm:
	if !(base.I32_extend8_s(bb) < 0) {
		cK = dU
		bQ = bb & 31
		cL = bb<<2&384 + cJ
		goto A
	}
	kq = m.G1
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(kq+101584+aK+2))))
	cK = aK + 3
	bQ = kr
	cL = bb<<7&16256 + cJ
	goto A
B:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	b = j2
	c = j3
	goto a
bj:
	qZ = m.G1
	q0 = m.G6
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	m.Env.PyErr_SetString(m, q1, qZ+69012)
	a = m.M
	dt = 0
	du = 1
	j0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < j0 {
		b = dt
		c = du
		goto a
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = j1
	if j1 != 0 {
		b = dt
		c = du
		goto a
	}
	j2 = dt
	j3 = du
	goto B
bo:
	cQ = d1
	bW = -40
bp:
	d3 = m.G1
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(d3+101536+bW+40))))
	d4 = kw & 511
	d5 = m.Env.PyBytes_FromStringAndSize(m, ba+cQ, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3+877508+bW+580))) = d5
	if d5 != 0 {
		goto bq
	}
	cR = 0
	cS = 1
	d6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d6 {
		b = cR
		c = cS
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d7
	if d7 == 0 {
		j2 = cR
		j3 = cS
		goto B
	}
	b = cR
	c = cS
	goto a
bl:
	kv = m.G1
	*(*int32)(unsafe.Add(a, uint32(kv+877508+bT+140))) = bV
	d1 = cO + dX
	d2 = cP + 1
	if d2 != 100 {
		cO = d1
		bT = bT + 4
		cP = d2
		goto bk
	}
	goto bo
br:
	d9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d9 {
		goto C
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ea
	if ea != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	cT = 140
bs:
	eb = 0
	ec = 1
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx+877508+cT)))
	kz = m.Env.PyObject_Hash(m, ky)
	a = m.M
	if kz == -1 {
		b = eb
		c = ec
		goto a
	}
	ed = cT + 4
	if ed != 580 {
		cT = ed
		goto bs
	}
	kA = m.G1
	ee = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[7]))) = ee
	if ee == 0 {
		b = eb
		c = ec
		goto a
	}
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB != 0 {
		goto f
	}
	kC = m.G10
	*(*int32)(unsafe.Add(a, uint32(i))) = kC
	ef = 1
	bc = m.Env.PyTuple_Pack(m, ef, i)
	a = m.M
	if bc == 0 {
		goto bt
	}
	eg = m.G1
	eh = Fn248(m, 0, eg+691728, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[8]))) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ei {
		ek = eh
		goto bu
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ej
	if ej != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bv:
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[8])))
	ek = kE
bu:
	if ek != 0 {
		goto D
	}
bt:
	kF = m.Env.PyErr_Occurred(m)
	a = m.M
	if kF == 0 {
		goto D
	}
	b = 1
	c = ef
	goto a
bq:
	d8 = bW + 4
	if d8 != 0 {
		cQ = cQ + d4
		bW = d8
		goto bp
	}
	goto br
f:
	jZ = 1
	b = jZ
	c = jZ
	goto a
D:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG != 0 {
		goto f
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[9])))
	if kI == 0 {
		goto bw
	}
	cU = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[0])))
	kK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[10])))
	kL = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[11])))
	kM = m.Env.PyObject_SetAttr(m, kJ, kK, kL)
	a = m.M
	if kM < 0 {
		goto f
	}
bw:
	cV = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cV == 0 {
		goto f
	}
	kN = m.G1
	kO = m.Env.PyDict_GetItemString(m, cV, kN+838)
	a = m.M
	if kO != 0 {
		goto bx
	}
	el = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[0])))
	kQ = m.Env.PyDict_SetItemString(m, cV, el+838, kP)
	a = m.M
	if kQ < 0 {
		goto f
	}
bx:
	kR = Fn249(m)
	a = m.M
	if kR < 0 {
		goto f
	}
	kS = Fn250(m)
	a = m.M
	if kS < 0 {
		goto f
	}
	kT = Fn251(m)
	a = m.M
	if kT < 0 {
		goto f
	}
	kU = Fn252(m)
	a = m.M
	if kU < 0 {
		goto f
	}
	aL = 1
	kV = Fn253(m)
	a = m.M
	if !(0 <= kV) {
		b = aL
		c = 1
		goto a
	}
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[12])))
	em = 0
	a0 = Fn254(m, kX, em, em)
	a = m.M
	if a0 == 0 {
		b = aL
		c = 52
		goto a
	}
	en = 0
	eo = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[1])))
	kZ = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[12])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, a0)
	a = m.M
	if en <= k0 {
		goto by
	}
	cW = a0
	cX = 52
	cY = en
E:
	cZ = 0
	aj = cW
	ak = cX
	al = cY
	am = cZ
	an = cZ
	ao = cZ
h:
	jB = aj
	jC = ak
	jD = 0
	jE = al
	jF = am
	jG = an
	jH = ao
bz:
	jI = 0
	r = jB
	w = jC
	x = jD
	y = jE
	z = jI
	A = jF
	B = jG
	C = jH
	D = jI
d:
	jJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jJ {
		goto F
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jK
	if jK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	if y == 0 {
		bt = w
		bu = x
		bv = z
		bw = A
		bx = B
		by = C
		bz = D
		goto m
	}
	ch = w
	ci = x
	cj = y
	ck = z
	cl = A
	cm = B
	cn = C
	co = D
bA:
	jL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jL {
		bt = ch
		bu = ci
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bz = co
		goto m
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jM
	if jM != 0 {
		bt = ch
		bu = ci
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bz = co
		goto m
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	bt = ch
	bu = ci
	bv = ck
	bw = cl
	bx = cm
	by = cn
	bz = co
m:
	if bw == 0 {
		bA = bt
		bB = bu
		bC = bv
		aY = bx
		bD = by
		bE = bz
		goto n
	}
	Y = bt
	Z = bu
	aa = bv
	ab = bw
	ac = bx
	ad = by
	ae = bz
i:
	jN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jN {
		bA = Y
		bB = Z
		bC = aa
		aY = ac
		bD = ad
		bE = ae
		goto n
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jO
	if jO != 0 {
		bA = Y
		bB = Z
		bC = aa
		aY = ac
		bD = ad
		bE = ae
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	bA = Y
	bB = Z
	bC = aa
	aY = ac
	bD = ad
	bE = ae
n:
	if aY == 0 {
		goto o
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jP {
		goto o
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jQ
	if jQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
o:
	if bD == 0 {
		bF = bA
		bG = bB
		bH = bC
		bI = bE
		goto p
	}
	cp = bA
	cq = bB
	cr = bC
	cs = bD
	ct = bE
bB:
	jR = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jR {
		bF = cp
		bG = cq
		bH = cr
		bI = ct
		goto p
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jS
	if jS != 0 {
		bF = cp
		bG = cq
		bH = cr
		bI = ct
		goto p
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	bF = cp
	bG = cq
	bH = cr
	bI = ct
p:
	if bG == 0 {
		bJ = bF
		bK = bH
		bL = bI
		goto q
	}
	cu = bF
	cv = bG
	cw = bH
	cx = bI
bC:
	jT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jT {
		bJ = cu
		bK = cw
		bL = cx
		goto q
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jU
	if jU != 0 {
		bJ = cu
		bK = cw
		bL = cx
		goto q
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	bJ = cu
	bK = cw
	bL = cx
q:
	if bL == 0 {
		bM = bJ
		bN = bK
		goto r
	}
	cy = bJ
	cz = bK
	cA = bL
bD:
	jV = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jV {
		bM = cy
		bN = cz
		goto r
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jW
	if jW != 0 {
		bM = cy
		bN = cz
		goto r
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	bM = cy
	bN = cz
r:
	if bN == 0 {
		b = aL
		c = bM
		goto a
	}
	af = bM
	ag = bN
j:
	jX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jX {
		b = aL
		c = af
		goto a
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jY
	if jY != 0 {
		b = aL
		c = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	b = aL
	c = af
	goto a
bE:
	c0 = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[1])))
	lb = m.Env.PyDict_SetItem(m, la, ew, a2)
	a = m.M
	if c0 <= lb {
		goto bF
	}
	ex = 0
	aj = aM
	ak = ev
	al = a2
	am = ex
	an = c0
	ao = ex
	goto h
by:
	ep = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ep {
		goto G
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eq
	if eq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
G:
	bX = 0
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[13])))
	a1 = Fn254(m, k2, bX, bX)
	a = m.M
	if a1 == 0 {
		b = aL
		c = 53
		goto a
	}
	er = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[1])))
	k4 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[13])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, a1)
	a = m.M
	if !(0 <= k5) {
		cW = a1
		cX = 53
		cY = bX
		goto E
	}
	es = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < es {
		goto H
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = et
	if et != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
H:
	eu = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[15])))
	aM = Fn254(m, k7, i+48, 1)
	a = m.M
	if aM == 0 {
		b = 1
		c = 54
		goto a
	}
	ev = 54
	k8 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[14])))
	a2 = Fn255(m, aM, ew)
	a = m.M
	if a2 != 0 {
		goto bE
	}
	cW = aM
	cX = ev
	cY = bX
	goto E
bF:
	ey = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ey {
		goto I
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ez
	if ez != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
I:
	eA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eB
	if eB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	lc = m.G8
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ld
	n = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if n == 0 {
		b = 1
		c = 56
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eC {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eC + 1
bG:
	bY = 56
	N = Fn256(m, n)
	a = m.M
	if N == 0 {
		eD = 0
		aj = n
		ak = bY
		al = n
		am = eD
		an = c0
		ao = eD
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eE {
		goto K
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eF
	if eF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	eG = 0
	X = Fn257(m, N)
	a = m.M
	if X == 0 {
		eH = 0
		aj = n
		ak = bY
		al = eH
		am = N
		an = eH
		ao = eG
		goto h
	}
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[16])))
	le = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[17])))
	ah = Fn258(m, X, N, eJ, eJ, le)
	a = m.M
	if ah == 0 {
		aj = n
		ak = bY
		al = X
		am = N
		an = 0
		ao = eG
		goto h
	}
	if N == n {
		goto bH
	}
	eK = 0
	lf = m.G1
	lg = m.Env.PyDict_SetItemString(m, ah, lf+79663, n)
	a = m.M
	if lg < eK {
		aj = n
		ak = bY
		al = X
		am = N
		an = ah
		ao = eK
		goto h
	}
bH:
	eL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eL {
		goto L
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eM
	if eM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[16])))
	aN = Fn259(m, X, li, N, ah)
	a = m.M
	if aN != 0 {
		goto bI
	}
	G = 56
	H = X
	I = N
	J = ah
	K = 0
e:
	ds = 0
	ch = G
	ci = ds
	cj = H
	ck = ds
	cl = I
	cm = J
	cn = K
	co = ds
	goto bA
l:
	cg = 0
	Y = bq
	Z = cg
	aa = br
	ab = bs
	ac = cg
	ad = cg
	ae = cg
	goto i
bI:
	lj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	eN = 0
	eO = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[1])))
	ll = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[16])))
	lm = m.Env.PyDict_SetItem(m, lk, ll, aN)
	a = m.M
	if !(eN <= lm) {
		aj = aN
		ak = 56
		al = X
		am = N
		an = ah
		ao = eN
		goto h
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eP {
		goto M
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eQ
	if eQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
M:
	eR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eR {
		goto N
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eS
	if eS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	eT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eT {
		goto O
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eU
	if eU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	eV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eV {
		goto P
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eW
	if eW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[16])))
	a3 = Fn260(m, lo)
	a = m.M
	if a3 == 0 {
		b = 1
		c = 58
		goto a
	}
	eX = 0
	eY = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[1])))
	lq = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[18])))
	lr = m.Env.PyDict_SetItem(m, lp, lq, a3)
	a = m.M
	if !(eX <= lr) {
		bq = 58
		br = eX
		bs = a3
		goto l
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eZ {
		goto Q
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e0
	if e0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
Q:
	bZ = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = lv
	a4 = Fn261(m, i+48, 4)
	a = m.M
	if a4 == 0 {
		b = 1
		c = 60
		goto a
	}
	e1 = 0
	e2 = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[1])))
	lx = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[21])))
	ly = m.Env.PyDict_SetItem(m, lw, lx, a4)
	a = m.M
	if !(e1 <= ly) {
		bq = 60
		br = e1
		bs = a4
		goto l
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e3 {
		goto R
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e4
	if e4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
R:
	b0 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[17])))
	lz = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[1])))
	lA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[22])))
	aO = Fn262(m, b0+691568, e5, e5, lz, lA)
	a = m.M
	if aO == 0 {
		b = 1
		c = 62
		goto a
	}
	lB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	c1 = 0
	e6 = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[1])))
	lD = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[17])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, aO)
	a = m.M
	if !(c1 <= lE) {
		bq = 62
		br = c1
		bs = aO
		goto l
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e7 {
		goto S
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e8
	if e8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
S:
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[12])))
	ap = Fn260(m, lG)
	a = m.M
	if ap == 0 {
		b = 1
		c = 103
		goto a
	}
	lH = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[23])))
	lI = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(lI)+72))
	if fa == 0 {
		goto bJ
	}
	lJ = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, ap, e9)
	a = m.M
	s = lJ
bK:
	if s != 0 {
		goto bL
	}
	bq = 103
	br = c1
	bs = ap
	goto l
bJ:
	lK = m.Env.PyObject_GetAttr(m, ap, e9)
	a = m.M
	s = lK
	goto bK
bL:
	fb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fb {
		goto T
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fc
	if fc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	b1 = 105
	bd = 0
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[12])))
	aq = Fn260(m, lM)
	a = m.M
	if aq == bd {
		jx = b1
		jy = s
		jz = bd
		goto U
	}
	lN = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[24])))
	lO = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if fe == 0 {
		goto bM
	}
	lP = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, aq, fd)
	a = m.M
	O = lP
bN:
	if O == 0 {
		jt = b1
		ju = s
		jv = aq
		jw = bd
		goto V
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ff {
		goto W
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fg
	if fg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[12])))
	ar = Fn260(m, lS)
	a = m.M
	if ar != 0 {
		goto bO
	}
	G = b1
	H = s
	I = 0
	J = O
	K = bd
	goto e
U:
	jA = 0
	G = jx
	H = jy
	I = jA
	J = jA
	K = jz
	goto e
bM:
	lQ = m.Env.PyObject_GetAttr(m, aq, fd)
	a = m.M
	O = lQ
	goto bN
V:
	G = jt
	H = ju
	I = jv
	J = 0
	K = jw
	goto e
bO:
	lT = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[25])))
	lU = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if fi == 0 {
		goto bP
	}
	lV = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, ar, fh)
	a = m.M
	R = lV
bQ:
	if R == 0 {
		G = b1
		H = s
		I = ar
		J = O
		K = bd
		goto e
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fj {
		goto X
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fk
	if fk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	c2 = 0
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[12])))
	as = Fn260(m, lY)
	a = m.M
	if as != 0 {
		goto bR
	}
	fl = 0
	b2 = fl
	b3 = fl
s:
	dp = 0
	dq = b2
	dr = b3
Y:
	r = R
	w = 106
	x = dp
	y = s
	z = c2
	A = dq
	B = O
	C = dr
	D = 0
	goto d
bP:
	lW = m.Env.PyObject_GetAttr(m, ar, fh)
	a = m.M
	R = lW
	goto bQ
bS:
	fs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fs {
		goto Z
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ft
	if ft != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[12])))
	au = Fn260(m, mb)
	a = m.M
	if au != 0 {
		goto bT
	}
	dp = t
	dq = 0
	dr = p
	goto Y
bR:
	lZ = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[26])))
	l1 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if fn == 0 {
		goto bU
	}
	l2 = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, as, fm)
	a = m.M
	p = l2
bV:
	if p != 0 {
		goto bW
	}
	b2 = as
	b3 = 0
	goto s
bU:
	l3 = m.Env.PyObject_GetAttr(m, as, fm)
	a = m.M
	p = l3
	goto bV
bW:
	fo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fo {
		goto aa
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fp
	if fp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aa:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[12])))
	at = Fn260(m, l5)
	a = m.M
	if at == 0 {
		b2 = 0
		b3 = p
		goto s
	}
	l6 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[27])))
	l7 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if fr == 0 {
		goto bX
	}
	l8 = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, at, fq)
	a = m.M
	t = l8
bY:
	if t != 0 {
		goto bS
	}
	b2 = at
	b3 = p
	goto s
bX:
	l9 = m.Env.PyObject_GetAttr(m, at, fq)
	a = m.M
	t = l9
	goto bY
bT:
	mc = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[28])))
	md = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if fv == 0 {
		goto bZ
	}
	me = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, au, fu)
	a = m.M
	E = me
b0:
	if E == 0 {
		dp = t
		dq = au
		dr = p
		goto Y
	}
	fw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fw {
		goto ab
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fx
	if fx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ab:
	fy = 107
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[13])))
	av = Fn260(m, mh)
	a = m.M
	if av != 0 {
		goto b1
	}
	r = R
	w = fy
	x = t
	y = s
	z = c2
	A = 0
	B = O
	C = p
	D = E
	goto d
bZ:
	mf = m.Env.PyObject_GetAttr(m, au, fu)
	a = m.M
	E = mf
	goto b0
b1:
	mi = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[29])))
	mj = *(*int32)(unsafe.Add(a, uint32(av)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(mj)+72))
	if fA == 0 {
		goto b2
	}
	mk = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, av, fz)
	a = m.M
	P = mk
b3:
	if P == 0 {
		r = R
		w = fy
		x = t
		y = s
		z = c2
		A = av
		B = O
		C = p
		D = E
		goto d
	}
	fB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fB {
		goto ac
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fC
	if fC != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ac:
	c3 = 103
	fD = 0
	d = m.Env.PySet_New(m, fD)
	a = m.M
	if d != 0 {
		goto b4
	}
	r = R
	w = c3
	x = t
	y = s
	z = P
	A = fD
	B = O
	C = p
	D = E
	goto d
b2:
	ml = m.Env.PyObject_GetAttr(m, av, fz)
	a = m.M
	P = ml
	goto b3
b4:
	mm = m.Env.PySet_Add(m, d, s)
	a = m.M
	if mm < 0 {
		v = s
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fE {
		goto ad
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fF
	if fF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	fG = 0
	mn = m.G11
	mo = m.Env.PySet_Add(m, d, mn)
	a = m.M
	if mo < fG {
		v = fG
		goto c
	}
	fH = 0
	mp = m.G12
	mq = m.Env.PySet_Add(m, d, mp)
	a = m.M
	if mq < fH {
		v = fH
		goto c
	}
	fI = 0
	mr = m.G13
	ms = m.Env.PySet_Add(m, d, mr)
	a = m.M
	if ms < fI {
		v = fI
		goto c
	}
	fJ = 0
	mt = m.G14
	mu = m.Env.PySet_Add(m, d, mt)
	a = m.M
	if mu < fJ {
		v = fJ
		goto c
	}
	fK = 0
	mv = m.G15
	mw = m.Env.PySet_Add(m, d, mv)
	a = m.M
	if mw < fK {
		v = fK
		goto c
	}
	fL = 0
	mx = m.G16
	my = m.Env.PySet_Add(m, d, mx)
	a = m.M
	if my < fL {
		v = fL
		goto c
	}
	fM = 0
	mz = m.G17
	mA = m.Env.PySet_Add(m, d, mz)
	a = m.M
	if mA < fM {
		v = fM
		goto c
	}
	fN = 0
	mB = m.G18
	mC = m.Env.PySet_Add(m, d, mB)
	a = m.M
	if mC < fN {
		v = fN
		goto c
	}
	fO = 0
	mD = m.G19
	mE = m.Env.PySet_Add(m, d, mD)
	a = m.M
	if mE < fO {
		v = fO
		goto c
	}
	fP = 0
	mF = m.G10
	mG = m.Env.PySet_Add(m, d, mF)
	a = m.M
	if mG < fP {
		v = fP
		goto c
	}
	fQ = 0
	mH = m.G20
	mI = m.Env.PySet_Add(m, d, mH)
	a = m.M
	if mI < fQ {
		v = fQ
		goto c
	}
	fR = 0
	mJ = m.G21
	mK = m.Env.PySet_Add(m, d, mJ)
	a = m.M
	if mK < fR {
		v = fR
		goto c
	}
	fS = 0
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[30])))
	mN = m.Env.PySet_Add(m, d, mM)
	a = m.M
	if mN < fS {
		v = fS
		goto c
	}
	fT = 0
	mO = m.Env.PySet_Add(m, d, O)
	a = m.M
	if mO < fT {
		v = fT
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fU {
		goto ae
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fV
	if fV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	fW = 0
	mP = m.Env.PySet_Add(m, d, R)
	a = m.M
	if fW <= mP {
		goto b5
	}
	r = R
	w = c3
	x = t
	y = fW
	z = P
	A = d
	B = 0
	C = p
	D = E
	goto d
c:
	r = R
	w = c3
	x = t
	y = v
	z = P
	A = d
	B = O
	C = p
	D = E
	goto d
b5:
	fX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fX {
		goto af
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fY
	if fY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	fZ = 0
	f0 = 103
	mQ = m.Env.PySet_Add(m, d, p)
	a = m.M
	if !(fZ <= mQ) {
		Y = f0
		Z = t
		aa = P
		ab = d
		ac = fZ
		ad = p
		ae = E
		goto i
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto ag
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	f3 = 0
	mR = m.Env.PySet_Add(m, d, t)
	a = m.M
	if f3 <= mR {
		goto b6
	}
	dl = t
	dm = P
	dn = f3
	do = E
ah:
	Y = f0
	Z = dl
	aa = dm
	ab = d
	ac = 0
	ad = dn
	ae = do
	goto i
b6:
	f4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f4 {
		goto ai
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f5
	if f5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	f6 = 0
	mS = m.Env.PySet_Add(m, d, E)
	a = m.M
	if !(f6 <= mS) {
		dl = f6
		dm = P
		dn = 0
		do = E
		goto ah
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f7 {
		goto aj
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f8
	if f8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aj:
	f9 = 0
	mT = m.Env.PySet_Add(m, d, P)
	a = m.M
	if f9 <= mT {
		goto b7
	}
	jq = P
	jr = f9
b8:
	js = 0
	dl = js
	dm = jq
	dn = js
	do = jr
	goto ah
b7:
	ga = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ga {
		goto ak
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gb
	if gb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	gc = 0
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[31])))
	mW = m.Env.PySet_Add(m, d, mV)
	a = m.M
	if mW < gc {
		goto al
	}
	mX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mY = m.G19
	if mX != mY {
		goto b9
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d)))
	if gd <= 1073741823 {
		goto ca
	}
	aw = d
t:
	gh = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[1])))
	m1 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[32])))
	m2 = m.Env.PyDict_SetItem(m, m0, m1, aw)
	a = m.M
	if 0 <= m2 {
		goto cb
	}
	af = 103
	ag = aw
	goto j
al:
	jq = 0
	jr = gc
	goto b8
am:
	if 1073741823 < c4 {
		aw = b4
		goto t
	}
	gg = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gg
	if gg != 0 {
		aw = b4
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aw = b4
	goto t
b9:
	gf = m.Env.PyFrozenSet_New(m, d)
	a = m.M
	if gf == 0 {
		goto al
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(d)))
	c4 = mZ
	b4 = gf
	goto am
ca:
	ge = gd + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ge
	c4 = ge
	b4 = d
	goto am
cb:
	gi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gi {
		goto an
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gj
	if gj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
an:
	k = m.Env.PySet_New(m, int32(0))
	a = m.M
	if k == 0 {
		b = 1
		c = 108
		goto a
	}
	be = 108
	m3 = m.G22
	m4 = m.Env.PySet_Add(m, k, m3)
	a = m.M
	if m4 < 0 {
		af = be
		ag = k
		goto j
	}
	m5 = m.G23
	m6 = m.Env.PySet_Add(m, k, m5)
	a = m.M
	if m6 < 0 {
		af = be
		ag = k
		goto j
	}
	m7 = m.G24
	m8 = m.Env.PySet_Add(m, k, m7)
	a = m.M
	if m8 < 0 {
		af = be
		ag = k
		goto j
	}
	m9 = m.G25
	na = m.Env.PySet_Add(m, k, m9)
	a = m.M
	if na < 0 {
		af = be
		ag = k
		goto j
	}
	nb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nc = m.G19
	if nb != nc {
		goto cc
	}
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	if gk <= 1073741823 {
		goto cd
	}
	ax = k
u:
	gp = 0
	gq = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[1])))
	nf = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[33])))
	ng = m.Env.PyDict_SetItem(m, ne, nf, ax)
	a = m.M
	if gp <= ng {
		goto ce
	}
	bq = 108
	br = gp
	bs = ax
	goto l
ao:
	if 1073741823 < c5 {
		ax = b5
		goto u
	}
	gn = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gn
	if gn != 0 {
		ax = b5
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ax = b5
	goto u
cc:
	gm = m.Env.PyFrozenSet_New(m, k)
	a = m.M
	if gm == 0 {
		af = be
		ag = k
		goto j
	}
	nd = *(*int32)(unsafe.Add(a, uint32(k)))
	c5 = nd
	b5 = gm
	goto ao
cd:
	gl = gk + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = gl
	c5 = gl
	b5 = k
	goto ao
ce:
	gr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gr {
		goto ap
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gs
	if gs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ap:
	bf = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[19])))
	ni = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[17])))
	nj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	nk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[34])))
	ay = Fn262(m, bf+691584, nh, ni, nj, nk)
	a = m.M
	if ay == 0 {
		b = 1
		c = 110
		goto a
	}
	nl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	nm = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = c6
	gt = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gt {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = gt + 1
cf:
	b6 = 0
	gu = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[1])))
	no = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[19])))
	np = m.Env.PyDict_SetItem(m, nn, no, ay)
	a = m.M
	if b6 <= np {
		goto cg
	}
	jg = 110
	jh = ay
ch:
	ji = jg
	jj = 0
	jk = jh
ci:
	jl = ji
	jm = jj
	jn = jk
	jo = 0
cj:
	jp = 0
	Y = jl
	Z = jp
	aa = jm
	ab = jn
	ac = b6
	ad = jp
	ae = jo
	goto i
cg:
	gv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gv {
		goto aq
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gw
	if gw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[12])))
	az = Fn260(m, nr)
	a = m.M
	if az == 0 {
		b = 1
		c = 164
		goto a
	}
	ns = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[23])))
	nt = *(*int32)(unsafe.Add(a, uint32(az)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(nt)+72))
	if gy == 0 {
		goto ck
	}
	nu = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, az, gx)
	a = m.M
	j = nu
cl:
	if j != 0 {
		goto cm
	}
	jg = 164
	jh = az
	goto ch
ck:
	nv = m.Env.PyObject_GetAttr(m, az, gx)
	a = m.M
	j = nv
	goto cl
cm:
	gz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gz {
		goto ar
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gA
	if gA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ar:
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[12])))
	aA = Fn260(m, nx)
	a = m.M
	if aA == 0 {
		af = 164
		ag = j
		goto j
	}
	ny = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[25])))
	nz = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if gC == 0 {
		goto cn
	}
	nA = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, aA, gB)
	a = m.M
	l = nA
co:
	if l != 0 {
		goto cp
	}
	ji = 164
	jj = j
	jk = aA
	goto ci
cn:
	nB = m.Env.PyObject_GetAttr(m, aA, gB)
	a = m.M
	l = nB
	goto co
cp:
	gD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gD {
		goto as
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gE
	if gE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
as:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[12])))
	aB = Fn260(m, nD)
	a = m.M
	if aB == 0 {
		cy = 164
		cz = j
		cA = l
		goto bD
	}
	nE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[26])))
	nF = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if gG == 0 {
		goto cq
	}
	nG = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, aB, gF)
	a = m.M
	o = nG
cr:
	if o != 0 {
		goto cs
	}
	jl = 164
	jm = j
	jn = aB
	jo = l
	goto cj
cq:
	nH = m.Env.PyObject_GetAttr(m, aB, gF)
	a = m.M
	o = nH
	goto cr
cs:
	gH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gH {
		goto at
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gI
	if gI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[12])))
	aC = Fn260(m, nJ)
	a = m.M
	if aC == 0 {
		cu = 165
		cv = o
		cw = j
		cx = l
		goto bC
	}
	nK = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[28])))
	nL = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(nL)+72))
	if gK == 0 {
		goto ct
	}
	nM = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, aC, gJ)
	a = m.M
	q = nM
cu:
	if q != 0 {
		goto cv
	}
	Y = 165
	Z = o
	aa = j
	ab = aC
	ac = b6
	ad = 0
	ae = l
	goto i
ct:
	nN = m.Env.PyObject_GetAttr(m, aC, gJ)
	a = m.M
	q = nN
	goto cu
cv:
	gL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gL {
		goto au
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gM
	if gM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
au:
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[12])))
	aD = Fn260(m, nP)
	a = m.M
	if aD == 0 {
		cp = 166
		cq = o
		cr = j
		cs = q
		ct = l
		goto bB
	}
	nQ = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[24])))
	nR = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(nR)+72))
	if gO == 0 {
		goto cw
	}
	nS = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, aD, gN)
	a = m.M
	u = nS
cx:
	if u != 0 {
		goto cy
	}
	Y = 166
	Z = o
	aa = j
	ab = aD
	ac = b6
	ad = q
	ae = l
	goto i
cw:
	nT = m.Env.PyObject_GetAttr(m, aD, gN)
	a = m.M
	u = nT
	goto cx
cy:
	gP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gP {
		goto av
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gQ
	if gQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	b7 = 166
	b8 = 0
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[12])))
	aE = Fn260(m, nV)
	a = m.M
	if aE == 0 {
		gR = 0
		r = u
		w = b7
		x = o
		y = b8
		z = j
		A = gR
		B = gR
		C = q
		D = l
		goto d
	}
	nW = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[27])))
	nX = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if gT == 0 {
		goto cz
	}
	nY = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, aE, gS)
	a = m.M
	F = nY
cA:
	if F != 0 {
		goto cB
	}
	r = u
	w = b7
	x = o
	y = b8
	z = j
	A = aE
	B = 0
	C = q
	D = l
	goto d
cz:
	nZ = m.Env.PyObject_GetAttr(m, aE, gS)
	a = m.M
	F = nZ
	goto cA
cB:
	gU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gU {
		goto aw
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gV
	if gV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aw:
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[13])))
	aF = Fn260(m, n1)
	a = m.M
	if aF == 0 {
		r = u
		w = b7
		x = o
		y = b8
		z = j
		A = 0
		B = F
		C = q
		D = l
		goto d
	}
	n2 = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[29])))
	n3 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if gX == 0 {
		goto cC
	}
	n4 = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, aF, gW)
	a = m.M
	Q = n4
cD:
	if Q == 0 {
		r = u
		w = b7
		x = o
		y = b8
		z = j
		A = aF
		B = F
		C = q
		D = l
		goto d
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gY {
		goto ax
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gZ
	if gZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ax:
	bg = 164
	g0 = 0
	e = m.Env.PySet_New(m, g0)
	a = m.M
	if e != 0 {
		goto cE
	}
	r = u
	w = bg
	x = o
	y = Q
	z = j
	A = g0
	B = F
	C = q
	D = l
	goto d
cC:
	n5 = m.Env.PyObject_GetAttr(m, aF, gW)
	a = m.M
	Q = n5
	goto cD
cE:
	n6 = m.Env.PySet_Add(m, e, j)
	a = m.M
	if n6 < 0 {
		jf = j
		goto ay
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g1 {
		goto az
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g2
	if g2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
az:
	g3 = 0
	n7 = m.Env.PySet_Add(m, e, l)
	a = m.M
	if n7 < g3 {
		jf = g3
		goto ay
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g4 {
		goto aA
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g5
	if g5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aA:
	g6 = 0
	n8 = m.Env.PySet_Add(m, e, o)
	a = m.M
	if g6 <= n8 {
		goto cF
	}
	r = u
	w = bg
	x = o
	y = Q
	z = 0
	A = e
	B = F
	C = q
	D = g6
	goto d
ay:
	r = u
	w = bg
	x = o
	y = Q
	z = jf
	A = e
	B = F
	C = q
	D = l
	goto d
cF:
	g7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g7 {
		goto aB
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g8
	if g8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	g9 = 0
	n9 = m.G11
	oa = m.Env.PySet_Add(m, e, n9)
	a = m.M
	if oa < g9 {
		aX = g9
		goto k
	}
	ha = 0
	ob = m.G12
	oc = m.Env.PySet_Add(m, e, ob)
	a = m.M
	if oc < ha {
		aX = ha
		goto k
	}
	hb = 0
	od = m.G13
	oe = m.Env.PySet_Add(m, e, od)
	a = m.M
	if oe < hb {
		aX = hb
		goto k
	}
	hc = 0
	of = m.G14
	og = m.Env.PySet_Add(m, e, of)
	a = m.M
	if og < hc {
		aX = hc
		goto k
	}
	hd = 0
	oh = m.G17
	oi = m.Env.PySet_Add(m, e, oh)
	a = m.M
	if oi < hd {
		aX = hd
		goto k
	}
	he = 0
	oj = m.G15
	ok = m.Env.PySet_Add(m, e, oj)
	a = m.M
	if ok < he {
		aX = he
		goto k
	}
	hf = 0
	ol = m.Env.PySet_Add(m, e, q)
	a = m.M
	if ol < hf {
		aX = hf
		goto k
	}
	hg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hg {
		goto aC
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hh
	if hh != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aC:
	hi = 0
	om = m.G10
	on = m.Env.PySet_Add(m, e, om)
	a = m.M
	if on < hi {
		dk = hi
		goto v
	}
	hj = 0
	oo = m.G20
	op = m.Env.PySet_Add(m, e, oo)
	a = m.M
	if op < hj {
		dk = hj
		goto v
	}
	hk = 0
	oq = m.Env.PySet_Add(m, e, u)
	a = m.M
	if oq < hk {
		dk = hk
		goto v
	}
	hl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hl {
		goto aD
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hm
	if hm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	hn = 0
	ho = 164
	or = m.Env.PySet_Add(m, e, F)
	a = m.M
	if hn <= or {
		goto cG
	}
	G = ho
	H = Q
	I = e
	J = F
	K = hn
	goto e
k:
	jB = u
	jC = bg
	jD = aX
	jE = Q
	jF = e
	jG = F
	jH = q
	goto bz
v:
	aj = u
	ak = bg
	al = Q
	am = e
	an = F
	ao = dk
	goto h
cG:
	hp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hp {
		goto aE
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hq
	if hq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	hr = 0
	os = m.Env.PySet_Add(m, e, Q)
	a = m.M
	if !(hr <= os) {
		G = ho
		H = Q
		I = e
		J = hr
		K = 0
		goto e
	}
	hs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hs {
		goto aF
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ht
	if ht != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aF:
	hu = 0
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[30])))
	ov = m.Env.PySet_Add(m, e, ou)
	a = m.M
	if ov < hu {
		goto aG
	}
	ow = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ox = m.G19
	if ow != ox {
		goto cH
	}
	hv = *(*int32)(unsafe.Add(a, uint32(e)))
	if hv <= 1073741823 {
		goto cI
	}
	aG = e
w:
	hz = 0
	hA = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[1])))
	oA = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[36])))
	oB = m.Env.PyDict_SetItem(m, oz, oA, aG)
	a = m.M
	if hz <= oB {
		goto cJ
	}
	f = 164
	g = aG
	h = hz
b:
	je = 0
	G = f
	H = g
	I = h
	J = je
	K = je
	goto e
aG:
	cf = 0
	Y = 164
	Z = cf
	aa = hu
	ab = e
	ac = cf
	ad = cf
	ae = cf
	goto i
aH:
	if 1073741823 < c7 {
		aG = b9
		goto w
	}
	hy = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hy
	if hy != 0 {
		aG = b9
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aG = b9
	goto w
cH:
	hx = m.Env.PyFrozenSet_New(m, e)
	a = m.M
	if hx == 0 {
		goto aG
	}
	oy = *(*int32)(unsafe.Add(a, uint32(e)))
	c7 = oy
	b9 = hx
	goto aH
cI:
	hw = hv + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = hw
	c7 = hw
	b9 = e
	goto aH
cJ:
	hB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hB {
		goto aI
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hC
	if hC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		b = 1
		c = 168
		goto a
	}
	hD = 0
	hE = 168
	hF = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[1])))
	oD = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[37])))
	oE = m.Env.PyDict_SetItem(m, oC, oD, aH)
	a = m.M
	if oE < hD {
		f = hE
		g = aH
		h = hD
		goto b
	}
	hG = 0
	hH = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[1])))
	oG = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[38])))
	oH = m.Env.PyDict_SetItem(m, oF, oG, aH)
	a = m.M
	if oH < hG {
		f = hE
		g = aH
		h = hG
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hI {
		goto aJ
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hJ
	if hJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aJ:
	bh = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[39])))
	oJ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[17])))
	oK = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	oL = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[40])))
	S = Fn262(m, bh+691600, oI, oJ, oK, oL)
	a = m.M
	if S == 0 {
		b = 1
		c = 171
		goto a
	}
	oM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	ca = 0
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[41])))
	hK = m.Env.PyObject_CallObject(m, oO, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = hK
	c8 = 171
	if hK == ca {
		f = c8
		g = S
		h = ca
		goto b
	}
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[19])))
	hL = Fn260(m, oQ)
	a = m.M
	if hL == 0 {
		f = c8
		g = S
		h = ca
		goto b
	}
	oR = *(*int32)(unsafe.Add(a, uint32(S)+56))
	*(*int32)(unsafe.Add(a, uint32(oR)+8)) = hL
	oS = m.G2
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = oS + 2
	c9 = 0
	hM = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[1])))
	oU = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[39])))
	oV = m.Env.PyDict_SetItem(m, oT, oU, S)
	a = m.M
	if oV < c9 {
		f = c8
		g = S
		h = c9
		goto b
	}
	hN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hN {
		goto aK
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hO
	if hO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aK:
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[39])))
	aP = Fn260(m, oX)
	a = m.M
	if aP == 0 {
		b = 1
		c = 178
		goto a
	}
	hP = 178
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[38])))
	a5 = Fn260(m, oZ)
	a = m.M
	if a5 == 0 {
		f = hP
		g = aP
		h = c9
		goto b
	}
	hQ = 0
	o0 = m.G22
	o1 = m.Env.PyObject_SetItem(m, a5, o0, aP)
	a = m.M
	if !(hQ <= o1) {
		G = hP
		H = aP
		I = a5
		J = hQ
		K = 0
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hR {
		goto aL
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hS
	if hS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aL:
	hT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hT {
		goto aM
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hU
	if hU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aM:
	bi = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[42])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[17])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[1])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[43])))
	T = Fn262(m, bi+691616, o2, o3, o4, o5)
	a = m.M
	if T == 0 {
		b = 1
		c = 180
		goto a
	}
	o6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	cb = 0
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[41])))
	hV = m.Env.PyObject_CallObject(m, o8, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = hV
	da = 180
	if hV == cb {
		f = da
		g = T
		h = cb
		goto b
	}
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[19])))
	hW = Fn260(m, pa)
	a = m.M
	if hW == 0 {
		f = da
		g = T
		h = cb
		goto b
	}
	pb = *(*int32)(unsafe.Add(a, uint32(T)+56))
	*(*int32)(unsafe.Add(a, uint32(pb)+8)) = hW
	pc = m.G2
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = pc + 3
	db = 0
	hX = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[1])))
	pe = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[42])))
	pf = m.Env.PyDict_SetItem(m, pd, pe, T)
	a = m.M
	if pf < db {
		f = da
		g = T
		h = db
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hY {
		goto aN
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hZ
	if hZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aN:
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[42])))
	aQ = Fn260(m, ph)
	a = m.M
	if aQ == 0 {
		b = 1
		c = 195
		goto a
	}
	h0 = 195
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[38])))
	a6 = Fn260(m, pj)
	a = m.M
	if a6 == 0 {
		f = h0
		g = aQ
		h = db
		goto b
	}
	h1 = 0
	pk = m.G16
	pl = m.Env.PyObject_SetItem(m, a6, pk, aQ)
	a = m.M
	if !(h1 <= pl) {
		G = h0
		H = aQ
		I = a6
		J = h1
		K = 0
		goto e
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < h2 {
		goto aO
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = h3
	if h3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aO:
	h4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h4 {
		goto aP
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h5
	if h5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aP:
	bj = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[44])))
	pn = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[17])))
	po = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[1])))
	pp = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[45])))
	U = Fn262(m, bj+691632, pm, pn, po, pp)
	a = m.M
	if U == 0 {
		b = 1
		c = 197
		goto a
	}
	pq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	cc = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[41])))
	h6 = m.Env.PyObject_CallObject(m, ps, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = h6
	dc = 197
	if h6 == cc {
		f = dc
		g = U
		h = cc
		goto b
	}
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[19])))
	h7 = Fn260(m, pu)
	a = m.M
	if h7 == 0 {
		f = dc
		g = U
		h = cc
		goto b
	}
	pv = *(*int32)(unsafe.Add(a, uint32(U)+56))
	*(*int32)(unsafe.Add(a, uint32(pv)+8)) = h7
	pw = m.G2
	*(*int32)(unsafe.Add(a, uint32(U)+72)) = pw + 4
	dd = 0
	h8 = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[1])))
	py = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[44])))
	pz = m.Env.PyDict_SetItem(m, px, py, U)
	a = m.M
	if pz < dd {
		f = dc
		g = U
		h = dd
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < h9 {
		goto aQ
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ia
	if ia != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aQ:
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[44])))
	aR = Fn260(m, pB)
	a = m.M
	if aR == 0 {
		b = 1
		c = 203
		goto a
	}
	ib = 203
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[38])))
	a7 = Fn260(m, pD)
	a = m.M
	if a7 == 0 {
		f = ib
		g = aR
		h = dd
		goto b
	}
	ic = 0
	pE = m.G23
	pF = m.Env.PyObject_SetItem(m, a7, pE, aR)
	a = m.M
	if !(ic <= pF) {
		G = ib
		H = aR
		I = a7
		J = ic
		K = 0
		goto e
	}
	id = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < id {
		goto aR
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ie
	if ie != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aR:
	ig = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ig {
		goto aS
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ih
	if ih != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aS:
	bk = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[46])))
	pH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[17])))
	pI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[1])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[47])))
	V = Fn262(m, bk+691648, pG, pH, pI, pJ)
	a = m.M
	if V == 0 {
		b = 1
		c = 205
		goto a
	}
	pK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	cd = 0
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[41])))
	ii = m.Env.PyObject_CallObject(m, pM, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = ii
	de = 205
	if ii == cd {
		f = de
		g = V
		h = cd
		goto b
	}
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[19])))
	ij = Fn260(m, pO)
	a = m.M
	if ij == 0 {
		f = de
		g = V
		h = cd
		goto b
	}
	pP = *(*int32)(unsafe.Add(a, uint32(V)+56))
	*(*int32)(unsafe.Add(a, uint32(pP)+8)) = ij
	pQ = m.G2
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = pQ + 5
	df = 0
	ik = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[1])))
	pS = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[46])))
	pT = m.Env.PyDict_SetItem(m, pR, pS, V)
	a = m.M
	if pT < df {
		f = de
		g = V
		h = df
		goto b
	}
	il = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < il {
		goto aT
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = im
	if im != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aT:
	pU = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[46])))
	aS = Fn260(m, pV)
	a = m.M
	if aS == 0 {
		b = 1
		c = 218
		goto a
	}
	in = 218
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[38])))
	a8 = Fn260(m, pX)
	a = m.M
	if a8 == 0 {
		f = in
		g = aS
		h = df
		goto b
	}
	io = 0
	pY = m.G18
	pZ = m.Env.PyObject_SetItem(m, a8, pY, aS)
	a = m.M
	if !(io <= pZ) {
		G = in
		H = aS
		I = a8
		J = io
		K = 0
		goto e
	}
	ip = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ip {
		goto aU
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iq
	if iq != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aU:
	ir = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ir {
		goto aV
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = is
	if is != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aV:
	bl = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[48])))
	p1 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[17])))
	p2 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[1])))
	p3 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[49])))
	aT = Fn262(m, bl+691664, p0, p1, p2, p3)
	a = m.M
	if aT == 0 {
		b = 1
		c = 220
		goto a
	}
	p4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	bm = 0
	it = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[1])))
	p6 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[48])))
	p7 = m.Env.PyDict_SetItem(m, p5, p6, aT)
	a = m.M
	if !(bm <= p7) {
		iu = 0
		G = 220
		H = aT
		I = iu
		J = iu
		K = bm
		goto e
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iv {
		goto aW
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iw
	if iw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aW:
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[48])))
	ai = Fn260(m, p9)
	a = m.M
	if ai == 0 {
		b = 1
		c = 222
		goto a
	}
	dg = 222
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[38])))
	aI = Fn260(m, qb)
	a = m.M
	if aI == 0 {
		jx = dg
		jy = ai
		jz = bm
		goto U
	}
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[12])))
	aJ = Fn260(m, qd)
	a = m.M
	if aJ == 0 {
		jt = dg
		ju = ai
		jv = aI
		jw = bm
		goto V
	}
	qe = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[50])))
	qf = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(qf)+72))
	if iy == 0 {
		goto cK
	}
	qg = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, aJ, ix)
	a = m.M
	aU = qg
cL:
	if aU == 0 {
		G = dg
		H = ai
		I = aI
		J = aJ
		K = bm
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iz {
		goto aX
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iA
	if iA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aX:
	iB = 0
	qi = m.Env.PyObject_SetItem(m, aI, aU, ai)
	a = m.M
	if iB <= qi {
		goto cM
	}
	aj = aU
	ak = 222
	al = ai
	am = aI
	an = iB
	ao = 0
	goto h
cK:
	qh = m.Env.PyObject_GetAttr(m, aJ, ix)
	a = m.M
	aU = qh
	goto cL
cM:
	iC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iC {
		goto aY
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iD
	if iD != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aY:
	iE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iE {
		goto aZ
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iF
	if iF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aZ:
	iG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iG {
		goto a0
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iH
	if iH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a0:
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[38])))
	dh = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[0])))
	qj = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(qj)+76))
	if iK == 0 {
		goto cN
	}
	qk = m.T0[iK].(func(*base.Module, int32, int32, int32) int32)(m, dh, iJ, 0)
	a = m.M
	iL = qk
cO:
	if 0 <= iL {
		goto cP
	}
	b = 1
	c = 224
	goto a
cN:
	ql = m.Env.PyObject_SetAttr(m, dh, iJ, int32(0))
	a = m.M
	iL = ql
	goto cO
cP:
	bn = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[51])))
	qn = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[17])))
	qo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	qp = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[52])))
	aV = Fn262(m, bn+691680, qm, qn, qo, qp)
	a = m.M
	if aV == 0 {
		b = 1
		c = 226
		goto a
	}
	qq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	iM = 0
	iN = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[1])))
	qs = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[51])))
	qt = m.Env.PyDict_SetItem(m, qr, qs, aV)
	a = m.M
	if !(iM <= qt) {
		f = 226
		g = aV
		h = iM
		goto b
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iO {
		goto a1
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iP
	if iP != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a1:
	bo = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[53])))
	qv = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[17])))
	qw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[1])))
	qx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[54])))
	W = Fn262(m, bo+691696, qu, qv, qw, qx)
	a = m.M
	if W == 0 {
		b = 1
		c = 242
		goto a
	}
	qy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	ce = 0
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[41])))
	iQ = m.Env.PyObject_CallObject(m, qA, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = iQ
	iR = 242
	if iQ == ce {
		f = iR
		g = W
		h = ce
		goto b
	}
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[19])))
	iS = Fn260(m, qC)
	a = m.M
	if iS == 0 {
		f = 244
		g = W
		h = ce
		goto b
	}
	qD = *(*int32)(unsafe.Add(a, uint32(W)+56))
	*(*int32)(unsafe.Add(a, uint32(qD)+8)) = iS
	qE = m.G2
	*(*int32)(unsafe.Add(a, uint32(W)+72)) = qE + 6
	iT = 0
	iU = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[1])))
	qG = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[53])))
	qH = m.Env.PyDict_SetItem(m, qF, qG, W)
	a = m.M
	if qH < iT {
		f = iR
		g = W
		h = iT
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iV {
		goto a2
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iW
	if iW != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a2:
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[12])))
	di = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[0])))
	qI = *(*int32)(unsafe.Add(a, uint32(di)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(qI)+76))
	if iZ == 0 {
		goto cQ
	}
	qJ = m.T0[iZ].(func(*base.Module, int32, int32, int32) int32)(m, di, iY, 0)
	a = m.M
	i0 = qJ
cR:
	i1 = 287
	if 0 <= i0 {
		goto cS
	}
	b = 1
	c = i1
	goto a
cQ:
	qK = m.Env.PyObject_SetAttr(m, di, iY, int32(0))
	a = m.M
	i0 = qK
	goto cR
cS:
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[13])))
	dj = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[0])))
	qL = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(qL)+76))
	if i4 == 0 {
		goto cT
	}
	qM = m.T0[i4].(func(*base.Module, int32, int32, int32) int32)(m, dj, i3, 0)
	a = m.M
	i5 = qM
cU:
	if 0 <= i5 {
		goto cV
	}
	b = 1
	c = i1
	goto a
cT:
	qN = m.Env.PyObject_SetAttr(m, dj, i3, int32(0))
	a = m.M
	i5 = qN
	goto cU
cV:
	bp = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[20])))
	qP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[17])))
	qQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	qR = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[55])))
	aW = Fn262(m, bp+691712, qO, qP, qQ, qR)
	a = m.M
	if aW == 0 {
		b = 1
		c = 290
		goto a
	}
	qS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	i6 = 0
	i7 = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[1])))
	qU = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[20])))
	qV = m.Env.PyDict_SetItem(m, qT, qU, aW)
	a = m.M
	if !(i6 <= qV) {
		f = 290
		g = aW
		h = i6
		goto b
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i8 {
		goto a3
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i9
	if i9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a3:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		goto f
	}
	ja = 0
	jb = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[1])))
	qX = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[56])))
	qY = m.Env.PyDict_SetItem(m, qW, qX, a9)
	a = m.M
	if !(ja <= qY) {
		f = 1
		g = a9
		h = ja
		goto b
	}
	jc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jc {
		goto g
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jd
	if jd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto g
a8:
	q6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q6 != 0 {
		goto g
	}
	q7 = m.G1
	q8 = m.G3
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	m.Env.PyErr_SetString(m, q9, q7+833)
	a = m.M
	goto g
ba:
	j8 = 0
	goto bb
}
func Fn2961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, jw, b, dj, cc, cd, dk, ce, dl, cf, dm, cg, jx, jy, dn, jz int32
	var do, jA, dp, ch, dq, jB, dr, jC, ds, ci, jD, bv, jE, jF, jG, bw int32
	var dt, du, bx, dv, dw, by, dx, cj, ck, cl, dy, jH, dz, jI, dA, cm int32
	var jJ, dB, jK, dC, o, S, e, D, dD, dE, jL, jM, v, dF, dG, dH int32
	var dI, ax, jN, dJ, dK, dL, jO, jP, jQ, bz, dM, dN, bA, dO, dP, dQ int32
	var jR, jS, jT, jU, E, dR, dS, dT, dU, dV, jV, jW, jX, jY, dW, dX int32
	var jZ, j0, dY, j1, dZ, j2, j3, ay, d0, j4, j5, d1, d2, d3, j6, d4 int32
	var j7, d5, j8, j9, Y, d6, az, ka, cn, kb, co, d7, kc, kd, ke, kf int32
	var Z, d8, d9, cp, kg, kh, aS, ea, eb, ec, aT, ed, ee, ki, ef, kj int32
	var eg, kk, kl, d, eh, km, ei, kn, ej, ko, kp, w, kq, ek, kr, el int32
	var ks, kt, em, ku, kv, kw, kx, en, eo, cq, cr, cs, aU, j, ep, eq int32
	var F, ky, kz, kA, kB, er, kC, es, kD, kE, aA, et, eu, kF, kG, ct int32
	var ev, ew, bB, kH, aB, cu, ex, kI, kJ, kK, ey, ez, cv, eA, eB, bC int32
	var bD, q, eC, kL, kM, eD, kN, kO, kP, kQ, eE, bE, kR, kS, aa, eF int32
	var cw, eG, eH, eI, eJ, eK, kT, kU, eL, kV, kW, kX, kY, eM, eN, eO int32
	var f, kZ, k0, k1, k2, eP, eQ, eR, k3, k4, eS, eT, eU, eV, k5, cx int32
	var k6, aV, eW, eX, k7, k8, k9, eY, G, la, eZ, lb, e0, lc, ld, x int32
	var e1, e2, e3, le, lf, bF, bG, e4, e5, e6, e7, aC, e8, aW, e9, y int32
	var fa, fb, fc, fd, fe, ff, lg, lh, li, lj, fg, fh, fi, fj, fk, cy int32
	var aD, lk, fl, ll, fm, lm, ln, ab, fn, fo, bH, lo, lp, n, fp, fq int32
	var aX, fr, fs, ft, lq, lr, aY, fu, fv, fw, ls, lt, fx, fy, fz, fA int32
	var fB, cz, fC, fD, bI, lu, lv, lw, fE, aZ, lx, ly, lz, cA, fF, lA int32
	var fG, lB, lC, ac, fH, lD, lE, fI, fJ, fK, fL, fM, lF, cB, lG, lH int32
	var lI, lJ, lK, fN, lL, cC, lM, lN, a0, lO, cD, T, lP, fO, a1, fP int32
	var bJ, fQ, lQ, U, ad, ae, lR, fR, lS, fS, lT, lU, H, lV, fT, lW int32
	var fU, lX, lY, fV, lZ, l4, l5, l6, fW, fX, fY, fZ, f0, cE, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, bK, l7, l8, l9, ga, gb, gc, ma, mb int32
	var gd, ge, gf, gg, mc, cF, md, me, c, mf, a2, mg, mh, cG, mi, mj int32
	var mk, ml, gh, I, mm, mn, mo, mp, mq, cH, gi, gj, gk, gl, gm, gn int32
	var mr, cI, ms, a3, gp, gq, mt, mu, mv, gr, cJ, mw, a4, mx, my, cK int32
	var mz, mA, mB, mC, gs, J, mD, mE, mF, mG, mH, cL, gt, gu, gv, gw int32
	var mI, mJ, gx, t, gy, bL, mK, mL, gz, gA, gB, mM, aE, mN, mO, a5 int32
	var gC, gD, gE, af, mP, mQ, bM, cM, gF, gG, gH, gI, a6, gJ, cN, gK int32
	var k, gL, gM, gN, gO, a7, gP, mR, mS, gQ, gR, a8, gS, mT, gT, cO int32
	var gU, gV, a9, mU, mV, mW, mX, cP, gW, gX, mY, mZ, m0, ba, gY, cQ int32
	var gZ, g0, cR, g1, cS, cT, g2, g3, r, g4, g5, cU, m1, cV, aF, bb int32
	var g6, g7, g8, g9, m2, ha, hb, m3, m4, m5, hc, m6, m7, hd, he, s int32
	var z, hf, hg, m8, m9, hh, hi, cW, hj, na, hk, cX, bN, K, L, V int32
	var nb, nc, hl, nd, cY, hm, cZ, hn, c0, ho, c1, hp, hq, ne, nf, ng int32
	var hr, hs, ht, hu, bO, aG, hv, hw, nh, hx, ni, hy, nj, nk, u, hz int32
	var hA, nl, nm, bP, hB, c2, hC, hD, hE, hF, hG, hH, hI, bQ, nn, no int32
	var hJ, N, hK, np, nq, hL, hM, nr, ns, hN, hO, nt, nu, hP, hQ, hR int32
	var nv, nw, hS, hT, hU, hV, ag, nx, ny, W, nz, nA, c3, c4, hW, hX int32
	var hY, hZ, h0, c5, bc, h1, h2, h3, h4, h5, nB, nC, nD, nE, bd, nF int32
	var nG, nH, nI, bR, h6, h7, h8, h9, nJ, nK, nL, nM, nN, nO, ia, ib int32
	var c6, ic, id, ah, nP, ie, nQ, ig, nR, nS, O, ih, ii, ij, ik, nT int32
	var nU, bS, c7, il, im, in, io, ip, iq, ir, be, nV, bT, is, it, iu int32
	var iv, iw, ix, iy, iz, iA, iB, bU, c8, c9, nW, nX, nY, da, db, bV int32
	var nZ, bW, n0, n1, n2, n3, n4, bX, iC, iD, iE, n5, n6, n7, bf, ai int32
	var iF, bY, bZ, bg, iG, n8, n9, oa, g, h, i, iH, iI, iJ, iK, iL int32
	var iM, iN, iO, iP, bh, bi, bj, b0, bk, bl, bm, bn, bo, bp, bq, aH int32
	var aI, br, iQ, iR, iS, iT, ob, oc, b1, od, b2, oe, of, b3, iU, og int32
	var oh, A, iV, iW, b4, b5, iX, iY, iZ, i0, oi, oj, ok, ol, aJ, X int32
	var i1, i2, P, Q, R, aK, aj, B, ak, C, al, am, an, ao, ap, b6 int32
	var i3, i4, i5, i6, i7, i8, b7, i9, ja, b8, jb, jc, jd, dc, dd, de int32
	var df, dg, dh, di, aL, aM, aN, aO, aP, aQ, aR, je, jf, aq, ar, as int32
	var at, au, av, aw, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, p, l int32
	var b9, jq, jr, ca, js, jt, cb, ju, jv, bs, bt int32
	var om, on int64
	_, _, _, _, _, _, _, _ = jG, jN, jQ, kQ, kY, mX, m0, m5
	bu = 0
	jw = m.G0
	b = jw - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	dj = m.G1
	om = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = om
	on = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = on
	if l3 == bu {
		goto ac
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc < 0 {
		goto v
	}
	if cc == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 70064
	jN = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bu
	}
	dJ = ax + 7019
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dJ
	if l2 < 1 {
		goto bw
	}
	dK = 3
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dK
	if l2 < 1 {
		goto by
	}
	dL = ax + 26280
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dL
	jO = m.G26
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, ax+98397, b)
	a = m.M
i:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bz == 0 {
		goto w
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dM {
		goto w
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dN
	if dN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
w:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bA == 0 {
		goto x
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dO {
		goto x
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = dP
	if dP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
x:
	dQ = m.G1
	Fn2814(m, dQ+70042, 249, dQ+3024)
	a = m.M
	bs = 0
	bt = b
j:
	m.G0 = bt + 208
	return bs
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+160))
	if b9 == 0 {
		goto y
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jq {
		goto y
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jr
	if jr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
y:
	ca = *(*int32)(unsafe.Add(a, uint32(l)+164))
	if ca == 0 {
		goto z
	}
	js = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < js {
		goto z
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jt
	if jt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
z:
	cb = *(*int32)(unsafe.Add(a, uint32(l)+168))
	if cb == 0 {
		bs = p
		bt = l
		goto j
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ju {
		bs = p
		bt = l
		goto j
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jv
	if jv != 0 {
		bs = p
		bt = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bs = p
	bt = l
	goto j
k:
	if aq == 0 {
		goto A
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jg {
		goto A
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jh
	if jh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	if aw == 0 {
		goto B
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ji {
		goto B
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jj
	if jj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
B:
	if av == 0 {
		goto C
	}
	jk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jk {
		goto C
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jl
	if jl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	if au == 0 {
		goto D
	}
	jm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jm {
		goto D
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jn
	if jn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
D:
	if at == 0 {
		p = ar
		l = as
		goto b
	}
	jo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jo {
		p = ar
		l = as
		goto b
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jp
	if jp != 0 {
		p = ar
		l = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	p = ar
	l = as
	goto b
l:
	je = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < je {
		aq = aL
		ar = aM
		as = b
		at = aN
		au = aO
		av = aP
		aw = aQ
		goto k
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jf
	if jf != 0 {
		aq = aL
		ar = aM
		as = b
		at = aN
		au = aO
		av = aP
		aw = aQ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aq = aL
	ar = aM
	as = b
	at = aN
	au = aO
	av = aP
	aw = aQ
	goto k
ag:
	if di == 0 {
		aq = dc
		ar = dd
		as = b
		at = de
		au = df
		av = dg
		aw = dh
		goto k
	}
	aL = dc
	aM = dd
	aN = de
	aO = df
	aP = dg
	aQ = dh
	aR = di
	goto l
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b6 == 0 {
		goto E
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < i3 {
		goto E
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = i4
	if i4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
E:
	if B == 0 {
		goto F
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i5 {
		goto F
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = i6
	if i6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if C == 0 {
		goto G
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i7 {
		goto G
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i8
	if i8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if b7 == 0 {
		goto H
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < i9 {
		goto H
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ja
	if ja != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
H:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b8 == 0 {
		goto I
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jb {
		goto I
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jc
	if jc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
I:
	jd = m.G1
	Fn2814(m, jd+70042, ak, jd+3024)
	a = m.M
	dc = aj
	dd = 0
	de = al
	df = am
	dg = an
	dh = ao
	di = ap
	goto ag
c:
	aK = 0
	aj = aK
	B = P
	ak = Q
	C = R
	al = aK
	am = aK
	an = aK
	ao = aK
	ap = aK
	goto d
bA:
	jR = m.G33
	if v == jR {
		goto ah
	}
	jS = m.G34
	if v == jS {
		goto ah
	}
	jT = m.G5
	if v != jT {
		goto bB
	}
ah:
	jU = m.G33
	dS = base.B2i32(v == jU)
bC:
	dT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dT {
		goto ai
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dU
	if dU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dV
	if dS == dV {
		goto bD
	}
	jV = m.G33
	if o == jV {
		goto aj
	}
	jW = m.G34
	if o == jW {
		goto aj
	}
	jX = m.G5
	if o != jX {
		goto bE
	}
aj:
	jY = m.G33
	iQ = base.B2i32(o == jY)
bF:
	if iQ == 0 {
		goto bG
	}
	iR = m.G5
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < iS {
		p = iR
		l = b
		goto b
	}
	iT = m.G5
	*(*int32)(unsafe.Add(a, uint32(iT))) = iS + 1
	p = iT
	l = b
	goto b
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+160))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dD + 1
bH:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	v = m.Env.PyObject_VectorcallMethod(m, jM, b+144, int32(-2147483647), dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = v
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	dH = 283
	if v != 0 {
		goto bA
	}
	dI = 0
	P = dI
	Q = dH
	R = dI
	goto c
ac:
	switch l2 + -1 {
	case 0:
		cj = bu
		ck = 0
		goto al
	case 1:
		dw = bu
		goto am
	case 2:
		goto bI
	default:
		goto bt
	}
v:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bw == 0 {
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dt {
		goto i
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = du
	if du != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto i
ad:
	cg = 0
	jx = m.G1
	jy = Fn2916(m, l3, l1+l2<<2, b+144, cg, b+160, l2, cc, jx+70064, cg)
	a = m.M
	if jy < cg {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dn != 0 {
		ch = dn
		goto bJ
	}
	jz = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < do {
		goto bK
	}
	jA = m.G5
	*(*int32)(unsafe.Add(a, uint32(jA))) = do + 1
bK:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dp
	ch = dp
bJ:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dq != 0 {
		ci = dq
		goto bL
	}
	jB = m.G34
	dr = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < dr {
		goto bM
	}
	jC = m.G34
	*(*int32)(unsafe.Add(a, uint32(jC))) = dr + 1
bM:
	ds = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ds
	ci = ds
bL:
	if l2 != 0 {
		o = ci
		S = ch
		goto m
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if jD != 0 {
		o = ci
		S = ch
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv + 70064
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv + 99017
	jE = m.G26
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_Format(m, jF, bv+98397, b+112)
	a = m.M
	goto v
ae:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dm {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dm + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf
	goto ad
af:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dl {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dl + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ce
	goto ae
bs:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dk {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dk + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cd
	goto af
al:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dy {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dy + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cl
	if ck != 0 {
		cm = ck
		goto bR
	}
	jH = m.G5
	dz = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < dz {
		goto bS
	}
	jI = m.G5
	*(*int32)(unsafe.Add(a, uint32(jI))) = dz + 1
bS:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dA
	cm = dA
bR:
	if cj != 0 {
		o = cj
		S = cm
		goto m
	}
	jJ = m.G34
	dB = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < dB {
		goto bT
	}
	jK = m.G34
	*(*int32)(unsafe.Add(a, uint32(jK))) = dB + 1
bT:
	dC = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dC
	o = dC
	S = cm
	goto m
am:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dx {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dx + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	cj = dw
	ck = by
	goto al
bI:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dv {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dv + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	dw = bx
	goto am
bu:
	dJ = ax + 7679
	goto bv
bw:
	dK = 1
	goto bx
by:
	dL = ax + 99017
	goto bz
bB:
	E = 0
	dR = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dR < E {
		aj = E
		B = E
		ak = dH
		C = E
		al = E
		am = E
		an = E
		ao = E
		ap = E
		goto d
	}
	dS = dR
	goto bC
bW:
	iX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+52))
	iZ = *(*int32)(unsafe.Add(a, uint32(iX)+56))
	if iZ == 0 {
		goto an
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	if i0 == 0 {
		goto an
	}
	oi = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	aJ = oi
ao:
	X = 0
	if aJ == X {
		aj = X
		B = X
		ak = iW
		C = iV
		al = X
		am = X
		an = X
		ao = X
		ap = X
		goto d
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < i1 {
		p = aJ
		l = b
		goto b
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = i2
	if i2 != 0 {
		p = aJ
		l = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = aJ
	l = b
	goto b
n:
	P = 0
	Q = b4
	R = b5
	goto c
bD:
	jZ = m.G5
	if S == jZ {
		goto ap
	}
	j0 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[60])))
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if dZ == 0 {
		goto bX
	}
	j2 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, e, dY)
	a = m.M
	ay = j2
bY:
	if ay != 0 {
		goto bZ
	}
	d0 = 0
	P = d0
	Q = 292
	R = d0
	goto c
bE:
	dW = 0
	dX = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dW <= dX {
		iQ = dX
		goto bF
	}
	P = 0
	Q = 284
	R = dW
	goto c
ap:
	ki = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[60])))
	kj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eg == 0 {
		goto b0
	}
	kk = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, e, ef)
	a = m.M
	d = kk
b1:
	eh = 0
	if d != 0 {
		goto b2
	}
	P = 0
	Q = 294
	R = eh
	goto c
bX:
	j3 = m.Env.PyObject_GetAttr(m, e, dY)
	a = m.M
	ay = j3
	goto bY
bZ:
	j4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+84))
	d1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	if j5&33554432 != 0 {
		goto ap
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d3
	j6 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[60])))
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if d5 == d3 {
		goto b3
	}
	j8 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, e, d4)
	a = m.M
	Y = j8
b4:
	d6 = 0
	az = 293
	if Y != 0 {
		goto b5
	}
	P = d6
	Q = az
	R = 0
	goto c
b3:
	j9 = m.Env.PyObject_GetAttr(m, e, d4)
	a = m.M
	Y = j9
	goto b4
b5:
	ka = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[61])))
	kb = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if cn == kb {
		goto b6
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(co)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(d7)+84))
	kd = m.G15
	if d7 == kd {
		goto ar
	}
	if kc&268435456 == 0 {
		goto ar
	}
b6:
	ke = m.Env.PyNumber_Remainder(m, cn, co)
	a = m.M
	Z = ke
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Z
	if Z == 0 {
		P = d6
		Q = az
		R = Y
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
as:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	kg = m.G26
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	aS = Fn2806(m, kh, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cp
	ea = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ea {
		goto at
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eb
	if eb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
at:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ec
	if aS == ec {
		b4 = az
		b5 = cp
		goto n
	}
	aT = 0
	Fn2849(m, aS, aT, aT)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ed {
		b4 = az
		b5 = aT
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ee
	if ee != 0 {
		b4 = az
		b5 = aT
		goto n
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	P = 0
	Q = az
	R = aT
	goto c
ar:
	kf = m.Env.PyUnicode_Format(m, cn, co)
	a = m.M
	Z = kf
	goto b7
b0:
	kl = m.Env.PyObject_GetAttr(m, e, ef)
	a = m.M
	d = kl
	goto b1
b2:
	km = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[62])))
	kn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if ej == 0 {
		goto b8
	}
	ko = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, e, ei)
	a = m.M
	w = ko
b9:
	if w != 0 {
		goto ca
	}
	cr = 0
	cs = eh
au:
	aU = 0
	aj = aU
	B = cr
	ak = 295
	C = cs
	al = aU
	am = aU
	an = aU
	ao = aU
	ap = d
	goto d
b8:
	kp = m.Env.PyObject_GetAttr(m, e, ei)
	a = m.M
	w = kp
	goto b9
av:
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aw:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = F
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[63])))
	kA = m.Env.PyObject_HasAttrWithError(m, j, kz)
	a = m.M
	switch kA + 1 {
	case 0:
		aj = j
		B = F
		ak = 296
		C = F
		al = F
		am = F
		an = F
		ao = F
		ap = d
		goto d
	case 1:
		goto cb
	default:
	}
	kB = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[63])))
	kC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	es = *(*int32)(unsafe.Add(a, uint32(kC)+72))
	if es == 0 {
		goto cc
	}
	kD = m.T0[es].(func(*base.Module, int32, int32) int32)(m, j, er)
	a = m.M
	aA = kD
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aA
	if aA != 0 {
		goto ce
	}
	aH = 297
	aI = F
e:
	br = 0
	aj = j
	B = br
	ak = aH
	C = aI
	al = br
	am = br
	an = br
	ao = br
	ap = d
	goto d
ca:
	kq = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[64])))
	kr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	el = *(*int32)(unsafe.Add(a, uint32(kr)+64))
	if el == 0 {
		goto cf
	}
	ks = m.G1
	kt = m.Env.Py_EnterRecursiveCall(m, ks+12836)
	a = m.M
	if kt != 0 {
		goto ax
	}
	em = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, w, ek, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if em != 0 {
		j = em
		goto av
	}
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku != 0 {
		goto ax
	}
	kv = m.G1
	kw = m.G28
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	m.Env.PyErr_SetString(m, kx, kv+47128)
	a = m.M
ax:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = en
	cr = w
	cs = en
	goto au
cf:
	eo = 0
	cq = m.Env.PyObject_Call(m, w, ek, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cq
	if cq != 0 {
		j = cq
		goto av
	}
	cr = w
	cs = eo
	goto au
f:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	kZ = m.G33
	if o == kZ {
		goto ay
	}
	k0 = m.G34
	if o == k0 {
		goto ay
	}
	k1 = m.G5
	if o != k1 {
		goto cg
	}
ay:
	k2 = m.G33
	eR = base.B2i32(o == k2)
ch:
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+84))
	eS = k4 & 268435456
	if eR != 0 {
		goto ci
	}
	eT = 0
	if eS != 0 {
		goto cj
	}
	bf = 0
	ai = d
J:
	iF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iF {
		bY = eT
		bZ = bf
		bg = ai
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = iF + 1
	bY = eT
	bZ = bf
	bg = ai
K:
	iG = 0
	aL = f
	aM = bg
	aN = iG
	aO = iG
	aP = bY
	aQ = bZ
	aR = bg
	goto l
az:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = eO
	goto f
cb:
	kF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kG = m.G15
	if kF != kG {
		goto ck
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		ew = ct
		goto cl
	}
	ev = ct + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ev
	ew = ev
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j
	aB = j
	cu = ew
cm:
	if 1073741823 < cu {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cu + 1
cn:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ex
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB
	kK = m.Env.PyObject_VectorcallMethod(m, kJ, b+144, int32(-2147483647), ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kK
	ey = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ey {
		goto aA
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ez
	if ez != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aA:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eA {
		goto aB
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = eB
	if eB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aB:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bC
	bD = 300
	q = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if q == bC {
		aH = bD
		aI = bC
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kL = m.G15
	if eC == kL {
		goto aC
	}
	kM = m.G5
	if q == kM {
		goto aC
	}
	eD = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eD + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kN
	kO = m.G26
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, eD+26051, b+96)
	a = m.M
	aH = bD
	aI = bC
	goto e
cc:
	kE = m.Env.PyObject_GetAttr(m, j, er)
	a = m.M
	aA = kE
	goto cd
ce:
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		f = aA
		goto f
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu == 0 {
		eO = aA
		goto az
	}
	f = aA
	goto f
ck:
	bB = m.Env.PyObject_Str(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bB
	if bB == 0 {
		aH = 300
		aI = F
		goto e
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bB)))
	aB = bB
	cu = kH
	goto cm
aC:
	eE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eE {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eE + 1
co:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bE
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	aa = m.Env.PyObject_VectorcallMethod(m, kS, b+144, int32(-2147483647), bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aa
	eF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eF {
		goto L
	}
	cw = eF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		eH = cw
		goto cp
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG
cp:
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eI
	if eI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eJ
	if aa == eJ {
		aH = bD
		aI = bE
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kT = m.G15
	if eK == kT {
		goto cq
	}
	kU = m.G5
	if aa != kU {
		eL = m.G1
		kV = *(*int32)(unsafe.Add(a, uint32(eK)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = eL + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = kV
		kW = m.G26
		kX = *(*int32)(unsafe.Add(a, uint32(kW)))
		kY = m.Env.PyErr_Format(m, kX, eL+26051, b+80)
		a = m.M
		aH = bD
		aI = bE
		goto e
	}
cq:
	eM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eM {
		f = aa
		goto f
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eN
	if eN != 0 {
		f = aa
		goto f
	}
	eO = aa
	goto az
g:
	aj = f
	B = bk
	ak = bl
	C = bm
	al = bn
	am = bo
	an = bp
	ao = bq
	ap = d
	goto d
h:
	b0 = 0
	bk = bh
	bl = bi
	bm = bj
	bn = b0
	bo = b0
	bp = b0
	bq = b0
	goto g
cg:
	eP = 0
	eQ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if eP <= eQ {
		eR = eQ
		goto ch
	}
	bh = 0
	bi = 302
	bj = eP
	goto h
aD:
	iP = 0
	bh = iP
	bi = 303
	bj = iP
	goto h
aE:
	bh = 0
	bi = e1
	bj = iO
	goto h
aF:
	iN = 0
	bk = iI
	bl = iJ
	bm = iK
	bn = iL
	bo = iN
	bp = iN
	bq = iM
	goto g
a:
	iH = 0
	iI = iH
	iJ = g
	iK = h
	iL = iH
	iM = i
	goto aF
cr:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	oa = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2936(m, aD, n8, n9, oa)
	a = m.M
	g = da
	h = 0
	i = bV
	goto a
M:
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2790(m, nZ)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bW
	Fn2790(m, db)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2790(m, n0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bW
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2790(m, n1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bW
	n2 = m.G54
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = Fn2935(m, aD, n3)
	a = m.M
	if n4 == bW {
		goto cr
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+88)) = iC
	if bX == iC {
		goto N
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iD {
		goto N
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iE
	if iE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
N:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2936(m, aD, n5, n6, n7)
	a = m.M
	bf = bV
	ai = d
	goto J
O:
	nW = *(*int32)(unsafe.Add(a, uint32(b)+180))
	nX = *(*int32)(unsafe.Add(a, uint32(b)+176))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2936(m, aX, nW, nX, nY)
	a = m.M
	da = c8
	db = c9
	bV = n
	goto M
ci:
	if eS == 0 {
		goto cs
	}
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	cD = lO
ct:
	T = *(*int32)(unsafe.Add(a, uint32(cD)))
	if T == 0 {
		goto cu
	}
	lP = m.G5
	if T != lP {
		goto cv
	}
cu:
	fO = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if fO != 0 {
		cD = fO
		goto ct
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a1
	U = a1
	ad = a1
	ae = a1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = U
	lR = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[67])))
	lS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if fS == 0 {
		goto cx
	}
	lT = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, d, fR)
	a = m.M
	H = lT
cy:
	if H == 0 {
		goto o
	}
	lV = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[68])))
	lW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(lW)+64))
	if fU == 0 {
		goto cz
	}
	lX = m.G1
	lY = m.Env.Py_EnterRecursiveCall(m, lX+12836)
	a = m.M
	if lY != 0 {
		goto o
	}
	fV = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, H, fT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fV != 0 {
		fY = fV
		goto aG
	}
	lZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lZ != 0 {
		goto o
	}
	l4 = m.G1
	l5 = m.G28
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.Env.PyErr_SetString(m, l6, l4+47128)
	a = m.M
o:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bK
	Fn2790(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bK
	l7 = m.G54
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = Fn2935(m, a0, l8)
	a = m.M
	if l9 != 0 {
		goto cA
	}
	gg = 315
cB:
	Fn2936(m, a0, ae, ad, U)
	a = m.M
	bh = 0
	bi = gg
	bj = bK
	goto h
cj:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eU
	eV = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[69])))
	cx = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[70])))
	k6 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, k5, cx, k6)
	a = m.M
	if aV == eU {
		goto cC
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		G = aV
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eW + 1
	G = aV
aH:
	la = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[71])))
	lb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if e0 == 0 {
		goto cD
	}
	lc = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, G, eZ)
	a = m.M
	x = lc
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = x
	e1 = 303
	if x != 0 {
		goto cF
	}
	bh = G
	bi = e1
	bj = 0
	goto h
cC:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto cG
	}
	k7 = m.G8
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_GivenExceptionMatches(m, eX, k8)
	a = m.M
	if k9 == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	eY = Fn2817(m, cx)
	a = m.M
	if eY == 0 {
		goto aD
	}
	G = eY
	goto aH
cD:
	ld = m.Env.PyObject_GetAttr(m, G, eZ)
	a = m.M
	x = ld
	goto cE
cF:
	e2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e2 {
		goto aI
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e3
	if e3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	le = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lf = m.G32
	if le == lf {
		goto cH
	}
	aC = 0
	e8 = b + 148
	aW = x
	e9 = -2147483647
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aC
	y = Fn2806(m, aW, e8, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = y
	if aC == 0 {
		goto P
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fa {
		goto P
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fb
	if fb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
P:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fd {
		goto aJ
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fe
	if fe != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aJ:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ff
	if y == ff {
		iO = fc
		goto aE
	}
	lg = m.G33
	if y == lg {
		goto aK
	}
	lh = m.G34
	if y == lh {
		goto aK
	}
	li = m.G5
	if y != li {
		goto cJ
	}
aK:
	lj = m.G33
	fi = base.B2i32(y == lj)
cK:
	fj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fj {
		goto aL
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fk
	if fk != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aL:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cy
	if fi == cy {
		bf = cy
		ai = d
		goto J
	}
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2934(m, aD, b+192, b+188, b+184)
	a = m.M
	lk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[67])))
	ll = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if fm == 0 {
		goto cL
	}
	lm = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, d, fl)
	a = m.M
	ab = lm
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ab
	fn = 305
	if ab != 0 {
		goto cN
	}
	fo = 0
	da = fn
	db = fo
	bV = fo
	goto M
cH:
	bF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < e4 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = e4 + 1
cO:
	e5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < e5 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = e5 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bG
	e6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e6 {
		goto aM
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e7
	if e7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aM:
	aC = bF
	e8 = b + 144
	aW = bG
	e9 = 2
	goto cI
cJ:
	fg = 0
	fh = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if fh < fg {
		iO = fg
		goto aE
	}
	fi = fh
	goto cK
cL:
	ln = m.Env.PyObject_GetAttr(m, d, fl)
	a = m.M
	ab = ln
	goto cM
cN:
	bH = 0
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[68])))
	n = Fn2850(m, ab, lp, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	if n == bH {
		da = fn
		db = bH
		bV = bH
		goto M
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fp {
		goto aN
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fq
	if fq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2934(m, aX, b+180, b+176, b+172)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fr {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fr + 1
cQ:
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fs {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fs + 1
cR:
	ft = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	aY = m.Env.PyObject_VectorcallMethod(m, lr, b+144, int32(-2147483646), int32(0))
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	if aY == 0 {
		fE = n
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	fw = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	fx = m.Env.PyObject_VectorcallMethod(m, lt, b+144, int32(-2147483645), int32(0))
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fy {
		goto aQ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fz
	if fz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fA {
		goto aR
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fB
	if fB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aR:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cz
	if fx == cz {
		fE = cz
		goto aP
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fC {
		goto aS
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fD
	if fD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bI
	lu = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn2790(m, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	lv = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn2790(m, lv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bI
	lw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2790(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bI
	fN = fx
cS:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2790(m, lL)
	a = m.M
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	lM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn2790(m, lM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cC
	lN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2790(m, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	bf = n
	ai = fN
	goto J
aP:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aZ
	Fn2790(m, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	lx = m.G55
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = Fn2935(m, aX, ly)
	a = m.M
	if lz == 0 {
		c8 = 307
		c9 = aZ
		goto O
	}
	cA = m.G1
	Fn2814(m, cA+70042, 307, cA+3024)
	a = m.M
	Fn2927(m, aX, b+196, b+204, b+200)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[75])))
	lA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fG == 0 {
		goto cT
	}
	lB = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, n, fF)
	a = m.M
	ac = lB
cU:
	fH = 309
	if ac == 0 {
		c8 = fH
		c9 = aZ
		goto O
	}
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[76])))
	fI = Fn2850(m, ac, lE, 0)
	a = m.M
	if fI != 0 {
		goto cV
	}
	c8 = fH
	c9 = ac
	goto O
cT:
	lC = m.Env.PyObject_GetAttr(m, n, fF)
	a = m.M
	ac = lC
	goto cU
cV:
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fJ {
		goto aT
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fK
	if fK != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aT:
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fL {
		goto aU
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fM
	if fM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aU:
	lF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2790(m, lF)
	a = m.M
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cB
	lG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2790(m, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cB
	lH = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2790(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cB
	lI = *(*int32)(unsafe.Add(a, uint32(b)+180))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2936(m, aX, lI, lJ, lK)
	a = m.M
	fN = fI
	goto cS
p:
	mf = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[77])))
	mg = m.G5
	if a2 != mg {
		goto cW
	}
	mh = m.G5
	if f != mh {
		goto q
	}
Q:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gm
	gn = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[69])))
	cI = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[78])))
	ms = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, mr, cI, ms)
	a = m.M
	if a3 == gm {
		goto cX
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gp {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gp + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a3
	ah = a3
cZ:
	nP = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[79])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if ig == 0 {
		goto c0
	}
	nR = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, ah, ie)
	a = m.M
	O = nR
c1:
	ih = 325
	if O == 0 {
		bU = ih
		goto r
	}
	ii = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ii {
		goto aV
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ij
	if ij != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aV:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ik
	nT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	nU = m.G32
	if nT == nU {
		goto c2
	}
	ip = -2147483647
	iq = ik
	ir = b + 148
	be = O
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iq
	nV = Fn2806(m, be, ir, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nV
	bT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bT == 0 {
		goto R
	}
	is = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < is {
		goto R
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = it
	if it != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
R:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iv {
		goto aW
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iw
	if iw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aW:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ix == 0 {
		g = ih
		h = iu
		i = c
		goto a
	}
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iy
	iz = ix
	iA = iy
c4:
	iB = 0
	aL = f
	aM = iz
	aN = iB
	aO = iB
	aP = iA
	aQ = c
	aR = d
	goto l
cs:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f9 {
		c = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f9 + 1
	c = d
	goto p
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = T
	fP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fP {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fP + 1
c5:
	bJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bJ
	fQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fQ {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fQ + 1
c6:
	lQ = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = lQ
	ad = T
	ae = bJ
	goto cw
cx:
	lU = m.Env.PyObject_GetAttr(m, d, fR)
	a = m.M
	H = lU
	goto cy
aG:
	fZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fZ {
		goto aX
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f0
	if f0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cE
	if ae == cE {
		goto S
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f1 {
		goto S
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f2
	if f2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f3
	if ad == f3 {
		goto T
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f4 {
		goto T
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f5
	if f5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f6
	if U == f6 {
		goto U
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f7 {
		goto U
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f8
	if f8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	c = fY
	goto p
cz:
	fW = 0
	fX = m.Env.PyObject_Call(m, H, fT, fW)
	a = m.M
	if fX == fW {
		goto o
	}
	fY = fX
	goto aG
c7:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2790(m, mc)
	a = m.M
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cF
	md = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2790(m, md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cF
	me = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2790(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cF
	Fn2936(m, a0, ae, ad, U)
	a = m.M
	c = gd
	goto p
cA:
	ga = m.G1
	Fn2814(m, ga+70042, 315, ga+3024)
	a = m.M
	Fn2927(m, a0, b+204, b+200, b+196)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gb + 1
c8:
	gc = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	gd = m.Env.PyObject_VectorcallMethod(m, mb, b+144, int32(-2147483646), int32(0))
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ge {
		goto aY
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gf
	if gf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	if gd != 0 {
		goto c7
	}
	gg = 321
	goto cB
r:
	g = bU
	h = 0
	i = c
	goto a
c9:
	mw = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[81])))
	mx = m.G5
	if a4 != mx {
		goto da
	}
	my = m.G5
	if f != my {
		goto s
	}
V:
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[82])))
	gx = Fn2805(m, mJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gx
	t = 329
	if gx == 0 {
		bU = t
		goto r
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gy + 1
db:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bL
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	gz = m.Env.PyObject_VectorcallMethod(m, mL, b+144, int32(-2147483647), bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gA {
		aE = gz
		goto dc
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gB
	if gB != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dd:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aE = mM
dc:
	if aE == 0 {
		g = t
		h = bL
		i = c
		goto a
	}
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[84])))
	a5 = m.Env.PyBytes_Join(m, mO, aE)
	a = m.M
	if a5 == 0 {
		g = t
		h = bL
		i = c
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gC {
		goto aZ
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gD
	if gD != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aZ:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gE
	af = *(*int32)(unsafe.Add(a, uint32(b)+200))
	mP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	mQ = m.G32
	if mP == mQ {
		goto de
	}
	a6 = af
	gJ = b + 148
	cN = gE
	gK = -2147483647
df:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	k = Fn2806(m, a6, gJ, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	Fn2790(m, cN)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gL {
		goto a0
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gM
	if gM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a0:
	gN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gN {
		goto a1
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gO
	if gO != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a1:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a7
	if k == a7 {
		g = t
		h = a7
		i = c
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mR = m.G16
	if gP == mR {
		goto dg
	}
	mS = m.G22
	if gP != mS {
		goto dh
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gQ != 2 {
		a9 = gQ
		goto a2
	}
	gR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gS {
		gT = gR
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gS + 1
	mT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gT = mT
di:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a8
	cO = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(cO)))
	if gU <= 1073741823 {
		g0 = gU
		cR = cO
		g1 = a8
		goto a3
	}
	cS = cO
	cT = a8
a4:
	g2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g2 {
		goto a5
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g3
	if g3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	s = cS
	z = cT
W:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m8 = m.G22
	if hg == m8 {
		goto dj
	}
	m9 = m.G16
	if hg != m9 {
		goto dk
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s
	hh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hh {
		cX = 0
		bN = hf
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hh + 1
	hi = 0
	cX = hi
	bN = hi
a6:
	K = cX
	L = 0
X:
	V = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bN != 0 {
		goto dl
	}
	nb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nc = m.G22
	hl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if nb != nc {
		goto dm
	}
	if hl <= K {
		goto t
	}
	nd = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(nd+K<<2)))
	hm = *(*int32)(unsafe.Add(a, uint32(cY)))
	if hm < 1073741824 {
		c0 = cY
		ho = hm
		goto a7
	}
	c1 = cY
a8:
	bO = K + 1
	aG = c1
dn:
	if L == 0 {
		goto Y
	}
	hv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hv {
		goto Y
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hw
	if hw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	nh = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[85])))
	ni = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(ni)+72))
	if hy == 0 {
		goto do
	}
	nj = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, e, hx)
	a = m.M
	u = nj
dp:
	hz = 0
	if u == hz {
		goto a9
	}
	hA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hA {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hA + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	bP = m.Env.PyObject_VectorcallMethod(m, nm, b+144, int32(-2147483645), int32(0))
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(u)))
	if hB < 1073741824 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
Z:
	if bP == 0 {
		goto a9
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hF {
		K = bO
		L = aG
		goto X
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hG
	if hG != 0 {
		K = bO
		L = aG
		goto X
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	K = bO
	L = aG
	goto X
ba:
	if gl == 0 {
		goto c9
	}
	goto Q
q:
	gh = 324
	I = m.Env.PyObject_RichCompare(m, f, a2, int32(2))
	a = m.M
	if I == 0 {
		bU = gh
		goto r
	}
	mm = m.G33
	if I == mm {
		goto bb
	}
	mn = m.G34
	if I == mn {
		goto bb
	}
	mo = m.G5
	if I != mo {
		goto ds
	}
bb:
	mp = m.G33
	cH = base.B2i32(I == mp)
dt:
	gi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gi {
		goto bc
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gj
	if gj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bc:
	gk = 0
	if cH < gk {
		g = gh
		h = gk
		i = c
		goto a
	}
	gl = cH
	goto ba
cW:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mi = m.G12
	if cG == mi {
		goto q
	}
	mj = m.G11
	if cG != mj {
		goto du
	}
	if f == a2 {
		goto Q
	}
	goto q
du:
	mk = m.G15
	if cG != mk {
		goto q
	}
	if f == a2 {
		goto Q
	}
	ml = m.Env.PyUnicode_Equal(m, f, a2)
	a = m.M
	gl = base.B2i32(ml != 0)
	goto ba
ds:
	mq = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cH = mq
	goto dt
cX:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto bd
	}
	mt = m.G8
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_GivenExceptionMatches(m, gq, mu)
	a = m.M
	if mv != 0 {
		goto dv
	}
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gr
	g = 325
	h = gr
	i = c
	goto a
bd:
	cJ = Fn2817(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cJ
	if cJ != 0 {
		ah = cJ
		goto cZ
	}
	g = 325
	h = 0
	i = c
	goto a
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
be:
	id = 0
	bk = id
	bl = 330
	bm = hj
	bn = id
	bo = s
	bp = z
	bq = c
	goto g
a9:
	bk = 0
	bl = 331
	bm = hz
	bn = aG
	bo = s
	bp = z
	bq = c
	goto g
dw:
	hH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hH {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hH + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	hI = 0
	bQ = 333
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[87])))
	hJ = Fn2962(m, f, no)
	a = m.M
	if hJ < hI {
		g = bQ
		h = hI
		i = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if hJ != 0 {
		goto aa
	}
	hK = 0
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[88])))
	hL = Fn2962(m, N, nq)
	a = m.M
	if hL < hK {
		g = bQ
		h = hK
		i = c
		goto a
	}
	if hL != 0 {
		goto aa
	}
	hM = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[89])))
	hN = Fn2962(m, N, ns)
	a = m.M
	if hN < hM {
		g = bQ
		h = hM
		i = c
		goto a
	}
	if hN != 0 {
		goto aa
	}
	hO = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[90])))
	hP = Fn2962(m, N, nu)
	a = m.M
	if hP < hO {
		g = bQ
		h = hO
		i = c
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hQ {
		goto bf
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hR
	if hR != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	if hP != 0 {
		goto u
	}
	nv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(nv)+87)))
	if nw&16 == 0 {
		goto dy
	}
	hS = 0
	hT = *(*int32)(unsafe.Add(a, uint32(c)))
	if hT <= 1073741823 {
		goto dz
	}
	c6 = hS
bg:
	ic = 0
	aL = f
	aM = c
	aN = ic
	aO = ic
	aP = c6
	aQ = c
	aR = d
	goto l
bh:
	if gw == 0 {
		goto dw
	}
	goto V
s:
	gs = 326
	J = m.Env.PyObject_RichCompare(m, f, a4, int32(2))
	a = m.M
	if J == 0 {
		bU = gs
		goto r
	}
	mD = m.G33
	if J == mD {
		goto bi
	}
	mE = m.G34
	if J == mE {
		goto bi
	}
	mF = m.G5
	if J != mF {
		goto dA
	}
bi:
	mG = m.G33
	cL = base.B2i32(J == mG)
dB:
	gt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gt {
		goto bj
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gu
	if gu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bj:
	gv = 0
	if cL < gv {
		g = gs
		h = gv
		i = c
		goto a
	}
	gw = cL
	goto bh
da:
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mz = m.G12
	if cK == mz {
		goto s
	}
	mA = m.G11
	if cK != mA {
		goto dC
	}
	if f == a4 {
		goto V
	}
	goto s
dC:
	mB = m.G15
	if cK != mB {
		goto s
	}
	if f == a4 {
		goto V
	}
	mC = m.Env.PyUnicode_Equal(m, f, a4)
	a = m.M
	gw = base.B2i32(mC != 0)
	goto bh
dA:
	mH = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cL = mH
	goto dB
de:
	bM = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gF {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gF + 1
dD:
	gG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gG {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gG + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bM
	gH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gH {
		goto bk
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gI
	if gI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bk:
	a6 = bM
	gJ = b + 144
	cN = cM
	gK = 2
	goto df
dh:
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r == 0 {
		g = t
		h = a7
		i = c
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g4 {
		goto bl
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g5
	if g5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bl:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cU
	m1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(m1)+112))
	aF = m.T0[cV].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aF
	if aF == cU {
		g6 = cU
		goto dF
	}
	bb = m.T0[cV].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bb != 0 {
		goto dG
	}
	g6 = 1
dF:
	g7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g7 {
		goto bm
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g8
	if g8 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bm:
	g9 = 0
	m2 = Fn2951(m)
	a = m.M
	if m2 != 0 {
		g = t
		h = g9
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g6
	ha = m.G1
	if aF != 0 {
		goto dH
	}
	hb = 26280
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ha + hb
	m3 = m.G39
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, ha+49410, b+64)
	a = m.M
	g = t
	h = g9
	i = c
	goto a
a3:
	*(*int32)(unsafe.Add(a, uint32(cR))) = g0 + 1
	cS = cR
	cT = g1
	goto a4
dJ:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ba
	gY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gY {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gY + 1
dK:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gZ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= gZ {
		cS = cQ
		cT = ba
		goto a4
	}
	g0 = gZ
	cR = cQ
	g1 = ba
	goto a3
a2:
	if a9 < 3 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	mU = m.G1
	mV = m.G39
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+98481, b+32)
	a = m.M
	g = t
	h = a7
	i = c
	goto a
dg:
	gV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gV == 2 {
		goto dJ
	}
	a9 = gV
	goto a2
dL:
	cP = 0
	if a9 < cP {
		g = t
		h = cP
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	gW = m.G1
	if a9 == 1 {
		goto dM
	}
	gX = 26280
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gW + gX
	mY = m.G39
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, gW+49410, b+48)
	a = m.M
	g = t
	h = cP
	i = c
	goto a
dM:
	gX = 99017
	goto dN
dG:
	hc = 0
	m6 = m.T0[cV].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	m7 = Fn2950(m, m6, 2)
	a = m.M
	if hc <= m7 {
		goto dO
	}
	iI = bb
	iJ = t
	iK = r
	iL = hc
	iM = c
	goto aF
dH:
	hb = 99017
	goto dI
dO:
	hd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hd {
		s = bb
		z = aF
		goto W
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = he
	if he != 0 {
		s = bb
		z = aF
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = bb
	z = aF
	goto W
dk:
	cW = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cW
	hj = 0
	if cW == hj {
		goto be
	}
	na = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(na)+112))
	if hk == 0 {
		goto be
	}
	cX = -1
	bN = hk
	goto a6
t:
	hs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hs {
		goto bn
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ht
	if ht != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hu {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hu + 1
dP:
	dc = f
	dd = z
	de = L
	df = s
	dg = z
	dh = c
	di = d
	goto ag
dl:
	hp = m.T0[bN].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if hp != 0 {
		bO = K
		aG = hp
		goto dn
	}
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto t
	}
	ne = m.G37
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = Fn2838(m, hq, nf)
	a = m.M
	if ng != 0 {
		goto dQ
	}
	hr = 0
	bk = hr
	bl = 330
	bm = hr
	bn = L
	bo = s
	bp = z
	bq = c
	goto g
a7:
	*(*int32)(unsafe.Add(a, uint32(c0))) = ho + 1
	c1 = c0
	goto a8
dm:
	if hl <= K {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(V+K<<2+16)))
	hn = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hn {
		c1 = cZ
		goto a8
	}
	c0 = cZ
	ho = hn
	goto a7
dQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
do:
	nk = m.Env.PyObject_GetAttr(m, e, hx)
	a = m.M
	u = nk
	goto dp
dr:
	c2 = hB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c2
	if c2 == 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	hD = c2
dS:
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hE
	if hE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto Z
dR:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hC {
		goto Z
	}
	hD = hC
	goto dS
dy:
	ia = 0
	ib = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ib {
		bY = ia
		bZ = c
		bg = d
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ib + 1
	bY = ia
	bZ = c
	bg = d
	goto K
dz:
	*(*int32)(unsafe.Add(a, uint32(c))) = hT + 1
	c6 = hS
	goto bg
u:
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2934(m, ag, b+192, b+188, b+184)
	a = m.M
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[91])))
	W = Fn2805(m, ny)
	a = m.M
	if W == 0 {
		goto bo
	}
	nz = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nA = m.G32
	if nz == nA {
		goto dT
	}
	h0 = b + 148
	c5 = 0
	bc = W
	h1 = -2147483647
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c5
	h2 = Fn2806(m, bc, h0, h1)
	a = m.M
	Fn2790(m, c5)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < h3 {
		goto bp
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = h4
	if h4 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bp:
	if h2 == 0 {
		goto bo
	}
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h5
	nB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nD = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2936(m, ag, nB, nC, nD)
	a = m.M
	iz = h2
	iA = h5
	goto c4
aa:
	hU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hU {
		goto u
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hV
	if hV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto u
bo:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2790(m, nE)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bd
	nF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2790(m, nF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bd
	nG = m.G39
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = Fn2935(m, ag, nH)
	a = m.M
	if nI == bd {
		goto dV
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = h6
	if bR == h6 {
		goto ab
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h7 {
		goto ab
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = h8
	if h8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ab:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h9 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h9 + 1
dW:
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2936(m, ag, nJ, nK, nL)
	a = m.M
	c6 = 0
	goto bg
dT:
	c3 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hW {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = hW + 1
dX:
	hX = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hX {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = hX + 1
dY:
	hY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hY {
		goto bq
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hZ
	if hZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bq:
	h0 = b + 144
	c5 = c4
	bc = c3
	h1 = 2
	goto dU
dV:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2936(m, ag, nM, nN, nO)
	a = m.M
	g = 335
	h = bd
	i = c
	goto a
c0:
	nS = m.Env.PyObject_GetAttr(m, ah, ie)
	a = m.M
	O = nS
	goto c1
c2:
	bS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bS
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	il = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < il {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = il + 1
dZ:
	im = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < im {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = im + 1
d0:
	in = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < in {
		goto br
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = io
	if io != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
br:
	ip = 2
	iq = bS
	ir = b + 144
	be = c7
	goto c3
bG:
	ob = m.G5
	oc = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[60])))
	od = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if S != ob {
		goto d1
	}
	if b2 == 0 {
		goto d2
	}
	oe = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, e, b1)
	a = m.M
	b3 = oe
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b3
	if b3 != 0 {
		p = b3
		l = b
		goto b
	}
	iU = 0
	P = iU
	Q = 287
	R = iU
	goto c
d1:
	if b2 == 0 {
		goto d4
	}
	og = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, e, b1)
	a = m.M
	A = og
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = A
	iV = 0
	iW = 289
	if A != 0 {
		goto bW
	}
	b4 = iW
	b5 = iV
	goto n
d2:
	of = m.Env.PyObject_GetAttr(m, e, b1)
	a = m.M
	b3 = of
	goto d3
d4:
	oh = m.Env.PyObject_GetAttr(m, e, b1)
	a = m.M
	A = oh
	goto d5
an:
	if iY == 0 {
		goto d6
	}
	oj = *(*int32)(unsafe.Add(a, uint32(iY)+12))
	if oj != 0 {
		ok = Fn2963(m, A, S)
		a = m.M
		aJ = ok
		goto ao
	}
d6:
	ol = Fn2964(m, A, S)
	a = m.M
	aJ = ol
	goto ao
}
func Fn3598(m *base.Module, l0 int32) int32 {
	a := m.M
	var iD, b, iE, c3, iF, iG, iH, c4, c5, bG, bY, c6, c7, c8, c9, da int32
	var db, bZ, iI, iJ, iK, iL, b0, b1, dc, iM, dd, b2, iN, de, iO, df int32
	var dg, dh, di, dj, dk, dl, b3, p, a4, dm, dn, b4, iP, iQ, aI, bH int32
	var av, iR, iS, do, dp, iT, dq, dr, b5, a5, iU, iV, b6, bI, b7, b8 int32
	var bJ, bK, b9, ca, bL, cb, iW, iX, ds, dt, bM, iY, bN, du, dv, iZ int32
	var dw, dx, cc, bO, dy, dz, dA, cd, ce, dB, dC, dD, dE, dF, cf, dG int32
	var dH, i0, i1, i2, dI, i3, dJ, i4, i5, dK, a6, dL, dM, dN, dO, i6 int32
	var i7, dP, i8, i9, cg, ja, dQ, jb, jc, jd, ch, je, jf, jg, jh, ci int32
	var ji, jj, dR, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var cj, aJ, dS, dT, jx, jy, jz, dU, dV, dW, ck, jA, jB, aK, dX, jC int32
	var jD, jE, dY, dZ, bP, jF, jG, aL, d0, jH, jI, jJ, d1, d2, d3, jK int32
	var cl, jL, aw, d4, jM, d5, aM, d6, jN, jO, jP, d7, d8, d9, ea, cm int32
	var jQ, jR, jS, I, eb, ec, bQ, ed, aN, ee, jT, jU, jV, ef, eg, aO int32
	var eh, jW, jX, jY, ei, ej, ek, el, em, jZ, cn, j0, ax, en, j1, eo int32
	var aP, ep, j2, j3, j4, eq, er, es, et, a7, j5, eu, j6, aQ, bR, j7 int32
	var co, ev, aR, j8, j9, ka, ew, ex, ey, ez, eA, eB, kb, eC, kc, ay int32
	var eD, kd, eE, aS, eF, ke, kf, kg, eG, eH, eI, eJ, eK, kh, eL, ki int32
	var az, eM, kj, eN, aT, eO, kk, kl, km, eP, eQ, eR, eS, eT, kn, eU int32
	var ko, aA, eV, kp, kq, aU, eW, eX, kr, ks, kt, eY, eZ, e0, e1, e2 int32
	var ku, n, kv, aB, e3, kw, e4, aV, e5, kx, ky, kz, e6, e7, e8, e9 int32
	var fa, kA, kB, a8, kC, kD, aW, fb, fc, cp, fd, kE, kF, kG, fe, ff int32
	var kH, kI, U, kJ, fg, kK, fh, kL, kM, r, fi, fj, kN, kO, V, kP int32
	var fk, kQ, fl, kR, kS, N, fm, fn, fo, kT, kU, W, kV, fp, kW, fq int32
	var kX, kY, aC, fr, fs, aX, ft, fu, fv, fw, fx, fy, fz, fA, kZ, k0 int32
	var k1, fB, fC, k2, k3, X, k4, fD, k5, fE, k6, k7, aY, fF, fG, fH int32
	var k8, k9, Y, fI, fJ, fK, fL, fM, la, lb, lc, ld, le, lf, lg, aZ int32
	var fN, fO, fP, s, fQ, fR, lh, li, fS, fT, fU, lj, cq, bS, fV, Z int32
	var cr, fW, lk, ll, lm, fX, fY, o, ln, lo, a0, fZ, lp, lq, f0, f1 int32
	var f2, bT, f3, lr, f4, f5, ls, f6, f7, lt, cs, f8, lu, lv, lw, aD int32
	var lx, ly, a1, f9, ga, lz, gb, gc, gd, ge, gf, gg, lA, lB, lC, gh int32
	var gi, lD, lE, aa, lF, gj, lG, gk, lH, lI, a2, gl, gm, t, gn, gp int32
	var lJ, lK, gq, gr, gs, lL, ct, bU, gt, ab, gu, gv, lM, lN, lO, gw int32
	var gx, q, gy, bV, gz, lP, lQ, lR, gA, gB, lS, lT, lU, cu, gC, lV int32
	var lW, lX, a9, lY, lZ, l1, l2, ac, l3, ba, gD, gE, l4, l5, l6, gF int32
	var gG, u, gH, cv, gI, l7, l8, l9, cw, gJ, ma, mb, mc, bb, md, me int32
	var mf, mg, ad, mh, bc, gK, gL, mi, mj, mk, gM, gN, v, gO, cx, gP int32
	var ml, mm, mn, cy, gQ, mo, mp, mq, bd, mr, ms, mt, mu, ae, mv, be int32
	var gR, gS, mw, mx, my, gT, gU, w, gV, cz, gW, mz, mA, mB, cA, gX int32
	var mC, mD, mE, bf, mF, mG, mH, mI, af, mJ, bg, gY, gZ, mK, mL, mM int32
	var g0, g1, x, g2, cB, g3, mN, mO, mP, cC, g4, mQ, mR, mS, bh, mT int32
	var mU, mV, mW, ag, mX, bi, g5, g6, mY, mZ, m0, g7, g8, y, g9, cD int32
	var ha, m1, m2, m3, cE, hb, m4, m5, m6, bj, m7, m8, m9, na, ah, nb int32
	var bk, hc, hd, nc, nd, ne, he, hf, z, hg, cF, hh, nf, ng, nh, cG int32
	var hi, ni, nj, nk, bl, nl, nm, nn, no, ai, np, bm, hj, hk, nq, nr int32
	var ns, hl, hm, A, hn, cH, ho, nt, nu, nv, cI, hp, nw, nx, ny, bn int32
	var nz, nA, nB, nC, aj, nD, bo, hq, hr, nE, nF, nG, hs, ht, B, hu int32
	var cJ, hv, nH, nI, nJ, cK, hw, nK, nL, nM, bp, nN, nO, nP, nQ, ak int32
	var nR, bq, hx, hy, nS, nT, nU, hz, hA, C, hB, cL, hC, nV, nW, nX int32
	var cM, hD, nY, nZ, n0, br, n1, n2, n3, n4, al, n5, bs, hE, hF, n6 int32
	var n7, n8, hG, hH, D, hI, cN, hJ, n9, oa, ob, cO, hK, oc, od, oe int32
	var bt, of, og, oh, oi, am, oj, bu, hL, hM, ok, ol, om, hN, hO, E int32
	var hP, cP, hQ, on, oo, op, cQ, hR, oq, or, os, bv, ot, ou, ov, ow int32
	var an, ox, bw, hS, hT, oy, oz, oA, hU, hV, F, hW, cR, hX, oB, oC int32
	var oD, cS, hY, oE, oF, oG, bx, oH, oI, oJ, oK, ao, oL, by, hZ, h0 int32
	var oM, oN, oO, h1, h2, G, h3, cT, h4, oP, oQ, oR, cU, h5, oS, oT int32
	var oU, bz, oV, oW, oX, oY, ap, oZ, bA, h6, h7, o0, o1, o2, h8, h9 int32
	var H, ia, cV, ib, o3, o4, o5, cW, ic, o6, o7, o8, bB, o9, pa, pb int32
	var pc, aq, pd, bC, id, ie, pe, pf, pg, ig, ih, a3, ii, ij, ph, pi int32
	var pj, ik, il, O, P, Q, R, cX, aE, aF, J, K, L, im, S, ar int32
	var as, at, au, in, io, i, j, k, l, ip, iq, bD, bE, bF, f, g int32
	var h, ir, is, aG, aH, bW, it, iu, iv, pk, pl, pm, cY, cZ, iw, ix int32
	var c, d, e, pn, iy, po, pp, c0, iz, bX, pq, iA, iB, pr, ps, pt int32
	var pu, T, pv, pw, iC, c1, c2 int32
	var px, py, pz, pA, pB, pC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iM, le, l3, mh, mv, mJ, mX, nb, np, nD, nR, n5, oj, ox, oL, oZ
	_ = pd
	iD = m.G0
	b = iD - 272
	m.G0 = b
	iE = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[92])))
	if c3 == 0 {
		goto aR
	}
	if c3 != l0 {
		goto aS
	}
	c1 = 0
	c2 = b
D:
	m.G0 = c2 + 272
	return c1
aR:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c4 + 1
aT:
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[92]))) = l0
	bG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[93]))) = bG
	bY = 0
	if bG != 0 {
		goto aU
	}
	c = b
	d = bY
	e = 1
a:
	pn = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[92])))
	if iy == 0 {
		goto aV
	}
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[93])))
	if d^1|base.B2i32(pp == 0) != 0 {
		bX = iy
		goto aW
	}
	c0 = m.G1
	Fn3615(m, c0+68653, e, c0+3112)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[92])))
	if iz == 0 {
		T = c
		goto g
	}
	bX = iz
aW:
	pq = m.G1
	*(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[92]))) = 0
	iA = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iA {
		T = c
		goto g
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iB
	if iB != 0 {
		T = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	T = c
g:
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[92])))
	if pw != 0 {
		goto aX
	}
	iC = -1
aY:
	c1 = iC
	c2 = T
	goto D
aS:
	iF = m.G1
	iG = m.G6
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	m.Env.PyErr_SetString(m, iH, iF+97448)
	a = m.M
	c1 = -1
	c2 = b
	goto D
aU:
	c6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < c6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = c6 + 1
aZ:
	c7 = m.G1
	c8 = m.Env.PyImport_AddModuleRef(m, c7+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[94]))) = c8
	if c8 == 0 {
		c = b
		d = bY
		e = 1
		goto a
	}
	c9 = m.G1
	da = m.Env.PyImport_AddModuleRef(m, c9+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[95]))) = da
	if da == 0 {
		c = b
		d = bY
		e = 1
		goto a
	}
	db = 0
	bZ = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[92])))
	iJ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[94])))
	iK = m.Env.PyObject_SetAttrString(m, iI, bZ+79331, iJ)
	a = m.M
	if !(db <= iK) {
		c = b
		d = db
		e = 1
		goto a
	}
	iL = m.G7
	b0 = *(*int32)(unsafe.Add(a, uint32(iL)))
	if b0&-65536 == 51314688 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(b0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(b0)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1 + 68658
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1 + 50919
	dc = b + 64
	iM = m.Env.PyOS_snprintf(m, dc, int32(200), b1+70480, b+32)
	a = m.M
	dd = 1
	b2 = 0
	iN = m.Env.PyErr_WarnEx(m, b2, dc, dd)
	a = m.M
	if iN < b2 {
		c = b
		d = b2
		e = dd
		goto a
	}
a0:
	de = 0
	iO = m.G1
	df = m.Env.PyTuple_New(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[96]))) = df
	if df == 0 {
		c = b
		d = de
		e = 1
		goto a
	}
	dg = 0
	dh = m.G1
	di = m.Env.PyBytes_FromStringAndSize(m, dh+99017, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[97]))) = di
	if di == 0 {
		c = b
		d = dg
		e = 1
		goto a
	}
	dj = 0
	dk = m.G1
	dl = m.Env.PyUnicode_FromStringAndSize(m, dk+99017, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[98]))) = dl
	if dl == 0 {
		c = b
		d = dj
		e = 1
		goto a
	}
	b3 = 0
	p = m.Env.PyBytes_FromStringAndSize(m, b3, int32(2658))
	a = m.M
	if p == b3 {
		c = b
		d = b3
		e = 1
		goto a
	}
	a4 = p + 16
	dm = 0
	dn = dm
	b4 = dm
a1:
	iP = m.G1
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP+276544+b4))))
	aI = dn
	bH = iQ | 65280
	av = b4 + 1
a2:
	if bH&1 == 0 {
		goto a3
	}
	iR = m.G1
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR+276544+av))))
	*(*uint8)(unsafe.Add(a, uint32(a4+aI))) = uint8(iS)
	do = 1
	bJ = aI + do
	bK = av + do
a4:
	if 2658 <= uint32(bJ) {
		goto a5
	}
	if bH&512 == 0 {
		dn = bJ
		b4 = bK
		goto a1
	}
	aI = bJ
	bH = int32(uint32(bH) >> 1)
	av = bK
	goto a2
a5:
	if bK != 1527 {
		goto a6
	}
	b9 = 0
	ca = b9
	bL = b9
	cb = b9
a7:
	iW = m.G1
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(iW+276032+bL))))
	ds = iX & 63
	dt = 0
	bM = m.Env.PyUnicode_DecodeUTF8(m, a4+ca, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	if bM == dt {
		bN = bM
		goto E
	}
	if uint32(cb) < 9 {
		bN = bM
		goto E
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bN = iY
E:
	if bN != 0 {
		goto a8
	}
	du = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < du {
		goto F
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dv
	if dv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	c = b
	d = 0
	e = 1
	goto a
a3:
	dp = av + 2
	iT = m.G1
	dq = iT + 276544 + av
	dr = int32(*(*int8)(unsafe.Add(a, uint32(dq))))
	b5 = dr & 255
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(dq+1))))
	if dr <= -1 {
		goto a9
	}
	b6 = dp
	bI = a5
	b7 = b5
G:
	b8 = bI + 3
	if b8 == 0 {
		goto ba
	}
	base.MemoryCopy(m, a4+aI, a4+(aI-(b7+bI))+-3, b8)
ba:
	bJ = b8 + aI
	bK = b6
	goto a4
a9:
	if !(base.I32_extend8_s(a5) < 0) {
		b6 = dp
		bI = a5 & 31
		b7 = a5<<2&384 + b5
		goto G
	}
	iU = m.G1
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(iU+276544+av+2))))
	b6 = av + 3
	bI = iV
	b7 = a5<<7&16256 + b5
	goto G
a6:
	pk = m.G1
	pl = m.G6
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	m.Env.PyErr_SetString(m, pm, pk+69012)
	a = m.M
	cY = 0
	cZ = 1
	iw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iw {
		c = b
		d = cY
		e = cZ
		goto a
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ix
	if ix != 0 {
		c = b
		d = cY
		e = cZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = b
	d = cY
	e = cZ
	goto a
bb:
	cc = dw
	bO = -80
bc:
	dy = m.G1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+276464+bO+80))))
	dA = m.Env.PyBytes_FromStringAndSize(m, a4+cc, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy+907284+bO+720))) = dA
	if dA != 0 {
		goto bd
	}
	cd = 0
	ce = 1
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		c = b
		d = cd
		e = ce
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		c = b
		d = cd
		e = ce
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = b
	d = cd
	e = ce
	goto a
a8:
	iZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(iZ+907284+bL+212))) = bN
	dw = ca + ds
	dx = cb + 1
	if dx != 107 {
		ca = dw
		bL = bL + 4
		cb = dx
		goto a7
	}
	goto bb
be:
	dE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dE {
		goto H
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dF
	if dF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	cf = 212
bf:
	dG = 0
	dH = 1
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0+907284+cf)))
	i2 = m.Env.PyObject_Hash(m, i1)
	a = m.M
	if i2 == -1 {
		c = b
		d = dG
		e = dH
		goto a
	}
	dI = cf + 4
	if dI != 720 {
		cf = dI
		goto bf
	}
	i3 = m.G1
	dJ = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[99]))) = dJ
	if dJ == 0 {
		c = b
		d = dG
		e = dH
		goto a
	}
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 != 0 {
		goto d
	}
	i5 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i5
	dK = 1
	a6 = m.Env.PyTuple_Pack(m, dK, b+16)
	a = m.M
	if a6 == 0 {
		goto bg
	}
	dL = m.G1
	dM = Fn3599(m, 0, dL+740416, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[100]))) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dN {
		dP = dM
		goto bh
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dO
	if dO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bi:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[100])))
	dP = i7
bh:
	if dP != 0 {
		goto I
	}
bg:
	i8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i8 == 0 {
		goto I
	}
	c = b
	d = 1
	e = dK
	goto a
bd:
	dD = bO + 4
	if dD != 0 {
		cc = cc + dz
		bO = dD
		goto bc
	}
	goto be
d:
	iv = 1
	c = b
	d = iv
	e = iv
	goto a
I:
	i9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i9 != 0 {
		goto d
	}
	cg = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[100])))
	dQ = Fn3599(m, ja, cg+740504, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[101]))) = dQ
	if dQ != 0 {
		goto bj
	}
	jb = m.Env.PyErr_Occurred(m)
	a = m.M
	if jb != 0 {
		goto d
	}
bj:
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[102])))
	if jd == 0 {
		goto bk
	}
	ch = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[92])))
	jf = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[103])))
	jg = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[104])))
	jh = m.Env.PyObject_SetAttr(m, je, jf, jg)
	a = m.M
	if jh < 0 {
		goto d
	}
bk:
	ci = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ci == 0 {
		goto d
	}
	ji = m.G1
	jj = m.Env.PyDict_GetItemString(m, ci, ji+68658)
	a = m.M
	if jj != 0 {
		goto bl
	}
	dR = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[92])))
	jl = m.Env.PyDict_SetItemString(m, ci, dR+68658, jk)
	a = m.M
	if jl < 0 {
		goto d
	}
bl:
	jm = Fn3600(m)
	a = m.M
	if jm < 0 {
		goto d
	}
	jn = Fn3601(m)
	a = m.M
	if jn < 0 {
		goto d
	}
	jo = Fn3602(m)
	a = m.M
	if jo < 0 {
		goto d
	}
	jp = Fn3603(m)
	a = m.M
	if jp < 0 {
		goto d
	}
	jq = Fn3604(m)
	a = m.M
	if jq < 0 {
		goto d
	}
	jr = Fn3605(m)
	a = m.M
	if jr < 0 {
		goto d
	}
	js = Fn3606(m)
	a = m.M
	if js < 0 {
		goto d
	}
	jt = Fn3607(m)
	a = m.M
	if jt < 0 {
		goto d
	}
	ju = Fn3608(m)
	a = m.M
	if ju < 0 {
		goto d
	}
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[105])))
	cj = 0
	aJ = Fn3609(m, jw, cj, cj)
	a = m.M
	if aJ == cj {
		goto d
	}
	dS = 0
	dT = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[93])))
	jy = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[105])))
	jz = m.Env.PyDict_SetItem(m, jx, jy, aJ)
	a = m.M
	if dS <= jz {
		goto bm
	}
	J = aJ
	K = 1
	L = dS
e:
	im = 0
	S = J
	ar = K
	as = L
	at = im
	au = im
i:
	in = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < in {
		goto J
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = io
	if io != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
J:
	if at == 0 {
		bD = ar
		bE = as
		bF = au
		goto j
	}
	i = ar
	j = as
	k = at
	l = au
c:
	ip = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ip {
		bD = i
		bE = j
		bF = l
		goto j
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iq
	if iq != 0 {
		bD = i
		bE = j
		bF = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bD = i
	bE = j
	bF = l
j:
	if bF == 0 {
		aG = bD
		aH = bE
		goto k
	}
	f = bD
	g = bE
	h = bF
b:
	ir = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ir {
		aG = f
		aH = g
		goto k
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = is
	if is != 0 {
		aG = f
		aH = g
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aG = f
	aH = g
k:
	bW = 1
	if aH == 0 {
		c = b
		d = bW
		e = aG
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < it {
		c = b
		d = bW
		e = aG
		goto a
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iu
	if iu != 0 {
		c = b
		d = bW
		e = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	c = b
	d = bW
	e = aG
	goto a
bm:
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dU {
		goto K
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV
	if dV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	dW = 1
	ck = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[106])))
	aK = Fn3609(m, jB, ck, ck)
	a = m.M
	if aK == 0 {
		c = b
		d = dW
		e = 2
		goto a
	}
	dX = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[93])))
	jD = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[106])))
	jE = m.Env.PyDict_SetItem(m, jC, jD, aK)
	a = m.M
	if !(0 <= jE) {
		J = aK
		K = 2
		L = ck
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dY {
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dZ
	if dZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
L:
	bP = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[107])))
	aL = Fn3609(m, jG, bP, bP)
	a = m.M
	if aL == 0 {
		c = b
		d = dW
		e = 3
		goto a
	}
	d0 = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[93])))
	jI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[107])))
	jJ = m.Env.PyDict_SetItem(m, jH, jI, aL)
	a = m.M
	if !(0 <= jJ) {
		J = aL
		K = 3
		L = bP
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d1 {
		goto M
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d2
	if d2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
M:
	d3 = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jK
	cl = 1
	jL = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[109])))
	aw = Fn3609(m, jL, b+64, cl)
	a = m.M
	if aw == 0 {
		c = b
		d = cl
		e = 4
		goto a
	}
	d4 = 4
	jM = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[108])))
	aM = Fn3610(m, aw, d5)
	a = m.M
	if aM == 0 {
		J = aw
		K = d4
		L = bP
		goto e
	}
	d6 = 0
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[93])))
	jP = m.Env.PyDict_SetItem(m, jO, d5, aM)
	a = m.M
	if jP < d6 {
		O = aw
		P = d4
		Q = d6
		R = aM
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d7 {
		goto N
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8
	if d8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	d9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d9 {
		goto O
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ea
	if ea != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
O:
	cm = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[112])))
	I = Fn3609(m, jS, b+64, 2)
	a = m.M
	if I != 0 {
		goto bn
	}
	c = b
	d = cl
	e = 5
	goto a
h:
	J = aE
	K = aF
	L = 0
	goto e
l:
	J = cX
	K = 31
	L = 0
	goto e
f:
	S = O
	ar = P
	as = Q
	at = R
	au = 0
	goto i
bn:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[111])))
	bQ = 5
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[110])))
	aN = Fn3610(m, I, ed)
	a = m.M
	if aN == 0 {
		aE = I
		aF = bQ
		goto h
	}
	ee = 0
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[93])))
	jV = m.Env.PyDict_SetItem(m, jU, ed, aN)
	a = m.M
	if jV < ee {
		O = I
		P = bQ
		Q = ee
		R = aN
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ef {
		goto P
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eg
	if eg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
P:
	aO = Fn3610(m, I, ec)
	a = m.M
	if aO == 0 {
		aE = I
		aF = bQ
		goto h
	}
	eh = 0
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[93])))
	jY = m.Env.PyDict_SetItem(m, jX, ec, aO)
	a = m.M
	if jY < eh {
		O = I
		P = bQ
		Q = eh
		R = aO
		goto f
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ei {
		goto Q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ej
	if ej != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Q:
	ek = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ek {
		goto R
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = el
	if el != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	em = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jZ
	cn = 1
	j0 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[114])))
	ax = Fn3609(m, j0, b+64, cn)
	a = m.M
	if ax == 0 {
		c = b
		d = cn
		e = 6
		goto a
	}
	en = 6
	j1 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[113])))
	aP = Fn3610(m, ax, eo)
	a = m.M
	if aP == 0 {
		aE = ax
		aF = en
		goto h
	}
	ep = 0
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[93])))
	j4 = m.Env.PyDict_SetItem(m, j3, eo, aP)
	a = m.M
	if j4 < ep {
		O = ax
		P = en
		Q = ep
		R = aP
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eq {
		goto S
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = er
	if er != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
S:
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		goto T
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = et
	if et != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	a7 = m.G1
	px = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = px
	j5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j5
	py = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = pz
	eu = 7
	j6 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[106])))
	aQ = Fn3609(m, j6, b+64, eu)
	a = m.M
	if aQ == 0 {
		c = b
		d = cn
		e = eu
		goto a
	}
	bR = m.G1
	pA = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pA
	j7 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j7
	pB = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = pC
	co = 0
bo:
	ev = *(*int32)(unsafe.Add(a, uint32(b+64+co)))
	aR = Fn3610(m, aQ, ev)
	a = m.M
	if aR == 0 {
		goto U
	}
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[93])))
	ka = m.Env.PyDict_SetItem(m, j9, ev, aR)
	a = m.M
	if ka < 0 {
		goto U
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ew {
		goto V
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ex
	if ex != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
V:
	ey = co + 4
	if ey != 28 {
		co = ey
		goto bo
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ez {
		goto W
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eA
	if eA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
W:
	eB = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kb
	eC = 1
	kc = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[120])))
	ay = Fn3609(m, kc, b+64, eC)
	a = m.M
	if ay != 0 {
		goto bp
	}
	c = b
	d = eC
	e = 17
	goto a
U:
	O = aQ
	P = 7
	Q = 0
	R = aR
	goto f
bp:
	eD = 17
	kd = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[119])))
	aS = Fn3610(m, ay, eE)
	a = m.M
	if aS == 0 {
		aE = ay
		aF = eD
		goto h
	}
	eF = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[93])))
	kg = m.Env.PyDict_SetItem(m, kf, eE, aS)
	a = m.M
	if kg < eF {
		O = ay
		P = eD
		Q = eF
		R = aS
		goto f
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eG {
		goto X
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eH
	if eH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
X:
	eI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Y:
	eK = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kh
	eL = 1
	ki = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[122])))
	az = Fn3609(m, ki, b+64, eL)
	a = m.M
	if az == 0 {
		c = b
		d = eL
		e = 18
		goto a
	}
	eM = 18
	kj = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[121])))
	aT = Fn3610(m, az, eN)
	a = m.M
	if aT == 0 {
		aE = az
		aF = eM
		goto h
	}
	eO = 0
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[93])))
	km = m.Env.PyDict_SetItem(m, kl, eN, aT)
	a = m.M
	if km < eO {
		O = az
		P = eM
		Q = eO
		R = aT
		goto f
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eP {
		goto Z
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eQ
	if eQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Z:
	eR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eR {
		goto aa
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eS
	if eS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aa:
	eT = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kn
	eU = 1
	ko = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[124])))
	aA = Fn3609(m, ko, b+64, eU)
	a = m.M
	if aA == 0 {
		c = b
		d = eU
		e = 19
		goto a
	}
	eV = 19
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[123])))
	aU = Fn3610(m, aA, kq)
	a = m.M
	if aU == 0 {
		aE = aA
		aF = eV
		goto h
	}
	eW = 0
	eX = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[93])))
	ks = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[125])))
	kt = m.Env.PyDict_SetItem(m, kr, ks, aU)
	a = m.M
	if kt < eW {
		O = aA
		P = eV
		Q = eW
		R = aU
		goto f
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eY {
		goto ab
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eZ
	if eZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ab:
	e0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e0 {
		goto ac
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e1
	if e1 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ac:
	e2 = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ku
	n = 1
	kv = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[127])))
	aB = Fn3609(m, kv, b+64, n)
	a = m.M
	if aB == 0 {
		c = b
		d = n
		e = 20
		goto a
	}
	e3 = 20
	kw = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[126])))
	aV = Fn3610(m, aB, e4)
	a = m.M
	if aV == 0 {
		aE = aB
		aF = e3
		goto h
	}
	e5 = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[93])))
	kz = m.Env.PyDict_SetItem(m, ky, e4, aV)
	a = m.M
	if kz < e5 {
		O = aB
		P = e3
		Q = e5
		R = aV
		goto f
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e6 {
		goto ad
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e7
	if e7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ad:
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e8 {
		goto ae
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e9
	if e9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ae:
	fa = 22
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[117])))
	a8 = Fn3611(m, kB)
	a = m.M
	if a8 == 0 {
		c = b
		d = n
		e = fa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kD
	aW = Fn3612(m, a8, b+68, -2147483647)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fb {
		goto af
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fc
	if fc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
af:
	if aW == 0 {
		c = b
		d = n
		e = fa
		goto a
	}
	cp = 0
	fd = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[93])))
	kF = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[128])))
	kG = m.Env.PyDict_SetItem(m, kE, kF, aW)
	a = m.M
	if !(cp <= kG) {
		J = aW
		K = 22
		L = cp
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fe {
		goto ag
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ff
	if ff != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ag:
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[106])))
	U = Fn3611(m, kI)
	a = m.M
	if U == 0 {
		c = b
		d = n
		e = 26
		goto a
	}
	kJ = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[129])))
	kK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if fh == 0 {
		goto bq
	}
	kL = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, U, fg)
	a = m.M
	r = kL
br:
	if r != 0 {
		goto bs
	}
	J = U
	K = 26
	L = cp
	goto e
bq:
	kM = m.Env.PyObject_GetAttr(m, U, fg)
	a = m.M
	r = kM
	goto br
bs:
	fi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fi {
		goto ah
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fj
	if fj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[105])))
	V = Fn3611(m, kO)
	a = m.M
	if V == 0 {
		f = 27
		g = 0
		h = r
		goto b
	}
	kP = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[130])))
	kQ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if fl == 0 {
		goto bt
	}
	kR = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, V, fk)
	a = m.M
	N = kR
bu:
	if N != 0 {
		goto bv
	}
	fm = 0
	S = V
	ar = 27
	as = fm
	at = fm
	au = r
	goto i
bt:
	kS = m.Env.PyObject_GetAttr(m, V, fk)
	a = m.M
	N = kS
	goto bu
bv:
	fn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fn {
		goto ai
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fo
	if fo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[105])))
	W = Fn3611(m, kU)
	a = m.M
	if W == 0 {
		i = 28
		j = 0
		k = N
		l = r
		goto c
	}
	kV = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[119])))
	kW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if fq == 0 {
		goto bw
	}
	kX = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, W, fp)
	a = m.M
	aC = kX
bx:
	if aC != 0 {
		goto by
	}
	S = W
	ar = 28
	as = 0
	at = N
	au = r
	goto i
bw:
	kY = m.Env.PyObject_GetAttr(m, W, fp)
	a = m.M
	aC = kY
	goto bx
by:
	fr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fr {
		goto aj
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fs
	if fs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aX = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aX == 0 {
		i = 26
		j = aC
		k = N
		l = r
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ft {
		goto ak
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fu
	if fu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	fv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fv {
		goto al
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fw
	if fw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	fx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fx {
		goto am
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fy
	if fy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
am:
	fz = 0
	fA = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[93])))
	k0 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[131])))
	k1 = m.Env.PyDict_SetItem(m, kZ, k0, aX)
	a = m.M
	if !(fz <= k1) {
		J = aX
		K = 25
		L = fz
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fB {
		goto an
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fC
	if fC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
an:
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[125])))
	X = Fn3611(m, k3)
	a = m.M
	if X == 0 {
		c = b
		d = n
		e = 31
		goto a
	}
	k4 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[132])))
	k5 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(k5)+72))
	if fE == 0 {
		goto bz
	}
	k6 = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, X, fD)
	a = m.M
	aY = k6
bA:
	if aY != 0 {
		goto bB
	}
	fF = 0
	i = 31
	j = fF
	k = X
	l = fF
	goto c
bz:
	k7 = m.Env.PyObject_GetAttr(m, X, fD)
	a = m.M
	aY = k7
	goto bA
bB:
	fG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fG {
		goto ao
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fH
	if fH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k9
	Y = Fn3612(m, aY, b+68, -2147483647)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fI {
		goto ap
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fJ
	if fJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ap:
	if Y == 0 {
		c = b
		d = n
		e = 31
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+56))
	if fL == 0 {
		goto bC
	}
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	if fM != 0 {
		goto bD
	}
bC:
	la = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = la
	lb = m.G1
	lc = m.G26
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_Format(m, ld, lb+62991, b)
	a = m.M
	cX = Y
	goto l
bD:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[134])))
	aZ = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, Y, lg)
	a = m.M
	if aZ == 0 {
		cX = Y
		goto l
	}
	fN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fN {
		goto aq
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fO
	if fO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	fP = 31
	s = Fn3613(m, aZ)
	a = m.M
	if s == 0 {
		f = fP
		g = 0
		h = aZ
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto ar
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR
	if fR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ar:
	lh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	li = m.G16
	if lh != li {
		goto bE
	}
	fS = *(*int32)(unsafe.Add(a, uint32(s)))
	if fS <= 1073741823 {
		goto bF
	}
	Z = s
m:
	cr = 0
	fW = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[93])))
	ll = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[135])))
	lm = m.Env.PyDict_SetItem(m, lk, ll, Z)
	a = m.M
	if lm < cr {
		f = fP
		g = cr
		h = Z
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fX {
		goto as
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fY
	if fY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
as:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o != 0 {
		goto bG
	}
	c = b
	d = n
	e = 35
	goto a
at:
	if 1073741823 < cq {
		Z = bS
		goto m
	}
	fV = cq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fV
	if fV != 0 {
		Z = bS
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Z = bS
	goto m
bE:
	fU = m.Env.PySequence_Tuple(m, s)
	a = m.M
	if fU == 0 {
		cX = s
		goto l
	}
	lj = *(*int32)(unsafe.Add(a, uint32(s)))
	cq = lj
	bS = fU
	goto at
bF:
	fT = fS + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fT
	cq = fT
	bS = s
	goto at
bG:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[111])))
	a0 = Fn3611(m, lo)
	a = m.M
	if a0 == 0 {
		f = 35
		g = cr
		h = o
		goto b
	}
	fZ = 0
	lp = m.G22
	lq = m.Env.PyDict_SetItem(m, o, a0, lp)
	a = m.M
	if !(fZ <= lq) {
		S = a0
		ar = 35
		as = fZ
		at = 0
		au = o
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f0 {
		goto au
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = f1
	if f1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
au:
	f2 = 0
	bT = 35
	f3 = m.G22
	lr = m.Env.PyDict_SetItem(m, o, f3, f3)
	a = m.M
	if lr < f2 {
		f = bT
		g = f2
		h = o
		goto b
	}
	f4 = 0
	f5 = m.G16
	ls = m.Env.PyDict_SetItem(m, o, f5, f5)
	a = m.M
	if ls < f4 {
		f = bT
		g = f4
		h = o
		goto b
	}
	f6 = 0
	f7 = m.G24
	lt = m.Env.PyDict_SetItem(m, o, f7, f7)
	a = m.M
	if lt < f6 {
		f = bT
		g = f6
		h = o
		goto b
	}
	cs = 0
	f8 = m.G19
	lu = m.Env.PyDict_SetItem(m, o, f8, f8)
	a = m.M
	if lu < cs {
		f = bT
		g = cs
		h = o
		goto b
	}
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[108])))
	aD = Fn3611(m, lw)
	a = m.M
	if aD == 0 {
		f = 40
		g = cs
		h = o
		goto b
	}
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[108])))
	a1 = Fn3611(m, ly)
	a = m.M
	if a1 == 0 {
		f9 = 0
		S = aD
		ar = 40
		as = f9
		at = f9
		au = o
		goto i
	}
	ga = 0
	lz = m.Env.PyDict_SetItem(m, o, aD, a1)
	a = m.M
	if !(ga <= lz) {
		S = aD
		ar = 35
		as = a1
		at = ga
		au = o
		goto i
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gb {
		goto av
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gc
	if gc != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	gd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gd {
		goto aw
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ge
	if ge != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aw:
	gf = 0
	gg = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[93])))
	lB = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[136])))
	lC = m.Env.PyDict_SetItem(m, lA, lB, o)
	a = m.M
	if !(gf <= lC) {
		f = 34
		g = gf
		h = o
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gh {
		goto ax
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gi
	if gi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[136])))
	aa = Fn3611(m, lE)
	a = m.M
	if aa == 0 {
		c = b
		d = n
		e = 43
		goto a
	}
	lF = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[137])))
	lG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if gk == 0 {
		goto bH
	}
	lH = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, aa, gj)
	a = m.M
	a2 = lH
bI:
	if a2 != 0 {
		goto bJ
	}
	J = aa
	K = 43
	L = 0
	goto e
bH:
	lI = m.Env.PyObject_GetAttr(m, aa, gj)
	a = m.M
	a2 = lI
	goto bI
bJ:
	gl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gl {
		goto ay
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gm
	if gm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	t = Fn3612(m, a2, b+68, -2147483648)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gn {
		goto az
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gp
	if gp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
az:
	if t == 0 {
		c = b
		d = n
		e = 43
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lK = m.G16
	if lJ != lK {
		goto bK
	}
	gq = *(*int32)(unsafe.Add(a, uint32(t)))
	if gq <= 1073741823 {
		goto bL
	}
	ab = t
n:
	gu = 0
	gv = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[93])))
	lN = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[138])))
	lO = m.Env.PyDict_SetItem(m, lM, lN, ab)
	a = m.M
	if gu <= lO {
		goto bM
	}
	i = 43
	j = 0
	k = ab
	l = gu
	goto c
aA:
	if 1073741823 < ct {
		ab = bU
		goto n
	}
	gt = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gt
	if gt != 0 {
		ab = bU
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ab = bU
	goto n
bK:
	gs = m.Env.PySequence_Tuple(m, t)
	a = m.M
	if gs != 0 {
		goto bN
	}
	f = 43
	g = 0
	h = t
	goto b
bL:
	gr = gq + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = gr
	ct = gr
	bU = t
	goto aA
bN:
	lL = *(*int32)(unsafe.Add(a, uint32(t)))
	ct = lL
	bU = gs
	goto aA
bM:
	gw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gw {
		goto aB
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gx
	if gx != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aB:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		c = b
		d = n
		e = 47
		goto a
	}
	gy = 0
	bV = 47
	gz = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[139])))
	lQ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[140])))
	lR = m.Env.PyDict_SetItem(m, q, lP, lQ)
	a = m.M
	if !(gy <= lR) {
		i = bV
		j = 0
		k = q
		l = gy
		goto c
	}
	gA = 0
	gB = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[141])))
	lT = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[142])))
	lU = m.Env.PyDict_SetItem(m, q, lS, lT)
	a = m.M
	if !(gA <= lU) {
		i = bV
		j = 0
		k = q
		l = gA
		goto c
	}
	cu = 0
	gC = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[143])))
	lW = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[144])))
	lX = m.Env.PyDict_SetItem(m, q, lV, lW)
	a = m.M
	if !(cu <= lX) {
		i = bV
		j = cu
		k = q
		l = 0
		goto c
	}
	a9 = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[145])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[146])))
	l1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[93])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[147])))
	ac = Fn3614(m, a9+740176, lY, lZ, l1, l2)
	a = m.M
	if ac == 0 {
		i = bV
		j = cu
		k = q
		l = 0
		goto c
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = q
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ba + 1
	if ba == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	gD = 0
	gE = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[93])))
	l5 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[145])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, ac)
	a = m.M
	if !(gD <= l6) {
		f = 47
		g = gD
		h = ac
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gF {
		goto aC
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gG
	if gG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		c = b
		d = n
		e = 58
		goto a
	}
	gH = 0
	cv = 58
	gI = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[148])))
	l8 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[149])))
	l9 = m.Env.PyDict_SetItem(m, u, l7, l8)
	a = m.M
	if l9 < gH {
		f = cv
		g = gH
		h = u
		goto b
	}
	cw = 0
	gJ = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[143])))
	mb = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[150])))
	mc = m.Env.PyDict_SetItem(m, u, ma, mb)
	a = m.M
	if mc < cw {
		f = cv
		g = cw
		h = u
		goto b
	}
	bb = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[151])))
	me = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[146])))
	mf = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[93])))
	mg = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[152])))
	ad = Fn3614(m, bb+740192, md, me, mf, mg)
	a = m.M
	if ad == 0 {
		f = cv
		g = cw
		h = u
		goto b
	}
	mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = u
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bc + 1
	if bc == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	gK = 0
	gL = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[93])))
	mj = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[151])))
	mk = m.Env.PyDict_SetItem(m, mi, mj, ad)
	a = m.M
	if !(gK <= mk) {
		i = 58
		j = 0
		k = ad
		l = gK
		goto c
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gM {
		goto aD
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gN
	if gN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aD:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		c = b
		d = n
		e = 64
		goto a
	}
	gO = 0
	cx = 64
	gP = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[148])))
	mm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[149])))
	mn = m.Env.PyDict_SetItem(m, v, ml, mm)
	a = m.M
	if !(gO <= mn) {
		i = cx
		j = 0
		k = v
		l = gO
		goto c
	}
	cy = 0
	gQ = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[143])))
	mp = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[150])))
	mq = m.Env.PyDict_SetItem(m, v, mo, mp)
	a = m.M
	if !(cy <= mq) {
		i = cx
		j = cy
		k = v
		l = 0
		goto c
	}
	bd = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[153])))
	ms = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[146])))
	mt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[93])))
	mu = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[154])))
	ae = Fn3614(m, bd+740208, mr, ms, mt, mu)
	a = m.M
	if ae == 0 {
		i = cx
		j = cy
		k = v
		l = 0
		goto c
	}
	mv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = v
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = be + 1
	if be == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	gR = 0
	gS = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[93])))
	mx = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[153])))
	my = m.Env.PyDict_SetItem(m, mw, mx, ae)
	a = m.M
	if !(gR <= my) {
		f = 64
		g = gR
		h = ae
		goto b
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gT {
		goto aE
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gU
	if gU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aE:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		c = b
		d = n
		e = 80
		goto a
	}
	gV = 0
	cz = 80
	gW = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[155])))
	mA = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[140])))
	mB = m.Env.PyDict_SetItem(m, w, mz, mA)
	a = m.M
	if mB < gV {
		f = cz
		g = gV
		h = w
		goto b
	}
	cA = 0
	gX = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[143])))
	mD = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[150])))
	mE = m.Env.PyDict_SetItem(m, w, mC, mD)
	a = m.M
	if mE < cA {
		f = cz
		g = cA
		h = w
		goto b
	}
	bf = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[156])))
	mG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[146])))
	mH = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[93])))
	mI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[157])))
	af = Fn3614(m, bf+740224, mF, mG, mH, mI)
	a = m.M
	if af == 0 {
		f = cz
		g = cA
		h = w
		goto b
	}
	mJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = w
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bg + 1
	if bg == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	gY = 0
	gZ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[93])))
	mL = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[156])))
	mM = m.Env.PyDict_SetItem(m, mK, mL, af)
	a = m.M
	if !(gY <= mM) {
		i = 80
		j = 0
		k = af
		l = gY
		goto c
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g0 {
		goto aF
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g1
	if g1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aF:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = b
		d = n
		e = 84
		goto a
	}
	g2 = 0
	cB = 84
	g3 = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[148])))
	mO = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[149])))
	mP = m.Env.PyDict_SetItem(m, x, mN, mO)
	a = m.M
	if !(g2 <= mP) {
		i = cB
		j = 0
		k = x
		l = g2
		goto c
	}
	cC = 0
	g4 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[143])))
	mR = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[150])))
	mS = m.Env.PyDict_SetItem(m, x, mQ, mR)
	a = m.M
	if !(cC <= mS) {
		i = cB
		j = cC
		k = x
		l = 0
		goto c
	}
	bh = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[158])))
	mU = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[146])))
	mV = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[93])))
	mW = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[159])))
	ag = Fn3614(m, bh+740240, mT, mU, mV, mW)
	a = m.M
	if ag == 0 {
		i = cB
		j = cC
		k = x
		l = 0
		goto c
	}
	mX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = x
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bi + 1
	if bi == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	g5 = 0
	g6 = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[93])))
	mZ = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[158])))
	m0 = m.Env.PyDict_SetItem(m, mY, mZ, ag)
	a = m.M
	if !(g5 <= m0) {
		f = 84
		g = g5
		h = ag
		goto b
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g7 {
		goto aG
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g8
	if g8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aG:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = b
		d = n
		e = 92
		goto a
	}
	g9 = 0
	cD = 92
	ha = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[148])))
	m2 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[149])))
	m3 = m.Env.PyDict_SetItem(m, y, m1, m2)
	a = m.M
	if m3 < g9 {
		f = cD
		g = g9
		h = y
		goto b
	}
	cE = 0
	hb = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[143])))
	m5 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[150])))
	m6 = m.Env.PyDict_SetItem(m, y, m4, m5)
	a = m.M
	if m6 < cE {
		f = cD
		g = cE
		h = y
		goto b
	}
	bj = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[160])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[146])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[93])))
	na = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[161])))
	ah = Fn3614(m, bj+740256, m7, m8, m9, na)
	a = m.M
	if ah == 0 {
		f = cD
		g = cE
		h = y
		goto b
	}
	nb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = y
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bk + 1
	if bk == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	hc = 0
	hd = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[93])))
	nd = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[160])))
	ne = m.Env.PyDict_SetItem(m, nc, nd, ah)
	a = m.M
	if !(hc <= ne) {
		i = 92
		j = 0
		k = ah
		l = hc
		goto c
	}
	he = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < he {
		goto aH
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hf
	if hf != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aH:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		c = b
		d = n
		e = 108
		goto a
	}
	hg = 0
	cF = 108
	hh = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[148])))
	ng = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[140])))
	nh = m.Env.PyDict_SetItem(m, z, nf, ng)
	a = m.M
	if !(hg <= nh) {
		i = cF
		j = 0
		k = z
		l = hg
		goto c
	}
	cG = 0
	hi = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[143])))
	nj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[150])))
	nk = m.Env.PyDict_SetItem(m, z, ni, nj)
	a = m.M
	if !(cG <= nk) {
		i = cF
		j = cG
		k = z
		l = 0
		goto c
	}
	bl = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[162])))
	nm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[146])))
	nn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[93])))
	no = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[163])))
	ai = Fn3614(m, bl+740272, nl, nm, nn, no)
	a = m.M
	if ai == 0 {
		i = cF
		j = cG
		k = z
		l = 0
		goto c
	}
	np = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = z
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bm + 1
	if bm == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	hj = 0
	hk = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[93])))
	nr = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[162])))
	ns = m.Env.PyDict_SetItem(m, nq, nr, ai)
	a = m.M
	if !(hj <= ns) {
		f = 108
		g = hj
		h = ai
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hl {
		goto aI
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hm
	if hm != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		c = b
		d = n
		e = 113
		goto a
	}
	hn = 0
	cH = 113
	ho = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[148])))
	nu = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[149])))
	nv = m.Env.PyDict_SetItem(m, A, nt, nu)
	a = m.M
	if nv < hn {
		f = cH
		g = hn
		h = A
		goto b
	}
	cI = 0
	hp = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[143])))
	nx = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[150])))
	ny = m.Env.PyDict_SetItem(m, A, nw, nx)
	a = m.M
	if ny < cI {
		f = cH
		g = cI
		h = A
		goto b
	}
	bn = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[164])))
	nA = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[146])))
	nB = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[93])))
	nC = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[165])))
	aj = Fn3614(m, bn+740288, nz, nA, nB, nC)
	a = m.M
	if aj == 0 {
		f = cH
		g = cI
		h = A
		goto b
	}
	nD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = A
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	if bo == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	hq = 0
	hr = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[93])))
	nF = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[164])))
	nG = m.Env.PyDict_SetItem(m, nE, nF, aj)
	a = m.M
	if !(hq <= nG) {
		i = 113
		j = 0
		k = aj
		l = hq
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hs {
		goto aJ
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ht
	if ht != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aJ:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		c = b
		d = n
		e = 134
		goto a
	}
	hu = 0
	cJ = 134
	hv = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[148])))
	nI = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[140])))
	nJ = m.Env.PyDict_SetItem(m, B, nH, nI)
	a = m.M
	if !(hu <= nJ) {
		i = cJ
		j = 0
		k = B
		l = hu
		goto c
	}
	cK = 0
	hw = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[143])))
	nL = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[150])))
	nM = m.Env.PyDict_SetItem(m, B, nK, nL)
	a = m.M
	if !(cK <= nM) {
		i = cJ
		j = cK
		k = B
		l = 0
		goto c
	}
	bp = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[166])))
	nO = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[146])))
	nP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[93])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[167])))
	ak = Fn3614(m, bp+740304, nN, nO, nP, nQ)
	a = m.M
	if ak == 0 {
		i = cJ
		j = cK
		k = B
		l = 0
		goto c
	}
	nR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = B
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bq + 1
	if bq == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	hx = 0
	hy = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[93])))
	nT = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[166])))
	nU = m.Env.PyDict_SetItem(m, nS, nT, ak)
	a = m.M
	if !(hx <= nU) {
		f = 134
		g = hx
		h = ak
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hz {
		goto aK
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hA
	if hA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aK:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		c = b
		d = n
		e = 145
		goto a
	}
	hB = 0
	cL = 145
	hC = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[148])))
	nW = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[140])))
	nX = m.Env.PyDict_SetItem(m, C, nV, nW)
	a = m.M
	if nX < hB {
		f = cL
		g = hB
		h = C
		goto b
	}
	cM = 0
	hD = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[143])))
	nZ = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[150])))
	n0 = m.Env.PyDict_SetItem(m, C, nY, nZ)
	a = m.M
	if n0 < cM {
		f = cL
		g = cM
		h = C
		goto b
	}
	br = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[168])))
	n2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[146])))
	n3 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[93])))
	n4 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[169])))
	al = Fn3614(m, br+740320, n1, n2, n3, n4)
	a = m.M
	if al == 0 {
		f = cL
		g = cM
		h = C
		goto b
	}
	n5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = C
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs + 1
	if bs == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	hE = 0
	hF = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[93])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[168])))
	n8 = m.Env.PyDict_SetItem(m, n6, n7, al)
	a = m.M
	if !(hE <= n8) {
		i = 145
		j = 0
		k = al
		l = hE
		goto c
	}
	hG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hG {
		goto aL
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hH
	if hH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aL:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		c = b
		d = n
		e = 156
		goto a
	}
	hI = 0
	cN = 156
	hJ = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[148])))
	oa = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[140])))
	ob = m.Env.PyDict_SetItem(m, D, n9, oa)
	a = m.M
	if !(hI <= ob) {
		i = cN
		j = 0
		k = D
		l = hI
		goto c
	}
	cO = 0
	hK = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[143])))
	od = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[150])))
	oe = m.Env.PyDict_SetItem(m, D, oc, od)
	a = m.M
	if !(cO <= oe) {
		i = cN
		j = cO
		k = D
		l = 0
		goto c
	}
	bt = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[170])))
	og = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[146])))
	oh = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[93])))
	oi = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[171])))
	am = Fn3614(m, bt+740336, of, og, oh, oi)
	a = m.M
	if am == 0 {
		i = cN
		j = cO
		k = D
		l = 0
		goto c
	}
	oj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = D
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bu + 1
	if bu == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bu
	if bu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	hL = 0
	hM = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[93])))
	ol = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[170])))
	om = m.Env.PyDict_SetItem(m, ok, ol, am)
	a = m.M
	if !(hL <= om) {
		f = 156
		g = hL
		h = am
		goto b
	}
	hN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hN {
		goto aM
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hO
	if hO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aM:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		c = b
		d = n
		e = 171
		goto a
	}
	hP = 0
	cP = 171
	hQ = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[148])))
	oo = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[140])))
	op = m.Env.PyDict_SetItem(m, E, on, oo)
	a = m.M
	if op < hP {
		f = cP
		g = hP
		h = E
		goto b
	}
	cQ = 0
	hR = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[143])))
	or = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[150])))
	os = m.Env.PyDict_SetItem(m, E, oq, or)
	a = m.M
	if os < cQ {
		f = cP
		g = cQ
		h = E
		goto b
	}
	bv = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[172])))
	ou = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[146])))
	ov = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[93])))
	ow = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[173])))
	an = Fn3614(m, bv+740352, ot, ou, ov, ow)
	a = m.M
	if an == 0 {
		f = cP
		g = cQ
		h = E
		goto b
	}
	ox = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = E
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bw + 1
	if bw == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	hS = 0
	hT = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[93])))
	oz = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[172])))
	oA = m.Env.PyDict_SetItem(m, oy, oz, an)
	a = m.M
	if !(hS <= oA) {
		i = 171
		j = 0
		k = an
		l = hS
		goto c
	}
	hU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hU {
		goto aN
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hV
	if hV != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aN:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		c = b
		d = n
		e = 186
		goto a
	}
	hW = 0
	cR = 186
	hX = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[174])))
	oC = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[140])))
	oD = m.Env.PyDict_SetItem(m, F, oB, oC)
	a = m.M
	if !(hW <= oD) {
		i = cR
		j = 0
		k = F
		l = hW
		goto c
	}
	cS = 0
	hY = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[143])))
	oF = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[150])))
	oG = m.Env.PyDict_SetItem(m, F, oE, oF)
	a = m.M
	if !(cS <= oG) {
		i = cR
		j = cS
		k = F
		l = 0
		goto c
	}
	bx = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[175])))
	oI = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[146])))
	oJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[93])))
	oK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[176])))
	ao = Fn3614(m, bx+740368, oH, oI, oJ, oK)
	a = m.M
	if ao == 0 {
		i = cR
		j = cS
		k = F
		l = 0
		goto c
	}
	oL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = F
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = by + 1
	if by == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	hZ = 0
	h0 = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[93])))
	oN = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[175])))
	oO = m.Env.PyDict_SetItem(m, oM, oN, ao)
	a = m.M
	if !(hZ <= oO) {
		f = 186
		g = hZ
		h = ao
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h1 {
		goto aO
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = h2
	if h2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aO:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		c = b
		d = n
		e = 198
		goto a
	}
	h3 = 0
	cT = 198
	h4 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[139])))
	oQ = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[140])))
	oR = m.Env.PyDict_SetItem(m, G, oP, oQ)
	a = m.M
	if oR < h3 {
		f = cT
		g = h3
		h = G
		goto b
	}
	cU = 0
	h5 = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[143])))
	oT = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[150])))
	oU = m.Env.PyDict_SetItem(m, G, oS, oT)
	a = m.M
	if oU < cU {
		f = cT
		g = cU
		h = G
		goto b
	}
	bz = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[177])))
	oW = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[146])))
	oX = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[93])))
	oY = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[178])))
	ap = Fn3614(m, bz+740384, oV, oW, oX, oY)
	a = m.M
	if ap == 0 {
		f = cT
		g = cU
		h = G
		goto b
	}
	oZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = G
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bA + 1
	if bA == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	h6 = 0
	h7 = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[93])))
	o1 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[177])))
	o2 = m.Env.PyDict_SetItem(m, o0, o1, ap)
	a = m.M
	if !(h6 <= o2) {
		i = 198
		j = 0
		k = ap
		l = h6
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < h8 {
		goto aP
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = h9
	if h9 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aP:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		c = b
		d = n
		e = 210
		goto a
	}
	ia = 0
	cV = 210
	ib = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[148])))
	o4 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[140])))
	o5 = m.Env.PyDict_SetItem(m, H, o3, o4)
	a = m.M
	if !(ia <= o5) {
		i = cV
		j = 0
		k = H
		l = ia
		goto c
	}
	cW = 0
	ic = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[143])))
	o7 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[150])))
	o8 = m.Env.PyDict_SetItem(m, H, o6, o7)
	a = m.M
	if !(cW <= o8) {
		i = cV
		j = cW
		k = H
		l = 0
		goto c
	}
	bB = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[179])))
	pa = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[146])))
	pb = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[93])))
	pc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[180])))
	aq = Fn3614(m, bB+740400, o9, pa, pb, pc)
	a = m.M
	if aq == 0 {
		i = cV
		j = cW
		k = H
		l = 0
		goto c
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = H
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC + 1
	if bC == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	id = 0
	ie = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[93])))
	pf = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[179])))
	pg = m.Env.PyDict_SetItem(m, pe, pf, aq)
	a = m.M
	if !(id <= pg) {
		f = 210
		g = id
		h = aq
		goto b
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ig {
		goto aQ
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ih
	if ih != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aQ:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		goto d
	}
	ii = 0
	ij = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[93])))
	pi = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[181])))
	pj = m.Env.PyDict_SetItem(m, ph, pi, a3)
	a = m.M
	if !(ii <= pj) {
		f = 1
		g = ii
		h = a3
		goto b
	}
	ik = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ik {
		T = b
		goto g
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = il
	if il != 0 {
		T = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	T = b
	goto g
aV:
	pr = m.Env.PyErr_Occurred(m)
	a = m.M
	if pr != 0 {
		T = c
		goto g
	}
	ps = m.G1
	pt = m.G3
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	m.Env.PyErr_SetString(m, pu, ps+68653)
	a = m.M
	T = c
	goto g
aX:
	iC = 0
	goto aY
}
func Fn7505(m *base.Module, l0 int32) int32 {
	a := m.M
	var d7, ll, b, d8, d9, lm, ln, b3, ea, eb, ec, ed, ee, l, ef, lo int32
	var eg, lp, eh, lq, lr, Z, be, cG, ei, ls, lt, ej, lu, lv, lw, j int32
	var ek, el, em, lx, en, ly, lz, lA, eo, lB, lC, ep, lD, eq, er, es int32
	var et, aE, eu, ev, lE, lF, cH, cI, ew, ex, lG, b4, b5, bq, cJ, cK int32
	var bf, ey, ez, eA, eB, b6, aF, r, s, lH, br, eC, eD, eE, R, eF int32
	var eG, eH, lI, b7, lJ, bs, eI, eJ, lK, lL, lM, lN, lO, lP, eK, lQ int32
	var lR, lS, lT, lU, eL, eM, eN, eO, eP, eQ, eR, lV, eS, lW, eT, lX int32
	var lY, eU, cL, eV, eW, eX, lZ, cM, l1, bt, eY, eZ, l2, l3, l4, e0 int32
	var aa, l5, e1, l6, e2, l7, l8, S, e3, e4, l9, e5, ma, e6, mb, mc int32
	var ab, cN, e7, md, me, e8, mf, mg, mh, n, e9, fa, fb, mi, mj, mk int32
	var ml, mm, mn, mo, b8, fc, fd, b9, mp, ca, fe, ff, fg, w, cO, mq int32
	var fh, mr, fi, ms, mt, cP, mu, mv, mw, mx, fj, cQ, fk, bu, d, fl int32
	var fm, fn, fo, my, fp, mz, fq, mA, mB, ac, fr, fs, ft, mC, mD, fu int32
	var mE, mF, mG, x, fv, fw, fx, mH, mI, fy, fz, fA, fB, cR, fC, mJ int32
	var fD, mK, cS, cb, cc, fE, bv, cd, cT, e, f, g, ad, ar, mL, mM int32
	var fF, mN, cU, fG, cV, fH, fI, cW, cX, fJ, fK, mO, mP, mQ, fL, fM int32
	var mR, fN, mS, fO, mT, mU, ae, cY, cZ, fP, mV, mW, fQ, mX, mY, mZ int32
	var y, fR, fS, fT, m0, m1, fU, fV, fW, fX, c0, fY, m2, fZ, m3, ce int32
	var c1, cf, f0, cg, bw, f1, af, aG, o, as, m4, m5, f2, m6, c2, f3 int32
	var c3, f4, f5, c4, c5, f6, f7, m7, m8, m9, bg, f8, f9, ga, gb, ch int32
	var h, t, bh, ci, na, nb, at, nc, gc, nd, gd, ne, nf, ag, ge, gf int32
	var ng, gg, nh, gh, ni, nj, ah, gi, gj, nk, gk, nl, gl, nm, nn, aH int32
	var gm, gn, gp, no, np, nq, gq, gr, gs, nr, ns, au, nt, gt, nu, gu int32
	var nv, nw, ai, gv, gw, nx, gx, ny, gy, nz, nA, aj, gz, c6, gA, gB int32
	var nB, gC, nC, gD, nD, nE, aI, gE, gF, gG, nF, nG, nH, gH, gI, gJ int32
	var nI, nJ, gK, nK, nL, nM, aJ, aK, gL, c7, gM, gN, gO, gP, nN, gQ int32
	var nO, gR, nP, nQ, T, gS, nR, nS, gT, nT, nU, nV, k, c8, c9, nW int32
	var nX, nY, nZ, n0, n1, n2, n3, cj, gU, gV, da, n4, ck, db, dc, gW int32
	var gX, gY, gZ, g0, g1, g2, g3, ak, n5, n6, dd, de, g4, g5, g6, g7 int32
	var g8, bx, g9, df, cl, ha, hb, hc, hd, he, hf, bi, hg, dg, hh, hi int32
	var hj, hk, dh, di, hl, hm, dj, bj, dk, dl, aL, cm, c, hn, ho, hp int32
	var n7, n8, hq, n9, oa, ob, aM, hr, oc, z, hs, ht, hu, hv, aN, hw int32
	var hx, hy, od, bk, hz, oe, of, hA, U, hB, hC, dm, og, oh, oi, oj int32
	var hD, hE, hF, hG, hH, hI, hJ, ok, ol, hK, om, on, oo, bl, by, op int32
	var oq, hL, bm, hM, hN, hO, hP, hQ, or, os, ot, hR, hS, hT, ou, ov int32
	var ow, ox, hU, p, hV, oy, oz, hW, oA, oB, oC, A, hX, hY, hZ, oD int32
	var oE, h0, h1, dn, oF, h2, do, h3, h4, av, aw, oG, oH, h5, cn, oI int32
	var dp, h6, dq, h7, h8, dr, ds, oJ, h9, ia, oK, oL, oM, ib, ic, dt int32
	var oN, id, oO, ie, oP, oQ, V, co, ig, oR, oS, ih, oT, oU, oV, q int32
	var bz, du, ii, ij, oW, oX, ik, oY, oZ, o0, bn, dv, o1, o2, W, il int32
	var im, in, io, ip, iq, ir, u, is, it, o3, o4, iu, o5, o6, o7, cp int32
	var aO, o8, iv, o9, pa, pb, iw, ix, iy, pc, pd, pe, iz, pf, pg, ph int32
	var pi, cq, dw, iA, iB, iC, iD, iE, bA, iF, iG, cr, pj, iH, iI, iJ int32
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, dx, dy, dz, dA, dB, dC, bB int32
	var bC, bD, bE, bF, bG, bH, iT, ax, aP, iU, iV, iW, pk, dD, pl, bI int32
	var iX, iY, pm, pn, po, iZ, al, pp, i0, pq, i1, pr, ps, X, i2, i3 int32
	var i4, pt, pu, bJ, i5, i6, i7, pv, pw, dE, dF, i8, i9, ja, jb, bK int32
	var bo, jc, jd, je, aQ, jf, jg, jh, ji, jj, jk, dG, px, dH, py, dI int32
	var jl, jm, cs, jn, jo, jp, dJ, bL, bM, aR, bN, jq, jr, js, jt, ju int32
	var jv, jw, jx, dK, jy, jz, jA, jB, jC, jD, jE, jF, jG, ct, cu, aS int32
	var jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, am, Y, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, bO, B, an, pz, jR, pA, jS, pB int32
	var pC, ao, jT, jU, jV, pD, pE, jW, pF, pG, pH, ap, pI, pJ, pK, jX int32
	var pL, pM, C, jY, jZ, j0, j1, j2, pN, pO, j3, pP, pQ, pR, i, pS int32
	var pT, pU, pV, pW, pX, pY, bP, j4, j5, dL, pZ, dM, j6, j7, aq, j8 int32
	var p0, j9, p1, ka, p2, p3, dN, p4, p5, p6, p7, dO, bQ, kb, kc, kd int32
	var ke, kf, p8, kg, kh, ay, bR, bS, ki, kj, kk, kl, km, kn, bT, a5 int32
	var a6, a7, cv, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA int32
	var kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, dP, D int32
	var E, F, v, G, H, I, J, K, L, N, O, P, kP, kQ, bU, dQ int32
	var dR, dS, dT, dU, bV, dV, dW, dX, dY, dZ, d0, d1, d2, kR, kS, d3 int32
	var d4, Q, a8, a9, ba, bb, cw, bp, bW, bX, bY, bc, bZ, b0, bd, cx int32
	var kT, kU, cy, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	var k8, k9, p9, cz, cA, d5, cB, cC, cD, cE, cF, d6, la, b1, b2, az int32
	var aA, aB, aC, aD, lb, lc, ld, le, lf, lg, lh, li, lj, lk int32
	_, _, _ = lA, lP, lU
	d7 = 0
	ll = m.G0
	b = ll - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d8 + 1
bJ:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d9
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	b3 = m.Env.PyObject_VectorcallMethod(m, ln, b+24, int32(-2147483647), d9)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ea {
		goto ac
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eb
	if eb != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ac:
	ec = 0
	if b3 != 0 {
		goto bK
	}
	d3 = ec
	d4 = 345
ad:
	Q = 0
	a8 = Q
	a9 = Q
	ba = Q
	bb = d3
	cw = d4
	bp = Q
	bW = Q
	bX = Q
	bY = Q
	bc = Q
	bZ = Q
	b0 = Q
	bd = Q
s:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cx == 0 {
		goto t
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kT {
		goto t
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kU
	if kU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
t:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cy == 0 {
		goto u
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kV {
		goto u
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kW
	if kW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
u:
	if bc == 0 {
		goto v
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kX {
		goto v
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kY
	if kY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
v:
	if a9 == 0 {
		goto w
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kZ {
		goto w
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = k0
	if k0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
w:
	if ba == 0 {
		goto x
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < k1 {
		goto x
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = k2
	if k2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
x:
	if bd == 0 {
		goto y
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < k3 {
		goto y
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = k4
	if k4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
y:
	if a8 == 0 {
		goto z
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < k5 {
		goto z
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = k6
	if k6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
z:
	if bb == 0 {
		goto A
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k7 {
		goto A
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = k8
	if k8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
A:
	k9 = m.G1
	Fn7271(m, k9+67232, cw, k9+1091)
	a = m.M
	if bp != 0 {
		goto bL
	}
	b1 = b
	b2 = 0
	az = bW
	aA = bX
	aB = bY
	aC = bZ
	aD = b0
h:
	if aD == 0 {
		goto B
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lb {
		goto B
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lc
	if lc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
B:
	if aA == 0 {
		goto C
	}
	ld = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ld {
		goto C
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = le
	if le != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
C:
	if aC == 0 {
		goto D
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lf {
		goto D
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lg
	if lg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	if az == 0 {
		goto E
	}
	lh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lh {
		goto E
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = li
	if li != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	if aB == 0 {
		goto F
	}
	lj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lj {
		goto F
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lk
	if lk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
F:
	m.G0 = b1 + 48
	return b2
ae:
	if 1073741823 < d5 {
		b1 = cz
		b2 = cA
		az = cB
		aA = cC
		aB = cD
		aC = cE
		aD = cF
		goto h
	}
	la = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = la
	if la != 0 {
		b1 = cz
		b2 = cA
		az = cB
		aA = cC
		aB = cD
		aC = cE
		aD = cF
		goto h
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	b1 = cz
	b2 = cA
	az = cB
	aA = cC
	aB = cD
	aC = cE
	aD = cF
	goto h
bK:
	ed = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ed {
		goto af
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ee
	if ee != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
af:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		d3 = ec
		d4 = 346
		goto ad
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ef
	lo = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[183])))
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(lp)+72))
	if eh == ef {
		goto bM
	}
	lq = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, l0, eg)
	a = m.M
	Z = lq
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	be = 347
	cG = 0
	if Z == cG {
		a5 = be
		a6 = l
		a7 = cG
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ls = m.G23
	lt = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[184])))
	if ei == ls {
		goto bO
	}
	lu = m.G18
	if ei != lu {
		goto bP
	}
bO:
	lv = Fn7456(m, Z, ej)
	a = m.M
	j = lv
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j == 0 {
		a5 = be
		a6 = l
		a7 = cG
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ek {
		goto ag
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = el
	if el != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ag:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = em
	lx = m.G5
	if j != lx {
		goto bR
	}
	en = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = en + 19215
	ly = m.G4
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, en+98657, b)
	a = m.M
	a5 = be
	a6 = l
	a7 = em
c:
	cv = 0
	ko = a5
	kp = a6
	kq = a7
	kr = cv
	ks = cv
	kt = cv
	ku = cv
bS:
	kv = 0
	kw = ko
	kx = kp
	ky = kq
	kz = kv
	kA = kr
	kB = ks
	kC = kv
	kD = kt
	kE = ku
bT:
	kF = kw
	kG = kx
	kH = ky
	kI = kz
	kJ = kA
	kK = kB
	kL = kC
	kM = 0
	kN = kD
	kO = kE
bU:
	dP = 0
	D = dP
	E = dP
	F = kF
	v = kG
	G = kH
	H = kI
	I = kJ
	J = kK
	K = kL
	L = kM
	N = kN
	O = kO
	P = dP
a:
	kP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kP {
		goto ah
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kQ
	if kQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	bU = 0
	if H == bU {
		a8 = bU
		a9 = D
		ba = E
		bb = bU
		cw = F
		bp = G
		bW = I
		bX = J
		bY = K
		bc = L
		bZ = N
		b0 = O
		bd = P
		goto s
	}
	dQ = D
	dR = E
	dS = bU
	dT = F
	dU = G
	bV = H
	dV = I
	dW = J
	dX = K
	dY = L
	dZ = N
	d0 = O
	d1 = P
	d2 = bU
ai:
	kR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kR {
		goto aj
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kS
	if kS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aj:
	a8 = d2
	a9 = dQ
	ba = dR
	bb = dS
	cw = dT
	bp = dU
	bW = dV
	bX = dW
	bY = dX
	bc = dY
	bZ = dZ
	b0 = d0
	bd = d1
	goto s
bM:
	lr = m.Env.PyObject_GetAttr(m, l0, eg)
	a = m.M
	Z = lr
	goto bN
bP:
	lw = m.Env.PyObject_GetItem(m, Z, ej)
	a = m.M
	j = lw
	goto bQ
bR:
	eo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lB = m.G23
	lC = m.G1
	if eo == lB {
		goto bV
	}
	ep = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[185])))
	lD = m.G18
	if eo != lD {
		goto bW
	}
bV:
	eq = m.Env.PyDict_Size(m, j)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(j)))
	if er <= 1073741823 {
		goto bX
	}
	bq = j
	cJ = eq
	cK = 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	if bq != 0 {
		bf = bq
		ey = cJ
		ez = cK
		goto al
	}
	a5 = be
	a6 = l
	a7 = 0
	goto c
al:
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto am
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eB
	if eB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	b6 = b + 28
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	r = aF
	s = aF
G:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	lH = Fn7493(m, bf, ey, b+44, b+40, b+36, ez)
	a = m.M
	switch lH + 1 {
	case 0:
		bR = r
		bS = s
		ki = aF
		goto bY
	case 1:
		goto bZ
	default:
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s == 0 {
		goto H
	}
	eC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eC {
		goto H
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eD
	if eD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eE
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r == eE {
		goto I
	}
	eF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eF {
		goto I
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eG
	if eG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	eH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[186])))
	b7 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[187])))
	lJ = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, lI, b7, lJ)
	a = m.M
	if bs == 0 {
		goto b0
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eI {
		an = bs
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = eI + 1
	an = bs
an:
	pz = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	pA = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(pA)+72))
	if jS == 0 {
		goto b1
	}
	pB = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, an, jR)
	a = m.M
	ao = pB
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	if ao == 0 {
		ay = aF
		goto b
	}
	jT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jT {
		goto ao
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jU
	if jU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ao:
	jV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	pD = m.G23
	pE = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[189])))
	if jV == pD {
		goto b3
	}
	pF = m.G18
	if jV != pF {
		goto b4
	}
b3:
	pG = Fn7456(m, R, jW)
	a = m.M
	ap = pG
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	if ap == 0 {
		ay = aF
		goto b
	}
	pI = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(pI)+87)))
	if pJ&16 == 0 {
		goto ap
	}
	pK = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(pK)+72))
	if jX == 0 {
		goto ap
	}
	pL = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, ao, ap)
	a = m.M
	C = pL
b6:
	if C == 0 {
		ay = aF
		goto b
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jY {
		goto aq
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jZ
	if jZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aq:
	j0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < j0 {
		goto ar
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = j1
	if j1 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	pN = m.G23
	pO = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[190])))
	if j2 == pN {
		goto b7
	}
	pP = m.G18
	if j2 != pP {
		goto b8
	}
b7:
	pQ = Fn7456(m, R, j3)
	a = m.M
	i = pQ
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if i == 0 {
		goto i
	}
	pS = m.G5
	if i != pS {
		goto ca
	}
	pT = m.G1
	pU = m.G26
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	m.Env.PyErr_SetString(m, pV, pT+59359)
	a = m.M
	ay = C
b:
	bR = R
	bS = br
	ki = ay
bY:
	if bS == 0 {
		goto J
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kj {
		goto J
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kk
	if kk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
J:
	kl = 0
	if bR == kl {
		goto K
	}
	km = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < km {
		goto K
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kn
	if kn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
K:
	bT = 0
	kF = be
	kG = l
	kH = kl
	kI = bf
	kJ = bT
	kK = bT
	kL = bT
	kM = ki
	kN = bT
	kO = bT
	goto bU
as:
	bf = aE
	ey = 0
	ez = et
	goto al
bW:
	if ep == 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	et = 0
	aE = m.Env.PyObject_VectorcallMethod(m, ep, b+24, int32(-2147483647), et)
	a = m.M
	if aE != 0 {
		goto cc
	}
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eu
	a5 = be
	a6 = l
	a7 = eu
	goto c
bX:
	es = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = er + es
	bq = j
	cJ = eq
	cK = es
	goto ak
j:
	bq = b4
	cJ = b5
	cK = 0
	goto ak
cb:
	lG = m.Env.PyObject_GetIter(m, j)
	a = m.M
	b4 = lG
	b5 = 0
	goto j
cc:
	ev = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	lE = m.G16
	if ev == lE {
		goto as
	}
	lF = m.G22
	if ev == lF {
		goto as
	}
	cH = m.Env.PyObject_GetIter(m, aE)
	a = m.M
	cI = 0
	ew = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ew {
		b4 = cH
		b5 = cI
		goto j
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ex
	if ex != 0 {
		b4 = cH
		b5 = cI
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	b4 = cH
	b5 = cI
	goto j
cd:
	ay = C
	goto b
bZ:
	eM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eM {
		goto at
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eN
	if eN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
at:
	if s == 0 {
		goto L
	}
	eO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eO {
		goto L
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eP
	if eP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	if r == 0 {
		goto M
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eQ {
		goto M
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eR
	if eR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	lV = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[184])))
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(lW)+76))
	if eT == 0 {
		goto ce
	}
	lX = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, l0, eS, l)
	a = m.M
	eU = lX
cf:
	cL = 0
	if cL <= eU {
		goto cg
	}
	a5 = 346
	a6 = l
	a7 = cL
	goto c
b0:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto ch
	}
	lK = m.G8
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = m.Env.PyErr_GivenExceptionMatches(m, eJ, lL)
	a = m.M
	if lM == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[191])))
	lP = m.Env.PyObject_GetOptionalAttr(m, lO, b7, b+24)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eK != 0 {
		an = eK
		goto an
	}
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	lR = m.G1
	lS = m.G9
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_Format(m, lT, lR+68755, b+16)
	a = m.M
au:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eL
	ay = eL
	goto b
ce:
	lY = m.Env.PyObject_SetAttr(m, l0, eS, l)
	a = m.M
	eU = lY
	goto cf
cg:
	eV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eV {
		goto av
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eW
	if eW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	eX = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[186])))
	cM = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[187])))
	l1 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, lZ, cM, l1)
	a = m.M
	if bt == 0 {
		goto ci
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eY {
		aa = bt
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eY + 1
	aa = bt
aw:
	l5 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[192])))
	l6 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if e2 == 0 {
		goto cj
	}
	l7 = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, aa, e1)
	a = m.M
	S = l7
ck:
	if S != 0 {
		goto cl
	}
	a5 = 349
	a6 = aa
	a7 = cL
	goto c
ax:
	d3 = 0
	d4 = 349
	goto ad
ci:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto cm
	}
	l2 = m.G8
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	l4 = m.Env.PyErr_GivenExceptionMatches(m, eZ, l3)
	a = m.M
	if l4 == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	e0 = Fn7274(m, cM)
	a = m.M
	if e0 == 0 {
		goto ax
	}
	aa = e0
	goto aw
cj:
	l8 = m.Env.PyObject_GetAttr(m, aa, e1)
	a = m.M
	S = l8
	goto ck
cl:
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e3 {
		goto ay
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e4
	if e4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	l9 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[183])))
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if e6 == 0 {
		goto cn
	}
	mb = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, l0, e5)
	a = m.M
	ab = mb
co:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	cN = 0
	if ab == cN {
		bO = cN
		goto k
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	md = m.G23
	me = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[193])))
	if e7 == md {
		goto cp
	}
	mf = m.G18
	if e7 != mf {
		goto cq
	}
cp:
	mg = Fn7456(m, ab, e8)
	a = m.M
	n = mg
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if n == 0 {
		bO = cN
		goto k
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e9 {
		goto az
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fa
	if fa != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
az:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fb
	mi = m.G5
	if n != mi {
		goto cs
	}
	mj = m.G1
	mk = m.G26
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	m.Env.PyErr_SetString(m, ml, mj+59359)
	a = m.M
	bO = fb
k:
	B = 0
	dQ = B
	dR = B
	dS = bO
	dT = 349
	dU = B
	bV = S
	dV = B
	dW = B
	dX = B
	dY = B
	dZ = B
	d0 = B
	d1 = B
	d2 = B
	goto ai
cn:
	mc = m.Env.PyObject_GetAttr(m, l0, e5)
	a = m.M
	ab = mc
	goto co
cq:
	mh = m.Env.PyObject_GetItem(m, ab, e8)
	a = m.M
	n = mh
	goto cr
cs:
	mm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mn = m.G23
	if mm != mn {
		goto ct
	}
	mo = *(*int32)(unsafe.Add(a, uint32(n)))
	if mo != 1 {
		goto cu
	}
	w = n
f:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cO
	mq = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[194])))
	mr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(mr)+64))
	if fi == cO {
		goto cv
	}
	ms = m.G1
	mt = m.Env.Py_EnterRecursiveCall(m, ms+12836)
	a = m.M
	if mt != 0 {
		goto N
	}
	cP = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, S, fh, w)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cP == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cP
	d = cP
cx:
	fl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fl {
		goto aA
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fm
	if fm != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	fn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fn {
		goto aB
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fo
	if fo != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	my = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[183])))
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if fq == 0 {
		goto cy
	}
	mA = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, l0, fp)
	a = m.M
	ac = mA
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	fr = 0
	fs = 350
	if ac == fr {
		goto aC
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mC = m.G23
	mD = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[195])))
	if ft == mC {
		goto cA
	}
	mE = m.G18
	if ft != mE {
		goto cB
	}
cA:
	mF = Fn7456(m, ac, fu)
	a = m.M
	x = mF
cC:
	if x == 0 {
		goto aC
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fv {
		goto aD
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fw
	if fw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aD:
	fx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mH = m.G22
	if fx == mH {
		goto cD
	}
	mI = m.G16
	if fx != mI {
		goto cE
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	fy = 0
	fz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fz {
		bv = fy
		cd = fy
		goto O
	}
	fA = fz + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = fA
	fB = 0
	cS = fA
	cb = fB
	cc = fB
cF:
	if 1073741823 < cS {
		bv = cb
		cd = cc
		goto O
	}
	fE = cS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fE
	if fE != 0 {
		bv = cb
		cd = cc
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	bv = cb
	cd = cc
O:
	cT = 0
	e = cT
	f = cT
	g = cT
	ad = cd
P:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bv != 0 {
		goto cG
	}
	mL = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	mM = m.G22
	fF = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if mL != mM {
		goto cH
	}
	if fF <= ad {
		goto l
	}
	mN = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(mN+ad<<2)))
	fG = *(*int32)(unsafe.Add(a, uint32(cU)))
	if fG < 1073741824 {
		fI = fG
		cW = cU
		goto aE
	}
	cX = cU
aF:
	cm = ad + 1
	c = cX
cI:
	if g == 0 {
		goto Q
	}
	hn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hn {
		goto Q
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ho
	if ho != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	hp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n7 = m.G23
	n8 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[196])))
	if hp == n7 {
		goto cJ
	}
	n9 = m.G18
	if hp != n9 {
		goto cK
	}
cJ:
	oa = Fn7456(m, c, hq)
	a = m.M
	aM = oa
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	if aM != 0 {
		goto cM
	}
	hv = 0
cN:
	aN = 0
	aT = aN
	aU = aN
	aV = aN
	aW = hv
	aX = 351
	aY = aN
	aZ = e
	a0 = aN
	a1 = aN
	a2 = f
	a3 = c
	a4 = aN
d:
	a8 = aT
	a9 = aU
	ba = aV
	bb = aW
	cw = aX
	bp = d
	bW = aY
	bX = aZ
	bY = a0
	bc = a1
	bZ = a2
	b0 = a3
	bd = a4
	goto s
aG:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	w = fg
	goto f
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b9
	mp = m.G23
	ca = Fn7264(m, mp, b+28, -2147483647, b9)
	a = m.M
	if ca == b9 {
		bO = b9
		goto k
	}
	fe = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fe {
		w = ca
		goto f
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ff
	if ff != 0 {
		w = ca
		goto f
	}
	fg = ca
	goto aG
cu:
	b8 = m.Env.PyDict_Copy(m, n)
	a = m.M
	if b8 == 0 {
		bO = 0
		goto k
	}
	fc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fc {
		w = b8
		goto f
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fd
	if fd == 0 {
		fg = b8
		goto aG
	}
	w = b8
	goto f
aH:
	bu = 0
	kw = 349
	kx = w
	ky = fk
	kz = S
	kA = bu
	kB = bu
	kC = bu
	kD = bu
	kE = bu
	goto bT
cv:
	cQ = m.Env.PyObject_Call(m, S, fh, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cQ
	if cQ != 0 {
		d = cQ
		goto cx
	}
	fk = cO
	goto aH
N:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fj
	fk = fj
	goto aH
cw:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu != 0 {
		goto N
	}
	mv = m.G1
	mw = m.G28
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	m.Env.PyErr_SetString(m, mx, mv+47128)
	a = m.M
	goto N
cy:
	mB = m.Env.PyObject_GetAttr(m, l0, fp)
	a = m.M
	ac = mB
	goto cz
aC:
	Y = 0
	aT = Y
	aU = Y
	aV = Y
	aW = fr
	aX = fs
	aY = Y
	aZ = Y
	a0 = Y
	a1 = Y
	a2 = Y
	a3 = Y
	a4 = Y
	goto d
cB:
	mG = m.Env.PyObject_GetItem(m, ac, fu)
	a = m.M
	x = mG
	goto cC
aI:
	am = 0
	D = am
	E = am
	F = 350
	v = x
	G = d
	H = am
	I = am
	J = am
	K = am
	L = am
	N = am
	O = fC
	P = am
	goto a
cE:
	cR = m.Env.PyObject_GetIter(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cR
	fC = 0
	if cR == fC {
		goto aI
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(mJ)+112))
	if fD == 0 {
		goto aI
	}
	mK = *(*int32)(unsafe.Add(a, uint32(x)))
	cS = mK
	cb = fD
	cc = -1
	goto cF
aJ:
	aT = jH
	aU = jI
	aV = jJ
	aW = jK
	aX = jL
	aY = jM
	aZ = z
	a0 = jN
	a1 = jO
	a2 = jP
	a3 = c
	a4 = jQ
	goto d
m:
	aS = 0
	jH = aS
	jI = aS
	jJ = aS
	jK = ct
	jL = cu
	jM = aS
	jN = aS
	jO = aS
	jP = f
	jQ = aS
	goto aJ
aK:
	ko = jE
	kp = jF
	kq = d
	kr = jG
	ks = z
	kt = f
	ku = c
	goto bS
aL:
	ct = dm
	cu = 353
	goto m
aM:
	D = jy
	E = jz
	F = 356
	v = p
	G = d
	H = jA
	I = jB
	J = z
	K = jC
	L = jD
	N = f
	O = c
	P = 0
	goto a
aN:
	dK = 0
	jy = dK
	jz = dK
	jA = jv
	jB = jw
	jC = jx
	jD = dK
	goto aM
aO:
	jv = jt
	jw = ju
	jx = 0
	goto aN
aP:
	jt = A
	ju = hX
	goto aO
g:
	jq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jq {
		goto aQ
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jr
	if jr != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aQ:
	js = 0
	jy = bL
	jz = bM
	jA = bN
	jB = 0
	jC = js
	jD = js
	goto aM
aR:
	dJ = 0
	bL = dJ
	bM = dJ
	aR = aP
	bN = dJ
	goto g
cO:
	jp = 0
	bL = jo
	bM = jp
	aR = aP
	bN = jp
	goto g
R:
	aL = 0
	aT = aL
	aU = aL
	aV = aL
	aW = dk
	aX = dl
	aY = aL
	aZ = e
	a0 = aL
	a1 = aL
	a2 = f
	a3 = g
	a4 = aL
	goto d
l:
	fL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fL {
		goto aS
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fM
	if fM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aS:
	mR = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[183])))
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if fO == 0 {
		goto cP
	}
	mT = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, l0, fN)
	a = m.M
	ae = mT
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	cY = 0
	cZ = 358
	if ae == cY {
		dk = cY
		dl = cZ
		goto R
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mV = m.G23
	mW = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[197])))
	if fP == mV {
		goto cR
	}
	mX = m.G18
	if fP != mX {
		goto cS
	}
cR:
	mY = Fn7456(m, ae, fQ)
	a = m.M
	y = mY
cT:
	if y == 0 {
		dk = cY
		dl = cZ
		goto R
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fR {
		goto aT
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fS
	if fS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aT:
	fT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m0 = m.G22
	if fT == m0 {
		goto cU
	}
	m1 = m.G16
	if fT != m1 {
		goto cV
	}
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	fU = 0
	fV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fV {
		cg = fU
		bw = fU
		goto S
	}
	fW = fV + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = fW
	fX = 0
	ce = fX
	c1 = fW
	cf = fX
cW:
	if 1073741823 < c1 {
		cg = ce
		bw = cf
		goto S
	}
	f0 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f0
	if f0 != 0 {
		cg = ce
		bw = cf
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	cg = ce
	bw = cf
S:
	f1 = 0
	af = cg
	aG = f1
	o = f1
T:
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bw != 0 {
		goto cX
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	m5 = m.G22
	f2 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if m4 != m5 {
		goto cY
	}
	if f2 <= af {
		goto n
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(m6+af<<2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if f3 < 1073741824 {
		f5 = f3
		c4 = c2
		goto aU
	}
	c5 = c2
aV:
	ch = af + 1
	h = c5
cZ:
	Fn7241(m, aG)
	a = m.M
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto c0
	}
	bh = 0
	aT = bh
	aU = bh
	aV = bh
	aW = bh
	aX = 360
	aY = h
	aZ = e
	a0 = o
	a1 = bh
	a2 = f
	a3 = g
	a4 = bh
	goto d
cG:
	fJ = m.T0[bv].(func(*base.Module, int32) int32)(m, ar)
	a = m.M
	if fJ != 0 {
		cm = ad
		c = fJ
		goto cI
	}
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto l
	}
	mO = m.G37
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = Fn7305(m, fK, mP)
	a = m.M
	if mQ != 0 {
		goto c1
	}
	dk = 0
	dl = fs
	goto R
aE:
	*(*int32)(unsafe.Add(a, uint32(cW))) = fI + 1
	cX = cW
	goto aF
cH:
	if fF <= ad {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ar+ad<<2+16)))
	fH = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fH {
		cX = cV
		goto aF
	}
	fI = fH
	cW = cV
	goto aE
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
cP:
	mU = m.Env.PyObject_GetAttr(m, l0, fN)
	a = m.M
	ae = mU
	goto cQ
cS:
	mZ = m.Env.PyObject_GetItem(m, ae, fQ)
	a = m.M
	y = mZ
	goto cT
aW:
	bj = 0
	D = bj
	E = bj
	F = 358
	v = y
	G = d
	H = bj
	I = fY
	J = e
	K = bj
	L = bj
	N = f
	O = g
	P = bj
	goto a
cV:
	c0 = m.Env.PyObject_GetIter(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c0
	fY = 0
	if c0 == fY {
		goto aW
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(m2)+112))
	if fZ == 0 {
		goto aW
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(y)))
	ce = -1
	c1 = m3
	cf = fZ
	goto cW
aX:
	dj = 0
	D = dj
	E = dj
	F = 360
	v = t
	G = d
	H = hl
	I = h
	J = e
	K = o
	L = hm
	N = f
	O = g
	P = dj
	goto a
U:
	hl = dh
	hm = di
	goto aX
aY:
	hk = 0
	D = hk
	E = hk
	F = 360
	v = t
	G = d
	H = hh
	I = h
	J = e
	K = o
	L = hi
	N = f
	O = g
	P = hj
	goto a
aZ:
	dg = 0
	D = dg
	E = dg
	F = 361
	v = t
	G = d
	H = dg
	I = h
	J = e
	K = o
	L = gs
	N = f
	O = g
	P = hg
	goto a
c2:
	bi = 0
	aT = bi
	aU = bi
	aV = bi
	aW = bi
	aX = 363
	aY = h
	aZ = e
	a0 = aK
	a1 = bi
	a2 = f
	a3 = g
	a4 = bi
	goto d
n:
	f8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < f8 {
		goto a0
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f9
	if f9 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ga = *(*int32)(unsafe.Add(a, uint32(d)))
	if ga <= 1073741823 {
		goto c3
	}
	b1 = b
	b2 = d
	az = aG
	aA = e
	aB = o
	aC = f
	aD = g
	goto h
cX:
	f6 = m.T0[bw].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	if f6 != 0 {
		ch = af
		h = f6
		goto cZ
	}
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto n
	}
	m7 = m.G37
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = Fn7305(m, f7, m8)
	a = m.M
	if m9 != 0 {
		goto c4
	}
	bg = 0
	aT = bg
	aU = bg
	aV = bg
	aW = bg
	aX = cZ
	aY = aG
	aZ = e
	a0 = o
	a1 = bg
	a2 = f
	a3 = g
	a4 = bg
	goto d
aU:
	*(*int32)(unsafe.Add(a, uint32(c4))) = f5 + 1
	c5 = c4
	goto aV
cY:
	if f2 <= af {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(as+af<<2+16)))
	f4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < f4 {
		c5 = c3
		goto aV
	}
	f5 = f4
	c4 = c3
	goto aU
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
c3:
	gb = ga + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = gb
	cz = b
	cA = d
	d5 = gb
	cB = aG
	cC = e
	cD = o
	cE = f
	cF = g
	d6 = d
	goto ae
c0:
	ci = 0
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[187])))
	at = Fn7263(m, nb)
	a = m.M
	if at == 0 {
		hl = 0
		hm = ci
		goto aX
	}
	nc = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[197])))
	nd = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if gd == 0 {
		goto c5
	}
	ne = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, at, gc)
	a = m.M
	ag = ne
c6:
	if ag == 0 {
		dh = at
		di = ci
		goto U
	}
	ge = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ge {
		goto a1
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gf
	if gf != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a1:
	ng = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[198])))
	nh = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(nh)+72))
	if gh == 0 {
		goto c7
	}
	ni = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, ag, gg)
	a = m.M
	ah = ni
c8:
	if ah != 0 {
		goto c9
	}
	hh = 0
	hi = ci
	hj = ag
	goto aY
c5:
	nf = m.Env.PyObject_GetAttr(m, at, gc)
	a = m.M
	ag = nf
	goto c6
c7:
	nj = m.Env.PyObject_GetAttr(m, ag, gg)
	a = m.M
	ah = nj
	goto c8
c9:
	gi = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gi {
		goto a2
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gj
	if gj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a2:
	nk = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[199])))
	nl = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if gl == 0 {
		goto da
	}
	nm = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, ah, gk)
	a = m.M
	aH = nm
db:
	if aH == 0 {
		dh = ah
		di = ci
		goto U
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gm {
		goto a3
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gn
	if gn != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a3:
	gp = 0
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[198])))
	nq = m.Env.PyDict_SetItem(m, t, np, aH)
	a = m.M
	if gp <= nq {
		goto dc
	}
	hh = gp
	hi = 0
	hj = aH
	goto aY
da:
	nn = m.Env.PyObject_GetAttr(m, ah, gk)
	a = m.M
	aH = nn
	goto db
dc:
	gq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gq {
		goto a4
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gr
	if gr != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a4:
	gs = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[187])))
	au = Fn7263(m, ns)
	a = m.M
	if au != 0 {
		goto dd
	}
	gz = 0
de:
	c6 = 0
	D = c6
	E = c6
	F = 361
	v = t
	G = d
	H = gz
	I = h
	J = e
	K = o
	L = gs
	N = f
	O = g
	P = c6
	goto a
df:
	gA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gA {
		goto a5
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gB
	if gB != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a5:
	nB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[200])))
	nC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if gD == 0 {
		goto dg
	}
	nD = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, aj, gC)
	a = m.M
	aI = nD
dh:
	if aI == 0 {
		hg = aj
		goto aZ
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gE {
		goto a6
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gF
	if gF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	gG = 0
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[201])))
	nH = m.Env.PyDict_SetItem(m, t, nG, aI)
	a = m.M
	if nH < gG {
		dh = aI
		di = gG
		goto U
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gH {
		goto a7
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gI
	if gI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a7:
	gJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nI = m.G23
	nJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[202])))
	if gJ == nI {
		goto di
	}
	nK = m.G18
	if gJ != nK {
		goto dj
	}
di:
	nL = Fn7456(m, h, gK)
	a = m.M
	aJ = nL
dk:
	if aJ != 0 {
		goto dl
	}
	gL = 0
dm:
	c7 = 0
	D = c7
	E = c7
	F = 362
	v = t
	G = d
	H = gL
	I = h
	J = e
	K = o
	L = 0
	N = f
	O = g
	P = c7
	goto a
dd:
	nt = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[197])))
	nu = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(nu)+72))
	if gu == 0 {
		goto dn
	}
	nv = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, au, gt)
	a = m.M
	ai = nv
do:
	if ai == 0 {
		hg = au
		goto aZ
	}
	gv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gv {
		goto a8
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gw
	if gw != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a8:
	nx = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[201])))
	ny = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if gy == 0 {
		goto dp
	}
	nz = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, ai, gx)
	a = m.M
	aj = nz
dq:
	if aj != 0 {
		goto df
	}
	gz = ai
	goto de
dn:
	nw = m.Env.PyObject_GetAttr(m, au, gt)
	a = m.M
	ai = nw
	goto do
dp:
	nA = m.Env.PyObject_GetAttr(m, ai, gx)
	a = m.M
	aj = nA
	goto dq
dg:
	nE = m.Env.PyObject_GetAttr(m, aj, gC)
	a = m.M
	aI = nE
	goto dh
dj:
	nM = m.Env.PyObject_GetItem(m, h, gK)
	a = m.M
	aJ = nM
	goto dk
dr:
	gM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gM {
		goto a9
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gN
	if gN != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a9:
	gO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gO {
		goto ba
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gP
	if gP != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ba:
	Fn7241(m, o)
	a = m.M
	nN = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[203])))
	nO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(nO)+72))
	if gR == 0 {
		goto ds
	}
	nP = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, d, gQ)
	a = m.M
	T = nP
dt:
	if T == 0 {
		goto bb
	}
	gS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nR = m.G23
	nS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[190])))
	if gS == nR {
		goto du
	}
	nT = m.G18
	if gS != nT {
		goto dv
	}
du:
	nU = Fn7456(m, h, gT)
	a = m.M
	k = nU
dw:
	c8 = 0
	if k != 0 {
		goto dx
	}
	c9 = 0
	gX = c9
	gY = c9
	gZ = c8
	g0 = c9
dy:
	D = gX
	E = gY
	F = 363
	v = T
	G = d
	H = gZ
	I = h
	J = e
	K = aK
	L = g0
	N = f
	O = g
	P = 0
	goto a
dl:
	aK = Fn7456(m, t, aJ)
	a = m.M
	if aK != 0 {
		goto dr
	}
	gL = aJ
	goto dm
ds:
	nQ = m.Env.PyObject_GetAttr(m, d, gQ)
	a = m.M
	T = nQ
	goto dt
bb:
	goto c2
dv:
	nV = m.Env.PyObject_GetItem(m, h, gT)
	a = m.M
	k = nV
	goto dw
e:
	n5 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	n6 = m.G32
	if n5 == n6 {
		goto dz
	}
	g8 = -2147483647
	bx = T
	g9 = b6
	df = 0
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = df
	cl = Fn7264(m, bx, g9, g8, ak)
	a = m.M
	Fn7241(m, df)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ha {
		goto bc
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hb
	if hb != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bc:
	hc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hc {
		goto bd
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hd
	if hd != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bd:
	if cl == 0 {
		goto bb
	}
	he = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < he {
		af = ch
		aG = h
		o = aK
		goto T
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hf
	if hf != 0 {
		af = ch
		aG = h
		o = aK
		goto T
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	af = ch
	aG = h
	o = aK
	goto T
be:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ak = g3
	goto e
dB:
	g1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g1 {
		ak = ck
		goto e
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g2
	if g2 != 0 {
		ak = ck
		goto e
	}
	g3 = ck
	goto be
dx:
	nW = m.G5
	if k != nW {
		goto dC
	}
	nX = m.G1
	nY = m.G26
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	m.Env.PyErr_SetString(m, nZ, nX+59359)
	a = m.M
	n0 = m.G5
	db = n0
	dc = c8
bf:
	gW = 0
	gX = gW
	gY = db
	gZ = dc
	g0 = gW
	goto dy
dC:
	n1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n2 = m.G23
	if n1 != n2 {
		goto dD
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if n3 != 1 {
		goto dE
	}
	ak = k
	goto e
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = da
	n4 = m.G23
	ck = Fn7264(m, n4, b+28, -2147483647, da)
	a = m.M
	if ck != 0 {
		goto dB
	}
	db = k
	dc = da
	goto bf
dE:
	cj = m.Env.PyDict_Copy(m, k)
	a = m.M
	if cj == 0 {
		db = k
		dc = c8
		goto bf
	}
	gU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gU {
		ak = cj
		goto e
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gV
	if gV == 0 {
		g3 = cj
		goto be
	}
	ak = cj
	goto e
dz:
	dd = *(*int32)(unsafe.Add(a, uint32(T)+8))
	de = *(*int32)(unsafe.Add(a, uint32(T)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < g4 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = g4 + 1
dF:
	g5 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < g5 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = g5 + 1
dG:
	g6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g6 {
		goto bg
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g7
	if g7 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bg:
	g8 = 2
	bx = dd
	g9 = b + 24
	df = de
	goto dA
cK:
	ob = m.Env.PyObject_GetItem(m, c, hq)
	a = m.M
	aM = ob
	goto cL
dH:
	if e == 0 {
		goto V
	}
	hw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hw {
		goto V
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hx
	if hx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	hy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hy {
		bk = c
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hy + 1
	od = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bk = od
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk
	hz = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[205])))
	hA = 0
	U = m.Env.PyObject_VectorcallMethod(m, of, b+24, int32(-2147483646), hA)
	a = m.M
	if bk == hA {
		goto W
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hB {
		goto W
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hC
	if hC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
W:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dm
	if U != 0 {
		goto dJ
	}
	ct = dm
	cu = 352
	goto m
cM:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hr
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	oc = m.G23
	z = Fn7264(m, oc, b+28, -2147483647, hr)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hs {
		goto bh
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ht
	if ht != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bh:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hu
	if z != 0 {
		goto dH
	}
	hv = hu
	goto cN
dJ:
	og = m.G33
	if U == og {
		goto bi
	}
	oh = m.G34
	if U == oh {
		goto bi
	}
	oi = m.G5
	if U != oi {
		goto dK
	}
bi:
	oj = m.G33
	hF = base.B2i32(U == oj)
dL:
	hG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hG {
		goto bj
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hH
	if hH != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bj:
	if hF == 0 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	hI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hI {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hI + 1
dN:
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ok = m.G23
	ol = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[204])))
	if hJ == ok {
		goto dO
	}
	om = m.G18
	if hJ != om {
		goto dP
	}
dO:
	on = Fn7456(m, c, hK)
	a = m.M
	bl = on
dQ:
	if bl == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bl
	by = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = by
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[206])))
	hL = 0
	bm = m.Env.PyObject_VectorcallMethod(m, oq, b+24, int32(-2147483646), hL)
	a = m.M
	if by == hL {
		goto X
	}
	hM = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hM {
		goto X
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hN
	if hN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hO = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hO {
		goto bk
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hP
	if hP != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bk:
	if bm == 0 {
		goto aL
	}
	hQ = 0
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[207])))
	ot = m.Env.PyDict_SetItem(m, z, os, bm)
	a = m.M
	if hQ <= ot {
		goto dR
	}
	jE = 353
	jF = bm
	jG = hQ
	goto aK
dK:
	hD = 0
	hE = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if hD <= hE {
		hF = hE
		goto dL
	}
	jE = 352
	jF = U
	jG = hD
	goto aK
o:
	hU = 0
	p = m.Env.PyList_New(m, hU)
	a = m.M
	if p != 0 {
		goto dS
	}
	ct = hU
	cu = 356
	goto m
dM:
	hT = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[207])))
	ow = m.G5
	ox = m.Env.PyDict_SetItem(m, z, ov, ow)
	a = m.M
	if hT <= ox {
		goto o
	}
	ct = hT
	cu = 355
	goto m
dP:
	oo = m.Env.PyObject_GetItem(m, c, hK)
	a = m.M
	bl = oo
	goto dQ
dR:
	hR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hR {
		goto o
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hS
	if hS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto o
dS:
	hV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oy = m.G23
	oz = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[208])))
	if hV == oy {
		goto dT
	}
	oA = m.G18
	if hV != oA {
		goto dU
	}
dT:
	oB = Fn7456(m, c, hW)
	a = m.M
	A = oB
dV:
	hX = 0
	if A != 0 {
		goto dW
	}
	hY = 0
	jv = hY
	jw = hX
	jx = hY
	goto aN
dU:
	oC = m.Env.PyObject_GetItem(m, c, hW)
	a = m.M
	A = oC
	goto dV
dW:
	hZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	oD = m.G22
	if hZ == oD {
		goto dX
	}
	oE = m.G16
	if hZ != oE {
		goto dY
	}
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	h0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h0 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = h0 + 1
dZ:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h1
	do = h1
d0:
	h3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h3 {
		goto bl
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = h4
	if h4 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bl:
	av = 0
d1:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if do != 0 {
		goto d2
	}
	oG = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	oH = m.G22
	h5 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if oG != oH {
		goto d3
	}
	if h5 <= cn {
		goto p
	}
	oI = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(oI+cn<<2)))
	h6 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if h6 < 1073741824 {
		h8 = h6
		dr = dp
		goto bm
	}
	ds = dp
bn:
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oJ + 1
	aP = ds
d4:
	if av == 0 {
		goto Y
	}
	iU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iU {
		goto Y
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iV
	if iV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Y:
	iW = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[186])))
	dD = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[187])))
	pl = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, pk, dD, pl)
	a = m.M
	if bI == 0 {
		goto d5
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < iX {
		al = bI
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = iX + 1
	al = bI
bo:
	pp = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[209])))
	pq = *(*int32)(unsafe.Add(a, uint32(al)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(pq)+72))
	if i1 == 0 {
		goto d6
	}
	pr = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, al, i0)
	a = m.M
	X = pr
d7:
	if X == 0 {
		jo = al
		goto bp
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i2 {
		goto bq
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i3
	if i3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bq:
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i4 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i4 + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	bJ = m.Env.PyObject_VectorcallMethod(m, pu, b+24, int32(-2147483646), int32(0))
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i5 {
		goto br
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i6
	if i6 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
br:
	if bJ != 0 {
		goto d9
	}
	i7 = 0
	bL = i7
	bM = X
	aR = aP
	bN = i7
	goto g
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = -1
	dn = m.Env.PyObject_GetIter(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dn
	if dn == 0 {
		goto aP
	}
	oF = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(oF)+112))
	if h2 == 0 {
		goto aP
	}
	do = h2
	goto d0
bs:
	ax = 0
	jH = ax
	jI = ax
	jJ = ax
	jK = ax
	jL = 357
	jM = ax
	jN = ax
	jO = ax
	jP = p
	jQ = ax
	goto aJ
ea:
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oR = m.G23
	oS = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[211])))
	if ig == oR {
		goto eb
	}
	oT = m.G18
	if ig != oT {
		goto ec
	}
eb:
	oU = Fn7456(m, c, ih)
	a = m.M
	q = oU
ed:
	bz = 0
	if q != 0 {
		goto ee
	}
	du = 0
	io = du
	ip = 357
	iq = du
	ir = du
ef:
	dx = 0
	dy = io
	dz = bz
	dA = ip
	dB = iq
	dC = ir
bt:
	bB = dx
	bC = dy
	bD = dz
	bE = dA
	bF = 0
	bG = dB
	bH = dC
q:
	iT = 0
	dQ = bB
	dR = bC
	dS = bD
	dT = bE
	dU = d
	bV = V
	dV = iT
	dW = z
	dX = iT
	dY = bF
	dZ = p
	d0 = c
	d1 = bG
	d2 = bH
	goto ai
eg:
	co = 0
	if av != 0 {
		bL = co
		bM = co
		aR = av
		bN = co
		goto g
	}
	jt = co
	ju = 0
	goto aO
p:
	ib = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ib {
		goto bu
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ic
	if ic != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bu:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dt
	Fn7241(m, av)
	a = m.M
	Fn7241(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dt
	oN = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[212])))
	oO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if ie == dt {
		goto eh
	}
	oP = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, d, id)
	a = m.M
	V = oP
ei:
	if V != 0 {
		goto ea
	}
	goto bs
d2:
	h9 = m.T0[do].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	if h9 != 0 {
		aP = h9
		goto d4
	}
	ia = m.Env.PyErr_Occurred(m)
	a = m.M
	if ia == 0 {
		goto p
	}
	oK = m.G37
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = Fn7305(m, ia, oL)
	a = m.M
	if oM == 0 {
		goto eg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bm:
	*(*int32)(unsafe.Add(a, uint32(dr))) = h8 + 1
	ds = dr
	goto bn
d3:
	if h5 <= cn {
		goto p
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aw+cn<<2+16)))
	h7 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < h7 {
		ds = dq
		goto bn
	}
	h8 = h7
	dr = dq
	goto bm
eh:
	oQ = m.Env.PyObject_GetAttr(m, d, id)
	a = m.M
	V = oQ
	goto ei
ec:
	oV = m.Env.PyObject_GetItem(m, c, ih)
	a = m.M
	q = oV
	goto ed
ej:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto ek
	}
	is = 0
	dx = W
	dy = q
	dz = bz
	dA = 357
	dB = is
	dC = is
	goto bt
ee:
	ii = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ii {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ii + 1
el:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oW = m.G23
	oX = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[213])))
	if ij == oW {
		goto em
	}
	oY = m.G18
	if ij != oY {
		goto en
	}
em:
	oZ = Fn7456(m, c, ik)
	a = m.M
	bn = oZ
eo:
	if bn != 0 {
		goto ep
	}
	dv = 0
	bB = dv
	bC = q
	bD = bz
	bE = 357
	bF = l0
	bG = dv
	bH = dv
	goto q
en:
	o0 = m.Env.PyObject_GetItem(m, c, ik)
	a = m.M
	bn = o0
	goto eo
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	W = m.Env.PyObject_VectorcallMethod(m, o2, b+24, int32(-2147483646), int32(0))
	a = m.M
	Fn7241(m, l0)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < il {
		goto bv
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = im
	if im != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bv:
	if W != 0 {
		goto ej
	}
	in = 0
	io = q
	ip = 357
	iq = in
	ir = in
	goto ef
ek:
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o3 = m.G23
	o4 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[214])))
	if it == o3 {
		goto eq
	}
	o5 = m.G18
	if it != o5 {
		goto er
	}
eq:
	o6 = Fn7456(m, c, iu)
	a = m.M
	cp = o6
es:
	if cp == 0 {
		iR = bz
		goto bw
	}
	aO = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aO != 0 {
		goto et
	}
	bB = W
	bC = q
	bD = bz
	bE = 357
	bF = u
	bG = 0
	bH = cp
	goto q
er:
	o7 = m.Env.PyObject_GetItem(m, c, iu)
	a = m.M
	cp = o7
	goto es
bw:
	iS = 0
	bB = W
	bC = q
	bD = iR
	bE = 357
	bF = u
	bG = iS
	bH = iS
	goto q
et:
	o8 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(o8))) = cp
	iv = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[215])))
	pb = m.Env.PyDict_SetItem(m, u, pa, aO)
	a = m.M
	if !(iv <= pb) {
		bB = W
		bC = q
		bD = aO
		bE = 357
		bF = u
		bG = 0
		bH = iv
		goto q
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iw {
		goto bx
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ix
	if ix != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bx:
	iy = 0
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[208])))
	pe = m.Env.PyDict_SetItem(m, u, pd, p)
	a = m.M
	if pe < iy {
		iR = iy
		goto bw
	}
	iz = 0
	pf = Fn7499(m, u, z)
	a = m.M
	if !(iz <= pf) {
		dx = W
		dy = q
		dz = iz
		dA = 357
		dB = u
		dC = 0
		goto bt
	}
	pg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ph = m.G32
	if pg == ph {
		goto eu
	}
	pi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iE = pi
	bA = V
	iF = b6
	iG = -2147483646
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iE
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	cr = Fn7264(m, bA, iF, iG, u)
	a = m.M
	pj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn7241(m, pj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iH {
		goto by
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iI
	if iI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
by:
	iJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iJ {
		goto bz
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iK
	if iK != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bz:
	iL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iL {
		goto bA
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iM
	if iM != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bA:
	iN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iN {
		goto bB
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = iO
	if iO != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bB:
	if cr == 0 {
		goto bs
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iP {
		e = z
		f = p
		g = c
		ad = cm
		goto P
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iQ
	if iQ != 0 {
		e = z
		f = p
		g = c
		ad = cm
		goto P
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	e = z
	f = p
	g = c
	ad = cm
	goto P
eu:
	cq = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cq
	dw = *(*int32)(unsafe.Add(a, uint32(V)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iA {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = iA + 1
ew:
	iB = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iB {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = iB + 1
ex:
	iC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iC {
		goto bC
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iD
	if iD != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bC:
	iE = cq
	bA = dw
	iF = b + 24
	iG = 3
	goto ev
d5:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto ey
	}
	pm = m.G8
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	po = m.Env.PyErr_GivenExceptionMatches(m, iY, pn)
	a = m.M
	if po == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ey:
	iZ = Fn7274(m, dD)
	a = m.M
	if iZ == 0 {
		goto aR
	}
	al = iZ
	goto bo
d6:
	ps = m.Env.PyObject_GetAttr(m, al, i0)
	a = m.M
	X = ps
	goto d7
bp:
	goto cO
d9:
	pv = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pw = m.G32
	if pv == pw {
		goto ez
	}
	bK = X
	bo = 0
	jc = -2147483647
	jd = b6
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo
	je = 0
	aQ = Fn7264(m, bK, jd, jc, je)
	a = m.M
	if bo == je {
		goto Z
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jf {
		goto Z
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jg
	if jg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
Z:
	jh = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jh {
		goto bD
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ji
	if ji != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bD:
	jj = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jj {
		goto bE
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jk
	if jk != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bE:
	dG = 0
	if aQ == dG {
		jo = dG
		goto bp
	}
	px = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if px <= dH {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dH + 1
	py = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(py+dH<<2))) = aQ
	cs = 0
aa:
	jn = 0
	if cs == jn {
		av = aP
		goto d1
	}
	bL = dG
	bM = jn
	aR = aP
	bN = aQ
	goto g
ez:
	dE = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < i8 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = i8 + 1
eC:
	i9 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < i9 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = i9 + 1
eD:
	ja = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ja {
		goto bF
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jb
	if jb != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bF:
	bK = dE
	bo = dF
	jc = 2
	jd = b + 24
	goto eA
eB:
	dI = m.Env.PyList_Append(m, p, aQ)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jl {
		cs = dI
		goto aa
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jm
	if jm != 0 {
		cs = dI
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	cs = dI
	goto aa
b1:
	pC = m.Env.PyObject_GetAttr(m, an, jR)
	a = m.M
	ao = pC
	goto b2
b4:
	pH = m.Env.PyObject_GetItem(m, R, jW)
	a = m.M
	ap = pH
	goto b5
ap:
	pM = m.Env.PyObject_GetAttr(m, ao, ap)
	a = m.M
	C = pM
	goto b6
b8:
	pR = m.Env.PyObject_GetItem(m, R, j3)
	a = m.M
	i = pR
	goto b9
i:
	goto cd
ca:
	pW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	pX = m.G23
	if pW != pX {
		goto eE
	}
	pY = *(*int32)(unsafe.Add(a, uint32(i)))
	if pY != 1 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	aq = i
r:
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j8
	p0 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[194])))
	p1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(p1)+64))
	if ka == j8 {
		goto eG
	}
	p2 = m.G1
	p3 = m.Env.Py_EnterRecursiveCall(m, p2+12836)
	a = m.M
	if p3 != 0 {
		goto ab
	}
	dN = m.T0[ka].(func(*base.Module, int32, int32, int32) int32)(m, C, j9, aq)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dN == 0 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dN
	bQ = dN
eI:
	kb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kb {
		goto bG
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kc
	if kc != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bG:
	kd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kd {
		goto bH
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ke
	if ke != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bH:
	kf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kf
	p8 = m.Env.PyDict_SetItem(m, l, br, bQ)
	a = m.M
	if p8 == kf {
		goto eJ
	}
	ay = 0
	goto b
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dL
	pZ = m.G23
	dM = Fn7264(m, pZ, b6, -2147483647, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dM
	if dM == dL {
		goto i
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j6 {
		goto bI
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j7
	if j7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bI:
	aq = dM
	goto r
eF:
	bP = m.Env.PyDict_Copy(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP
	if bP == 0 {
		goto i
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(j4 <= 1073741823) {
		aq = bP
		goto r
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j5
	if j5 != 0 {
		aq = bP
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aq = bP
	goto r
eG:
	dO = m.Env.PyObject_Call(m, C, j9, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dO
	if dO == 0 {
		goto i
	}
	bQ = dO
	goto eI
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ay = C
	goto b
eH:
	p4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p4 != 0 {
		goto ab
	}
	p5 = m.G1
	p6 = m.G28
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	m.Env.PyErr_SetString(m, p7, p5+47128)
	a = m.M
	goto ab
eJ:
	kg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kg {
		r = R
		s = br
		goto G
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kh
	if kh != 0 {
		r = R
		s = br
		goto G
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	r = R
	s = br
	goto G
bL:
	p9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	cz = b
	cA = 0
	d5 = p9
	cB = bW
	cC = bX
	cD = bY
	cE = bZ
	cF = b0
	d6 = bp
	goto ae
}
func Fn7934(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, w, d, i, x, y, j, z, e, k, A, B, l, C, f, n int32
	var D, E, o, F, g, p, G, H, q, I, h, r, J, K, s, c int32
	var L, t, N, O, u, v int32
	b = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if b == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	j = y
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = B
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = *(*int32)(unsafe.Add(a, uint32(C)+16))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		o = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	o = E
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = *(*int32)(unsafe.Add(a, uint32(F)+20))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		q = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	q = H
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = *(*int32)(unsafe.Add(a, uint32(I)+24))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		s = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	s = K
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	L = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < t {
		goto g
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = t + 1
g:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	return c
a:
	Fn7894(m, b)
	a = m.M
	u = 0
	Fn7894(m, u)
	a = m.M
	v = m.G1
	Fn7935(m, v+78730, 522, v+1860)
	a = m.M
	return u
}
func Fn11811(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, il, b, im, c6, in, io, ip, c7, c8, aH, x, c9, da, db, dc int32
	var dd, de, bp, iq, ir, is, it, bq, df, br, dg, iu, bs, iv, bt, iw int32
	var dh, bu, di, dj, bv, dk, dl, bw, k, X, dm, dn, bx, ix, iy, J int32
	var aI, F, iz, iA, do, dp, iB, dq, dr, by, Y, iC, iD, bz, aJ, bA int32
	var bB, aK, aL, bC, bD, aM, bE, iE, ds, dt, aN, iF, aO, du, dv, iG int32
	var dw, dx, bF, aP, dy, iH, dz, dA, bG, dB, dC, dD, dE, dF, bH, dG int32
	var iI, iJ, iK, dH, bI, iL, dI, aQ, iM, dJ, iN, dK, iO, dL, bJ, iP int32
	var iQ, dM, Z, dN, dO, dP, dQ, iR, iS, dR, iT, iU, bK, dS, iV, dT int32
	var iW, iX, iY, dU, bL, iZ, i0, i1, i2, bM, dV, i3, i4, dW, dX, i5 int32
	var i6, dY, i7, dZ, i8, d0, i9, d1, ja, d2, jb, d3, jc, d4, bN, jd int32
	var aR, je, jf, aS, d5, d6, d7, jg, jh, ji, bO, d8, d9, bP, aa, ea int32
	var jj, jk, bQ, eb, jl, ec, K, jm, jn, jo, bR, jp, ed, jq, jr, js int32
	var ee, ef, bS, eg, eh, aT, jt, ju, jv, aU, jw, jx, jy, jz, ei, jA int32
	var jB, jC, jD, ej, jE, jF, jG, jH, jI, ab, jJ, jK, bT, L, ek, jL int32
	var jM, jN, el, em, aV, jO, jP, jQ, jR, aW, jS, jT, jU, aX, jV, jW int32
	var jX, jY, en, jZ, j0, j1, j2, bU, j3, j4, j5, j6, j7, o, j8, j9 int32
	var ka, kb, kc, kd, ke, kf, kg, kh, bV, eo, ep, ki, kj, kk, bW, eq int32
	var er, es, kl, km, ac, kn, et, ko, eu, kp, kq, G, q, ev, bX, ew int32
	var ex, aY, kr, ks, ey, ez, eA, bY, N, eB, eC, eD, kt, ku, kv, eE int32
	var eF, O, kw, eG, kx, ky, P, eH, eI, eJ, kz, kA, kB, eK, eL, eM int32
	var bZ, eN, kC, kD, kE, kF, b0, eO, kG, kH, kI, kJ, b1, kK, kL, kM int32
	var f, b2, ad, kN, kO, kP, kQ, b3, kR, kS, kT, b4, eP, kU, kV, kW int32
	var eQ, eR, kX, kY, eS, eT, b5, eU, eV, aZ, ae, kZ, k0, k1, k2, b6 int32
	var k3, k4, k5, b7, eW, k6, k7, k8, eX, eY, k9, la, eZ, e0, b8, e1 int32
	var e2, a0, af, lb, lc, ld, le, b9, lf, lg, lh, ca, e3, li, lj, lk int32
	var e4, e5, ll, lm, e6, e7, cb, e8, e9, fa, cc, fb, j, cd, ln, lo int32
	var lp, lq, a1, ag, lr, ls, lt, lu, r, lv, ce, fc, cf, fd, fe, lw int32
	var lx, ly, ff, lz, lA, fg, fh, fi, fj, a2, ah, lB, lC, lD, lE, y int32
	var fk, lF, lG, lH, lI, fl, lJ, lK, fm, fn, fo, fp, a3, ai, lL, lM int32
	var lN, lO, s, fq, lP, lQ, cg, fr, lR, lS, lT, fs, lU, lV, ft, fu int32
	var fv, fw, a4, aj, lW, lX, lY, lZ, t, fx, l1, l2, ch, fy, l3, l4 int32
	var l5, fz, l6, l7, fA, fB, fC, fD, a5, ak, l8, l9, ma, mb, u, fE int32
	var mc, md, ci, fF, me, mf, mg, fG, mh, mi, fH, fI, fJ, fK, a6, al int32
	var mj, mk, ml, mm, v, fL, mn, mo, cj, fM, mp, mq, mr, fN, ms, mt int32
	var fO, fP, fQ, fR, a7, am, mu, mv, mw, mx, w, fS, my, mz, ck, fT int32
	var mA, mB, mC, fU, mD, mE, fV, fW, fX, fY, fZ, an, mF, mG, mH, mI int32
	var H, mJ, f0, f1, f2, mK, mL, mM, f3, f4, mN, mO, f5, f6, cl, f7 int32
	var f8, f9, ga, mP, mQ, cm, mR, gb, ao, gc, mS, mT, mU, mV, cn, gd int32
	var ge, gf, gg, gh, ap, co, mW, mX, mY, mZ, z, gi, m0, m1, cp, gj int32
	var cq, gk, m2, m3, m4, gl, gm, A, gn, gp, m5, m6, m7, m8, cr, aq int32
	var m9, na, nb, nc, cs, nd, ne, ar, ct, gq, nf, ng, nh, ni, cu, gr int32
	var gs, a8, as, nj, nk, nl, nm, cv, nn, no, gt, cw, gu, np, gv, gw int32
	var gx, nq, nr, ns, cx, gy, gz, a9, at, nt, nu, nv, nw, cy, nx, ny int32
	var gA, cz, gB, nz, gC, gD, gE, nA, nB, nC, cA, gF, gG, ba, au, nD int32
	var nE, nF, nG, cB, nH, nI, gH, cC, gI, nJ, gJ, gK, gL, nK, nL, nM int32
	var cD, gM, gN, bb, av, nN, nO, nP, nQ, cE, nR, nS, gO, cF, gP, nT int32
	var gQ, gR, gS, nU, nV, nW, cG, gT, gU, bc, aw, nX, nY, nZ, n0, cH int32
	var n1, gV, gW, n2, n3, n4, n5, cI, gX, gY, bd, ax, n6, n7, n8, n9 int32
	var cJ, oa, gZ, g0, g1, ob, oc, od, oe, cK, g2, g3, cL, of, og, Q int32
	var oh, cM, g4, g5, g6, be, g7, g8, bf, ay, oi, oj, ok, ol, cN, om int32
	var g9, ha, on, oo, op, oq, cO, hb, hc, bg, az, or, os, ot, ou, cP int32
	var ov, ow, hd, cQ, he, ox, hf, hg, hh, oy, oz, oA, cR, hi, hj, hk int32
	var oB, oC, cS, hl, bh, oD, oE, hm, cT, hn, ho, cU, oF, oG, cV, bi int32
	var hp, hq, hr, oH, oI, oJ, cW, hs, ht, cX, oK, oL, R, oM, cY, hu int32
	var hv, hw, hx, cZ, hy, oN, oO, oP, c0, hz, hA, aA, oQ, oR, S, hB int32
	var oS, oT, aB, hC, hD, aC, oU, oV, oW, hE, hF, bj, hG, hH, T, oX int32
	var oY, B, aD, aE, oZ, hI, o0, hJ, o1, o2, I, hK, hL, o3, o4, U int32
	var V, hM, hN, W, hO, hP, o5, hQ, hR, hS, hT, hU, bk, hV, hW, c1 int32
	var hX, hY, hZ, o6, o7, o8, c2, h0, h1, h2, p, h3, o9, pa, pb, c3 int32
	var h4, h5, h6, C, l, n, c, d, e, bl, h7, h8, g, h, i, bm int32
	var h9, ia, D, aF, aG, bn, ib, ic, id, ie, pc, ig, pd, pe, c4, ih int32
	var bo, pf, ii, ij, pg, ph, pi, pj, pk, pl, ik, c5 int32
	var pm, pn, po, pp int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iu, kR, k3, lf, lv, lF, lP, l1, mc, mn, my, mJ, mR, m0, nd, nn
	_, _, _, _, _, _, _ = nx, nH, nR, n1, oa, om, ov
	E = 0
	il = m.G0
	b = il - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	im = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[216])))
	if c6 == E {
		goto at
	}
	if c6 == l0 {
		c5 = E
		goto m
	}
	in = m.G1
	io = m.G6
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	m.Env.PyErr_SetString(m, ip, in+94137)
	a = m.M
	c5 = -1
m:
	m.G0 = b + 272
	return c5
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c7 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c7 + 1
au:
	c8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[216]))) = l0
	aH = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[217]))) = aH
	x = 1
	if aH == 0 {
		C = x
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = c9 + 1
av:
	da = m.G1
	db = m.Env.PyImport_AddModuleRef(m, da+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[218]))) = db
	if db == 0 {
		C = x
		goto e
	}
	dc = m.G1
	dd = m.Env.PyImport_AddModuleRef(m, dc+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[219]))) = dd
	if dd == 0 {
		C = x
		goto e
	}
	de = 0
	bp = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[216])))
	ir = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[218])))
	is = m.Env.PyObject_SetAttrString(m, iq, bp+79331, ir)
	a = m.M
	if is < de {
		l = de
		n = x
		goto c
	}
	it = m.G7
	bq = *(*int32)(unsafe.Add(a, uint32(it)))
	if bq&-65536 == 51314688 {
		goto n
	}
	df = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bq) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bq)>>(uint(df)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br + 23316
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = br + 50919
	dg = b + 64
	iu = m.Env.PyOS_snprintf(m, dg, int32(200), br+70480, b+df)
	a = m.M
	bs = 0
	iv = m.Env.PyErr_WarnEx(m, bs, dg, int32(1))
	a = m.M
	if bs <= iv {
		goto n
	}
	l = bs
	n = 1
c:
	c = l
	d = n
	e = 0
a:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bl == 0 {
		g = c
		h = d
		i = e
		goto b
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < h7 {
		g = c
		h = d
		i = e
		goto b
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = h8
	if h8 != 0 {
		g = c
		h = d
		i = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	g = c
	h = d
	i = e
b:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bm == 0 {
		D = g
		aF = h
		aG = i
		goto g
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < h9 {
		D = g
		aF = h
		aG = i
		goto g
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ia
	if ia != 0 {
		D = g
		aF = h
		aG = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	D = g
	aF = h
	aG = i
g:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bn == 0 {
		goto i
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ib {
		goto i
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ic
	if ic != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
i:
	if D == 0 {
		goto j
	}
	id = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < id {
		goto j
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ie
	if ie != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	pc = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[216])))
	if ig == 0 {
		goto aw
	}
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[217])))
	if aG^1|base.B2i32(pe == 0) != 0 {
		bo = ig
		goto ax
	}
	c4 = m.G1
	Fn11824(m, c4+23311, aF, c4+2174)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[216])))
	if ih == 0 {
		goto f
	}
	bo = ih
ax:
	pf = m.G1
	*(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[216]))) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ii {
		goto f
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ij
	if ij != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
f:
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[216])))
	if pl != 0 {
		goto ay
	}
	ik = -1
az:
	c5 = ik
	goto m
e:
	l = 0
	n = C
	goto c
n:
	bt = 0
	iw = m.G1
	dh = m.Env.PyTuple_New(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[220]))) = dh
	if dh == bt {
		l = bt
		n = x
		goto c
	}
	bu = 0
	di = m.G1
	dj = m.Env.PyBytes_FromStringAndSize(m, di+99017, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[221]))) = dj
	if dj == bu {
		l = bu
		n = x
		goto c
	}
	bv = 0
	dk = m.G1
	dl = m.Env.PyUnicode_FromStringAndSize(m, dk+99017, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[222]))) = dl
	if dl == bv {
		l = bv
		n = x
		goto c
	}
	bw = 0
	k = m.Env.PyBytes_FromStringAndSize(m, bw, int32(9389))
	a = m.M
	if k == bw {
		l = bw
		n = x
		goto c
	}
	X = k + 16
	dm = 0
	dn = dm
	bx = dm
aA:
	ix = m.G1
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(ix+666480+bx))))
	J = dn
	aI = iy | 65280
	F = bx + 1
aB:
	if aI&1 == 0 {
		goto aC
	}
	iz = m.G1
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(iz+666480+F))))
	*(*uint8)(unsafe.Add(a, uint32(X+J))) = uint8(iA)
	do = 1
	aK = J + do
	aL = F + do
aD:
	if 9389 <= uint32(aK) {
		goto aE
	}
	if aI&512 == 0 {
		dn = aK
		bx = aL
		goto aA
	}
	J = aK
	aI = int32(uint32(aI) >> 1)
	F = aL
	goto aB
aE:
	if aL != 5424 {
		goto aF
	}
	bC = 0
	bD = bC
	aM = bC
	bE = bC
aG:
	iE = m.G1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(iE+663936+aM))))
	dt = 0
	aN = m.Env.PyUnicode_DecodeUTF8(m, X+bD, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	if aN == dt {
		aO = aN
		goto o
	}
	if uint32(bE) < 437 {
		aO = aN
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aO = iF
o:
	if aO != 0 {
		goto aH
	}
	du = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < du {
		goto p
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dv
	if dv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	l = 0
	n = 1
	goto c
aC:
	dp = F + 2
	iB = m.G1
	dq = iB + 666480 + F
	dr = int32(*(*int8)(unsafe.Add(a, uint32(dq))))
	by = dr & 255
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(dq+1))))
	if dr <= -1 {
		goto aI
	}
	bz = dp
	aJ = Y
	bA = by
q:
	bB = aJ + 3
	if bB == 0 {
		goto aJ
	}
	base.MemoryCopy(m, X+J, X+(J-(bA+aJ))+-3, bB)
aJ:
	aK = bB + J
	aL = bz
	goto aD
aI:
	if !(base.I32_extend8_s(Y) < 0) {
		bz = dp
		aJ = Y & 31
		bA = Y<<2&384 + by
		goto q
	}
	iC = m.G1
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(iC+666480+F+2))))
	bz = F + 3
	aJ = iD
	bA = Y<<7&16256 + by
	goto q
r:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	C = h6
	goto e
aF:
	o9 = m.G1
	pa = m.G6
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	m.Env.PyErr_SetString(m, pb, o9+69012)
	a = m.M
	c3 = 1
	h4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h4 {
		l = 0
		n = c3
		goto c
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h5
	if h5 != 0 {
		l = 0
		n = c3
		goto c
	}
	h6 = c3
	goto r
aK:
	bF = dw
	aP = -96
aL:
	dy = m.G1
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(dy+666384+aP+96))))
	dz = iH & 2047
	dA = m.Env.PyBytes_FromStringAndSize(m, X+bF, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy+1001428+aP+2796))) = dA
	if dA != 0 {
		goto aM
	}
	bG = 1
	dB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dB {
		l = 0
		n = bG
		goto c
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dC
	if dC != 0 {
		l = 0
		n = bG
		goto c
	}
	h6 = bG
	goto r
aH:
	iG = m.G1
	*(*int32)(unsafe.Add(a, uint32(iG+1001428+aM+260))) = aO
	dw = bD + ds
	dx = bE + 1
	if dx != 610 {
		bD = dw
		aM = aM + 4
		bE = dx
		goto aG
	}
	goto aK
aN:
	dE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dE {
		goto s
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dF
	if dF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	bH = 260
aO:
	dG = 1
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI+1001428+bH)))
	iK = m.Env.PyObject_Hash(m, iJ)
	a = m.M
	if iK == -1 {
		C = dG
		goto e
	}
	dH = bH + 4
	if dH != 2796 {
		bH = dH
		goto aO
	}
	bI = 0
	iL = m.G1
	dI = m.Env.PyLong_FromLong(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[223]))) = dI
	if dI == bI {
		l = bI
		n = dG
		goto c
	}
	aQ = 1
	iM = m.G1
	dJ = m.Env.PyLong_FromLong(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[224]))) = dJ
	if dJ == 0 {
		C = aQ
		goto e
	}
	iN = m.G1
	dK = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[225]))) = dK
	if dK == 0 {
		C = aQ
		goto e
	}
	iO = m.G1
	dL = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[226]))) = dL
	if dL == 0 {
		C = aQ
		goto e
	}
	bJ = 0
	iP = m.Env.PyErr_Occurred(m)
	a = m.M
	if iP != 0 {
		p = bJ
		goto d
	}
	iQ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = iQ
	dM = 1
	Z = m.Env.PyTuple_Pack(m, dM, b)
	a = m.M
	if Z == 0 {
		goto aP
	}
	dN = m.G1
	dO = Fn11812(m, 0, dN+870240, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[227]))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dP {
		dR = dO
		goto aQ
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dQ
	if dQ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[227])))
	dR = iS
aQ:
	if dR != 0 {
		goto t
	}
aP:
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT == 0 {
		goto t
	}
	c = bJ
	d = dM
	e = 1
	goto a
aM:
	dD = aP + 4
	if dD != 0 {
		bF = bF + dz
		aP = dD
		goto aL
	}
	goto aN
d:
	h3 = 1
	c = p
	d = h3
	e = h3
	goto a
t:
	iU = m.Env.PyErr_Occurred(m)
	a = m.M
	if iU != 0 {
		p = bJ
		goto d
	}
	bK = m.G1
	dS = 0
	iV = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[227])))
	dT = Fn11812(m, iV, bK+870328, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[228]))) = dT
	if dT != 0 {
		goto aS
	}
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW != 0 {
		p = dS
		goto d
	}
aS:
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[229])))
	if iY == 0 {
		goto aT
	}
	dU = 0
	bL = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[216])))
	i0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[230])))
	i1 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[231])))
	i2 = m.Env.PyObject_SetAttr(m, iZ, i0, i1)
	a = m.M
	if i2 < dU {
		p = dU
		goto d
	}
aT:
	bM = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bM == 0 {
		dV = 1
		c = 0
		d = dV
		e = dV
		goto a
	}
	i3 = m.G1
	i4 = m.Env.PyDict_GetItemString(m, bM, i3+23316)
	a = m.M
	if i4 != 0 {
		goto aU
	}
	dW = 0
	dX = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[216])))
	i6 = m.Env.PyDict_SetItemString(m, bM, dX+23316, i5)
	a = m.M
	if i6 < dW {
		p = dW
		goto d
	}
aU:
	dY = 0
	i7 = Fn11813(m)
	a = m.M
	if i7 < dY {
		p = dY
		goto d
	}
	dZ = 0
	i8 = Fn11814(m)
	a = m.M
	if i8 < dZ {
		p = dZ
		goto d
	}
	d0 = 0
	i9 = Fn11815(m)
	a = m.M
	if i9 < d0 {
		p = d0
		goto d
	}
	d1 = 0
	ja = Fn11816(m)
	a = m.M
	if ja < d1 {
		p = d1
		goto d
	}
	d2 = 0
	jb = Fn11817(m)
	a = m.M
	if jb < d2 {
		p = d2
		goto d
	}
	d3 = 0
	jc = Fn11818(m)
	a = m.M
	if jc < d3 {
		p = d3
		goto d
	}
	d4 = 0
	bN = 1
	jd = Fn11819(m)
	a = m.M
	if !(d4 <= jd) {
		c = d4
		d = 1
		e = bN
		goto a
	}
	aR = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[232])))
	aS = Fn11820(m, jf, aR, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	d5 = 26
	if aS == aR {
		c = aR
		d = d5
		e = bN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	d6 = 0
	d7 = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[217])))
	jh = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[232])))
	ji = m.Env.PyDict_SetItem(m, jg, jh, aS)
	a = m.M
	if ji < d6 {
		c = d6
		d = d5
		e = bN
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d8 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < d8 {
		goto u
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = d9
	if d9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
u:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11821(m, aa, b+60, b+52, b+48)
	a = m.M
	ea = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[234])))
	bQ = Fn11820(m, jk, b+64, 1)
	a = m.M
	if bQ == bP {
		bR = bP
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ
	eb = 0
	jl = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[233])))
	K = Fn11822(m, bQ, ec)
	a = m.M
	if K == eb {
		bR = eb
		goto v
	}
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[217])))
	jo = m.Env.PyDict_SetItem(m, jn, ec, K)
	a = m.M
	if 0 <= jo {
		goto aV
	}
	bR = K
v:
	jp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11810(m, jp)
	a = m.M
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ed
	Fn11810(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ed
	jq = m.G3
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = Fn11823(m, aa, jr)
	a = m.M
	if js != 0 {
		goto aW
	}
	ei = 29
aX:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11826(m, aa, jA, jB, jC)
	a = m.M
	h2 = ei
aY:
	c = 0
	d = h2
	e = 1
	goto a
w:
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11821(m, ab, b+48, b+52, b+60)
	a = m.M
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[235])))
	bT = 0
	L = Fn11820(m, jK, bT, bT)
	a = m.M
	if L == bT {
		goto x
	}
	ek = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[217])))
	jM = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[236])))
	jN = m.Env.PyDict_SetItem(m, jL, jM, L)
	a = m.M
	if jN < 0 {
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < el {
		goto y
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = em
	if em != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	jO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11810(m, jO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	jP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11810(m, jP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11810(m, jQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
aZ:
	o = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ka
	pm = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = pm
	kb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ke
	pn = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = base.I64_rotl(pn, int64(32))
	kf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kh
	bV = Fn11827(m, b+64, 14)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV
	if bV != 0 {
		goto a0
	}
	g = 0
	h = 38
	i = 1
	goto b
a1:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11810(m, jD)
	a = m.M
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ej
	jE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11810(m, jE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ej
	jF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11810(m, jF)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11826(m, aa, jG, jH, jI)
	a = m.M
	goto w
aW:
	aU = m.G1
	Fn11824(m, aU+23316, 29, aU+2174)
	a = m.M
	Fn11825(m, aa, b+56, b+44, b+40)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[217])))
	jx = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[233])))
	jy = m.G5
	jz = m.Env.PyDict_SetItem(m, jw, jx, jy)
	a = m.M
	if 0 <= jz {
		goto a1
	}
	ei = 31
	goto aX
aV:
	ee = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ee {
		goto z
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ef
	if ef != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eg = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eg {
		goto A
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = eh
	if eh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
A:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	jt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11810(m, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	ju = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11810(m, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	jv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11810(m, jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	goto w
x:
	jR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11810(m, jR)
	a = m.M
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	Fn11810(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW
	Fn11810(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	jS = m.G3
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = Fn11823(m, ab, jT)
	a = m.M
	if jU != 0 {
		goto a2
	}
	en = 34
a3:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11826(m, ab, jZ, j0, j1)
	a = m.M
	h2 = en
	goto aY
a4:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11810(m, j2)
	a = m.M
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bU
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11810(m, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bU
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11810(m, j4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bU
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11826(m, ab, j5, j6, j7)
	a = m.M
	goto aZ
a2:
	aX = m.G1
	Fn11824(m, aX+23316, 34, aX+2174)
	a = m.M
	Fn11825(m, ab, b+40, b+44, b+56)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[217])))
	jW = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[236])))
	jX = m.G5
	jY = m.Env.PyDict_SetItem(m, jV, jW, jX)
	a = m.M
	if 0 <= jY {
		goto a4
	}
	en = 36
	goto a3
a0:
	eo = 0
	ep = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[217])))
	kj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[249])))
	kk = m.Env.PyDict_SetItem(m, ki, kj, bV)
	a = m.M
	if !(eo <= kk) {
		c = eo
		d = 38
		e = 1
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eq {
		goto B
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = er
	if er != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
B:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = es
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[232])))
	ac = Fn11828(m, km)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ac == 0 {
		g = es
		h = 45
		i = 1
		goto b
	}
	kn = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[250])))
	ko = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if eu == 0 {
		goto a5
	}
	kp = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, ac, et)
	a = m.M
	G = kp
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	q = 1
	ev = 45
	if G != 0 {
		goto a7
	}
	c = 0
	d = ev
	e = q
	goto a
a5:
	kq = m.Env.PyObject_GetAttr(m, ac, et)
	a = m.M
	G = kq
	goto a6
a7:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ew = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ew {
		goto C
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ex
	if ex != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
C:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[251])))
	ey = Fn11829(m, G, ks)
	a = m.M
	if ey < aY {
		c = aY
		d = ev
		e = q
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ez {
		goto D
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eA
	if eA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	if ey == 0 {
		goto a8
	}
	bY = 0
	N = m.Env.PyList_New(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	eB = 49
	if N == bY {
		c = bY
		d = eB
		e = q
		goto a
	}
	eC = 0
	eD = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[217])))
	ku = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[237])))
	kv = m.Env.PyDict_SetItem(m, kt, ku, N)
	a = m.M
	if kv < eC {
		c = eC
		d = eB
		e = q
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eE {
		goto h
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eF
	if eF == 0 {
		eM = N
		goto E
	}
h:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bZ
	eN = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[217])))
	kD = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[238])))
	kE = m.G34
	kF = m.Env.PyDict_SetItem(m, kC, kD, kE)
	a = m.M
	if bZ <= kF {
		goto a9
	}
	c = bZ
	d = 63
	e = q
	goto a
E:
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
	goto h
a8:
	O = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kw
	po = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = po
	eG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eG
	kx = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ky
	pp = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = base.I64_rotl(pp, int64(32))
	P = Fn11827(m, b+64, 9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	eH = 51
	if P == 0 {
		c = aY
		d = eH
		e = q
		goto a
	}
	eI = 0
	eJ = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[217])))
	kA = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[237])))
	kB = m.Env.PyDict_SetItem(m, kz, kA, P)
	a = m.M
	if kB < eI {
		c = eI
		d = eH
		e = q
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eK {
		goto h
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eL
	if eL != 0 {
		goto h
	}
	eM = P
	goto E
a9:
	b0 = 0
	eO = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[217])))
	kH = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[258])))
	kI = m.G5
	kJ = m.Env.PyDict_SetItem(m, kG, kH, kI)
	a = m.M
	if !(b0 <= kJ) {
		c = b0
		d = 64
		e = q
		goto a
	}
	b1 = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[239])))
	kL = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[259])))
	kM = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[260])))
	f = Fn11830(m, kK, kL, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		c = b0
		d = 67
		e = q
		goto a
	}
	b2 = 0
	ad = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[261])))
	kO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[259])))
	kP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[217])))
	kQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[262])))
	b3 = Fn11831(m, ad+869904, b2, kN, b2, kO, kP, kQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	if b3 == 0 {
		g = b2
		h = 75
		i = 1
		goto b
	}
	kR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b4 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(kT)+64)) = b4
	eP = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eP {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eP + 1
ba:
	kU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kV = m.G23
	kW = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[264])))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if kU != kV {
		goto bb
	}
	kX = m.Env.PyDict_SetItem(m, f, eQ, eR)
	a = m.M
	eS = kX
bc:
	eT = 0
	if eT <= eS {
		goto bd
	}
	c = eT
	d = 75
	e = 1
	goto a
bb:
	kY = m.Env.PyObject_SetItem(m, f, eQ, eR)
	a = m.M
	eS = kY
	goto bc
bd:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eU {
		goto F
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = eV
	if eV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
F:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	ae = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[265])))
	k0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[259])))
	k1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[217])))
	k2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[266])))
	b6 = Fn11831(m, ae+869920, aZ, kZ, aZ, k0, k1, k2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b6
	if b6 == 0 {
		g = aZ
		h = 89
		i = 1
		goto b
	}
	k3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b7 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(k5)+64)) = b7
	eW = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eW {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = eW + 1
be:
	k6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k7 = m.G23
	k8 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[241])))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k6 != k7 {
		goto bf
	}
	k9 = m.Env.PyDict_SetItem(m, f, eX, eY)
	a = m.M
	eZ = k9
bg:
	e0 = 0
	if e0 <= eZ {
		goto bh
	}
	c = e0
	d = 89
	e = 1
	goto a
bf:
	la = m.Env.PyObject_SetItem(m, f, eX, eY)
	a = m.M
	eZ = la
	goto bg
bh:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e1 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e1 {
		goto G
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = e2
	if e2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
G:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	af = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[268])))
	lc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[259])))
	ld = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[217])))
	le = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[269])))
	b9 = Fn11831(m, af+869936, a0, lb, a0, lc, ld, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b9
	if b9 == 0 {
		g = a0
		h = 120
		i = 1
		goto b
	}
	lf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ca = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(lh)+64)) = ca
	e3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < e3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = e3 + 1
bi:
	li = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lj = m.G23
	lk = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[270])))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if li != lj {
		goto bj
	}
	ll = m.Env.PyDict_SetItem(m, f, e4, e5)
	a = m.M
	e6 = ll
bk:
	e7 = 0
	if e7 <= e6 {
		goto bl
	}
	c = e7
	d = 120
	e = 1
	goto a
bj:
	lm = m.Env.PyObject_SetItem(m, f, e4, e5)
	a = m.M
	e6 = lm
	goto bk
bl:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e8 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < e8 {
		goto H
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = e9
	if e9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
H:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fa
	cc = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cc
	if cc == 0 {
		g = fa
		h = 176
		i = 1
		goto b
	}
	fb = 0
	j = 1
	cd = 176
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[271])))
	lp = m.G33
	lq = m.Env.PyDict_SetItem(m, cc, lo, lp)
	a = m.M
	if lq < fb {
		c = fb
		d = cd
		e = j
		goto a
	}
	a1 = 0
	ag = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[272])))
	ls = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[259])))
	lt = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[217])))
	lu = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[273])))
	r = Fn11831(m, ag+869952, a1, lr, a1, ls, lt, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if r == a1 {
		c = a1
		d = cd
		e = j
		goto a
	}
	lv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = ce
	fc = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fc {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fc + 1
	cf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fd = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fd {
		goto k
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = fe
	if fe != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	lw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lx = m.G23
	ly = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[245])))
	if lw != lx {
		goto bm
	}
	lz = m.Env.PyDict_SetItem(m, f, ff, r)
	a = m.M
	fg = lz
bn:
	fh = 0
	if fg < fh {
		c = fh
		d = cd
		e = j
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fi {
		goto I
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fj
	if fj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	a2 = 0
	ah = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[274])))
	lC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[259])))
	lD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[217])))
	lE = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[275])))
	y = Fn11831(m, ah+869968, a2, lB, a2, lC, lD, lE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	fk = 188
	if y == a2 {
		c = a2
		d = fk
		e = j
		goto a
	}
	lF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lH = m.G23
	lI = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[276])))
	if lG != lH {
		goto bo
	}
	lJ = m.Env.PyDict_SetItem(m, f, fl, y)
	a = m.M
	fm = lJ
bp:
	fn = 0
	if fm < fn {
		c = fn
		d = fk
		e = j
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fo {
		goto J
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fp
	if fp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	a3 = 0
	ai = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[277])))
	lM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[259])))
	lN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[217])))
	lO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[278])))
	s = Fn11831(m, ai+869984, a3, lL, a3, lM, lN, lO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	fq = 210
	if s == a3 {
		c = a3
		d = fq
		e = j
		goto a
	}
	lP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	lQ = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = cg
	fr = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fr {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fr + 1
bq:
	lR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lS = m.G23
	lT = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[240])))
	if lR != lS {
		goto br
	}
	lU = m.Env.PyDict_SetItem(m, f, fs, s)
	a = m.M
	ft = lU
bs:
	fu = 0
	if ft < fu {
		c = fu
		d = fq
		e = j
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fv {
		goto K
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fw
	if fw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	a4 = 0
	aj = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[279])))
	lX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[259])))
	lY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[217])))
	lZ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[280])))
	t = Fn11831(m, aj+870000, a4, lW, a4, lX, lY, lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	fx = 229
	if t == a4 {
		c = a4
		d = fx
		e = j
		goto a
	}
	l1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	l2 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = ch
	fy = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fy {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fy + 1
bt:
	l3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l4 = m.G23
	l5 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[281])))
	if l3 != l4 {
		goto bu
	}
	l6 = m.Env.PyDict_SetItem(m, f, fz, t)
	a = m.M
	fA = l6
bv:
	fB = 0
	if fA < fB {
		c = fB
		d = fx
		e = j
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fC {
		goto L
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fD
	if fD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	a5 = 0
	ak = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[282])))
	l9 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[259])))
	ma = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[217])))
	mb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[283])))
	u = Fn11831(m, ak+870016, a5, l8, a5, l9, ma, mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	fE = 247
	if u == a5 {
		c = a5
		d = fE
		e = j
		goto a
	}
	mc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	md = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = ci
	fF = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fF {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fF + 1
bw:
	me = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mf = m.G23
	mg = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[284])))
	if me != mf {
		goto bx
	}
	mh = m.Env.PyDict_SetItem(m, f, fG, u)
	a = m.M
	fH = mh
by:
	fI = 0
	if fH < fI {
		c = fI
		d = fE
		e = j
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fJ {
		goto M
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fK
	if fK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	a6 = 0
	al = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[285])))
	mk = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[259])))
	ml = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[217])))
	mm = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[286])))
	v = Fn11831(m, al+870032, a6, mj, a6, mk, ml, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	fL = 258
	if v == a6 {
		c = a6
		d = fL
		e = j
		goto a
	}
	mn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	mo = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = cj
	fM = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fM + 1
bz:
	mp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mq = m.G23
	mr = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[287])))
	if mp != mq {
		goto bA
	}
	ms = m.Env.PyDict_SetItem(m, f, fN, v)
	a = m.M
	fO = ms
bB:
	fP = 0
	if fO < fP {
		c = fP
		d = fL
		e = j
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fQ {
		goto N
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fR
	if fR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	a7 = 0
	am = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[288])))
	mv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[259])))
	mw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[217])))
	mx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[289])))
	w = Fn11831(m, am+870048, a7, mu, a7, mv, mw, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	fS = 278
	if w == a7 {
		c = a7
		d = fS
		e = j
		goto a
	}
	my = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	mz = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = ck
	fT = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fT {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fT + 1
bC:
	mA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mB = m.G23
	mC = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[290])))
	if mA != mB {
		goto bD
	}
	mD = m.Env.PyDict_SetItem(m, f, fU, w)
	a = m.M
	fV = mD
bE:
	fW = 0
	if fV < fW {
		c = fW
		d = fS
		e = j
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fX {
		goto O
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fY
	if fY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	fZ = 0
	an = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[291])))
	mG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[259])))
	mH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[217])))
	mI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[292])))
	H = Fn11831(m, an+870064, 2, mF, fZ, mG, mH, mI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	if H != 0 {
		goto bF
	}
	c = fZ
	d = 300
	e = j
	goto a
bm:
	lA = m.Env.PyObject_SetItem(m, f, ff, r)
	a = m.M
	fg = lA
	goto bn
bo:
	lK = m.Env.PyObject_SetItem(m, f, fl, y)
	a = m.M
	fm = lK
	goto bp
br:
	lV = m.Env.PyObject_SetItem(m, f, fs, s)
	a = m.M
	ft = lV
	goto bs
bu:
	l7 = m.Env.PyObject_SetItem(m, f, fz, t)
	a = m.M
	fA = l7
	goto bv
bx:
	mi = m.Env.PyObject_SetItem(m, f, fG, u)
	a = m.M
	fH = mi
	goto by
bA:
	mt = m.Env.PyObject_SetItem(m, f, fN, v)
	a = m.M
	fO = mt
	goto bB
bD:
	mE = m.Env.PyObject_SetItem(m, f, fU, w)
	a = m.M
	fV = mE
	goto bE
bF:
	mJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	f0 = Fn11832(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f0
	if f0 == 0 {
		g = 0
		h = 300
		i = 1
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f1 {
		goto P
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f2
	if f2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	mK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mL = m.G23
	mM = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[293])))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if mK != mL {
		goto bG
	}
	mN = m.Env.PyDict_SetItem(m, f, f3, f4)
	a = m.M
	f5 = mN
bH:
	f6 = 0
	if f6 <= f5 {
		goto bI
	}
	c = f6
	d = 300
	e = 1
	goto a
bG:
	mO = m.Env.PyObject_SetItem(m, f, f3, f4)
	a = m.M
	f5 = mO
	goto bH
bI:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f7 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < f7 {
		goto Q
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = f8
	if f8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
Q:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f9
	ga = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[239])))
	mQ = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[220])))
	cm = Fn11833(m, mP, mQ, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	if cm == 0 {
		g = f9
		h = 67
		i = 1
		goto b
	}
	mR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	gb = 0
	ao = 1
	gc = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[217])))
	mT = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[239])))
	mU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mV = m.Env.PyDict_SetItem(m, mS, mT, mU)
	a = m.M
	if !(gb <= mV) {
		c = gb
		d = 67
		e = ao
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gd = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gd {
		goto R
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ge
	if ge != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
R:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gg {
		goto S
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gh
	if gh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	ap = m.G1
	co = 0
	mW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[270])))
	mX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[259])))
	mY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[217])))
	mZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[294])))
	z = Fn11831(m, ap+870080, co, mW, co, mX, mY, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	gi = 330
	if z == co {
		c = gf
		d = gi
		e = ao
		goto a
	}
	m0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	m1 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = cp
	gj = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gj {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gj + 1
bJ:
	cq = 0
	gk = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[217])))
	m3 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[270])))
	m4 = m.Env.PyDict_SetItem(m, m2, m3, z)
	a = m.M
	if m4 < cq {
		c = cq
		d = gi
		e = ao
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gl {
		goto T
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gm
	if gm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	A = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	gn = 353
	if A == 0 {
		c = cq
		d = gn
		e = ao
		goto a
	}
	gp = 0
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[271])))
	m7 = m.G33
	m8 = m.Env.PyDict_SetItem(m, A, m6, m7)
	a = m.M
	if m8 < gp {
		c = gp
		d = gn
		e = ao
		goto a
	}
	cr = 0
	aq = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[245])))
	na = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[259])))
	nb = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[217])))
	nc = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[295])))
	cs = Fn11831(m, aq+870096, cr, m9, cr, na, nb, nc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cs
	if cs == 0 {
		g = cr
		h = 353
		i = 1
		goto b
	}
	nd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	ne = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(ne)+68)) = A
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ar + 1
	if ar == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	gq = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[217])))
	ng = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[245])))
	nh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ni = m.Env.PyDict_SetItem(m, nf, ng, nh)
	a = m.M
	if !(ct <= ni) {
		c = ct
		d = 353
		e = 1
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gr = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < gr {
		goto U
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = gs
	if gs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
U:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a8
	as = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[240])))
	nk = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[259])))
	nl = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[217])))
	nm = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[296])))
	cv = Fn11831(m, as+870112, a8, nj, a8, nk, nl, nm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cv
	if cv == 0 {
		g = a8
		h = 363
		i = 1
		goto b
	}
	nn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	no = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cw = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(gt)+64)) = cw
	gu = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < gu {
		gv = gt
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = gu + 1
	np = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gv = np
bK:
	gw = 0
	gx = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[217])))
	nr = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[240])))
	ns = m.Env.PyDict_SetItem(m, nq, nr, gv)
	a = m.M
	if !(gw <= ns) {
		c = gw
		d = 363
		e = 1
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gy {
		goto V
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = gz
	if gz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
V:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	at = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[281])))
	nu = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[259])))
	nv = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[217])))
	nw = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[297])))
	cy = Fn11831(m, at+870128, a9, nt, a9, nu, nv, nw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cy
	if cy == 0 {
		g = a9
		h = 380
		i = 1
		goto b
	}
	nx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	ny = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(gA)+64)) = cz
	gB = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gB {
		gC = gA
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = gB + 1
	nz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gC = nz
bL:
	gD = 0
	gE = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[217])))
	nB = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[281])))
	nC = m.Env.PyDict_SetItem(m, nA, nB, gC)
	a = m.M
	if !(gD <= nC) {
		c = gD
		d = 380
		e = 1
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gF = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gF {
		goto W
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = gG
	if gG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
W:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	au = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[241])))
	nE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[259])))
	nF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[217])))
	nG = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[298])))
	cB = Fn11831(m, au+870144, ba, nD, ba, nE, nF, nG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cB
	if cB == 0 {
		g = ba
		h = 396
		i = 1
		goto b
	}
	nH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	nI = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cC = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(gH)+64)) = cC
	gI = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gI {
		gJ = gH
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gI + 1
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gJ = nJ
bM:
	gK = 0
	gL = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[217])))
	nL = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[241])))
	nM = m.Env.PyDict_SetItem(m, nK, nL, gJ)
	a = m.M
	if !(gK <= nM) {
		c = gK
		d = 396
		e = 1
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gM = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gM {
		goto X
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = gN
	if gN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
X:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bb
	av = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[242])))
	nO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[259])))
	nP = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[217])))
	nQ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[299])))
	cE = Fn11831(m, av+870160, bb, nN, bb, nO, nP, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cE
	if cE == 0 {
		g = bb
		h = 413
		i = 1
		goto b
	}
	nR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cE)
	a = m.M
	nS = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cF = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(gO)+64)) = cF
	gP = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gP {
		gQ = gO
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gP + 1
	nT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gQ = nT
bN:
	gR = 0
	gS = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[217])))
	nV = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[242])))
	nW = m.Env.PyDict_SetItem(m, nU, nV, gQ)
	a = m.M
	if !(gR <= nW) {
		c = gR
		d = 413
		e = 1
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gT = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gT {
		goto Y
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = gU
	if gU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
Y:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	aw = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[243])))
	nY = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[259])))
	nZ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[217])))
	n0 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[301])))
	cH = Fn11831(m, aw+870176, bc, nX, bc, nY, nZ, n0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cH
	if cH == 0 {
		g = bc
		h = 444
		i = 1
		goto b
	}
	n1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	gV = 0
	gW = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[217])))
	n3 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[243])))
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n5 = m.Env.PyDict_SetItem(m, n2, n3, n4)
	a = m.M
	if !(gV <= n5) {
		c = gV
		d = 444
		e = 1
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gX = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gX {
		goto Z
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = gY
	if gY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
Z:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	ax = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[302])))
	n7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[259])))
	n8 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[217])))
	n9 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[303])))
	cJ = Fn11831(m, ax+870192, bd, n6, bd, n7, n8, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cJ
	if cJ == 0 {
		g = bd
		h = 455
		i = 1
		goto b
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	gZ = 0
	g0 = 1
	g1 = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[217])))
	oc = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[302])))
	od = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oe = m.Env.PyDict_SetItem(m, ob, oc, od)
	a = m.M
	if !(gZ <= oe) {
		c = gZ
		d = 455
		e = g0
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g2 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < g2 {
		goto aa
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = g3
	if g3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aa:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cL
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[302])))
	Q = Fn11828(m, og)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	if Q == 0 {
		c = cL
		d = 716
		e = g0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	oh = Fn11834(m, Q, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oh
	cM = 0
	Fn11810(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cM
	g4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g4 {
		goto ab
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g5
	if g5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g6 = 1
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if be == 0 {
		g = cM
		h = 716
		i = g6
		goto b
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g7 {
		goto ac
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = g8
	if g8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ac:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	ay = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[304])))
	oj = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[259])))
	ok = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[217])))
	ol = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[305])))
	cN = Fn11831(m, ay+870208, bf, oi, bf, oj, ok, ol)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cN
	if cN == 0 {
		g = bf
		h = 719
		i = g6
		goto b
	}
	om = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cN)
	a = m.M
	g9 = 0
	ha = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[217])))
	oo = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[304])))
	op = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oq = m.Env.PyDict_SetItem(m, on, oo, op)
	a = m.M
	if !(g9 <= oq) {
		c = g9
		d = 719
		e = 1
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hb = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hb {
		goto ad
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = hc
	if hc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ad:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	az = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[306])))
	os = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[259])))
	ot = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[217])))
	ou = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[307])))
	cP = Fn11831(m, az+870224, bg, or, bg, os, ot, ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	if cP == 0 {
		g = bg
		h = 740
		i = 1
		goto b
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cP)
	a = m.M
	ow = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cQ = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(hd)+64)) = cQ
	he = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < he {
		hf = hd
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = he + 1
	ox = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hf = ox
bO:
	hg = 0
	hh = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[217])))
	oz = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[306])))
	oA = m.Env.PyDict_SetItem(m, oy, oz, hf)
	a = m.M
	if !(hg <= oA) {
		c = hg
		d = 740
		e = 1
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hi = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hi {
		goto ae
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = hj
	if hj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ae:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hk
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[230])))
	cS = Fn11828(m, oC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cS
	if cS == 0 {
		g = hk
		h = 763
		i = 1
		goto b
	}
	hl = 0
	bh = 1
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[231])))
	hm = Fn11829(m, cS, oE)
	a = m.M
	if !(hl <= hm) {
		c = hl
		d = 763
		e = bh
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hn = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < hn {
		goto af
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = ho
	if ho != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
af:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cU
	if hm == cU {
		goto ag
	}
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[232])))
	cV = 0
	bi = Fn11820(m, oG, cV, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	hp = 764
	if bi == cV {
		c = cU
		d = hp
		e = bh
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	hq = 0
	hr = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[217])))
	oI = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[232])))
	oJ = m.Env.PyDict_SetItem(m, oH, oI, bi)
	a = m.M
	if oJ < hq {
		c = hq
		d = hp
		e = bh
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hs = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hs {
		goto ah
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = ht
	if ht != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ah:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cX
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[306])))
	R = Fn11828(m, oL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	if R != 0 {
		goto bP
	}
	c = cX
	d = 766
	e = bh
	goto a
ag:
	c1 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c1
	if c1 != 0 {
		goto bQ
	}
	hX = 1
	g = 0
	h = hX
	i = hX
	goto b
bP:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	oM = Fn11834(m, R, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oM
	cY = 0
	Fn11810(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cY
	hu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hu {
		goto ai
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hv
	if hv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if hw == 0 {
		D = cY
		aF = 766
		aG = 1
		goto g
	}
	hx = 0
	cZ = 1
	hy = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[217])))
	oO = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[308])))
	oP = m.Env.PyDict_SetItem(m, oN, oO, hw)
	a = m.M
	if !(hx <= oP) {
		c = hx
		d = 766
		e = cZ
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hz = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hz {
		goto aj
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hA
	if hA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aj:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[308])))
	S = Fn11828(m, oR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	hB = 767
	if S == aA {
		c = aA
		d = hB
		e = cZ
		goto a
	}
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[309])))
	aB = m.Env.PyUnicode_Join(m, oT, S)
	a = m.M
	if aB == 0 {
		c = aA
		d = hB
		e = cZ
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hC {
		goto ak
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hD
	if hD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	oW = Fn11834(m, oV, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oW
	Fn11810(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	hE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hE {
		goto al
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hF
	if hF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
al:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bj == 0 {
		g = aC
		h = 767
		i = 1
		goto b
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hG {
		goto am
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hH
	if hH != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
am:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[232])))
	B = Fn11828(m, oY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	aD = 1
	aE = 768
	if B == T {
		c = T
		d = aE
		e = aD
		goto a
	}
	oZ = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[311])))
	o0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(o0)+72))
	if hJ == 0 {
		goto bR
	}
	o1 = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, B, hI)
	a = m.M
	I = o1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	if I == 0 {
		c = T
		d = aE
		e = aD
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hK {
		goto an
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hL
	if hL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[308])))
	U = Fn11828(m, o4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	if U == 0 {
		c = T
		d = aE
		e = aD
		goto a
	}
	V = Fn11835(m, U)
	a = m.M
	if V == 0 {
		c = T
		d = aE
		e = aD
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hM {
		goto ao
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hN
	if hN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ao:
	W = Fn11836(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	if W != 0 {
		goto bT
	}
	c = V
	d = aE
	e = aD
	goto a
bR:
	o2 = m.Env.PyObject_GetAttr(m, B, hI)
	a = m.M
	I = o2
	goto bS
bT:
	hO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hO {
		goto ap
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hP
	if hP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	o5 = Fn11834(m, I, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o5
	hQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hQ {
		goto aq
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hR
	if hR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hS {
		goto ar
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hT
	if hT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ar:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hU
	bk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bk == 0 {
		g = hU
		h = 768
		i = 1
		goto b
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hV {
		goto as
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hW
	if hW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto ag
bQ:
	hY = 0
	hZ = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[217])))
	o7 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[312])))
	o8 = m.Env.PyDict_SetItem(m, o6, o7, c1)
	a = m.M
	if o8 < hY {
		p = hY
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h0 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < h0 {
		goto f
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = h1
	if h1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	goto f
aw:
	pg = m.Env.PyErr_Occurred(m)
	a = m.M
	if pg != 0 {
		goto f
	}
	ph = m.G1
	pi = m.G3
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	m.Env.PyErr_SetString(m, pj, ph+23311)
	a = m.M
	goto f
ay:
	ik = 0
	goto az
}
