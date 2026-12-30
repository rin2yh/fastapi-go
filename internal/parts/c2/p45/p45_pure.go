//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p44"
	"unsafe"
)

func Fn1945(m *base.Module, l0 int32) int32 {
	a := m.M
	var iC, e, iD, da, iE, iF, iG, db, dc, bM, cb, dd, de, df, dg, dh int32
	var di, cc, iH, iI, iJ, iK, cd, dj, ce, dk, iL, dl, cf, iM, dm, iN int32
	var dn, do, dp, dq, dr, ds, dt, cg, w, a3, du, dv, ch, iO, iP, aP int32
	var bN, ax, iQ, iR, dw, dx, iS, dy, dz, ci, a4, iT, iU, cj, bO, ck int32
	var cl, bP, bQ, cm, cn, bR, co, iV, iW, dA, dB, bS, iX, bT, dC, dD int32
	var iY, dE, dF, cp, bU, dG, iZ, dH, dI, cq, cr, dJ, dK, dL, dM, dN int32
	var cs, dO, dP, i0, i1, i2, dQ, i3, dR, dS, i4, a5, a6, dT, dU, dV int32
	var dW, dX, i5, dY, i6, i7, i8, i9, dZ, a7, d0, d1, d2, d3, ja, jb int32
	var d4, jc, jd, je, jf, ct, jg, jh, ji, jj, cu, jk, jl, d5, jm, jn int32
	var jo, jp, jq, ay, jr, bV, js, jt, ju, bW, d6, jv, x, cv, d7, d8 int32
	var aQ, d9, aR, ea, jw, jx, jy, eb, ec, aS, ed, jz, jA, jB, ee, ef int32
	var aT, eg, jC, jD, jE, eh, ei, ej, ek, cw, jF, jG, cx, jH, Z, el int32
	var em, bX, en, aU, eo, jI, jJ, jK, ep, eq, aV, er, jL, jM, jN, es int32
	var et, eu, ev, cy, jO, jP, jQ, az, ew, jR, ex, aW, ey, jS, jT, jU int32
	var ez, eA, eB, eC, cz, jV, jW, eD, jX, aA, eE, jY, eF, aX, eG, jZ int32
	var j0, j1, eH, eI, eJ, eK, cA, j2, j3, eL, j4, aB, eM, j5, eN, aY int32
	var cB, j6, j7, j8, eO, eP, eQ, eR, j9, ka, aa, kb, kc, kd, ke, eS int32
	var eT, eU, eV, eW, cC, kf, kg, kh, aC, eX, ki, eY, aZ, eZ, kj, kk int32
	var kl, e0, e1, e2, e3, cD, km, kn, e4, ko, aD, e5, kp, e6, a0, e7 int32
	var kq, kr, ks, e8, e9, fa, fb, kt, ku, p, fc, bY, q, cE, fd, fe int32
	var ff, s, cF, cG, fg, kv, kw, r, fh, fi, kx, ky, fj, fk, fl, G int32
	var a8, N, fm, fn, kz, kA, kB, cH, fo, kC, kD, kE, a9, kF, kG, kH int32
	var kI, ab, kJ, kK, ba, kL, kM, kN, fp, kO, kP, fq, fr, fs, ft, kQ int32
	var kR, at, kS, fu, fv, fw, fx, kT, kU, kV, fy, fz, fA, fB, fC, fD int32
	var fE, fF, y, fG, bZ, fH, kW, kX, kY, fI, fJ, kZ, k0, k1, cI, fK int32
	var k2, k3, k4, bb, k5, k6, k7, k8, au, k9, bc, fL, fM, la, lb, lc int32
	var fN, fO, H, fP, fQ, fR, ld, le, lf, fS, fT, lg, lh, li, fU, fV int32
	var lj, lk, ll, fW, fX, lm, ln, lo, bd, lp, lq, lr, ls, af, lt, lu int32
	var cJ, fY, be, fZ, f0, lv, lw, lx, f1, f2, f3, b0, ly, f4, lz, lA int32
	var b, O, f5, cK, f6, lB, lC, lD, cL, f7, lE, lF, lG, bf, lH, lI int32
	var lJ, lK, ag, lL, bg, lM, lN, lO, f8, lP, lQ, f9, ga, gb, gc, b1 int32
	var P, gd, ge, lR, lS, lT, cM, gf, lU, lV, lW, bh, lX, lY, lZ, l1 int32
	var ah, l2, bi, l3, l4, l5, gg, l6, l7, gh, gi, gj, gk, Q, gl, cN int32
	var gm, l8, l9, ma, cO, gn, mb, mc, md, bj, me, mf, mg, mh, ai, mi int32
	var bk, mj, mk, ml, gp, mm, mn, gq, gr, gs, gt, b2, R, gu, gv, mo int32
	var mp, mq, cP, gw, mr, ms, mt, bl, mu, mv, mw, mx, aj, my, bm, mz int32
	var mA, mB, gx, mC, mD, gy, gz, gA, gB, S, gC, cQ, gD, mE, mF, mG int32
	var cR, gE, mH, mI, mJ, bn, mK, mL, mM, mN, ak, mO, bo, mP, mQ, mR int32
	var gF, mS, mT, gG, gH, gI, gJ, bp, z, gK, gL, mU, mV, mW, gM, gN int32
	var mX, mY, mZ, cS, gO, m0, m1, m2, bq, m3, m4, m5, m6, al, m7, br int32
	var m8, m9, na, gP, nb, nc, gQ, gR, gS, gT, A, gU, b3, gV, nd, ne int32
	var nf, gW, gX, ng, nh, ni, cT, gY, nj, nk, nl, bs, nm, nn, no, np int32
	var ac, nq, nr, cU, gZ, bt, ns, nt, nu, g0, nv, nw, g1, g2, g3, g4 int32
	var bu, B, g5, g6, nx, ny, nz, g7, g8, nA, nB, nC, cV, g9, nD, nE int32
	var nF, bv, nG, nH, nI, nJ, ad, nK, nL, cW, ha, bw, nM, nN, nO, hb int32
	var nP, nQ, hc, hd, he, hf, C, hg, b4, hh, nR, nS, nT, hi, hj, nU int32
	var nV, nW, cX, hk, nX, nY, nZ, bx, n0, n1, n2, n3, ae, n4, n5, cY int32
	var hl, by, n6, n7, n8, hm, n9, oa, hn, ho, hp, hq, bz, D, hr, hs int32
	var ob, oc, od, ht, hu, oe, of, og, cZ, hv, oh, oi, oj, bA, ok, ol int32
	var om, on, am, oo, bB, op, oq, or, hw, os, ot, hx, hy, hz, hA, E int32
	var hB, b5, hC, ou, ov, ow, hD, hE, ox, oy, oz, c0, hF, oA, oB, oC int32
	var bC, oD, oE, oF, oG, an, oH, bD, oI, oJ, oK, hG, oL, oM, hH, hI int32
	var hJ, hK, bE, F, hL, hM, oN, oO, oP, hN, hO, oQ, oR, oS, c1, hP int32
	var oT, oU, oV, bF, oW, oX, oY, oZ, ao, o0, bG, o1, o2, o3, hQ, o4 int32
	var o5, hR, hS, hT, hU, hV, o6, o7, o8, aE, o9, hW, hX, pa, pb, pc int32
	var hY, hZ, h0, h1, a1, h2, h3, pd, pe, pf, h4, h5, a2, I, J, K int32
	var h6, c2, k, l, n, o, h7, t, u, v, h8, c3, c4, c5, av, aw int32
	var ap, aq, ar, as, h9, ia, ib, ic, id, ie, b6, b7, b8, b9, T, U int32
	var L, V, W, X, Y, ig, ih, aF, aG, aH, aI, aJ, aK, ii, ij, bH int32
	var bI, bJ, bK, bL, f, g, h, i, j, ik, il, aL, aM, aN, aO, im int32
	var in, io, ip, iq, ir, is, pg, ph, pi, c6, c7, it, iu, iv, iw, c int32
	var d, pj, ix, pk, pl, c8, iy, ca, pm, iz, iA, pn, po, pp, pq, pr int32
	var ps, iB, c9 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iL, kJ, kK, kS, k9, lt, lL, l2, mi, my, mO, m7, nq, nK, n4, oo
	_, _, _ = oH, o0, o9
	iC = m.G0
	e = iC - 256
	m.G0 = e
	iD = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[0])))
	if da == 0 {
		goto aM
	}
	if da != l0 {
		goto aN
	}
	c9 = 0
K:
	m.G0 = e + 256
	return c9
aM:
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < db {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = db + 1
aO:
	dc = m.G1
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[0]))) = l0
	bM = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1]))) = bM
	cb = 0
	if bM != 0 {
		goto aP
	}
	c = cb
	d = 1
a:
	pj = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[0])))
	if ix == 0 {
		goto aQ
	}
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[1])))
	if c^1|base.B2i32(pl == 0) != 0 {
		ca = ix
		goto aR
	}
	c8 = m.G1
	Fn1960(m, c8+38798, d, c8+2131)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[0])))
	if iy == 0 {
		goto i
	}
	ca = iy
aR:
	pm = m.G1
	*(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[0]))) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iz {
		goto i
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iA
	if iA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
i:
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[0])))
	if ps != 0 {
		goto aS
	}
	iB = -1
aT:
	c9 = iB
	goto K
aN:
	iE = m.G1
	iF = m.G6
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	m.Env.PyErr_SetString(m, iG, iE+102663)
	a = m.M
	c9 = -1
	goto K
aP:
	dd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dd {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dd + 1
aU:
	de = m.G1
	df = m.Env.PyImport_AddModuleRef(m, de+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[2]))) = df
	if df == 0 {
		c = cb
		d = 1
		goto a
	}
	dg = m.G1
	dh = m.Env.PyImport_AddModuleRef(m, dg+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[3]))) = dh
	if dh == 0 {
		c = cb
		d = 1
		goto a
	}
	di = 0
	cc = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[0])))
	iI = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[2])))
	iJ = m.Env.PyObject_SetAttrString(m, iH, cc+79008, iI)
	a = m.M
	if !(di <= iJ) {
		c = di
		d = 1
		goto a
	}
	iK = m.G7
	cd = *(*int32)(unsafe.Add(a, uint32(iK)))
	if cd&-65536 == 51314688 {
		goto aV
	}
	dj = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(cd) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(cd)>>(uint(dj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ce + 38803
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ce + 43003
	dk = e + 48
	iL = m.Env.PyOS_snprintf(m, dk, int32(200), ce+57353, e+dj)
	a = m.M
	dl = 1
	cf = 0
	iM = m.Env.PyErr_WarnEx(m, cf, dk, dl)
	a = m.M
	if iM < cf {
		c = cf
		d = dl
		goto a
	}
aV:
	dm = 0
	iN = m.G1
	dn = m.Env.PyTuple_New(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[4]))) = dn
	if dn == 0 {
		c = dm
		d = 1
		goto a
	}
	do = 0
	dp = m.G1
	dq = m.Env.PyBytes_FromStringAndSize(m, dp+104795, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[5]))) = dq
	if dq == 0 {
		c = do
		d = 1
		goto a
	}
	dr = 0
	ds = m.G1
	dt = m.Env.PyUnicode_FromStringAndSize(m, ds+104795, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[6]))) = dt
	if dt == 0 {
		c = dr
		d = 1
		goto a
	}
	cg = 0
	w = m.Env.PyBytes_FromStringAndSize(m, cg, int32(7666))
	a = m.M
	if w == cg {
		c = cg
		d = 1
		goto a
	}
	a3 = w + 16
	du = 0
	dv = du
	ch = du
aW:
	iO = m.G1
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(iO+202304+ch))))
	aP = dv
	bN = iP | 65280
	ax = ch + 1
aX:
	if bN&1 == 0 {
		goto aY
	}
	iQ = m.G1
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(iQ+202304+ax))))
	*(*uint8)(unsafe.Add(a, uint32(a3+aP))) = uint8(iR)
	dw = 1
	bP = aP + dw
	bQ = ax + dw
aZ:
	if 7666 <= uint32(bP) {
		goto a0
	}
	if bN&512 == 0 {
		dv = bP
		ch = bQ
		goto aW
	}
	aP = bP
	bN = int32(uint32(bN) >> 1)
	ax = bQ
	goto aX
a0:
	if bQ != 4532 {
		goto a1
	}
	cm = 0
	cn = cm
	bR = cm
	co = cm
a2:
	iV = m.G1
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(iV+201376+bR))))
	dA = iW & 1023
	dB = 0
	bS = m.Env.PyUnicode_DecodeUTF8(m, a3+cn, dA, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bS
	if bS == dB {
		bT = bS
		goto L
	}
	if uint32(co) < 61 {
		bT = bS
		goto L
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bT = iX
L:
	if bT != 0 {
		goto a3
	}
	dC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dC {
		goto M
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dD
	if dD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	c = 0
	d = 1
	goto a
aY:
	dx = ax + 2
	iS = m.G1
	dy = iS + 202304 + ax
	dz = int32(*(*int8)(unsafe.Add(a, uint32(dy))))
	ci = dz & 255
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(dy+1))))
	if dz <= -1 {
		goto a4
	}
	cj = dx
	bO = a4
	ck = ci
N:
	cl = bO + 3
	if cl == 0 {
		goto a5
	}
	base.MemoryCopy(m, a3+aP, a3+(aP-(ck+bO))+-3, cl)
a5:
	bP = cl + aP
	bQ = cj
	goto aZ
a4:
	if !(base.I32_extend8_s(a4) < 0) {
		cj = dx
		bO = a4 & 31
		ck = a4<<2&384 + ci
		goto N
	}
	iT = m.G1
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(iT+202304+ax+2))))
	cj = ax + 3
	bO = iU
	ck = a4<<7&16256 + ci
	goto N
O:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = iv
	d = iw
	goto a
a1:
	pg = m.G1
	ph = m.G6
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	m.Env.PyErr_SetString(m, pi, pg+56996)
	a = m.M
	c6 = 0
	c7 = 1
	it = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < it {
		c = c6
		d = c7
		goto a
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iu
	if iu != 0 {
		c = c6
		d = c7
		goto a
	}
	iv = c6
	iw = c7
	goto O
a6:
	cp = dE
	bU = -60
a7:
	dG = m.G1
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(dG+202240+bU+60))))
	dH = iZ & 1023
	dI = m.Env.PyBytes_FromStringAndSize(m, a3+cp, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG+801556+bU+1108))) = dI
	if dI != 0 {
		goto a8
	}
	cq = 0
	cr = 1
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dJ {
		c = cq
		d = cr
		goto a
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dK
	if dK == 0 {
		iv = cq
		iw = cr
		goto O
	}
	c = cq
	d = cr
	goto a
a3:
	iY = m.G1
	*(*int32)(unsafe.Add(a, uint32(iY+801556+bR+188))) = bT
	dE = cn + dA
	dF = co + 1
	if dF != 215 {
		cn = dE
		bR = bR + 4
		co = dF
		goto a2
	}
	goto a6
a9:
	dM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dM {
		goto P
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dN
	if dN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	cs = 188
ba:
	dO = 0
	dP = 1
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0+801556+cs)))
	i2 = m.Env.PyObject_Hash(m, i1)
	a = m.M
	if i2 == -1 {
		c = dO
		d = dP
		goto a
	}
	dQ = cs + 4
	if dQ != 1108 {
		cs = dQ
		goto ba
	}
	i3 = m.G1
	dR = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[7]))) = dR
	if dR == 0 {
		c = dO
		d = dP
		goto a
	}
	dS = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dS == 0 {
		goto m
	}
	i4 = m.G1
	a5 = m.Env.PyUnicode_FromStringAndSize(m, i4+86943, int32(9))
	a = m.M
	if a5 == 0 {
		goto m
	}
	a6 = m.Env.PyObject_GetItem(m, dS, a5)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dT {
		goto Q
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dU
	if dU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Q:
	if a6 == 0 {
		goto m
	}
	dV = m.Env.PyObject_IsTrue(m, a6)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dW {
		goto R
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dX
	if dX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
R:
	if dV == -1 {
		goto m
	}
	i5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[8]))) = dV
bb:
	i8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i8 != 0 {
		goto g
	}
	i9 = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = i9
	dZ = 1
	a7 = m.Env.PyTuple_Pack(m, dZ, e)
	a = m.M
	if a7 == 0 {
		goto bc
	}
	d0 = m.G1
	d1 = Fn1946(m, 0, d0+667568, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[9]))) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < d2 {
		d4 = d1
		goto bd
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = d3
	if d3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
be:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[9])))
	d4 = jb
bd:
	if d4 != 0 {
		goto S
	}
bc:
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc == 0 {
		goto S
	}
	c = 1
	d = dZ
	goto a
a8:
	dL = bU + 4
	if dL != 0 {
		cp = cp + dH
		bU = dL
		goto a7
	}
	goto a9
m:
	dY = 1
	i6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[8]))) = dY
	i7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i7 == 0 {
		goto bb
	}
	c = 1
	d = dY
	goto a
g:
	is = 1
	c = is
	d = is
	goto a
S:
	jd = m.Env.PyErr_Occurred(m)
	a = m.M
	if jd != 0 {
		goto g
	}
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[10])))
	if jf == 0 {
		goto bf
	}
	ct = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[0])))
	jh = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[11])))
	ji = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[12])))
	jj = m.Env.PyObject_SetAttr(m, jg, jh, ji)
	a = m.M
	if jj < 0 {
		goto g
	}
bf:
	cu = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cu == 0 {
		goto g
	}
	jk = m.G1
	jl = m.Env.PyDict_GetItemString(m, cu, jk+38803)
	a = m.M
	if jl != 0 {
		goto bg
	}
	d5 = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[0])))
	jn = m.Env.PyDict_SetItemString(m, cu, d5+38803, jm)
	a = m.M
	if jn < 0 {
		goto g
	}
bg:
	jo = Fn1947(m)
	a = m.M
	if jo < 0 {
		goto g
	}
	jp = Fn1948(m)
	a = m.M
	if jp < 0 {
		goto g
	}
	jq = Fn1949(m)
	a = m.M
	if jq < 0 {
		goto g
	}
	ay = 1
	jr = Fn1950(m)
	a = m.M
	if !(0 <= jr) {
		c = ay
		d = 1
		goto a
	}
	bV = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ju
	bW = 0
	d6 = 3
	jv = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[16])))
	x = Fn1951(m, jv, e+48, d6, bW, bW)
	a = m.M
	if x == bW {
		c = ay
		d = d6
		goto a
	}
	cv = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[15])))
	d8 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[14])))
	aQ = 3
	d9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[13])))
	aR = Fn1952(m, x, d9)
	a = m.M
	if aR == 0 {
		b6 = aQ
		b7 = x
		b8 = bW
		goto n
	}
	ea = 0
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[1])))
	jy = m.Env.PyDict_SetItem(m, jx, d9, aR)
	a = m.M
	if jy < ea {
		ap = aR
		aq = aQ
		ar = x
		as = ea
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eb {
		goto T
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ec
	if ec != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
T:
	aS = Fn1952(m, x, d8)
	a = m.M
	if aS == 0 {
		av = aQ
		aw = x
		goto j
	}
	ed = 0
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[1])))
	jB = m.Env.PyDict_SetItem(m, jA, d8, aS)
	a = m.M
	if jB < ed {
		ap = aS
		aq = aQ
		ar = x
		as = ed
		goto h
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ee {
		goto U
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ef
	if ef != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
U:
	aT = Fn1952(m, x, d7)
	a = m.M
	if aT == 0 {
		av = aQ
		aw = x
		goto j
	}
	eg = 0
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[1])))
	jE = m.Env.PyDict_SetItem(m, jD, d7, aT)
	a = m.M
	if jE < eg {
		ap = aT
		aq = aQ
		ar = x
		as = eg
		goto h
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eh {
		goto V
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ei
	if ei != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
V:
	ej = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ej {
		goto W
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ek
	if ek != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	cw = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = jG
	cx = 0
	jH = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[19])))
	Z = Fn1951(m, jH, e+48, 2, cx, cx)
	a = m.M
	if Z != 0 {
		goto bh
	}
	c = ay
	d = 5
	goto a
o:
	if aM == 0 {
		goto r
	}
	im = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < im {
		goto r
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = in
	if in != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
r:
	if aO == 0 {
		goto s
	}
	io = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < io {
		goto s
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ip
	if ip != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
s:
	if aN == 0 {
		c = ay
		d = aL
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iq {
		c = ay
		d = aL
		goto a
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ir
	if ir != 0 {
		c = ay
		d = aL
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	c = ay
	d = aL
	goto a
b:
	ik = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ik {
		aL = f
		aM = g
		aN = h
		aO = i
		goto o
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = il
	if il != 0 {
		aL = f
		aM = g
		aN = h
		aO = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aL = f
	aM = g
	aN = h
	aO = i
	goto o
p:
	if bL == 0 {
		aL = bH
		aM = bI
		aN = bJ
		aO = bK
		goto o
	}
	f = bH
	g = bI
	h = bJ
	i = bK
	j = bL
	goto b
l:
	ii = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ii {
		bH = aG
		bI = aH
		bJ = aI
		bK = aJ
		bL = aK
		goto p
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ij
	if ij != 0 {
		bH = aG
		bI = aH
		bJ = aI
		bK = aJ
		bL = aK
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	bH = aG
	bI = aH
	bJ = aI
	bK = aJ
	bL = aK
	goto p
f:
	ig = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ig {
		goto X
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ih
	if ih != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	if T == 0 {
		bH = U
		bI = V
		bJ = W
		bK = X
		bL = Y
		goto p
	}
	aF = T
	aG = U
	aH = V
	aI = W
	aJ = X
	aK = Y
	goto l
n:
	b9 = 0
	T = b9
	U = b6
	L = b7
	V = b9
	W = b8
	X = b9
	Y = b9
	goto f
Y:
	ie = 0
	T = h9
	U = ia
	L = ib
	V = ie
	W = ic
	X = id
	Y = ie
	goto f
h:
	h9 = ap
	ia = aq
	ib = ar
	ic = as
	id = 0
	goto Y
j:
	b6 = av
	b7 = aw
	b8 = 0
	goto n
bh:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[18])))
	bX = 5
	en = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[17])))
	aU = Fn1952(m, Z, en)
	a = m.M
	if aU == 0 {
		b6 = bX
		b7 = Z
		b8 = cx
		goto n
	}
	eo = 0
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[1])))
	jK = m.Env.PyDict_SetItem(m, jJ, en, aU)
	a = m.M
	if jK < eo {
		ap = aU
		aq = bX
		ar = Z
		as = eo
		goto h
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ep {
		goto Z
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eq
	if eq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Z:
	aV = Fn1952(m, Z, em)
	a = m.M
	if aV == 0 {
		av = bX
		aw = Z
		goto j
	}
	er = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	jN = m.Env.PyDict_SetItem(m, jM, em, aV)
	a = m.M
	if jN < er {
		ap = aV
		aq = bX
		ar = Z
		as = er
		goto h
	}
	es = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < es {
		goto aa
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = et
	if et != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aa:
	eu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eu {
		goto ab
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ev
	if ev != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ab:
	cy = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[21])))
	jQ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[22])))
	az = Fn1951(m, jP, e+48, 1, jQ, 2)
	a = m.M
	if az == 0 {
		c = 1
		d = 7
		goto a
	}
	ew = 7
	jR = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[20])))
	aW = Fn1952(m, az, ex)
	a = m.M
	if aW == 0 {
		av = ew
		aw = az
		goto j
	}
	ey = 0
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[1])))
	jU = m.Env.PyDict_SetItem(m, jT, ex, aW)
	a = m.M
	if jU < ey {
		ap = aW
		aq = ew
		ar = az
		as = ey
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ez {
		goto ac
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eA
	if eA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ac:
	eB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eB {
		goto ad
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eC
	if eC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ad:
	cz = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[24])))
	eD = 1
	jX = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[25])))
	aA = Fn1951(m, jW, e+48, eD, jX, eD)
	a = m.M
	if aA == 0 {
		c = 1
		d = 8
		goto a
	}
	eE = 8
	jY = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[23])))
	aX = Fn1952(m, aA, eF)
	a = m.M
	if aX == 0 {
		av = eE
		aw = aA
		goto j
	}
	eG = 0
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[1])))
	j1 = m.Env.PyDict_SetItem(m, j0, eF, aX)
	a = m.M
	if j1 < eG {
		ap = aX
		aq = eE
		ar = aA
		as = eG
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eH {
		goto ae
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eI
	if eI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ae:
	eJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eJ {
		goto af
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eK
	if eK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
af:
	cA = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[23])))
	eL = 1
	j4 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[27])))
	aB = Fn1951(m, j3, e+48, eL, j4, eL)
	a = m.M
	if aB == 0 {
		c = 1
		d = 9
		goto a
	}
	eM = 9
	j5 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[26])))
	aY = Fn1952(m, aB, eN)
	a = m.M
	if aY == 0 {
		av = eM
		aw = aB
		goto j
	}
	cB = 0
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	j8 = m.Env.PyDict_SetItem(m, j7, eN, aY)
	a = m.M
	if !(cB <= j8) {
		h9 = aY
		ia = eM
		ib = aB
		ic = 0
		id = cB
		goto Y
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eO {
		goto ag
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eP
	if eP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ag:
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eQ {
		goto ah
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eR
	if eR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ah:
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[13])))
	aa = Fn1953(m, ka)
	a = m.M
	if aa == 0 {
		c = 1
		d = 13
		goto a
	}
	kb = m.G12
	if aa == kb {
		goto ai
	}
	kc = m.G11
	if aa == kc {
		goto ai
	}
	kd = m.G5
	if aa != kd {
		goto bi
	}
ai:
	ke = m.G12
	eU = base.B2i32(aa == ke)
bj:
	eV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eV {
		goto aj
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eW
	if eW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aj:
	if eU == 0 {
		goto q
	}
	cC = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[29])))
	kh = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[30])))
	aC = Fn1951(m, kg, e+48, 1, kh, 2)
	a = m.M
	if aC != 0 {
		goto bk
	}
	c = 1
	d = 14
	goto a
bi:
	eS = 0
	eT = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if eS <= eT {
		eU = eT
		goto bj
	}
	b6 = 13
	b7 = aa
	b8 = eS
	goto n
q:
	kt = m.G17
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ku
	p = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if p != 0 {
		goto bl
	}
	c = 1
	d = 18
	goto a
bk:
	eX = 14
	ki = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[28])))
	aZ = Fn1952(m, aC, eY)
	a = m.M
	if aZ == 0 {
		av = eX
		aw = aC
		goto j
	}
	eZ = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[1])))
	kl = m.Env.PyDict_SetItem(m, kk, eY, aZ)
	a = m.M
	if kl < eZ {
		ap = aZ
		aq = eX
		ar = aC
		as = eZ
		goto h
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e0 {
		goto ak
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e1
	if e1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
al:
	cD = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[32])))
	e4 = 1
	ko = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[33])))
	aD = Fn1951(m, kn, e+48, e4, ko, e4)
	a = m.M
	if aD == 0 {
		c = 1
		d = 15
		goto a
	}
	e5 = 15
	kp = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[31])))
	a0 = Fn1952(m, aD, e6)
	a = m.M
	if a0 == 0 {
		av = e5
		aw = aD
		goto j
	}
	e7 = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[1])))
	ks = m.Env.PyDict_SetItem(m, kr, e6, a0)
	a = m.M
	if ks < e7 {
		ap = a0
		aq = e5
		ar = aD
		as = e7
		goto h
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e8 {
		goto am
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e9
	if e9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
am:
	fa = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fa {
		goto q
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fb
	if fb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto q
bl:
	fc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fc {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fc + 1
bm:
	bY = 18
	q = Fn1954(m, p)
	a = m.M
	if q == 0 {
		cE = 0
		T = p
		U = bY
		L = p
		V = cE
		W = cE
		X = cB
		Y = cE
		goto f
	}
	fd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fd {
		goto an
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fe
	if fe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	ff = 0
	s = Fn1955(m, q)
	a = m.M
	if s == 0 {
		cF = 0
		T = cF
		U = bY
		L = p
		V = cF
		W = ff
		X = cF
		Y = q
		goto f
	}
	cG = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[34])))
	kv = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[35])))
	kw = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[36])))
	r = Fn1956(m, s, q, fg, fg, kv, kw)
	a = m.M
	if r == 0 {
		fh = 0
		T = s
		U = bY
		L = p
		V = fh
		W = ff
		X = fh
		Y = q
		goto f
	}
	if q == p {
		goto bn
	}
	fi = 0
	kx = m.G1
	ky = m.Env.PyDict_SetItemString(m, r, kx+79956, p)
	a = m.M
	if ky < fi {
		c3 = bY
		c4 = p
		c5 = fi
		goto t
	}
bn:
	fj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fj {
		goto ao
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fk
	if fk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	fl = 0
	G = m.Env.PyList_New(m, fl)
	a = m.M
	if G != 0 {
		goto bo
	}
	aF = s
	aG = 18
	aH = r
	aI = 0
	aJ = fl
	aK = q
	goto l
t:
	T = s
	U = c3
	L = c4
	V = r
	W = c5
	X = 0
	Y = q
	goto f
bo:
	a8 = 23
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		c3 = a8
		c4 = G
		c5 = 0
		goto t
	}
	fm = 0
	fn = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[37])))
	kA = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[38])))
	kB = m.Env.PyDict_SetItem(m, N, kz, kA)
	a = m.M
	if kB < fm {
		T = s
		U = a8
		L = G
		V = r
		W = fm
		X = N
		Y = q
		goto f
	}
	cH = 0
	fo = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[39])))
	kD = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[40])))
	kE = m.Env.PyDict_SetItem(m, N, kC, kD)
	a = m.M
	if kE < cH {
		T = s
		U = a8
		L = G
		V = r
		W = cH
		X = N
		Y = q
		goto f
	}
	a9 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[41])))
	kG = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[35])))
	kH = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	kI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[42])))
	ab = Fn1957(m, a9+667328, kF, kG, kH, kI)
	a = m.M
	if ab == 0 {
		T = s
		U = a8
		L = G
		V = r
		W = cH
		X = N
		Y = q
		goto f
	}
	kJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	kK = m.Env.PyList_Append(m, G, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = N
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ba {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ba + 1
	if ba == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	kL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kM = m.G10
	kN = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[43])))
	if kL != kM {
		goto bp
	}
	kO = m.Env.PyDict_SetItem(m, r, fp, ab)
	a = m.M
	fq = kO
bq:
	fr = 0
	if fr <= fq {
		goto br
	}
	T = s
	U = a8
	L = G
	V = r
	W = ab
	X = fr
	Y = q
	goto f
bp:
	kP = m.Env.PyObject_SetItem(m, r, fp, ab)
	a = m.M
	fq = kP
	goto bq
br:
	fs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fs {
		goto ap
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ft
	if ft != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ap:
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[34])))
	at = Fn1958(m, s, kR, q, r)
	a = m.M
	if at == 0 {
		c3 = 18
		c4 = G
		c5 = 0
		goto t
	}
	kS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	Fn1959(m, G, at)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fu {
		goto aq
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fv
	if fv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	fw = 0
	fx = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1])))
	kU = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[34])))
	kV = m.Env.PyDict_SetItem(m, kT, kU, at)
	a = m.M
	if !(fw <= kV) {
		aF = s
		aG = 18
		aH = r
		aI = at
		aJ = fw
		aK = q
		goto l
	}
	fy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fy {
		goto ar
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fz
	if fz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ar:
	fA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fA {
		goto as
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fB
	if fB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	fC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fC {
		goto at
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fD
	if fD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	fE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fE {
		goto au
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fF
	if fF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = 1
		d = 28
		goto a
	}
	fG = 0
	bZ = 28
	fH = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[44])))
	kX = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[17])))
	kY = m.Env.PyDict_SetItem(m, y, kW, kX)
	a = m.M
	if kY < fG {
		t = bZ
		u = fG
		v = y
		goto d
	}
	fI = 0
	fJ = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[45])))
	k0 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[14])))
	k1 = m.Env.PyDict_SetItem(m, y, kZ, k0)
	a = m.M
	if k1 < fI {
		t = bZ
		u = fI
		v = y
		goto d
	}
	cI = 0
	fK = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[39])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[40])))
	k4 = m.Env.PyDict_SetItem(m, y, k2, k3)
	a = m.M
	if k4 < cI {
		t = bZ
		u = cI
		v = y
		goto d
	}
	bb = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[46])))
	k6 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[35])))
	k7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[1])))
	k8 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[47])))
	au = Fn1957(m, bb+667344, k5, k6, k7, k8)
	a = m.M
	if au == 0 {
		t = bZ
		u = cI
		v = y
		goto d
	}
	k9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = y
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bc + 1
	if bc == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	fL = 0
	fM = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[1])))
	lb = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[46])))
	lc = m.Env.PyDict_SetItem(m, la, lb, au)
	a = m.M
	if fL <= lc {
		goto bs
	}
	k = au
	l = 28
	n = 0
	o = fL
c:
	h7 = 0
	aF = k
	aG = l
	aH = n
	aI = h7
	aJ = h7
	aK = o
	goto l
d:
	h8 = 0
	f = t
	g = h8
	h = u
	i = h8
	j = v
	goto b
bs:
	fN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fN {
		goto av
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fO
	if fO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
av:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		c = 1
		d = 33
		goto a
	}
	fP = 0
	fQ = 33
	fR = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[44])))
	le = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[48])))
	lf = m.Env.PyDict_SetItem(m, H, ld, le)
	a = m.M
	if lf < fP {
		c2 = fP
		goto w
	}
	fS = 0
	fT = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[45])))
	lh = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[49])))
	li = m.Env.PyDict_SetItem(m, H, lg, lh)
	a = m.M
	if li < fS {
		c2 = fS
		goto w
	}
	fU = 0
	fV = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[50])))
	lk = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[51])))
	ll = m.Env.PyDict_SetItem(m, H, lj, lk)
	a = m.M
	if ll < fU {
		c2 = fU
		goto w
	}
	fW = 0
	fX = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[39])))
	ln = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[48])))
	lo = m.Env.PyDict_SetItem(m, H, lm, ln)
	a = m.M
	if lo < fW {
		goto aw
	}
	bd = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[52])))
	lq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[35])))
	lr = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[1])))
	ls = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[53])))
	af = Fn1957(m, bd+667360, lp, lq, lr, ls)
	a = m.M
	if af == 0 {
		goto aw
	}
	lt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	lu = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = cJ
	fY = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fY {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fY + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = H
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = be + 1
	if be == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	fZ = 0
	f0 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[1])))
	lw = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[52])))
	lx = m.Env.PyDict_SetItem(m, lv, lw, af)
	a = m.M
	if fZ <= lx {
		goto bu
	}
	t = 33
	u = fZ
	v = af
	goto d
w:
	k = H
	l = fQ
	n = 0
	o = c2
	goto c
aw:
	k = H
	l = fQ
	n = fW
	o = 0
	goto c
bu:
	f1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f1 {
		goto ax
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f2
	if f2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ax:
	f3 = 0
	b0 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[4])))
	f4 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[55])))
	lz = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[35])))
	lA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[56])))
	b = Fn1956(m, f3, ly, f4, f4, lz, lA)
	a = m.M
	if b == 0 {
		c = 1
		d = 72
		goto a
	}
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		t = 85
		u = f3
		v = b
		goto d
	}
	f5 = 0
	cK = 85
	f6 = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[45])))
	lC = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[38])))
	lD = m.Env.PyDict_SetItem(m, O, lB, lC)
	a = m.M
	if lD < f5 {
		k = O
		l = cK
		n = f5
		o = b
		goto c
	}
	cL = 0
	f7 = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[50])))
	lF = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[57])))
	lG = m.Env.PyDict_SetItem(m, O, lE, lF)
	a = m.M
	if lG < cL {
		I = O
		J = cK
		K = cL
		goto e
	}
	bf = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[58])))
	lI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[35])))
	lJ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	lK = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[59])))
	ag = Fn1957(m, bf+667376, lH, lI, lJ, lK)
	a = m.M
	if ag == 0 {
		I = O
		J = cK
		K = cL
		goto e
	}
	lL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = O
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bg + 1
	if bg == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bg
	if bg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lN = m.G10
	lO = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[43])))
	if lM != lN {
		goto bv
	}
	lP = m.Env.PyDict_SetItem(m, b, f8, ag)
	a = m.M
	f9 = lP
bw:
	ga = 0
	if ga <= f9 {
		goto bx
	}
	f = 85
	g = ag
	h = ga
	i = 0
	j = b
	goto b
e:
	h6 = 0
	aF = I
	aG = J
	aH = h6
	aI = h6
	aJ = K
	aK = b
	goto l
bv:
	lQ = m.Env.PyObject_SetItem(m, b, f8, ag)
	a = m.M
	f9 = lQ
	goto bw
bx:
	gb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gb {
		goto ay
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gc
	if gc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ay:
	b1 = 144
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		a2 = b1
		goto k
	}
	gd = 0
	ge = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[44])))
	lS = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[48])))
	lT = m.Env.PyDict_SetItem(m, P, lR, lS)
	a = m.M
	if gd <= lT {
		goto by
	}
	f = b1
	g = P
	h = gd
	i = 0
	j = b
	goto b
k:
	t = a2
	u = 0
	v = b
	goto d
by:
	cM = 0
	gf = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[39])))
	lV = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[48])))
	lW = m.Env.PyDict_SetItem(m, P, lU, lV)
	a = m.M
	if !(cM <= lW) {
		f = b1
		g = P
		h = cM
		i = 0
		j = b
		goto b
	}
	bh = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[60])))
	lY = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[35])))
	lZ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	l1 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[61])))
	ah = Fn1957(m, bh+667392, lX, lY, lZ, l1)
	a = m.M
	if ah == 0 {
		f = b1
		g = P
		h = cM
		i = 0
		j = b
		goto b
	}
	l2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = P
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bi + 1
	if bi == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l4 = m.G10
	l5 = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[62])))
	if l3 != l4 {
		goto bz
	}
	l6 = m.Env.PyDict_SetItem(m, b, gg, ah)
	a = m.M
	gh = l6
bA:
	gi = 0
	if gi <= gh {
		goto bB
	}
	k = ah
	l = 144
	n = gi
	o = b
	goto c
bz:
	l7 = m.Env.PyObject_SetItem(m, b, gg, ah)
	a = m.M
	gh = l7
	goto bA
bB:
	gj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gj {
		goto az
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gk
	if gk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
az:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		t = 176
		u = 0
		v = b
		goto d
	}
	gl = 0
	cN = 176
	gm = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[44])))
	l9 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[48])))
	ma = m.Env.PyDict_SetItem(m, Q, l8, l9)
	a = m.M
	if ma < gl {
		k = Q
		l = cN
		n = gl
		o = b
		goto c
	}
	cO = 0
	gn = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[39])))
	mc = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[48])))
	md = m.Env.PyDict_SetItem(m, Q, mb, mc)
	a = m.M
	if md < cO {
		I = Q
		J = cN
		K = cO
		goto e
	}
	bj = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[63])))
	mf = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[35])))
	mg = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[1])))
	mh = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[64])))
	ai = Fn1957(m, bj+667408, me, mf, mg, mh)
	a = m.M
	if ai == 0 {
		I = Q
		J = cN
		K = cO
		goto e
	}
	mi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = Q
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bk {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bk + 1
	if bk == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bk
	if bk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mk = m.G10
	ml = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[65])))
	if mj != mk {
		goto bC
	}
	mm = m.Env.PyDict_SetItem(m, b, gp, ai)
	a = m.M
	gq = mm
bD:
	gr = 0
	if gr <= gq {
		goto bE
	}
	f = 176
	g = ai
	h = gr
	i = 0
	j = b
	goto b
bC:
	mn = m.Env.PyObject_SetItem(m, b, gp, ai)
	a = m.M
	gq = mn
	goto bD
bE:
	gs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gs {
		goto aA
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gt
	if gt != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aA:
	b2 = 250
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		a2 = b2
		goto k
	}
	gu = 0
	gv = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[66])))
	mp = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[48])))
	mq = m.Env.PyDict_SetItem(m, R, mo, mp)
	a = m.M
	if !(gu <= mq) {
		f = b2
		g = R
		h = gu
		i = 0
		j = b
		goto b
	}
	cP = 0
	gw = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[39])))
	ms = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[40])))
	mt = m.Env.PyDict_SetItem(m, R, mr, ms)
	a = m.M
	if !(cP <= mt) {
		f = b2
		g = R
		h = cP
		i = 0
		j = b
		goto b
	}
	bl = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[67])))
	mv = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[35])))
	mw = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[1])))
	mx = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[68])))
	aj = Fn1957(m, bl+667424, mu, mv, mw, mx)
	a = m.M
	if aj == 0 {
		f = b2
		g = R
		h = cP
		i = 0
		j = b
		goto b
	}
	my = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = R
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bm + 1
	if bm == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mA = m.G10
	mB = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[69])))
	if mz != mA {
		goto bF
	}
	mC = m.Env.PyDict_SetItem(m, b, gx, aj)
	a = m.M
	gy = mC
bG:
	gz = 0
	if gz <= gy {
		goto bH
	}
	k = aj
	l = 250
	n = gz
	o = b
	goto c
bF:
	mD = m.Env.PyObject_SetItem(m, b, gx, aj)
	a = m.M
	gy = mD
	goto bG
bH:
	gA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gA {
		goto aB
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gB
	if gB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aB:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		t = 309
		u = 0
		v = b
		goto d
	}
	gC = 0
	cQ = 309
	gD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[66])))
	mF = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[70])))
	mG = m.Env.PyDict_SetItem(m, S, mE, mF)
	a = m.M
	if mG < gC {
		k = S
		l = cQ
		n = gC
		o = b
		goto c
	}
	cR = 0
	gE = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[39])))
	mI = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[71])))
	mJ = m.Env.PyDict_SetItem(m, S, mH, mI)
	a = m.M
	if mJ < cR {
		I = S
		J = cQ
		K = cR
		goto e
	}
	bn = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[72])))
	mL = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[35])))
	mM = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	mN = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[73])))
	ak = Fn1957(m, bn+667440, mK, mL, mM, mN)
	a = m.M
	if ak == 0 {
		I = S
		J = cQ
		K = cR
		goto e
	}
	mO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = S
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bo + 1
	if bo == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mQ = m.G10
	mR = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[74])))
	if mP != mQ {
		goto bI
	}
	mS = m.Env.PyDict_SetItem(m, b, gF, ak)
	a = m.M
	gG = mS
bJ:
	gH = 0
	if gH <= gG {
		goto bK
	}
	f = 309
	g = ak
	h = gH
	i = 0
	j = b
	goto b
bI:
	mT = m.Env.PyObject_SetItem(m, b, gF, ak)
	a = m.M
	gG = mT
	goto bJ
bK:
	gI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gI {
		goto aC
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gJ
	if gJ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aC:
	bp = 321
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		a2 = bp
		goto k
	}
	gK = 0
	gL = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[66])))
	mV = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[48])))
	mW = m.Env.PyDict_SetItem(m, z, mU, mV)
	a = m.M
	if !(gK <= mW) {
		f = bp
		g = z
		h = gK
		i = 0
		j = b
		goto b
	}
	gM = 0
	gN = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[75])))
	mY = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[76])))
	mZ = m.Env.PyDict_SetItem(m, z, mX, mY)
	a = m.M
	if !(gM <= mZ) {
		f = bp
		g = z
		h = gM
		i = 0
		j = b
		goto b
	}
	cS = 0
	gO = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[39])))
	m1 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[77])))
	m2 = m.Env.PyDict_SetItem(m, z, m0, m1)
	a = m.M
	if !(cS <= m2) {
		f = bp
		g = z
		h = cS
		i = 0
		j = b
		goto b
	}
	bq = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[78])))
	m4 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[35])))
	m5 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[1])))
	m6 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[79])))
	al = Fn1957(m, bq+667456, m3, m4, m5, m6)
	a = m.M
	if al == 0 {
		f = bp
		g = z
		h = cS
		i = 0
		j = b
		goto b
	}
	m7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = z
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = br + 1
	if br == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m9 = m.G10
	na = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[80])))
	if m8 != m9 {
		goto bL
	}
	nb = m.Env.PyDict_SetItem(m, b, gP, al)
	a = m.M
	gQ = nb
bM:
	gR = 0
	if gR <= gQ {
		goto bN
	}
	k = al
	l = 321
	n = gR
	o = b
	goto c
bL:
	nc = m.Env.PyObject_SetItem(m, b, gP, al)
	a = m.M
	gQ = nc
	goto bM
bN:
	gS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gS {
		goto aD
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gT
	if gT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aD:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		t = 396
		u = 0
		v = b
		goto d
	}
	gU = 0
	b3 = 396
	gV = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[66])))
	ne = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[81])))
	nf = m.Env.PyDict_SetItem(m, A, nd, ne)
	a = m.M
	if nf < gU {
		k = A
		l = b3
		n = gU
		o = b
		goto c
	}
	gW = 0
	gX = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[75])))
	nh = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[76])))
	ni = m.Env.PyDict_SetItem(m, A, ng, nh)
	a = m.M
	if ni < gW {
		k = A
		l = b3
		n = gW
		o = b
		goto c
	}
	cT = 0
	gY = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[39])))
	nk = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[77])))
	nl = m.Env.PyDict_SetItem(m, A, nj, nk)
	a = m.M
	if nl < cT {
		I = A
		J = b3
		K = cT
		goto e
	}
	bs = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[82])))
	nn = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[35])))
	no = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[1])))
	np = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[83])))
	ac = Fn1957(m, bs+667472, nm, nn, no, np)
	a = m.M
	if ac == 0 {
		I = A
		J = b3
		K = cT
		goto e
	}
	nq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	nr = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = cU
	gZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < gZ {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = gZ + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = A
	bt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bt {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bt + 1
	if bt == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	ns = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nt = m.G10
	nu = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[84])))
	if ns != nt {
		goto bP
	}
	nv = m.Env.PyDict_SetItem(m, b, g0, ac)
	a = m.M
	g1 = nv
bQ:
	g2 = 0
	if g2 <= g1 {
		goto bR
	}
	f = 396
	g = ac
	h = g2
	i = 0
	j = b
	goto b
bP:
	nw = m.Env.PyObject_SetItem(m, b, g0, ac)
	a = m.M
	g1 = nw
	goto bQ
bR:
	g3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g3 {
		goto aE
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g4
	if g4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aE:
	bu = 410
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		a2 = bu
		goto k
	}
	g5 = 0
	g6 = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[66])))
	ny = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[85])))
	nz = m.Env.PyDict_SetItem(m, B, nx, ny)
	a = m.M
	if !(g5 <= nz) {
		f = bu
		g = B
		h = g5
		i = 0
		j = b
		goto b
	}
	g7 = 0
	g8 = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[75])))
	nB = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[76])))
	nC = m.Env.PyDict_SetItem(m, B, nA, nB)
	a = m.M
	if !(g7 <= nC) {
		f = bu
		g = B
		h = g7
		i = 0
		j = b
		goto b
	}
	cV = 0
	g9 = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[39])))
	nE = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[77])))
	nF = m.Env.PyDict_SetItem(m, B, nD, nE)
	a = m.M
	if !(cV <= nF) {
		f = bu
		g = B
		h = cV
		i = 0
		j = b
		goto b
	}
	bv = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[86])))
	nH = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[35])))
	nI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[1])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[87])))
	ad = Fn1957(m, bv+667488, nG, nH, nI, nJ)
	a = m.M
	if ad == 0 {
		f = bu
		g = B
		h = cV
		i = 0
		j = b
		goto b
	}
	nK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	nL = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = cW
	ha = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ha {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = ha + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = B
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bw + 1
	if bw == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nN = m.G10
	nO = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[88])))
	if nM != nN {
		goto bT
	}
	nP = m.Env.PyDict_SetItem(m, b, hb, ad)
	a = m.M
	hc = nP
bU:
	hd = 0
	if hd <= hc {
		goto bV
	}
	k = ad
	l = 410
	n = hd
	o = b
	goto c
bT:
	nQ = m.Env.PyObject_SetItem(m, b, hb, ad)
	a = m.M
	hc = nQ
	goto bU
bV:
	he = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < he {
		goto aF
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hf
	if hf != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aF:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		t = 421
		u = 0
		v = b
		goto d
	}
	hg = 0
	b4 = 421
	hh = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[66])))
	nS = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[89])))
	nT = m.Env.PyDict_SetItem(m, C, nR, nS)
	a = m.M
	if nT < hg {
		k = C
		l = b4
		n = hg
		o = b
		goto c
	}
	hi = 0
	hj = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[75])))
	nV = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[76])))
	nW = m.Env.PyDict_SetItem(m, C, nU, nV)
	a = m.M
	if nW < hi {
		k = C
		l = b4
		n = hi
		o = b
		goto c
	}
	cX = 0
	hk = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[39])))
	nY = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[77])))
	nZ = m.Env.PyDict_SetItem(m, C, nX, nY)
	a = m.M
	if nZ < cX {
		I = C
		J = b4
		K = cX
		goto e
	}
	bx = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[90])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[35])))
	n2 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[1])))
	n3 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[91])))
	ae = Fn1957(m, bx+667504, n0, n1, n2, n3)
	a = m.M
	if ae == 0 {
		I = C
		J = b4
		K = cX
		goto e
	}
	n4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	n5 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = cY
	hl = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hl {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = hl + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = C
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = by + 1
	if by == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n7 = m.G10
	n8 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[92])))
	if n6 != n7 {
		goto bX
	}
	n9 = m.Env.PyDict_SetItem(m, b, hm, ae)
	a = m.M
	hn = n9
bY:
	ho = 0
	if ho <= hn {
		goto bZ
	}
	f = 421
	g = ae
	h = ho
	i = 0
	j = b
	goto b
bX:
	oa = m.Env.PyObject_SetItem(m, b, hm, ae)
	a = m.M
	hn = oa
	goto bY
bZ:
	hp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hp {
		goto aG
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hq
	if hq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aG:
	bz = 434
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		a2 = bz
		goto k
	}
	hr = 0
	hs = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[93])))
	oc = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[26])))
	od = m.Env.PyDict_SetItem(m, D, ob, oc)
	a = m.M
	if !(hr <= od) {
		f = bz
		g = D
		h = hr
		i = 0
		j = b
		goto b
	}
	ht = 0
	hu = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[94])))
	of = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[38])))
	og = m.Env.PyDict_SetItem(m, D, oe, of)
	a = m.M
	if !(ht <= og) {
		f = bz
		g = D
		h = ht
		i = 0
		j = b
		goto b
	}
	cZ = 0
	hv = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[39])))
	oi = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[77])))
	oj = m.Env.PyDict_SetItem(m, D, oh, oi)
	a = m.M
	if !(cZ <= oj) {
		f = bz
		g = D
		h = cZ
		i = 0
		j = b
		goto b
	}
	bA = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[95])))
	ol = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[35])))
	om = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[1])))
	on = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[96])))
	am = Fn1957(m, bA+667520, ok, ol, om, on)
	a = m.M
	if am == 0 {
		f = bz
		g = D
		h = cZ
		i = 0
		j = b
		goto b
	}
	oo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = D
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bB + 1
	if bB == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	op = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oq = m.G10
	or = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[97])))
	if op != oq {
		goto b0
	}
	os = m.Env.PyDict_SetItem(m, b, hw, am)
	a = m.M
	hx = os
b1:
	hy = 0
	if hy <= hx {
		goto b2
	}
	k = am
	l = 434
	n = hy
	o = b
	goto c
b0:
	ot = m.Env.PyObject_SetItem(m, b, hw, am)
	a = m.M
	hx = ot
	goto b1
b2:
	hz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hz {
		goto aH
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hA
	if hA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aH:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		t = 453
		u = 0
		v = b
		goto d
	}
	hB = 0
	b5 = 453
	hC = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[44])))
	ov = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[48])))
	ow = m.Env.PyDict_SetItem(m, E, ou, ov)
	a = m.M
	if ow < hB {
		k = E
		l = b5
		n = hB
		o = b
		goto c
	}
	hD = 0
	hE = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[94])))
	oy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[38])))
	oz = m.Env.PyDict_SetItem(m, E, ox, oy)
	a = m.M
	if oz < hD {
		k = E
		l = b5
		n = hD
		o = b
		goto c
	}
	c0 = 0
	hF = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[39])))
	oB = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[77])))
	oC = m.Env.PyDict_SetItem(m, E, oA, oB)
	a = m.M
	if oC < c0 {
		I = E
		J = b5
		K = c0
		goto e
	}
	bC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[98])))
	oE = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[35])))
	oF = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	oG = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[99])))
	an = Fn1957(m, bC+667536, oD, oE, oF, oG)
	a = m.M
	if an == 0 {
		I = E
		J = b5
		K = c0
		goto e
	}
	oH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = E
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bD + 1
	if bD == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	oI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oJ = m.G10
	oK = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[100])))
	if oI != oJ {
		goto b3
	}
	oL = m.Env.PyDict_SetItem(m, b, hG, an)
	a = m.M
	hH = oL
b4:
	hI = 0
	if hI <= hH {
		goto b5
	}
	f = 453
	g = an
	h = hI
	i = 0
	j = b
	goto b
b3:
	oM = m.Env.PyObject_SetItem(m, b, hG, an)
	a = m.M
	hH = oM
	goto b4
b5:
	hJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hJ {
		goto aI
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hK
	if hK != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aI:
	bE = 494
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		a2 = bE
		goto k
	}
	hL = 0
	hM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[66])))
	oO = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[48])))
	oP = m.Env.PyDict_SetItem(m, F, oN, oO)
	a = m.M
	if !(hL <= oP) {
		f = bE
		g = F
		h = hL
		i = 0
		j = b
		goto b
	}
	hN = 0
	hO = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[101])))
	oR = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[77])))
	oS = m.Env.PyDict_SetItem(m, F, oQ, oR)
	a = m.M
	if !(hN <= oS) {
		f = bE
		g = F
		h = hN
		i = 0
		j = b
		goto b
	}
	c1 = 0
	hP = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[39])))
	oU = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[40])))
	oV = m.Env.PyDict_SetItem(m, F, oT, oU)
	a = m.M
	if !(c1 <= oV) {
		f = bE
		g = F
		h = c1
		i = 0
		j = b
		goto b
	}
	bF = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[102])))
	oX = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[35])))
	oY = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	oZ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[103])))
	ao = Fn1957(m, bF+667552, oW, oX, oY, oZ)
	a = m.M
	if ao == 0 {
		f = bE
		g = F
		h = c1
		i = 0
		j = b
		goto b
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = F
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bG + 1
	if bG == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o2 = m.G10
	o3 = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[104])))
	if o1 != o2 {
		goto b6
	}
	o4 = m.Env.PyDict_SetItem(m, b, hQ, ao)
	a = m.M
	hR = o4
b7:
	hS = 0
	if hS <= hR {
		goto b8
	}
	k = ao
	l = 494
	n = hS
	o = b
	goto c
b6:
	o5 = m.Env.PyObject_SetItem(m, b, hQ, ao)
	a = m.M
	hR = o5
	goto b7
b8:
	hT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hT {
		goto aJ
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hU
	if hU != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aJ:
	hV = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[4])))
	o7 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[55])))
	o8 = m.G8
	aE = Fn1958(m, o8, o7, o6, b)
	a = m.M
	if aE == 0 {
		t = 72
		u = 0
		v = b
		goto d
	}
	o9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	hW = 0
	hX = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[1])))
	pb = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[55])))
	pc = m.Env.PyDict_SetItem(m, pa, pb, aE)
	a = m.M
	if !(hW <= pc) {
		k = aE
		l = 72
		n = hW
		o = b
		goto c
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hY {
		goto aK
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hZ
	if hZ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h0 {
		goto aL
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h1
	if h1 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aL:
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		goto g
	}
	h2 = 0
	h3 = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[1])))
	pe = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[105])))
	pf = m.Env.PyDict_SetItem(m, pd, pe, a1)
	a = m.M
	if !(h2 <= pf) {
		t = 1
		u = h2
		v = a1
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < h4 {
		goto i
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = h5
	if h5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto i
aQ:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn != 0 {
		goto i
	}
	po = m.G1
	pp = m.G3
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	m.Env.PyErr_SetString(m, pq, po+38798)
	a = m.M
	goto i
aS:
	iB = 0
	goto aT
}
func Fn2131(m *base.Module, l0 int32) int32 {
	a := m.M
	var k4, W, ez, k5, di, k6, bD, eA, eB, k7, k8, k9, eC, X, la, eD int32
	var lb, eE, lc, ld, Y, L, eF, eG, le, lf, dj, dk, eH, eI, eJ, eK int32
	var eL, bE, bi, eM, eN, eO, eP, eQ, eR, eS, bj, aY, y, b, d, i int32
	var h, f, e, s, N, O, P, Q, R, S, k, l, lg, lh, li, lj int32
	var eT, eU, eV, lk, dl, ll, bF, eW, eX, lm, ln, lo, eY, eZ, e0, e1 int32
	var Z, lp, e2, lq, e3, lr, ls, aa, dm, e4, e5, lt, lu, dn, do, e6 int32
	var e7, e8, e9, bG, bk, fa, fb, bl, fc, fd, fe, ff, fg, lv, dp, lw int32
	var bH, fh, fi, lx, ly, lz, fj, ab, lA, fk, lB, fl, lC, lD, ac, fm int32
	var fn, fo, lE, lF, dq, dr, fp, fq, fr, fs, bI, bm, ft, fu, bJ, fv int32
	var fw, fx, fy, ds, fz, fA, fB, fC, lG, fD, lH, fE, lI, lJ, q, fF int32
	var fG, ay, lK, dt, aZ, lL, fH, du, fI, dv, fJ, lM, az, t, v, fK int32
	var lN, dw, lO, bK, fL, fM, lP, lQ, lR, fN, ad, lS, fO, lT, fP, lU int32
	var lV, ae, fQ, fR, lW, lX, dx, dy, fS, fT, fU, fV, fW, bL, bn, fX int32
	var r, fY, fZ, f0, f1, f2, lY, lZ, f3, f4, cn, f5, l1, f6, dz, f7 int32
	var f8, bM, l2, l3, l4, l5, f9, ga, l6, l7, l8, co, gb, dA, gc, gd int32
	var dB, ge, bN, bO, gf, gg, H, gh, gi, l9, dC, af, a0, ma, mb, gj int32
	var gk, gl, gm, gn, x, I, gp, gq, gr, gs, gt, mc, dD, md, bP, gu int32
	var gv, me, mf, mg, gw, ag, mh, gx, mi, gy, mj, mk, z, bo, gz, gA int32
	var gB, ml, mm, gC, dE, mn, gD, gE, mo, mp, mq, mr, ms, mt, mu, mv int32
	var gF, gG, gH, gI, mw, A, cp, gJ, dF, mx, gK, bQ, my, bR, gL, gM int32
	var gN, gO, mz, mA, dG, dH, gP, gQ, gR, gS, bp, bS, gT, gU, J, gV int32
	var gW, gX, gY, gZ, g0, cq, g1, g2, g3, mB, dI, mC, bT, g4, g5, mD int32
	var mE, mF, g6, ah, mG, mH, dJ, dK, g7, g8, g9, ha, bU, bq, hb, hc int32
	var aA, hd, he, hf, hg, dL, hh, hi, aB, mI, dM, a1, mJ, hj, dN, hk int32
	var dO, hl, mK, u, w, aC, hm, mL, dP, mM, bV, hn, ho, mN, mO, mP int32
	var hp, T, mQ, hq, mR, hr, mS, mT, ai, cr, hs, mU, mV, dQ, dR, ht int32
	var hu, hv, hw, br, bW, hx, hy, j, hz, hA, hB, hC, hD, hE, mW, hF int32
	var mX, hG, mY, mZ, a2, aj, hH, n, hI, hJ, hK, hL, hM, m0, dS, m1 int32
	var bX, hN, hO, m2, m3, m4, hP, ak, m5, hQ, m6, hR, m7, m8, a3, bY int32
	var hS, hT, hU, hV, hW, m9, hX, na, hY, nb, nc, B, nd, bZ, ne, nf int32
	var dT, ng, nh, ni, al, nj, nk, nl, nm, nn, dU, hZ, h0, no, b0, h1 int32
	var h2, np, h3, nq, h4, nr, ns, a4, h5, cs, h6, h7, h8, h9, o, ia int32
	var nt, dV, nu, b1, ib, ic, nv, nw, nx, id, am, ny, ie, nz, ig, nA int32
	var nB, a5, b2, ih, ii, ij, ik, il, nC, im, nD, in, nE, nF, g, nG int32
	var io, nH, ip, nI, nJ, c, b3, nK, iq, nL, nM, dW, ir, nN, is, an int32
	var nO, nP, nQ, nR, nS, ct, it, iu, nT, iv, nU, cu, dX, iw, ix, iy int32
	var iz, iA, b4, iB, iC, dY, dZ, d0, nV, nW, iD, iE, nX, d1, iF, nY int32
	var iG, ao, nZ, n0, n1, n2, n3, cv, iH, iI, n4, n5, n6, n7, n8, iJ int32
	var n9, oa, ob, oc, od, iK, oe, of, og, oh, ap, oi, oj, ok, ol, om int32
	var cw, iL, iM, d2, d3, aD, iN, d4, on, iO, a6, aE, oo, iP, op, oq int32
	var or, os, ot, d5, iQ, d6, iR, ou, iS, d7, iT, ov, ow, d8, iU, iV int32
	var cx, iW, iX, iY, cy, iZ, i0, i1, i2, i3, i4, ox, oy, oz, oA, oB int32
	var oC, oD, p, i5, i6, i7, i8, i9, ja, cz, jb, jc, jd, je, jf, jg int32
	var jh, cA, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, U, V int32
	var ju, jv, jw, jx, jy, jz, jA, jB, d9, ea, eb, C, D, E, F, G int32
	var jC, cB, jD, jE, jF, jG, jH, jI, ec, ed, ee, ef, jJ, b5, b6, b7 int32
	var b8, jK, jL, jM, oE, jN, jO, oF, oG, oH, jP, eg, jQ, jR, cC, jS int32
	var jT, jU, jV, jW, eh, oI, jX, a7, aF, oJ, jY, oK, oL, oM, oN, oO int32
	var ei, jZ, ej, j0, oP, j1, ek, j2, oQ, oR, el, j3, j4, cD, j5, j6 int32
	var j7, cE, j8, j9, ka, kb, kc, kd, em, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ke, cF, kf, kg, kh, ki, kj, kk, kl, km, kn, ko int32
	var kp, kq, aG, aq, K, ar, as, at, au, aH, aI, aJ, aK, aL, aM, av int32
	var aw, ax, oS, kr, oT, ks, oU, oV, ck, kt, ku, kv, kw, kx, ky, kz int32
	var kA, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, cG, kB, kC int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, kD, kE, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, kF, kG, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, a8, a9, kH, kI, kJ, kK, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, kL, dg, ba, bb, bc, bd, be, bf, bg, bh, dh, kM, kN int32
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1 int32
	var oW, oX, k2, k3 int64
	var oY, oZ, o0, cl, cm float64
	_, _, _, _ = l5, l8, oB, oH
	k4 = m.G0
	W = k4 - 64
	m.G0 = W
	ez = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[106])))
	di = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[107])))
	k6 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, k5, di, k6)
	a = m.M
	if bD == 0 {
		goto bS
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eA {
		X = bD
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eA + 1
	X = bD
aB:
	la = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[108])))
	lb = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if eE == 0 {
		goto bT
	}
	lc = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, X, eD)
	a = m.M
	Y = lc
bU:
	if Y != 0 {
		goto bV
	}
	L = 0
	cT = W
	cU = X
	cV = 63
	cW = L
	cX = L
	cY = L
	cZ = L
	c0 = L
	c1 = L
	c2 = L
	c3 = L
	c4 = L
	c5 = L
bW:
	kF = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < kF {
		c6 = cT
		c7 = cV
		c8 = cW
		c9 = cX
		da = cY
		db = cZ
		dc = c0
		dd = c1
		de = c2
		df = c3
		a8 = c4
		a9 = c5
		goto y
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = kG
	if kG != 0 {
		c6 = cT
		c7 = cV
		c8 = cW
		c9 = cX
		da = cY
		db = cZ
		dc = c0
		dd = c1
		de = c2
		df = c3
		a8 = c4
		a9 = c5
		goto y
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	c6 = cT
	c7 = cV
	c8 = cW
	c9 = cX
	da = cY
	db = cZ
	dc = c0
	dd = c1
	de = c2
	df = c3
	a8 = c4
	a9 = c5
y:
	if a9 == 0 {
		goto z
	}
	kH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kH {
		goto z
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kI
	if kI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
z:
	if a8 == 0 {
		goto A
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kJ {
		goto A
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kK
	if kK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
A:
	aO = c6
	aP = c7
	aQ = c8
	aR = dc
	aS = dd
	aT = de
	aU = df
	aV = c9
	aW = db
	aX = da
e:
	kL = m.G1
	Fn2077(m, kL+50655, aP, kL+2055)
	a = m.M
	dg = aO
	ba = aQ
	bb = aR
	bc = aS
	bd = aT
	be = aU
	bf = aV
	bg = aW
	bh = aX
	dh = 0
B:
	if ba == 0 {
		goto C
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kM {
		goto C
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kN
	if kN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
C:
	if bf == 0 {
		goto D
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kO {
		goto D
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kP
	if kP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
D:
	if bh == 0 {
		goto E
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kQ {
		goto E
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kR
	if kR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
E:
	if bg == 0 {
		goto F
	}
	kS = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kS {
		goto F
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kT
	if kT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
F:
	if bb == 0 {
		goto G
	}
	kU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kU {
		goto G
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kV
	if kV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
G:
	if bc == 0 {
		goto H
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kW {
		goto H
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kX
	if kX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
H:
	if bd == 0 {
		goto I
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kY {
		goto I
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kZ
	if kZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
I:
	if be == 0 {
		goto J
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < k0 {
		goto J
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = k1
	if k1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
J:
	m.G0 = dg + 64
	return dh
K:
	aN = 0
	aO = W
	aP = 63
	aQ = aN
	aR = aN
	aS = aN
	aT = aN
	aU = aN
	aV = aN
	aW = aN
	aX = aN
	goto e
bS:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto bX
	}
	k7 = m.G17
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_GivenExceptionMatches(m, eB, k8)
	a = m.M
	if k9 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	eC = Fn2079(m, di)
	a = m.M
	if eC == 0 {
		goto K
	}
	X = eC
	goto aB
bT:
	ld = m.Env.PyObject_GetAttr(m, X, eD)
	a = m.M
	Y = ld
	goto bU
bV:
	eF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eF {
		goto aC
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eG
	if eG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	le = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lf = m.G22
	if le == lf {
		goto bY
	}
	eL = W + 60
	bE = Y
	bi = 0
	eM = -2147483648
bZ:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(W)+60)) = eN
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = bi
	eO = Fn2080(m, bE, eL, eM)
	a = m.M
	if bi == eN {
		goto L
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eP {
		goto L
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eQ
	if eQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
L:
	eR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eR {
		goto aD
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eS
	if eS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aD:
	if eO == 0 {
		goto K
	}
	bj = W + 60
	aY = 0
	y = l0
	b = W
	d = eO
	i = aY
	h = aY
	f = aY
	e = aY
	s = aY
	N = bj
	O = bj
	P = bj
	Q = bj
	R = bj
	S = bj
	k = aY
	l = aY
M:
	lg = m.G12
	if d == lg {
		goto aE
	}
	lh = m.G11
	if d == lh {
		goto aE
	}
	li = m.G5
	if d != li {
		goto b0
	}
aE:
	lj = m.G12
	eU = base.B2i32(d == lj)
b1:
	if eU == 0 {
		goto b2
	}
	eV = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[106])))
	dl = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[107])))
	ll = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, lk, dl, ll)
	a = m.M
	if bF == 0 {
		goto b3
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eW {
		Z = bF
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eW + 1
	Z = bF
aF:
	lp = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[109])))
	lq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if e3 == 0 {
		goto b4
	}
	lr = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, Z, e2)
	a = m.M
	aa = lr
b5:
	if aa != 0 {
		goto b6
	}
	dm = 0
	cH = dm
	cI = Z
	cJ = 66
	cK = s
	cL = l
	cM = k
	cN = i
	cO = h
	cP = f
	cQ = e
	cR = dm
	cS = dm
b7:
	kD = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kD {
		bs = cH
		bt = cJ
		bu = cK
		bv = cL
		bw = cM
		bx = cN
		by = cO
		bz = cP
		bA = cQ
		bB = cR
		bC = cS
		goto l
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kE
	if kE != 0 {
		bs = cH
		bt = cJ
		bu = cK
		bv = cL
		bw = cM
		bx = cN
		by = cO
		bz = cP
		bA = cQ
		bB = cR
		bC = cS
		goto l
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	bs = cH
	bt = cJ
	bu = cK
	bv = cL
	bw = cM
	bx = cN
	by = cO
	bz = cP
	bA = cQ
	bB = cR
	bC = cS
l:
	if bs == 0 {
		c6 = b
		c7 = bt
		c8 = d
		c9 = bu
		da = bv
		db = bw
		dc = bx
		dd = by
		de = bz
		df = bA
		a8 = bB
		a9 = bC
		goto y
	}
	cT = b
	cU = bs
	cV = bt
	cW = d
	cX = bu
	cY = bv
	cZ = bw
	c0 = bx
	c1 = by
	c2 = bz
	c3 = bA
	c4 = bB
	c5 = bC
	goto bW
bY:
	dj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < eH {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = eH + 1
b8:
	eI = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < eI {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = eI + 1
b9:
	eJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eJ {
		goto aG
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eK
	if eK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aG:
	eL = W + 56
	bE = dj
	bi = dk
	eM = 1
	goto bZ
aH:
	kB = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kB {
		goto aI
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kC
	if kC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aI:
	if eo == 0 {
		bs = en
		bt = ep
		bu = eq
		bv = er
		bw = es
		bx = et
		by = eu
		bz = ev
		bA = ew
		bB = ex
		bC = ey
		goto l
	}
	cH = en
	cI = eo
	cJ = ep
	cK = eq
	cL = er
	cM = es
	cN = et
	cO = eu
	cP = ev
	cQ = ew
	cR = ex
	cS = ey
	goto b7
aJ:
	kA = 0
	en = kx
	eo = ky
	ep = kz
	eq = s
	er = l
	es = k
	et = i
	eu = h
	ev = f
	ew = e
	ex = kA
	ey = kA
	cG = bl
	goto aH
aK:
	kx = 0
	ky = kv
	kz = kw
	goto aJ
ca:
	kv = 0
	kw = 66
	goto aK
b0:
	eT = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= eT {
		eU = eT
		goto b1
	}
	aO = b
	aP = 65
	aQ = d
	aR = i
	aS = h
	aT = f
	aU = e
	aV = s
	aW = k
	aX = l
	goto e
b2:
	eZ = m.G5
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < e0 {
		dg = b
		ba = d
		bb = i
		bc = h
		bd = f
		be = e
		bf = s
		bg = k
		bh = l
		dh = eZ
		goto B
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = e0 + 1
	dg = b
	ba = d
	bb = i
	bc = h
	bd = f
	be = e
	bf = s
	bg = k
	bh = l
	dh = e1
	goto B
b3:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto aL
	}
	lm = m.G17
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = m.Env.PyErr_GivenExceptionMatches(m, eX, ln)
	a = m.M
	if lo != 0 {
		goto cb
	}
	aO = b
	aP = 66
	aQ = d
	aR = i
	aS = h
	aT = f
	aU = e
	aV = s
	aW = k
	aX = l
	goto e
aL:
	eY = Fn2079(m, dl)
	a = m.M
	if eY != 0 {
		Z = eY
		goto aF
	}
	aO = b
	aP = 66
	aQ = d
	aR = i
	aS = h
	aT = f
	aU = e
	aV = s
	aW = k
	aX = l
	goto e
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
b4:
	ls = m.Env.PyObject_GetAttr(m, Z, e2)
	a = m.M
	aa = ls
	goto b5
b6:
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e4 {
		goto aM
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e5
	if e5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aM:
	lt = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	lu = m.G22
	if lt == lu {
		goto cc
	}
	bG = aa
	bk = 0
	fa = -2147483647
	fb = N
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = Fn2080(m, bG, fb, fa)
	a = m.M
	if bk == 0 {
		goto N
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fc {
		goto N
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fd
	if fd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
N:
	fe = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fe {
		goto aN
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ff
	if ff != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aN:
	if bl != 0 {
		goto ce
	}
	aO = b
	aP = 66
	aQ = d
	aR = i
	aS = h
	aT = f
	aU = e
	aV = s
	aW = k
	aX = l
	goto e
cc:
	dn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	do = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < e6 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = e6 + 1
cf:
	e7 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < e7 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = e7 + 1
cg:
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e8 {
		goto aO
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e9
	if e9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aO:
	bG = dn
	bk = do
	fa = 2
	fb = b + 56
	goto cd
ce:
	fg = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[106])))
	dp = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[107])))
	lw = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, lv, dp, lw)
	a = m.M
	if bH == 0 {
		goto ch
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fh {
		ab = bH
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fh + 1
	ab = bH
aP:
	lA = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[109])))
	lB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if fl == 0 {
		goto ci
	}
	lC = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, ab, fk)
	a = m.M
	ac = lC
cj:
	fm = 66
	if ac != 0 {
		goto ck
	}
	kx = 0
	ky = ab
	kz = fm
	goto aJ
aQ:
	goto ca
ch:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto cl
	}
	lx = m.G17
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, fi, ly)
	a = m.M
	if lz == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	fj = Fn2079(m, dp)
	a = m.M
	if fj == 0 {
		goto aQ
	}
	ab = fj
	goto aP
ci:
	lD = m.Env.PyObject_GetAttr(m, ab, fk)
	a = m.M
	ac = lD
	goto cj
ck:
	fn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fn {
		goto aR
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fo
	if fo != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aR:
	lE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	lF = m.G22
	if lE == lF {
		goto cm
	}
	bI = ac
	bm = 0
	ft = -2147483647
	fu = O
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	bJ = Fn2080(m, bI, fu, ft)
	a = m.M
	if bm == 0 {
		goto O
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fv {
		goto O
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fw
	if fw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
O:
	fx = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fx {
		goto aS
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fy
	if fy != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aS:
	ds = 0
	if bJ == ds {
		kv = ds
		kw = fm
		goto aK
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fz {
		goto aT
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fA
	if fA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aT:
	fB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fB {
		goto aU
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fC
	if fC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aU:
	if bl == bJ {
		goto co
	}
	aG = y
	aq = b
	K = d
	ar = s
	as = l
	at = k
	au = e
	aH = N
	aI = O
	aJ = P
	aK = Q
	aL = R
	aM = S
	av = i
	aw = f
	ax = h
j:
	oS = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[110])))
	oT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(oT)+72))
	if ks == 0 {
		goto cp
	}
	oU = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, K, kr)
	a = m.M
	ck = oU
cq:
	if ck != 0 {
		goto cr
	}
	aO = aq
	aP = 89
	aQ = K
	aR = av
	aS = ax
	aT = aw
	aU = au
	aV = ar
	aW = at
	aX = as
	goto e
cm:
	dq = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < fp {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = fp + 1
cs:
	fq = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < fq {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = fq + 1
ct:
	fr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fr {
		goto aV
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fs
	if fs != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aV:
	bI = dq
	bm = dr
	ft = 2
	fu = b + 56
	goto cn
co:
	lG = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[111])))
	lH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(lH)+72))
	if fE == 0 {
		goto cu
	}
	lI = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, d, fD)
	a = m.M
	q = lI
cv:
	if q != 0 {
		goto cw
	}
	aO = b
	aP = 67
	aQ = d
	aR = i
	aS = h
	aT = f
	aU = e
	aV = s
	aW = k
	aX = l
	goto e
cu:
	lJ = m.Env.PyObject_GetAttr(m, d, fD)
	a = m.M
	q = lJ
	goto cv
cw:
	if s == 0 {
		goto P
	}
	fF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fF {
		goto P
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fG
	if fG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	dt = lK
cx:
	aZ = *(*int32)(unsafe.Add(a, uint32(dt)))
	if aZ == 0 {
		goto cy
	}
	lL = m.G5
	if aZ != lL {
		goto cz
	}
cy:
	fH = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if fH != 0 {
		dt = fH
		goto cx
	}
	du = 0
	az = du
	t = du
	v = du
cA:
	fK = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[106])))
	dw = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[107])))
	lO = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, lN, dw, lO)
	a = m.M
	if bK == 0 {
		goto cB
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fL {
		ad = bK
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fL + 1
	ad = bK
aW:
	lS = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[112])))
	lT = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lT)+72))
	if fP == 0 {
		goto cC
	}
	lU = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, ad, fO)
	a = m.M
	ae = lU
cD:
	if ae == 0 {
		cC = ad
		goto aX
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fQ {
		goto aY
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fR
	if fR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aY:
	lW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	lX = m.G22
	if lW == lX {
		goto cE
	}
	fW = -2147483647
	bL = ae
	bn = 0
	fX = P
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	r = Fn2080(m, bL, fX, fW)
	a = m.M
	if bn == 0 {
		goto Q
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fY {
		goto Q
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fZ
	if fZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
Q:
	f0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f0 {
		goto aZ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = f1
	if f1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aZ:
	if r == 0 {
		goto d
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	lY = m.G32
	if f2 == lY {
		goto cG
	}
	lZ = m.G37
	if f2 != lZ {
		goto cH
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if f3 != 2 {
		bM = f3
		goto a0
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < f5 {
		f6 = f4
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = f5 + 1
	l1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f6 = l1
cI:
	dz = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if f7 <= 1073741823 {
		gd = cn
		dB = dz
		ge = f7
		goto a1
	}
	bN = cn
	bO = dz
a2:
	gf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gf {
		x = bN
		I = bO
		goto m
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gg
	if gg == 0 {
		gl = r
		gm = bN
		gn = bO
		goto a3
	}
	x = bN
	I = bO
m:
	if l == 0 {
		goto R
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gp {
		goto R
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gq
	if gq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	if k == 0 {
		goto S
	}
	gr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gr {
		goto S
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gs
	if gs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	gt = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[106])))
	dD = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[107])))
	md = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, mc, dD, md)
	a = m.M
	if bP == 0 {
		goto cJ
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gu {
		ag = bP
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gu + 1
	ag = bP
a4:
	mh = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[113])))
	mi = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(mi)+72))
	if gy == 0 {
		goto cK
	}
	mj = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, ag, gx)
	a = m.M
	z = mj
cL:
	bo = 75
	if z == 0 {
		ee = bo
		ef = ag
		goto T
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gz {
		goto a5
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gA
	if gA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a5:
	gB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ml = m.G24
	mm = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[114])))
	if gB != ml {
		goto cM
	}
	dE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dE&1 == 0 {
		goto cN
	}
	mn = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	A = mn
k:
	cp = 0
	if A != 0 {
		goto cO
	}
	b5 = cp
	b6 = bo
	b7 = z
	b8 = 0
n:
	b9 = b5
	ca = b6
	cb = x
	cc = I
	cd = i
	ce = h
	cf = f
	cg = e
	ch = b7
	ci = b8
	cj = 0
U:
	ke = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	cF = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = az
	if cF == 0 {
		goto V
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kf {
		goto V
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kg
	if kg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
V:
	if t == 0 {
		goto W
	}
	kh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kh {
		goto W
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ki
	if ki != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	if v == 0 {
		goto X
	}
	kj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kj {
		goto X
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kk
	if kk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	if cj == 0 {
		bs = b9
		bt = ca
		bu = q
		bv = cb
		bw = cc
		bx = cd
		by = ce
		bz = cf
		bA = cg
		bB = ch
		bC = ci
		goto l
	}
	en = b9
	eo = ds
	ep = ca
	eq = q
	er = cb
	es = cc
	et = cd
	eu = ce
	ev = cf
	ew = cg
	ex = ch
	ey = ci
	cG = cj
	goto aH
cz:
	fI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fI {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fI + 1
cP:
	dv = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < fJ {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = fJ + 1
cQ:
	lM = m.Env.PyException_GetTraceback(m, aZ)
	a = m.M
	az = aZ
	t = dv
	v = lM
	goto cA
a6:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	aG = y
	aq = b
	K = d
	ar = q
	as = kl
	at = km
	au = kn
	aH = N
	aI = O
	aJ = P
	aK = Q
	aL = R
	aM = S
	av = ko
	aw = kp
	ax = kq
	goto j
d:
	eh = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	oI = m.G41
	jX = 0
	if eh == jX {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(oI)))
	if a7 != aF {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = 0
	cD = eh
cS:
	j5 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < j5 {
		goto Y
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = j6
	if j6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
Y:
	j7 = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	cE = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = az
	if cE == 0 {
		goto Z
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < j8 {
		goto Z
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = j9
	if j9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
Z:
	if t == 0 {
		goto aa
	}
	ka = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ka {
		goto aa
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kb
	if kb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	if v == 0 {
		goto a7
	}
	kc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kc {
		goto a7
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kd
	if kd == 0 {
		kl = l
		km = k
		kn = e
		ko = i
		kp = f
		kq = h
		goto a6
	}
a7:
	aG = y
	aq = b
	K = d
	ar = q
	as = l
	at = k
	au = e
	aH = N
	aI = O
	aJ = P
	aK = Q
	aL = R
	aM = S
	av = i
	aw = f
	ax = h
	goto j
cB:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto cT
	}
	lP = m.G17
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_GivenExceptionMatches(m, fM, lQ)
	a = m.M
	if lR == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	fN = Fn2079(m, dw)
	a = m.M
	if fN == 0 {
		goto d
	}
	ad = fN
	goto aW
cC:
	lV = m.Env.PyObject_GetAttr(m, ad, fO)
	a = m.M
	ae = lV
	goto cD
a8:
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
	goto d
p:
	jU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jU {
		goto d
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jV
	if jV != 0 {
		goto d
	}
	jW = r
	goto a8
aX:
	jS = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jS {
		goto d
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jT
	if jT != 0 {
		goto d
	}
	jW = cC
	goto a8
cE:
	dx = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < fS {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = fS + 1
cU:
	fT = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < fT {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = fT + 1
cV:
	fU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fU {
		goto a9
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fV
	if fV != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a9:
	fW = 2
	bL = dx
	bn = dy
	fX = b + 56
	goto cF
ba:
	jQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jQ {
		goto bb
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jR
	if jR != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bb:
	if eg == 0 {
		goto d
	}
	cC = eg
	goto aX
bc:
	jL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jL {
		goto bd
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jM
	if jM != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bd:
	oE = Fn2139(m)
	a = m.M
	if oE != 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jK
	jN = m.G1
	if af != 0 {
		goto cX
	}
	jO = 21106
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jN + jO
	oF = m.G26
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, jN+41674, b+48)
	a = m.M
cW:
	jP = 0
	if af == jP {
		goto d
	}
	eg = jP
	goto ba
T:
	jJ = 0
	b5 = jJ
	b6 = ee
	b7 = jJ
	b8 = ef
	goto n
be:
	ee = 75
	ef = 0
	goto T
cZ:
	gH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if gD != 0 {
		goto c0
	}
	gI = gH
c1:
	mw = m.Env.PyLong_FromLong(m, gI+-1)
	a = m.M
	A = mw
	goto k
c2:
	gF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gF {
		goto bf
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gG
	if gG != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bf:
	eg = H
	goto ba
a3:
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
	x = gm
	I = gn
	goto m
cH:
	H = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if H == 0 {
		goto p
	}
	gh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gh {
		goto bg
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gi
	if gi != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bg:
	l9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(l9)+112))
	af = m.T0[dC].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if af != 0 {
		goto c3
	}
	jK = 0
	goto bc
a1:
	*(*int32)(unsafe.Add(a, uint32(dB))) = ge + 1
	bN = gd
	bO = dB
	goto a2
c4:
	co = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gb {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = gb + 1
c5:
	dA = *(*int32)(unsafe.Add(a, uint32(r)+20))
	gc = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741824 <= gc {
		bN = co
		bO = dA
		goto a2
	}
	gd = co
	dB = dA
	ge = gc
	goto a1
a0:
	if bM < 3 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l2 = m.G1
	l3 = m.G26
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_Format(m, l4, l2+104471, b+16)
	a = m.M
	goto p
cG:
	f8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if f8 == 2 {
		goto c4
	}
	bM = f8
	goto a0
c6:
	if bM < 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	f9 = m.G1
	if bM != 0 {
		goto c7
	}
	ga = 21106
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f9 + ga
	l6 = m.G26
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = m.Env.PyErr_Format(m, l7, f9+41674, b+32)
	a = m.M
	goto p
c7:
	ga = 104795
	goto c8
c3:
	a0 = m.T0[dC].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if a0 == 0 {
		jK = 1
		goto bc
	}
	ma = m.T0[dC].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	mb = Fn2132(m, ma)
	a = m.M
	if mb < 0 {
		goto c2
	}
	gj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gj {
		x = af
		I = a0
		goto m
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gk
	if gk != 0 {
		x = af
		I = a0
		goto m
	}
	gl = H
	gm = af
	gn = a0
	goto a3
cJ:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto c9
	}
	me = m.G17
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = m.Env.PyErr_GivenExceptionMatches(m, gv, mf)
	a = m.M
	if mg == 0 {
		goto be
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	gw = Fn2079(m, dD)
	a = m.M
	if gw == 0 {
		goto be
	}
	ag = gw
	goto a4
cK:
	mk = m.Env.PyObject_GetAttr(m, ag, gx)
	a = m.M
	z = mk
	goto cL
cM:
	mt = m.G23
	if gB != mt {
		goto da
	}
	oY = *(*float64)(unsafe.Add(a, uint32(q)+8))
	mu = m.Env.PyFloat_FromDouble(m, base.F64_add(oY, float64(-1)))
	a = m.M
	A = mu
	goto k
cN:
	gD = dE & 2
	gE = int32(uint32(dE) >> 3)
	if gE == 1 {
		goto cZ
	}
	if gE != 2 {
		goto db
	}
	oW = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	oX = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	k2 = oW<<30 | oX
	if gD != 0 {
		goto dc
	}
	k3 = k2
dd:
	mo = m.Env.PyLong_FromLongLong(m, k3+-1)
	a = m.M
	A = mo
	goto k
db:
	mp = m.G24
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+48))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+4))
	ms = m.T0[mr].(func(*base.Module, int32, int32) int32)(m, q, gC)
	a = m.M
	A = ms
	goto k
dc:
	k3 = 0 - k2
	goto dd
da:
	mv = m.Env.PyNumber_Subtract(m, q, gC)
	a = m.M
	A = mv
	goto k
c0:
	gI = 0 - gH
	goto c1
cO:
	gJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gJ)+56))
	if dF == 0 {
		goto bh
	}
	mx = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if mx == 0 {
		goto bh
	}
	gK = m.G5
	bQ = m.Env.PySlice_New(m, A, gK, gK)
	a = m.M
	if bQ == 0 {
		b5 = cp
		b6 = bo
		b7 = z
		b8 = A
		goto n
	}
	my = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	bR = m.T0[my].(func(*base.Module, int32, int32) int32)(m, x, bQ)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gL {
		goto bi
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gM
	if gM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bi:
	if bR == 0 {
		b5 = cp
		b6 = bo
		b7 = z
		b8 = A
		goto n
	}
	gN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gN {
		goto bj
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gO
	if gO != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bj:
	mz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mA = m.G22
	if mz == mA {
		goto de
	}
	bp = 0
	bS = z
	gT = -2147483647
	gU = Q
df:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bp
	J = Fn2080(m, bS, gU, gT)
	a = m.M
	if bp == 0 {
		goto ab
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gV {
		goto ab
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gW
	if gW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ab:
	gX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gX {
		goto bk
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gY
	if gY != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bk:
	gZ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gZ {
		goto bl
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = g0
	if g0 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bl:
	cq = 0
	if J == cq {
		ee = bo
		ef = cq
		goto T
	}
	if i == 0 {
		goto ac
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g1 {
		goto ac
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g2
	if g2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	g3 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[106])))
	dI = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[115])))
	mC = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, mB, dI, mC)
	a = m.M
	if bT == 0 {
		goto dg
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < g4 {
		ah = bT
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = g4 + 1
	ah = bT
bm:
	mG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mH = m.G22
	if mG == mH {
		goto dh
	}
	bU = ah
	bq = 0
	hb = -2147483647
	hc = R
di:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	aA = Fn2080(m, bU, hc, hb)
	a = m.M
	if bq == 0 {
		goto ad
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hd {
		goto ad
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = he
	if he != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ad:
	hf = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hf {
		goto bn
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hg
	if hg != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bn:
	dL = 0
	if aA == dL {
		ec = dL
		goto ae
	}
	if h == 0 {
		goto af
	}
	hh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hh {
		goto af
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hi
	if hi != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mI = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	dM = mI
dj:
	a1 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if a1 == 0 {
		goto dk
	}
	mJ = m.G5
	if a1 != mJ {
		goto dl
	}
dk:
	hj = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if hj != 0 {
		dM = hj
		goto dj
	}
	dN = 0
	u = dN
	w = dN
	aC = dN
dm:
	hm = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[106])))
	dP = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[116])))
	mM = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, mL, dP, mM)
	a = m.M
	if bV == 0 {
		goto dn
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hn {
		T = bV
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = hn + 1
	T = bV
bo:
	mQ = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[117])))
	mR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if hr == 0 {
		goto do
	}
	mS = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, T, hq)
	a = m.M
	ai = mS
dp:
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if ai == 0 {
		goto dq
	}
	if 1073741823 < cr {
		goto bp
	}
	hs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hs
	if hs != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bp:
	mU = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	mV = m.G22
	if mU == mV {
		goto dr
	}
	br = 0
	bW = ai
	hx = S
	hy = -2147483647
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	j = Fn2080(m, bW, hx, hy)
	a = m.M
	if br == 0 {
		goto ag
	}
	hz = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hz {
		goto ag
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hA
	if hA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ag:
	hB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hB {
		goto bq
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hC
	if hC != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bq:
	if j == 0 {
		goto h
	}
	if f == 0 {
		goto ah
	}
	hD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hD {
		goto ah
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hE
	if hE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	mW = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[118])))
	mX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if hG == 0 {
		goto dt
	}
	mY = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, j, hF)
	a = m.M
	a2 = mY
du:
	aj = 0
	hH = 82
	if a2 == aj {
		ea = hH
		eb = e
		goto ai
	}
	n = Fn2133(m, a2)
	a = m.M
	if n != 0 {
		goto dv
	}
	C = a2
	D = hH
	E = aj
	F = e
	G = j
c:
	jC = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	cB = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = aC
	if cB == 0 {
		goto aj
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jD {
		goto aj
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jE
	if jE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aj:
	if u == 0 {
		goto ak
	}
	jF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jF {
		goto ak
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jG
	if jG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ak:
	if w == 0 {
		goto al
	}
	jH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jH {
		goto al
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jI
	if jI != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	b9 = C
	ca = D
	cb = x
	cc = I
	cd = J
	ce = aA
	cf = G
	cg = F
	ch = 0
	ci = dL
	cj = E
	goto U
ae:
	ed = 0
	b9 = ed
	ca = 76
	cb = x
	cc = I
	cd = J
	ce = h
	cf = f
	cg = e
	ch = ed
	ci = ec
	cj = ed
	goto U
ai:
	C = 0
	D = ea
	E = aj
	F = eb
	G = j
	goto c
am:
	C = 0
	D = d9
	E = aj
	F = n
	G = j
	goto c
br:
	d9 = 83
	goto am
bs:
	ea = 86
	eb = o
	goto ai
q:
	dg = b
	ba = d
	bb = J
	bc = aA
	bd = j
	be = o
	bf = q
	bg = I
	bh = x
	dh = J
	goto B
dw:
	jA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jA {
		goto q
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jB
	if jB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto q
f:
	if t == 0 {
		goto an
	}
	ju = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ju {
		goto an
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jv
	if jv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	if az == 0 {
		goto ao
	}
	jw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jw {
		goto ao
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jx
	if jx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ao:
	if v == 0 {
		aG = y
		aq = b
		K = d
		ar = q
		as = x
		at = I
		au = U
		aH = N
		aI = O
		aJ = P
		aK = Q
		aL = R
		aM = S
		av = J
		aw = V
		ax = aA
		goto j
	}
	jy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jy {
		aG = y
		aq = b
		K = d
		ar = q
		as = x
		at = I
		au = U
		aH = N
		aI = O
		aJ = P
		aK = Q
		aL = R
		aM = S
		av = J
		aw = V
		ax = aA
		goto j
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jz
	if jz != 0 {
		aG = y
		aq = b
		K = d
		ar = q
		as = x
		at = I
		au = U
		aH = N
		aI = O
		aJ = P
		aK = Q
		aL = R
		aM = S
		av = J
		aw = V
		ax = aA
		goto j
	}
	kl = x
	km = I
	kn = U
	ko = J
	kp = V
	kq = aA
	goto a6
bt:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	U = js
	V = jt
	goto f
bu:
	if u == 0 {
		goto ap
	}
	jm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jm {
		goto ap
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jn
	if jn != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ap:
	if aC == 0 {
		goto aq
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jo {
		goto aq
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jp
	if jp != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aq:
	if w == 0 {
		U = o
		V = j
		goto f
	}
	jq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jq {
		U = o
		V = j
		goto f
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jr
	if jr != 0 {
		U = o
		V = j
		goto f
	}
	js = o
	jt = j
	goto bt
a:
	i5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i5 {
		goto bv
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i6
	if i6 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bv:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i7 {
		goto bw
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i8
	if i8 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bw:
	if p == 0 {
		goto bu
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < i9 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = i9 + 1
dx:
	ja = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = aC
	if cz == 0 {
		goto ar
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jb {
		goto ar
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jc
	if jc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ar:
	if u == 0 {
		goto as
	}
	jd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jd {
		goto as
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = je
	if je != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	if w == 0 {
		goto at
	}
	jf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jf {
		goto at
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jg
	if jg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	jh = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	cA = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = az
	if cA == 0 {
		goto au
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ji {
		goto au
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jj
	if jj != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
au:
	if t == 0 {
		goto av
	}
	jk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jk {
		goto av
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jl
	if jl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	if v != 0 {
		goto dw
	}
	goto q
b:
	p = 0
	goto a
r:
	C = g
	D = b2
	E = c
	F = o
	G = j
	goto c
s:
	C = iO
	D = 78
	E = 0
	F = e
	G = f
	goto c
dy:
	oC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	oD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = base.B2i32(oC-oD == 0)
	goto a
bh:
	ox = *(*int32)(unsafe.Add(a, uint32(gJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ox
	oy = m.G1
	oz = m.G13
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_Format(m, oA, oy+52717, b)
	a = m.M
	b5 = cp
	b6 = bo
	b7 = z
	b8 = A
	goto n
de:
	dG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < gP {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = gP + 1
dz:
	gQ = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < gQ {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = gQ + 1
dA:
	gR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gR {
		goto bx
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gS
	if gS != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bx:
	bp = dH
	bS = dG
	gT = 2
	gU = b + 56
	goto df
dg:
	g5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g5 == 0 {
		goto dB
	}
	mD = m.G17
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_GivenExceptionMatches(m, g5, mE)
	a = m.M
	if mF == 0 {
		ec = cq
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	g6 = Fn2079(m, dI)
	a = m.M
	if g6 == 0 {
		ec = cq
		goto ae
	}
	ah = g6
	goto bm
dh:
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < g7 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = g7 + 1
dC:
	g8 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < g8 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = g8 + 1
dD:
	g9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g9 {
		goto by
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ha
	if ha != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
by:
	bU = dJ
	bq = dK
	hb = 2
	hc = b + 56
	goto di
dl:
	hk = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hk {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hk + 1
dE:
	dO = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hl {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = hl + 1
dF:
	mK = m.Env.PyException_GetTraceback(m, a1)
	a = m.M
	u = dO
	w = mK
	aC = a1
	goto dm
h:
	d4 = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	on = m.G60
	iO = 0
	if d4 == iO {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(on)))
	if a6 != aE {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = 0
	cx = d4
dH:
	iW = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iW {
		goto aw
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iX
	if iX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aw:
	iY = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	cy = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = aC
	if cy == 0 {
		goto ax
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iZ {
		goto ax
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = i0
	if i0 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ax:
	if u == 0 {
		goto ay
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < i1 {
		goto ay
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = i2
	if i2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	if w != 0 {
		goto dI
	}
	U = e
	V = f
	goto f
dn:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto dJ
	}
	mN = m.G17
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, ho, mO)
	a = m.M
	if mP == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	hp = Fn2079(m, dP)
	a = m.M
	if hp == 0 {
		goto h
	}
	T = hp
	goto bo
do:
	mT = m.Env.PyObject_GetAttr(m, T, hq)
	a = m.M
	ai = mT
	goto dp
dq:
	if 1073741823 < cr {
		goto h
	}
	iN = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iN
	if iN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto h
dr:
	dQ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < ht {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = ht + 1
dK:
	hu = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < hu {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hu + 1
dL:
	hv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hv {
		goto bz
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hw
	if hw != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bz:
	br = dR
	bW = dQ
	hx = b + 56
	hy = 2
	goto ds
dt:
	mZ = m.Env.PyObject_GetAttr(m, j, hF)
	a = m.M
	a2 = mZ
	goto du
dv:
	hI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hI {
		goto bA
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hJ
	if hJ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bA:
	if e == 0 {
		goto az
	}
	hK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hK {
		goto az
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hL
	if hL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
az:
	hM = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[106])))
	dS = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[116])))
	m1 = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, m0, dS, m1)
	a = m.M
	if bX == 0 {
		goto dM
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hN {
		ak = bX
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = hN + 1
	ak = bX
bB:
	m5 = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[119])))
	m6 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if hR == 0 {
		goto dN
	}
	m7 = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, ak, hQ)
	a = m.M
	a3 = m7
dO:
	bY = 83
	if a3 != 0 {
		goto dP
	}
	C = 0
	D = bY
	E = ak
	F = n
	G = j
	goto c
dM:
	hO = m.Env.PyErr_Occurred(m)
	a = m.M
	if hO == 0 {
		goto dQ
	}
	m2 = m.G17
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = m.Env.PyErr_GivenExceptionMatches(m, hO, m3)
	a = m.M
	if m4 == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dQ:
	hP = Fn2079(m, dS)
	a = m.M
	if hP == 0 {
		goto br
	}
	ak = hP
	goto bB
dN:
	m8 = m.Env.PyObject_GetAttr(m, ak, hQ)
	a = m.M
	a3 = m8
	goto dO
dP:
	hS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hS {
		goto bC
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hT
	if hT != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bC:
	hU = m.Env.PyObject_IsInstance(m, n, a3)
	a = m.M
	if hU == -1 {
		C = a3
		D = bY
		E = aj
		F = n
		G = j
		goto c
	}
	hV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hV {
		goto bD
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hW
	if hW != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bD:
	if hU != 0 {
		goto dR
	}
	o = n
t:
	ia = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[106])))
	dV = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[116])))
	nu = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, nt, dV, nu)
	a = m.M
	if b1 == 0 {
		goto dS
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ib {
		am = b1
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ib + 1
	am = b1
bE:
	ny = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[120])))
	nz = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if ig == 0 {
		goto dT
	}
	nA = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, am, ie)
	a = m.M
	a5 = nA
dU:
	b2 = 86
	if a5 != 0 {
		goto dV
	}
	C = 0
	D = b2
	E = am
	F = o
	G = j
	goto c
dR:
	m9 = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[121])))
	na = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if hY == 0 {
		goto dW
	}
	nb = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, n, hX)
	a = m.M
	B = nb
dX:
	if B == 0 {
		d9 = bY
		goto am
	}
	nd = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[122])))
	ne = m.G5
	if bZ != ne {
		goto dY
	}
	nf = m.G5
	if B != nf {
		goto u
	}
	b0 = 1
v:
	h1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h1 {
		goto bF
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h2
	if h2 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bF:
	if b0 != 0 {
		goto dZ
	}
	o = n
	goto t
dW:
	nc = m.Env.PyObject_GetAttr(m, n, hX)
	a = m.M
	B = nc
	goto dX
d0:
	no = m.Env.PyUnicode_Equal(m, B, bZ)
	a = m.M
	b0 = base.B2i32(no != 0)
	goto v
u:
	al = m.Env.PyObject_RichCompare(m, B, bZ, int32(2))
	a = m.M
	if al == 0 {
		C = B
		D = bY
		E = aj
		F = n
		G = j
		goto c
	}
	nj = m.G12
	if al == nj {
		goto bG
	}
	nk = m.G11
	if al == nk {
		goto bG
	}
	nl = m.G5
	if al != nl {
		goto d1
	}
bG:
	nm = m.G12
	dU = base.B2i32(al == nm)
d2:
	hZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hZ {
		goto bH
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h0
	if h0 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bH:
	if 0 <= dU {
		b0 = dU
		goto v
	}
	C = B
	D = bY
	E = 0
	F = n
	G = j
	goto c
dY:
	dT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ng = m.G23
	if dT == ng {
		goto u
	}
	nh = m.G24
	if dT != nh {
		goto d3
	}
	if B != bZ {
		goto u
	}
	b0 = 1
	goto v
d3:
	ni = m.G25
	if dT != ni {
		goto u
	}
	if B != bZ {
		goto d0
	}
	b0 = 1
	goto v
d1:
	nn = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	dU = nn
	goto d2
dZ:
	np = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[118])))
	nq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if h4 == 0 {
		goto d4
	}
	nr = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, n, h3)
	a = m.M
	a4 = nr
d5:
	h5 = 85
	if a4 == 0 {
		d9 = h5
		goto am
	}
	cs = Fn2133(m, a4)
	a = m.M
	if cs == 0 {
		C = a4
		D = h5
		E = aj
		F = n
		G = j
		goto c
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < h6 {
		goto bI
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = h7
	if h7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bI:
	h8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h8 {
		o = cs
		goto t
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h9
	if h9 != 0 {
		o = cs
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = cs
	goto t
d4:
	ns = m.Env.PyObject_GetAttr(m, n, h3)
	a = m.M
	a4 = ns
	goto d5
dS:
	ic = m.Env.PyErr_Occurred(m)
	a = m.M
	if ic == 0 {
		goto d6
	}
	nv = m.G17
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_GivenExceptionMatches(m, ic, nw)
	a = m.M
	if nx == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d6:
	id = Fn2079(m, dV)
	a = m.M
	if id == 0 {
		goto bs
	}
	am = id
	goto bE
dT:
	nB = m.Env.PyObject_GetAttr(m, am, ie)
	a = m.M
	a5 = nB
	goto dU
dV:
	ih = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ih {
		goto bJ
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ii
	if ii != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bJ:
	ij = m.Env.PyObject_IsInstance(m, o, a5)
	a = m.M
	if ij == -1 {
		C = a5
		D = b2
		E = aj
		F = o
		G = j
		goto c
	}
	ik = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ik {
		goto bK
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = il
	if il != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bK:
	if ij == 0 {
		goto bu
	}
	nC = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[121])))
	nD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	in = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if in == 0 {
		goto d7
	}
	nE = m.T0[in].(func(*base.Module, int32, int32) int32)(m, o, im)
	a = m.M
	g = nE
d8:
	if g == 0 {
		ea = b2
		eb = o
		goto ai
	}
	nG = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[123])))
	nH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(nH)+72))
	if ip == 0 {
		goto d9
	}
	nI = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, y, io)
	a = m.M
	c = nI
ea:
	if c != 0 {
		goto eb
	}
	C = g
	D = b2
	E = aj
	F = o
	G = j
	goto c
d7:
	nF = m.Env.PyObject_GetAttr(m, o, im)
	a = m.M
	g = nF
	goto d8
d9:
	nJ = m.Env.PyObject_GetAttr(m, y, io)
	a = m.M
	c = nJ
	goto ea
eb:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nK = m.G23
	if b3 != nK {
		goto ec
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nL = m.G23
	if iq != nL {
		goto ed
	}
	oZ = *(*float64)(unsafe.Add(a, uint32(g)+8))
	o0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(oZ, o0) != 0 {
		goto b
	}
	p = 1
	goto a
g:
	if aD < 0 {
		goto r
	}
	p = aD
	goto a
aA:
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	aD = d2
	goto g
i:
	ap = m.Env.PyObject_RichCompare(m, g, c, int32(2))
	a = m.M
	if ap == 0 {
		goto r
	}
	oi = m.G12
	if ap == oi {
		goto bL
	}
	oj = m.G11
	if ap == oj {
		goto bL
	}
	ok = m.G5
	if ap != ok {
		goto ee
	}
bL:
	ol = m.G12
	cw = base.B2i32(ap == ol)
ef:
	iL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iL {
		aD = cw
		goto g
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iM
	if iM != 0 {
		aD = cw
		goto g
	}
	d2 = cw
	d3 = ap
	goto aA
ec:
	nT = m.G24
	if b3 != nT {
		goto eg
	}
	if g == c {
		p = 1
		goto a
	}
	iv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nU = m.G24
	if iv != nU {
		goto eh
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cu != dX {
		goto ei
	}
	b4 = int32(uint32(cu) >> 3)
ej:
	if b4 == 0 {
		p = 1
		goto a
	}
	if b4 == 1 {
		goto dy
	}
	iB = b4 << 2
	iC = 8
	dY = b4
	dZ = g + iB + iC
	d0 = c + iB + iC
ek:
	nV = *(*int32)(unsafe.Add(a, uint32(dZ)))
	nW = *(*int32)(unsafe.Add(a, uint32(d0)))
	iD = nV - nW
	if uint32(dY) < 2 {
		goto el
	}
	iE = -4
	if iD == 0 {
		dY = dY + -1
		dZ = dZ + iE
		d0 = d0 + iE
		goto ek
	}
el:
	p = base.B2i32(iD == 0)
	goto a
ed:
	nM = m.G24
	if iq != nM {
		goto i
	}
	cl = *(*float64)(unsafe.Add(a, uint32(g)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dW) {
		goto em
	}
	ir = 1
	nN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(cl, base.F64_convert_i32_s(nN*(ir-dW&3))) != 0 {
		goto b
	}
	p = ir
	goto a
em:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(cl)<<1) {
		goto b
	}
	is = dW & 3
	if base.F64_ge(cl, float64(0)) == 0 {
		goto en
	}
	if 1 < uint32(is) {
		goto b
	}
	if base.F64_lt(cl, float64(1.073741824e+09)) != 0 {
		goto b
	}
eo:
	an = m.Env.PyObject_RichCompare(m, g, c, int32(2))
	a = m.M
	if an == 0 {
		goto r
	}
	nO = m.G12
	if an == nO {
		goto bM
	}
	nP = m.G11
	if an == nP {
		goto bM
	}
	nQ = m.G5
	if an != nQ {
		goto ep
	}
bM:
	nR = m.G12
	ct = base.B2i32(an == nR)
eq:
	it = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < it {
		aD = ct
		goto g
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iu
	if iu == 0 {
		d2 = ct
		d3 = an
		goto aA
	}
	aD = ct
	goto g
en:
	if is == 0 {
		goto b
	}
	if base.F64_gt(cl, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto eo
ep:
	nS = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	ct = nS
	goto eq
eg:
	n4 = m.G25
	if b3 != n4 {
		goto er
	}
	if g != c {
		goto es
	}
	p = 1
	goto a
eh:
	nX = m.G23
	if iv != nX {
		goto i
	}
	cm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(d1) {
		goto et
	}
	iF = 1
	nY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_eq(cm, base.F64_convert_i32_s(nY*(iF-d1&3))) != 0 {
		p = iF
		goto a
	}
	goto b
ei:
	iw = 3
	ix = cu & iw
	if ix != dX&iw {
		p = 0
		goto a
	}
	iy = 0
	iz = 3
	iA = int32(uint32(cu) >> (uint(iz) % 32))
	if base.B2i32(iA-int32(uint32(dX)>>(uint(iz)%32)) != iy)&base.B2i32(ix != 1) != 0 {
		p = iy
		goto a
	}
	b4 = iA
	goto ej
et:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(cm)<<1) {
		goto b
	}
	iG = d1 & 3
	if base.F64_ge(cm, float64(0)) == 0 {
		goto eu
	}
	if 1 < uint32(iG) {
		goto b
	}
	if base.F64_lt(cm, float64(1.073741824e+09)) != 0 {
		goto b
	}
ev:
	ao = m.Env.PyObject_RichCompare(m, g, c, int32(2))
	a = m.M
	if ao == 0 {
		goto r
	}
	nZ = m.G12
	if ao == nZ {
		goto bN
	}
	n0 = m.G11
	if ao == n0 {
		goto bN
	}
	n1 = m.G5
	if ao != n1 {
		goto ew
	}
bN:
	n2 = m.G12
	cv = base.B2i32(ao == n2)
ex:
	iH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iH {
		aD = cv
		goto g
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iI
	if iI == 0 {
		d2 = cv
		d3 = ao
		goto aA
	}
	aD = cv
	goto g
eu:
	if iG == 0 {
		goto b
	}
	if base.F64_gt(cm, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto ev
ew:
	n3 = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	cv = n3
	goto ex
er:
	n8 = m.G39
	if b3 != n8 {
		goto ey
	}
	if g != c {
		goto ez
	}
	p = 1
	goto a
es:
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n6 = m.G25
	if n5 != n6 {
		goto i
	}
	n7 = m.Env.PyUnicode_Equal(m, g, c)
	a = m.M
	p = base.B2i32(n7 != 0)
	goto a
ey:
	od = m.G40
	if b3 != od {
		goto i
	}
	if g != c {
		goto eA
	}
	p = 1
	goto a
ez:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n9 = m.G39
	if iJ == n9 {
		oa = Fn2134(m, g, c)
		a = m.M
		p = oa
		goto a
	}
	ob = m.G40
	if iJ != ob {
		goto i
	}
	oc = Fn2135(m, g, c)
	a = m.M
	p = oc
	goto a
eA:
	iK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oe = m.G40
	if iK == oe {
		of = Fn2136(m, g, c)
		a = m.M
		p = of
		goto a
	}
	og = m.G39
	if iK != og {
		goto i
	}
	oh = Fn2137(m, g, c)
	a = m.M
	p = oh
	goto a
ee:
	om = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	cw = om
	goto ef
dG:
	oo = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(oo)+84))
	if iP&67108864 == 0 {
		goto eB
	}
	op = Fn2138(m, a6, aE)
	a = m.M
	d8 = op
bO:
	if d8 == 0 {
		goto s
	}
bP:
	iU = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = iV
	if iU == iV {
		goto aw
	}
	cx = iU
	goto dH
eB:
	oq = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	or = *(*int32)(unsafe.Add(a, uint32(oq)+84))
	if -1 < or {
		goto w
	}
	if -1 < iP {
		goto w
	}
	os = *(*int32)(unsafe.Add(a, uint32(a6)+84))
	if os&1073741824 == 0 {
		goto w
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+87)))
	if ot&64 == 0 {
		goto w
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(a6)+172))
	if d5 == 0 {
		goto eC
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	if iQ < 1 {
		goto s
	}
	d6 = d5 + 16
	iR = iQ
eD:
	ou = *(*int32)(unsafe.Add(a, uint32(d6)))
	if ou == aE {
		goto bP
	}
	iS = iR + -1
	if iS == 0 {
		goto s
	}
	d6 = d6 + 4
	iR = iS
	goto eD
w:
	ow = m.Env.PyErr_GivenExceptionMatches(m, a6, aE)
	a = m.M
	d8 = ow
	goto bO
eC:
	d7 = a6
eE:
	if d7 == 0 {
		goto eF
	}
	iT = *(*int32)(unsafe.Add(a, uint32(d7)+128))
	if iT != aE {
		d7 = iT
		goto eE
	}
	goto bP
eF:
	ov = m.G19
	d8 = base.B2i32(aE == ov)
	goto bO
dI:
	i3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(i3 <= 1073741823) {
		U = e
		V = f
		goto f
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = i4
	if i4 != 0 {
		U = e
		V = f
		goto f
	}
	js = e
	jt = f
	goto bt
cX:
	jO = 104795
	goto cY
o:
	em = 0
	b9 = em
	ca = 69
	cb = l
	cc = k
	cd = i
	ce = h
	cf = f
	cg = e
	ch = em
	ci = jX
	cj = em
	goto U
cR:
	oJ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(oJ)+84))
	if jY&67108864 == 0 {
		goto eG
	}
	oK = Fn2138(m, a7, aF)
	a = m.M
	el = oK
bQ:
	if el == 0 {
		goto o
	}
bR:
	j3 = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = j4
	if j3 == j4 {
		goto Y
	}
	cD = j3
	goto cS
eG:
	oL = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+84))
	if -1 < oM {
		goto x
	}
	if -1 < jY {
		goto x
	}
	oN = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if oN&1073741824 == 0 {
		goto x
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if oO&64 == 0 {
		goto x
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a7)+172))
	if ei == 0 {
		goto eH
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	if jZ < 1 {
		goto o
	}
	ej = ei + 16
	j0 = jZ
eI:
	oP = *(*int32)(unsafe.Add(a, uint32(ej)))
	if oP == aF {
		goto bR
	}
	j1 = j0 + -1
	if j1 == 0 {
		goto o
	}
	ej = ej + 4
	j0 = j1
	goto eI
x:
	oR = m.Env.PyErr_GivenExceptionMatches(m, a7, aF)
	a = m.M
	el = oR
	goto bQ
eH:
	ek = a7
eJ:
	if ek == 0 {
		goto eK
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(ek)+128))
	if j2 != aF {
		ek = j2
		goto eJ
	}
	goto bR
eK:
	oQ = m.G19
	el = base.B2i32(aF == oQ)
	goto bQ
cp:
	oV = m.Env.PyObject_GetAttr(m, K, kr)
	a = m.M
	ck = oV
	goto cq
cr:
	kt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kt {
		y = aG
		b = aq
		d = ck
		i = av
		h = ax
		f = aw
		e = au
		s = ar
		N = aH
		O = aI
		P = aJ
		Q = aK
		R = aL
		S = aM
		k = at
		l = as
		goto M
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ku
	if ku != 0 {
		y = aG
		b = aq
		d = ck
		i = av
		h = ax
		f = aw
		e = au
		s = ar
		N = aH
		O = aI
		P = aJ
		Q = aK
		R = aL
		S = aM
		k = at
		l = as
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = aG
	b = aq
	d = ck
	i = av
	h = ax
	f = aw
	e = au
	s = ar
	N = aH
	O = aI
	P = aJ
	Q = aK
	R = aL
	S = aM
	k = at
	l = as
	goto M
}
func Fn2876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, kp, b, kq, dH, kr, dI, ks, kt, J, ku, dJ, kv, dK, kw, kx int32
	var au, dL, dM, dN, ky, cn, kz, a6, dO, dP, kA, kB, kC, dQ, aL, dR int32
	var dS, dT, dU, kD, dV, kE, dW, kF, kG, K, co, kH, dX, kI, dY, kJ int32
	var kK, bF, dZ, d0, d1, bG, kL, cp, av, kM, d2, cq, d3, cr, d4, kN int32
	var aM, L, N, d5, kO, cs, kP, a7, d6, d7, kQ, kR, kS, d8, O, kT int32
	var d9, kU, ea, kV, kW, x, eb, ec, kX, ed, kY, ee, kZ, k0, u, k1 int32
	var ef, k2, eg, k3, k4, P, k5, eh, k6, ei, k7, k8, Q, ej, ek, k9 int32
	var la, bH, ct, el, em, en, eo, a8, ep, y, eq, lb, ac, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, ad, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, ae, eP, eQ, eR, eS, bI, eT, eU, eV, bJ int32
	var eW, eX, eY, eZ, lc, bK, aw, af, ld, e0, le, lf, lg, lh, li, cu int32
	var e1, e2, cv, lj, e3, cw, e4, lk, ll, cx, e5, ax, e6, e7, lm, cy int32
	var ln, a9, e8, e9, lo, lp, lq, fa, R, lr, fb, ls, fc, lt, lu, S int32
	var fd, fe, lv, lw, cz, cA, ff, fg, fh, fi, ba, aN, fj, fk, bb, fl int32
	var fm, fn, fo, bc, fp, fq, fr, z, bd, bL, fs, ft, fu, T, fv, lx int32
	var fw, fx, fy, cB, fz, be, fA, cC, fB, bf, fC, bg, fD, fE, fF, bM int32
	var fG, fH, fI, fJ, fK, fL, aO, bN, bO, ly, lz, bP, fM, fN, fO, fP int32
	var fQ, fR, cD, aP, fS, bQ, fT, fU, fV, fW, cE, fX, fY, fZ, f0, n int32
	var f1, lA, cF, lB, bh, cG, f2, f3, lC, lD, lE, cH, bR, lF, bi, bS int32
	var f4, f5, lG, lH, U, bT, lI, lJ, bU, bV, f6, f7, f8, f9, cI, ga int32
	var bj, gb, cJ, lK, lL, ay, gc, aQ, gd, ge, gf, gg, gh, cK, gi, gj int32
	var cL, gk, gl, lM, cM, lN, bk, gm, gn, lO, lP, lQ, gp, A, lR, gq int32
	var lS, gr, lT, lU, bW, gs, lV, lW, bX, cN, gt, gu, gv, gw, bl, gx int32
	var gy, gz, lX, bY, gA, gB, cO, gC, gD, gE, gF, c, gG, gH, gI, gJ int32
	var lY, cP, lZ, bm, gK, gL, l3, l4, l5, cQ, cR, gM, az, l6, gN, l7 int32
	var gO, l8, l9, B, gP, cS, gQ, gR, ma, gS, mb, gT, mc, md, aA, me int32
	var mf, bZ, cT, gU, gV, gW, gX, aB, bn, gY, gZ, mg, aC, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, mh, hg, bo int32
	var mi, hh, mj, mk, hi, hj, hk, hl, hm, ml, mm, hn, V, ho, hp, hq int32
	var hr, hs, mn, cU, mo, bp, ht, hu, mp, mq, mr, hv, v, hw, b0, ms int32
	var mt, aR, hx, hy, cV, mu, hz, mv, hA, mw, mx, aS, b1, my, mz, b2 int32
	var cW, hB, hC, hD, hE, hF, bq, hG, hH, br, b3, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, bs, mA, mB, hQ, e, hR, hS, hT, hU, hV, hW, b4, mC int32
	var mD, W, C, mE, hX, mF, hY, mG, mH, aT, mI, mJ, b5, cX, hZ, h0 int32
	var h1, h2, h3, bt, h4, cY, l, h5, h6, h7, h8, bu, h9, mK, mL, ia int32
	var ib, bv, ic, mM, id, cZ, ie, ig, bw, mN, mO, mP, mQ, c0, ih, ii int32
	var mR, mS, mT, bx, ij, c1, ik, il, im, c2, by, bz, in, io, p, ip int32
	var iq, c3, mU, c4, aU, bA, ir, is, it, c5, mV, iu, mW, mX, iv, iw int32
	var ix, iy, mY, mZ, m0, iz, iA, iB, iC, d, f, iD, k, iE, c6, m1 int32
	var m2, ag, c7, o, c8, m3, m4, m5, m6, c9, m7, m8, m9, na, iF, iG int32
	var iH, iI, iJ, X, nb, nc, nd, ne, nf, iK, ng, iL, nh, ni, nj, nk int32
	var nl, nm, nn, no, np, iM, iN, nq, nr, da, bB, iO, iP, db, dc, iQ int32
	var iR, b6, aV, b7, ns, aD, iS, b8, bC, iT, iU, iV, iW, iX, iY, dd int32
	var de, df, dg, dh, di, dj, iZ, i0, i1, nt, i2, nu, i3, nv, nw, Y int32
	var i4, nx, i5, ny, i6, nz, nA, w, i7, i8, dk, nB, nC, ah, nD, i9 int32
	var nE, ja, nF, nG, q, jb, jc, nH, jd, nI, je, nJ, nK, Z, nL, jf int32
	var nM, jg, nN, nO, aa, jh, nP, ji, nQ, jj, nR, nS, aE, jk, jl, nT int32
	var nU, b9, dl, jm, jn, jo, jp, jq, aW, jr, js, nV, aF, jt, nW, nX int32
	var ju, jv, jw, jx, jy, jz, jA, jB, jC, dm, jD, jE, jF, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, jG, dw, jH, jI, jJ, jK, jL, bD, dx, bE int32
	var jM, jN, jO, aX, jP, jQ, jR, jS, jT, jU, jV, jW, dy, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, jX, jY, dz, g, h, i, j, dA int32
	var dB, dC, dD, dE, dF, aY, aZ, a0, a1, a2, a3, a4, a5, jZ, r, s int32
	var t, D, ab, E, F, G, H, I, ca, j0, j1, j2, j3, cb, j4, j5 int32
	var cc, j6, j7, j8, j9, ka, kb, kc, dG, cd, ce, cf, cg, ch, ci, cj int32
	var ck, kd, ke, cl, cm, aG, aH, aI, aJ, aK, kf, kg, kh, ki, kj, kk int32
	var kl, km, kn, ko int32
	_, _, _, _, _ = lz, mQ, mT, m0, np
	at = 0
	kp = m.G0
	b = kp - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	kq = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[124])))
	kr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if dI == at {
		goto bu
	}
	ks = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, l1, dH)
	a = m.M
	J = ks
bv:
	if J == 0 {
		goto m
	}
	ku = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[125])))
	kv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if dK == 0 {
		goto bw
	}
	kw = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, J, dJ)
	a = m.M
	au = kw
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	if au != 0 {
		goto by
	}
	jN = J
	jO = 2283
bz:
	aX = 0
	jP = jN
	jQ = aX
	jR = jO
	jS = aX
	jT = aX
	jU = aX
	jV = aX
	jW = aX
bA:
	dy = 0
	ai = dy
	aj = dy
	ak = dy
	al = jP
	am = jQ
	an = jR
	ao = jS
	ap = jT
	aq = jU
	ar = jV
	as = jW
f:
	jX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jX {
		r = ai
		s = aj
		t = ak
		D = am
		ab = an
		E = ao
		F = ap
		G = aq
		H = ar
		I = as
		goto b
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jY
	if jY != 0 {
		r = ai
		s = aj
		t = ak
		D = am
		ab = an
		E = ao
		F = ap
		G = aq
		H = ar
		I = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	r = ai
	s = aj
	t = ak
	D = am
	ab = an
	E = ao
	F = ap
	G = aq
	H = ar
	I = as
b:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ca == 0 {
		goto n
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < j0 {
		goto n
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = j1
	if j1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < j2 {
		goto o
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = j3
	if j3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cb == 0 {
		goto p
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < j4 {
		goto p
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = j5
	if j5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
p:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cc == 0 {
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < j6 {
		goto q
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = j7
	if j7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
q:
	if t == 0 {
		goto r
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j8 {
		goto r
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = j9
	if j9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	ka = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ka {
		goto s
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kb
	if kb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	kc = m.G1
	Fn2460(m, kc+70009, ab, kc+2690)
	a = m.M
	dG = 0
	if E == dG {
		cl = b
		cm = dG
		aG = D
		aH = F
		aI = G
		aJ = H
		aK = I
		goto t
	}
	cd = b
	ce = dG
	cf = D
	cg = E
	ch = F
	ci = G
	cj = H
	ck = I
bB:
	kd = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kd {
		cl = cd
		cm = ce
		aG = cf
		aH = ch
		aI = ci
		aJ = cj
		aK = ck
		goto t
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ke
	if ke != 0 {
		cl = cd
		cm = ce
		aG = cf
		aH = ch
		aI = ci
		aJ = cj
		aK = ck
		goto t
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	cl = cd
	cm = ce
	aG = cf
	aH = ch
	aI = ci
	aJ = cj
	aK = ck
t:
	if aH == 0 {
		goto u
	}
	kf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kf {
		goto u
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kg
	if kg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	if aG == 0 {
		goto v
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kh {
		goto v
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ki
	if ki != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
v:
	if aJ == 0 {
		goto w
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kj {
		goto w
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kk
	if kk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
w:
	if aI == 0 {
		goto x
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kl {
		goto x
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = km
	if km != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
x:
	if aK == 0 {
		goto y
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kn {
		goto y
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ko
	if ko != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	m.G0 = cl + 112
	return cm
bu:
	kt = m.Env.PyObject_GetAttr(m, l1, dH)
	a = m.M
	J = kt
	goto bv
c:
	jZ = 0
	r = aY
	s = jZ
	t = jZ
	D = aZ
	ab = a0
	E = a1
	F = a2
	G = a3
	H = a4
	I = a5
	goto b
z:
	dF = 0
	aY = dF
	aZ = dA
	a0 = dB
	a1 = dC
	a2 = dD
	a3 = dF
	a4 = dE
	a5 = dF
	goto c
a:
	dA = g
	dB = h
	dC = i
	dD = j
	dE = 0
	goto z
m:
	dz = 0
	g = dz
	h = 2283
	i = dz
	j = dz
	goto a
bw:
	kx = m.Env.PyObject_GetAttr(m, J, dJ)
	a = m.M
	au = kx
	goto bx
by:
	dL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dL {
		goto ae
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dM
	if dM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	dN = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[126])))
	cn = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[127])))
	kz = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, ky, cn, kz)
	a = m.M
	if a6 == 0 {
		goto bC
	}
	dO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dO {
		aL = a6
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dO + 1
	aL = a6
af:
	dR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dR {
		goto ag
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dS
	if dS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dT {
		goto ah
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dU
	if dU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ah:
	if au == aL {
		goto bD
	}
	kD = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[124])))
	kE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if dW == 0 {
		goto bE
	}
	kF = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, l1, dV)
	a = m.M
	K = kF
bF:
	if K != 0 {
		goto bG
	}
	co = 0
	g = co
	h = 2284
	i = co
	j = co
	goto a
bC:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto bH
	}
	kA = m.G17
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_GivenExceptionMatches(m, dP, kB)
	a = m.M
	if kC == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dQ = Fn2463(m, cn)
	a = m.M
	if dQ == 0 {
		goto m
	}
	aL = dQ
	goto af
g:
	f1 = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[126])))
	cF = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[127])))
	lB = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, lA, cF, lB)
	a = m.M
	if bh == 0 {
		goto bI
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cG {
		bi = bh
		bS = cG
		goto ai
	}
	f2 = cG + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f2
	bi = bh
	bS = f2
ai:
	if 1073741823 < bS {
		goto aj
	}
	f4 = bS + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f4
	if f4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aj:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f5
	if n != bi {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[128])))
	U = Fn2441(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	bT = 2294
	if U != 0 {
		goto bK
	}
	g = 0
	h = bT
	i = n
	j = f5
	goto a
bD:
	d1 = b + 68
	bG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	cp = kL
bL:
	av = *(*int32)(unsafe.Add(a, uint32(cp)))
	if av == 0 {
		goto bM
	}
	kM = m.G5
	if av != kM {
		goto bN
	}
bM:
	d2 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if d2 != 0 {
		cp = d2
		goto bL
	}
	cq = 0
	aM = cq
	L = cq
	N = cq
bO:
	d5 = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[126])))
	cs = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[129])))
	kP = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, kO, cs, kP)
	a = m.M
	if a7 == 0 {
		goto bP
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < d6 {
		O = a7
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = d6 + 1
	O = a7
ak:
	kT = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[130])))
	kU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	if ea == 0 {
		goto bQ
	}
	kV = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, O, d9)
	a = m.M
	x = kV
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	if x == 0 {
		ae = O
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eb {
		goto al
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ec
	if ec != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
al:
	kX = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[131])))
	kY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if ee == 0 {
		goto bS
	}
	kZ = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, l1, ed)
	a = m.M
	u = kZ
bT:
	if u == 0 {
		goto A
	}
	k1 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[132])))
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if eg == 0 {
		goto bU
	}
	k3 = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, l0, ef)
	a = m.M
	P = k3
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	if P == 0 {
		ae = u
		goto d
	}
	k5 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[133])))
	k6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if ei == 0 {
		goto bW
	}
	k7 = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, P, eh)
	a = m.M
	Q = k7
bX:
	if Q == 0 {
		ae = u
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ej {
		goto am
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ek
	if ek != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	k9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	la = m.G22
	if k9 == la {
		goto bY
	}
	a8 = x
	ep = d1
	y = 0
	eq = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	lb = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	if ac == 0 {
		goto b0
	}
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < er {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = er + 1
b1:
	es = m.Env.PyObject_Vectorcall(m, a8, ep, eq, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = es
	if y == 0 {
		goto B
	}
	et = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < et {
		goto B
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eu
	if eu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	ev = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ev {
		goto an
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ew
	if ew != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	ex = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ex {
		goto ao
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ey
	if ey != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	ez = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ez {
		goto ap
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eA
	if eA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eB {
		goto aq
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eC
	if eC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aq:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eD
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if es == eD {
		goto b2
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eE
	if L == eE {
		goto C
	}
	eF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eF {
		goto C
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eG
	if eG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	if aM == 0 {
		goto D
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eH {
		goto D
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eI
	if eI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
D:
	if N == 0 {
		n = ad
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eJ {
		n = ad
		goto g
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eK
	if eK != 0 {
		n = ad
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	n = ad
	goto g
bE:
	kG = m.Env.PyObject_GetAttr(m, l1, dV)
	a = m.M
	K = kG
	goto bF
bG:
	kH = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[125])))
	kI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if dY == 0 {
		goto b3
	}
	kJ = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, K, dX)
	a = m.M
	bF = kJ
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	if bF != 0 {
		goto b5
	}
	jN = K
	jO = 2284
	goto bz
b3:
	kK = m.Env.PyObject_GetAttr(m, K, dX)
	a = m.M
	bF = kK
	goto b4
b5:
	dZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dZ {
		goto ar
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d0
	if d0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	n = bF
	goto g
bN:
	d3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d3 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = d3 + 1
b6:
	cr = *(*int32)(unsafe.Add(a, uint32(av)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d4 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = d4 + 1
b7:
	kN = m.Env.PyException_GetTraceback(m, av)
	a = m.M
	aM = av
	L = cr
	N = kN
	goto bO
h:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bI == 0 {
		goto E
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eT {
		goto E
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eU
	if eU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
E:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eV
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bJ == eV {
		goto F
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eW {
		goto F
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eX
	if eX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
F:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(bG)+88))
	lc = m.G14
	bK = 2290
	if eZ == eY {
		aP = bK
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	af = *(*int32)(unsafe.Add(a, uint32(lc)))
	if aw == af {
		goto G
	}
	ld = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(ld)+84))
	if e0&67108864 == 0 {
		goto b8
	}
	le = Fn2769(m, aw, af)
	a = m.M
	cx = le
as:
	if cx == 0 {
		aP = bK
		goto j
	}
G:
	e5 = m.G1
	Fn2460(m, e5+70009, 2290, e5+2690)
	a = m.M
	Fn2770(m, bG, b+108, b+104, b+100)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e6 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = e6 + 1
b9:
	e7 = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[126])))
	cy = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[135])))
	ln = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lm, cy, ln)
	a = m.M
	if a9 == 0 {
		goto ca
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e8 {
		R = a9
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = e8 + 1
	R = a9
at:
	lr = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[136])))
	ls = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(ls)+72))
	if fc == 0 {
		goto cb
	}
	lt = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, R, fb)
	a = m.M
	S = lt
cc:
	if S == 0 {
		z = R
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fd {
		goto au
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fe
	if fe != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	lv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	lw = m.G22
	if lv == lw {
		goto cd
	}
	ba = S
	aN = 0
	fj = -2147483647
	fk = d1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bb = Fn2447(m, ba, fk, fj)
	a = m.M
	if aN == 0 {
		goto H
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fl {
		goto H
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fm
	if fm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	fn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fn {
		goto av
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fo
	if fo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
av:
	bc = 0
	if bb == bc {
		z = bc
		goto e
	}
	fp = 0
	Fn2495(m, bb, fp, fp, ax)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fq {
		z = bc
		goto e
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fr
	if fr != 0 {
		z = bc
		goto e
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	z = bc
e:
	bd = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	if z == bL {
		goto I
	}
	fs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fs {
		goto I
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ft
	if ft != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	fu = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	T = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(fu))) = fv
	if T == fv {
		goto cf
	}
	lx = m.G5
	if T != lx {
		goto cg
	}
cf:
	fw = 0
	if T == fw {
		goto J
	}
	fx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fx {
		goto J
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fy
	if fy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	fB = 0
	bf = fB
	fC = fw
	bg = fB
ch:
	Fn2770(m, bd, b+96, b+92, b+88)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fD {
		goto aw
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fE
	if fE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aw:
	fF = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fC
	if bM == 0 {
		goto K
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fG {
		goto K
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fH
	if fH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
K:
	if bg == 0 {
		goto L
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fI {
		goto L
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fJ
	if fJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
L:
	if bf == 0 {
		goto M
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fK {
		goto M
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fL
	if fL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
M:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bO == 0 {
		goto ax
	}
	ly = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	if ly == aO {
		goto ax
	}
	lz = m.Env.PyException_SetTraceback(m, bO, aO)
	a = m.M
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(bd)+88))
	*(*int32)(unsafe.Add(a, uint32(bd)+88)) = bO
	if bP == 0 {
		goto N
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fM {
		goto N
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fN
	if fN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
N:
	if bN == 0 {
		goto O
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fO {
		goto O
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fP
	if fP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
O:
	if aO == 0 {
		goto P
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fQ {
		goto P
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fR
	if fR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
P:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	aP = 2292
j:
	fS = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = aM
	if bQ == 0 {
		goto Q
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fT {
		goto Q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fU
	if fU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
Q:
	if L == 0 {
		goto R
	}
	fV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fV {
		goto R
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fW
	if fW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	cE = 0
	if N == cE {
		goto S
	}
	fX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fX {
		goto S
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fY
	if fY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	fZ = 0
	g = fZ
	h = aP
	i = cE
	j = fZ
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto h
bP:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto ci
	}
	kQ = m.G17
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_GivenExceptionMatches(m, d7, kR)
	a = m.M
	if kS == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	d8 = Fn2463(m, cs)
	a = m.M
	if d8 == 0 {
		goto A
	}
	O = d8
	goto ak
bQ:
	kW = m.Env.PyObject_GetAttr(m, O, d9)
	a = m.M
	x = kW
	goto bR
b2:
	if ad == 0 {
		goto T
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eR {
		goto T
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eS
	if eS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eP {
		goto h
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eQ
	if eQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto h
bS:
	k0 = m.Env.PyObject_GetAttr(m, l1, ed)
	a = m.M
	u = k0
	goto bT
bU:
	k4 = m.Env.PyObject_GetAttr(m, l0, ef)
	a = m.M
	P = k4
	goto bV
bW:
	k8 = m.Env.PyObject_GetAttr(m, P, eh)
	a = m.M
	Q = k8
	goto bX
bY:
	bH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(x)+12))
	el = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < el {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = el + 1
cj:
	em = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < em {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = em + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto ay
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	a8 = bH
	ep = b + 64
	y = ct
	eq = 2
	goto bZ
b0:
	if y == 0 {
		goto U
	}
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		goto U
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	eN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eN {
		ae = u
		goto d
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eO
	if eO != 0 {
		ae = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ae = u
	goto d
b8:
	lf = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+84))
	if -1 < lg {
		goto k
	}
	if -1 < e0 {
		goto k
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if lh&1073741824 == 0 {
		goto k
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if li&64 == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aw)+172))
	if cu == 0 {
		goto cl
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if e1 < 1 {
		aP = bK
		goto j
	}
	e2 = e1
	cv = cu + 16
cm:
	lj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if lj == af {
		goto G
	}
	e3 = e2 + -1
	if e3 == 0 {
		aP = bK
		goto j
	}
	e2 = e3
	cv = cv + 4
	goto cm
k:
	ll = m.Env.PyErr_GivenExceptionMatches(m, aw, af)
	a = m.M
	cx = ll
	goto as
cl:
	cw = aw
cn:
	if cw == 0 {
		goto co
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cw)+128))
	if e4 != af {
		cw = e4
		goto cn
	}
	goto G
co:
	lk = m.G19
	cx = base.B2i32(af == lk)
	goto as
ca:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto az
	}
	lo = m.G17
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = m.Env.PyErr_GivenExceptionMatches(m, e9, lp)
	a = m.M
	if lq != 0 {
		goto cp
	}
	z = 0
	goto e
az:
	fa = Fn2463(m, cy)
	a = m.M
	if fa != 0 {
		R = fa
		goto at
	}
	z = 0
	goto e
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
cb:
	lu = m.Env.PyObject_GetAttr(m, R, fb)
	a = m.M
	S = lu
	goto cc
cd:
	cz = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ff {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ff + 1
cq:
	fg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fg {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fg + 1
cr:
	fh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fh {
		goto aA
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fi
	if fi != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	ba = cz
	aN = cA
	fj = 2
	fk = b + 64
	goto ce
cg:
	cB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fz {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fz + 1
cs:
	be = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if be != 0 {
		goto ct
	}
	cC = 0
aB:
	bf = cC
	fC = T
	bg = cB
	goto ch
ct:
	fA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fA {
		cC = be
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fA + 1
	cC = be
	goto aB
S:
	f0 = 0
	g = f0
	h = aP
	i = cE
	j = f0
	goto a
i:
	jM = 0
	g = jM
	h = bE
	i = n
	j = jM
	goto a
bI:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto aC
	}
	lC = m.G17
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, f3, lD)
	a = m.M
	if lE != 0 {
		goto cu
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	g = cH
	h = 2293
	i = n
	j = cH
	goto a
aC:
	bR = Fn2463(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	if bR != 0 {
		goto cv
	}
	bE = 2293
	goto i
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
cv:
	lF = *(*int32)(unsafe.Add(a, uint32(bR)))
	bi = bR
	bS = lF
	goto ai
bJ:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gk
	gl = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[126])))
	cM = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[137])))
	lN = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, lM, cM, lN)
	a = m.M
	if bk == gk {
		goto cw
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gm {
		A = bk
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gm + 1
	A = bk
aD:
	lR = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[138])))
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if gr == 0 {
		goto cx
	}
	lT = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, l0, gq)
	a = m.M
	bW = lT
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	gs = 2300
	if bW != 0 {
		goto cz
	}
	hc = A
	hd = gs
	he = n
	hf = 0
cA:
	jH = hc
	jI = 0
	jJ = hd
	jK = he
	jL = hf
cB:
	bD = 0
	r = bD
	s = bD
	t = jH
	D = jI
	ab = jJ
	E = jK
	F = jL
	G = bD
	H = bD
	I = bD
	goto b
bK:
	lI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	lJ = m.G22
	if lI == lJ {
		goto cC
	}
	cI = 0
	ga = b + 68
	bj = U
	gb = -2147483647
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cI
	cJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lL
	ay = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[141])))
	if ay == 0 {
		bE = bT
		goto i
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gc {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gc + 1
cE:
	aQ = m.Env.PyObject_Vectorcall(m, bj, ga, gb, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	Fn2410(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gd {
		goto aE
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ge
	if ge != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aE:
	gf = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gf {
		goto aF
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gg
	if gg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aF:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gh
	if aQ == gh {
		bE = bT
		goto i
	}
	cK = 0
	Fn2495(m, aQ, cK, cK, cK)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gi {
		goto aG
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gj
	if gj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aG:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cL
	g = cL
	h = bT
	i = n
	j = cL
	goto a
cC:
	bU = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(U)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < f6 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = f6 + 1
cF:
	f7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f7 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = f7 + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	f8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f8 {
		goto aH
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f9
	if f9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aH:
	cI = bU
	ga = b + 64
	bj = bV
	gb = 2
	goto cD
aI:
	bE = 2300
	goto i
cw:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cH
	}
	lO = m.G17
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.Env.PyErr_GivenExceptionMatches(m, gn, lP)
	a = m.M
	if lQ == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	gp = Fn2463(m, cM)
	a = m.M
	if gp == 0 {
		goto aI
	}
	A = gp
	goto aD
cx:
	lU = m.Env.PyObject_GetAttr(m, l0, gq)
	a = m.M
	bW = lU
	goto cy
V:
	g = 0
	h = gP
	i = c
	j = dx
	goto a
cI:
	mh = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[124])))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mi)+76))
	if hh == 0 {
		goto cJ
	}
	mj = m.T0[hh].(func(*base.Module, int32, int32, int32) int32)(m, l1, hg, bo)
	a = m.M
	hi = mj
cK:
	hj = 0
	if hi < hj {
		dx = hj
		goto V
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hk {
		goto aJ
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hl
	if hl != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	hm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hm {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hm + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	hn = 0
	V = m.Env.PyObject_VectorcallMethod(m, mm, b+64, int32(-2147483646), hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	ho = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ho {
		goto aK
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hp
	if hp != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if V != 0 {
		goto cM
	}
	g = 0
	h = 2304
	i = c
	j = hn
	goto a
cz:
	lV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lW = m.G22
	if lV == lW {
		goto cN
	}
	bl = A
	gx = b + 68
	gy = 0
	gz = -2147483646
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gy
	lX = Fn2447(m, bl, gx, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lX
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY == 0 {
		goto W
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gA {
		goto W
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gB
	if gB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gC = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gC {
		goto aL
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = gD
	if gD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gE {
		goto aM
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gF
	if gF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aM:
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c == 0 {
		bE = gs
		goto i
	}
	gG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gG {
		goto aN
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gH
	if gH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aN:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gI
	gJ = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[126])))
	cP = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[143])))
	lZ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, lY, cP, lZ)
	a = m.M
	if bm == gI {
		goto cP
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gK {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gK + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	az = bm
cR:
	l6 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[144])))
	l7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if gO == 0 {
		goto cS
	}
	l8 = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, az, gN)
	a = m.M
	B = l8
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	gP = 2303
	cS = 0
	if B == cS {
		dx = cS
		goto V
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gQ {
		goto aO
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gR
	if gR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aO:
	ma = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[124])))
	mb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if gT == 0 {
		goto cU
	}
	mc = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, l1, gS)
	a = m.M
	aA = mc
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	if aA == 0 {
		dx = cS
		goto V
	}
	me = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mf = m.G22
	if me == mf {
		goto cW
	}
	aB = 0
	bn = B
	gY = -2147483647
	gZ = b + 68
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	mg = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[145])))
	if aC == 0 {
		hb = aB
		goto cY
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = g0 + 1
cZ:
	g1 = m.Env.PyObject_Vectorcall(m, bn, gZ, gY, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g1
	if aB == 0 {
		goto X
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g2 {
		goto X
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = g3
	if g3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
X:
	g4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g4 {
		goto aP
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g5
	if g5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g6 {
		goto aQ
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g7
	if g7 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aQ:
	g8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g8 {
		goto aR
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g9
	if g9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aR:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ha
	if g1 != 0 {
		goto cI
	}
	hb = ha
cY:
	hc = hb
	hd = gP
	he = c
	hf = 0
	goto cA
cN:
	bX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	cN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gt {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gt + 1
c0:
	gu = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gu {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gu + 1
c1:
	gv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gv {
		goto aS
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gw
	if gw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aS:
	bl = cN
	gx = b + 64
	gy = bX
	gz = 3
	goto cO
cP:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto aT
	}
	l3 = m.G17
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, gL, l4)
	a = m.M
	if l5 != 0 {
		goto c2
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	g = cQ
	h = 2303
	i = c
	j = cQ
	goto a
aT:
	cR = Fn2463(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	if cR != 0 {
		az = cR
		goto cR
	}
	gM = 0
	g = gM
	h = 2303
	i = c
	j = gM
	goto a
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
cS:
	l9 = m.Env.PyObject_GetAttr(m, az, gN)
	a = m.M
	B = l9
	goto cT
cU:
	md = m.Env.PyObject_GetAttr(m, l1, gS)
	a = m.M
	aA = md
	goto cV
cW:
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gU {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gU + 1
c3:
	gV = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gV {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gV + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	gW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gW {
		goto aU
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gX
	if gX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aU:
	aB = cT
	bn = bZ
	gY = 2
	gZ = b + 64
	goto cX
cJ:
	mk = m.Env.PyObject_SetAttr(m, l1, hg, bo)
	a = m.M
	hi = mk
	goto cK
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	hq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hq {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hq + 1
c5:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hr
	hs = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[126])))
	cU = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[146])))
	mo = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, mn, cU, mo)
	a = m.M
	if bp == hr {
		goto c6
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ht {
		v = bp
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ht + 1
	v = bp
aV:
	hw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hw {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hw + 1
c7:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	aR = m.Env.PyObject_VectorcallMethod(m, mt, b+64, int32(-2147483647), b0)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hx {
		goto aW
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hy
	if hy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aW:
	cV = 2308
	if aR != 0 {
		goto c8
	}
	jH = v
	jI = b0
	jJ = cV
	jK = c
	jL = V
	goto cB
Y:
	g = 0
	h = dw
	i = c
	j = V
	goto a
aX:
	dw = 2308
	goto Y
c6:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto c9
	}
	mp = m.G17
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = m.Env.PyErr_GivenExceptionMatches(m, hu, mq)
	a = m.M
	if mr == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	hv = Fn2463(m, cU)
	a = m.M
	if hv == 0 {
		goto aX
	}
	v = hv
	goto aV
c8:
	mu = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[148])))
	mv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(mv)+72))
	if hA == 0 {
		goto da
	}
	mw = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, l1, hz)
	a = m.M
	aS = mw
db:
	if aS != 0 {
		goto dc
	}
	b1 = 0
	r = aR
	s = b1
	t = v
	D = b0
	ab = cV
	E = c
	F = V
	G = b1
	H = b1
	I = b1
	goto b
da:
	mx = m.Env.PyObject_GetAttr(m, l1, hz)
	a = m.M
	aS = mx
	goto db
dc:
	my = *(*int32)(unsafe.Add(a, uint32(v)+4))
	mz = m.G22
	if my == mz {
		goto dd
	}
	hF = b + 68
	bq = v
	hG = 0
	hH = -2147483646
de:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hG
	br = Fn2447(m, bq, hF, hH)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b3 == 0 {
		goto Z
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hI {
		goto Z
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hJ
	if hJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hK {
		goto aY
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hL
	if hL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aY:
	hM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hM {
		goto aZ
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hN
	if hN != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aZ:
	hO = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hO {
		goto a0
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hP
	if hP != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a0:
	if br == 0 {
		dw = cV
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	bs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[149])))
	hQ = 0
	e = m.Env.PyObject_VectorcallMethod(m, mB, b+64, int32(-2147483645), hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	if bs == hQ {
		goto aa
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hR {
		goto aa
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hS
	if hS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	hT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hT {
		goto a1
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hU
	if hU != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a1:
	if e != 0 {
		goto df
	}
	dw = 2306
	goto Y
dd:
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	cW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hB {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = hB + 1
dg:
	hC = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hC {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hC + 1
dh:
	hD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hD {
		goto a2
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hE
	if hE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a2:
	hF = b + 64
	bq = cW
	hG = b2
	hH = 3
	goto de
df:
	hV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hV {
		goto a3
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hW
	if hW != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a3:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[150])))
	W = Fn2441(m, mD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	C = 2311
	if W == b4 {
		g = b4
		h = C
		i = c
		j = e
		goto a
	}
	mE = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[124])))
	mF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if hY == 0 {
		goto di
	}
	mG = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, l1, hX)
	a = m.M
	aT = mG
dj:
	if aT == 0 {
		g = b4
		h = C
		i = c
		j = e
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, uint32(W)+4))
	mJ = m.G22
	if mI == mJ {
		goto dk
	}
	h3 = -2147483647
	bt = W
	h4 = b + 68
	cY = 0
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	l = Fn2447(m, bt, h4, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	Fn2410(m, cY)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < h5 {
		goto a4
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = h6
	if h6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a4:
	h7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < h7 {
		goto a5
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = h8
	if h8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a5:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu
	if l == bu {
		g = bu
		h = C
		i = c
		j = e
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mK = m.G32
	if h9 == mK {
		goto dm
	}
	mL = m.G37
	if h9 != mL {
		goto dn
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ia != 2 {
		bw = ia
		goto a6
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ic {
		id = ib
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ic + 1
	mM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	id = mM
do:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	cZ = *(*int32)(unsafe.Add(a, uint32(id)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if ie <= 1073741823 {
		il = ie
		im = bv
		c2 = cZ
		goto a7
	}
	by = bv
	bz = cZ
a8:
	in = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < in {
		d = by
		f = bz
		goto l
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = io
	if io == 0 {
		iA = l
		iB = by
		iC = bz
		goto a9
	}
	d = by
	f = bz
l:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iD
	k = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	if k != 0 {
		goto dp
	}
	iE = 0
	aY = iE
	aZ = d
	a0 = 2312
	a1 = c
	a2 = e
	a3 = iE
	a4 = f
	a5 = iD
	goto c
di:
	mH = m.Env.PyObject_GetAttr(m, l1, hX)
	a = m.M
	aT = mH
	goto dj
dk:
	b5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hZ {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = hZ + 1
dq:
	h0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h0 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = h0 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5
	h1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h1 {
		goto ba
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h2
	if h2 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ba:
	h3 = 2
	bt = b5
	h4 = b + 64
	cY = cX
	goto dl
ab:
	jG = 0
	r = jG
	s = dt
	t = jG
	D = d
	ab = du
	E = c
	F = e
	G = k
	H = f
	I = dv
	goto b
bb:
	aY = i4
	aZ = d
	a0 = 2318
	a1 = c
	a2 = e
	a3 = k
	a4 = f
	a5 = 0
	goto c
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cd = b
	ce = jC
	cf = d
	cg = c
	ch = e
	ci = k
	cj = f
	ck = w
	goto bB
bc:
	ds = 0
	if dp == ds {
		r = dn
		s = do
		t = ds
		D = d
		ab = dq
		E = c
		F = e
		G = k
		H = f
		I = dr
		goto b
	}
	ai = dn
	aj = do
	ak = ds
	al = dp
	am = d
	an = dq
	ao = c
	ap = e
	aq = k
	ar = f
	as = dr
	goto f
dt:
	i0 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < i0 {
		goto bd
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = i1
	if i1 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bd:
	nt = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[124])))
	nu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(nu)+72))
	if i3 == 0 {
		goto du
	}
	nv = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, l1, i2)
	a = m.M
	Y = nv
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	i4 = 0
	if Y == i4 {
		goto bb
	}
	nx = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[151])))
	ny = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if i6 == 0 {
		goto dw
	}
	nz = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, Y, i5)
	a = m.M
	w = nz
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if w == 0 {
		goto bb
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i7 {
		goto be
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = i8
	if i8 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
be:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dk
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[152])))
	ah = Fn2441(m, nC)
	a = m.M
	if ah != 0 {
		goto dy
	}
	aY = dk
	aZ = d
	a0 = 2320
	a1 = c
	a2 = e
	a3 = k
	a4 = f
	a5 = w
	goto c
ac:
	iZ = 0
	r = iZ
	s = de
	t = df
	D = dg
	ab = dh
	E = c
	F = e
	G = di
	H = dj
	I = iZ
	goto b
a9:
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
	d = iB
	f = iC
	goto l
dn:
	p = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if p == 0 {
		g = bu
		h = C
		i = c
		j = e
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ip {
		goto bf
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iq
	if iq != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bf:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c3
	mU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(mU)+112))
	aU = m.T0[c4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	if aU == c3 {
		ir = c3
		goto dz
	}
	bA = m.T0[c4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if bA != 0 {
		goto dA
	}
	ir = 1
dz:
	is = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < is {
		goto bg
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = it
	if it != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bg:
	c5 = 0
	mV = Fn2678(m)
	a = m.M
	if mV == c5 {
		goto dB
	}
	dA = 0
	dB = C
	dC = c
	dD = e
	dE = c5
	goto z
a7:
	*(*int32)(unsafe.Add(a, uint32(c2))) = il + 1
	by = im
	bz = c2
	goto a8
dC:
	bx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	ij = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ij {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ij + 1
dD:
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= ik {
		by = bx
		bz = c1
		goto a8
	}
	il = ik
	im = bx
	c2 = c1
	goto a7
a6:
	if bw < 3 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	mN = m.G1
	mO = m.G26
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_Format(m, mP, mN+104471, b+16)
	a = m.M
	g = bu
	h = C
	i = c
	j = e
	goto a
dm:
	ig = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ig == 2 {
		goto dC
	}
	bw = ig
	goto a6
dE:
	c0 = 0
	if bw < c0 {
		g = c0
		h = C
		i = c
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw
	ih = m.G1
	if bw == 1 {
		goto dF
	}
	ii = 21106
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ih + ii
	mR = m.G26
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_Format(m, mS, ih+41674, b+32)
	a = m.M
	g = c0
	h = C
	i = c
	j = e
	goto a
dF:
	ii = 104795
	goto dG
dH:
	iz = iw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iz
	if iz != 0 {
		d = aU
		f = bA
		goto l
	}
	iA = p
	iB = aU
	iC = bA
	goto a9
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ir
	ix = m.G1
	if aU != 0 {
		goto dI
	}
	iy = 21106
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ix + iy
	mY = m.G26
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, ix+41674, b+48)
	a = m.M
	dA = 0
	dB = C
	dC = c
	dD = e
	dE = c5
	goto z
dA:
	iu = 0
	mW = m.T0[c4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	mX = Fn2681(m, mW, 2)
	a = m.M
	if !(iu <= mX) {
		iv = 0
		de = p
		df = bA
		dg = iv
		dh = C
		di = iv
		dj = iu
		goto ac
	}
	iw = *(*int32)(unsafe.Add(a, uint32(p)))
	if iw <= 1073741823 {
		goto dH
	}
	d = aU
	f = bA
	goto l
dI:
	iy = 104795
	goto dJ
dp:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[153])))
	ag = Fn2441(m, m2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	c7 = 2313
	if ag == 0 {
		aY = 0
		aZ = d
		a0 = c7
		a1 = c
		a2 = e
		a3 = k
		a4 = f
		a5 = c6
		goto c
	}
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		aY = 0
		aZ = d
		a0 = 2315
		a1 = c
		a2 = e
		a3 = k
		a4 = f
		a5 = c6
		goto c
	}
	c8 = 0
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[154])))
	m5 = m.G12
	m6 = m.Env.PyDict_SetItem(m, o, m4, m5)
	a = m.M
	if !(c8 <= m6) {
		c9 = 0
		ai = c8
		aj = c9
		ak = c9
		al = o
		am = d
		an = 2315
		ao = c
		ap = e
		aq = k
		ar = f
		as = c9
		goto f
	}
	m7 = m.G12
	if d == m7 {
		goto bh
	}
	m8 = m.G11
	if d == m8 {
		goto bh
	}
	m9 = m.G5
	if d != m9 {
		goto dK
	}
bh:
	na = m.G12
	iH = base.B2i32(d == na)
dL:
	if iH == 0 {
		goto dM
	}
	iI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iI {
		X = d
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iI + 1
	X = d
bi:
	nb = m.G5
	if X != nb {
		goto dN
	}
	nc = m.G1
	nd = m.G13
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	m.Env.PyErr_SetString(m, ne, nc+49899)
	a = m.M
	nf = m.G5
	iK = 0
	ai = c8
	aj = o
	ak = iK
	al = nf
	am = d
	an = 2315
	ao = c
	ap = e
	aq = k
	ar = f
	as = iK
	goto f
dK:
	iF = 0
	iG = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if iF <= iG {
		iH = iG
		goto dL
	}
	dt = o
	du = 2315
	dv = iF
	goto ab
dM:
	iJ = m.Env.PyDict_New(m)
	a = m.M
	if iJ != 0 {
		X = iJ
		goto bi
	}
	dt = o
	du = 2315
	dv = 0
	goto ab
dN:
	ng = m.Env.PyDict_Update(m, o, X)
	a = m.M
	if -1 < ng {
		goto dO
	}
	iL = 0
	nh = m.G4
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_ExceptionMatches(m, ni)
	a = m.M
	if nj == iL {
		goto dP
	}
	nk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nl
	nm = m.G1
	nn = m.G13
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = m.Env.PyErr_Format(m, no, nm+43708, b)
	a = m.M
dP:
	dn = iL
	do = o
	dp = X
	dq = 2315
	dr = 0
	goto bc
dO:
	iM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iM {
		goto bj
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iN
	if iN != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bj:
	nq = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	nr = m.G22
	if nq == nr {
		goto dQ
	}
	b6 = b + 64 | 4
	aV = 0
	b7 = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	ns = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[155])))
	if aD == 0 {
		de = o
		df = aV
		dg = d
		dh = c7
		di = k
		dj = f
		goto ac
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iS {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = iS + 1
dR:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bC = m.Env.PyObject_Vectorcall(m, b8, b6, b7, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
	Fn2410(m, aV)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iT {
		goto bk
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iU
	if iU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bk:
	iV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iV {
		goto bl
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iW
	if iW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bl:
	iX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iX {
		goto bm
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iY
	if iY != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bm:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dd
	if bC != 0 {
		goto dt
	}
	de = dd
	df = dd
	dg = d
	dh = c7
	di = k
	dj = f
	goto ac
dQ:
	da = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	iO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iO {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iO + 1
dS:
	iP = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < iP {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = iP + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = da
	db = 2
	dc = b + 64
	iQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iQ {
		b6 = dc
		aV = bB
		b7 = db
		goto ad
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iR
	if iR != 0 {
		b6 = dc
		aV = bB
		b7 = db
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	b6 = dc
	aV = bB
	b7 = db
	goto ad
du:
	nw = m.Env.PyObject_GetAttr(m, l1, i2)
	a = m.M
	Y = nw
	goto dv
dw:
	nA = m.Env.PyObject_GetAttr(m, Y, i5)
	a = m.M
	w = nA
	goto dx
dy:
	nD = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[156])))
	nE = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if ja == 0 {
		goto dU
	}
	nF = m.T0[ja].(func(*base.Module, int32, int32) int32)(m, ah, i9)
	a = m.M
	q = nF
dV:
	if q != 0 {
		goto dW
	}
	jP = ah
	jQ = d
	jR = 2320
	jS = c
	jT = e
	jU = k
	jV = f
	jW = w
	goto bA
dU:
	nG = m.Env.PyObject_GetAttr(m, ah, i9)
	a = m.M
	q = nG
	goto dV
dW:
	jb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jb {
		goto bn
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jc
	if jc != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bn:
	nH = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[148])))
	nI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	je = *(*int32)(unsafe.Add(a, uint32(nI)+72))
	if je == 0 {
		goto dX
	}
	nJ = m.T0[je].(func(*base.Module, int32, int32) int32)(m, l1, jd)
	a = m.M
	Z = nJ
dY:
	if Z != 0 {
		goto dZ
	}
	dt = q
	du = 2321
	dv = w
	goto ab
dX:
	nK = m.Env.PyObject_GetAttr(m, l1, jd)
	a = m.M
	Z = nK
	goto dY
dZ:
	nL = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[124])))
	nM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if jg == 0 {
		goto d0
	}
	nN = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, l1, jf)
	a = m.M
	aa = nN
d1:
	jh = 2323
	if aa != 0 {
		goto d2
	}
	ai = 0
	aj = q
	ak = 0
	al = Z
	am = d
	an = jh
	ao = c
	ap = e
	aq = k
	ar = f
	as = w
	goto f
d0:
	nO = m.Env.PyObject_GetAttr(m, l1, jf)
	a = m.M
	aa = nO
	goto d1
d2:
	nP = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[157])))
	nQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if jj == 0 {
		goto d3
	}
	nR = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, aa, ji)
	a = m.M
	aE = nR
d4:
	if aE != 0 {
		goto d5
	}
	ai = 0
	aj = q
	ak = aa
	al = Z
	am = d
	an = jh
	ao = c
	ap = e
	aq = k
	ar = f
	as = w
	goto f
d3:
	nS = m.Env.PyObject_GetAttr(m, aa, ji)
	a = m.M
	aE = nS
	goto d4
d5:
	jk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jk {
		goto bo
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jl
	if jl != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bo:
	nT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nU = m.G22
	if nT == nU {
		goto d6
	}
	jq = b + 64 | 4
	aW = q
	jr = 0
	js = -2147483647
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jr
	nV = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[158])))
	if aF == 0 {
		jD = aE
		jE = aW
		jF = Z
		goto d8
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jt {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = jt + 1
d9:
	nW = m.Env.PyObject_Vectorcall(m, aW, jq, js, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nW
	nX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2410(m, nX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ju = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ju {
		goto bp
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jv
	if jv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bp:
	jw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jw {
		goto bq
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jx
	if jx != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bq:
	jy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jy {
		goto br
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jz
	if jz != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
br:
	jA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jA {
		goto bs
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jB
	if jB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bs:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jC != 0 {
		goto ds
	}
	dm = 0
	jD = dm
	jE = dm
	jF = dm
d8:
	dn = jD
	do = jE
	dp = jF
	dq = 2320
	dr = w
	goto bc
d6:
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	dl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	jm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jm {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = jm + 1
ea:
	jn = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jn {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = jn + 1
eb:
	jo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jo {
		goto bt
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jp
	if jp != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bt:
	jq = b + 64
	aW = dl
	jr = b9
	js = 2
	goto d7
}
func Fn6063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bP, b, al, A, am, P, an, Q, ao, R, ap, bQ, bR, S, aq int32
	var T, ar, U, as, B, bS, bT, bU, bV, bW, at, au, V, W, bX, X int32
	var Y, k, l, bY, bZ, b0, b1, av, aw, Z, b2, aa, b3, q, ax, ay int32
	var b4, b5, b6, az, e, b7, b8, ab, ac, aA, aB, aC, aD, r, aE, n int32
	var aF, aG, C, aH, aI, aJ, aK, aL, aM, aN, b9, ad, ca, s, aO, aP int32
	var cb, cc, cd, aQ, f, ce, aR, cf, aS, cg, ch, c, aT, aU, ci, aV int32
	var cj, aW, ck, cl, d, aX, cm, ae, cn, t, aY, aZ, co, cp, cq, a0 int32
	var g, cr, a1, cs, a2, ct, cu, h, a3, a4, cv, cw, af, ag, a5, a6 int32
	var a7, a8, u, o, a9, ba, bb, v, bc, bd, be, bf, cx, cy, ah, ai int32
	var bg, bh, bi, bj, p, bk, w, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, D, E, aj, bv, bw, F, bx, by, j, G, bz, bA, i, bB, x int32
	var H, bC, bD, I, bE, bF, J, bG, bH, y, K, cz, cA, cB, L, bI int32
	var bJ, N, bK, bL, O, bM, bN, bO, z int32
	var cC, cD int64
	_, _ = bU, cB
	ak = 0
	bP = m.G0
	b = bP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	al = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == ak {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto q
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21106
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, B+104387, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bO = m.G1
	Fn5905(m, bO+89993, 1074, bO+1278)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 21106
	cz = m.G13
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, K+104387, b+32)
	a = m.M
	goto c
O:
	y = l + 2
	goto b
P:
	y = l + 3
	goto b
Q:
	y = l2 + W
	goto b
f:
	aw = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[161])))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[162])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b2, aa, b3)
	a = m.M
	if q == 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		e = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
	e = q
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b8 = m.G22
	if b7 == b8 {
		goto S
	}
	r = e
	aE = b + 68
	n = 0
	aF = -2147483648
T:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	C = Fn5898(m, r, aE, aF)
	a = m.M
	if n == aG {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if C != 0 {
		goto U
	}
	i = 1080
a:
	bB = m.G1
	Fn5905(m, bB+89993, i, bB+1278)
	a = m.M
	x = 0
V:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		z = x
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		z = x
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		z = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = x
	goto e
v:
	at = 3
	au = l2 & at
	if au == at {
		Y = l2
		goto W
	}
	V = b + 80 + l2<<2
	W = 0
X:
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if bX == 0 {
		goto Q
	}
	X = W + 1
	if au^X != 3 {
		V = V + 4
		W = X
		goto X
	}
	Y = l2 + X
W:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 80 + Y<<2
	l = Y
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if bY == 0 {
		y = l
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bZ != 0 {
		goto Z
	}
	y = l + 1
	goto b
L:
	bV = m.G1
	bW = Fn5962(m, l3, am, b+64, b+80, l2, A, bV+91764)
	a = m.M
	if bW < 0 {
		goto c
	}
	goto v
q:
	if l2 != 3 {
		goto N
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto f
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	bQ = m.G1
	bR = Fn5962(m, l3, am, b+64, b+80, l2, A, bQ+91764)
	a = m.M
	if bR < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto v
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	goto r
M:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto s
Z:
	b0 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if b0 == 0 {
		goto O
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if b1 == 0 {
		goto P
	}
	av = l + 4
	if av != 3 {
		k = k + 16
		l = av
		goto Y
	}
	goto f
R:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto w
	}
	b4 = m.G17
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, ay, b5)
	a = m.M
	if b6 != 0 {
		goto ag
	}
	i = 1080
	goto a
w:
	az = Fn5908(m, aa)
	a = m.M
	if az != 0 {
		e = az
		goto t
	}
	i = 1080
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
S:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
ai:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	r = ab
	aE = b + 64
	n = ac
	aF = 1
	goto T
U:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	aN = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[161])))
	ad = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[163])))
	ca = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b9, ad, ca)
	a = m.M
	if s == 0 {
		goto aj
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		f = s
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO + 1
	f = s
z:
	ce = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[164])))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aS == 0 {
		goto ak
	}
	cg = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, f, aR)
	a = m.M
	c = cg
al:
	if c == 0 {
		D = f
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	ci = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[165])))
	cj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aW == 0 {
		goto am
	}
	ck = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, Z, aV)
	a = m.M
	d = ck
an:
	if d != 0 {
		goto ao
	}
	F = 0
ap:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		j = F
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		j = F
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = F
m:
	G = 1081
	if j == 0 {
		i = G
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		i = G
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		i = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = G
	goto a
B:
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	if c == 0 {
		j = aj
		goto m
	}
	F = aj
	goto ap
g:
	E = D
	aj = 0
	goto B
n:
	i = 1081
	goto a
aj:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto aq
	}
	cb = m.G17
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aP, cc)
	a = m.M
	if cd == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aQ = Fn5908(m, ad)
	a = m.M
	if aQ == 0 {
		goto n
	}
	f = aQ
	goto z
ak:
	ch = m.Env.PyObject_GetAttr(m, f, aR)
	a = m.M
	c = ch
	goto al
am:
	cl = m.Env.PyObject_GetAttr(m, Z, aV)
	a = m.M
	d = cl
	goto an
ao:
	aX = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[161])))
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[163])))
	cn = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ae, cn)
	a = m.M
	if t == 0 {
		goto ar
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		g = t
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aY + 1
	g = t
D:
	cr = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[166])))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a2 == 0 {
		goto as
	}
	ct = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, g, a1)
	a = m.M
	h = ct
at:
	if h == 0 {
		E = d
		aj = g
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cw = m.G22
	if cv == cw {
		goto au
	}
	u = h
	o = 0
	a9 = b + 68
	ba = -2147483648
av:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	v = Fn5898(m, u, a9, ba)
	a = m.M
	if o == bb {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if v == 0 {
		D = d
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = m.G22
	if cx == cy {
		goto aw
	}
	p = 0
	bk = b + 68
	w = c
	bl = -2147483646
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bm = Fn5898(m, w, bk, bl)
	a = m.M
	if p == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if bm != 0 {
		x = bm
		goto V
	}
	goto n
ar:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto ay
	}
	co = m.G17
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aZ, cp)
	a = m.M
	if cq == 0 {
		D = d
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	a0 = Fn5908(m, ae)
	a = m.M
	if a0 == 0 {
		D = d
		goto g
	}
	g = a0
	goto D
as:
	cu = m.Env.PyObject_GetAttr(m, g, a1)
	a = m.M
	h = cu
	goto at
au:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a5 + 1
az:
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a6 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a6 + 1
aA:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	u = af
	o = ag
	a9 = b + 64
	ba = 1
	goto av
aw:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bg {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bg + 1
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bh {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh + 1
aC:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	p = ai
	bk = b + 64
	w = ah
	bl = 3
	goto ax
}
func Fn7925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, jt, b, i, ju, ds, jv, dt, jw, jx, W, jy, du, jz, dv, jA int32
	var jB, A, dw, dx, jC, jD, jE, jF, dy, dz, dA, dB, dC, cE, dD, jG int32
	var cF, jH, bm, dE, dF, jI, jJ, jK, dG, cG, v, dH, dI, jL, cH, jM int32
	var bn, dJ, dK, jN, jO, jP, dL, cI, aI, jQ, dM, jR, dN, jS, jT, n int32
	var aJ, dO, dP, dQ, jU, dR, jV, jW, jX, dS, jY, jZ, dT, j0, j1, dU int32
	var dV, cJ, ad, dW, dX, dY, j2, j3, cK, cL, dZ, d0, j4, ae, a3, bQ int32
	var cM, d1, d2, bR, af, ag, j5, j6, ah, d3, d4, cN, d5, d6, d7, d8 int32
	var j7, j8, a4, d9, ea, eb, j9, ec, ed, cO, ee, ef, bS, bT, eg, eh int32
	var aK, bo, ei, ej, F, G, H, aL, aM, ka, ek, kb, el, kc, kd, bp int32
	var em, en, o, eo, ke, ep, kf, eq, kg, kh, X, er, es, ki, et, kj int32
	var eu, kk, kl, aN, ev, ew, ex, km, kn, e, ey, ez, eA, eB, eC, ko int32
	var kp, kq, kr, eD, eE, eF, ks, kt, ku, kv, kw, kx, ky, eG, eH, eI int32
	var eJ, eK, eL, kz, eM, bU, kA, kB, kC, kD, kE, kF, eN, kG, kH, kI int32
	var kJ, kK, kL, kM, kN, kO, eO, eP, j, eQ, kP, eR, kQ, eS, kR, kS int32
	var p, cP, cQ, kT, eT, kU, kV, kW, eU, kX, kY, eV, kZ, k0, eW, eX int32
	var cR, ai, cS, eY, eZ, k1, k2, cT, cU, e0, e1, k3, aj, a5, w, cV int32
	var e2, e3, ak, aO, aP, aQ, g, aR, aS, I, al, am, B, C, k4, k5 int32
	var c, e4, e5, k6, e6, k7, e7, e8, k8, e9, k9, fa, la, lb, Y, a6 int32
	var lc, ld, fb, le, fc, lf, lg, Z, lh, fd, fe, ff, li, lj, fg, lk int32
	var ll, lm, D, ln, fh, fi, fj, lo, lp, fk, fl, fm, fn, cW, lq, lr int32
	var fo, ls, lt, bV, cX, bW, fp, bX, bq, aa, aT, an, lu, lv, fq, lw int32
	var cY, fr, cZ, fs, c0, ft, bY, c1, fu, lx, ly, lz, lA, fv, lB, fw int32
	var fx, aU, fy, fz, fA, fB, lC, a7, lD, lE, fC, a8, fD, fE, lF, lG int32
	var fF, lH, fG, lI, lJ, c2, fH, fI, fJ, fK, fL, d, h, fM, lK, lL int32
	var l, fN, fO, fP, fQ, lM, lN, fR, fS, bZ, fT, lO, fU, c3, fV, fW int32
	var br, lP, lQ, lR, lS, fX, fY, lT, lU, lV, bs, fZ, c4, f0, bt, f1 int32
	var x, f2, f3, c5, lW, c6, a9, f4, f5, f6, f7, lX, f8, f9, lY, lZ int32
	var l2, l3, l4, ga, gb, gc, gd, ge, gf, gg, gh, bu, k, gi, gj, gk int32
	var gl, r, gm, gn, l5, l6, l7, l8, gp, gq, gr, gs, gt, gu, l9, gv int32
	var ma, mb, s, gw, gx, mc, gy, gz, md, me, mf, mg, gA, mh, bv, mi int32
	var c7, aV, mj, gB, c8, gC, c9, gD, mk, aW, t, y, ml, gE, mm, gF int32
	var mn, mo, q, gG, mp, gH, mq, gI, mr, ms, ba, mt, mu, bb, gJ, gK int32
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, b0, gZ int32
	var g0, g1, g2, g3, b1, g4, g5, g6, b2, g7, g8, g9, ha, mv, b3, aX int32
	var ao, mw, hb, mx, my, mz, mA, mB, da, hc, db, hd, mC, he, dc, hf int32
	var mD, mE, dd, hg, z, hh, mF, mG, mH, mI, hi, hj, hk, mJ, hl, mK int32
	var hm, mL, mM, aY, hn, mN, ho, hp, hq, hr, bc, de, mO, mP, E, hs int32
	var mQ, mR, mS, ht, df, mT, hu, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int32
	var m3, m4, b4, ab, hv, m5, m6, m7, hw, bw, hx, hy, m8, m9, dg, dh int32
	var hz, hA, hB, hC, bx, hD, di, hE, bd, hF, hG, hH, hI, dj, hJ, hK int32
	var hL, b5, b6, b7, b8, b9, ca, cb, ap, na, hM, hN, nb, nc, nd, ne int32
	var nf, ng, be, aq, ar, hO, cc, hP, hQ, hR, hS, hT, hU, cd, hV, hW int32
	var hX, hY, hZ, ce, h0, h1, h2, cf, h3, h4, h5, h6, h7, h8, h9, ia int32
	var ib, ic, f, nh, ni, id, ie, nj, dk, nk, by, ig, ih, nl, nm, nn int32
	var dl, no, ii, np, ij, nq, nr, cg, ik, ns, dm, il, im, in, as, io int32
	var nt, nu, bf, ip, iq, ch, nv, nw, ci, cj, ir, is, it, iu, iv, bz int32
	var bg, iw, bh, ix, iy, iz, iA, iB, iC, iD, nx, iE, ny, iF, nz, nA int32
	var aZ, nB, iG, iH, iI, iJ, iK, at, au, a0, a1, iL, iM, iN, iO, nC int32
	var nD, iP, nE, iQ, nF, nG, a2, iR, nH, nI, nJ, iS, nK, iT, iU, iV int32
	var ck, cl, cm, cn, bA, bB, bC, dn, do, bi, bj, bk, iW, iX, iY, bD int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, iZ, i0, i1, i2 int32
	var bE, bF, dp, av, aw, ax, ay, az, co, ac, bG, bl, cp, bH, bI, bJ int32
	var bK, bL, bM, bN, cq, i3, i4, cr, i5, i6, cs, i7, i8, ct, i9, ja int32
	var jb, nL, cu, cv, dq, cw, cx, dr, cy, cz, cA, cB, cC, cD, jc, bO int32
	var aA, aB, aC, bP, aD, aE, aF, aG, aH, jd, je, jf, jg, jh, ji, jj int32
	var jk, jl, jm, jn, jo, jp, jq, jr, js int32
	_, _, _, _, _, _, _ = jX, kO, kW, lS, lV, l2, mS
	u = 0
	jt = m.G0
	b = jt - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto bw
	}
	bE = u
	bF = 170
p:
	dp = 0
	av = bE
	aw = bF
	ax = dp
	ay = dp
	az = dp
d:
	co = 0
	ac = b
	bG = av
	bl = i
	cp = aw
	bH = co
	bI = ax
	bJ = ay
	bK = az
	bL = co
	bM = co
	bN = co
A:
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	if cq == 0 {
		goto B
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < i3 {
		goto B
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = i4
	if i4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
B:
	cr = *(*int32)(unsafe.Add(a, uint32(ac)+160))
	if cr == 0 {
		goto C
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < i5 {
		goto C
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = i6
	if i6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
C:
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+156))
	if cs == 0 {
		goto D
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < i7 {
		goto D
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = i8
	if i8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
D:
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+152))
	if ct == 0 {
		goto E
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < i9 {
		goto E
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ja
	if ja != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
E:
	jb = m.G1
	Fn7795(m, jb+85563, cp, jb+1337)
	a = m.M
	if bl != 0 {
		goto bx
	}
	bO = ac
	aA = bG
	aB = bH
	aC = bI
	bP = 0
	aD = bJ
	aE = bK
	aF = bL
	aG = bM
	aH = bN
q:
	if aA == 0 {
		goto F
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jd {
		goto F
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = je
	if je != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
F:
	if aD == 0 {
		goto G
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jf {
		goto G
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jg
	if jg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
G:
	if aC == 0 {
		goto H
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jh {
		goto H
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ji
	if ji != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
H:
	if aE == 0 {
		goto I
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jj {
		goto I
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jk
	if jk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
I:
	if aB == 0 {
		goto J
	}
	jl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jl {
		goto J
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jm
	if jm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	if aF == 0 {
		goto K
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jn {
		goto K
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jo
	if jo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
K:
	if aG == 0 {
		goto L
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jp {
		goto L
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jq
	if jq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
L:
	if aH == 0 {
		goto M
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jr {
		goto M
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = js
	if js != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	m.G0 = bO + 176
	return bP
ak:
	if 1073741823 < dr {
		bO = cu
		aA = cv
		aB = cw
		aC = cx
		bP = cy
		aD = cz
		aE = cA
		aF = cB
		aG = cC
		aH = cD
		goto q
	}
	jc = dr + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = jc
	if jc != 0 {
		bO = cu
		aA = cv
		aB = cw
		aC = cx
		bP = cy
		aD = cz
		aE = cA
		aF = cB
		aG = cC
		aH = cD
		goto q
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	bO = cu
	aA = cv
	aB = cw
	aC = cx
	bP = cy
	aD = cz
	aE = cA
	aF = cB
	aG = cC
	aH = cD
	goto q
bw:
	ju = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[167])))
	jv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if dt == 0 {
		goto by
	}
	jw = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, l1, ds)
	a = m.M
	W = jw
bz:
	if W == 0 {
		i2 = u
		goto al
	}
	jy = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[168])))
	jz = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if dv == 0 {
		goto bA
	}
	jA = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, W, du)
	a = m.M
	A = jA
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = A
	if A != 0 {
		goto bC
	}
	F = 0
	G = 172
	H = W
a:
	aL = 0
	J = b
	K = F
	L = i
	N = G
	O = aL
	P = aL
	Q = H
	R = aL
	S = aL
	T = aL
	U = aL
	V = aL
e:
	iZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iZ {
		ac = J
		bG = K
		bl = L
		cp = N
		bH = O
		bI = P
		bJ = R
		bK = S
		bL = T
		bM = U
		bN = V
		goto A
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i0
	if i0 != 0 {
		ac = J
		bG = K
		bl = L
		cp = N
		bH = O
		bI = P
		bJ = R
		bK = S
		bL = T
		bM = U
		bN = V
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ac = J
	bG = K
	bl = L
	cp = N
	bH = O
	bI = P
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	goto A
by:
	jx = m.Env.PyObject_GetAttr(m, l1, ds)
	a = m.M
	W = jx
	goto bz
al:
	bE = i2
	bF = 172
	goto p
bA:
	jB = m.Env.PyObject_GetAttr(m, W, du)
	a = m.M
	A = jB
	goto bB
am:
	bE = 0
	bF = 173
	goto p
an:
	i1 = 0
	av = o
	aw = er
	ax = i1
	ay = es
	az = i1
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l0
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eo {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eo + 1
bD:
	ke = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[167])))
	kf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if eq == 0 {
		goto bE
	}
	kg = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, l1, ep)
	a = m.M
	X = kg
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	er = 177
	es = 0
	if X == es {
		goto an
	}
	ki = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[168])))
	kj = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eu == 0 {
		goto bG
	}
	kk = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, X, et)
	a = m.M
	aN = kk
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aN
	if aN == 0 {
		goto an
	}
	ev = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ev {
		goto ao
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ew
	if ew != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	e = m.Env.PyObject_VectorcallMethod(m, kn, b+140, int32(-2147483646), ex)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ey {
		goto ap
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ez
	if ez != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eA {
		goto aq
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eB
	if eB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aq:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eC
	if e != 0 {
		goto bI
	}
	eJ = er
	eK = 0
bJ:
	av = o
	aw = eJ
	ax = 0
	ay = eK
	az = eC
	goto d
ar:
	ka = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[170])))
	kb = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	el = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if el == 0 {
		goto bK
	}
	kc = m.T0[el].(func(*base.Module, int32, int32) int32)(m, aM, ek)
	a = m.M
	bp = kc
bL:
	if bp == 0 {
		goto am
	}
	em = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < em {
		o = bp
		goto r
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = en
	if en != 0 {
		o = bp
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	o = bp
	goto r
bC:
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dw {
		goto as
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dx
	if dx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	jC = m.G12
	if A == jC {
		goto at
	}
	jD = m.G11
	if A == jD {
		goto at
	}
	jE = m.G5
	if A != jE {
		goto bM
	}
at:
	jF = m.G12
	dA = base.B2i32(A == jF)
bN:
	dB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dB {
		goto au
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dC
	if dC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cE
	if dA == cE {
		goto bO
	}
	dD = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[171])))
	cF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[172])))
	jH = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, jG, cF, jH)
	a = m.M
	if bm == 0 {
		goto bP
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dE {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dE + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bm
	aM = bm
	goto ar
bM:
	dy = 0
	dz = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if dz < dy {
		i2 = dy
		goto al
	}
	dA = dz
	goto bN
bO:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto bR
	}
	bE = cE
	bF = 175
	goto p
bP:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto av
	}
	jI = m.G17
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_GivenExceptionMatches(m, dF, jJ)
	a = m.M
	if jK != 0 {
		goto bS
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dG
	bE = dG
	bF = 173
	goto p
av:
	cG = Fn7798(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cG
	if cG != 0 {
		aM = cG
		goto ar
	}
	goto am
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bR:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dH
	dI = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[171])))
	cH = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[172])))
	jM = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, jL, cH, jM)
	a = m.M
	if bn == dH {
		goto bT
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dJ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dJ + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bn
	aI = bn
bV:
	jQ = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[170])))
	jR = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if dN == 0 {
		goto bW
	}
	jS = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, aI, dM)
	a = m.M
	n = jS
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n
	aJ = 175
	if n == 0 {
		goto aw
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dO {
		goto ax
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dP
	if dP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ax:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dQ
	jU = m.G5
	if n != jU {
		goto bY
	}
	dR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dR + 14935
	jV = m.G4
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.Env.PyErr_Format(m, jW, dR+104551, b)
	a = m.M
	F = dQ
	G = aJ
	H = v
	goto a
bT:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto ay
	}
	jN = m.G17
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_GivenExceptionMatches(m, dK, jO)
	a = m.M
	if jP != 0 {
		goto bZ
	}
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	F = dL
	G = 175
	H = v
	goto a
ay:
	cI = Fn7798(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cI
	if cI != 0 {
		aI = cI
		goto bV
	}
	F = 0
	G = 175
	H = v
	goto a
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bW:
	jT = m.Env.PyObject_GetAttr(m, aI, dM)
	a = m.M
	n = jT
	goto bX
aw:
	F = 0
	G = aJ
	H = v
	goto a
bY:
	dS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jY = m.G10
	jZ = m.G1
	if dS == jY {
		goto b0
	}
	dT = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[173])))
	j0 = m.G38
	if dS != j0 {
		goto b1
	}
b0:
	j1 = m.Env.PyDict_Size(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j1
	dU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dU {
		ae = n
		a3 = 1
		goto i
	}
	dV = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dU + dV
	ae = n
	a3 = dV
i:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ae
	if ae == 0 {
		goto aw
	}
	bQ = ae
	cM = a3
az:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d1 {
		goto aA
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d2
	if d2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bR
	af = bR
	ag = bR
b2:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	j6 = Fn7926(m, bQ, j5, b+168, b+160, b+156, cM)
	a = m.M
	switch j6 + 1 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ag == 0 {
		goto N
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d3 {
		goto N
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d4
	if d4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if af == 0 {
		goto O
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d5 {
		goto O
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d6
	if d6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	d7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d7 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d7 + 1
b5:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d8
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	a4 = m.Env.PyObject_VectorcallMethod(m, j8, b+140, int32(-2147483647), d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d9 {
		goto aB
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ea
	if ea != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aB:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eb
	if a4 == eb {
		goto aC
	}
	j9 = m.Env.PyDict_SetItem(m, v, a4, cN)
	a = m.M
	if j9 != 0 {
		goto aC
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ec {
		goto aD
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ed
	if ed != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	af = cN
	ag = ah
	goto b2
b1:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cJ
	if dT == cJ {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	ad = m.Env.PyObject_VectorcallMethod(m, dT, b+140, int32(-2147483647), int32(0))
	a = m.M
	if ad != 0 {
		goto b7
	}
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dW
	F = dW
	G = aJ
	H = v
	goto a
b6:
	j4 = m.Env.PyObject_GetIter(m, n)
	a = m.M
	ae = j4
	a3 = cJ
	goto i
b7:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	j2 = m.G32
	if dY == j2 {
		bQ = ad
		cM = dX
		goto az
	}
	j3 = m.G37
	if dY == j3 {
		bQ = ad
		cM = dX
		goto az
	}
	cK = m.Env.PyObject_GetIter(m, ad)
	a = m.M
	cL = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dZ {
		ae = cK
		a3 = cL
		goto i
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d0
	if d0 != 0 {
		ae = cK
		a3 = cL
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ae = cK
	a3 = cL
	goto i
s:
	bo = 0
	if aK == bo {
		F = bo
		G = aJ
		H = v
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ei {
		F = bo
		G = aJ
		H = v
		goto a
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ej
	if ej != 0 {
		F = bo
		G = aJ
		H = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	F = bo
	G = aJ
	H = v
	goto a
aE:
	eg = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eg {
		aK = bS
		goto s
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = eh
	if eh != 0 {
		aK = bS
		goto s
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	aK = bS
	goto s
aC:
	bS = cN
	bT = ah
	goto aE
b3:
	if ag == 0 {
		aK = af
		goto s
	}
	bS = af
	bT = ag
	goto aE
b4:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ee = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ee {
		goto aF
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = ef
	if ef != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aF:
	Fn7769(m, ag)
	a = m.M
	Fn7769(m, af)
	a = m.M
	o = v
	goto r
bK:
	kd = m.Env.PyObject_GetAttr(m, aM, ek)
	a = m.M
	bp = kd
	goto bL
bE:
	kh = m.Env.PyObject_GetAttr(m, l1, ep)
	a = m.M
	X = kh
	goto bF
bG:
	kl = m.Env.PyObject_GetAttr(m, X, et)
	a = m.M
	aN = kl
	goto bH
aG:
	bD = 0
	J = b
	K = iW
	L = i
	N = iX
	O = bD
	P = iY
	Q = bU
	R = e
	S = bD
	T = bD
	U = bD
	V = bD
	goto e
aH:
	iW = o
	iX = 179
	iY = eN
	goto aG
aI:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eQ
	kP = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[175])))
	kQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if eS == eQ {
		goto b8
	}
	kR = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, l1, eR)
	a = m.M
	p = kR
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p
	cP = 181
	cQ = 0
	if p == cQ {
		goto aJ
	}
	kT = m.G5
	if p != kT {
		goto ca
	}
	eT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eT + 17717
	kU = m.G4
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_Format(m, kV, eT+104551, b+16)
	a = m.M
	av = j
	aw = cP
	ax = cQ
	ay = e
	az = 0
	goto d
aK:
	kA = m.G5
	if o != kA {
		goto cb
	}
	kB = m.G1
	kC = m.G13
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	m.Env.PyErr_SetString(m, kD, kB+49899)
	a = m.M
	kE = m.G5
	iW = kE
	iX = 179
	iY = 0
	goto aG
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eL
	kz = m.G10
	eM = Fn7783(m, kz, b+144, -2147483647)
	a = m.M
	if eM != 0 {
		bU = eM
		goto aK
	}
	av = o
	aw = 179
	ax = eL
	ay = e
	az = 0
	goto d
bI:
	ko = m.G12
	if e == ko {
		goto aL
	}
	kp = m.G11
	if e == kp {
		goto aL
	}
	kq = m.G5
	if e != kq {
		goto cd
	}
aL:
	kr = m.G12
	eF = base.B2i32(e == kr)
ce:
	if eF != 0 {
		goto cf
	}
	j = o
	goto aI
cd:
	eD = 0
	eE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if eD <= eE {
		eF = eE
		goto ce
	}
	av = o
	aw = 178
	ax = eD
	ay = e
	az = 0
	goto d
cf:
	ks = m.G5
	if e != ks {
		goto cg
	}
	kt = m.G1
	ku = m.G13
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	m.Env.PyErr_SetString(m, kv, kt+49899)
	a = m.M
	kw = m.G5
	eH = 179
	eI = kw
ch:
	eJ = eH
	eK = eI
	goto bJ
cg:
	kx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ky = m.G10
	if kx != ky {
		goto cc
	}
	eG = m.Env.PyDict_Copy(m, e)
	a = m.M
	if eG != 0 {
		bU = eG
		goto aK
	}
	eH = 179
	eI = e
	goto ch
cb:
	kF = m.Env.PyDict_Update(m, bU, o)
	a = m.M
	if -1 < kF {
		goto ci
	}
	eN = 0
	kG = m.G4
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_ExceptionMatches(m, kH)
	a = m.M
	if kI == eN {
		goto aH
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kK
	kL = m.G1
	kM = m.G13
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_Format(m, kN, kL+43708, b+96)
	a = m.M
	goto aH
ci:
	eO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eO {
		goto aM
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eP
	if eP != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	j = bU
	goto aI
b8:
	kS = m.Env.PyObject_GetAttr(m, l1, eR)
	a = m.M
	p = kS
	goto b9
aJ:
	av = j
	aw = cP
	ax = cQ
	ay = e
	az = 0
	goto d
ca:
	eU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kX = m.G10
	kY = m.G1
	if eU == kX {
		goto cj
	}
	eV = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[176])))
	kZ = m.G38
	if eU != kZ {
		goto ck
	}
cj:
	k0 = m.Env.PyDict_Size(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k0
	eW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eW {
		aj = p
		a5 = 1
		goto j
	}
	eX = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eW + eX
	aj = p
	a5 = eX
j:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aj
	if aj == 0 {
		goto aJ
	}
	w = aj
	cV = a5
aN:
	e2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e2 {
		goto aO
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e3
	if e3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aO:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ak
	aO = ak
	aP = ak
	aQ = ak
	g = ak
	aR = ak
	aS = ak
h:
	I = aP
	al = aS
	am = aQ
	B = aO
	C = aR
cl:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	k5 = Fn7926(m, w, k4, b+164, 0, b+172, cV)
	a = m.M
	switch k5 + 1 {
	case 0:
		J = b
		K = j
		L = i
		N = 181
		O = I
		P = al
		Q = w
		R = e
		S = am
		T = B
		U = C
		V = g
		goto e
	case 1:
		goto cm
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if al == 0 {
		goto P
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e4 {
		goto P
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e5
	if e5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	k6 = m.G5
	e6 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < e6 {
		goto cn
	}
	k7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k7))) = e6 + 1
cn:
	if am == 0 {
		goto Q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto Q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	k8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[177])))
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if fa == 0 {
		goto co
	}
	la = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, c, e9)
	a = m.M
	Y = la
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Y
	a6 = 183
	lc = m.G5
	if Y == 0 {
		bi = a6
		bj = I
		bk = lc
		goto k
	}
	ld = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[178])))
	le = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if fc == 0 {
		goto cq
	}
	lf = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, Y, fb)
	a = m.M
	Z = lf
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Z
	lh = m.G5
	if Z == 0 {
		bi = a6
		bj = I
		bk = lh
		goto k
	}
	fd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fd {
		goto aP
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fe
	if fe != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aP:
	ff = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	li = m.G10
	lj = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[179])))
	if ff == li {
		goto cs
	}
	lk = m.G38
	if ff != lk {
		goto ct
	}
cs:
	ll = Fn7927(m, Z, fg)
	a = m.M
	D = ll
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	ln = m.G5
	if D == 0 {
		bi = a6
		bj = I
		bk = ln
		goto k
	}
	fh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fh {
		goto aQ
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fi
	if fi != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aQ:
	fj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lo = m.G37
	if fj == lo {
		goto cv
	}
	lp = m.G32
	if fj != lp {
		goto cw
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = D
	fk = 0
	fl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fl {
		bX = fk
		bq = fk
		goto R
	}
	fm = fl + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = fm
	fn = 0
	bV = fn
	cX = fm
	bW = fn
cx:
	if 1073741823 < cX {
		bX = bV
		bq = bW
		goto R
	}
	fp = cX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fp
	if fp != 0 {
		bX = bV
		bq = bW
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	bX = bV
	bq = bW
R:
	aa = I
	aT = bX
cy:
	an = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bq != 0 {
		goto cz
	}
	lu = *(*int32)(unsafe.Add(a, uint32(an)+4))
	lv = m.G37
	fq = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if lu != lv {
		goto cA
	}
	if fq <= aT {
		goto t
	}
	lw = *(*int32)(unsafe.Add(a, uint32(an)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(lw+aT<<2)))
	fr = *(*int32)(unsafe.Add(a, uint32(cY)))
	if fr < 1073741824 {
		c0 = cY
		ft = fr
		goto aR
	}
	bY = cY
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bY
	aU = bY
	fy = aT + 1
cB:
	if aa == 0 {
		goto S
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fz {
		goto S
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fA
	if fA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	fB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fB {
		a7 = j
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fB + 1
	lC = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a7 = lC
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[180])))
	fC = 0
	a8 = m.Env.PyObject_VectorcallMethod(m, lE, b+140, int32(-2147483646), fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a8
	if a7 == fC {
		goto T
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fD {
		goto T
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fE
	if fE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	lF = m.G5
	if a8 != 0 {
		goto cD
	}
	bi = 184
	bj = aU
	bk = lF
k:
	J = b
	K = j
	L = i
	N = bi
	O = bj
	P = c
	Q = w
	R = e
	S = bk
	T = B
	U = C
	V = g
	goto e
ck:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cR
	if eV == cR {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	ai = m.Env.PyObject_VectorcallMethod(m, eV, b+140, int32(-2147483647), int32(0))
	a = m.M
	if ai != 0 {
		goto cF
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cS
	av = j
	aw = cP
	ax = cS
	ay = e
	az = cS
	goto d
cE:
	k3 = m.Env.PyObject_GetIter(m, p)
	a = m.M
	aj = k3
	a5 = cR
	goto j
cF:
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	k1 = m.G32
	if eZ == k1 {
		w = ai
		cV = eY
		goto aN
	}
	k2 = m.G37
	if eZ == k2 {
		w = ai
		cV = eY
		goto aN
	}
	cT = m.Env.PyObject_GetIter(m, ai)
	a = m.M
	cU = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e0 {
		aj = cT
		a5 = cU
		goto j
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e1
	if e1 != 0 {
		aj = cT
		a5 = cU
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aj = cT
	a5 = cU
	goto j
b:
	J = b
	K = j
	L = i
	N = 188
	O = d
	P = c
	Q = w
	R = e
	S = h
	T = B
	U = C
	V = g
	goto e
cG:
	J = b
	K = j
	L = i
	N = dn
	O = d
	P = c
	Q = w
	R = e
	S = do
	T = k
	U = r
	V = s
	goto e
U:
	goto cG
l:
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	aO = k
	aP = d
	aQ = bB
	g = bC
	aR = r
	aS = c
	goto h
u:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	bA = cl
	bB = cm
	bC = cn
	goto l
aT:
	nC = m.G5
	if iO == 0 {
		aO = k
		aP = d
		aQ = nC
		g = s
		aR = r
		aS = c
		goto h
	}
	nD = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[181])))
	nE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if iQ == 0 {
		goto cH
	}
	nF = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, c, iP)
	a = m.M
	a2 = nF
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
	iR = 194
	nH = m.G5
	if a2 == 0 {
		dn = iR
		do = nH
		goto U
	}
	nI = m.Env.PyDict_SetItem(m, i, a2, s)
	a = m.M
	nJ = m.G5
	if nI < 0 {
		dn = iR
		do = nJ
		goto U
	}
	iS = *(*int32)(unsafe.Add(a, uint32(a2)))
	nK = m.G5
	if iS <= 1073741823 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = 0
	aO = k
	aP = d
	aQ = nK
	g = s
	aR = r
	aS = c
	goto h
aU:
	J = b
	K = j
	L = i
	N = iL
	O = iM
	P = c
	Q = w
	R = e
	S = iN
	T = k
	U = r
	V = g
	goto e
f:
	iL = a0
	iM = a1
	iN = h
	goto aU
c:
	iL = at
	iM = d
	iN = au
	goto aU
g:
	nh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh)+87)))
	if ni&32 == 0 {
		goto cK
	}
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = id
	ie = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[171])))
	dk = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[182])))
	nk = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, nj, dk, nk)
	a = m.M
	if by == id {
		goto cL
	}
	ig = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ig {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ig + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = by
	as = by
cN:
	io = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < io {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = io + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	bf = m.Env.PyObject_VectorcallMethod(m, nu, b+140, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bf
	ip = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ip {
		goto aV
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iq
	if iq != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aV:
	ch = 204
	if bf == 0 {
		at = ch
		au = f
		goto c
	}
	nv = *(*int32)(unsafe.Add(a, uint32(as)+4))
	nw = m.G22
	if nv == nw {
		goto cP
	}
	iv = -2147483646
	bz = as
	bg = 0
	iw = b + 144
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	bh = Fn7783(m, bz, iw, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bh
	if bg == 0 {
		goto V
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ix {
		goto V
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iy
	if iy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iz {
		goto aW
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iA
	if iA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	iB = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iB {
		goto aX
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iC
	if iC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aX:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iD
	if bh == iD {
		at = ch
		au = f
		goto c
	}
	nx = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[181])))
	ny = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if iF == 0 {
		goto cR
	}
	nz = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, c, iE)
	a = m.M
	aZ = nz
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aZ
	if aZ == 0 {
		at = ch
		au = f
		goto c
	}
	nB = m.Env.PyDict_SetItem(m, i, aZ, bh)
	a = m.M
	if nB < 0 {
		at = ch
		au = f
		goto c
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iG {
		goto aY
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iH
	if iH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if iI <= 1073741823 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b+152))) = 0
	aO = k
	aP = d
	aQ = f
	aR = r
	aS = c
	goto h
aZ:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	f = ic
	goto g
cU:
	ib = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ib
	if ib != 0 {
		f = h
		goto g
	}
	ic = h
	goto aZ
cV:
	h9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h9 {
		a0 = aq
		a1 = ar
		goto f
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ia
	if ia != 0 {
		a0 = aq
		a1 = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	a0 = aq
	a1 = ar
	goto f
cW:
	hT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hT {
		goto a0
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hU
	if hU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a0:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cd == 0 {
		goto W
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hV {
		goto W
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hW
	if hW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hX {
		goto a1
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hY
	if hY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hZ
	ce = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ce == hZ {
		goto X
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h0 {
		goto X
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h1
	if h1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
X:
	h2 = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	cf = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = aW
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h3
	if cf == h3 {
		goto Y
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < h4 {
		goto Y
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = h5
	if h5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
Y:
	if t == 0 {
		goto Z
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h6 {
		goto Z
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h7
	if h7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	if y != 0 {
		goto cX
	}
	f = h
	goto g
m:
	hO = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = aW
	if cc == 0 {
		goto aa
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hP {
		goto aa
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hQ
	if hQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aa:
	if t == 0 {
		goto ab
	}
	hR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hR {
		goto ab
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hS
	if hS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	if y != 0 {
		goto cV
	}
	a0 = aq
	a1 = ar
	goto f
v:
	cb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	Fn7769(m, b7)
	a = m.M
	Fn7769(m, ca)
	a = m.M
	Fn7769(m, ap)
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn7769(m, na)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ap
	Fn7931(m, cb, b+124, b+120, b+116)
	a = m.M
	Fn7917(m, cb, b+136, b+132, b+128)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hM {
		goto a2
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hN
	if hN != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a2:
	nb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	nc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	nd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn7932(m, cb, nb, nc, nd)
	a = m.M
	ne = *(*int32)(unsafe.Add(a, uint32(b)+136))
	nf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ng = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn7820(m, cb, ne, nf, ng)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	aq = b8
	ar = b9
	goto m
w:
	b7 = 0
	b8 = b5
	b9 = d
	ca = b6
	goto v
a3:
	if hr != 0 {
		goto cW
	}
	bc = 201
	de = 0
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[184])))
	E = Fn7784(m, mP)
	a = m.M
	if E == de {
		b5 = bc
		b6 = de
		goto w
	}
	if d != 0 {
		goto cY
	}
	hs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hs + 50879
	mQ = m.G35
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_Format(m, mR, hs+5851, b+32)
	a = m.M
	ht = 0
	b7 = E
	b8 = bc
	b9 = ht
	ca = ht
	goto v
cZ:
	mJ = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[181])))
	mK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if hm == 0 {
		goto c0
	}
	mL = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, c, hl)
	a = m.M
	aY = mL
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aY
	hn = 209
	if aY == 0 {
		a0 = hn
		a1 = d
		goto f
	}
	mN = m.Env.PyDict_SetItem(m, i, aY, h)
	a = m.M
	if mN < 0 {
		a0 = hn
		a1 = d
		goto f
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aY)))
	if ho <= 1073741823 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b+152))) = 0
	aO = k
	aP = d
	aQ = h
	aR = r
	aS = c
	goto h
a4:
	if gu == 0 {
		goto c3
	}
	l9 = m.G5
	if h != l9 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l0
	gv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gv {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gv + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	s = m.Env.PyObject_VectorcallMethod(m, mb, b+140, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = s
	gw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gw {
		goto a5
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gx
	if gx != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	mc = m.G5
	if s != 0 {
		goto c6
	}
	at = 192
	au = mc
	goto c
cm:
	gq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gq {
		goto a6
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gr
	if gr != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a6:
	gs = *(*int32)(unsafe.Add(a, uint32(i)))
	if gs <= 1073741823 {
		goto c7
	}
	bO = b
	aA = j
	aB = I
	aC = al
	bP = i
	aD = e
	aE = am
	aF = B
	aG = C
	aH = g
	goto q
co:
	lb = m.Env.PyObject_GetAttr(m, c, e9)
	a = m.M
	Y = lb
	goto cp
cq:
	lg = m.Env.PyObject_GetAttr(m, Y, fb)
	a = m.M
	Z = lg
	goto cr
ct:
	lm = m.Env.PyObject_GetItem(m, Z, fg)
	a = m.M
	D = lm
	goto cu
cw:
	cW = m.Env.PyObject_GetIter(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cW
	lq = m.G5
	if cW == 0 {
		bi = a6
		bj = I
		bk = lq
		goto k
	}
	lr = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(lr)+112))
	ls = m.G5
	if fo == 0 {
		bi = a6
		bj = I
		bk = ls
		goto k
	}
	lt = *(*int32)(unsafe.Add(a, uint32(D)))
	bV = -1
	cX = lt
	bW = fo
	goto cx
n:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l0
	fM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fM {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fM + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	l = m.Env.PyObject_VectorcallMethod(m, lL, b+140, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l
	fN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fN {
		goto a7
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fO
	if fO != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a7:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fP
	if l == fP {
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lM = m.G32
	if fQ == lM {
		goto c9
	}
	lN = m.G37
	if fQ != lN {
		goto da
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fR != 2 {
		br = fR
		goto a8
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fT {
		fU = fS
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fT + 1
	lO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fU = lO
db:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bZ
	c3 = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fV {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = fV + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c3
	bt = bZ
a9:
	f1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if f1 <= 1073741823 {
		goto dd
	}
	bu = b + 160
	k = bt
x:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(bu))) = gi
	if B == gi {
		goto ac
	}
	gj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gj {
		goto ac
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gk
	if gk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gl
	r = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if C == gl {
		goto ad
	}
	gm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gm {
		goto ad
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gn
	if gn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	l5 = m.G12
	if k == l5 {
		goto ba
	}
	l6 = m.G11
	if k == l6 {
		goto ba
	}
	l7 = m.G5
	if k != l7 {
		goto de
	}
ba:
	l8 = m.G12
	gu = base.B2i32(k == l8)
	goto a4
bb:
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	d = fK
	h = fL
	goto n
df:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fH = *(*int32)(unsafe.Add(a, uint32(c2)))
	if fH <= 1073741823 {
		goto dg
	}
	d = aU
	h = a8
	goto n
t:
	fv = *(*int32)(unsafe.Add(a, uint32(an)))
	lB = m.G5
	if 1073741823 < fv {
		d = aa
		h = lB
		goto n
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fw
	fx = m.G5
	if fw == 0 {
		fJ = an
		fK = aa
		fL = fx
		goto bb
	}
	d = aa
	h = fx
	goto n
cz:
	c1 = m.T0[bq].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c1
	if c1 != 0 {
		aU = c1
		fy = aT
		goto cB
	}
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto t
	}
	lx = m.G27
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.G5
	lA = Fn7819(m, fu, ly)
	a = m.M
	if lA != 0 {
		goto dh
	}
	J = b
	K = j
	L = i
	N = a6
	O = aa
	P = c
	Q = w
	R = e
	S = lz
	T = B
	U = C
	V = g
	goto e
aR:
	*(*int32)(unsafe.Add(a, uint32(c0))) = ft + 1
	bY = c0
	goto aS
cA:
	if fq <= aT {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an+aT<<2+16)))
	fs = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fs {
		bY = cZ
		goto aS
	}
	c0 = cZ
	ft = fs
	goto aR
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
cD:
	lG = m.G5
	fF = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < fF {
		goto bc
	}
	lH = m.G5
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = fG
	if fG != 0 {
		goto bc
	}
	lI = m.G5
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	lJ = m.G5
	if a8 == lJ {
		aa = aU
		aT = fy
		goto cy
	}
	goto df
dg:
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = fI
	if fI != 0 {
		d = aU
		h = a8
		goto n
	}
	fJ = c2
	fK = aU
	fL = a8
	goto bb
bd:
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
	bu = gg
	k = gh
	goto x
dd:
	gd = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gd
	ge = b + 160
	if gd != 0 {
		bu = ge
		k = bt
		goto x
	}
	gf = l
	gg = ge
	gh = bt
	goto bd
da:
	x = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	if x == 0 {
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f2 {
		goto be
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f3
	if f3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
be:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	lW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(lW)+112))
	a9 = m.T0[c6].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	if a9 == c5 {
		f5 = c5
		goto di
	}
	f4 = m.T0[c6].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f4
	if f4 != 0 {
		goto dj
	}
	f5 = 1
di:
	f6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f6 {
		goto bf
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f7
	if f7 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	lX = Fn7928(m)
	a = m.M
	if lX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f5
	f8 = m.G1
	if a9 != 0 {
		goto dk
	}
	f9 = 21106
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f8 + f9
	lY = m.G26
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l2 = m.Env.PyErr_Format(m, lZ, f8+41674, b+80)
	a = m.M
	goto b
dm:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bs
	fZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fZ {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fZ + 1
dn:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c4
	f0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < f0 {
		bt = bs
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = f0 + 1
	bt = bs
	goto a9
a8:
	if br < 3 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	lP = m.G1
	lQ = m.G26
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_Format(m, lR, lP+104471, b+48)
	a = m.M
	goto b
c9:
	fW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fW == 2 {
		goto dm
	}
	br = fW
	goto a8
do:
	if br < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	fX = m.G1
	if br == 1 {
		goto dp
	}
	fY = 21106
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fX + fY
	lT = m.G26
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, fX+41674, b+64)
	a = m.M
	goto b
dp:
	fY = 104795
	goto dq
dj:
	l3 = m.T0[c6].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	l4 = Fn7929(m, l3)
	a = m.M
	if l4 < 0 {
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(x)))
	if ga <= 1073741823 {
		goto dr
	}
	bu = b + 152
	k = a9
	goto x
dk:
	f9 = 104795
	goto dl
dr:
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gb
	gc = b + 152
	if gb == 0 {
		gf = x
		gg = gc
		gh = a9
		goto bd
	}
	bu = gc
	k = a9
	goto x
de:
	gp = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= gp {
		gu = gp
		goto a4
	}
	a0 = 189
	a1 = d
	goto f
c7:
	gt = gs + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = gt
	cu = b
	cv = j
	dq = i
	cw = I
	cx = al
	dr = gt
	cy = i
	cz = e
	cA = am
	cB = B
	cC = C
	cD = g
	goto ak
c3:
	hk = m.G5
	if h == hk {
		I = d
		al = c
		am = hk
		B = k
		C = r
		goto cl
	}
	goto cZ
c4:
	bv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	c7 = mi
ds:
	aV = *(*int32)(unsafe.Add(a, uint32(c7)))
	if aV == 0 {
		goto dt
	}
	mj = m.G5
	if aV != mj {
		goto du
	}
dt:
	gB = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if gB != 0 {
		c7 = gB
		goto ds
	}
	c8 = 0
	aW = c8
	t = c8
	y = c8
dv:
	ml = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[167])))
	mm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if gF == 0 {
		goto dw
	}
	mn = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, l1, gE)
	a = m.M
	q = mn
dx:
	if q == 0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	gG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gG {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gG + 1
dz:
	mp = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[186])))
	mq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if gI == 0 {
		goto dA
	}
	mr = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, c, gH)
	a = m.M
	ba = mr
dB:
	if ba == 0 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ba
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	bb = m.Env.PyObject_VectorcallMethod(m, mu, b+140, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bb
	gJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gJ {
		goto bg
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gK
	if gK != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gL {
		goto bh
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gM
	if gM != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gN {
		goto bi
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gO
	if gO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bi:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gP
	if bb == gP {
		goto o
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gQ {
		goto bj
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gR
	if gR != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bj:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gS
	if t == gS {
		goto ae
	}
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		goto ae
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gU
	if gU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	if aW == 0 {
		goto af
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gV {
		goto af
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gW
	if gW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
af:
	if y == 0 {
		f = bb
		goto g
	}
	gX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gX {
		f = bb
		goto g
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gY
	if gY == 0 {
		ic = bb
		goto aZ
	}
	f = bb
	goto g
c6:
	if g == 0 {
		goto ag
	}
	gy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gy {
		goto ag
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gz
	if gz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	md = m.G12
	if s == md {
		goto bk
	}
	me = m.G11
	if s == me {
		goto bk
	}
	mf = m.G5
	if s != mf {
		goto dD
	}
bk:
	mg = m.G12
	iO = base.B2i32(s == mg)
	goto aT
dD:
	gA = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	mh = m.G5
	if 0 <= gA {
		iO = gA
		goto aT
	}
	dn = 193
	do = mh
	goto U
du:
	gC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gC {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gC + 1
dE:
	c9 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gD {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gD + 1
dF:
	mk = m.Env.PyException_GetTraceback(m, aV)
	a = m.M
	aW = aV
	t = c9
	y = mk
	goto dv
dw:
	mo = m.Env.PyObject_GetAttr(m, l1, gE)
	a = m.M
	q = mo
	goto dx
y:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g3
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b1 == g3 {
		goto ah
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < g4 {
		goto ah
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = g5
	if g5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ah:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g6
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if b2 == g6 {
		goto ai
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < g7 {
		goto ai
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = g8
	if g8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ai:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(bv)+88))
	mv = m.G26
	b3 = 198
	if ha == g9 {
		aq = b3
		ar = d
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(mv)))
	if aX == ao {
		goto aj
	}
	mw = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(mw)+84))
	if hb&67108864 == 0 {
		goto dG
	}
	mx = Fn7930(m, aX, ao)
	a = m.M
	dd = mx
bl:
	if dd == 0 {
		aq = b3
		ar = d
		goto m
	}
aj:
	hg = m.G1
	Fn7795(m, hg+85563, 198, hg+1337)
	a = m.M
	Fn7917(m, bv, b+160, b+172, b+152)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hh {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hh + 1
dH:
	mF = m.G12
	if r == mF {
		goto bm
	}
	mG = m.G11
	if r == mG {
		goto bm
	}
	mH = m.G5
	if r != mH {
		goto dI
	}
bm:
	mI = m.G12
	hr = base.B2i32(r == mI)
	goto a3
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g1 {
		goto y
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g2
	if g2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto y
o:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	goto y
dy:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b0 == 0 {
		goto o
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gZ {
		goto o
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = g0
	if g0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto o
dA:
	ms = m.Env.PyObject_GetAttr(m, c, gH)
	a = m.M
	ba = ms
	goto dB
dG:
	my = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+84))
	if -1 < mz {
		goto z
	}
	if -1 < hb {
		goto z
	}
	mA = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if mA&1073741824 == 0 {
		goto z
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+87)))
	if mB&64 == 0 {
		goto z
	}
	da = *(*int32)(unsafe.Add(a, uint32(aX)+172))
	if da == 0 {
		goto dJ
	}
	hc = *(*int32)(unsafe.Add(a, uint32(da)+8))
	if hc < 1 {
		aq = b3
		ar = d
		goto m
	}
	db = da + 16
	hd = hc
dK:
	mC = *(*int32)(unsafe.Add(a, uint32(db)))
	if mC == ao {
		goto aj
	}
	he = hd + -1
	if he == 0 {
		aq = b3
		ar = d
		goto m
	}
	db = db + 4
	hd = he
	goto dK
z:
	mE = m.Env.PyErr_GivenExceptionMatches(m, aX, ao)
	a = m.M
	dd = mE
	goto bl
dJ:
	dc = aX
dL:
	if dc == 0 {
		goto dM
	}
	hf = *(*int32)(unsafe.Add(a, uint32(dc)+128))
	if hf != ao {
		dc = hf
		goto dL
	}
	goto aj
dM:
	mD = m.G19
	dd = base.B2i32(ao == mD)
	goto bl
dI:
	hi = 0
	hj = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if hi <= hj {
		hr = hj
		goto a3
	}
	b5 = 200
	b6 = hi
	goto w
c0:
	mM = m.Env.PyObject_GetAttr(m, c, hl)
	a = m.M
	aY = mM
	goto c1
c2:
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hp
	hq = b + 152
	if hp != 0 {
		bA = hq
		bB = h
		bC = g
		goto l
	}
	ck = aY
	cl = hq
	cm = h
	cn = g
	goto u
cY:
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mT = m.G25
	if df != mT {
		goto dN
	}
	hu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hu {
		ab = d
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hu + 1
	ab = d
bn:
	hv = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = m6
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	m7 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	bw = Fn7913(m, b+140, 3, m7+24, hw<<25>>31+int32(uint32(hw)>>2)&7)
	a = m.M
	if bw != 0 {
		goto dO
	}
	b7 = E
	b8 = bc
	b9 = d
	ca = ab
	goto v
dN:
	mU = m.G24
	if df != mU {
		goto dP
	}
	mV = m.G24
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+44))
	mX = m.T0[mW].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b4 = mX
bo:
	if b4 == 0 {
		b7 = E
		b8 = bc
		b9 = d
		ca = de
		goto v
	}
	ab = b4
	goto bn
dP:
	mY = m.G23
	if df == mY {
		mZ = m.G23
		m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+44))
		m1 = m.T0[m0].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		b4 = m1
		goto bo
	}
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[190])))
	m4 = m.Env.PyObject_Format(m, d, m3)
	a = m.M
	b4 = m4
	goto bo
dO:
	hx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hx {
		goto bp
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hy
	if hy != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bp:
	m8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m9 = m.G22
	if m8 == m9 {
		goto dQ
	}
	bx = E
	hD = -2147483647
	di = 0
	hE = b + 112
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bw
	bd = Fn7783(m, bx, hE, hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bd
	Fn7769(m, di)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hF {
		goto bq
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hG
	if hG != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bq:
	hH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hH {
		goto br
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hI
	if hI != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
br:
	dj = 0
	if bd == dj {
		b5 = bc
		b6 = dj
		goto w
	}
	hJ = 0
	Fn7830(m, bd, hJ, hJ, z)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hK {
		goto bs
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hL
	if hL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	b5 = bc
	b6 = dj
	goto w
dQ:
	dg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hz {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = hz + 1
dS:
	hA = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hA {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hA + 1
dT:
	hB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hB {
		goto bt
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hC
	if hC != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bt:
	bx = dg
	hD = 2
	di = dh
	hE = b + 108
	goto dR
cX:
	h8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if h8 <= 1073741823 {
		goto cU
	}
	f = h
	goto g
cK:
	no = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[181])))
	np = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(np)+72))
	if ij == 0 {
		goto dU
	}
	nq = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, c, ii)
	a = m.M
	cg = nq
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cg
	ik = 206
	if cg == 0 {
		at = ik
		au = f
		goto c
	}
	ns = m.Env.PyDict_SetItem(m, i, cg, f)
	a = m.M
	if ns < 0 {
		at = ik
		au = f
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	il = *(*int32)(unsafe.Add(a, uint32(dm)))
	if il <= 1073741823 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b+152))) = 0
	aO = k
	aP = d
	aQ = f
	aR = r
	aS = c
	goto h
cL:
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto bu
	}
	nl = m.G17
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_GivenExceptionMatches(m, ih, nm)
	a = m.M
	if nn != 0 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
dY:
	at = 204
	au = f
	goto c
bu:
	dl = Fn7798(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	if dl != 0 {
		as = dl
		goto cN
	}
	goto dY
dX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dU:
	nr = m.Env.PyObject_GetAttr(m, c, ii)
	a = m.M
	cg = nr
	goto dV
dW:
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = im
	in = b + 152
	if im == 0 {
		ck = dm
		cl = in
		cm = f
		cn = g
		goto u
	}
	bA = in
	bB = f
	bC = g
	goto l
cP:
	ci = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ir {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ir + 1
dZ:
	is = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < is {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = is + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	it = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < it {
		goto bv
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iu
	if iu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bv:
	iv = 3
	bz = cj
	bg = ci
	iw = b + 140
	goto cQ
cR:
	nA = m.Env.PyObject_GetAttr(m, c, iE)
	a = m.M
	aZ = nA
	goto cS
cT:
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iJ
	iK = b + 152
	if iJ == 0 {
		ck = bh
		cl = iK
		cm = f
		cn = g
		goto u
	}
	bA = iK
	bB = f
	bC = g
	goto l
cH:
	nG = m.Env.PyObject_GetAttr(m, c, iP)
	a = m.M
	a2 = nG
	goto cI
cJ:
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iT
	iU = b + 160
	iV = m.G5
	if iT != 0 {
		bA = iU
		bB = iV
		bC = s
		goto l
	}
	ck = a2
	cl = iU
	cm = iV
	cn = s
	goto u
bx:
	nL = *(*int32)(unsafe.Add(a, uint32(bl)))
	cu = ac
	cv = bG
	dq = bl
	cw = bH
	cx = bI
	dr = nL
	cy = 0
	cz = bJ
	cA = bK
	cB = bL
	cC = bM
	cD = bN
	goto ak
}
func Fn8496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eh, km, b, cT, bN, ei, cU, ej, cV, ek, cW, el, cX, em, cY, en int32
	var cZ, kn, ko, c0, eo, c1, ep, c2, eq, c3, er, c4, es, bO, kp, kq int32
	var kr, c5, ks, kt, et, c6, eu, c7, ku, ev, ew, c8, aV, aW, kv, kw int32
	var kx, ky, ex, ey, ez, as, l, p, a5, eA, bP, a6, kz, c9, aG, kA int32
	var eB, da, eC, db, eD, kB, aH, K, L, eE, eF, kC, dc, kD, a7, eG int32
	var eH, kE, kF, kG, dd, at, kH, kI, aX, aY, eI, eJ, de, df, eK, eL int32
	var bQ, au, aI, bR, eM, c, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, kJ, kK, eZ, e0, bS, e1, e2, e3, bT, e4, e5, dg, e6, kL int32
	var bU, aJ, av, kM, e7, kN, kO, kP, kQ, kR, dh, e8, di, e9, kS, fa int32
	var dj, fb, kT, kU, dk, fc, V, fd, fe, kV, dl, kW, a8, ff, fg, kX int32
	var kY, kZ, fh, W, k0, k1, a9, ba, fi, fj, dm, dn, fk, fl, aw, aK int32
	var bV, bW, fm, bb, fn, fo, fp, fq, aL, fr, do, fs, ft, dp, fu, fv int32
	var dq, fw, fx, fy, fz, fA, bX, fB, fC, fD, fE, fF, fG, k2, dr, fH int32
	var fI, ax, fJ, X, ds, k3, fK, fL, dt, fM, bc, fN, du, bY, fO, k4 int32
	var fP, dv, fQ, j, i, fR, dw, d, bZ, k5, fS, k6, k7, k8, k9, fT int32
	var la, lb, fU, lc, fV, fW, fX, fY, aM, fZ, f0, ld, le, dx, dy, f1 int32
	var f2, lf, b0, b1, bd, dz, dA, f3, f4, f5, f6, ay, dB, f7, f8, I int32
	var e, k, n, f, g, o, be, h, lg, aN, f9, ga, gb, dC, gc, gd int32
	var Q, ge, dD, lh, li, b2, gf, lj, gg, lk, gh, gi, ll, bf, gj, gk int32
	var lm, gl, ln, gm, lo, lp, aO, dE, lq, lr, aZ, gn, gp, gq, gr, gs int32
	var gt, bg, gu, gv, ls, gw, lt, lu, lv, gx, lw, gy, lx, ly, aP, gz int32
	var dF, lz, lA, a0, gA, gB, gC, gD, gE, gF, gG, b3, b4, lB, lC, Y int32
	var lD, gH, lE, gI, lF, lG, a1, lH, lI, a2, bh, gJ, gK, dG, dH, gL int32
	var gM, bi, aQ, b5, b6, gN, dI, gO, gP, gQ, gR, gS, b7, lJ, gT, lK int32
	var lL, lM, gU, lN, gV, lO, lP, az, dJ, dK, lQ, lR, a3, gW, gX, gY int32
	var gZ, g0, g1, dL, dM, lS, lT, aA, lU, lV, bj, bk, g2, g3, dN, dO int32
	var g4, g5, aR, b8, bl, b9, dP, g6, g7, g8, ca, lW, g9, lX, lY, ha int32
	var lZ, l4, dQ, dR, hb, hc, hd, bm, l5, he, l6, l7, bn, bo, S, hf int32
	var hg, hh, hi, hj, l8, hk, l9, hl, ma, mb, N, aB, hm, mc, aS, hn int32
	var md, me, F, ho, hp, hq, hr, hs, ht, hu, mf, mg, hv, hw, cb, hx int32
	var mh, hy, dS, hz, hA, bp, mi, mj, mk, ml, dT, hB, hC, mm, mn, mo int32
	var cc, hD, dU, hE, hF, dV, hG, bq, br, hH, O, hI, hJ, hK, dW, mp int32
	var dX, aC, bs, hL, hM, hN, cd, mq, mr, ms, hO, hP, hQ, hR, hS, mt int32
	var mu, mv, hT, hU, hV, hW, hX, hY, bt, G, aD, hZ, h0, h1, h2, h3 int32
	var mw, mx, my, mz, h4, h5, h6, h7, ce, h8, mA, R, aT, dY, mB, dZ int32
	var h9, mC, mD, aU, ia, ib, ic, id, ie, mE, mF, H, ig, ih, cf, ii int32
	var mG, mH, ij, ik, cg, il, mI, im, d0, in, io, bu, mJ, mK, mL, mM int32
	var d1, ip, iq, mN, mO, mP, ch, ir, d2, is, it, iu, d3, bv, bw, iv int32
	var P, iw, ix, d4, mQ, d5, aE, bx, iy, iz, iA, ci, mR, mS, mT, iB int32
	var iC, iD, iE, iF, mU, mV, mW, iG, iH, iI, iJ, iK, iL, by, Z, E int32
	var iM, iN, iO, iP, iQ, mX, mY, mZ, m0, iR, iS, iT, cj, iU, m1, iV int32
	var m2, d6, d7, bz, bA, bB, bC, bD, bE, bF, bG, iW, iX, iY, d8, iZ int32
	var i0, d9, ea, ck, eb, ec, m3, ed, ee, ef, m4, aa, ab, ac, ad, ae int32
	var cl, cm, cn, co, cp, cq, cr, cs, i1, bH, bI, i2, i3, i4, i5, ct int32
	var i6, i7, i8, i9, ja, jb, a4, cu, cv, m5, m6, cw, jc, jd, je, jf int32
	var jg, jh, eg, aF, ji, cx, jj, jk, jl, jm, bJ, jn, jo, cy, cz, cA int32
	var cB, cC, cD, cE, T, q, s, t, u, v, w, x, y, z, A, B int32
	var C, r, D, cF, jp, jq, cG, jr, js, cH, jt, ju, jv, jw, jx, jy int32
	var jz, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, jA, jB, jC int32
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS int32
	var jT, jU, jV, jW, jX, ar, J, U, jY, jZ, cI, j0, j1, cJ, j2, j3 int32
	var cK, j4, j5, cL, j6, j7, cM, j8, j9, bK, cN, m7, m8, m9, cO, ka int32
	var kb, cP, kc, kd, cQ, ke, kf, cR, kg, kh, cS, ki, kj, kk, bL, bM int32
	var kl, na, nb, nc int64
	_, _, _, _, _, _, _, _, _, _ = kr, k8, ml, mo, mv, mM, mP, mW, m6, m9
	eh = 0
	km = m.G0
	b = km - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eh
	kl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kl
	cT = m.G1
	na = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nc
	if l3 == eh {
		goto ay
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bN < 0 {
		goto k
	}
	if bN == 0 {
		goto ay
	}
	ei = l1 + l2<<2
	switch l2 {
	case 0:
		goto by
	case 1:
		goto az
	case 2:
		goto aA
	case 3:
		goto aB
	case 4:
		goto aC
	case 5:
		goto bz
	default:
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 5
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO + 52817
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO + 21106
	kp = m.G13
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_Format(m, kq, bO+104387, b+112)
	a = m.M
l:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cP == 0 {
		goto x
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kc {
		goto x
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kd
	if kd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
x:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cQ == 0 {
		goto y
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ke {
		goto y
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = kf
	if kf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
y:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cR == 0 {
		goto z
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kg {
		goto z
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = kh
	if kh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
z:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cS == 0 {
		goto A
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ki {
		goto A
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = kj
	if kj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
A:
	kk = m.G1
	Fn8287(m, kk+52787, 1000, kk+1665)
	a = m.M
	bL = b
	bM = 0
m:
	m.G0 = bL + 256
	return bM
k:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cO == 0 {
		goto l
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ka {
		goto l
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kb
	if kb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 5
	cN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cN + 52817
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cN + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cN + 21106
	m7 = m.G13
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_Format(m, m8, cN+104387, b+144)
	a = m.M
	goto k
bB:
	bK = aW + 2
	goto e
bC:
	bK = aW + 3
	goto e
n:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+216))
	as = *(*int32)(unsafe.Add(a, uint32(b)+212))
	l = *(*int32)(unsafe.Add(a, uint32(b)+208))
	p = *(*int32)(unsafe.Add(a, uint32(b)+220))
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a5
	eA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eA {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eA + 1
bD:
	bP = b + 180
	a6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	c9 = kz
bE:
	aG = *(*int32)(unsafe.Add(a, uint32(c9)))
	if aG == 0 {
		goto bF
	}
	kA = m.G5
	if aG != kA {
		goto bG
	}
bF:
	eB = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if eB != 0 {
		c9 = eB
		goto bE
	}
	da = 0
	aH = da
	K = da
	L = da
bH:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eE
	eF = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[194])))
	dc = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[195])))
	kD = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, kC, dc, kD)
	a = m.M
	if a7 == eE {
		goto bI
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eG {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eG + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a7
	at = a7
bK:
	kH = *(*int32)(unsafe.Add(a, uint32(at)+4))
	kI = m.G22
	if kH == kI {
		goto bL
	}
	bQ = -2147483647
	au = 0
	aI = at
	bR = bP
B:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = au
	eM = 0
	c = Fn8274(m, aI, bR, bQ, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	if au == eM {
		goto C
	}
	eN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eN {
		goto C
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eO
	if eO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eP {
		goto aD
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eQ
	if eQ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aD:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eR
	if c == eR {
		goto bM
	}
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eS
	if L == eS {
		goto D
	}
	eT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eT {
		goto D
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eU
	if eU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if aH == 0 {
		goto E
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eV {
		goto E
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eW
	if eW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
E:
	if K == 0 {
		goto F
	}
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eX {
		goto F
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eY
	if eY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	kJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(kJ)+87)))
	if kK&4 == 0 {
		goto bN
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eZ {
		j = p
		goto bO
	}
	e0 = eZ + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = e0
	fP = p
	dv = e0
bP:
	if 1073741823 < dv {
		goto aE
	}
	fQ = dv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fQ
	if fQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	j = fP
bO:
	i = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = i
	fR = 1009
	if i == 0 {
		cy = c
		cz = j
		cA = fR
		goto o
	}
	dw = 0
	d = m.Env.PyList_New(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d
	if d == dw {
		cB = dw
		cC = c
		cD = j
		cE = fR
		goto p
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bZ
	k5 = m.G5
	if c != k5 {
		goto bQ
	}
	fS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fS + 14935
	k6 = m.G4
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = m.Env.PyErr_Format(m, k7, fS+104551, b)
	a = m.M
	k9 = m.G5
	f4 = bZ
	f5 = k9
	f6 = 1010
bR:
	ay = 0
	q = f4
	s = f5
	t = j
	u = d
	v = ay
	w = ay
	x = ay
	y = f6
	z = ay
	A = ay
	B = ay
	C = i
	r = ay
	D = ay
a:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cF == 0 {
		goto G
	}
	jp = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jp {
		goto G
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jq
	if jq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
G:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cG == 0 {
		goto H
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jr {
		goto H
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = js
	if js != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
H:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cH == 0 {
		goto I
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jt {
		goto I
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ju
	if ju != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
I:
	if r == 0 {
		goto J
	}
	jv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jv {
		goto J
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jw
	if jw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	if q == 0 {
		goto K
	}
	jx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jx {
		goto K
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jy
	if jy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	jz = m.G1
	Fn8287(m, jz+52787, y, jz+1665)
	a = m.M
	af = s
	ag = t
	ah = u
	ai = v
	aj = w
	ak = x
	al = z
	am = A
	an = B
	ao = 0
	ap = C
	aq = D
f:
	if af == 0 {
		goto L
	}
	jA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jA {
		goto L
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jB
	if jB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	if ap == 0 {
		goto M
	}
	jC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jC {
		goto M
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jD
	if jD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
M:
	if ah == 0 {
		goto N
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jE {
		goto N
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jF
	if jF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	if an == 0 {
		goto O
	}
	jG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jG {
		goto O
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jH
	if jH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
O:
	if ak == 0 {
		goto P
	}
	jI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jI {
		goto P
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jJ
	if jJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
P:
	if aj == 0 {
		goto Q
	}
	jK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jK {
		goto Q
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jL
	if jL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Q:
	if al == 0 {
		goto R
	}
	jM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jM {
		goto R
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jN
	if jN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
R:
	if am == 0 {
		goto S
	}
	jO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jO {
		goto S
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jP
	if jP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
S:
	if aq == 0 {
		goto T
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jQ {
		goto T
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jR
	if jR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	if ai == 0 {
		ar = ag
		J = b
		U = ao
		goto c
	}
	jS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jS {
		ar = ag
		J = b
		U = ao
		goto c
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jT
	if jT != 0 {
		ar = ag
		J = b
		U = ao
		goto c
	}
	jU = ag
	jV = b
	jW = ai
	jX = ao
bS:
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
	ar = jU
	J = jV
	U = jX
c:
	jY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jY {
		goto aF
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jZ
	if jZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	cI = *(*int32)(unsafe.Add(a, uint32(J)+208))
	if cI == 0 {
		goto U
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < j0 {
		goto U
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = j1
	if j1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
U:
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+212))
	if cJ == 0 {
		goto V
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < j2 {
		goto V
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = j3
	if j3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
V:
	cK = *(*int32)(unsafe.Add(a, uint32(J)+216))
	if cK == 0 {
		goto W
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < j4 {
		goto W
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = j5
	if j5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
W:
	cL = *(*int32)(unsafe.Add(a, uint32(J)+220))
	if cL == 0 {
		goto X
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < j6 {
		goto X
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = j7
	if j7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
X:
	cM = *(*int32)(unsafe.Add(a, uint32(J)+224))
	if cM == 0 {
		bL = J
		bM = U
		goto m
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < j8 {
		bL = J
		bM = U
		goto m
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = j9
	if j9 != 0 {
		bL = J
		bM = U
		goto m
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	bL = J
	bM = U
	goto m
aG:
	et = (1 - l2) & 3
	if et == 0 {
		c8 = l2
		goto bT
	}
	c6 = b + 208 + l2<<2
	eu = et
	c7 = l2
bU:
	ku = *(*int32)(unsafe.Add(a, uint32(c6)))
	if ku == 0 {
		bK = c7
		goto e
	}
	ev = c7 + 1
	ew = eu + -1
	if ew != 0 {
		c6 = c6 + 4
		eu = ew
		c7 = ev
		goto bU
	}
	c8 = ev
bT:
	if uint32(l2+-2) < 3 {
		goto n
	}
	aV = b + 208 + c8<<2
	aW = c8
bV:
	kv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if kv == 0 {
		bK = aW
		goto e
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if kw != 0 {
		goto bW
	}
	bK = aW + 1
	goto e
by:
	c5 = 0
	ks = m.G1
	kt = Fn8405(m, l3, ei, b+176, c5, b+208, l2, bN, ks+52817, c5)
	a = m.M
	if kt < c5 {
		goto k
	}
	goto aG
ay:
	if l2 != 5 {
		goto bA
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eo = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < eo {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = eo + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < ep {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = ep + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < eq {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = eq + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	er = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < er {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = er + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	es = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < es {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = es + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c4
	goto n
az:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	en = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < en {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = en + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cY
	cZ = 0
	kn = m.G1
	ko = Fn8405(m, l3, ei, b+176, cZ, b+208, l2, bN, kn+52817, cZ)
	a = m.M
	if ko < cZ {
		goto k
	}
	if 4 < uint32(l2) {
		goto n
	}
	goto aG
aA:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	em = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < em {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = em + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cX
	goto az
aB:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	el = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < el {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = el + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cW
	goto aA
aC:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ek {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = ek + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cV
	goto aB
bz:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ej {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = ej + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cU
	goto aC
bW:
	kx = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	if kx == 0 {
		goto bB
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	if ky == 0 {
		goto bC
	}
	ex = aW + 4
	if ex != 5 {
		aV = aV + 16
		aW = ex
		goto bV
	}
	goto n
bG:
	eC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eC {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eC + 1
b7:
	db = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < eD {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = eD + 1
b8:
	kB = m.Env.PyException_GetTraceback(m, aG)
	a = m.M
	aH = aG
	K = kB
	L = db
	goto bH
p:
	T = 0
	q = cB
	s = cC
	t = cD
	u = T
	v = T
	w = T
	x = T
	y = cE
	z = T
	A = T
	B = T
	C = T
	r = T
	D = T
	goto a
o:
	cB = 0
	cC = cy
	cD = cz
	cE = cA
	goto p
g:
	ji = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = aH
	if cx == 0 {
		goto Y
	}
	jj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jj {
		goto Y
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jk
	if jk != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
Y:
	if L == 0 {
		goto Z
	}
	jl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jl {
		goto Z
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jm
	if jm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Z:
	bJ = 0
	if K == bJ {
		cy = bJ
		cz = p
		cA = aF
		goto o
	}
	jn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jn {
		cy = bJ
		cz = p
		cA = aF
		goto o
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jo
	if jo != 0 {
		cy = bJ
		cz = p
		cA = aF
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	cB = 0
	cC = bJ
	cD = p
	cE = aF
	goto p
aH:
	Fn8433(m, ax, b+240, b+236, b+232)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < i3 {
		goto aI
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = i4
	if i4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aI:
	i5 = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i2
	if ct == 0 {
		goto aa
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < i6 {
		goto aa
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = i7
	if i7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aa:
	if bI == 0 {
		goto ab
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < i8 {
		goto ab
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = i9
	if i9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ab:
	if bH == 0 {
		goto ac
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ja {
		goto ac
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jb
	if jb != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ac:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+240))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cv == 0 {
		goto aJ
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	if m5 == a4 {
		goto aJ
	}
	m6 = m.Env.PyException_SetTraceback(m, cv, a4)
	a = m.M
aJ:
	cw = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	*(*int32)(unsafe.Add(a, uint32(ax)+88)) = cv
	if cw == 0 {
		goto ad
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jc {
		goto ad
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jd
	if jd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ad:
	if cu == 0 {
		goto ae
	}
	je = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < je {
		goto ae
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jf
	if jf != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ae:
	if a4 == 0 {
		goto af
	}
	jg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jg {
		goto af
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jh
	if jh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
af:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eg
	aF = 1006
	goto g
q:
	i1 = 0
	bH = i1
	bI = i1
	i2 = ds
	goto aH
bN:
	bY = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bY
	if bY != 0 {
		goto b9
	}
	cB = 0
	cC = c
	cD = p
	cE = 1008
	goto p
d:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e3
	bT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bT == e3 {
		goto ag
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < e4 {
		goto ag
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = e5
	if e5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ag:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dg
	e6 = *(*int32)(unsafe.Add(a, uint32(a6)+88))
	kL = m.G13
	bU = 1004
	if e6 == dg {
		aF = bU
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	av = *(*int32)(unsafe.Add(a, uint32(kL)))
	if aJ == av {
		goto ah
	}
	kM = *(*int32)(unsafe.Add(a, uint32(av)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(kM)+84))
	if e7&67108864 == 0 {
		goto ca
	}
	kN = Fn8443(m, aJ, av)
	a = m.M
	dk = kN
aK:
	if dk == 0 {
		aF = bU
		goto g
	}
ah:
	fc = m.G1
	Fn8287(m, fc+52787, 1004, fc+1665)
	a = m.M
	Fn8433(m, a6, b+252, b+244, b+248)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+244))
	fd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fd {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fd + 1
cb:
	fe = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[194])))
	dl = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[196])))
	kW = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, kV, dl, kW)
	a = m.M
	if a8 == 0 {
		goto cc
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ff {
		W = a8
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ff + 1
	W = a8
aL:
	k0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	k1 = m.G22
	if k0 == k1 {
		goto cd
	}
	aw = 0
	aK = W
	bV = -2147483646
	bW = bP
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aw
	fm = 0
	bb = Fn8274(m, aK, bW, bV, fm)
	a = m.M
	if aw == fm {
		goto aj
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fn {
		goto aj
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fo
	if fo != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aj:
	fp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fp {
		goto aM
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fq
	if fq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aM:
	if bb == 0 {
		goto ak
	}
	aL = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aL == 0 {
		goto ce
	}
	fr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fr {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fr + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = as
	do = *(*int32)(unsafe.Add(a, uint32(b)+252))
	fs = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fs {
		goto aN
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = ft
	if ft != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	fu = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(b)+244))
	fw = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < fw {
		goto aP
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = fx
	if fx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fy {
		goto aQ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fz
	if fz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aQ:
	fA = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = aH
	if bX == 0 {
		goto al
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fB {
		goto al
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fC
	if fC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
al:
	if L == 0 {
		goto am
	}
	fD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fD {
		goto am
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fE
	if fE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	if K == 0 {
		ar = p
		J = b
		U = aL
		goto c
	}
	fF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fF {
		ar = p
		J = b
		U = aL
		goto c
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fG
	if fG == 0 {
		jU = p
		jV = b
		jW = K
		jX = aL
		goto bS
	}
	ar = p
	J = b
	U = aL
	goto c
bI:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto cg
	}
	kE = m.G17
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, eH, kF)
	a = m.M
	if kG == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	dd = Fn8290(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dd
	if dd == 0 {
		goto d
	}
	at = dd
	goto bK
bL:
	aX = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(at)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eI {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eI + 1
ch:
	eJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eJ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eJ + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aY
	de = 2
	df = b + 176
	eK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eK {
		bQ = de
		au = aX
		aI = aY
		bR = df
		goto B
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eL
	if eL != 0 {
		bQ = de
		au = aX
		aI = aY
		bR = df
		goto B
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	bQ = de
	au = aX
	aI = aY
	bR = df
	goto B
bM:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bS == 0 {
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < e1 {
		goto d
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = e2
	if e2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto d
ca:
	kO = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+84))
	if -1 < kP {
		goto r
	}
	if -1 < e7 {
		goto r
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aJ)+84))
	if kQ&1073741824 == 0 {
		goto r
	}
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(av)+87)))
	if kR&64 == 0 {
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aJ)+172))
	if dh == 0 {
		goto cj
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	if e8 < 1 {
		aF = bU
		goto g
	}
	di = dh + 16
	e9 = e8
ck:
	kS = *(*int32)(unsafe.Add(a, uint32(di)))
	if kS == av {
		goto ah
	}
	fa = e9 + -1
	if fa == 0 {
		aF = bU
		goto g
	}
	di = di + 4
	e9 = fa
	goto ck
r:
	kU = m.Env.PyErr_GivenExceptionMatches(m, aJ, av)
	a = m.M
	dk = kU
	goto aK
cj:
	dj = aJ
cl:
	if dj == 0 {
		goto cm
	}
	fb = *(*int32)(unsafe.Add(a, uint32(dj)+128))
	if fb != av {
		dj = fb
		goto cl
	}
	goto ah
cm:
	kT = m.G19
	dk = base.B2i32(av == kT)
	goto aK
s:
	fJ = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	X = *(*int32)(unsafe.Add(a, uint32(fJ)))
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ds
	if X == ds {
		goto cn
	}
	k3 = m.G5
	if X != k3 {
		goto co
	}
cn:
	if X == 0 {
		goto q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fK {
		goto q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fL
	if fL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto q
ce:
	dr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fH {
		ax = dr
		goto s
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fI
	if fI != 0 {
		ax = dr
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	ax = dr
	goto s
ak:
	k2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ax = k2
	goto s
cc:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto cp
	}
	kX = m.G17
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_GivenExceptionMatches(m, fg, kY)
	a = m.M
	if kZ == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	fh = Fn8290(m, dl)
	a = m.M
	if fh == 0 {
		goto ak
	}
	W = fh
	goto aL
cd:
	a9 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fi {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fi + 1
cq:
	fj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fj {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fj + 1
cr:
	dm = 3
	dn = b + 176
	fk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fk {
		aw = ba
		aK = a9
		bV = dm
		bW = dn
		goto ai
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fl
	if fl != 0 {
		aw = ba
		aK = a9
		bV = dm
		bW = dn
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aw = ba
	aK = a9
	bV = dm
	bW = dn
	goto ai
co:
	dt = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < fM {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = fM + 1
cs:
	bc = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if bc != 0 {
		goto ct
	}
	du = 0
aR:
	bH = du
	bI = dt
	i2 = X
	goto aH
ct:
	fN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fN {
		du = bc
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fN + 1
	du = bc
	goto aR
b9:
	fO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fO {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fO + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	k4 = *(*int32)(unsafe.Add(a, uint32(p)))
	fP = bY
	dv = k4
	goto bP
aS:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dB
	e = I
	k = I
	n = I
	f = I
	g = I
	o = I
	be = dB
	h = I
cv:
	lg = Fn8436(m, be, f7, b+228, b+248, b+252, f8)
	a = m.M
	switch lg + 1 {
	case 0:
		q = 0
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = 1010
		z = f
		A = g
		B = o
		C = i
		r = I
		D = h
		goto a
	case 1:
		goto cw
	default:
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if o == 0 {
		goto an
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f9 {
		goto an
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ga
	if ga != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
an:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gb
	dC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if n == gb {
		goto ao
	}
	gc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gc {
		goto ao
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gd
	if gd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	Q = m.Env.PySequence_List(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Q
	ge = 1011
	if Q == 0 {
		goto aT
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	li = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[197])))
	if lh <= dD {
		goto cx
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gf {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gf + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = dD + 1
	lj = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(lj+dD<<2))) = b2
cz:
	S = m.Env.PyList_AsTuple(m, Q)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hf {
		goto aU
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hg
	if hg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = S
	if S == 0 {
		goto aT
	}
	if k == 0 {
		goto ap
	}
	hh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hh {
		goto ap
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hi
	if hi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hj
	l8 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[198])))
	l9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if hl == hj {
		goto cA
	}
	ma = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, l, hk)
	a = m.M
	N = ma
cB:
	aB = 1012
	if N == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = N
	hm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hm {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = hm + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N
	mc = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[199])))
	if aS == 0 {
		aa = N
		ab = aB
		ac = f
		ad = g
		ae = I
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hn {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hn + 1
cE:
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[200])))
	F = m.Env.PyObject_VectorcallMethod(m, me, b+176, int32(-2147483645), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = F
	ho = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ho {
		goto aV
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hp
	if hp != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	hq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hq {
		goto aW
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hr
	if hr != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aW:
	hs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hs {
		goto aX
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ht
	if ht != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	if F != 0 {
		goto cF
	}
cC:
	aa = 0
	ab = aB
	ac = f
	ad = g
	ae = I
b:
	cl = aa
	cm = e
	cn = S
	co = ab
	cp = ac
	cq = ad
	cr = ae
	cs = h
aq:
	q = cl
	s = c
	t = j
	u = d
	v = cm
	w = cn
	x = dC
	y = co
	z = cp
	A = cq
	B = aN
	C = i
	r = cr
	D = cs
	goto a
aY:
	dB = aM
	f7 = fY
	f8 = 0
	goto aS
bQ:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	la = m.G10
	lb = m.G1
	if fT == la {
		goto cG
	}
	fU = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[201])))
	lc = m.G38
	if fT != lc {
		goto cH
	}
cG:
	fV = m.Env.PyDict_Size(m, c)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	if fW <= 1073741823 {
		goto cI
	}
	bd = c
	dz = fV
	dA = 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bd
	if bd != 0 {
		dB = bd
		f7 = dz
		f8 = dA
		goto aS
	}
	f3 = 0
cJ:
	f4 = f3
	f5 = c
	f6 = 1010
	goto bR
cH:
	if fU == 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	fY = 0
	aM = m.Env.PyObject_VectorcallMethod(m, fU, b+176, int32(-2147483647), fY)
	a = m.M
	if aM != 0 {
		goto cL
	}
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fZ
	f3 = fZ
	goto cJ
cI:
	fX = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fW + fX
	bd = c
	dz = fV
	dA = fX
	goto aZ
t:
	bd = b0
	dz = 0
	dA = b1
	goto aZ
cK:
	lf = m.Env.PyObject_GetIter(m, c)
	a = m.M
	b0 = lf
	b1 = 0
	goto t
cL:
	f0 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ld = m.G32
	if f0 == ld {
		goto aY
	}
	le = m.G37
	if f0 == le {
		goto aY
	}
	dx = m.Env.PyObject_GetIter(m, aM)
	a = m.M
	dy = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f1 {
		b0 = dx
		b1 = dy
		goto t
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f2
	if f2 != 0 {
		b0 = dx
		b1 = dy
		goto t
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	b0 = dx
	b1 = dy
	goto t
aT:
	cl = 0
	cm = e
	cn = k
	co = ge
	cp = f
	cq = g
	cr = I
	cs = h
	goto aq
cw:
	gh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gh {
		goto a0
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gi
	if gi != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a0:
	ll = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ll == 0 {
		goto cM
	}
	bf = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bf
	if bf != 0 {
		goto cN
	}
	bn = 1025
	bo = I
u:
	q = 0
	s = c
	t = j
	u = d
	v = e
	w = k
	x = n
	y = bn
	z = f
	A = g
	B = o
	C = i
	r = bo
	D = h
	goto a
cx:
	gg = 0
	lk = m.Env.PyList_Append(m, Q, b2)
	a = m.M
	if gg <= lk {
		goto cz
	}
	cl = gg
	cm = e
	cn = k
	co = ge
	cp = f
	cq = g
	cr = 0
	cs = h
	goto aq
cM:
	lm = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[202])))
	ln = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if gm == 0 {
		goto cO
	}
	lo = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, l, gl)
	a = m.M
	aO = lo
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aO
	dE = 1026
	if aO == 0 {
		bn = dE
		bo = I
		goto u
	}
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[203])))
	aZ = Fn8273(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aZ
	if aZ == 0 {
		bn = dE
		bo = I
		goto u
	}
	gn = 0
	gp = Fn8472(m, aO, aZ)
	a = m.M
	if gn <= gp {
		goto cQ
	}
	q = gn
	s = c
	t = j
	u = d
	v = e
	w = k
	x = n
	y = dE
	z = f
	A = g
	B = o
	C = i
	r = 0
	D = h
	goto a
cN:
	gj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gj {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gj + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = as
	gk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gk {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gk + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	af = c
	ag = j
	ah = d
	ai = e
	aj = k
	ak = n
	al = f
	am = g
	an = o
	ao = bf
	ap = i
	aq = h
	goto f
cO:
	lp = m.Env.PyObject_GetAttr(m, l, gl)
	a = m.M
	aO = lp
	goto cP
cQ:
	gq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gq {
		goto a1
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gr
	if gr != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	gs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gs {
		goto a2
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gt
	if gt != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a2:
	if gp == 0 {
		goto cT
	}
	bg = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bg
	if bg != 0 {
		goto cU
	}
	gu = 0
	q = gu
	s = c
	t = j
	u = d
	v = e
	w = k
	x = n
	y = 1027
	z = f
	A = g
	B = o
	C = i
	r = gu
	D = h
	goto a
cT:
	lv = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[202])))
	lw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if gy == 0 {
		goto cV
	}
	lx = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, l, gx)
	a = m.M
	aP = lx
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aP
	gz = 0
	dF = 1028
	if aP != 0 {
		goto cX
	}
	q = gz
	s = c
	t = j
	u = d
	v = e
	w = k
	x = n
	y = dF
	z = f
	A = g
	B = o
	C = i
	r = 0
	D = h
	goto a
cU:
	gv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gv {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gv + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = i
	ls = m.G5
	gw = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < gw {
		goto cZ
	}
	lt = m.G5
	*(*int32)(unsafe.Add(a, uint32(lt))) = gw + 1
cZ:
	lu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg)+20)) = lu
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	af = c
	ag = j
	ah = d
	ai = e
	aj = k
	ak = n
	al = f
	am = g
	an = o
	ao = bg
	ap = i
	aq = h
	goto f
cV:
	ly = m.Env.PyObject_GetAttr(m, l, gx)
	a = m.M
	aP = ly
	goto cW
cX:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[204])))
	a0 = Fn8273(m, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a0
	if a0 == 0 {
		q = gz
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = dF
		z = f
		A = g
		B = o
		C = i
		r = 0
		D = h
		goto a
	}
	gA = 0
	gB = Fn8472(m, aP, a0)
	a = m.M
	if !(gA <= gB) {
		q = gA
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = dF
		z = f
		A = g
		B = o
		C = i
		r = 0
		D = h
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gC {
		goto a3
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gD
	if gD != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gE {
		goto a4
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gF
	if gF != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a4:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gG
	if gB == gG {
		goto c0
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b3
	b4 = 1029
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[205])))
	Y = Fn8273(m, lC)
	a = m.M
	if Y == b3 {
		bn = b4
		bo = b3
		goto u
	}
	lD = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[206])))
	lE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(lE)+72))
	if gI == 0 {
		goto c1
	}
	lF = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, l, gH)
	a = m.M
	a1 = lF
c2:
	if a1 == 0 {
		q = Y
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = b4
		z = f
		A = g
		B = o
		C = i
		r = b3
		D = h
		goto a
	}
	lH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lI = m.G22
	if lH == lI {
		goto c3
	}
	bi = 0
	aQ = Y
	b5 = bP
	b6 = -2147483646
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a1
	gN = 0
	dI = Fn8274(m, aQ, b5, b6, gN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
	Fn8256(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gO {
		goto a5
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gP
	if gP != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a5:
	gQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gQ {
		goto a6
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gR
	if gR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a6:
	gS = 0
	if dI != 0 {
		goto c4
	}
	q = gS
	s = c
	t = j
	u = d
	v = e
	w = k
	x = n
	y = b4
	z = f
	A = g
	B = o
	C = i
	r = 0
	D = h
	goto a
c0:
	lM = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[202])))
	lN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if gV == 0 {
		goto c5
	}
	lO = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, l, gU)
	a = m.M
	az = lO
c6:
	dJ = 0
	dK = 1030
	if az == dJ {
		bn = dK
		bo = dJ
		goto u
	}
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[207])))
	a3 = Fn8273(m, lR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a3
	if a3 == 0 {
		q = az
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = dK
		z = f
		A = g
		B = o
		C = i
		r = dJ
		D = h
		goto a
	}
	gW = 0
	gX = Fn8472(m, az, a3)
	a = m.M
	if gX < gW {
		q = az
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = dK
		z = f
		A = g
		B = o
		C = i
		r = gW
		D = h
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gY {
		goto a7
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gZ
	if gZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a7:
	g0 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g0 {
		goto a8
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = g1
	if g1 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a8:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dL
	if gX == dL {
		goto c7
	}
	dM = 1031
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[208])))
	aA = Fn8273(m, lT)
	a = m.M
	if aA != 0 {
		goto c8
	}
	q = dL
	s = c
	t = j
	u = d
	v = e
	w = k
	x = n
	y = dM
	z = f
	A = g
	B = o
	C = i
	r = 0
	D = h
	goto a
c1:
	lG = m.Env.PyObject_GetAttr(m, l, gH)
	a = m.M
	a1 = lG
	goto c2
c3:
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a2
	bh = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gJ {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gJ + 1
c9:
	gK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gK {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gK + 1
da:
	dG = 3
	dH = b + 176
	gL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gL {
		bi = a2
		aQ = bh
		b5 = dH
		b6 = dG
		goto ar
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gM
	if gM != 0 {
		bi = a2
		aQ = bh
		b5 = dH
		b6 = dG
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	bi = a2
	aQ = bh
	b5 = dH
	b6 = dG
	goto ar
c4:
	b7 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b7 == 0 {
		q = gS
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = b4
		z = f
		A = g
		B = o
		C = i
		r = 0
		D = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = dI
	lJ = m.G5
	gT = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < gT {
		goto db
	}
	lK = m.G5
	*(*int32)(unsafe.Add(a, uint32(lK))) = gT + 1
db:
	lL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7)+20)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	af = c
	ag = j
	ah = d
	ai = e
	aj = k
	ak = n
	al = f
	am = g
	an = o
	ao = b7
	ap = i
	aq = h
	goto f
c5:
	lP = m.Env.PyObject_GetAttr(m, l, gU)
	a = m.M
	az = lP
	goto c6
c7:
	ha = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ha {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ha + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	lZ = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	dQ = 0
	dR = m.Env.PyObject_VectorcallMethod(m, l4, b+176, int32(-2147483645), dQ)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hb {
		goto a9
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hc
	if hc != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	hd = 1033
	if dR != 0 {
		goto dd
	}
	q = dQ
	s = c
	t = j
	u = d
	v = e
	w = k
	x = n
	y = hd
	z = f
	A = g
	B = o
	C = i
	r = 0
	D = h
	goto a
c8:
	lU = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	lV = m.G22
	if lU == lV {
		goto de
	}
	aR = aA
	b8 = -2147483647
	bl = 0
	b9 = bP
as:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	dP = Fn8274(m, aR, b9, b8, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dP
	Fn8256(m, bl)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g6 {
		goto ba
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g7
	if g7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ba:
	g8 = 0
	if dP != 0 {
		goto df
	}
	q = g8
	s = c
	t = j
	u = d
	v = e
	w = k
	x = n
	y = dM
	z = f
	A = g
	B = o
	C = i
	r = 0
	D = h
	goto a
de:
	bj = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g2 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = g2 + 1
dg:
	g3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < g3 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = g3 + 1
dh:
	dN = 2
	dO = b + 176
	g4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g4 {
		aR = bj
		b8 = dN
		bl = bk
		b9 = dO
		goto as
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g5
	if g5 != 0 {
		aR = bj
		b8 = dN
		bl = bk
		b9 = dO
		goto as
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	aR = bj
	b8 = dN
	bl = bk
	b9 = dO
	goto as
df:
	ca = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ca == 0 {
		q = g8
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = dM
		z = f
		A = g
		B = o
		C = i
		r = 0
		D = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = dP
	lW = m.G5
	g9 = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < g9 {
		goto di
	}
	lX = m.G5
	*(*int32)(unsafe.Add(a, uint32(lX))) = g9 + 1
di:
	lY = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca)+20)) = lY
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	af = c
	ag = j
	ah = d
	ai = e
	aj = k
	ak = n
	al = f
	am = g
	an = o
	ao = ca
	ap = i
	aq = h
	goto f
dd:
	bm = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bm
	if bm == 0 {
		q = dQ
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = hd
		z = f
		A = g
		B = o
		C = i
		r = dR
		D = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = dR
	l5 = m.G5
	he = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < he {
		goto dj
	}
	l6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l6))) = he + 1
dj:
	l7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	af = c
	ag = j
	ah = d
	ai = e
	aj = k
	ak = n
	al = f
	am = g
	an = o
	ao = bm
	ap = i
	aq = h
	goto f
cA:
	mb = m.Env.PyObject_GetAttr(m, l, hk)
	a = m.M
	N = mb
	goto cB
cF:
	hu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	mf = m.G32
	if hu == mf {
		goto dk
	}
	mg = m.G37
	if hu != mg {
		goto dl
	}
	hv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if hv != 2 {
		bp = hv
		goto bb
	}
	hw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hx {
		hy = hw
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hx + 1
	mh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hy = mh
dm:
	dS = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(dS)))
	if hz <= 1073741823 {
		hF = hz
		dV = dS
		hG = cb
		goto bc
	}
	bq = dS
	br = cb
bd:
	hH = *(*int32)(unsafe.Add(a, uint32(F)))
	if hH <= 1073741823 {
		goto dn
	}
	bt = b + 252
	G = bq
	aD = br
v:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(bt))) = hZ
	if f == hZ {
		goto at
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h0 {
		goto at
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h1
	if h1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	if g == 0 {
		goto au
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h2 {
		goto au
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h3
	if h3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	mw = m.G12
	if G == mw {
		goto be
	}
	mx = m.G11
	if G == mx {
		goto be
	}
	my = m.G5
	if G != my {
		goto do
	}
be:
	mz = m.G12
	h6 = base.B2i32(G == mz)
dp:
	if h6 == 0 {
		goto dq
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h7 <= ce {
		goto bf
	}
	if ce <= h7>>1 {
		goto bf
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= h8 {
		d9 = e
		ea = S
		ck = ce
		eb = G
		ec = h
		goto bg
	}
	iW = h8
	iX = e
	iY = ce
	d8 = G
	iZ = S
	i0 = h
dr:
	*(*int32)(unsafe.Add(a, uint32(d8))) = iW + 1
	d9 = iX
	ea = iZ
	ck = iY
	eb = d8
	ec = i0
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ck + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(m3+ck<<2))) = eb
	ed = d9
	ee = ea
	ef = ec
bh:
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	e = ed
	k = ee
	n = dC
	f = aD
	g = G
	o = aN
	be = m4
	h = ef
	goto cv
bi:
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
	bt = hV
	G = hX
	aD = hY
	goto v
dn:
	hT = hH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hT
	hU = b + 252
	if hT != 0 {
		bt = hU
		G = bq
		aD = br
		goto v
	}
	hV = hU
	hW = F
	hX = bq
	hY = br
	goto bi
ds:
	hJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hJ {
		goto bj
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hK
	if hK != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bj:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dW
	mp = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(mp)+112))
	aC = m.T0[dX].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if aC == dW {
		hL = dW
		goto dt
	}
	bs = m.T0[dX].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if bs != 0 {
		goto du
	}
	hL = 1
dt:
	hM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hM {
		goto bk
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hN
	if hN != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bk:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cd
	mq = Fn8426(m)
	a = m.M
	if mq == cd {
		goto dv
	}
	aa = aC
	ab = aB
	ac = f
	ad = g
	ae = cd
	goto b
bl:
	hI = 0
	aa = hI
	ab = aB
	ac = f
	ad = g
	ae = hI
	goto b
dl:
	O = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = O
	if O != 0 {
		goto ds
	}
	goto bl
bc:
	*(*int32)(unsafe.Add(a, uint32(dV))) = hF + 1
	bq = dV
	br = hG
	goto bd
dw:
	cc = *(*int32)(unsafe.Add(a, uint32(F)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hD {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hD + 1
dx:
	dU = *(*int32)(unsafe.Add(a, uint32(F)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741824 <= hE {
		bq = dU
		br = cc
		goto bd
	}
	hF = hE
	dV = dU
	hG = cc
	goto bc
bb:
	if bp < 3 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	mi = m.G1
	mj = m.G26
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_Format(m, mk, mi+104471, b+64)
	a = m.M
	goto bl
dk:
	hA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if hA == 2 {
		goto dw
	}
	bp = hA
	goto bb
dy:
	dT = 0
	if !(dT <= bp) {
		aa = dT
		ab = aB
		ac = f
		ad = g
		ae = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	hB = m.G1
	if bp == 1 {
		goto dz
	}
	hC = 21106
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hB + hC
	mm = m.G26
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_Format(m, mn, hB+41674, b+80)
	a = m.M
	aa = dT
	ab = aB
	ac = f
	ad = g
	ae = 0
	goto b
dz:
	hC = 104795
	goto dA
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hL
	hR = m.G1
	if aC != 0 {
		goto dB
	}
	hS = 21106
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hR + hS
	mt = m.G26
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_Format(m, mu, hR+41674, b+96)
	a = m.M
	aa = aC
	ab = aB
	ac = f
	ad = g
	ae = cd
	goto b
du:
	mr = m.T0[dX].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	ms = Fn8424(m, mr)
	a = m.M
	if !(0 <= ms) {
		aa = aC
		ab = aB
		ac = f
		ad = g
		ae = bs
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(O)))
	if !(hO <= 1073741823) {
		bt = b + 248
		G = bs
		aD = aC
		goto v
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hP
	hQ = b + 248
	if hP == 0 {
		hV = hQ
		hW = O
		hX = bs
		hY = aC
		goto bi
	}
	bt = hQ
	G = bs
	aD = aC
	goto v
dB:
	hS = 104795
	goto dC
h:
	aa = bF
	ab = bG
	ac = aD
	ad = G
	ae = 0
	goto b
do:
	h4 = 0
	h5 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if h4 <= h5 {
		h6 = h5
		goto dp
	}
	bF = h4
	bG = 1013
	goto h
dq:
	R = m.Env.PySequence_List(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = R
	aT = 0
	dY = 1017
	if R == aT {
		bF = aT
		bG = dY
		goto h
	}
	mB = *(*int32)(unsafe.Add(a, uint32(R)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if mB <= dZ {
		goto dD
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h9 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = h9 + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = dZ + 1
	mC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(mC+dZ<<2))) = aN
dF:
	aU = m.Env.PyList_AsTuple(m, R)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ia {
		goto bm
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ib
	if ib != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aU
	if aU == 0 {
		bF = aT
		bG = dY
		goto h
	}
	ic = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ic {
		goto bn
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = id
	if id != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bn:
	ie = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ie {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ie + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dC
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	H = m.Env.PyObject_VectorcallMethod(m, mF, b+176, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = H
	ig = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ig {
		goto bo
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ih
	if ih != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bo:
	cf = 1018
	if H == 0 {
		bz = aT
		goto i
	}
	ii = *(*int32)(unsafe.Add(a, uint32(H)+4))
	mG = m.G32
	if ii == mG {
		goto dH
	}
	mH = m.G37
	if ii != mH {
		goto dI
	}
	ij = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if ij != 2 {
		bu = ij
		goto bp
	}
	ik = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < il {
		im = ik
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = il + 1
	mI = *(*int32)(unsafe.Add(a, uint32(H)+12))
	im = mI
dJ:
	d0 = *(*int32)(unsafe.Add(a, uint32(im)+4))
	in = *(*int32)(unsafe.Add(a, uint32(d0)))
	if in <= 1073741823 {
		it = in
		iu = cg
		d3 = d0
		goto bq
	}
	bv = cg
	bw = d0
br:
	iv = *(*int32)(unsafe.Add(a, uint32(H)))
	if iv <= 1073741823 {
		goto dK
	}
	by = b + 252
	Z = bv
	E = bw
w:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(by))) = iM
	if h == iM {
		goto av
	}
	iN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iN {
		goto av
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iO
	if iO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
av:
	if e == 0 {
		goto aw
	}
	iP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iP {
		goto aw
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iQ
	if iQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	mX = m.G12
	if E == mX {
		goto bs
	}
	mY = m.G11
	if E == mY {
		goto bs
	}
	mZ = m.G5
	if E != mZ {
		goto dL
	}
bs:
	m0 = m.G12
	iS = base.B2i32(E == m0)
dM:
	if iS == 0 {
		goto dN
	}
	iT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iT <= cj {
		goto bt
	}
	if cj <= iT>>1 {
		goto bt
	}
	iU = *(*int32)(unsafe.Add(a, uint32(E)))
	if iU < 1073741824 {
		iW = iU
		iX = E
		iY = cj
		d8 = E
		iZ = aU
		i0 = Z
		goto dr
	}
	d9 = E
	ea = aU
	ck = cj
	eb = E
	ec = Z
	goto bg
bf:
	mA = m.Env.PyList_Append(m, d, G)
	a = m.M
	if mA != -1 {
		ed = e
		ee = S
		ef = h
		goto bh
	}
	bF = 0
	bG = 1014
	goto h
dD:
	mD = m.Env.PyList_Append(m, R, aN)
	a = m.M
	if 0 <= mD {
		goto dF
	}
	bF = 0
	bG = dY
	goto h
j:
	cl = bA
	cm = bB
	cn = aU
	co = bC
	cp = aD
	cq = G
	cr = bD
	cs = bE
	goto aq
i:
	bA = bz
	bB = e
	bC = cf
	bD = 0
	bE = h
	goto j
bu:
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
	by = iI
	Z = iJ
	E = iK
	goto w
dK:
	iG = iv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iG
	iH = b + 252
	if iG != 0 {
		by = iH
		Z = bv
		E = bw
		goto w
	}
	iI = iH
	iJ = bv
	iK = bw
	iL = H
	goto bu
dI:
	P = m.Env.PyObject_GetIter(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = P
	if P == 0 {
		bz = aT
		goto i
	}
	iw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iw {
		goto bv
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ix
	if ix != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bv:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d4
	mQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(mQ)+112))
	aE = m.T0[d5].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if aE == d4 {
		iy = d4
		goto dO
	}
	bx = m.T0[d5].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if bx != 0 {
		goto dP
	}
	iy = 1
dO:
	iz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iz {
		goto bw
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iA
	if iA != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bw:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ci
	mR = Fn8426(m)
	a = m.M
	if mR == ci {
		goto dQ
	}
	bA = ci
	bB = e
	bC = cf
	bD = aE
	bE = h
	goto j
bq:
	*(*int32)(unsafe.Add(a, uint32(d3))) = it + 1
	bv = iu
	bw = d3
	goto br
dR:
	ch = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ir {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = ir + 1
dS:
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	is = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741824 <= is {
		bv = ch
		bw = d2
		goto br
	}
	it = is
	iu = ch
	d3 = d2
	goto bq
bp:
	if bu < 3 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	mJ = m.G1
	mK = m.G26
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_Format(m, mL, mJ+104471, b+16)
	a = m.M
	bz = aT
	goto i
dH:
	io = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if io == 2 {
		goto dR
	}
	bu = io
	goto bp
dT:
	d1 = 0
	if bu < d1 {
		bz = d1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu
	ip = m.G1
	if bu == 1 {
		goto dU
	}
	iq = 21106
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ip + iq
	mN = m.G26
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_Format(m, mO, ip+41674, b+32)
	a = m.M
	bz = d1
	goto i
dU:
	iq = 104795
	goto dV
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iy
	iE = m.G1
	if aE != 0 {
		goto dW
	}
	iF = 21106
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iE + iF
	mU = m.G26
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = m.Env.PyErr_Format(m, mV, iE+41674, b+48)
	a = m.M
	bA = ci
	bB = e
	bC = cf
	bD = aE
	bE = h
	goto j
dP:
	mS = m.T0[d5].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	mT = Fn8424(m, mS)
	a = m.M
	if !(0 <= mT) {
		bA = bx
		bB = e
		bC = cf
		bD = aE
		bE = h
		goto j
	}
	iB = *(*int32)(unsafe.Add(a, uint32(P)))
	if !(iB <= 1073741823) {
		by = b + 248
		Z = aE
		E = bx
		goto w
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iC
	iD = b + 248
	if iC == 0 {
		iI = iD
		iJ = aE
		iK = bx
		iL = P
		goto bu
	}
	by = iD
	Z = aE
	E = bx
	goto w
dW:
	iF = 104795
	goto dX
bx:
	ed = E
	ee = aU
	ef = Z
	goto bh
ax:
	bA = d6
	bB = E
	bC = d7
	bD = 0
	bE = Z
	goto j
dL:
	iR = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= iR {
		iS = iR
		goto dM
	}
	d6 = 0
	d7 = 1019
	goto ax
dN:
	iV = 0
	m2 = m.Env.PyDict_SetItem(m, i, aD, Z)
	a = m.M
	if iV <= m2 {
		goto bx
	}
	d6 = iV
	d7 = 1023
	goto ax
bt:
	m1 = m.Env.PyList_Append(m, d, E)
	a = m.M
	if m1 != -1 {
		goto bx
	}
	d6 = aT
	d7 = 1020
	goto ax
}
